// Package updater 提供统一的升级公共逻辑：获取最新版本号、拼接下载地址、下载文件。
//
// 不同安装方式（deb 包管理器安装、fpk 通过 appcenter-cli 安装）
// 只需各自实现安装步骤，版本检查和下载逻辑统一调用本包。
package updater

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"cnb.cool/cnb/sdk/go-cnb/cnb"
	"cnb.cool/dtapp/fnmusic-sync/internal/buildinfo"
	"github.com/google/go-github/v93/github"
	"golang.org/x/mod/semver"
)

// 仓库地址与 API 端点常量。
const (
	RepoBaseCNB    = "https://cnb.cool/dtapp/fnmusic-sync"
	RepoBaseGitHub = "https://github.com/dtapps/fnmusic-sync"

	cnbRepoPath = "dtapp/fnmusic-sync"

	githubOwner = "dtapps"
	githubRepo  = "fnmusic-sync"

	// releasePerPage 单次拉取的 release 条数，两个平台保持一致。
	// 不用 /releases/latest：它虽然天然排除 prerelease，但只在「平台标记」正确时成立，
	// 且平台标记的 latest 可能不是 main 分支的发布。拿列表才能同时看到 prerelease、
	// draft 与分支字段，也才能做「字段 + tag 后缀」的并集判断。
	releasePerPage = 20

	// updaterBranch 只接受以 main 分支为发布目标的 Release。
	// GitHub target_commitish 可能是分支名也可能是提交 SHA，CNB tag_commitish 始终是 SHA，
	// 因此不能直接比较字段值，需通过 compare 接口校验提交是否属于该分支。
	updaterBranch = "main"

	// 下载中转服务：在原始下载链接前拼接，GET 计数并跳转源站。
	// 两个来源（cnb / github）统一走 dl-stats.dtapp.net —— 它是
	// 「<中转域名>/<原始完整 URL>」的透传，不挑源站。曾经按来源拆成 .top / .net 两个域，
	// 没必要，已合并。
	relayBase = "https://dl-stats.dtapp.net"
)

// noRelayFiles 这些发布附件不走下载中转，直接连接源站：
// SHA256SUMS / GIT_COMMIT / BUILD_TIME 为元数据文件，无需计入中转统计。
var noRelayFiles = map[string]bool{
	"SHA256SUMS": true,
	"GIT_COMMIT": true,
	"BUILD_TIME": true,
}

// prereleaseEnabled 由配置文件 updater.prerelease 在启动时设置一次。
// 运行中改配置不会改动它，因此该开关需重启应用才生效。
var prereleaseEnabled atomic.Bool

// SetPrereleaseEnabled 设置是否把预发布版纳入可升级目标（启动时调用一次）。
func SetPrereleaseEnabled(enabled bool) {
	prereleaseEnabled.Store(enabled)
}

// RepoBase 根据构建来源返回对应的仓库 Web 地址。
func RepoBase() string {
	switch buildinfo.RepoSource {
	case "github":
		return RepoBaseGitHub
	default:
		return RepoBaseCNB
	}
}

// FetchLatestTag 从对应平台获取最新 release tag。
//
// CNB 通过官方 SDK cnb.cool/cnb/sdk/go-cnb 调用（需要访问令牌），
// GitHub 通过官方 SDK github.com/google/go-github 调用（Token 可选，为空时受速率限制）。
//
// CNB Token 为空时返回错误，提示用户手动下载。
func FetchLatestTag(client *http.Client) (string, error) {
	if buildinfo.IsGitHub() {
		return fetchLatestTagGitHub(client)
	}
	return fetchLatestTagCNB(client)
}

// releaseCandidate 两个平台的 release 列表项归一化后的形态，供 selectTag 统一挑选。
type releaseCandidate struct {
	Tag        string
	Prerelease bool // 平台自带的预发布标记
	Draft      bool
	Commitish  string // 发布目标（GitHub target_commitish / CNB tag_commitish）
}

