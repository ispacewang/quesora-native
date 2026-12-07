package desktop

import (
	"sync"

	"github.com/egoist/mygo/ui"
)

// One revision signal per window lets the model update existing screens as
// their controls are migrated to individual retained bindings.
var windowRevisions sync.Map

func contextDimensions() (float32, float32) {
	size := ui.Current().Size().Get()
	return size.Width, size.Height
}

func afterViewChange(fn func()) func() {
	if fn == nil {
		return nil
	}
	revision, ok := windowRevisions.Load(ui.Current())
	if !ok {
		return fn
	}
	return func() {
		fn()
		bumpRevision(revision.(*ui.Signal[uint64]))
	}
}

func bumpRevision(revision *ui.Signal[uint64]) {
	if revision != nil {
		revision.Set(revision.Peek() + 1)
	}
}

func (a *app) refreshView() { bumpRevision(a.viewRevision) }

func boundValue[T comparable](target *T) *ui.Signal[T] {
	signal := ui.NewSignal(*target)
	ui.Watch(signal.Get, func(value, _ T) { *target = value })
	return signal
}

func boundTextInput(target *string) *ui.TextInputElement {
	return ui.TextInput(boundValue(target))
}

func boundTextArea(target *string) *ui.TextAreaElement {
	return ui.TextArea(boundValue(target))
}

func boundOpen(open *bool) *ui.Signal[bool] {
	signal := ui.NewSignal(*open)
	changed := afterViewChange(func() { *open = signal.Peek() })
	ui.Watch(signal.Get, func(_, _ bool) {
		if *open != signal.Peek() {
			changed()
		}
	})
	return signal
}
