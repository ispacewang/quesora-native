package desktop

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ispacewang/quesora-native/internal/buildinfo"
)

func TestReleaseNotesVersionTracking(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "questions.db")
	for _, turn := range []struct {
		version string
		popup   bool
	}{
		{"0.1.0-preview.10", false},
		{"0.1.0-preview.10", false},
		{"0.1.0-preview.11", true},
		{"0.1.0-preview.11", false},
		{"0.1.0-preview.9", false},
		{"0.1.0-preview.11", false},
		{"0.1.0", true},
	} {
		_, statErr := os.Stat(filename)
		a := newApp()
		store, err := openQuestionStore(filename)
		if err != nil {
			t.Fatal(err)
		}
		a.store = store
		err = a.prepareReleaseNotes(turn.version, statErr == nil)
		if closeErr := store.Close(); closeErr != nil {
			t.Fatal(closeErr)
		}
		if err != nil || a.updates.notesOpen != turn.popup {
			t.Fatalf("version %s: expected popup %t, got %t (%v)", turn.version, turn.popup, a.updates.notesOpen, err)
		}
	}
}

func TestReleaseNotesLegacyUpgradeAndRestore(t *testing.T) {
	dir := t.TempDir()
	a := newApp()
	store, err := openQuestionStore(filepath.Join(dir, "questions.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a.store = store
	backup := filepath.Join(dir, "older.db")
	if err := store.BackupTo(backup); err != nil {
		t.Fatal(err)
	}
	const version = "0.1.0-preview.11"
	if err := a.prepareReleaseNotes(version, true); err != nil || !a.updates.notesOpen {
		t.Fatalf("legacy upgrade must display the announcement: %v", err)
	}
	if _, err := store.restoreFrom(backup); err != nil {
		t.Fatal(err)
	}
	a = newApp()
	a.store = store
	if err := a.prepareReleaseNotes(version, true); err != nil || a.updates.notesOpen {
		t.Fatalf("data restore must not replay the announcement: %v", err)
	}
}

func TestReleaseNotesManualAccessAndLayout(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, 1450, 1050)
	click(t, tt, "设置")
	click(t, tt, "查看更新公告")
	if !a.updates.notesOpen || !tt.HasText("当前版本 v"+buildinfo.Version) || !tt.HasText("macOS 原生窗口预览") {
		t.Fatal("manual access did not display the current version and its changes")
	}
	narrow := ui.NewTester(a.view, 800, 500)
	if r, ok := narrow.Find("关闭更新公告"); !ok || r.H <= 0 || r.Y+r.H > 500 {
		t.Fatalf("close button is clipped: %+v", r)
	}
	click(t, tt, "关闭更新公告")
	if a.updates.notesOpen || !a.settingsOpen {
		t.Fatal("closing the announcement should return to settings")
	}
	click(t, tt, "查看更新公告")
	if !a.updates.notesOpen {
		t.Fatal("manual reopening failed")
	}
}