// selectTag 从候选里挑一个语义版本最高的 tag。
//
// 预发布判定是**并集**：平台字段标了 或者 tag 带 semver 后缀，任一成立就算预发布。
// 这就是「后缀约定 + prerelease 字段」的兼容点——任一信号成立就不会漏。
// 稳定版客户端只拿正式版；预发布客户端（当前版本自己是 rc 或 dev）可以继续吃预发布。
// 全是预发布时退回最高一条，避免「只有 rc 的项目永远无法自动升级」。
func selectTag(cands []releaseCandidate, allowPre bool) string {
	var fallback, best string

	for _, c := range cands {
		if c.Tag == "" || c.Draft {
			continue
		}
		if fallback == "" || isHigherTag(c.Tag, fallback) {
			fallback = c.Tag
		}
		if allowPre || (!c.Prerelease && !isPrereleaseTag(c.Tag)) {
			if best == "" || isHigherTag(c.Tag, best) {
				best = c.Tag
			}
		}
	}

	if best != "" {
		return best
	}
	return fallback
}

// isHigherTag 按 SemVer 2.0.0 比较两个 tag（规范 §8）。非法版本无法比较时保持原候选。
func isHigherTag(candidate, current string) bool {
	a, b := normalizeTag(candidate), normalizeTag(current)
	if !semver.IsValid(a) || !semver.IsValid(b) {
		return false
	}
	return semver.Compare(a, b) > 0
}

// selectVerifiedTag 按 SemVer 从高到低挑候选，并用 verify 校验其发布是否来自 main 分支；
// 校验不通过的候选剔除后继续尝试下一高版本。
// 只有候选版本高于当前版本（确实会触发升级）时才请求 verify，相等或更低直接返回。
func selectVerifiedTag(cands []releaseCandidate, allowPre bool, verify func(releaseCandidate) (bool, error)) (string, error) {
	remaining := append([]releaseCandidate(nil), cands...)

	for len(remaining) > 0 {
		tag := selectTag(remaining, allowPre)
		if tag == "" {
			return "", nil
		}

		idx := -1
		for i, c := range remaining {
			if c.Tag == tag {
				idx = i
				break
			}
		}
		if idx < 0 {
			return "", nil
		}

		if !HasUpdate(remaining[idx].Tag) {
			return tag, nil
		}

		ok, err := verify(remaining[idx])
		if err != nil {
			return "", err
		}
		if ok {
			return tag, nil
		}
		remaining = append(remaining[:idx], remaining[idx+1:]...)
	}

	return "", nil
}

// githubCommitOnBranch 通过 compare 接口校验 commitish 是否为 branch 的祖先或同一提交。
// 字段本身就是分支名（如 "main"）时直接放行，避免多余请求。
func githubCommitOnBranch(ctx context.Context, gh *github.Client, branch, commitish string) (bool, error) {
	if commitish == branch {
		return true, nil
	}
	if commitish == "" {
		return false, nil
	}

	cmp, _, err := gh.Repositories.CompareCommits(ctx, githubOwner, githubRepo, branch, commitish, nil)
	if err != nil {
		return false, fmt.Errorf("校验 Release 是否来自 main 分支失败: %w", githubAPIError(err))
	}

	status := cmp.GetStatus()
	return status == "identical" || status == "behind", nil
}

// cnbCommitOnBranch 通过 compare 接口校验 commitish 是否为 branch 的祖先或同一提交。
// 字段本身就是分支名（如 "main"）时直接放行，避免多余请求。
func cnbCommitOnBranch(ctx context.Context, cnbClient *cnb.Client, branch, commitish string) (bool, error) {
	if commitish == branch {
		return true, nil
	}
	if commitish == "" {
		return false, nil
	}

	cmp, resp, err := cnbClient.Git.GetCompareCommits(ctx, cnbRepoPath, branch+"..."+commitish)
	if err != nil {
		if resp != nil && resp.Response != nil {
			_ = resp.Body.Close()
		}
		if resp != nil && resp.Response != nil && resp.StatusCode == http.StatusUnauthorized {
			return false, fmt.Errorf("CNB 访问令牌无效或已过期，请前往 %s 手动下载", RepoBaseCNB)
		}
		var apiErr *cnb.ErrorResponse
		if errors.As(err, &apiErr) && apiErr.Response != nil {
			return false, fmt.Errorf("校验 Release 是否来自 main 分支失败: CNB API 返回 %d: %s", apiErr.Response.StatusCode, apiErr.ErrMsg)
		}
		return false, fmt.Errorf("校验 Release 是否来自 main 分支失败: %w", err)
	}

	if cmp == nil || cmp.MergeBaseCommit == nil || cmp.HeadCommit == nil {
		return false, nil
	}
	return cmp.MergeBaseCommit.Sha == cmp.HeadCommit.Sha, nil
}

