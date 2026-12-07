package desktop

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/egoist/mygo"
)

// Run the AppKit test on a runner's macOS desktop session, with the native
// event loop on the main thread. Normal headless tests need no window server.
func TestMain(m *testing.M) {
	if os.Getenv("QUESORA_APPKIT_TEST") != "1" {
		os.Exit(m.Run())
	}
	status := make(chan int, 1)
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.WhenReady(func() {
		go func() {
			status <- m.Run()
			mygo.App.Quit()
		}()
	})
	if err := mygo.App.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	select {
	case code := <-status:
		os.Exit(code)
	default:
		fmt.Fprintln(os.Stderr, "AppKit exited before its window test finished")
		os.Exit(1)
	}
}

func TestAppKitStandardWindowAndToolbar(t *testing.T) {
	if os.Getenv("QUESORA_APPKIT_TEST") != "1" {
		t.Skip("requires a macOS desktop session")
	}
	a := newApp()
	a.macOS = true
	shown := make(chan struct{})
	mygo.RunOnMain(func() {
		a.openMainWindow()
		a.win.OnShow(func() {
			select {
			case <-shown:
			default:
				close(shown)
			}
		})
		if a.win.IsVisible() {
			select {
			case <-shown:
			default:
				close(shown)
			}
		}
	})
	defer mygo.RunOnMain(func() { a.win.Close() })
	select {
	case <-shown:
	case <-time.After(10 * time.Second):
		t.Fatal("AppKit window failed to become visible")
	}

	var check error
	mygo.RunOnMain(func() {
		window := objc.ID(a.win.NativeHandle())
		if window == 0 {
			check = fmt.Errorf("missing native NSWindow")
			return
		}
		for i, name := range []string{"close", "minimize", "zoom"} {
			button := macMessage(window, "standardWindowButton:", i)
			if button == 0 || objc.Send[bool](button, objc.RegisterName("isHiddenOrHasHiddenAncestor")) {
				check = fmt.Errorf("missing visible AppKit %s button", name)
				return
			}
		}
		accessories := macMessage(window, "titlebarAccessoryViewControllers")
		if int(macMessage(accessories, "count")) != 1 {
			check = fmt.Errorf("missing native title-bar branding")
			return
		}
		brand := macMessage(accessories, "objectAtIndex:", 0)
		views := macMessage(macMessage(brand, "view"), "arrangedSubviews")
		if int(macMessage(views, "count")) != 2 ||
			macMessage(macMessage(views, "objectAtIndex:", 0), "image") == 0 ||
			!objc.Send[bool](macMessage(macMessage(views, "objectAtIndex:", 1), "stringValue"), objc.RegisterName("isEqualToString:"), macString("Quesora")) {
			check = fmt.Errorf("title bar must show app icon and Quesora")
			return
		}
		toolbar := macMessage(window, "toolbar")
		if toolbar == 0 || !objc.Send[bool](toolbar, objc.RegisterName("isVisible")) {
			check = fmt.Errorf("missing visible NSToolbar")
			return
		}
		items := macMessage(toolbar, "items")
		n := int(macMessage(items, "count"))
		found := make(map[string]bool)
		for i := 0; i < n; i++ {
			item := macMessage(items, "objectAtIndex:", i)
			id := macMessage(item, "itemIdentifier")
			cmd, ok := findMacToolbarCommand(macMessage(toolbar, "delegate"), id)
			if ok {
				if macMessage(item, "image") == 0 {
					check = fmt.Errorf("missing SF Symbol for %s", cmd.id)
					return
				}
				found[cmd.id] = true
			}
		}
		if len(found) != len(a.macToolbarCommands()) || !found["settings"] || !found["help"] {
			check = fmt.Errorf("missing standard toolbar items: %v", found)
		}
	})
	if check != nil {
		t.Fatal(check)
	}
}
