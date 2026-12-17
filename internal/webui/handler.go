//go:build fpk

// Package webui 提供 fpk 模式下的 Web 配置界面。
//
// 飞牛 fnOS 统一网关把 /app/fnmusic-sync 路径的请求转发到 app.sock，
// 本包在 app.sock 上监听 HTTP，提供：
//   - 静态前端页面（嵌入 www 目录）
//   - REST API：读取/保存配置、读取状态、读取日志尾部
package webui

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"cnb.cool/dtapp/fnmusic-sync/internal/analytics"
	"cnb.cool/dtapp/fnmusic-sync/internal/buildinfo"
	"cnb.cool/dtapp/fnmusic-sync/internal/config"
	"cnb.cool/dtapp/fnmusic-sync/internal/db"
	"cnb.cool/dtapp/fnmusic-sync/internal/lastfm"
	"cnb.cool/dtapp/fnmusic-sync/internal/mbid"
	"cnb.cool/dtapp/fnmusic-sync/internal/proxy"
	"cnb.cool/dtapp/fnmusic-sync/internal/safego"
	"cnb.cool/dtapp/fnmusic-sync/internal/strutil"
	"cnb.cool/dtapp/fnmusic-sync/internal/updater"
)

//go:embed www
var wwwFS embed.FS

// ActiveUserProvider 提供当前已通过 token 识别的活跃用户列表。
// 由 internal/playback.UserCache 实现（ActiveUsers 返回 token→用户名 映射）。
// 通过接口解耦，避免 webui 直接依赖 playback 包。
type ActiveUserProvider interface {
	ActiveUsers() map[string]string
}

// LibraryScanResult 本地音乐 MBID 扫描的统计结果（Web UI 返回结构，见 mbid.ScanStats）。
type LibraryScanResult = mbid.ScanStats

// MBIDScanner 触发一次本地音乐 MBID 扫描的接口，由 playlist.SyncService 实现。
// 通过接口解耦，避免 webui 直接依赖 playlist 包（webui 仅依赖 mbid 的数据结构）。
type MBIDScanner interface {
	ScanMBID(ctx context.Context) (mbid.ScanStats, error)
}

// Server 提供 Web 配置界面 HTTP 服务。
type Server struct {
	configPath   string
	logDir       string
	logger       *slog.Logger
	httpServer   *http.Server
	listener     net.Listener
	mu           sync.RWMutex
	latestCfg    *config.Config
	userProvider ActiveUserProvider
	db           *db.Store
	mbidScanner  MBIDScanner
}

// NewServer 创建 Web UI 服务。
// configPath/logDir 由 runtime 模式决定（fpk 模式下使用 TRIM_* 变量）。
// dbStore 为持久化层（用户列表 / 运行状态），可为 nil（仅影响 /api/state、/api/users）。
// mbidScanner 用于触发本地音乐 MBID 扫描，可为 nil（传统模式下无歌单同步服务）。
func NewServer(configPath, logDir string, logger *slog.Logger, userProvider ActiveUserProvider, dbStore *db.Store, mbidScanner MBIDScanner) *Server {
	return &Server{
		configPath:   configPath,
		logDir:       logDir,
		logger:       logger,
		userProvider: userProvider,
		db:           dbStore,
		mbidScanner:  mbidScanner,
	}
}

// Start 在指定 Unix Socket 上启动 HTTP 服务。
// socketPath 通常是 ${TRIM_APPDEST}/app.sock
func (s *Server) Start(socketPath string) error {
	// 清理残留 socket 文件
	if err := os.Remove(socketPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("清理残留 socket 失败 %s: %w", socketPath, err)
	}

	dir := filepath.Dir(socketPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("创建 socket 目录失败 %s: %w", dir, err)
		}
	}

	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		return fmt.Errorf("监听 %s 失败: %w", socketPath, err)
	}

	// 飞牛 fnOS 网关以 www-data 用户连接，socket 需要 0666 权限
	if err := os.Chmod(socketPath, 0o666); err != nil {
		listener.Close()
		return fmt.Errorf("设置 socket 权限失败 %s: %w", socketPath, err)
	}

	s.listener = listener

	mux := http.NewServeMux()
	s.registerRoutes(mux)

	s.httpServer = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// 预加载配置
	if cfg, err := config.Load(s.configPath); err == nil {
		s.latestCfg = cfg
	}

	s.logger.Info("Web UI 已启动", "监听", socketPath)

	safego.Go(s.logger, "webui.Serve", func() {
		if err := s.httpServer.Serve(listener); err != nil && err != http.ErrServerClosed {
			s.logger.Error("Web UI 服务异常", "错误", err)
		}
	})

	return nil
}

// Stop 停止 Web UI 服务。
func (s *Server) Stop() {
	if s.httpServer != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.httpServer.Shutdown(ctx)
	}
	if s.listener != nil {
		_ = s.listener.Close()
	}
	s.logger.Info("Web UI 已停止")
}

// gatewayPrefix 是飞牛统一网关的路径前缀。
const gatewayPrefix = "/app/fnmusic-sync"

