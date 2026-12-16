package updater

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"cnb.cool/dtapp/fnmusic-sync/internal/buildinfo"
)

// withRepoSource 临时改写构建来源，用完还原。
func withRepoSource(t *testing.T, source string) {
	t.Helper()

	old := buildinfo.RepoSource
	t.Cleanup(func() { buildinfo.RepoSource = old })

	buildinfo.RepoSource = source
}

// withVersion 临时改写当前版本号（-ldflags 注入的变量）。
func withVersion(t *testing.T, version string) {
	t.Helper()

	old := buildinfo.Version
	t.Cleanup(func() { buildinfo.Version = old })

	buildinfo.Version = version
}

// withPrerelease 临时改写启动时的预发布开关，用完还原。
func withPrerelease(t *testing.T, enabled bool) {
	t.Helper()

	old := prereleaseEnabled.Load()
	t.Cleanup(func() { prereleaseEnabled.Store(old) })

	SetPrereleaseEnabled(enabled)
}

// roundTripFunc 让任意请求都被本地函数接管，从而在不联网的前提下
// 测试写死了线上 URL 的 FetchLatestTag。
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// jsonClient 返回一个对所有请求都回固定状态码/正文的 client。
func jsonClient(t *testing.T, status int, body string, captured *http.Request) *http.Client {
	t.Helper()

	return &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if captured != nil {
			*captured = *r
		}

		return &http.Response{
			StatusCode: status,
			Body:       io.NopCloser(strings.NewReader(body)),
			Header:     make(http.Header),
			Request:    r,
		}, nil
	})}
}

// errClient 模拟网络层错误。
func errClient(t *testing.T) *http.Client {
	t.Helper()

	return &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("network unreachable")
	})}
}

// routedClient 按请求 URL 返回不同响应，供 Release 列表 + compare 校验组合场景使用。
func routedClient(t *testing.T, route func(*http.Request) (int, string)) *http.Client {
	t.Helper()

	return &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		status, body := route(r)

		return &http.Response{
			StatusCode: status,
			Body:       io.NopCloser(strings.NewReader(body)),
			Header:     make(http.Header),
			Request:    r,
		}, nil
	})}
}

