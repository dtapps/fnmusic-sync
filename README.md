# fnmusic-sync

[English](README_EN.md) | 中文

飞牛 OS（fnOS）飞牛音乐的 **Last.fm / ListenBrainz 自动 scrobble 透明代理**。

以 unix socket 接管飞牛音乐（trim-music）的通信链路，解析播放事件并按用户推送 scrobble；官方服务与客户端完全无感，代理退出时自动还原 socket。

<div align="center">

[![CNB 版本](https://cnb.cool/dtapp/fnmusic-sync/-/badge/release)](https://cnb.cool/dtapp/fnmusic-sync/-/badge/release.link) [![CNB Star 数](https://cnb.cool/dtapp/fnmusic-sync/-/badge/star)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB Fork 数](https://cnb.cool/dtapp/fnmusic-sync/-/badge/fork)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB 构建](https://cnb.cool/dtapp/fnmusic-sync/-/badge/git/latest/ci/status/push)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB 覆盖率](https://cnb.cool/dtapp/fnmusic-sync/-/badge/git/latest/testing/unit/coverage)](https://cnb.cool/dtapp/fnmusic-sync/-/insights/unit-test) [![CNB PR 覆盖率](https://cnb.cool/dtapp/fnmusic-sync/-/badge/git/latest/testing/unit/coverage-pr)](https://cnb.cool/dtapp/fnmusic-sync/-/insights/unit-test) ![CNB 下载请求数](https://img.shields.io/endpoint?label=CNB%20下载请求数&url=https%3A%2F%2Fdl-stats.dtapp.net%2Fshields.json%3Fplatform%3Dcnb.cool%26repository%3D%2Fdtapp%2Ffnmusic-sync)

[![CNB 漏洞](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/vulnerability/full/latest)](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/vulnerability/full/latest.link) [![CNB 漏洞差异](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/vulnerability/diff/latest)](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/vulnerability/diff/latest.link) [![CNB 许可证](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/license/full/latest)](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/license/full/latest.link) [![CNB 许可证差异](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/license/diff/latest)](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/license/diff/latest.link) [![CNB SBOM](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/sbom/full/latest)](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/sbom/full/latest.link) [![CNB SBOM 差异](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/sbom/diff/latest)](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/sbom/diff/latest.link)

[![CNB 访问](https://commit.cool/badge/visit/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB 发布频率](https://commit.cool/badge/release/frequency/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB 距离上次发布](https://commit.cool/badge/release/last/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB 发布总数](https://commit.cool/badge/releases/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync/-/releases) [![CNB 仓库年龄](https://commit.cool/badge/age/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB 主要语言](https://commit.cool/badge/language/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB 仓库许可证](https://commit.cool/badge/license/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB 存储用量](https://commit.cool/badge/usage/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB Git 存储](https://commit.cool/badge/usage/git/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB LFS 存储](https://commit.cool/badge/usage/lfs/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync)

[![GitHub 版本](https://img.shields.io/github/v/release/dtapps/fnmusic-sync?style=flat-square)](https://github.com/dtapps/fnmusic-sync/releases) [![GitHub 下载量](https://img.shields.io/github/downloads/dtapps/fnmusic-sync/total?style=flat-square)](https://github.com/dtapps/fnmusic-sync/releases) [![GitHub Star 数](https://img.shields.io/github/stars/dtapps/fnmusic-sync?style=flat-square)](https://github.com/dtapps/fnmusic-sync/stargazers) [![GitHub Fork 数](https://img.shields.io/github/forks/dtapps/fnmusic-sync?style=flat-square)](https://github.com/dtapps/fnmusic-sync/network/members) [![GitHub 许可证](https://img.shields.io/github/license/dtapps/fnmusic-sync?style=flat-square)](LICENSE) [![GitHub 支持平台](https://img.shields.io/badge/platform-macOS%20%7C%20Windows%20%7C%20Linux-007EC6?style=flat-square)](https://github.com/dtapps/fnmusic-sync) [![GitHub 构建](https://img.shields.io/github/actions/workflow/status/dtapps/fnmusic-sync/push.yml?style=flat-square)](https://github.com/dtapps/fnmusic-sync/actions/workflows/push.yml) [![Codecov](https://img.shields.io/codecov/c/github/dtapps/fnmusic-sync?style=flat-square&label=Codecov&logo=codecov)](https://codecov.io/gh/dtapps/fnmusic-sync) [![Coveralls](https://img.shields.io/coveralls/github/dtapps/fnmusic-sync?style=flat-square&label=Coveralls&logo=coveralls)](https://coveralls.io/github/dtapps/fnmusic-sync) ![GitHub 下载请求数](https://img.shields.io/endpoint?label=GitHub%20下载请求数&url=https%3A%2F%2Fdl-stats.dtapp.top%2Fshields.json%3Fplatform%3Dgithub.com%26repository%3D%2Fdtapps%2Ffnmusic-sync)

[![GitHub 访问](https://visitor-badge.laobi.icu/badge?page_id=github/dtapps/fnmusic-sync)](https://github.com/dtapps/fnmusic-sync) [![GitHub 距离上次发布](https://img.shields.io/github/release-date/dtapps/fnmusic-sync)](https://github.com/dtapps/fnmusic-sync) [![GitHub 仓库年龄](https://img.shields.io/github/created-at/dtapps/fnmusic-sync)](https://github.com/dtapps/fnmusic-sync) [![GitHub 主要语言](https://img.shields.io/github/languages/top/dtapps/fnmusic-sync)](https://github.com/dtapps/fnmusic-sync) [![GitHub 存储用量](https://img.shields.io/github/repo-size/dtapps/fnmusic-sync)](https://github.com/dtapps/fnmusic-sync)

</div>

## 特性

- **透明接管**：启动时把官方 socket 改名到 upstream 路径、代理占用原路径，任何退出路径都会还原，不留 502。
- **多用户隔离**：每个飞牛用户用各自的 Last.fm / ListenBrainz 凭证，A 的听歌记录不会推到 B 的账号。
- **Last.fm 授权辅助**：缺 `session_key` 时打印授权链接，浏览器点同意后自动写回配置文件并热加载，无需手填。
- **配置热加载**：改 `config.yaml` 立即生效（用户、凭证、阈值、日志级别），不用重启。
- **日志双写**：同时输出到控制台(stderr)与日志文件 `/var/log/fnmusic-sync/fnmusic-sync.log`，自动切割、gzip 压缩、过期清理。
- **一键安装**：安装脚本自动下载系统安装包、注册 systemd 服务、设置开机自启并启动，无需手动操作。
- **自升级**：`fnmusic-sync self-upgrade` 自动检测系统包管理器（dpkg），下载对应安装包并安装，升级后自动重启服务。
- **ListenBrainz 推荐/统计歌单同步**：自动同步 ListenBrainz 的 daily_jams、weekly_jams、weekly_exploration、year_discoveries、year_missed 推荐歌单，以及基于收听统计的 top_recordings（最常听）、recently_played（最近在听）到飞牛音乐。
- **Last.fm 智能歌单同步**：基于 scrobble 数据自动生成 top_tracks（最常听）、loved_tracks（红心收藏）、recent_tracks（最近播放）、weekly_charts（本周榜单）歌单。
- **匿名使用统计**：可选且默认关闭，仅上报匿名的启动 / 升级事件（PostHog），fpk 版可在 Web UI 开关。

## 匿名使用统计（PostHog）

内置可选的匿名使用统计（**默认关闭**）：fpk 版在 Web UI「全局设置 → 匿名使用统计」开启；非 fpk 版把 `config.yaml` 的 `analytics.enabled` 改为 `true`（热加载生效）。用于了解版本分布与升级情况，**仅上报下列匿名数据，不采集任何用户信息或音乐数据**：

- **匿名设备标识**：由机器指纹经 HMAC 单向派生的不可逆随机 ID，用于区分独立设备；不保存在应用数据里。
- **地理位置（粗粒度）**：PostHog 按上报请求的来源 IP 做 GeoIP 归属（国家 / 地区 / 城市），不含精确坐标。
- **应用标识（app_name）**：固定为 `fnmusic-sync`，用于在同一 PostHog 实例区分不同应用 / 构建。

| 事件               | 触发时机           | 附带属性（均非敏感） |
|--------------------|--------------------|----------------------|
| `app_started`      | 每次启动           | 版本、渠道           |
| `update_installed` | fpk 版触发在线升级 | 原版本、目标版本     |

说明：

- 关闭开关后立即停止上报并断开连接；开发构建（版本号 `dev`）、未注入 `PosthogToken` 的构建均不会上报。
- 数据经 PostHog（`https://us.i.posthog.com`）上报。

## 工作原理

```text
nginx(www-data) ──▶ /var/run/trim_music.socket          ← 本代理
                          │
                          └──▶ /var/run/trim_music_upstream.socket   ← 官方 trim-music
```

socket 绑定在 inode 上，用 `os.Rename`（mv）改名后官方后端仍能在新路径继续 accept；代理在原路径监听并原样转发（保留原始 `Host`，请求/响应头与流式响应都透传），同时旁路解析播放事件做 scrobble。

## 默认路径

| 用途                 | 传统安装                                 | fpk 安装                                     |
|----------------------|------------------------------------------|----------------------------------------------|
| 二进制               | `/usr/bin/fnmusic-sync`                  | `/var/apps/fnmusic-sync/target/fnmusic-sync` |
| 配置文件             | `/etc/fnmusic-sync/config.yaml`          | `$TRIM_PKGETC/config.yaml`                   |
| 数据库（运营状态）   | `/var/lib/fnmusic-sync/state.db`         | `$TRIM_PKGVAR/state.db`                      |
| 数据库（MBID 数据）  | `/var/lib/fnmusic-sync/data.db`          | `$TRIM_PKGVAR/data.db`                       |
| 日志文件             | `/var/log/fnmusic-sync/fnmusic-sync.log` | `$TRIM_PKGVAR/logs/fnmusic-sync.log`         |
| 代理监听 socket      | `/var/run/trim_music.socket`             | 同左                                         |
| 官方 upstream socket | `/var/run/trim_music_upstream.socket`    | 同左                                         |

> fpk 模式下路径由飞牛 fnOS 环境变量（`TRIM_APPDEST`、`TRIM_PKGETC`、`TRIM_PKGVAR` 等）决定，程序启动时自动检测。

## 文档

完整文档在 [`docs/`](docs/README.md)，按「运行机制 / 参考手册 / 开发运维」组织：

| 主题                         | 文档                                                  |
|------------------------------|-------------------------------------------------------|
| 架构、socket 接管与转发机制  | [架构与运行原理](docs/architecture.md)                |
| 播放事件解析与 scrobble 判定 | [播放事件与 scrobble 判定](docs/scrobble-pipeline.md) |
| 歌单同步与 MBID 匹配         | [歌单同步机制](docs/playlist-sync.md)                 |
| 配置项全量与热加载边界       | [配置参考](docs/configuration.md)                     |
| 命令、flag、服务管理         | [命令行](docs/cli.md)                                 |
| Web UI HTTP 接口             | [Web UI API](docs/webui-api.md)                       |
| 数据库表结构与 sqlc          | [数据库结构](docs/database.md)                        |
| 本地开发与构建               | [开发指南](docs/development.md)                       |
| 安装、升级、回滚、监控       | [部署与运维](docs/deployment.md)                      |
| 症状驱动的排障手册           | [故障排查](docs/troubleshooting.md)                   |
| 提交规范与 CI 门禁           | [贡献指南](docs/contributing.md)                      |

仓库根目录还有三份通用文件：[更新日志](CHANGELOG.md)、[贡献指南](CONTRIBUTING.md)（最短路径版）、[安全策略](SECURITY.md)（含威胁模型与加固建议）。

## 快速开始

### 安装（自动注册服务 + 开机自启）

```bash
curl -fsSL https://cnb.cool/dtapp/fnmusic-sync/-/git/raw/main/scripts/install.sh | sudo sh
```

脚本会自动完成：检测包管理器 → 下载 deb 安装包 → 安装 → 注册 systemd 服务 → 设置开机自启 → 启动服务。配置文件由程序首次启动时自动生成。

### 升级

```bash
# 方式一：已安装二进制，直接自升级（自动下载安装包并重启服务）
sudo fnmusic-sync self-upgrade

# 方式二：用安装脚本升级
curl -fsSL https://cnb.cool/dtapp/fnmusic-sync/-/git/raw/main/scripts/install.sh | sudo sh -s -- upgrade

# 指定版本
sudo sh install.sh upgrade --version vX.Y.Z
```

升级不会覆盖 `/etc/fnmusic-sync/config.yaml`，升级后服务自动重启加载新版本。

### 卸载

```bash
# 方式一：安装脚本卸载（自动停止并移除服务）
curl -fsSL https://cnb.cool/dtapp/fnmusic-sync/-/git/raw/main/scripts/install.sh | sudo sh -s -- uninstall

# 方式二：包管理器卸载（卸载前自动停止并移除服务）
sudo apt remove fnmusic-sync          # deb 系（Debian/Ubuntu）

# 连配置、日志、状态一起删除：
sudo sh install.sh uninstall --purge
# 或：sudo apt purge fnmusic-sync
```

### 其他安装方式

<details>
<summary>飞牛 fnOS 应用中心（fpk）</summary>

从 Release 附件下载对应架构的 fpk（`linux-amd64` 对应 x86 设备、`linux-arm64` 对应 arm 设备），在飞牛应用中心手动安装。

fpk 安装包以专用包用户 `fnmusic-sync` 运行：进程以 root 启动仅为接管官方 socket（`/var/run` 下的 mv / bind 需要特权），在对外提供服务（Web UI / 代理 / 后台任务）前即降权到包用户，长期运行的 Web 服务与后台监听均以非 root 身份运行，符合 fnOS 上架权限要求。

</details>

<details>
<summary>手动下载 deb</summary>

从 Release 附件下载对应架构的包安装（包内 postinstall 脚本自动创建目录、注册服务并启动）：

```bash
sudo dpkg -i FnMusicSync-<pkgversion>-linux-amd64.deb     # Debian / Ubuntu（文件名见附件，如 0.1.32）
```

</details>

<details>
<summary>源码构建</summary>

```bash
make goreleaser-snapshot    # 快照构建，产物在 dist/（无需 tag）
make goreleaser-release     # 按当前 tag 构建到 dist/（CI 传 GORELEASER_CURRENT_TAG）
```

构建/发布矩阵：**amd64 / arm64**（CI 打 Release 时交叉编译并上传附件）。

</details>

## 服务管理

安装后服务已自动注册并启动，日常使用 `systemctl` 管理即可：

```bash
systemctl status fnmusic-sync          # 查看状态
systemctl restart fnmusic-sync         # 重启
systemctl stop fnmusic-sync            # 停止
journalctl -u fnmusic-sync -f          # 查看实时日志
```

前台运行（无 systemd 或手动调试）：

```bash
sudo fnmusic-sync                       # 前台运行
sudo nohup fnmusic-sync >/dev/null 2>&1 &   # 后台常驻
```

> 配置、状态、日志路径由运行模式自动决定，无需手动指定参数。

⚠️ 不要在应用中心重启飞牛音乐：trim-music 重启会 unlink 并重新绑定原路径，代理被旁路，需重启代理重新接管。

## 命令行

```bash
fnmusic-sync version          # 查看版本、Git 提交、构建时间
fnmusic-sync --check          # 体检：socket 归属/权限/连通性，不接管
fnmusic-sync sockets          # 只打印两个 socket 的归属/权限/属主/PID 与结论
fnmusic-sync --debug          # 前台运行 + 请求/响应详细日志
fnmusic-sync self-upgrade     # 升级到仓库最新版本（需 sudo）
fnmusic-sync service status   # 查看服务运行状态（等价 systemctl status）
fnmusic-sync service restart  # 重启服务（等价 systemctl restart）
fnmusic-sync service stop     # 停止服务
sudo fnmusic-sync service debug    # 开启 debug 模式并重启服务
sudo fnmusic-sync service nodebug  # 关闭 debug 模式并重启服务
```

| 子命令                               | 说明                                                                  |
|--------------------------------------|-----------------------------------------------------------------------|
| `version`                            | 打印版本、Git 提交、构建时间、Go 版本、平台、配置/状态/日志路径       |
| `sockets`                            | 打印代理 socket 与 upstream socket 的归属、权限、属主、PID 与结论     |
| `self-upgrade`                       | 升级自身到仓库最新版本（自动检测包管理器，下载 deb 安装并重启服务）   |
| `service install`                    | 安装系统服务（systemd，需 root）——安装脚本已自动执行                  |
| `service uninstall`                  | 卸载系统服务（需 root）——卸载脚本已自动执行                           |
| `service start` / `stop` / `restart` | 启停服务                                                              |
| `service status`                     | 查看运行状态                                                          |
| `service debug`                      | 开启 debug 模式（修改 ExecStart 加 --debug，daemon-reload + restart） |
| `service nodebug`                    | 关闭 debug 模式（移除 --debug，daemon-reload + restart）              |

| 参数              | 默认值  | 说明                                                               |
|-------------------|---------|--------------------------------------------------------------------|
| `--upstream-wait` | `30s`   | 等待官方后端就绪超时；注意 `server.upstream_wait` 会覆盖它（见下） |
| `--check`         | `false` | 只体检，不接管                                                     |
| `--debug`         | `false` | 开启抓包/请求明细日志与 goroutine 监视器，不改日志级别             |

> `server.upstream_wait` 始终有值（默认 `30s`），加载配置时会无条件覆盖 `--upstream-wait`，因此该 flag 目前实际不生效 —— 要改等待时间请改配置文件。细节见 [命令行](docs/cli.md)。

## 配置

配置文件默认 `/etc/fnmusic-sync/config.yaml`，路径由运行模式自动决定（fpk 模式下使用飞牛 fnOS 环境变量 `TRIM_PKGETC`）。修改后**自动热加载**，无需重启。

```yaml
server:
  socket_mode: 0 # 0 = 沿用官方 socket 权限（至少 0666）
  upstream_wait: 30s # 启动时等待官方后端就绪的超时

users:
  admin: # key 必须与飞牛 /user/me 返回的用户名一致
    lastfm:
      enabled: false
      api_key: ""
      api_secret: ""
      session_key: "" # 留空时启动会打印授权链接，点同意后自动写回并生效
      username: "" # Last.fm 用户名（授权后自动写回）
      playlist: # Last.fm 智能歌单同步（基于 scrobble 数据）
        top_tracks:
          enabled: false
          name: "LF {period} 最常听"
          period: overall # 7day/1month/3month/6month/12month/overall
          limit: 50
        loved_tracks:
          enabled: false
          name: "LF 红心收藏"
          limit: 50
        recent_tracks:
          enabled: false
          name: "LF 最近播放"
          limit: 50
    listenbrainz:
      enabled: false
      token: "" # ListenBrainz 用户 Token
      username: "" # 歌单同步时必填（留空时自动获取并写回）
      playlist:
        daily_jams:
          enabled: false
          name: "LB 每日推荐"
          limit: 50 # 0=不限制
        weekly_jams:
          enabled: false
          name: "LB 每周推荐"
          limit: 50
        weekly_exploration:
          enabled: false
          name: "LB 每周探索"
          limit: 50
        year_discoveries:
          enabled: false
          name: "LB {year} 年度发现" # {year} 自动替换
          limit: 50
        year_missed:
          enabled: false
          name: "LB {year} 年度遗珠"
          limit: 50

playback:
  scrobble_threshold: auto # auto / 30s / 2m / 50% / off

playlist:
  enabled: true # 歌单同步总开关
  sync_interval: 30m # 同步间隔

logging:
  level: info # info / debug / warn / error
  max_size: 3 # 单文件超过 3MB 自动切割（0 = 不按大小切割）
  max_backups: 5 # 只保留最近 5 份历史日志（0 = 不限份数）
  max_age: 7 # 历史日志保留 7 天（0 = 不按时间过期）
  compress: true # 历史日志自动 gzip 压缩（.gz）

analytics:
  enabled: false # 匿名使用统计（PostHog），默认关闭
```

| 段                                                      | 说明                                                                                                                                          |
|---------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------|
| `server`                                                | socket 路径固定不可配；`socket_mode` 控制 socket 权限，`upstream_wait` 控制等待官方后端超时                                                   |
| `users`                                                 | 按飞牛用户名隔离的推送凭证，可配多个用户                                                                                                      |
| `playback.scrobble_threshold`                           | `auto`=听满 min(时长/2, 4min)（Last.fm 规则）；`30s`/`2m`=固定时长；`50%`=按比例；`off`=收到播放即推（不建议日常用）                          |
| `playlist`                                              | 歌单同步总开关与间隔                                                                                                                          |
| `users.<name>.lastfm.playlist`                          | Last.fm 智能歌单同步（top_tracks / loved_tracks / recent_tracks / weekly_charts）                                                             |
| `users.<name>.listenbrainz.playlist`                    | ListenBrainz 推荐/统计歌单同步                                                                                                                |
| `users.<name>.listenbrainz.playlist.daily_jams`         | 每日推荐歌单，需在 ListenBrainz 关注 [troi-bot](https://listenbrainz.org/user/troi-bot/)                                                      |
| `users.<name>.listenbrainz.playlist.weekly_jams`        | 每周推荐歌单                                                                                                                                  |
| `users.<name>.listenbrainz.playlist.weekly_exploration` | 每周探索歌单（发现新音乐）                                                                                                                    |
| `users.<name>.listenbrainz.playlist.year_discoveries`   | 年度发现歌单（{year} 自动替换）                                                                                                               |
| `users.<name>.listenbrainz.playlist.year_missed`        | 年度遗珠歌单（{year} 自动替换）                                                                                                               |
| `users.<name>.listenbrainz.playlist.top_recordings`     | 最常听录音歌单（基于 ListenBrainz 收听统计），可选 `range`：week/month/quarter/half_year/year/all_time/this_year，默认 all_time               |
| `users.<name>.listenbrainz.playlist.recently_played`    | 最近在听歌单（基于 ListenBrainz listens 收听记录）                                                                                            |
| `users.<name>.lastfm.playlist.weekly_charts`            | 本周曲目榜单（Last.fm weeklytrackchart）                                                                                                      |
| `logging`                                               | 日志级别与轮转策略（切割大小、保留份数、过期天数、是否压缩）。日志路径固定为 `/var/log/fnmusic-sync/fnmusic-sync.log`，**目录与文件名不可配** |
| `analytics.enabled`                                     | 匿名使用统计开关（PostHog），默认关闭；fpk 版也可在 Web UI「全局设置」中修改                                                                  |

### Last.fm 授权

1. `users.<名字>.lastfm` 填 `enabled: true` + `api_key` + `api_secret`，`session_key` 留空；
2. 启动程序，日志里会出现授权链接： `Last.fm 需要授权，请在浏览器打开以下链接并点击同意`；
3. 浏览器点「同意」后，程序自动把 `session_key` 和 `username` 写回配置文件并热加载生效（180 秒轮询，超时重启程序可重试）。

ListenBrainz 只需填 `token`，`username` 留空时自动获取并写回。

### ListenBrainz 推荐歌单同步

支持将 ListenBrainz 的推荐歌单同步到飞牛音乐，按用户独立配置。

| 歌单类型             | 说明                                      | 特殊要求                                                                       |
|----------------------|-------------------------------------------|--------------------------------------------------------------------------------|
| `daily_jams`         | 每日推荐                                  | 需在 ListenBrainz 上关注 [`troi-bot`](https://listenbrainz.org/user/troi-bot/) |
| `weekly_jams`        | 每周推荐                                  | 无                                                                             |
| `weekly_exploration` | 每周探索（发现新音乐）                    | 无                                                                             |
| `year_discoveries`   | 年度发现歌单                              | 无（ListenBrainz 每年自动生成）                                                |
| `year_missed`        | 年度遗珠歌单                              | 无（ListenBrainz 每年自动生成）                                                |
| `top_recordings`     | 最常听录音（基于收听统计）                | 可选 `range`（week/month/quarter/half_year/year/all_time/this_year）           |
| `recently_played`    | 最近在听（ListenBrainz listens 收听记录） | 无                                                                             |

**开启条件：**

1. **ListenBrainz 用户名**：必须填写 `users.<名字>.listenbrainz.username`
2. **关注 troi-bot**（daily-jams 必须）：在 ListenBrainz 上关注 [`troi-bot`](https://listenbrainz.org/user/troi-bot/) 机器人，它会基于你的听歌历史生成推荐
3. **曲库里有对应歌曲**：曲目按「录音 MBID → 艺人名+曲名 → 仅曲名」的顺序匹配， 推荐曲名里的括号附注（如 `不将就 (Can't Bear It)`）会自动截断后再次比对， 因此**不强要求音乐文件带 MBID 标签**
4. **启用歌单同步**：在 `playlist.enabled: true` 且用户配置中开启对应的歌单类型

**配置示例：**

```yaml
playlist:
  enabled: true # 歌单同步总开关
  sync_interval: 30m

users:
  admin:
    listenbrainz:
      enabled: true
      token: "your-token"
      username: "your-listenbrainz-username" # 留空时自动获取并写回
      playlist:
        daily_jams:
          enabled: true
          name: "LB 每日推荐"
          limit: 50
        weekly_jams:
          enabled: true
          name: "LB 每周推荐"
          limit: 50
        weekly_exploration:
          enabled: true
          name: "LB 每周探索"
          limit: 50
        year_discoveries:
          enabled: true
          name: "LB {year} 年度发现"
          limit: 50
        year_missed:
          enabled: true
          name: "LB {year} 年度遗珠"
          limit: 50
```

> ⚠️ **注意**：歌单同步从 ListenBrainz 的 `createdfor` 接口取"分享给你的"推荐歌单（daily-jams / weekly-jams / weekly-exploration，取最新一期）， 再按「录音 MBID → 艺人名+曲名 → 仅曲名」在飞牛音乐库中匹配，只**增量添加**缺失的曲目，重复同步不会把歌单撑大。 每轮同步会在日志里打印匹配数与未匹配示例，便于排查命中率。

## 日志

- 同时写**控制台(stderr)**与**日志文件**，格式一致（`log/slog` text）。
- 路径固定：**`/var/log/fnmusic-sync/fnmusic-sync.log`**（目录与文件名写在代码常量里，配置文件不提供 `dir`/`file` 选项）。
- **自动轮转**（lumberjack）：单文件超过 `logging.max_size` MB 就切割，历史文件自动 gzip 压缩（`.gz`），超过 `logging.max_backups` 份或 `logging.max_age` 天的自动删除。
- 目录不可写时打印 WARN 并降级为仅控制台，不会导致启动失败。
- `--debug`（或环境变量 `wizard_debug=1`）开启的是抓包/请求明细日志（`capture.log`、`lastfm.log`、`listenbrainz.log`、`feiniu.log`）与 goroutine 监视器，**不改变** slog 级别；主日志级别只由 `logging.level` 决定，可热加载调整。详见 [命令行](docs/cli.md)。

## 检查与排障

```bash
fnmusic-sync --check
curl -s --unix-socket /var/run/trim_music.socket http://localhost/_ext/healthz
# {"ok":true,"upstream":"ok",...}
ls -l /var/run/trim_music*.socket      # 两个都应为 srw-rw-rw-
tail -f /var/log/fnmusic-sync/fnmusic-sync.log
```

| 现象                      | 原因与处理                                                                                                             |
|---------------------------|------------------------------------------------------------------------------------------------------------------------|
| 飞牛音乐 502              | socket 权限不足：nginx 以 `www-data` 运行，代理 socket 必须允许 other 访问（`socket_mode: 0` 继承官方权限，至少 0666） |
| 代理收不到任何请求        | 官方后端重启后重新绑定了原路径，重启代理重新接管                                                                       |
| scrobble 不推送           | 用户名 key 与飞牛 `/user/me` 返回不一致、凭证未填全、或进度未到阈值（先用 `30s` 验证）                                 |
| Last.fm 401 INVALID TOKEN | token 失效，重新登录飞牛或重新走授权流程                                                                               |
| 日志里只有控制台没有文件  | 日志目录不可写，看启动时的 WARN                                                                                        |

## 构建与发布

```bash
make goreleaser-check              # 校验 .goreleaser.yaml
make goreleaser-snapshot           # 快照构建到 dist/（无需 tag）
make goreleaser-release            # 发布构建到 dist/（CI 传 GORELEASER_CURRENT_TAG=<tag>）
make goreleaser-linux-release      # 从原配置筛选 Linux amd64/arm64
make goreleaser-non-linux-release  # 从原配置筛选 Darwin/Windows amd64/arm64，无 deb/fpk 成品
make goreleaser-linux-arm64-release  # 从原配置筛选 Linux arm64
make goreleaser-linux-amd64-release  # 从原配置筛选 Linux amd64
```

构建与打包全部由 GoReleaser（`dist/`）完成：tar.gz、deb、fpk 各两架构。CNB / GitHub 两个平台的 Release 会上传 tar.gz/deb/fpk 与 `SHA256SUMS`（fpk 的中间 tar.gz 除外）。版本号由 tag 决定，通过 `-ldflags -X` 注入到 `internal/buildinfo` 包，所以 `fnmusic-sync version` 能显示真实版本；本地 `go build` 不带 ldflags 时显示为 `dev`。

四个平台目标只筛选 `.goreleaser.yaml` 中显式声明的 `goos/goarch`；任一 build 缺少字段或没有匹配平台时会报错，不会自动补充平台。

CI（CNB / GitHub 两个平台的 release 流水线共用 `scripts/ci/render-release-body.sh`）按定时或手动触发构建并发布 Release，正文含发布信息表、下载表、`SHA256SUMS` 校验说明与按渠道对比的更新内容。CNB 每天北京时间 0 点、GitHub 每天 UTC 0 点构建 nightly。**预发布只由版本号后缀决定**（`v1.2.3-rc.1` / `-beta.1` / `-alpha.1` / `-nightly.20260101`），流水线只有一个版本号入参，没有预发布开关。

## 目录结构

```text
cmd/fnmusic-sync/     主程序（main.go / root_cmd.go / runtime.go / setup.go / check.go / auth.go / logging.go / cmd_service.go / cmd_upgrade.go / cmd_sockets.go / version.go / webui_*.go）
cmd/frontend/         Web UI 前端源码（Svelte + Vite），构建产物内嵌到 internal/webui/www
internal/buildinfo/   构建信息（版本号等，由 Makefile -ldflags 注入）
internal/config/      配置加载、热加载、默认配置生成与回写
internal/db/          运营状态库 state.db（run_status / users / playback_log / sync_log，sqlc 生成）
internal/datadb/      MBID 数据库 data.db（track_mbid_map，sqlc 生成）
internal/feiniu/      飞牛音乐 API 客户端（曲目索引、歌单管理、封面）
internal/lastfm/      Last.fm 客户端（签名、scrobble、授权、歌单读取）
internal/listenbrainz/ ListenBrainz 客户端（submit-listens、歌单与统计）
internal/mbid/        MBID 解析与本地标签扫描、MusicBrainz 查询
internal/model/       共享数据模型（Track 等）
internal/playback/    播放事件解析、播放会话、scrobble 判定、用户识别
internal/playlist/    Last.fm / ListenBrainz 歌单同步服务
internal/proxy/       socket 接管与还原、HTTP 反向代理、旁路捕获、健康检查
internal/reqlog/      请求日志记录器
internal/safego/      带 recover 的 goroutine 封装
internal/scrobbler/   scrobble 接口与类型定义（实现分布在 lastfm / listenbrainz）
internal/strutil/     字符串工具
internal/updater/     自升级（版本检查、安装包下载与安装）
internal/webui/       Web 配置界面与 HTTP API（fpk 模式，统一网关）
configs/              配置示例
scripts/              install.sh（安装/升级/卸载）+ postinstall.sh + preremove.sh
fpkg/                 飞牛 fnOS 应用包（fpk）源码
docs/                 文档（入口 docs/README.md）
```

## 规划中（考虑开发的歌单源）

以下功能仍在评估，尚未实现：

- **B 类：返回的是专辑/艺人，需额外"展开为曲目"一步（实现成本高、收益一般）**
  - ListenBrainz `top_releases`（最常听专辑）→ 展开为专辑下曲目
  - ListenBrainz `top_artists`（最常听艺人）→ 取每位艺人代表曲
  - Last.fm `top_albums` / `top_artists`（最常听专辑/艺人）→ 展开为曲目
- **A 类：实现成本偏高或价值一般，暂搁置**
  - ListenBrainz `recommendations`（相似用户推荐）—— 仅返回 recording MBID，需额外解析曲名，体验依赖 MBID 曲库
  - Last.fm `friends` 最近在听 —— 需逐个好友拉取，N+1 调用
  - Last.fm `neighbours` 热歌 —— 需逐个邻居拉取，N+1 调用

## 仓库

| 平台    | 地址                                   |
|---------|----------------------------------------|
| CNB     | https://cnb.cool/dtapp/fnmusic-sync    |
| GitHub  | https://github.com/dtapps/fnmusic-sync |
| GitLab  | https://gitlab.com/dtapps/fnmusic-sync |
| Gitee   | https://gitee.com/dtapps/fnmusic-sync  |
| GitCode | https://gitcode.com/dtapp/fnmusic-sync |

## 许可证

见 [LICENSE](LICENSE) 文件。

## Star 走势

<details>
<summary><b>点击展开查看图表</b></summary>

**CNB**

[![CNB Star 走势](https://commit.cool/stars/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync)

**GitHub**

[![Star 走势](https://api.star-history.com/chart?repos=dtapps/fnmusic-sync&type=date&legend=top-left)](https://www.star-history.com/?repos=dtapps%2Ffnmusic-sync&type=date&legend=top-left)

</details>

## 下载量统计图

<details>
<summary><b>点击展开查看图表</b></summary>

[![下载量统计图](https://release-monitor.com/chart/dtapps/fnmusic-sync.svg?stable=5)](https://release-monitor.com/#/dtapps/fnmusic-sync)

</details>