// fetchLatestTagGitHub 通过 go-github SDK 获取最新 release tag。
func fetchLatestTagGitHub(client *http.Client) (string, error) {
	opts := []github.ClientOptionsFunc{github.WithHTTPClient(client)}
	if buildinfo.GithubToken != "" {
		opts = append(opts, github.WithAuthToken(buildinfo.GithubToken))
	}

	gh, err := github.NewClient(opts...)
	if err != nil {
		return "", fmt.Errorf("初始化 GitHub 客户端失败: %w", err)
	}

	releases, _, err := gh.Repositories.ListReleases(
		context.Background(), githubOwner, githubRepo, &github.ListOptions{PerPage: releasePerPage})
	if err != nil {
		return "", githubAPIError(err)
	}

	cands := make([]releaseCandidate, 0, len(releases))
	for _, r := range releases {
		cands = append(cands, releaseCandidate{
			Tag: r.TagName, Prerelease: r.Prerelease, Draft: r.Draft, Commitish: r.TargetCommitish,
		})
	}

	tag, err := selectVerifiedTag(cands, allowPrerelease(), func(c releaseCandidate) (bool, error) {
		return githubCommitOnBranch(context.Background(), gh, updaterBranch, c.Commitish)
	})
	if err != nil {
		return "", err
	}
	if tag == "" {
		return "", fmt.Errorf("GitHub 上暂无任何发布版本")
	}
	return tag, nil
}

// githubAPIError 把 SDK 返回的错误归一成中文提示：
// API 层错误保留状态码，其余（DNS、超时等）按连接失败处理。
func githubAPIError(err error) error {
	var apiErr *github.ErrorResponse
	if errors.As(err, &apiErr) && apiErr.Response != nil {
		return fmt.Errorf("GitHub API 返回 %d: %s", apiErr.Response.StatusCode, apiErr.Message)
	}

	var rateErr *github.RateLimitError
	if errors.As(err, &rateErr) && rateErr.Response != nil {
		return fmt.Errorf("GitHub API 返回 %d: %s", rateErr.Response.StatusCode, rateErr.Message)
	}

	return fmt.Errorf("无法连接到 GitHub: %w", err)
}

// isPrereleaseTag 判断 tag 是不是预发布，依据是 semver 的 `-<prerelease>` 段：
// v1.2.3-rc.1 / v1.2.3-beta / v1.2.3-nightly.20260101 / 1.2.4-pre 都算，v1.2.3 不算。
// 这里刻意不枚举渠道名：CI 侧新增 nightly 之类的后缀时，客户端无需跟着改，
// 否则稳定用户会被推到还没认出来的预发布版本上。
//
// 为什么靠 tag 而不是平台字段：GitHub 的 releases API 自带 prerelease 标记、
// releases/latest 会直接排除它们；CNB 也有 prerelease 字段。但为了不被平台的
// 标记口径变化牵着走，统一再按 tag 命名判定一次。
func isPrereleaseTag(tag string) bool {
	core := strings.TrimPrefix(strings.TrimSpace(tag), "v")
	i := strings.Index(core, "-")
	if i <= 0 || i == len(core)-1 {
		return false
	}
	return isNumericDotted(core[:i])
}

// isNumericDotted 判断 s 是否为 x.y.z 形态（至少两段、每段纯数字）。
func isNumericDotted(s string) bool {
	parts := strings.Split(s, ".")
	if len(parts) < 2 {
		return false
	}
	for _, p := range parts {
		if p == "" {
			return false
		}
		for _, r := range p {
			if r < '0' || r > '9' {
				return false
			}
		}
	}
	return true
}

// allowPrerelease 配置显式打开 updater.prerelease，或当前二进制自己就是预发布
// （版本号带 -rc 之类）/本地 dev 构建时，才允许把预发布当成可升级目标。
// 默认关闭，用稳定版的人不该被推到 rc 上。
func allowPrerelease() bool {
	return prereleaseEnabled.Load() || buildinfo.Version == "dev" || isPrereleaseTag(buildinfo.Version)
}

