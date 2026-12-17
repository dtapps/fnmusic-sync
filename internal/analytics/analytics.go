// Package analytics 提供统一的匿名使用统计上报（基于 PostHog）。
//
// 设计要点：
//   - 门控：PosthogToken 非空 + 匿名设备 ID 可用 + 非 dev 构建 + 用户在
//     config.yaml 的 analytics.enabled 打开，四者同时满足才上报（默认关闭）。
//   - 配置来源：main / webui 在配置加载、热更新、Web UI 保存后调用 SetEnabled
//     同步开关状态，本包不直接读写配置文件（fpk 与非 fpk 最终都落到配置文件）。
//   - 匿名：设备 ID 取自 machineid.ProtectedID("fnmusic-sync")（按应用名 HMAC 的
//     机器指纹，匿名且稳定）；获取失败则不上报。不收集任何用户信息。
//   - 隐私：开关关闭后立刻关闭 client、停止连网。
package analytics

import (
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"

	"cnb.cool/dtapp/fnmusic-sync/internal/buildinfo"
	"github.com/denisbrodbeck/machineid"
	"github.com/posthog/posthog-go/v2"
)

// PostHog Token 统一由 buildinfo.PosthogToken 经 -ldflags 注入，不读取任何环境变量。

// endpoint PostHog 上报地址（云版 US 默认；自托管改成对应的实例地址）。
const endpoint = "https://us.i.posthog.com"

// appName 上报时携带的应用标识，用于在同一 PostHog 实例多应用/多构建时区分。
const appName = "fnmusic-sync"

// 事件名常量（对 PostHog 面板是对外契约，改名等于丢历史数据）。
const (
	EventAppStarted      = "app_started"
	EventUpdateInstalled = "update_installed"
)

var (
	mu        sync.RWMutex
	client    posthog.Client
	hasClient bool
	deviceID  string
	deviceOK  bool
	// enabled 用户开关（来自配置文件 analytics.enabled），默认关闭。
	enabled atomic.Bool
	// logger 由 Init 注入（未注入时回退 slog.Default）。
	logger *slog.Logger
)

// log 返回本包的 logger，未注入时回退到 slog.Default。
func log() *slog.Logger {
	if logger != nil {
		return logger
	}

	return slog.Default()
}

// Init 初始化匿名设备 ID（machineid），并注入主日志 logger（可为 nil，回退 slog.Default）。
// 必须在开始上报之前调用；若 machineid 不可用，deviceOK=false，
// 后续上报会被 Enabled 拦截（错误即不上报）。
func Init(l *slog.Logger) {
	if l != nil {
		logger = l
	}

	id, err := machineid.ProtectedID(appName)
	if err != nil {
		log().Warn("匿名统计设备 ID 获取失败，将不上报", "error", err)
		mu.Lock()
		deviceID = ""
		deviceOK = false
		mu.Unlock()

		return
	}

	mu.Lock()
	deviceID = id
	deviceOK = true
	mu.Unlock()
}

// devModeBlocks 当前是否处于"禁止上报"的 dev 态（本地未注入版本号的构建）。
func devModeBlocks() bool {
	return buildinfo.IsDev()
}

// SetEnabled 由配置加载 / 热更新 / Web UI 开关调用：更新门控并在关闭时停止连网。
func SetEnabled(on bool) {
	enabled.Store(on)

	if !on {
		closeClient()

		return
	}

	ensureClient()
}

// Enabled 当前是否允许上报：token 非空 + 设备 ID 可用 + 非 dev 构建 + 用户开启开关。
func Enabled() bool {
	if buildinfo.PosthogToken == "" || devModeBlocks() || !enabled.Load() {
		return false
	}

	mu.RLock()
	defer mu.RUnlock()

	return deviceOK
}

