package analytics

import (
	"testing"

	"cnb.cool/dtapp/fnmusic-sync/internal/buildinfo"
)

// resetGate 重置门控相关变量，避免用例之间互相污染。
func resetGate(t *testing.T) {
	t.Helper()

	oldToken := buildinfo.PosthogToken
	oldVersion := buildinfo.Version
	oldDeviceOK := deviceOK

	t.Cleanup(func() {
		buildinfo.PosthogToken = oldToken
		buildinfo.Version = oldVersion

		mu.Lock()
		deviceOK = oldDeviceOK
		mu.Unlock()

		enabled.Store(false)
	})

	// 清掉可能残留的 client。
	closeClient()
}

// 默认必须关闭：没有任何显式开启时不能上报。
func TestDisabledByDefault(t *testing.T) {
	resetGate(t)

	buildinfo.PosthogToken = "phc_test"
	buildinfo.Version = "v1.0.0"

	mu.Lock()
	deviceOK = true
	mu.Unlock()

	if Enabled() {
		t.Fatal("用户未开启时 Enabled() 必须为 false（默认关闭）")
	}
}

func TestEnabledGates(t *testing.T) {
	resetGate(t)

	mu.Lock()
	deviceOK = true
	mu.Unlock()
	buildinfo.Version = "v1.0.0"

	cases := []struct {
		name  string
		token string
		on    bool
		dev   bool
		want  bool
	}{
		{name: "全部满足", token: "phc_test", on: true, want: true},
		{name: "未注入 token", token: "", on: true, want: false},
		{name: "用户关闭", token: "phc_test", on: false, want: false},
		{name: "dev 构建拦截", token: "phc_test", on: true, dev: true, want: false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			buildinfo.PosthogToken = c.token
			buildinfo.Version = "v1.0.0"
			if c.dev {
				buildinfo.Version = "dev"
			}
			enabled.Store(c.on)

			if got := Enabled(); got != c.want {
				t.Fatalf("Enabled() = %v, want %v", got, c.want)
			}
		})
	}
}

// 设备 ID 不可用时必须不上报（宁可丢失统计，也不发无法归属的数据）。
func TestEnabledRequiresDeviceID(t *testing.T) {
	resetGate(t)

	buildinfo.PosthogToken = "phc_test"
	buildinfo.Version = "v1.0.0"
	enabled.Store(true)

	mu.Lock()
	deviceOK = false
	mu.Unlock()

	if Enabled() {
		t.Fatal("设备 ID 不可用时 Enabled() 必须为 false")
	}
}

// 关闭开关后必须立刻释放 client（停止连网）。
func TestSetEnabledClosesClient(t *testing.T) {
	resetGate(t)

	buildinfo.PosthogToken = ""
	buildinfo.Version = "v1.0.0"

	SetEnabled(true)
	SetEnabled(false)

	mu.RLock()
	has := hasClient
	mu.RUnlock()

	if has {
		t.Fatal("关闭开关后不应保留 client")
	}
}

// 门控关闭时，上报入口必须是空操作（不建连、不 panic）。
func TestTrackAndAppStartedAreNoopWhenDisabled(t *testing.T) {
	resetGate(t)

	buildinfo.PosthogToken = "phc_test"
	buildinfo.Version = "v1.0.0"

	Track(EventAppStarted, map[string]any{"a": 1})
	Identify(map[string]any{"b": 2})
	AppStarted("1.0.0", "release")

	mu.RLock()
	has := hasClient
	mu.RUnlock()

	if has {
		t.Fatal("上报关闭时不应创建 client")
	}
}

// 事件名是对外契约（PostHog 面板靠它出图），改名等于丢历史数据。
func TestEventNamesAreStable(t *testing.T) {
	want := map[string]string{
		"app_started":      EventAppStarted,
		"update_installed": EventUpdateInstalled,
	}

	for name, got := range want {
		if got != name {
			t.Fatalf("事件名被改动: %q（应保持 %q）", got, name)
		}
	}
}
