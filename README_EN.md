# fnmusic-sync

English | [中文](README.md)

A **transparent proxy for Last.fm / ListenBrainz auto-scrobbling** on the fnOS (飞牛 OS) Feiniu Music (trim-music) app.

It takes over Feiniu Music's (trim-music) communication link via a unix socket, parses playback events and pushes scrobbles per user. Neither the official service nor the client notices anything — the proxy automatically restores the socket on exit.

<div align="center">

[![CNB Release](https://cnb.cool/dtapp/fnmusic-sync/-/badge/release)](https://cnb.cool/dtapp/fnmusic-sync/-/badge/release.link) [![CNB Stars](https://cnb.cool/dtapp/fnmusic-sync/-/badge/star)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB Forks](https://cnb.cool/dtapp/fnmusic-sync/-/badge/fork)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB Build](https://cnb.cool/dtapp/fnmusic-sync/-/badge/git/latest/ci/status/push)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB Coverage](https://cnb.cool/dtapp/fnmusic-sync/-/badge/git/latest/testing/unit/coverage)](https://cnb.cool/dtapp/fnmusic-sync/-/insights/unit-test) [![CNB PR Coverage](https://cnb.cool/dtapp/fnmusic-sync/-/badge/git/latest/testing/unit/coverage-pr)](https://cnb.cool/dtapp/fnmusic-sync/-/insights/unit-test) ![CNB Download Requests](https://img.shields.io/endpoint?label=CNB%20Download%20Requests&url=https%3A%2F%2Fdl-stats.dtapp.net%2Fshields.json%3Fplatform%3Dcnb.cool%26repository%3D%2Fdtapp%2Ffnmusic-sync)

[![CNB Vulnerability](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/vulnerability/full/latest)](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/vulnerability/full/latest.link) [![CNB Vulnerability Diff](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/vulnerability/diff/latest)](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/vulnerability/diff/latest.link) [![CNB License](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/license/full/latest)](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/license/full/latest.link) [![CNB License Diff](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/license/diff/latest)](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/license/diff/latest.link) [![CNB SBOM](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/sbom/full/latest)](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/sbom/full/latest.link) [![CNB SBOM Diff](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/sbom/diff/latest)](https://cnb.cool/dtapp/fnmusic-sync/-/badge/security/sbom/diff/latest.link)

[![CNB Visit](https://commit.cool/badge/visit/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB Release Frequency](https://commit.cool/badge/release/frequency/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB Last Release](https://commit.cool/badge/release/last/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB Total Releases](https://commit.cool/badge/releases/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync/-/releases) [![CNB Repo Age](https://commit.cool/badge/age/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB Language](https://commit.cool/badge/language/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB Repo License](https://commit.cool/badge/license/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB Storage Usage](https://commit.cool/badge/usage/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB Git Usage](https://commit.cool/badge/usage/git/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync) [![CNB LFS Usage](https://commit.cool/badge/usage/lfs/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync)

[![GitHub Release](https://img.shields.io/github/v/release/dtapps/fnmusic-sync?style=flat-square)](https://github.com/dtapps/fnmusic-sync/releases) [![GitHub Downloads](https://img.shields.io/github/downloads/dtapps/fnmusic-sync/total?style=flat-square)](https://github.com/dtapps/fnmusic-sync/releases) [![GitHub Stars](https://img.shields.io/github/stars/dtapps/fnmusic-sync?style=flat-square)](https://github.com/dtapps/fnmusic-sync/stargazers) [![GitHub Forks](https://img.shields.io/github/forks/dtapps/fnmusic-sync?style=flat-square)](https://github.com/dtapps/fnmusic-sync/network/members) [![GitHub License](https://img.shields.io/github/license/dtapps/fnmusic-sync?style=flat-square)](LICENSE) [![GitHub Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Windows%20%7C%20Linux-007EC6?style=flat-square)](https://github.com/dtapps/fnmusic-sync) [![GitHub Build](https://img.shields.io/github/actions/workflow/status/dtapps/fnmusic-sync/push.yml?style=flat-square)](https://github.com/dtapps/fnmusic-sync/actions/workflows/push.yml) [![Codecov](https://img.shields.io/codecov/c/github/dtapps/fnmusic-sync?style=flat-square&label=Codecov&logo=codecov)](https://codecov.io/gh/dtapps/fnmusic-sync) [![Coveralls](https://img.shields.io/coveralls/github/dtapps/fnmusic-sync?style=flat-square&label=Coveralls&logo=coveralls)](https://coveralls.io/github/dtapps/fnmusic-sync) ![GitHub Download Requests](https://img.shields.io/endpoint?label=GitHub%20Download%20Requests&url=https%3A%2F%2Fdl-stats.dtapp.top%2Fshields.json%3Fplatform%3Dgithub.com%26repository%3D%2Fdtapps%2Ffnmusic-sync)

[![GitHub Visit](https://visitor-badge.laobi.icu/badge?page_id=github/dtapps/fnmusic-sync)](https://github.com/dtapps/fnmusic-sync) [![GitHub Last Release](https://img.shields.io/github/release-date/dtapps/fnmusic-sync)](https://github.com/dtapps/fnmusic-sync) [![GitHub Repo Age](https://img.shields.io/github/created-at/dtapps/fnmusic-sync)](https://github.com/dtapps/fnmusic-sync) [![GitHub Language](https://img.shields.io/github/languages/top/dtapps/fnmusic-sync)](https://github.com/dtapps/fnmusic-sync) [![GitHub Repo Size](https://img.shields.io/github/repo-size/dtapps/fnmusic-sync)](https://github.com/dtapps/fnmusic-sync)

</div>

## Features

- **Transparent takeover**: On startup it renames the official socket to the upstream path and binds the proxy to the original path. Every exit path restores it, leaving no 502.
- **Multi-user isolation**: Each Feiniu user uses their own Last.fm / ListenBrainz credentials, so user A's listening history is never pushed to user B's account.
- **Last.fm auth helper**: When `session_key` is missing, it prints an authorization link; once you approve it in the browser, the key is written back to the config file automatically and hot-reloaded — no manual entry needed.
- **Config hot-reload**: Changes to `config.yaml` take effect immediately (users, credentials, thresholds, log level) — no restart required.
- **Dual log output**: Simultaneously writes to the console (stderr) and the log file `/var/log/fnmusic-sync/fnmusic-sync.log`, with automatic rotation, gzip compression and expiry cleanup.
- **One-click install**: The install script auto-downloads the system package, registers the systemd service, enables boot-time autostart and starts it — no manual steps.
- **Self-upgrade**: `fnmusic-sync self-upgrade` auto-detects the system package manager (dpkg), downloads the matching package and installs it, then auto-restarts the service after upgrade.
- **ListenBrainz recommended/stats-playlist sync**: Auto-syncs ListenBrainz's daily_jams, weekly_jams, weekly_exploration, year_discoveries and year_missed recommended playlists, plus the listening-stats-based top_recordings (most played) and recently_played (recently listened) to Feiniu Music.
- **Last.fm smart-playlist sync**: Auto-generates top_tracks (most played), loved_tracks (red-heart favorites) and recent_tracks (recently played) playlists based on scrobble data.
- **Anonymous usage analytics**: Optional and off by default; reports only anonymous startup / update events (PostHog). The fpk build exposes a toggle in the Web UI.

## Anonymous Usage Analytics (PostHog)

Optional anonymous usage analytics are built in (**off by default**): the fpk build can enable it in the Web UI under "Global Settings → Anonymous Usage Analytics"; non-fpk builds set `analytics.enabled` to `true` in `config.yaml` (hot-reloaded). It is used to understand version distribution and upgrade adoption, and **only the anonymous data below is reported — no user information or music data is collected**:

- **Anonymous device ID**: An irreversible random ID derived from the machine fingerprint via one-way HMAC, used to distinguish devices; it is not stored in the app's data.
- **Coarse geolocation**: PostHog derives country / region / city from the request source IP for GeoIP attribution; no precise coordinates.
- **App identifier (app_name)**: Fixed to `fnmusic-sync`, used to distinguish apps / builds within the same PostHog instance.

| Event              | When it fires              | Properties (all non-sensitive) |
|--------------------|----------------------------|--------------------------------|
| `app_started`      | Every startup              | Version, channel               |
| `update_installed` | fpk build triggers upgrade | From version, to version       |

Notes:

- Turning the switch off immediately stops reporting and disconnects; development builds (version `dev`) and builds without an injected `PosthogToken` never report.
- Data is reported to PostHog (`https://us.i.posthog.com`).

## How it works

```text
nginx(www-data) ──▶ /var/run/trim_music.socket          ← this proxy
                          │
                          └──▶ /var/run/trim_music_upstream.socket   ← official trim-music
```

A socket is bound to an inode. After renaming with `os.Rename` (mv), the official backend keeps accepting on the new path; the proxy listens on the original path and forwards verbatim (preserving the original `Host`, with request/response headers and streaming responses passed through), while snooping playback events on the side to scrobble.

## Default paths

| Purpose                  | Traditional install                      | fpk install                                  |
|--------------------------|------------------------------------------|----------------------------------------------|
| Binary                   | `/usr/bin/fnmusic-sync`                  | `/var/apps/fnmusic-sync/target/fnmusic-sync` |
| Config file              | `/etc/fnmusic-sync/config.yaml`          | `$TRIM_PKGETC/config.yaml`                   |
| Database (state)         | `/var/lib/fnmusic-sync/state.db`         | `$TRIM_PKGVAR/state.db`                      |
| Database (MBID data)     | `/var/lib/fnmusic-sync/data.db`          | `$TRIM_PKGVAR/data.db`                       |
| Log file                 | `/var/log/fnmusic-sync/fnmusic-sync.log` | `$TRIM_PKGVAR/logs/fnmusic-sync.log`         |
| Proxy listen socket      | `/var/run/trim_music.socket`             | same as left                                 |
| Official upstream socket | `/var/run/trim_music_upstream.socket`    | same as left                                 |

> In fpk mode, paths are determined by fnOS environment variables (`TRIM_APPDEST`, `TRIM_PKGETC`, `TRIM_PKGVAR`, etc.) and detected automatically at startup.

## Documentation

Full documentation lives in [`docs/`](docs/README.md) (Chinese), organized as mechanics / reference / engineering:

| Topic                                   | Document                                                |
|-----------------------------------------|---------------------------------------------------------|
| Architecture, socket takeover, proxying | [Architecture & runtime](docs/architecture.md)          |
| Playback parsing and scrobble decisions | [Playback events & scrobble](docs/scrobble-pipeline.md) |
| Playlist sync and MBID matching         | [Playlist sync](docs/playlist-sync.md)                  |
| Every config key and hot-reload limits  | [Configuration reference](docs/configuration.md)        |
| Commands, flags, service management     | [Command line](docs/cli.md)                             |
| Web UI HTTP endpoints                   | [Web UI API](docs/webui-api.md)                         |
| Database schema and sqlc                | [Database](docs/database.md)                            |
| Local development and builds            | [Development guide](docs/development.md)                |
| Install, upgrade, rollback, monitoring  | [Deployment & operations](docs/deployment.md)           |
| Symptom-driven troubleshooting          | [Troubleshooting](docs/troubleshooting.md)              |
| Commit conventions and CI gates         | [Contributing](docs/contributing.md)                    |

The repo root also has [CHANGELOG.md](CHANGELOG.md), [CONTRIBUTING.md](CONTRIBUTING.md) (short path) and [SECURITY.md](SECURITY.md) (threat model and hardening).

## Quick start

### Install (auto-register service + boot autostart)

```bash
curl -fsSL https://cnb.cool/dtapp/fnmusic-sync/-/git/raw/main/scripts/install.sh | sudo sh
```

The script automatically: detect package manager → download deb package → install → register systemd service → enable boot autostart → start service. The config file is generated automatically on first launch.

### Upgrade

```bash
# Method 1: already-installed binary, self-upgrade directly (auto download package and restart service)
sudo fnmusic-sync self-upgrade

# Method 2: upgrade via install script
curl -fsSL https://cnb.cool/dtapp/fnmusic-sync/-/git/raw/main/scripts/install.sh | sudo sh -s -- upgrade

# Specify version
sudo sh install.sh upgrade --version vX.Y.Z
```

Upgrade will not overwrite `/etc/fnmusic-sync/config.yaml`; the service auto-restarts and loads the new version after upgrade.

### Uninstall

```bash
# Method 1: uninstall via install script (auto stop and remove service)
curl -fsSL https://cnb.cool/dtapp/fnmusic-sync/-/git/raw/main/scripts/install.sh | sudo sh -s -- uninstall

# Method 2: uninstall via package manager (auto stop and remove service before uninstall)
sudo apt remove fnmusic-sync          # deb-based (Debian/Ubuntu)

# Remove config, logs and state together as well:
sudo sh install.sh uninstall --purge
# or: sudo apt purge fnmusic-sync
```

### Other install methods

<details>
<summary>Download deb manually</summary>

Download the package for your architecture from the Release attachments and install (the postinstall script inside auto-creates directories, registers the service and starts it):

```bash
sudo dpkg -i FnMusicSync-<pkgversion>-linux-amd64.deb     # Debian / Ubuntu (see the asset name, e.g. 0.1.32)
```

</details>

<details>
<summary>Build from source</summary>

```bash
make goreleaser-snapshot    # snapshot build into dist/ (no tag needed)
make goreleaser-release     # build the current tag into dist/ (CI passes GORELEASER_CURRENT_TAG)
```

Build/release matrix: **amd64 / arm64** (CI cross-compiles and uploads attachments when cutting a Release).

</details>

## Service management

After install, the service is auto-registered and started; just manage it with `systemctl` day-to-day:

```bash
systemctl status fnmusic-sync          # view status
systemctl restart fnmusic-sync         # restart
systemctl stop fnmusic-sync            # stop
journalctl -u fnmusic-sync -f          # view live logs
```

Run in foreground (no systemd or manual debugging):

```bash
sudo fnmusic-sync                       # run in foreground
sudo nohup fnmusic-sync >/dev/null 2>&1 &   # run in background
```

> Config, state and log paths are determined automatically by the run mode — no manual flag needed.

⚠️ Do not restart Feiniu Music from the app center: restarting trim-music will unlink and re-bind the original path, bypassing the proxy — you need to restart the proxy to take over again.

## Command line

```bash
fnmusic-sync version          # view version, git commit, build time
fnmusic-sync --check          # health check: socket ownership/permissions/connectivity, without takeover
fnmusic-sync sockets          # print ownership/permissions/owner/PID and verdict for both sockets
fnmusic-sync --debug          # foreground run + verbose request/response logging
fnmusic-sync self-upgrade     # upgrade to the latest repo version (needs sudo)
fnmusic-sync service status   # view service run state (equivalent to systemctl status)
fnmusic-sync service restart  # restart service (equivalent to systemctl restart)
fnmusic-sync service stop     # stop service
sudo fnmusic-sync service debug    # enable debug mode and restart service
sudo fnmusic-sync service nodebug  # disable debug mode and restart service
```

| Subcommand                           | Description                                                                                                        |
|--------------------------------------|--------------------------------------------------------------------------------------------------------------------|
| `version`                            | Print version, git commit, build time, Go version, platform, config/state/log paths                                |
| `sockets`                            | Print ownership, permissions, owner, PID and verdict for the proxy and upstream sockets                            |
| `self-upgrade`                       | Upgrade itself to the latest repo version (auto-detect package manager, download deb, install and restart service) |
| `service install`                    | Install system service (systemd, needs root) — already done by install script                                      |
| `service uninstall`                  | Uninstall system service (needs root) — already done by uninstall script                                           |
| `service start` / `stop` / `restart` | Start/stop the service                                                                                             |
| `service status`                     | View run state                                                                                                     |
| `service debug`                      | Enable debug mode (modify ExecStart to add --debug, daemon-reload + restart)                                       |
| `service nodebug`                    | Disable debug mode (remove --debug, daemon-reload + restart)                                                       |

| Flag              | Default | Description                                                                             |
|-------------------|---------|-----------------------------------------------------------------------------------------|
| `--upstream-wait` | `30s`   | Timeout for waiting for the official backend to be ready; overridden by config (below)  |
| `--check`         | `false` | Only health-check, no takeover                                                          |
| `--debug`         | `false` | Enable capture/request-detail logs and the goroutine monitor; does not change log level |

> `server.upstream_wait` always has a value (default `30s`) and overrides `--upstream-wait` when the config is loaded, so the flag currently has no effect — change the config file instead. See [Command line](docs/cli.md).

## Configuration

The config file defaults to `/etc/fnmusic-sync/config.yaml`; the path is determined automatically by the run mode (fpk mode uses the fnOS env var `TRIM_PKGETC`). Changes are **hot-reloaded automatically** — no restart needed.

```yaml
server:
  socket_mode: 0 # 0 = inherit official socket permissions (at least 0666)
  upstream_wait: 30s # timeout for waiting for the official backend to be ready at startup

users:
  admin: # key must match the username returned by fnOS /user/me
    lastfm:
      enabled: false
      api_key: ""
      api_secret: ""
      session_key: "" # when empty, an auth link is printed at startup; approve it and it is written back and takes effect automatically
      username: "" # Last.fm username (written back automatically after auth)
      playlist: # Last.fm smart-playlist sync (based on scrobble data)
        top_tracks:
          enabled: false
          name: "LF {period} Most Played"
          period: overall # 7day/1month/3month/6month/12month/overall
          limit: 50
        loved_tracks:
          enabled: false
          name: "LF Loved Tracks"
          limit: 50
        recent_tracks:
          enabled: false
          name: "LF Recently Played"
          limit: 50
    listenbrainz:
      enabled: false
      token: "" # ListenBrainz user Token
      username: "" # required for playlist sync (auto-fetched and written back when empty)
      playlist:
        daily_jams:
          enabled: false
          name: "LB Daily Jams"
          limit: 50 # 0 = no limit
        weekly_jams:
          enabled: false
          name: "LB Weekly Jams"
          limit: 50
        weekly_exploration:
          enabled: false
          name: "LB Weekly Exploration"
          limit: 50
        year_discoveries:
          enabled: false
          name: "LB {year} Year of Discoveries" # {year} auto-replaced
          limit: 50
        year_missed:
          enabled: false
          name: "LB {year} Year of Missed" # {year} auto-replaced
          limit: 50

playback:
  scrobble_threshold: auto # auto / 30s / 2m / 50% / off

playlist:
  enabled: true # master switch for playlist sync
  sync_interval: 30m # sync interval

logging:
  level: info # info / debug / warn / error
  max_size: 3 # rotate when a single file exceeds 3MB (0 = no size-based rotation)
  max_backups: 5 # keep only the latest 5 historical logs (0 = unlimited)
  max_age: 7 # keep historical logs for 7 days (0 = no time-based expiry)
  compress: true # auto gzip-compress historical logs (.gz)

analytics:
  enabled: false # anonymous usage analytics (PostHog), off by default
```

| Section                                                 | Description                                                                                                                                                                                                   |
|---------------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `server`                                                | socket path is fixed and not configurable; `socket_mode` controls socket permissions, `upstream_wait` controls the wait timeout for the official backend                                                      |
| `users`                                                 | Per-Feiniu-username isolated push credentials; multiple users supported                                                                                                                                       |
| `playback.scrobble_threshold`                           | `auto`=listen until min(duration/2, 4min) (Last.fm rule); `30s`/`2m`=fixed duration; `50%`=proportional; `off`=push on play (not recommended for daily use)                                                   |
| `playlist`                                              | Master switch and interval for playlist sync                                                                                                                                                                  |
| `users.<name>.lastfm.playlist`                          | Last.fm smart-playlist sync (top_tracks / loved_tracks / recent_tracks)                                                                                                                                       |
| `users.<name>.listenbrainz.playlist`                    | ListenBrainz recommended-playlist sync                                                                                                                                                                        |
| `users.<name>.listenbrainz.playlist.daily_jams`         | Daily recommended playlist; requires following [troi-bot](https://listenbrainz.org/user/troi-bot/) on ListenBrainz                                                                                            |
| `users.<name>.listenbrainz.playlist.weekly_jams`        | Weekly recommended playlist                                                                                                                                                                                   |
| `users.<name>.listenbrainz.playlist.weekly_exploration` | Weekly exploration playlist (discover new music)                                                                                                                                                              |
| `users.<name>.listenbrainz.playlist.year_discoveries`   | Year of discoveries playlist ({year} auto-replaced)                                                                                                                                                           |
| `users.<name>.listenbrainz.playlist.year_missed`        | Year of missed playlist ({year} auto-replaced)                                                                                                                                                                |
| `users.<name>.listenbrainz.playlist.top_recordings`     | Most-played recordings playlist (based on ListenBrainz listening stats); optional `range`: week/month/quarter/half_year/year/all_time/this_year, default all_time                                             |
| `logging`                                               | Log level and rotation policy (rotation size, backups kept, expiry days, whether to compress). Log path is fixed to `/var/log/fnmusic-sync/fnmusic-sync.log`, **directory and filename are not configurable** |
| `analytics.enabled`                                     | Anonymous usage analytics switch (PostHog), off by default; the fpk build can also change it in the Web UI under "Global Settings"                                                                            |

### Last.fm authorization

1. In `users.<name>.lastfm`, set `enabled: true` + `api_key` + `api_secret`, leave `session_key` empty;
2. Start the program; an authorization link appears in the log: `Last.fm needs authorization, please open the following link in your browser and click agree`;
3. After clicking "Agree" in the browser, the program auto-writes `session_key` and `username` back to the config file and hot-reloads them (180s polling; if it times out, restart the program to retry).

ListenBrainz only needs `token`; when `username` is empty it is auto-fetched and written back.

### ListenBrainz recommended/stats-playlist sync

Syncs ListenBrainz recommended and listening-stats playlists to Feiniu Music, configured independently per user.

| Playlist type        | Description                                      | Special requirement                                                               |
|----------------------|--------------------------------------------------|-----------------------------------------------------------------------------------|
| `daily_jams`         | Daily recommendation                             | Must follow [`troi-bot`](https://listenbrainz.org/user/troi-bot/) on ListenBrainz |
| `weekly_jams`        | Weekly recommendation                            | None                                                                              |
| `weekly_exploration` | Weekly exploration (discover new music)          | None                                                                              |
| `year_discoveries`   | Year of discoveries playlist                     | None (auto-generated by ListenBrainz every year)                                  |
| `year_missed`        | Year of missed playlist                          | None (auto-generated by ListenBrainz every year)                                  |
| `top_recordings`     | Most-played recordings (based on scrobble stats) | Optional `range` (week/month/quarter/half_year/year/all_time/this_year)           |

**Enabling conditions:**

1. **ListenBrainz username**: `users.<name>.listenbrainz.username` must be filled in
2. **Follow troi-bot** (required for daily-jams): follow the [`troi-bot`](https://listenbrainz.org/user/troi-bot/) bot on ListenBrainz; it generates recommendations based on your listening history
3. **Corresponding tracks in your library**: tracks are matched in order of "recording MBID → artist name + track title → track title only", bracketed annotations in recommended track titles (e.g. `不将就 (Can't Bear It)`) are auto-truncated and re-compared, so **music files are not required to carry MBID tags**
4. **Enable playlist sync**: set `playlist.enabled: true` and enable the corresponding playlist type in the user config

**Config example:**

```yaml
playlist:
  enabled: true # master switch for playlist sync
  sync_interval: 30m

users:
  admin:
    listenbrainz:
      enabled: true
      token: "your-token"
      username: "your-listenbrainz-username" # auto-fetched and written back when empty
      playlist:
        daily_jams:
          enabled: true
          name: "LB Daily Jams"
          limit: 50
        weekly_jams:
          enabled: true
          name: "LB Weekly Jams"
          limit: 50
        weekly_exploration:
          enabled: true
          name: "LB Weekly Exploration"
          limit: 50
        year_discoveries:
          enabled: true
          name: "LB {year} Year of Discoveries"
          limit: 50
        year_missed:
          enabled: true
          name: "LB {year} Year of Missed"
          limit: 50
```

> ⚠️ **Note**: Playlist sync reads the "shared-with-you" recommended playlists (daily-jams / weekly-jams / weekly-exploration, latest issue) from ListenBrainz's `createdfor` endpoint, then matches them against the Feiniu Music library by "recording MBID → artist name + track title → track title only", only **incrementally adding** missing tracks — repeating sync will not bloat the playlist. Each sync round prints the match count and unmatched examples in the log for easy hit-rate troubleshooting.

## Logging

- Writes to both **console (stderr)** and **log file**, with consistent format (`log/slog` text).
- Fixed path: **`/var/log/fnmusic-sync/fnmusic-sync.log`** (directory and filename are written into code constants; the config file does not provide `dir`/`file` options).
- **Automatic rotation** (lumberjack): when a single file exceeds `logging.max_size` MB it is rotated; historical files are auto gzip-compressed (`.gz`) and deleted automatically when exceeding `logging.max_backups` files or `logging.max_age` days.
- When the directory is not writable, a WARN is printed and it degrades to console-only — it will not cause startup failure.
- `--debug` (or the `wizard_debug=1` environment variable) enables capture/request-detail logs (`capture.log`, `lastfm.log`, `listenbrainz.log`, `feiniu.log`) and the goroutine monitor — it **does not** change the slog level. The main log level is controlled only by `logging.level`, adjustable at runtime via hot-reload. See [Command line](docs/cli.md).

## Check & troubleshooting

```bash
fnmusic-sync --check
curl -s --unix-socket /var/run/trim_music.socket http://localhost/_ext/healthz
# {"ok":true,"upstream":"ok",...}
ls -l /var/run/trim_music*.socket      # both should be srw-rw-rw-
tail -f /var/log/fnmusic-sync/fnmusic-sync.log
```

| Symptom                         | Cause & handling                                                                                                                                              |
|---------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Feiniu Music 502                | Insufficient socket permissions: nginx runs as `www-data`, the proxy socket must allow other access (`socket_mode: 0` inherits official perms, at least 0666) |
| Proxy receives no requests      | The official backend re-bound the original path after restart — restart the proxy to take over again                                                          |
| Scrobble not pushed             | Username key doesn't match fnOS `/user/me` return, credentials incomplete, or progress hasn't reached the threshold (verify with `30s` first)                 |
| Last.fm 401 INVALID TOKEN       | Token expired — re-login to Feiniu or redo the auth flow                                                                                                      |
| Log shows only console, no file | Log directory not writable — check the WARN at startup                                                                                                        |

## Build & release

```bash
make goreleaser-check              # validate .goreleaser.yaml
make goreleaser-snapshot           # snapshot build into dist/ (no tag needed)
make goreleaser-release            # build into dist/ (CI passes GORELEASER_CURRENT_TAG=<tag>)
make goreleaser-linux-release      # filter declared Linux amd64/arm64 targets
make goreleaser-non-linux-release  # filter declared Darwin/Windows amd64/arm64 targets, no deb/fpk outputs
make goreleaser-linux-arm64-release  # filter declared Linux arm64 targets
make goreleaser-linux-amd64-release  # filter declared Linux amd64 targets
```

Builds and packaging are handled entirely by GoReleaser (`dist/`): tar.gz, deb and fpk for both architectures. Release assets on CNB and GitHub include tar.gz/deb/fpk and `SHA256SUMS` (excluding the intermediate fpk tar.gz). The version comes from the tag and is injected into `internal/buildinfo` via `-ldflags -X`, so `fnmusic-sync version` shows the real version; a local `go build` without ldflags shows `dev`.

The four platform targets only filter explicitly declared `goos/goarch` values in `.goreleaser.yaml`. If any build omits either field or has no matching platform, the command fails instead of adding platforms automatically.

CI (the release workflows on CNB and GitHub share `scripts/ci/render-release-body.sh`) builds and publishes a Release on schedule or manual dispatch; the Release body contains a release info table, download table, `SHA256SUMS` verification notes and changelog grouped by channel. CNB builds nightly daily at 00:00 Beijing time (UTC+8), while GitHub builds nightly daily at 00:00 UTC. **Pre-release status is determined solely by the version suffix** (`v1.2.3-rc.1` / `-beta.1` / `-alpha.1` / `-nightly.20260101`); the pipeline takes only a version number, with no pre-release switch.

## Directory structure

```text
cmd/fnmusic-sync/      main program (main.go / root_cmd.go / runtime.go / setup.go / check.go / auth.go / logging.go / cmd_service.go / cmd_upgrade.go / cmd_sockets.go / version.go / webui_*.go)
cmd/frontend/         Web UI frontend source (Svelte + Vite), built into internal/webui/www
internal/buildinfo/   build info (version, etc., injected by Makefile -ldflags)
internal/config/      config loading, hot-reload, default config generation and write-back
internal/db/          operational state DB state.db (run_status / users / playback_log / sync_log, sqlc)
internal/datadb/      MBID DB data.db (track_mbid_map, sqlc)
internal/feiniu/      Feiniu Music API client (track index, playlist management, covers)
internal/lastfm/      Last.fm client (signing, scrobble, auth, playlist reads)
internal/listenbrainz/ ListenBrainz client (submit-listens, playlists, stats)
internal/mbid/        MBID resolution, local tag scan, MusicBrainz lookup
internal/model/       shared models (Track, etc.)
internal/playback/    playback event parsing, sessions, scrobble decision, user identification
internal/playlist/    Last.fm / ListenBrainz playlist sync service
internal/proxy/       socket takeover/restore, HTTP reverse proxy, bypass capture, health check
internal/reqlog/      request logger
internal/safego/      goroutine wrapper with recover
internal/scrobbler/   scrobble interfaces and type definitions (implemented in lastfm / listenbrainz)
internal/strutil/     string utilities
internal/updater/     self-upgrade (version check, package download and install)
internal/webui/       Web config UI and HTTP API (fpk mode, unified gateway)
configs/              config examples
scripts/              install.sh (install/upgrade/uninstall) + postinstall.sh + preremove.sh
fpkg/                 fnOS app package (fpk) source
docs/                 documentation (entry point: docs/README.md)
```

## Planned (playlist sources under consideration)

The following are still being evaluated and not yet implemented:

- **B class: return albums/artists, requiring an extra "expand to tracks" step (high implementation cost, low marginal value)**
  - ListenBrainz `top_releases` (top albums) → expand to the album's tracks
  - ListenBrainz `top_artists` (top artists) → take each artist's representative tracks
  - Last.fm `top_albums` / `top_artists` (top albums/artists) → expand to tracks
- **A class: high implementation cost or limited value, deferred for now**
  - ListenBrainz `recommendations` (similar-user recommendations) — returns only recording MBIDs, needs extra title resolution, depends on an MBID-backed library
  - Last.fm `friends` recent tracks — requires per-friend fetching (N+1 calls)
  - Last.fm `neighbours` hot tracks — requires per-neighbour fetching (N+1 calls)

## Repositories

| Platform | URL                                    |
|----------|----------------------------------------|
| CNB      | https://cnb.cool/dtapp/fnmusic-sync    |
| GitHub   | https://github.com/dtapps/fnmusic-sync |
| GitLab   | https://gitlab.com/dtapps/fnmusic-sync |
| Gitee    | https://gitee.com/dtapps/fnmusic-sync  |
| GitCode  | https://gitcode.com/dtapp/fnmusic-sync |

## License

See the [LICENSE](LICENSE) file.

## Star History

<details>
<summary><b>Click to expand the chart</b></summary>

**CNB**

[![CNB Star History](https://commit.cool/stars/dtapp/fnmusic-sync)](https://cnb.cool/dtapp/fnmusic-sync)

**GitHub**

[![Star History](https://api.star-history.com/chart?repos=dtapps/fnmusic-sync&type=date&legend=top-left)](https://www.star-history.com/?repos=dtapps%2Ffnmusic-sync&type=date&legend=top-left)

</details>

## Download Count

<details>
<summary><b>Click to expand the chart</b></summary>

[![Download Count](https://release-monitor.com/chart/dtapps/fnmusic-sync.svg?stable=5)](https://release-monitor.com/#/dtapps/fnmusic-sync)

</details>
