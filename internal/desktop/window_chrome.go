package desktop

import (
	"log"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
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
	var disposeToolbar func()
	if a.macOS {
		disposeToolbar = attachMacToolbar(a, win)
	}
	if !a.macOS {
		iconPNG, err := nativeAssets.ReadFile("resources/app-icon.png")
		if err == nil {
			err = win.SetIcon(iconPNG)
		}
		if err != nil {
			log.Print("设置窗口图标失败：", err)
		}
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
			if disposeToolbar != nil {
				disposeToolbar()
			}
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
				a.refreshView()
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
		opts.TitleBarStyle = mygo.TitleBarDefault
		opts.TitleBarHeight = 0
		opts.Vibrancy = mygo.VibrancyWindow
	}
	return opts
}

func (a *app) contentTitleHeight() float32 {
	if a.macOS {
		return 0
	}
	return titleHeight
}

func (a *app) contentToolbarHeight() float32 {
	if a.macOS {
		return 0
	}
	return toolbarHeight
}

func (a *app) appModalOpen() bool {
	return a.studyOpen || a.retryOpen || a.updates.notesOpen || a.share.open || a.ai.Open ||
		a.examSetupOpen || a.examResumeOpen || a.examExitOpen || a.historyOpen || a.settingsOpen ||
		a.restoreOpen || a.restoreBusy || a.updates.confirmOpen || a.updates.installing ||
		a.importOpen || a.deleteOpen || a.wrongClearOpen || a.wrongClearBusy || a.helpOpen ||
		a.resetPracticeOpen || a.finishOpen || a.examDiscarding
}

type macCommand struct {
	id, label, symbol string
	allowed           func() bool
	run               func()
}

// The system toolbar and the menu bar use the same actions and availability.
func (a *app) macStudyCommands() []macCommand {
	return []macCommand{
		{"browse", "选题练习", "list.bullet.rectangle", func() bool { return a.exam == nil && a.bank != "" && !a.onlyWrong }, a.openStudy},
		{"exam", "开始考试", "square.and.pencil", func() bool { return a.exam == nil && !a.ai.Busy && !a.ai.Saving }, a.openExamSetup},
		{"history", "学习记录", "clock.arrow.circlepath", func() bool { return true }, a.openHistory},
	}
}

func (a *app) macToolbarCommands() []macCommand {
	always := func() bool { return true }
	return append(a.macStudyCommands(),
		macCommand{"settings", "设置", "gearshape", always, a.openSettings},
		macCommand{"help", "功能引导", "questionmark.circle", always, func() { a.helpOpen = true }},
	)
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
			a.win.Update(func() { action(); a.refreshView() })
		}
	}
	var studyMenu []*mygo.MenuItem
	for _, cmd := range a.macStudyCommands() {
		studyMenu = append(studyMenu, &mygo.MenuItem{Label: cmd.label + "…", Click: whenAvailable(cmd.run, cmd.allowed)})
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
		{Label: "学习", Submenu: studyMenu},
		{Label: "显示", Submenu: []*mygo.MenuItem{{Role: mygo.RoleToggleFullScreen}}},
		{Role: mygo.RoleWindowMenu},
		{Label: "帮助", Submenu: []*mygo.MenuItem{
			{Label: "功能引导", Click: whenAvailable(func() { a.helpOpen = true }, func() bool { return true })},
		}},
	}))
}