// state 返回当前是否上报及原因，用于启动日志（便于从日志确认为什么没上报）。
func state() (bool, string) {
	switch {
	case buildinfo.PosthogToken == "":
		return false, "未注入 PosthogToken"
	case devModeBlocks():
		return false, "dev 构建不上报"
	case !enabled.Load():
		return false, "用户未开启"
	}

	mu.RLock()
	ok := deviceOK
	mu.RUnlock()

	if !ok {
		return false, "设备 ID 不可用"
	}

	return true, "已开启"
}

// ensureClient 按需建立 client（仅当 token 非空且非 dev 构建）。已建立则直接返回。
func ensureClient() posthog.Client {
	mu.RLock()
	if hasClient {
		c := client
		mu.RUnlock()

		return c
	}
	mu.RUnlock()

	key := buildinfo.PosthogToken
	if key == "" || devModeBlocks() {
		return nil
	}

	// 必须自传 Transport：本项目的 http.DefaultTransport 可能被包裹层替换，
	// posthog-go 在 transport==nil 时会断言默认类型，断言失败会 panic。
	//
	// DisableGeoIP：默认 nil 会禁用 GeoIP 归属，这里显式 Ptr(false) 放开，
	// 让 PostHog 按请求 IP 做粗粒度地理归属（国家/地区/城市，不含精确位置）。
	// IsServer：默认 nil 会把事件标为 server-side，而 server 事件不做 GeoIP 归因；
	// 本程序运行在用户 NAS 上，应 Ptr(false) 以客户端身份上报。
	c, err := posthog.NewWithConfig(key, posthog.Config{
		Endpoint:               endpoint,
		Transport:              http.DefaultTransport,
		DisableGeoIP:           new(false),
		IsServer:               new(false),
		DefaultEventProperties: posthog.NewProperties().Set("app_name", appName),
	})
	if err != nil {
		log().Warn("匿名统计 client 初始化失败", "error", err)

		return nil
	}

	mu.Lock()
	client = c
	hasClient = true
	mu.Unlock()

	return c
}

// Track 上报一个自定义事件。内部已做开关/构建模式门控，调用方无需判断。
func Track(event string, props map[string]any) {
	if !Enabled() {
		return
	}

	c := ensureClient()
	if c == nil {
		return
	}

	p := posthog.NewProperties()
	for k, v := range props {
		p.Set(k, v)
	}

	if err := c.Enqueue(posthog.Capture{DistinctId: deviceID, Event: event, Properties: p}); err != nil {
		log().Warn("匿名统计事件上报失败", "event", event, "error", err)
	}
}

// Identify 设置设备级 person 属性（版本/渠道等），使后续事件自动继承。
func Identify(props map[string]any) {
	if !Enabled() {
		return
	}

	c := ensureClient()
	if c == nil {
		return
	}

	p := posthog.NewProperties()
	for k, v := range props {
		p.Set(k, v)
	}
	p.Set("app_name", appName)
	// project_id 来自 buildinfo 注入，作为 person 属性便于在同一 PostHog 实例多项目时分组。
	if buildinfo.PosthogProjectID != "" {
		p.Set("project_id", buildinfo.PosthogProjectID)
	}

	if err := c.Enqueue(posthog.Identify{DistinctId: deviceID, Properties: p}); err != nil {
		log().Warn("匿名统计设备属性上报失败", "error", err)
	}
}

// AppStarted 启动时上报：Identify 设备属性 + 发 app_started 事件。
// 无论是否上报都会打印一行状态日志，便于从日志确认开关状态。
func AppStarted(appVersion, channel string) {
	on, reason := state()
	log().Info("匿名统计状态", "enabled", on, "reason", reason)

	body := map[string]any{
		"app_version": appVersion,
		"channel":     channel,
	}
	Identify(body)
	Track(EventAppStarted, body)
}

// Close 应用退出时调用：冲刷并关闭 client（停止连网）。
func Close() {
	closeClient()
}

func closeClient() {
	mu.Lock()
	defer mu.Unlock()

	if hasClient && client != nil {
		_ = client.Close()
		hasClient = false
		client = nil
	}
}
