//go:build !darwin

package desktop

import "github.com/egoist/mygo"

func attachMacToolbar(*app, *mygo.Window) func() { return nil }