func TestRepoBase(t *testing.T) {
	tests := []struct {
		source string
		want   string
	}{
		{source: "github", want: RepoBaseGitHub},
		{source: "cnb", want: RepoBaseCNB},
		{source: "", want: RepoBaseCNB}, // 未知来源默认 CNB
	}

	for _, tt := range tests {
		t.Run("source="+tt.source, func(t *testing.T) {
			withRepoSource(t, tt.source)

			if got := RepoBase(); got != tt.want {
				t.Errorf("RepoBase() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuildDownloadURL(t *testing.T) {
	const tag, file = "v1.2.3", "fnmusic-sync_1.2.3_amd64.deb"

	withRepoSource(t, "github")

	if got, want := BuildDownloadURL(tag, file),
		RepoBaseGitHub+"/releases/download/"+tag+"/"+file; got != want {
		t.Errorf("GitHub 下载地址 = %q, want %q", got, want)
	}

	withRepoSource(t, "cnb")

	if got, want := BuildDownloadURL(tag, file),
		RepoBaseCNB+"/-/releases/download/"+tag+"/"+file; got != want {
		t.Errorf("CNB 下载地址 = %q, want %q", got, want)
	}
}

func TestVersionFromTag(t *testing.T) {
	t.Parallel()

	tests := []struct {
		tag  string
		want string
	}{
		{tag: "v0.1.32", want: "0.1.32"},
		{tag: "v0.1.32-rc.1", want: "0.1.32-rc.1"},
		{tag: "v0.1.32-nightly.20261121", want: "0.1.32-nightly.20261121"},
		{tag: "refs/tags/v0.1.32", want: "0.1.32"},
		{tag: " v0.1.32 ", want: "0.1.32"},
		{tag: "0.1.32", want: "0.1.32"},
		{tag: "V0.1.32", want: "V0.1.32"}, // 只去小写 v，与 Makefile PKG_VERSION 同口径
		{tag: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.tag, func(t *testing.T) {
			t.Parallel()

			if got := VersionFromTag(tt.tag); got != tt.want {
				t.Errorf("VersionFromTag(%q) = %q, want %q", tt.tag, got, tt.want)
			}
		})
	}
}

func TestPkgVersionFromTag(t *testing.T) {
	t.Parallel()

	tests := []struct {
		tag  string
		want string
	}{
		{tag: "v0.1.32", want: "0.1.32"},
		{tag: "v0.1.32-rc.1", want: "0.1.32.rc.1"},
		{tag: "v0.1.32-nightly.20261207", want: "0.1.32.nightly.20261207"}, // nightly 与其它渠道同一规则（spec §3.3）
		{tag: "refs/tags/v0.1.32-beta.2", want: "0.1.32.beta.2"},
		{tag: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.tag, func(t *testing.T) {
			t.Parallel()

			if got := PkgVersionFromTag(tt.tag); got != tt.want {
				t.Errorf("PkgVersionFromTag(%q) = %q, want %q", tt.tag, got, tt.want)
			}
		})
	}
}

func TestRelayDownloadURL(t *testing.T) {
	const original = "https://example.com/a/b.zip"

	// 不分来源：github / cnb 一律 dl-stats.dtapp.net
	for _, source := range []string{"github", "cnb", ""} {
		withRepoSource(t, source)

		if got, want := relayDownloadURL(original), relayBase+"/"+original; got != want {
			t.Errorf("RepoSource=%q 中转地址 = %q, want %q", source, got, want)
		}
	}

	if relayBase != "https://dl-stats.dtapp.net" {
		t.Errorf("relayBase = %q，应固定为 dl-stats.dtapp.net", relayBase)
	}
}

func TestNoRelayFiles(t *testing.T) {
	t.Parallel()

	// 元数据文件必须走直连（否则中转会污染下载统计）
	for _, name := range []string{"SHA256SUMS", "GIT_COMMIT", "BUILD_TIME"} {
		if !noRelayFiles[name] {
			t.Errorf("%s 应在 noRelayFiles 中", name)
		}
	}

	// 安装包必须走中转
	if noRelayFiles["fnmusic-sync_1.0.0_amd64.deb"] {
		t.Error("安装包不应在 noRelayFiles 中")
	}
}

func TestHasUpdate(t *testing.T) {
	tests := []struct {
		name    string
		current string
		latest  string
		want    bool
	}{
		{name: "dev 强制更新", current: "dev", latest: "v1.0.0", want: true},
		{name: "版本相同不更新", current: "v1.0.0", latest: "v1.0.0", want: false},
		{name: "缺 v 前缀视为同一版本", current: "0.1.32", latest: "v0.1.32", want: false},
		{name: "版本更高要更新", current: "v1.0.0", latest: "v1.1.0", want: true},
		{name: "远端更低不更新（不降级）", current: "v1.1.0", latest: "v1.0.0", want: false},
		// 本次修复的核心场景：当前是更新的预发布，远端是较旧的正式版。
		{name: "rc 高于较旧正式版", current: "v0.1.35-rc.1", latest: "v0.1.34", want: false},
		{name: "正式版高于 rc", current: "v0.1.35-rc.1", latest: "v0.1.35", want: true},
		{name: "rc1 升级到 rc2", current: "v0.1.35-rc.1", latest: "v0.1.35-rc.2", want: true},
		{name: "nightly 日期更新", current: "v0.1.35-nightly.20260101", latest: "v0.1.35-nightly.20260102", want: true},
		{name: "远端为空不提示", current: "v1.0.0", latest: "", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			withVersion(t, tt.current)

			if got := HasUpdate(tt.latest); got != tt.want {
				t.Errorf("HasUpdate(%q) version=%q = %v, want %v", tt.latest, tt.current, got, tt.want)
			}
		})
	}
}

func TestFetchLatestTagGitHub_OK(t *testing.T) {
	withRepoSource(t, "github")

	var gotReq http.Request
	client := jsonClient(t, http.StatusOK, `[{"target_commitish":"main","tag_name":"v9.9.9"}]`, &gotReq)

	tag, err := FetchLatestTag(client)
	if err != nil {
		t.Fatalf("FetchLatestTag 返回错误: %v", err)
	}

	if tag != "v9.9.9" {
		t.Errorf("tag = %q, want v9.9.9", tag)
	}

	if uri := gotReq.URL.String(); !strings.Contains(uri, "api.github.com") || strings.Contains(uri, "/latest") {
		t.Errorf("请求地址异常（应为 releases 列表而非 /latest）: %s", uri)
	}

	if gotReq.Header.Get("Accept") != "application/vnd.github.v3+json" {
		t.Errorf("Accept 头 = %q", gotReq.Header.Get("Accept"))
	}
}

func TestFetchLatestTagGitHub_SendsToken(t *testing.T) {
	withRepoSource(t, "github")

	old := buildinfo.GithubToken
	t.Cleanup(func() { buildinfo.GithubToken = old })
	buildinfo.GithubToken = "gh-token"

	var gotReq http.Request
	client := jsonClient(t, http.StatusOK, `[{"target_commitish":"main","tag_name":"v1.0.0"}]`, &gotReq)

	if _, err := FetchLatestTag(client); err != nil {
		t.Fatal(err)
	}

	if got := gotReq.Header.Get("Authorization"); got != "Bearer gh-token" {
		t.Errorf("Authorization = %q, want Bearer gh-token", got)
	}
}

// 平台字段标了 prerelease → 稳定客户端跳过
func TestFetchLatestTagGitHub_SkipsPrereleaseFlag(t *testing.T) {
	withRepoSource(t, "github")
	withVersion(t, "v1.0.0")

	const body = `[
		{"target_commitish":"main","tag_name":"v2.0.0","prerelease":true,"draft":false},
		{"target_commitish":"main","tag_name":"v1.9.0","prerelease":false,"draft":false}
	]`

	tag, err := FetchLatestTag(jsonClient(t, http.StatusOK, body, nil))
	if err != nil {
		t.Fatal(err)
	}

	if tag != "v1.9.0" {
		t.Errorf("tag = %q, want v1.9.0（应跳过 prerelease 标记）", tag)
	}
}

// 平台字段没标、但 tag 带后缀 → 一样跳过（后缀约定的兜底）
func TestFetchLatestTagGitHub_SkipsPrereleaseByTagSuffix(t *testing.T) {
	withRepoSource(t, "github")
	withVersion(t, "v1.0.0")

	const body = `[
		{"target_commitish":"main","tag_name":"v2.0.0-rc.1","prerelease":false,"draft":false},
		{"target_commitish":"main","tag_name":"v1.9.0","prerelease":false,"draft":false}
	]`

	tag, err := FetchLatestTag(jsonClient(t, http.StatusOK, body, nil))
	if err != nil {
		t.Fatal(err)
	}

	if tag != "v1.9.0" {
		t.Errorf("tag = %q, want v1.9.0（字段没标时应靠 tag 后缀识别）", tag)
	}
}

// 预发布客户端可以拿到预发布
func TestFetchLatestTagGitHub_PrereleaseClientGetsPrerelease(t *testing.T) {
	withRepoSource(t, "github")
	withVersion(t, "v2.0.0-rc.1")

	const body = `[
		{"target_commitish":"main","tag_name":"v2.0.0-rc.2","prerelease":true,"draft":false},
		{"target_commitish":"main","tag_name":"v1.9.0","prerelease":false,"draft":false}
	]`

	tag, err := FetchLatestTag(jsonClient(t, http.StatusOK, body, nil))
	if err != nil {
		t.Fatal(err)
	}

	if tag != "v2.0.0-rc.2" {
		t.Errorf("tag = %q, want v2.0.0-rc.2", tag)
	}
}

// 配置显式打开后，稳定客户端也能拿到预发布版（这里用 nightly tag 后缀，平台字段未标）
func TestFetchLatestTagGitHub_PrereleaseEnabledByConfig(t *testing.T) {
	withRepoSource(t, "github")
	withVersion(t, "v1.0.0")
	withPrerelease(t, true)

	const body = `[
		{"target_commitish":"main","tag_name":"v2.0.0-nightly.20261216","prerelease":false,"draft":false},
		{"target_commitish":"main","tag_name":"v1.9.0","prerelease":false,"draft":false}
	]`

	tag, err := FetchLatestTag(jsonClient(t, http.StatusOK, body, nil))
	if err != nil {
		t.Fatal(err)
	}

	if tag != "v2.0.0-nightly.20261216" {
		t.Errorf("tag = %q, want v2.0.0-nightly.20261216（配置开启预发布）", tag)
	}
}

// 候选版本不高于当前版本时，不请求 compare 校验
func TestFetchLatestTag_SkipCompareWhenNotNewer(t *testing.T) {
	old := buildinfo.CnbToken
	t.Cleanup(func() { buildinfo.CnbToken = old })
	buildinfo.CnbToken = "t"

	cases := []struct {
		name    string
		current string
		want    string
	}{
		{name: "相等版本", current: "v0.1.35-rc.7", want: "v0.1.35-rc.7"},
		{name: "更低版本", current: "v0.2.0", want: "v0.1.35-rc.7"},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			withRepoSource(t, "cnb")
			withVersion(t, tt.current)

			compareCalled := 0
			client := routedClient(t, func(r *http.Request) (int, string) {
				if strings.Contains(r.URL.Path, "/git/compare/") {
					compareCalled++
					return http.StatusOK, `{"merge_base_commit":{"sha":"x"},"head_commit":{"sha":"x"}}`
				}
				return http.StatusOK, `[
					{"tag_commitish":"ca8af7cb07bfe6cdb37d589d52708452dd55c1a5","tag_name":"v0.1.35-rc.7","is_latest":false,"prerelease":true,"draft":false}
				]`
			})

			tag, err := FetchLatestTag(client)
			if err != nil {
				t.Fatal(err)
			}
			if tag != tt.want {
				t.Errorf("tag = %q, want %q", tag, tt.want)
			}
			if compareCalled != 0 {
				t.Errorf("compare 请求次数 = %d, want 0（候选不高于当前版本）", compareCalled)
			}
			if HasUpdate(tag) {
				t.Error("候选不高于当前版本时不应触发升级")
			}
		})
	}
}

// 平台返回的 target_commitish 是提交 SHA，不是分支名，应通过 compare 校验其是否在 main 上
func TestFetchLatestTagGitHub_CommitishIsSHA(t *testing.T) {
	withRepoSource(t, "github")
	withVersion(t, "v0.1.35-rc.7")

	const (
		rcSHA   = "ca8af7cb07bfe6cdb37d589d52708452dd55c1a5"
		mainSHA = "0da2d72dade4321fae8a5f0ddc6fbb9bbeea3671"
	)

	client := routedClient(t, func(r *http.Request) (int, string) {
		if strings.Contains(r.URL.Path, "/compare/") {
			if strings.Contains(r.URL.Path, mainSHA) {
				return http.StatusOK, `{"status":"behind"}`
			}
			return http.StatusOK, `{"status":"identical"}`
		}
		return http.StatusOK, `[
			{"target_commitish":"` + rcSHA + `","tag_name":"v0.1.35-rc.7","prerelease":true,"draft":false},
			{"target_commitish":"` + mainSHA + `","tag_name":"v0.1.35","prerelease":false,"draft":false}
		]`
	})

	tag, err := FetchLatestTag(client)
	if err != nil {
		t.Fatal(err)
	}

	if tag != "v0.1.35" {
		t.Errorf("tag = %q, want v0.1.35（按 semver 应选正式版）", tag)
	}
}

// 提交不在 main 上的 Release 必须被忽略
func TestFetchLatestTagGitHub_RejectsOtherBranches(t *testing.T) {
	withRepoSource(t, "github")
	withVersion(t, "v1.0.0")

	client := routedClient(t, func(r *http.Request) (int, string) {
		if strings.Contains(r.URL.Path, "/compare/") {
			return http.StatusOK, `{"status":"diverged"}`
		}
		return http.StatusOK, `[
			{"target_commitish":"dev","tag_name":"v9.9.9","prerelease":false,"draft":false},
			{"target_commitish":"mainsha","tag_name":"v8.8.8","prerelease":false,"draft":false},
			{"target_commitish":"main","tag_name":"v1.9.0","prerelease":false,"draft":false}
		]`
	})

	tag, err := FetchLatestTag(client)
	if err != nil {
		t.Fatal(err)
	}

	if tag != "v1.9.0" {
		t.Errorf("tag = %q, want v1.9.0（只接受 main 分支）", tag)
	}
}

func TestFetchLatestTagGitHub_Errors(t *testing.T) {
	withRepoSource(t, "github")

	t.Run("非 200", func(t *testing.T) {
		_, err := FetchLatestTag(jsonClient(t, http.StatusForbidden, `{"message":"rate limit"}`, nil))
		if err == nil || !strings.Contains(err.Error(), "403") {
			t.Errorf("err = %v, want 含 403", err)
		}
	})

	t.Run("响应体非法", func(t *testing.T) {
		_, err := FetchLatestTag(jsonClient(t, http.StatusOK, `not json`, nil))
		if err == nil {
			t.Error("非法 JSON 应报错")
		}
	})

	t.Run("空 tag", func(t *testing.T) {
		_, err := FetchLatestTag(jsonClient(t, http.StatusOK, `[{"target_commitish":"main","tag_name":""}]`, nil))
		if err == nil || !strings.Contains(err.Error(), "暂无任何发布版本") {
			t.Errorf("err = %v, want 暂无发布版本", err)
		}
	})

	t.Run("空列表", func(t *testing.T) {
		_, err := FetchLatestTag(jsonClient(t, http.StatusOK, `[]`, nil))
		if err == nil || !strings.Contains(err.Error(), "暂无任何发布版本") {
			t.Errorf("err = %v, want 暂无发布版本", err)
		}
	})

	t.Run("网络错误", func(t *testing.T) {
		_, err := FetchLatestTag(errClient(t))
		if err == nil || !strings.Contains(err.Error(), "无法连接到 GitHub") {
			t.Errorf("err = %v, want 网络错误提示", err)
		}
	})
}

func TestFetchLatestTagCNB_NoToken(t *testing.T) {
	withRepoSource(t, "cnb")

	old := buildinfo.CnbToken
	t.Cleanup(func() { buildinfo.CnbToken = old })
	buildinfo.CnbToken = ""

	_, err := FetchLatestTag(jsonClient(t, http.StatusOK, `[]`, nil))
	if err == nil || !strings.Contains(err.Error(), "访问令牌未配置") {
		t.Errorf("err = %v, want 令牌未配置提示", err)
	}
}

func TestFetchLatestTagCNB_PickLatest(t *testing.T) {
	withRepoSource(t, "cnb")

	old := buildinfo.CnbToken
	t.Cleanup(func() { buildinfo.CnbToken = old })
	buildinfo.CnbToken = "cnb-token"

	const body = `[
		{"tag_commitish":"main","tag_name":"v3.0.0","is_latest":false,"draft":false},
		{"tag_commitish":"main","tag_name":"v2.0.0","is_latest":true,"draft":false},
		{"tag_commitish":"main","tag_name":"v1.0.0","is_latest":false,"draft":false}
	]`

	var gotReq http.Request
	tag, err := FetchLatestTag(jsonClient(t, http.StatusOK, body, &gotReq))
	if err != nil {
		t.Fatalf("FetchLatestTag: %v", err)
	}

	if tag != "v3.0.0" {
		t.Errorf("tag = %q, want v3.0.0（应按 semver 取最高）", tag)
	}

	if got := gotReq.Header.Get("Authorization"); got != "token cnb-token" {
		t.Errorf("Authorization = %q", got)
	}
}

func TestFetchLatestTagCNB_SkipsPrerelease(t *testing.T) {
	withRepoSource(t, "cnb")
	withVersion(t, "v1.0.0")

	old := buildinfo.CnbToken
	t.Cleanup(func() { buildinfo.CnbToken = old })
	buildinfo.CnbToken = "t"

	// 首个带 is_latest 但是预发布，稳定版用户应拿正式的 v0.9.0
	const body = `[
		{"tag_commitish":"main","tag_name":"v1.1.0-rc.1","is_latest":true,"prerelease":true,"draft":false},
		{"tag_commitish":"main","tag_name":"v0.9.0","is_latest":false,"prerelease":false,"draft":false}
	]`

	tag, err := FetchLatestTag(jsonClient(t, http.StatusOK, body, nil))
	if err != nil {
		t.Fatal(err)
	}

	if tag != "v0.9.0" {
		t.Errorf("tag = %q, want v0.9.0（应跳过 prerelease）", tag)
	}
}

// CNB 的 prerelease 字段没标、但 tag 带后缀时同样视为预发布
// CNB 上带 is_latest 的预发布，配置打开后应直接选中它
func TestFetchLatestTagCNB_PrereleaseEnabledByConfig(t *testing.T) {
	withRepoSource(t, "cnb")
	withVersion(t, "v1.0.0")
	withPrerelease(t, true)

	old := buildinfo.CnbToken
	t.Cleanup(func() { buildinfo.CnbToken = old })
	buildinfo.CnbToken = "t"

	const body = `[
		{"tag_commitish":"main","tag_name":"v2.0.0-beta.1","is_latest":true,"prerelease":true,"draft":false},
		{"tag_commitish":"main","tag_name":"v1.9.0","is_latest":false,"prerelease":false,"draft":false}
	]`

	tag, err := FetchLatestTag(jsonClient(t, http.StatusOK, body, nil))
	if err != nil {
		t.Fatal(err)
	}

	if tag != "v2.0.0-beta.1" {
		t.Errorf("tag = %q, want v2.0.0-beta.1（配置开启预发布）", tag)
	}
}

func TestFetchLatestTagCNB_SkipsPrereleaseByTagSuffix(t *testing.T) {
	withRepoSource(t, "cnb")
	withVersion(t, "v1.0.0")

	old := buildinfo.CnbToken
	t.Cleanup(func() { buildinfo.CnbToken = old })
	buildinfo.CnbToken = "t"

	const body = `[
		{"tag_commitish":"main","tag_name":"v1.1.0-rc.1","is_latest":true,"prerelease":false,"draft":false},
		{"tag_commitish":"main","tag_name":"v0.9.0","is_latest":false,"prerelease":false,"draft":false}
	]`

	tag, err := FetchLatestTag(jsonClient(t, http.StatusOK, body, nil))
	if err != nil {
		t.Fatal(err)
	}

	if tag != "v0.9.0" {
		t.Errorf("tag = %q, want v0.9.0（字段没标时应靠 tag 后缀识别）", tag)
	}
}

func TestFetchLatestTagCNB_SkipsDraft(t *testing.T) {
	withRepoSource(t, "cnb")
	withVersion(t, "v1.0.0")

	old := buildinfo.CnbToken
	t.Cleanup(func() { buildinfo.CnbToken = old })
	buildinfo.CnbToken = "t"

	const body = `[
		{"tag_commitish":"main","tag_name":"v3.0.0","is_latest":true,"draft":true},
		{"tag_commitish":"main","tag_name":"v2.5.0","is_latest":false,"draft":false}
	]`

	// is_latest 但为 draft（还没真正发布）：必须跳过，取第一个可用的正式版。
	// 旧实现在这一步会退回列表首项，把 draft 当成可升级目标。
	tag, err := FetchLatestTag(jsonClient(t, http.StatusOK, body, nil))
	if err != nil {
		t.Fatal(err)
	}

	if tag != "v2.5.0" {
		t.Errorf("tag = %q, want v2.5.0（draft 不应被当成可升级目标）", tag)
	}
}

// CNB 的 tag_commitish 是提交 SHA：当前为 rc.7 时应能拿到正式版 v0.1.35
func TestFetchLatestTagCNB_CommitishIsSHA(t *testing.T) {
	withRepoSource(t, "cnb")
	withVersion(t, "v0.1.35-rc.7")

	old := buildinfo.CnbToken
	t.Cleanup(func() { buildinfo.CnbToken = old })
	buildinfo.CnbToken = "t"

	const mainSHA = "0da2d72dade4321fae8a5f0ddc6fbb9bbeea3671"

	client := routedClient(t, func(r *http.Request) (int, string) {
		if strings.Contains(r.URL.Path, "/git/compare/") {
			return http.StatusOK, `{"merge_base_commit":{"sha":"` + mainSHA + `"},"head_commit":{"sha":"` + mainSHA + `"}}`
		}
		return http.StatusOK, `[
			{"tag_commitish":"ca8af7cb07bfe6cdb37d589d52708452dd55c1a5","tag_name":"v0.1.35-rc.7","is_latest":false,"prerelease":true,"draft":false},
			{"tag_commitish":"` + mainSHA + `","tag_name":"v0.1.35","is_latest":false,"prerelease":false,"draft":false}
		]`
	})

	tag, err := FetchLatestTag(client)
	if err != nil {
		t.Fatal(err)
	}

	if tag != "v0.1.35" {
		t.Errorf("tag = %q, want v0.1.35（按 semver 应选正式版）", tag)
	}
	if !HasUpdate(tag) {
		t.Error("v0.1.35-rc.7 应提示升级到 v0.1.35")
	}
}

// CNB 上提交不在 main 的 Release 必须被忽略
func TestFetchLatestTagCNB_RejectsOtherBranches(t *testing.T) {
	withRepoSource(t, "cnb")
	withVersion(t, "v1.0.0")

	old := buildinfo.CnbToken
	t.Cleanup(func() { buildinfo.CnbToken = old })
	buildinfo.CnbToken = "t"

	client := routedClient(t, func(r *http.Request) (int, string) {
		if strings.Contains(r.URL.Path, "/git/compare/") {
			return http.StatusOK, `{"merge_base_commit":{"sha":"base"},"head_commit":{"sha":"other"}}`
		}
		return http.StatusOK, `[
			{"tag_commitish":"dev","tag_name":"v9.9.9","is_latest":true,"prerelease":false,"draft":false},
			{"tag_commitish":"other","tag_name":"v8.8.8","is_latest":false,"prerelease":false,"draft":false},
			{"tag_commitish":"main","tag_name":"v1.9.0","is_latest":false,"prerelease":false,"draft":false}
		]`
	})

	tag, err := FetchLatestTag(client)
	if err != nil {
		t.Fatal(err)
	}

	if tag != "v1.9.0" {
		t.Errorf("tag = %q, want v1.9.0（只接受 main 分支）", tag)
	}
}

func TestFetchLatestTagCNB_Errors(t *testing.T) {
	withRepoSource(t, "cnb")

	old := buildinfo.CnbToken
	t.Cleanup(func() { buildinfo.CnbToken = old })
	buildinfo.CnbToken = "t"

	t.Run("401", func(t *testing.T) {
		_, err := FetchLatestTag(jsonClient(t, http.StatusUnauthorized, `{}`, nil))
		if err == nil || !strings.Contains(err.Error(), "令牌无效或已过期") {
			t.Errorf("err = %v", err)
		}
	})

	t.Run("空发布列表", func(t *testing.T) {
		_, err := FetchLatestTag(jsonClient(t, http.StatusOK, `[]`, nil))
		if err == nil || !strings.Contains(err.Error(), "暂无任何发布版本") {
			t.Errorf("err = %v", err)
		}
	})

	t.Run("非 200", func(t *testing.T) {
		_, err := FetchLatestTag(jsonClient(t, http.StatusInternalServerError, `boom`, nil))
		if err == nil || !strings.Contains(err.Error(), "500") {
			t.Errorf("err = %v", err)
		}
	})
}

func TestIsPrereleaseTag(t *testing.T) {
	t.Parallel()

	tests := []struct {
		tag  string
		want bool
	}{
		{tag: "v1.2.3", want: false},
		{tag: "1.2.3", want: false},
		{tag: "v1.2.3-rc.1", want: true},
		{tag: "1.2.3-beta", want: true},
		{tag: "v1.2.4-pre", want: true},
		{tag: "v1.2.3-nightly.20260101", want: true}, // CI 侧 nightly 渠道，客户端必须一致
		{tag: "v1.2.3-nightly", want: true},
		{tag: "v1.2.3-", want: false}, // 空的预发布段不算
		{tag: "v1.2.3.4-rc1", want: true},
		{tag: "dev", want: false},
		{tag: "nightly-2026", want: false}, // 前缀不是 x.y.z，不当预发布
		{tag: "", want: false},
	}

	for _, tt := range tests {
		if got := isPrereleaseTag(tt.tag); got != tt.want {
			t.Errorf("isPrereleaseTag(%q) = %v, want %v", tt.tag, got, tt.want)
		}
	}
}

func TestDownloadFile_MetadataBypassesRelay(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 元数据文件必须直连，绝不能经过中转域名
		if r.Host != strings.TrimPrefix(srv.URL, "http://") {
			t.Errorf("元数据文件走了中转: %s", r.URL)
		}

		_, _ = w.Write([]byte("abc123  fnmusic-sync.deb\n"))
	}))
	defer srv.Close()

	const name = "SHA256SUMS_test_metadata"
	path, err := DownloadFile(srv.Client(), srv.URL+"/SHA256SUMS", name)
	if err != nil {
		t.Fatalf("DownloadFile: %v", err)
	}

	t.Cleanup(func() { _ = os.Remove(path) })

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(data), "abc123") {
		t.Errorf("内容异常: %q", data)
	}
}

