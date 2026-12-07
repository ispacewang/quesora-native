// 错题备注复用练习记录和串行队列，保存成功后才更新界面中的持久内容。
package desktop

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ispacewang/quesora-native/internal/domain"
)

func (a *app) saveMistakeNote() {
	q, ok := a.current()
	if !ok || a.mistakeNoteSaving || a.store == nil || a.mistakeNoteID != q.ID {
		return
	}
	r, done := a.currentResponse(q)
	if !done || r.Correct || a.quick {
		return
	}
	draft, note := a.mistakeNote, strings.TrimSpace(a.mistakeNote)
	store, id, revision := a.store, q.ID, a.practiceRevision
	a.mistakeNoteSaving = true
	a.mistakeNoteError = ""
	if !a.enqueue(func() {
		err := store.SaveMistakeNote(id, note)
		a.publish(func() {
			a.mistakeNoteSaving = false
			// Reset/restore can replace practice records while this acknowledgement is queued.
			if a.practiceRevision != revision {
				return
			}
			if err != nil {
				message := "备注保存失败：" + err.Error()
				if a.mistakeNoteID == id {
					a.mistakeNoteError = message
				}
				a.libraryStatus = message
				return
			}
			// Apply only the saved field to the latest answer, which may have changed meanwhile.
			if latest, exists := a.answers[id]; exists {
				latest.Note = note
				a.answers[id] = latest
			}
			if a.mistakeNoteID == id && a.mistakeNote == draft {
				a.mistakeNote = note
			}
			a.savedWrong = false
		})
	}) {
		a.mistakeNoteSaving = false
		a.mistakeNoteError = "后台任务繁忙，请稍后保存备注。"
	}
}

func (a *app) mistakeNoteEditor(q domain.Question, r domain.Response) {
	if a.mistakeNoteID != q.ID {
		a.mistakeNoteID = q.ID
		a.mistakeNote = r.Note
		a.mistakeNoteError = ""
	}

	draft := boundValue(&a.mistakeNote)
	noteError := ui.NewSignal(a.mistakeNoteError)
	ui.Column().Key("mistake-note").Style(s.Width(s.Fill), s.Radius(cornerRadius(80)), s.Padding(16), s.Gap(10), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border.Alpha(.6)), s.Background(s.Palette.
		Background)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text("我的备注").Style(s.FontSize(10), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
			ui.Spacer()
			ui.Dynamic(func() {
				if noteError.Get() == "" && strings.TrimSpace(draft.Get()) == r.Note && r.Note != "" {
					ui.Text("已保存").Style(s.FontSize(10), s.TextColor(s.Palette.Success))
				}
			})
		})
		ui.TextArea(draft).
			Placeholder("写下这题为什么错、下次要注意什么…").Key("draft").Label("错题备注").Style(s.Width(s.Fill), s.Height(80), s.FontSize(12), s.Radius(cornerRadius(80))).
			Disabled(a.mistakeNoteSaving).OnChange(func() { a.mistakeNoteError = ""; noteError.Set("") })
		ui.Dynamic(func() {
			if message := noteError.Get(); message != "" {
				ui.Text(message).Style(s.Width(s.Fill), s.FontSize(11), s.TextColor(s.Palette.Danger))
			}
		})

		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
			label := "保存备注"
			if a.mistakeNoteSaving {
				label = "保存中…"
			}
			control("save", label, nil, outlineButton, a.saveMistakeNote).Label("保存备注").
				Disabled(func() bool { return a.store == nil || a.mistakeNoteSaving || strings.TrimSpace(draft.Get()) == r.Note })
		})
	})
}

// mistakeNoteSummary shares the saved-note presentation between the sidebar and history.
func mistakeNoteSummary(note string) {
	if note == "" {
		return
	}

	ui.Column().Key("saved-note").Style(s.Width(s.Fill), s.Radius(cornerRadius(48)), s.Padding(8), s.Gap(4), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border.Alpha(.5)), s.Background(s.Palette.
		Background)).Children(func() {
		ui.Text("我的备注").Style(s.FontSize(10), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
		ui.Text(note).Style(s.Width(s.Fill), s.FontSize(11), s.LineHeight(1.6))
	})
}
