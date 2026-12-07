package desktop

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestMacWindowUsesOnlySystemChrome(t *testing.T) {
	a := newApp()
	a.macOS = true
	opts := a.windowOptions()
	if opts.TitleBarStyle != mygo.TitleBarDefault || opts.Frameless || opts.HideWindowButtons || opts.TrafficLightPosition != nil {
		t.Fatalf("native window controls must remain enabled: %+v", opts)
	}
	for _, width := range []int{800, 1450} {
		tt := ui.NewTester(a.view, float32(width), 500)
		for _, label := range []string{"关闭窗口", "最小化", "最大化", "应用版本", "功能引导", "考试"} {
			if _, found := tt.Find(label); found {
				t.Fatalf("duplicate system chrome in macOS content: %s", label)
			}
		}
		if tabs, ok := tt.Find("题库标签栏"); !ok || tabs.Y > 1 {
			t.Fatalf("question bank should begin directly below system chrome: %+v", tabs)
		}
		a.historyOpen = true
		a.refreshView()
		tt.Frame()
		if panel, ok := tt.Find("我的记录面板"); !ok || panel.Y < 0 || panel.Y+panel.H > 501 {
			t.Fatalf("history drawer must fit native content bounds: %+v", panel)
		}
		a.historyOpen = false
	}
}

func TestMacToolbarSettingsAndHelpActions(t *testing.T) {
	a := newApp()
	a.macOS = true
	commands := make(map[string]macCommand)
	for _, cmd := range a.macToolbarCommands() {
		commands[cmd.id] = cmd
	}
	for _, id := range []string{"browse", "exam", "history", "settings", "help"} {
		if cmd, ok := commands[id]; !ok || cmd.symbol == "" || cmd.run == nil {
			t.Fatalf("missing native toolbar action: %s", id)
		}
	}
	commands["settings"].run()
	if !a.settingsOpen {
		t.Fatal("native settings action did not open settings")
	}
	a.settingsOpen = false
	commands["help"].run()
	if !a.helpOpen {
		t.Fatal("native help action did not open the guide")
	}
}

func TestMacSettingsUsePlatformActions(t *testing.T) {
	a := newApp()
	a.macOS = true
	a.openSettings()
	tt := ui.NewTester(a.view, 1450, 1000)
	if !tt.HasText("AI 功能将在接入 macOS 钥匙串后开放。") {
		t.Fatal("missing AI availability status")
	}
	for _, label := range []string{"检查更新", "配置AI服务商"} {
		if _, found := tt.Find(label); found {
			t.Fatalf("Windows-only action offered on macOS: %s", label)
		}
	}
	click(t, tt, "查看更新公告")
	if !a.updates.notesOpen {
		t.Fatal("release announcements unavailable on macOS")
	}
}

func TestMacDataLivesOutsideBundle(t *testing.T) {
	config := filepath.Join(t.TempDir(), "Library", "Application Support")
	loc, err := macDataLocation(config)
	if err != nil || loc.Dir != filepath.Join(config, "QuesoraNative", "data") || loc.Installed {
		t.Fatalf("unexpected macOS data location: %+v (%v)", loc, err)
	}
	if _, err := macDataLocation("relative"); err == nil {
		t.Fatal("relative macOS data paths must be rejected")
	}
}