func TestDownloadFile_RelaySuccess(t *testing.T) {
	// 中转地址形如 <relayBase>/<原始URL>，用自定义 Transport 把它重定向到本地 server
	const payload = "relay-ok"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(payload))
	}))
	defer srv.Close()

	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		// 断言确实先走了中转
		if !strings.HasPrefix(r.URL.String(), relayBase) {
			t.Errorf("首次请求未走中转: %s", r.URL)
		}

		return srv.Client().Get(srv.URL)
	})}

	const name = "fnmusic-sync_test_relay_pkg"
	path, err := DownloadFile(client, "https://origin.example/pkg", name)
	if err != nil {
		t.Fatalf("DownloadFile: %v", err)
	}

	t.Cleanup(func() { _ = os.Remove(path) })

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != payload {
		t.Errorf("内容 = %q, want %q", data, payload)
	}
}

func TestDownloadFile_RelayFailsFallsBack(t *testing.T) {
	const payload = "fallback-ok"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(payload))
	}))
	defer srv.Close()

	var attempts []string

	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		u := r.URL.String()
		attempts = append(attempts, u)

		// 中转地址返回 502，触发回退
		if strings.HasPrefix(u, relayBase) {
			return &http.Response{
				StatusCode: http.StatusBadGateway,
				Body:       io.NopCloser(strings.NewReader("relay down")),
				Header:     make(http.Header),
				Request:    r,
			}, nil
		}

		return srv.Client().Get(srv.URL)
	})}

	const name = "fnmusic-sync_test_fallback_pkg"
	path, err := DownloadFile(client, "https://origin.example/pkg", name)
	if err != nil {
		t.Fatalf("DownloadFile 应回退成功: %v", err)
	}

	t.Cleanup(func() { _ = os.Remove(path) })

	if len(attempts) != 2 {
		t.Errorf("请求次数 = %d, want 2（中转 + 回退）: %v", len(attempts), attempts)
	}

	data, _ := os.ReadFile(path)
	if string(data) != payload {
		t.Errorf("内容 = %q, want %q", data, payload)
	}
}