// fetchLatestTagCNB 通过 go-cnb SDK 获取最新 release tag。
func fetchLatestTagCNB(client *http.Client) (string, error) {
	if buildinfo.CnbToken == "" {
		return "", fmt.Errorf("CNB 访问令牌未配置，暂时无法自动升级，请前往 %s 手动下载", RepoBaseCNB)
	}

	cnbClient := cnb.NewClient(client).WithAuthToken(buildinfo.CnbToken)
	releases, resp, err := cnbClient.Releases.ListReleases(
		context.Background(), cnbRepoPath,
		&cnb.ListReleasesOptions{Page: 1, PageSize: releasePerPage})
	if err != nil {
		// SDK 在错误分支不关闭响应体，这里补上，避免连接泄漏
		if resp != nil && resp.Response != nil {
			_ = resp.Body.Close()
		}
		if resp != nil && resp.Response != nil && resp.StatusCode == http.StatusUnauthorized {
			return "", fmt.Errorf("CNB 访问令牌无效或已过期，请前往 %s 手动下载", RepoBaseCNB)
		}

		var apiErr *cnb.ErrorResponse
		if errors.As(err, &apiErr) && apiErr.Response != nil {
			return "", fmt.Errorf("CNB API 返回 %d: %s", apiErr.Response.StatusCode, apiErr.ErrMsg)
		}

		return "", fmt.Errorf("无法连接到 CNB: %w", err)
	}
	if len(releases) == 0 {
		return "", fmt.Errorf("CNB 上暂无任何发布版本")
	}

	cands := make([]releaseCandidate, 0, len(releases))
	for _, r := range releases {
		cands = append(cands, releaseCandidate{
			Tag: r.TagName, Prerelease: r.Prerelease, Draft: r.Draft, Commitish: r.TagCommitish,
		})
	}

	tag, err := selectVerifiedTag(cands, allowPrerelease(), func(c releaseCandidate) (bool, error) {
		return cnbCommitOnBranch(context.Background(), cnbClient, updaterBranch, c.Commitish)
	})
	if err != nil {
		return "", err
	}
	if tag == "" {
		return "", fmt.Errorf("CNB 上暂无任何发布版本")
	}
	return tag, nil
}

// ArtifactName 是发布产物文件名里的产品名前缀，与 .goreleaser.yaml / package-fpk.sh
// 的命名模板保持一致（docs/goreleaser-packaging-spec.md §4）。
const ArtifactName = "FnMusicSync"

// VersionFromTag 把 release tag 归一化成产物文件名里的版本号（RawVersion）。
//
// 产物命名（.goreleaser.yaml 的 archives/nfpms、package-fpk.sh）用的是 tag 去掉
// v 前缀后的形态：v0.1.32 -> 0.1.32，v0.1.32-rc.1 -> 0.1.32-rc.1。
// 仓库 tag 偶尔会带 refs/tags/ 前缀（见 Makefile VERSION 注释），这里一并去掉。
// 只去小写 v：Makefile 的 PKG_VERSION 与小写 v 口径一致，大写 V 的 tag 会原样保留。
func VersionFromTag(tag string) string {
	tag = strings.TrimPrefix(strings.TrimSpace(tag), "refs/tags/")
	return strings.TrimPrefix(tag, "v")
}

// PkgVersionFromTag 把 tag 归一化成产物文件名里的版本串：RawVersion 的 - 全部换成 .，
// v0.1.32-rc.1 -> 0.1.32.rc.1，v0.1.32-nightly.20261207 -> 0.1.32.nightly.20261207。
// 与 Makefile 的 GORELEASER_LINUX_DEB_VERSION / GORELEASER_LINUX_FPK_VERSION 同一口径
// （docs/goreleaser-packaging-spec.md §3.3），客户端拼错就是 404。
func PkgVersionFromTag(tag string) string {
	return strings.ReplaceAll(VersionFromTag(tag), "-", ".")
}

