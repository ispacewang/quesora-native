package desktop

import (
	"log"
	"sync"

	"github.com/ebitengine/purego/objc"
	"github.com/egoist/mygo"
)

const (
	macUnifiedToolbarStyle = 3  // NSWindowToolbarStyleUnified
	macTitleHidden         = 1  // NSWindowTitleHidden
	macLayoutLeft          = 1  // NSLayoutAttributeLeft
	macLayoutCenterY       = 10 // NSLayoutAttributeCenterY
)

type macViewSize struct {
	width, height float64
}

type macToolbarSession struct {
	app      *app
	win      *mygo.Window
	commands []macCommand
}

// AppKit invokes toolbar delegate methods on its main thread.
var macToolbarSessions = map[objc.ID]macToolbarSession{}

var macToolbarDelegate = sync.OnceValues(func() (objc.Class, error) {
	method := func(name string, fn any) objc.MethodDef {
		return objc.MethodDef{Cmd: objc.RegisterName(name), Fn: fn}
	}
	return objc.RegisterClass("QuesoraNativeToolbarDelegate", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		method("toolbarAllowedItemIdentifiers:", macToolbarIdentifiers),
		method("toolbarDefaultItemIdentifiers:", macToolbarIdentifiers),
		method("toolbar:itemForItemIdentifier:willBeInsertedIntoToolbar:", macToolbarItem),
		method("validateToolbarItem:", macToolbarValidate),
		method("performQuesoraToolbarCommand:", macToolbarPerform),
	})
})

func macMessage(receiver objc.ID, selector string, args ...any) objc.ID {
	return receiver.Send(objc.RegisterName(selector), args...)
}

func macString(text string) objc.ID {
	return macMessage(objc.ID(objc.GetClass("NSString")), "stringWithUTF8String:", text)
}

func attachMacTitleBrand(window objc.ID) {
	app := macMessage(objc.ID(objc.GetClass("NSApplication")), "sharedApplication")
	icon := macMessage(macMessage(app, "applicationIconImage"), "copy")
	if icon == 0 {
		return
	}
	defer macMessage(icon, "release")
	macMessage(icon, "setSize:", macViewSize{18, 18})

	image := macMessage(objc.ID(objc.GetClass("NSImageView")), "imageViewWithImage:", icon)
	name := macMessage(objc.ID(objc.GetClass("NSTextField")), "labelWithString:", macString("Quesora"))
	if image == 0 || name == 0 {
		return
	}
	font := macMessage(objc.ID(objc.GetClass("NSFont")), "boldSystemFontOfSize:", float64(13))
	macMessage(name, "setFont:", font)
	views := macMessage(objc.ID(objc.GetClass("NSMutableArray")), "array")
	macMessage(views, "addObject:", image)
	macMessage(views, "addObject:", name)
	stack := macMessage(objc.ID(objc.GetClass("NSStackView")), "stackViewWithViews:", views)
	controller := macMessage(objc.ID(objc.GetClass("NSTitlebarAccessoryViewController")), "new")
	if stack == 0 || controller == 0 {
		macMessage(controller, "release")
		return
	}
	defer macMessage(controller, "release")
	macMessage(stack, "setOrientation:", 0)
	macMessage(stack, "setAlignment:", macLayoutCenterY)
	macMessage(stack, "setSpacing:", float64(6))
	macMessage(stack, "setFrameSize:", macViewSize{105, 24})
	macMessage(controller, "setView:", stack)
	macMessage(controller, "setLayoutAttribute:", macLayoutLeft)
	macMessage(window, "addTitlebarAccessoryViewController:", controller)
	macMessage(window, "setTitleVisibility:", macTitleHidden)
}

func attachMacToolbar(a *app, win *mygo.Window) func() {
	window := objc.ID(win.NativeHandle())
	if window == 0 {
		return nil
	}
	attachMacTitleBrand(window)
	class, err := macToolbarDelegate()
	if err != nil {
		log.Printf("macOS 工具栏初始化失败：%v", err)
		return nil
	}
	delegate := macMessage(objc.ID(class), "new")
	toolbar := macMessage(objc.ID(objc.GetClass("NSToolbar")), "alloc")
	toolbar = macMessage(toolbar, "initWithIdentifier:", macString("QuesoraStudyToolbar.v2"))
	if delegate == 0 || toolbar == 0 {
		macMessage(delegate, "release")
		macMessage(toolbar, "release")
		return nil
	}
	macToolbarSessions[delegate] = macToolbarSession{app: a, win: win, commands: a.macToolbarCommands()}
	macMessage(toolbar, "setAllowsUserCustomization:", true)
	macMessage(toolbar, "setAutosavesConfiguration:", true)
	macMessage(toolbar, "setDelegate:", delegate)
	macMessage(window, "setToolbar:", toolbar)
	macMessage(window, "setToolbarStyle:", macUnifiedToolbarStyle)

	return func() {
		macMessage(toolbar, "setDelegate:", objc.ID(0))
		delete(macToolbarSessions, delegate)
		macMessage(delegate, "release")
		macMessage(toolbar, "release")
	}
}

func macToolbarIdentifiers(delegate objc.ID, _ objc.SEL, _ objc.ID) objc.ID {
	ids := macMessage(objc.ID(objc.GetClass("NSMutableArray")), "array")
	macMessage(ids, "addObject:", macString("NSToolbarFlexibleSpaceItem"))
	for _, cmd := range macToolbarSessions[delegate].commands {
		macMessage(ids, "addObject:", macString(cmd.id))
	}
	return ids
}

func findMacToolbarCommand(delegate, id objc.ID) (macCommand, bool) {
	for _, cmd := range macToolbarSessions[delegate].commands {
		if objc.Send[bool](id, objc.RegisterName("isEqualToString:"), macString(cmd.id)) {
			return cmd, true
		}
	}
	return macCommand{}, false
}

func macToolbarItem(delegate objc.ID, _ objc.SEL, _ objc.ID, id objc.ID, _ bool) objc.ID {
	cmd, ok := findMacToolbarCommand(delegate, id)
	if !ok {
		return 0
	}
	item := macMessage(objc.ID(objc.GetClass("NSToolbarItem")), "alloc")
	item = macMessage(item, "initWithItemIdentifier:", id)
	label := macString(cmd.label)
	imageClass := objc.ID(objc.GetClass("NSImage"))
	image := macMessage(imageClass, "imageWithSystemSymbolName:accessibilityDescription:", macString(cmd.symbol), label)
	macMessage(item, "setImage:", image)
	macMessage(item, "setLabel:", label)
	macMessage(item, "setPaletteLabel:", label)
	macMessage(item, "setToolTip:", label)
	macMessage(item, "setTarget:", delegate)
	macMessage(item, "setAction:", objc.RegisterName("performQuesoraToolbarCommand:"))
	return macMessage(item, "autorelease")
}

func macToolbarValidate(delegate objc.ID, _ objc.SEL, item objc.ID) bool {
	cmd, ok := findMacToolbarCommand(delegate, macMessage(item, "itemIdentifier"))
	session := macToolbarSessions[delegate]
	return ok && !session.app.closed && !session.app.appModalOpen() && cmd.allowed()
}

func macToolbarPerform(delegate objc.ID, sel objc.SEL, item objc.ID) {
	if !macToolbarValidate(delegate, sel, item) {
		return
	}
	cmd, _ := findMacToolbarCommand(delegate, macMessage(item, "itemIdentifier"))
	session := macToolbarSessions[delegate]
	session.win.Update(func() { cmd.run(); session.app.refreshView() })
}