// registerRoutes 注册所有 HTTP 路由。
//
// 飞牛统一网关会将原始请求路径（如 /app/fnmusic-sync/api/config）
// 原样转发到 app.sock，因此所有路由都需带上 gatewayPrefix。
//
// 同时注册带斜杠和不带斜杠的根路径，避免 Go http.ServeMux 自动 301
// 重定向（ServeMux 对已注册 "/prefix/" 访问 "/prefix" 时会 301）。
// 任何 3xx 重定向在网关 iframe 中都可能触发重定向循环。
func (s *Server) registerRoutes(mux *http.ServeMux) {
	// 公开 API（无需鉴权）
	mux.HandleFunc(gatewayPrefix+"/api/version", s.handleVersion)
	mux.HandleFunc(gatewayPrefix+"/api/health", s.handleHealth)
	mux.HandleFunc(gatewayPrefix+"/api/sockets", s.handleSockets)
	mux.HandleFunc(gatewayPrefix+"/api/me", s.handleMe)

	// 用户级 API（普通用户可访问自己的，管理员可访问全部）
	mux.HandleFunc(gatewayPrefix+"/api/config", s.handleConfig)
	mux.HandleFunc(gatewayPrefix+"/api/state", s.handleState)
	mux.HandleFunc(gatewayPrefix+"/api/playlist", s.handlePlaylist)
	mux.HandleFunc(gatewayPrefix+"/api/synclog", s.handleSyncLog)
	mux.HandleFunc(gatewayPrefix+"/api/user/{name}", s.handleUser)
	mux.HandleFunc(gatewayPrefix+"/api/lastfm/auth", s.handleLastFMAuth)
	mux.HandleFunc(gatewayPrefix+"/api/lastfm/poll", s.handleLastFMPoll)

	// 管理员级 API
	mux.HandleFunc(gatewayPrefix+"/api/logs", s.requireAdmin(s.handleLogs))
	mux.HandleFunc(gatewayPrefix+"/api/settings", s.requireAdmin(s.handleSettings))
	mux.HandleFunc(gatewayPrefix+"/api/library", s.requireAdmin(s.handleLibrary))
	// POST /api/library/scan → 触发一次本地音乐标签扫描，把 MBID 关联到飞牛曲目（需管理员）。
	mux.HandleFunc(gatewayPrefix+"/api/library/scan", s.requireAdmin(s.handleLibraryScan))
	mux.HandleFunc(gatewayPrefix+"/api/users", s.requireAdmin(s.handleActiveUsers))
	mux.HandleFunc(gatewayPrefix+"/api/upgrade/check", s.requireAdmin(s.handleUpgradeCheck))
	mux.HandleFunc(gatewayPrefix+"/api/upgrade", s.requireAdmin(s.handleUpgrade))

	// 静态文件：从 www 子目录提取
	wwwSub, err := fs.Sub(wwwFS, "www")
	if err != nil {
		s.logger.Error("嵌入静态资源失败", "错误", err)
		return
	}

	handler := s.serveStatic(wwwSub)

	// 注册带斜杠和不带斜杠两个路径，避免 Go mux 自动 301 重定向
	mux.HandleFunc(gatewayPrefix+"/", handler)
	mux.HandleFunc(gatewayPrefix, handler)
}

// serveStatic 处理静态文件请求，不使用 http.FileServer 以避免其内置的
// 301 重定向行为（如 /index.html → /，目录路径补斜杠等）。
// 所有响应直接读取文件并写入，绝不发出 HTTP 重定向。
// 对于 index.html，使用 html/template 渲染，将 BaseURL（gatewayPrefix）
// 传入模板，前端通过 {{.BaseURL}} 引用资源路径，无需写死前缀。
func (s *Server) serveStatic(efs fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 去掉网关前缀，得到相对于 www 根的路径
		rel := strings.TrimPrefix(r.URL.Path, gatewayPrefix)
		// 清理路径，防止目录穿越
		rel = "/" + strings.TrimLeft(rel, "/")
		if rel == "/" {
			rel = "/index.html"
		}

		// index.html 需要注入 <base> 标签
		if rel == "/index.html" {
			s.serveIndexWithBase(efs, w)
			return
		}

		// 尝试从嵌入文件系统打开
		f, err := efs.Open(strings.TrimLeft(rel, "/"))
		if err != nil {
			// 文件不存在 → SPA 回退到 index.html（不重定向）
			s.serveIndexWithBase(efs, w)
			return
		}
		defer f.Close()

		stat, err := f.Stat()
		if err != nil || stat.IsDir() {
			// 目录 → 返回 index.html
			s.serveIndexWithBase(efs, w)
			return
		}

		// 正常返回文件内容
		s.serveEmbeddedFile(efs, strings.TrimLeft(rel, "/"), w)
	}
}

// serveIndexWithBase 用 html/template 渲染 index.html，
// 将 BaseURL（gatewayPrefix）传入模板，前端通过 {{.BaseURL}} 引用资源路径。
func (s *Server) serveIndexWithBase(efs fs.FS, w http.ResponseWriter) {
	data, err := fs.ReadFile(efs, "index.html")
	if err != nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintln(w, "index.html 未找到")
		return
	}

	tmpl, err := template.New("index").Parse(string(data))
	if err != nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintln(w, "模板解析失败:", err)
		return
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, struct{ BaseURL string }{BaseURL: gatewayPrefix}); err != nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintln(w, "模板渲染失败:", err)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	w.Write(buf.Bytes())
}

// serveEmbeddedFile 从嵌入文件系统读取指定文件并写入 ResponseWriter。
// 使用 http.ServeContent 以获得正确的 Content-Type 和 Range 支持。
func (s *Server) serveEmbeddedFile(efs fs.FS, name string, w http.ResponseWriter) {
	f, err := efs.Open(name)
	if err != nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintln(w, "文件未找到:", name)
		return
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// 使用 http.ServeContent 以获得正确的 Content-Type
	http.ServeContent(w, &http.Request{Method: "GET"}, filepath.Base(name), stat.ModTime(), f.(io.ReadSeeker))
}

// gatewayUser 从飞牛统一网关 Header 中提取当前用户信息。
// 网关校验用户会话后，通过以下 Header 转发用户身份：
//
//	X-Trim-Userid:   用户 UID（如 1000）
//	X-Trim-Isadmin:  是否管理员（"true" 或 "false"）
//	X-Trim-Username: 用户名（如 admin）
//
// 非网关环境（如直接访问 app.sock）下，这些 Header 不存在，
// 此时默认视为管理员（本地调试场景），以便开发测试。
type gatewayUser struct {
	UID      string
	Username string
	IsAdmin  bool
}

