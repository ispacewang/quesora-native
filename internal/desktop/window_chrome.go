package desktop

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"log"
	"path/filepath"
	"time"
)

// A macOS worker can finish while the main window is closed. Apply the update
// on the app thread and redraw whichever window is current.
func (a *app) dispatchMacUpdate(fn func()) {
	mygo.RunOnMain(func() {
		fn()
		if a.win != nil {
			a.win.Invalidate()
		}
	})
}

func (a *app) openMainWindow() {
	win := mygo.NewWindow(a.windowOptions())
	a.win = win
	iconPNG, err := nativeAssets.ReadFile("resources/app-icon.png")
	if err == nil {
		err = win.SetIcon(iconPNG)
	}
	if err != nil {
		log.Print("设置窗口图标失败：", err)
	}
	if !a.macOS {
		a.dispatch = win.Update
	}
	a.configureShare(win)
	a.pickBackup = func() (string, error) {
		return mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: win, Title: "备份全部题库与记录", DefaultPath: "Quesora备份-" + time.Now().Format("20060102-150405") + ".db", Filters: []mygo.FileFilter{{Name: "Quesora 数据备份", Extensions: []string{"db"}}}})
	}
	a.pickRestore = func() (string, error) {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: win, Title: "选择原生数据库备份", Filters: []mygo.FileFilter{{Name: "Quesora 数据备份", Extensions: []string{"db"}}}})
		if err != nil || len(paths) == 0 {
			return "", err
		}
		return paths[0], nil
	}
	if a.store != nil {
		a.showDataFolder = func() error { return mygo.Shell.OpenPath(filepath.Dir(a.store.path())) }
	}
	a.pickFile = func() ([]string, error) {
		return mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: win, Title: "上传题库", Filters: []mygo.FileFilter{{Name: "题库文件", Extensions: []string{"xlsx", "xls", "csv"}}}})
	}

	win.OnClosed(func() {
		if a.macOS {
			a.win = nil
			a.stopQuickAdvance()
			a.persistWindowSession()
			return
		}
		a.shutdown()
	})
	win.OnFileDrop(func(e *mygo.FileDropEvent) {
		paths := append([]string(nil), e.Paths...)
		win.Update(func() {
			if !a.closed {
				a.startImport(paths)
			}
		})
	})
}

func (a *app) persistWindowSession() {
	if !a.restoreBusy {
		a.persistPreferences()
		a.persistExamDraft()
	}
}

func (a *app) shutdown() {
	if a.themeOff != nil {
		a.themeOff()
	}
	if a.ai.cancel != nil {
		a.ai.cancel()
	}
	if a.updates.cancel != nil {
		a.updates.cancel()
	}
	a.stopExamDraftTimer()
	a.persistWindowSession()
	a.closed = true
}

func (a *app) windowOptions() mygo.WindowOptions {
	opts := mygo.WindowOptions{
		Title: "Quesora · 原生界面还原", Width: 1450, Height: 800, MinWidth: 800, MinHeight: 500,
		TitleBarStyle: mygo.TitleBarHidden, TitleBarHeight: int(titleHeight), Vibrancy: mygo.VibrancyMica,
		Content: ui.View(a.view),
	}
	if a.macOS {
		opts.Title = "Quesora"
		opts.TitleBarStyle = mygo.TitleBarHiddenInset
		opts.TrafficLightPosition = &mygo.Point{X: 14, Y: 15}
		opts.Vibrancy = mygo.VibrancyWindow
	}
	return opts
}

func (a *app) appModalOpen() bool {
	return a.studyOpen || a.retryOpen || a.updates.notesOpen || a.share.open || a.ai.Open ||
		a.examSetupOpen || a.examResumeOpen || a.examExitOpen || a.historyOpen || a.settingsOpen ||
		a.restoreOpen || a.restoreBusy || a.updates.confirmOpen || a.updates.installing ||
		a.importOpen || a.deleteOpen || a.wrongClearOpen || a.wrongClearBusy || a.helpOpen ||
		a.resetPracticeOpen || a.finishOpen || a.examDiscarding
}

func (a *app) configureMacMenu() {
	// Native edit and window roles preserve responder-chain shortcuts and AppKit actions.
	whenAvailable := func(action func(), allowed func() bool) func(*mygo.MenuItem, *mygo.Window) {
		return func(_ *mygo.MenuItem, focused *mygo.Window) {
			if a.closed || a.appModalOpen() || !allowed() || (focused != nil && focused != a.win) {
				return
			}
			if a.win == nil {
				a.openMainWindow()
			}
			a.win.Update(action)
		}
	}
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu, Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleAbout},
			{Label: "设置…", Accelerator: "Cmd+,", Click: whenAvailable(a.openSettings, func() bool { return true })},
			mygo.Separator(),
			{Role: mygo.RoleServices},
			mygo.Separator(),
			{Role: mygo.RoleHide}, {Role: mygo.RoleHideOthers}, {Role: mygo.RoleUnhide},
			mygo.Separator(), {Role: mygo.RoleQuit},
		}},
		{Label: "文件", Submenu: []*mygo.MenuItem{
			{Label: "导入题库…", Accelerator: "Cmd+O", Click: whenAvailable(func() {
				a.openImport()
				a.pickQuestionFile()
			}, func() bool { return a.exam == nil && !a.importBusy })},
			mygo.Separator(), {Role: mygo.RoleClose},
		}},
		{Role: mygo.RoleEditMenu},
		{Label: "显示", Submenu: []*mygo.MenuItem{{Role: mygo.RoleToggleFullScreen}}},
		{Role: mygo.RoleWindowMenu},
	}))
}