// BuildDownloadURL 根据构建来源、版本 tag 和文件名拼接下载地址。
//
// GitHub: https://github.com/{repo}/releases/download/{tag}/{file}
// CNB:    https://cnb.cool/{repo}/-/releases/download/{tag}/{file}
func BuildDownloadURL(tag, fileName string) string {
	base := RepoBase()
	if buildinfo.IsGitHub() {
		return fmt.Sprintf("%s/releases/download/%s/%s", base, tag, fileName)
	}
	return fmt.Sprintf("%s/-/releases/download/%s/%s", base, tag, fileName)
}

// relayDownloadURL 在原始下载链接前拼接下载中转服务地址。
// 格式：<中转域名>/<原始完整 URL>，例如
//
//	https://dl-stats.dtapp.net/https://github.com/owner/repo/releases/download/v1.0.0/file.zip
//
// 不分来源，一律 dl-stats.dtapp.net。
func relayDownloadURL(original string) string {
	return relayBase + "/" + original
}

// DownloadFile 下载指定 URL 的文件到临时目录，返回本地文件路径。
// 优先走下载中转服务（dl-stats）；若中转下载失败（网络错误或源站返回非 200），
// 立即回退到未拼接前缀的原始地址重新下载。调用方负责清理临时文件。
// 注意：SHA256SUMS / GIT_COMMIT / BUILD_TIME 三类元数据文件不走中转，直连源站，
// 否则中转的下载计数会被元数据请求污染。
func DownloadFile(client *http.Client, url, fileName string) (string, error) {
	if noRelayFiles[fileName] {
		// 元数据文件直连源站，不走中转、也不回退
		return downloadTo(client, url, fileName)
	}
	if tmp, err := downloadTo(client, relayDownloadURL(url), fileName); err == nil {
		return tmp, nil
	}
	// 中转失败，回退到原始地址
	return downloadTo(client, url, fileName)
}

// downloadTo 实际执行一次下载（不含中转回退）；失败时返回错误。
func downloadTo(client *http.Client, url, fileName string) (string, error) {
	resp, err := client.Get(url)
	if err != nil {
		return "", fmt.Errorf("下载失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载失败: 服务器返回 %d (请检查 Release 附件是否存在: %s)", resp.StatusCode, url)
	}

	tmpFile := filepath.Join(os.TempDir(), fileName)
	f, err := os.OpenFile(tmpFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return "", fmt.Errorf("创建临时文件失败: %w", err)
	}
	if _, err = io.Copy(f, resp.Body); err != nil {
		_ = f.Close()
		_ = os.Remove(tmpFile)
		return "", fmt.Errorf("写入临时文件失败: %w", err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmpFile)
		return "", fmt.Errorf("关闭临时文件失败: %w", err)
	}

	return tmpFile, nil
}

// HasUpdate 判断是否有新版本：按 semver 比较，只有远端版本更高才算升级。
//
// 不能只比较 tag 字符串：当前是较新的预发布、远端是较旧的正式版时
// （如 v0.1.35-rc.1 与 v0.1.34），字符串不等会被误判成「发现新版本」并触发降级。
// dev 视为未发布，强制更新；tag 不是合法 semver（如时间戳版本）时退回字符串不等判断。
func HasUpdate(latestTag string) bool {
	if buildinfo.Version == "dev" {
		return true
	}

	latest := normalizeTag(latestTag)
	current := normalizeTag(buildinfo.Version)
	if latest == "" || current == "" {
		return false
	}

	if semver.IsValid(latest) && semver.IsValid(current) {
		return semver.Compare(latest, current) > 0
	}

	return latestTag != buildinfo.Version
}

// normalizeTag 统一 tag 形态：去掉 refs/tags/ 前缀与首尾空白，缺 v 前缀时补上，
// 使 0.1.35-rc.1 与 v0.1.35-rc.1 能被 semver 视为同一版本。
func normalizeTag(tag string) string {
	tag = strings.TrimPrefix(strings.TrimSpace(tag), "refs/tags/")
	if tag == "" || strings.HasPrefix(tag, "v") {
		return tag
	}

	return "v" + tag
}

// DefaultHTTPClient 返回升级用的默认 HTTP 客户端（30s 超时）。
func DefaultHTTPClient() *http.Client {
	return &http.Client{Timeout: 30 * time.Second}
}