func readGatewayUser(r *http.Request) gatewayUser {
	uid := r.Header.Get("X-Trim-Userid")
	username := r.Header.Get("X-Trim-Username")
	isAdmin := r.Header.Get("X-Trim-Isadmin") == "true"

	// 非网关环境（无 Header），默认管理员权限（本地调试）
	if uid == "" && username == "" {
		return gatewayUser{UID: "0", Username: "local", IsAdmin: true}
	}

	return gatewayUser{UID: uid, Username: username, IsAdmin: isAdmin}
}

// requireAdmin 是一个中间件，仅允许管理员访问。
func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := readGatewayUser(r)
		if !user.IsAdmin {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			writeJSONError(w, http.StatusForbidden, "仅管理员可执行此操作")
			return
		}
		next(w, r)
	}
}

// handleMe GET 返回当前用户的身份信息（从网关 Header 读取）。
func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeJSONError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
		return
	}

	user := readGatewayUser(r)

	// 打开 Web UI 这一刻，请求同时带 music-token cookie（音乐身份）与 X-Trim-* Header（平台身份）。
	// 若能从活跃用户缓存解析出音乐用户名，则把平台身份（uid / 是否管理员）绑定到该音乐用户。
	if s.db != nil && s.userProvider != nil {
		if mt, err := r.Cookie("music-token"); err == nil {
			if name, ok := s.userProvider.ActiveUsers()[mt.Value]; ok && name != "" {
				_ = s.db.BindUserPlatform(name, user.UID, user.Username, user.IsAdmin)
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"uid":      user.UID,
		"username": user.Username,
		"isAdmin":  user.IsAdmin,
	})
}

// handleConfig GET 返回当前配置。
// 管理员返回全部配置；普通用户只返回自己的用户配置和全局设置。
// 配置的修改通过 /api/user/{name} 和 /api/settings 完成。
func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeJSONError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
		return
	}

	s.mu.RLock()
	cfg := s.latestCfg
	s.mu.RUnlock()

	if cfg == nil {
		cfgLoaded, err := config.Load(s.configPath)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "读取配置失败: "+err.Error())
			return
		}
		cfg = cfgLoaded
		s.mu.Lock()
		s.latestCfg = cfg
		s.mu.Unlock()
	}

	user := readGatewayUser(r)
	if user.IsAdmin {
		// 管理员返回全部配置
		writeJSON(w, http.StatusOK, cfg)
		return
	}

	// 普通用户只返回自己的用户配置 + 全局设置
	userCfg, exists := cfg.Users[user.Username]
	if !exists {
		// 用户不存在配置时返回空配置
		writeJSON(w, http.StatusOK, map[string]any{
			"users":     map[string]any{},
			"playback":  cfg.Playback,
			"playlist":  cfg.Playlist,
			"logging":   cfg.Logging,
			"analytics": cfg.Analytics,
			"updater":   cfg.Updater,
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"users":     map[string]any{user.Username: userCfg},
		"playback":  cfg.Playback,
		"playlist":  cfg.Playlist,
		"logging":   cfg.Logging,
		"analytics": cfg.Analytics,
		"updater":   cfg.Updater,
	})
}