func TestDownloadFile_AllFail(t *testing.T) {
	const name = "fnmusic-sync_test_all_fail_pkg"

	_, err := DownloadFile(errClient(t), "https://origin.example/pkg", name)
	if err == nil {
		t.Fatal("两次都失败时应返回错误")
	}

	if !strings.Contains(err.Error(), "下载失败") {
		t.Errorf("err = %v, want 含「下载失败」", err)
	}
}

func TestDownloadFile_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.NotFound(w, nil)
	}))
	defer srv.Close()

	const name = "fnmusic-sync_test_404_pkg"
	if _, err := DownloadFile(srv.Client(), srv.URL+"/x", name); err == nil {
		t.Error("404 应返回错误")
	}
}

// selectTag 按 SemVer 取最高版本，而不是按接口返回顺序取第一条
func TestSelectTagPicksHighestSemver(t *testing.T) {
	cands := []releaseCandidate{
		{Tag: "v0.1.34"},
		{Tag: "v0.1.35-rc.7", Prerelease: true},
		{Tag: "v0.1.35"},
	}

	if got := selectTag(cands, true); got != "v0.1.35" {
		t.Errorf("selectTag = %q, want v0.1.35", got)
	}
	if got := selectTag(cands, false); got != "v0.1.35" {
		t.Errorf("selectTag(stable) = %q, want v0.1.35", got)
	}
}
