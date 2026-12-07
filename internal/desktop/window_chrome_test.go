package desktop

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestMacWindowOptionsAndTrafficLightClearance(t *testing.T) {
	a := newApp()
	a.macOS = true
	opts := a.windowOptions()
	if opts.TitleBarStyle != mygo.TitleBarHiddenInset || opts.Frameless || opts.HideWindowButtons || opts.TrafficLightPosition == nil {
		t.Fatalf("native window controls must remain enabled: %+v", opts)
	}
	for _, width := range []int{800, 1450} {
		for _, bar := range []ui.TitleBar{{Height: 44, Left: 82, Bottom: 29}, {}} {
			tt := ui.NewTester(a.view, width, 500)
			tt.SetTitleBar(bar)
			version, found := tt.Find("应用版本")
			if !found || version.X < bar.Left || version.Y+version.H > titleHeight {
				t.Fatalf("title overlaps native controls: %+v, bar %+v", version, bar)
			}
			for _, label := range []string{"关闭窗口", "最小化", "最大化"} {
				if _, found := tt.Find(label); found {
					t.Fatalf("duplicate window control on macOS: %s", label)
				}
			}
			if settings, ok := tt.Find("设置"); !ok || settings.Y < titleHeight {
				t.Fatalf("toolbar is not below the title bar: %+v", settings)
			}
		}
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