// handleState GET 返回状态文件内容。
// 管理员返回全部用户状态；普通用户只返回自己的状态。
func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeJSONError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
		return
	}

	users := map[string]any{}

	if s.db != nil {
		rows, err := s.db.ListRunStatus(r.Context())
		if err == nil {
			gwUser := readGatewayUser(r)
			for _, rs := range rows {
				// 非管理员仅能看到自己的状态
				if !gwUser.IsAdmin && rs.Username != gwUser.Username {
					continue
				}
				lastScrobbled := ""
				if rs.LastScrobbledAt.Valid {
					lastScrobbled = rs.LastScrobbledAt.String
				}
				users[rs.Username] = map[string]any{
					"scrobbles":            int(rs.TotalScrobbles),
					"last_scrobbled_at":    lastScrobbled,
					"lastfm_enabled":       rs.LastfmEnabled != 0,
					"listenbrainz_enabled": rs.ListenbrainzEnabled != 0,
				}
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{"users": users})
}

// handlePlaylist GET 返回播放记录（通过代理流量检测、关联用户的播放历史）。
//
// 查询参数：
//   - user：指定音乐用户名（管理员可指定；普通用户忽略、只看自己）。
//     省略时返回全部用户的最近记录（仅管理员）。
//   - limit：返回条数上限（默认 100，最大 1000）。
//
// 权限：普通用户只看自己的播放记录；管理员可看全部或指定用户。
func (s *Server) handlePlaylist(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeJSONError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
		return
	}

	gwUser := readGatewayUser(r)

	// 解析 limit（默认 100，最大 1000）。
	limit := int64(100)
	if n, err := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 64); err == nil && n > 0 {
		if n > 1000 {
			n = 1000
		}
		limit = n
	}

	// 普通用户强制只看自己；管理员可用 user 参数过滤或查全部。
	user := ""
	if gwUser.IsAdmin {
		user = strings.TrimSpace(r.URL.Query().Get("user"))
	} else {
		user = gwUser.Username
	}

	if s.db == nil {
		writeJSON(w, http.StatusOK, map[string]any{"entries": []any{}})
		return
	}

	var rows []db.PlaybackLog
	var err error
	if user == "" {
		rows, err = s.db.ListRecentPlaybacks(r.Context(), limit)
	} else {
		rows, err = s.db.ListPlaybacksByUser(r.Context(), user, limit)
	}
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "读取播放记录失败: "+err.Error())
		return
	}

	entries := make([]map[string]any, 0, len(rows))
	for _, p := range rows {
		entries = append(entries, map[string]any{
			"id":           p.ID,
			"username":     p.Username,
			"token_prefix": p.TokenPrefix.String,
			"guid":         p.Guid.String,
			"title":        p.Title,
			"artist":       p.Artist.String,
			"album":        p.Album.String,
			"duration_ms":  p.DurationMs.Int64,
			"started_at":   p.StartedAt,
			"ended_at":     p.EndedAt.String,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
}

// handleSyncLog GET 返回同步记录（每次 ListenBrainz / Last.fm 歌单同步的成功/失败记录）。
//
// 查询参数：
//   - user：指定音乐用户名（管理员可指定；普通用户忽略、只看自己）。
//     省略时返回全部用户的最近记录（仅管理员）。
//   - limit：返回条数上限（默认 200，最大 1000）。
//
// 权限：普通用户只看自己的同步记录；管理员可看全部或指定用户。
func (s *Server) handleSyncLog(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeJSONError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
		return
	}

	gwUser := readGatewayUser(r)

	limit := int64(200)
	if n, err := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 64); err == nil && n > 0 {
		if n > 1000 {
			n = 1000
		}
		limit = n
	}

	user := ""
	if gwUser.IsAdmin {
		user = strings.TrimSpace(r.URL.Query().Get("user"))
	} else {
		user = gwUser.Username
	}

	if s.db == nil {
		writeJSON(w, http.StatusOK, map[string]any{"entries": []any{}})
		return
	}

	var rows []db.SyncLog
	var err error
	if user == "" {
		rows, err = s.db.ListRecentSyncLogs(r.Context(), limit)
	} else {
		rows, err = s.db.ListSyncLogsByUser(r.Context(), user, limit)
	}
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "读取同步记录失败: "+err.Error())
		return
	}

	entries := make([]map[string]any, 0, len(rows))
	for _, l := range rows {
		entries = append(entries, map[string]any{
			"id":          l.ID,
			"username":    l.Username,
			"provider":    l.Provider,
			"status":      l.Status,
			"trigger":     l.Trigger,
			"playlists":   l.Playlists,
			"tracks":      l.Tracks,
			"message":     l.Message.String,
			"started_at":  l.StartedAt,
			"finished_at": l.FinishedAt,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
}

// handleLogs GET 返回日志文件尾部内容。
func (s *Server) handleLogs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeJSONError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
		return
	}

	// 检查配置中是否关闭了文件日志
	s.mu.RLock()
	cfg := s.latestCfg
	s.mu.RUnlock()
	fileEnabled := true
	if cfg != nil {
		// Enabled 默认为 true，只有显式设为 false 才关闭
		if !cfg.Logging.Enabled {
			fileEnabled = false
		}
	}

	if !fileEnabled {
		writeJSON(w, http.StatusOK, map[string]any{"lines": []string{}, "file_enabled": false})
		return
	}

	logFile := filepath.Join(s.logDir, "fnmusic-sync.log")
	data, err := os.ReadFile(logFile)
	if err != nil {
		if os.IsNotExist(err) {
			// 日志文件不存在（可能被配置为关闭）
			writeJSON(w, http.StatusOK, map[string]any{"lines": []string{}, "file_enabled": false})
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "读取日志失败: "+err.Error())
		return
	}

	// 返回最后 200 行
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) > 200 {
		lines = lines[len(lines)-200:]
	}

	writeJSON(w, http.StatusOK, map[string]any{"lines": lines, "file_enabled": true})
}

// handleVersion GET 返回版本信息。
func (s *Server) handleVersion(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeJSONError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"version":     buildinfo.Version,
		"gitCommit":   buildinfo.GitCommit,
		"buildTime":   buildinfo.BuildTime,
		"binaryName":  buildinfo.BinaryName,
		"repo_source": buildinfo.RepoSource,
	})
}

// handleHealth GET 返回健康状态。
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeJSONError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"config": s.configPath,
		"logDir": s.logDir,
	})
}

// handleSockets GET 返回两个固定 socket（监听 / 上游）的状态与"是否正常"判断，
// 供 Web UI 的 Socket 状态页展示。属于只读诊断信息，无需管理员权限。
func (s *Server) handleSockets(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeJSONError(w, http.StatusMethodNotAllowed, "不支持的请求方法")

		return
	}

	writeJSON(w, http.StatusOK, proxy.ProbeSockets())
}

// handleSettings 处理全局设置（playback、playlist、logging、updater）的更新 API。
// PUT /api/settings → body: { playback: {...}, playlist: {...}, logging: {...}, updater: {...} }
// 利用 viper 逐字段更新，不影响 users 等其他配置项。
func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodPut && r.Method != http.MethodPost {
		w.Header().Set("Allow", "PUT, POST")
		writeJSONError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
		return
	}

	var req struct {
		Playback config.PlaybackConfig `json:"playback"`
		Playlist config.PlaylistConfig `json:"playlist"`
		Logging  config.LoggingConfig  `json:"logging"`
		// Analytics 为可选字段：未传时不修改匿名统计开关（兼容旧前端）。
		Analytics *config.AnalyticsConfig `json:"analytics"`
		// Updater 为可选字段：未传时保留原值，避免旧前端把预发布开关写回 false。
		Updater *config.UpdaterConfig `json:"updater"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "解析请求体失败: "+err.Error())
		return
	}

	updaterCfg := config.UpdaterConfig{}
	if req.Updater != nil {
		updaterCfg = *req.Updater
	} else if cfg, err := config.Load(s.configPath); err == nil {
		updaterCfg = cfg.Updater
	}

	if err := config.SaveSettings(s.configPath, req.Playback, req.Playlist, req.Logging, updaterCfg); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "保存设置失败: "+err.Error())
		return
	}

	if req.Updater != nil {
		s.logger.Info("预发布更新开关已保存（需重启应用生效）", "启用", updaterCfg.Prerelease)
	}

	// 匿名统计开关：写回配置文件并即时生效（关闭时立刻停止连网）。
	if req.Analytics != nil {
		if err := config.SaveAnalytics(s.configPath, req.Analytics.Enabled); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "保存匿名统计设置失败: "+err.Error())
			return
		}
		analytics.SetEnabled(req.Analytics.Enabled)
		s.logger.Info("匿名统计开关已通过 Web UI 保存", "启用", req.Analytics.Enabled)
	}

	// 刷新内存缓存
	if cfg, err := config.Load(s.configPath); err == nil {
		s.mu.Lock()
		s.latestCfg = cfg
		s.mu.Unlock()
	}

	s.logger.Info("全局设置已通过 Web UI 保存")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// handleLibrary 处理本地音乐目录（library.directories）的读取与保存 API。
//
//	GET  /api/library → 返回当前目录列表 { directories: [...] }
//	PUT  /api/library → body: { directories: [...] }，校验后写入配置
//
// 权限：仅管理员可访问。目录用于解析音频标签获取 MBID，必须为本应用可读取的
// 真实绝对路径（如 fnOS 上的 /vol1/1000/音乐），不允许相对路径或路径穿越。
func (s *Server) handleLibrary(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	switch r.Method {
	case http.MethodGet:
		s.mu.RLock()
		cfg := s.latestCfg
		s.mu.RUnlock()
		if cfg == nil {
			cfgLoaded, err := config.Load(s.configPath)
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "读取配置失败: "+err.Error())
				return
			}
			cfg = cfgLoaded
			s.mu.Lock()
			s.latestCfg = cfg
			s.mu.Unlock()
		}

		dirs := []string{}
		scanInterval := ""
		mbidOnlineLookup := false
		if cfg != nil {
			dirs = cfg.Library.Directories
			scanInterval = cfg.Library.ScanInterval
			mbidOnlineLookup = cfg.Library.MBIDOnlineLookup
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"directories":        dirs,
			"scan_interval":      scanInterval,
			"mbid_online_lookup": mbidOnlineLookup,
		})

	case http.MethodPut, http.MethodPost:
		var req struct {
			Directories      []string `json:"directories"`
			ScanInterval     string   `json:"scan_interval"`
			MBIDOnlineLookup bool     `json:"mbid_online_lookup"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "解析请求体失败: "+err.Error())
			return
		}

		cleaned := cleanDirectories(req.Directories)
		if err := config.SaveLibrary(s.configPath, cleaned, req.ScanInterval, req.MBIDOnlineLookup); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "保存音乐目录失败: "+err.Error())
			return
		}

		// 刷新内存缓存
		if cfg, err := config.Load(s.configPath); err == nil {
			s.mu.Lock()
			s.latestCfg = cfg
			s.mu.Unlock()
		}

		s.logger.Info("音乐目录配置已通过 Web UI 保存", "目录数", len(cleaned), "扫描间隔", req.ScanInterval, "在线补全MBID", req.MBIDOnlineLookup)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "directories": cleaned, "scan_interval": req.ScanInterval, "mbid_online_lookup": req.MBIDOnlineLookup})

	default:
		w.Header().Set("Allow", "GET, PUT")
		writeJSONError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
	}
}

// handleLibraryScan 触发一次本地音乐标签扫描，把 MBID 关联到飞牛曲目。
// 扫描可能耗时（遍历整个音乐目录），这里同步等待并返回统计；
// 前端应给出"扫描中"反馈（实际大规模场景建议改为异步 + 轮询，但当前实现已足够）。
//
//	POST /api/library/scan → { scanned, matched, updated, skipped, errors, elapsed_ms, message }
func (s *Server) handleLibraryScan(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeJSONError(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	if s.mbidScanner == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "MBID 扫描服务不可用（未启用歌单同步）")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Minute)
	defer cancel()

	stats, err := s.mbidScanner.ScanMBID(ctx)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "MBID 扫描失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

// cleanDirectories 校验并规范化目录列表：
//   - 过滤空值与重复项
//   - 仅保留绝对路径（拒绝相对路径，避免歧义）
//   - 用 filepath.Clean 规范化（自动消解 ../ 等路径穿越）
func cleanDirectories(dirs []string) []string {
	seen := make(map[string]struct{}, len(dirs))
	out := make([]string, 0, len(dirs))
	for _, d := range dirs {
		d = strings.TrimSpace(d)
		if d == "" {
			continue
		}
		if !filepath.IsAbs(d) {
			// 仅接受绝对路径
			continue
		}
		clean := filepath.Clean(d)
		if _, ok := seen[clean]; ok {
			continue
		}
		seen[clean] = struct{}{}
		out = append(out, clean)
	}
	return out
}

// handleUser 处理单个用户的增删改 API。
//
//	POST   /api/user/{name}  → 新增或更新用户（body: UserAccount JSON）
//	DELETE /api/user/{name}  → 删除用户（仅管理员）
//
// 权限规则：
//   - 管理员可以 POST/DELETE 任意用户
//   - 普通用户只能 POST 自己的用户名（保存自己的配置），不能 DELETE
//   - 普通用户不能操作其他人的用户名
func (s *Server) handleUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	name := r.PathValue("name")
	if name == "" {
		writeJSONError(w, http.StatusBadRequest, "用户名不能为空")
		return
	}

	user := readGatewayUser(r)

	switch r.Method {
	case http.MethodPost:
		// 普通用户只能保存自己的配置
		if !user.IsAdmin && name != user.Username {
			writeJSONError(w, http.StatusForbidden, "只能编辑自己的用户配置")
			return
		}

		var account config.UserAccount
		if err := json.NewDecoder(r.Body).Decode(&account); err != nil {
			writeJSONError(w, http.StatusBadRequest, "解析请求体失败: "+err.Error())
			return
		}

		if err := config.SaveUser(s.configPath, name, account); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "保存用户失败: "+err.Error())
			return
		}

		// 刷新内存缓存
		if cfg, err := config.Load(s.configPath); err == nil {
			s.mu.Lock()
			s.latestCfg = cfg
			s.mu.Unlock()
		}

		s.logger.Info("用户配置已通过 Web UI 保存", "用户", name, "操作者", user.Username)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})

	case http.MethodDelete:
		// 删除用户仅管理员可操作
		if !user.IsAdmin {
			writeJSONError(w, http.StatusForbidden, "仅管理员可删除用户")
			return
		}

		if err := config.DeleteUser(s.configPath, name); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "删除用户失败: "+err.Error())
			return
		}

		// 刷新内存缓存
		if cfg, err := config.Load(s.configPath); err == nil {
			s.mu.Lock()
			s.latestCfg = cfg
			s.mu.Unlock()
		}

		s.logger.Info("用户配置已通过 Web UI 删除", "用户", name, "操作者", user.Username)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})

	default:
		w.Header().Set("Allow", "POST, DELETE")
		writeJSONError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
	}
}

// lastfmAuthSession 保存正在进行中的 Last.fm 授权会话（token + 用户名）。
// 授权完成后或超时后自动清理。同一用户同时只允许一个授权会话。
type lastfmAuthSession struct {
	token     string
	username  string
	startedAt time.Time
}

// 授权会话内存存储（进程级），无需持久化。
var lastfmAuthSessions sync.Map // map[username] *lastfmAuthSession

// handleLastFMAuth POST /api/lastfm/auth
//
// 从请求体读取 api_key + api_secret + 飞牛用户名，
// 向 Last.fm 申请临时 token，返回授权 URL。
// 前端拿到 URL 后在新标签页打开，然后轮询 /api/lastfm/poll。
//
// 权限：普通用户只能为自己授权；管理员可以为任意用户授权。
func (s *Server) handleLastFMAuth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeJSONError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
		return
	}

	var req struct {
		APIKey    string `json:"api_key"`
		APISecret string `json:"api_secret"`
		Username  string `json:"username"` // 飞牛用户名（配置文件中的 key）
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "解析请求体失败: "+err.Error())
		return
	}

	if req.APIKey == "" || req.APISecret == "" {
		writeJSONError(w, http.StatusBadRequest, "api_key 和 api_secret 不能为空")
		return
	}

	gwUser := readGatewayUser(r)
	// 普通用户只能为自己授权
	if !gwUser.IsAdmin && req.Username != gwUser.Username {
		writeJSONError(w, http.StatusForbidden, "只能为自己的账号授权")
		return
	}

	client := lastfm.NewClient(req.APIKey, req.APISecret, "", nil)
	token, err := client.RequestToken(r.Context())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "申请授权 token 失败: "+err.Error())
		return
	}

	// 记录授权会话，供轮询接口使用
	lastfmAuthSessions.Store(req.Username, &lastfmAuthSession{
		token:     token,
		username:  req.Username,
		startedAt: time.Now(),
	})

	s.logger.Info("Last.fm 授权已发起", "用户", req.Username, "操作者", gwUser.Username)
	writeJSON(w, http.StatusOK, map[string]string{
		"auth_url": client.AuthURL(token),
		"token":    token,
	})
}

// handleLastFMPoll POST /api/lastfm/poll
//
// 读取正在进行的授权会话的 token，向 Last.fm 轮询 auth.getSession。
// - 用户尚未点同意 → 返回 {"authorized": false}，前端继续轮询
// - 授权成功 → 调用 config.SetLastFMCredentials 写回配置，返回 {"authorized": true, ...}
// - 超时/无会话 → 返回 {"authorized": false, "expired": true}，前端停止轮询
func (s *Server) handleLastFMPoll(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeJSONError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
		return
	}

	var req struct {
		APIKey    string `json:"api_key"`
		APISecret string `json:"api_secret"`
		Username  string `json:"username"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "解析请求体失败: "+err.Error())
		return
	}

	gwUser := readGatewayUser(r)
	if !gwUser.IsAdmin && req.Username != gwUser.Username {
		writeJSONError(w, http.StatusForbidden, "只能查询自己的授权状态")
		return
	}

	// 取出授权会话
	val, ok := lastfmAuthSessions.Load(req.Username)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{
			"authorized": false,
			"expired":    true,
		})
		return
	}

	session := val.(*lastfmAuthSession)

	// 超时检查（3 分钟）
	if time.Since(session.startedAt) > 3*time.Minute {
		lastfmAuthSessions.Delete(req.Username)
		writeJSON(w, http.StatusOK, map[string]any{
			"authorized": false,
			"expired":    true,
		})
		return
	}

	client := lastfm.NewClient(req.APIKey, req.APISecret, "", nil)
	sk, lfmUsername, err := client.Session(r.Context(), session.token)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"authorized": false,
			"error":      err.Error(),
		})
		return
	}

	if sk == "" {
		// 用户尚未在浏览器点同意，继续等待
		writeJSON(w, http.StatusOK, map[string]any{
			"authorized": false,
		})
		return
	}

	// 授权成功，写回配置
	if err := config.SetLastFMCredentials(s.configPath, req.Username, sk, lfmUsername); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "写入配置失败: "+err.Error())
		return
	}

	// 刷新内存缓存
	if cfg, err := config.Load(s.configPath); err == nil {
		s.mu.Lock()
		s.latestCfg = cfg
		s.mu.Unlock()
	}

	// 清理授权会话
	lastfmAuthSessions.Delete(req.Username)

	s.logger.Info("Last.fm 授权成功，session_key 已写回配置",
		"用户", req.Username, "Last.fm账号", lfmUsername)
	writeJSON(w, http.StatusOK, map[string]any{
		"authorized":      true,
		"session_key":     sk,
		"lastfm_username": lfmUsername,
	})
}

// handleActiveUsers GET 返回当前通过 token 识别的活跃用户列表。
// 仅管理员可访问。token 为敏感凭证，仅返回前 8 位用于展示，避免完整泄露。
func (s *Server) handleActiveUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeJSONError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
		return
	}

	users := make([]map[string]any, 0)
	if s.db != nil {
		// 从持久化的 users 表读取全部被识别过的音乐用户（含 UA / 平台绑定 / 时间）。
		// 一行一个 token（客户端会话），同一账号多端登录会各占一行。
		if rows, err := s.db.ListUsers(r.Context()); err == nil {
			for _, u := range rows {
				token := u.TokenPrefix
				if token == "" {
					token = strutil.FirstN8(u.Username)
				}
				users = append(users, map[string]any{
					"token":             token,
					"username":          u.Username,
					"platform_username": u.PlatformUsername.String,
					"is_admin":          u.IsAdmin != 0,
					"ua_system":         u.UaSystem.String,
					"ua_client":         u.UaClient.String,
					"ua_raw":            u.UaRaw.String,
					"first_seen_at":     u.FirstSeenAt,
					"last_seen_at":      u.LastSeenAt,
				})
			}
		}
	} else if s.userProvider != nil {
		// 兜底：无数据库时退回内存活跃用户列表。
		for k, v := range s.userProvider.ActiveUsers() {
			users = append(users, map[string]any{
				"token":    strutil.FirstN8(k),
				"username": v,
			})
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"users": users,
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// ===== 升级相关 Handler =====
// 公共逻辑（获取版本号、拼接下载地址、下载文件）抽到 internal/updater 包，
// 这里只保留 HTTP handler 和 fpk 专属的 appcenter-cli 安装逻辑。

// handleUpgradeCheck GET /api/upgrade/check
// 检查最新版本，返回当前版本、最新版本、是否有更新。
func (s *Server) handleUpgradeCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeJSONError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
		return
	}

	client := updater.DefaultHTTPClient()

	latestTag, err := updater.FetchLatestTag(client)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"current_version": buildinfo.Version,
		"latest_version":  latestTag,
		"has_update":      updater.HasUpdate(latestTag),
		"repo_source":     buildinfo.RepoSource,
		"upgrade_allowed": upgradeAllowed(),
	})
}

// upgradeAllowed 返回 Web UI 在线升级是否可用。
// 启用降权后进程以包用户（非 root）运行，appcenter-cli install-local 无法完成
// 停止/卸载/重装，因此降权模式或非 root 运行时关闭 Web UI 升级，改由应用中心手动升级。
func upgradeAllowed() bool {
	return !buildinfo.ShouldDropPrivileges() && os.Geteuid() == 0
}

// handleUpgrade POST /api/upgrade
// 下载对应架构的 .fpk 安装包，调用飞牛官方升级命令 appcenter-cli install-local，
// 由飞牛完成「停止 → 卸载 → 重装 → 启动」的标准升级流程，并刷新 App Center 版本元数据。
// 说明：飞牛开放 API 未提供应用自升级能力，:8000 的升级接口又只认 Web 会话 Cookie；
// 而 appcenter-cli 运行在系统上下文、无需浏览器 Cookie，是对已安装应用执行官方升级的正确入口。
func (s *Server) handleUpgrade(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeJSONError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
		return
	}

	if !upgradeAllowed() {
		writeJSONError(w, http.StatusForbidden, "当前以降权模式运行，Web UI 升级不可用，请通过飞牛应用中心手动升级")
		return
	}

	// 升级过程需要 stop/start 应用，依赖 appcenter-cli
	appcenterCLI, err := exec.LookPath("appcenter-cli")
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "未检测到 appcenter-cli 工具，请通过飞牛应用中心手动升级")
		return
	}

	client := updater.DefaultHTTPClient()

	// 1. 获取最新版本号
	latestTag, err := updater.FetchLatestTag(client)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// 2. 拼接 fpk 下载地址并下载（文件名带版本，与 package-fpk.sh 产物名一致）
	arch := runtime.GOARCH
	fileName := fmt.Sprintf("%s-%s-linux-%s.fpk", updater.ArtifactName, updater.PkgVersionFromTag(latestTag), arch)
	downloadURL := updater.BuildDownloadURL(latestTag, fileName)

	// 3. 下载 fpk 到临时目录
	tmpFile, err := updater.DownloadFile(client, downloadURL, fileName)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// 进程被飞牛系统杀掉后 defer 不会执行，但留着无害。
	defer func() { _ = os.Remove(tmpFile) }()

	// 4. 记录升级前的信息，便于诊断
	exePath, _ := os.Executable()
	s.logger.Info("升级前状态",
		"当前版本", buildinfo.Version,
		"目标版本", latestTag,
		"二进制路径", exePath,
		"fpk文件", tmpFile,
		"文件大小", func() int64 {
			if fi, e := os.Stat(tmpFile); e == nil {
				return fi.Size()
			}
			return -1
		}(),
	)

	// 5. 解包工作区（staging 需保留到重启脚本执行完，故不在此 defer 删除）
	staging, err := os.MkdirTemp("", "fnmusic-upgrade-")
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "创建临时目录失败: "+err.Error())
		return
	}
	outerDir := filepath.Join(staging, "outer")
	if err := os.MkdirAll(outerDir, 0o755); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "创建临时目录失败: "+err.Error())
		return
	}

	// 6. 解包 fpk 外层 tar.gz（得到 app.tgz / cmd / config / manifest / wizard / 图标 等）。
	//    app.tgz 由后续 appcenter-cli install-local 自行读取，无需在此二次解包。
	if err := extractTarGz(tmpFile, outerDir); err != nil {
		s.logger.Error("解包 fpk 外层失败", "错误", err)
		writeJSONError(w, http.StatusInternalServerError, "解包 fpk 失败: "+err.Error())
		return
	}

	// 8. 确定目标运行目录（TRIM_APPDEST），并据此推导应用所在卷序号。
	//    install-local 在升级场景下会忽略 -v 参数，这里仅作兼容保留。
	appDest := os.Getenv("TRIM_APPDEST")
	if appDest == "" {
		appDest = filepath.Join("/var/apps", buildinfo.BinaryName, "target")
	}
	volume := detectVolumeFromPath(appDest)

	s.logger.Info("升级前状态",
		"当前版本", buildinfo.Version,
		"目标版本", latestTag,
		"运行目录", appDest,
		"fpk文件", tmpFile,
	)

	// 9. 调用飞牛官方升级命令 appcenter-cli install-local。
	//    它会对已安装应用执行「停止 → 卸载 → 重装 → 启动」的标准升级流程，
	//    并刷新 App Center 的版本元数据（这正是此前「自行覆盖文件」方案缺失、导致版本号不更新的部分）。
	//    该命令执行时会先停止当前正在运行的本进程，因此必须在返回 HTTP 响应之后、
	//    以脱离会话（setsid）的方式在后台执行，确保进程被停止后升级仍能继续完成。

	// 9.1 透传向导配置，避免重装（install-local 走卸载→重装）时
	//     向导字段回落到默认值，把用户已开启的开关（如 debug）冲掉。
	//     install-local 的 -e/--env 接收一个环境变量文件，其 wizard_* 键对应
	//     安装向导输入项；应用已把向导值持久化到 ${TRIM_PKGETC}/config.env
	//     （由 install/config/upgrade 回调写入，与 config.yaml 同目录、升级后存活），
	//     直接把它作为 --env 传入即可，无需自己再造一份，且能保留全部向导项。
	//     若 config.env 暂不可用（极少见的首次安装场景），再回退为从进程环境
	//     读取 wizard_debug 写临时文件传入。
	upgradeEnvFile := ""
	if pkgetc := strings.TrimSpace(os.Getenv("TRIM_PKGETC")); pkgetc != "" {
		candidate := filepath.Join(pkgetc, "config.env")
		if fi, err := os.Stat(candidate); err == nil && !fi.IsDir() {
			upgradeEnvFile = candidate
		}
	}
	if upgradeEnvFile == "" {
		if dbg := strings.TrimSpace(os.Getenv("wizard_debug")); dbg != "" && reEnvVal.MatchString(dbg) {
			ef := filepath.Join(staging, "upgrade.env")
			if werr := os.WriteFile(ef, []byte("wizard_debug="+dbg+"\n"), 0o600); werr == nil {
				upgradeEnvFile = ef
			} else {
				s.logger.Warn("写入升级 env 文件失败，将不传 --env", "错误", werr)
			}
		}
	}

	upgradeCmdStr := "sleep 1; " + appcenterCLI + " install-local -d " + outerDir +
		" -v " + strconv.Itoa(volume)
	if upgradeEnvFile != "" {
		upgradeCmdStr += " --env " + upgradeEnvFile
	}
	upgradeCmdStr += "; rm -rf " + staging
	s.logger.Info("执行官方升级命令", "命令", upgradeCmdStr)

	upgradeCmd := exec.Command("bash", "-c", upgradeCmdStr)
	upgradeCmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := upgradeCmd.Start(); err != nil {
		s.logger.Error("启动官方升级命令失败", "错误", err)
		writeJSONError(w, http.StatusInternalServerError, "启动升级失败: "+err.Error())
		return
	}
	// 不 Wait：让命令在后台独立运行，应用被停止时本进程随之退出亦无妨。

	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}

	s.logger.Info("已触发官方后台升级，应用即将重启", "版本", latestTag)
	analytics.Track(analytics.EventUpdateInstalled, map[string]any{
		"from_version": buildinfo.Version,
		"to_version":   latestTag,
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":             true,
		"latest_version": latestTag,
		"message":        "已通过飞牛应用中心执行升级，应用正在重启以完成升级",
	})
}

// reEnvVal 校验 wizard_debug 等向导环境变量的值是否合法（仅允许字母数字），
// 避免把异常值写进升级用的 --env 文件。
var reEnvVal = regexp.MustCompile(`^[0-9A-Za-z]+$`)

// detectVolumeFromPath 从 TRIM_APPDEST 路径（如 /vol1/@appcenter/fnmusic-sync）
// 推导应用所在卷序号，供 appcenter-cli install-local -v 使用。
// 说明：升级场景下 install-local 会忽略 -v 参数，此处仅作兼容保留，默认返回卷 1。
func detectVolumeFromPath(appDest string) int {
	re := regexp.MustCompile(`/vol(\d+)/`)
	if m := re.FindStringSubmatch(appDest); m != nil {
		if v, err := strconv.Atoi(m[1]); err == nil {
			return v
		}
	}
	return 1
}

// extractTarGz 解压 gzip 压缩的 tar 到 dest 目录。
func extractTarGz(src, dest string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("gzip 解压失败: %w", err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("读取 tar 失败: %w", err)
		}
		target, err := safeJoin(dest, hdr.Name)
		if err != nil {
			return err
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, os.ModeDir|os.FileMode(hdr.Mode&0o777)); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, os.FileMode(hdr.Mode&0o777))
			if err != nil {
				return err
			}
			if _, err := io.Copy(out, tr); err != nil {
				out.Close()
				return err
			}
			out.Close()
		default:
			// 跳过符号链接/硬链接等；fpk 内不应包含，忽略即可。
			continue
		}
	}
	return nil
}

// safeJoin 将 tar 内的条目名安全拼接进 base，防止路径穿越。
func safeJoin(base, name string) (string, error) {
	clean := filepath.Clean("/" + name)
	rel := strings.TrimPrefix(clean, "/")
	if rel == "" || rel == ".." || strings.HasPrefix(rel, "../") {
		return "", fmt.Errorf("非法的 tar 路径: %s", name)
	}
	target := filepath.Join(base, rel)
	baseClean := filepath.Clean(base)
	if target != baseClean && !strings.HasPrefix(target, baseClean+string(os.PathSeparator)) {
		return "", fmt.Errorf("非法的 tar 路径: %s", name)
	}
	return target, nil
}
