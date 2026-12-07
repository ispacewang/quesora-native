// 固定高度的题库选择栏。横向滚轮和全部题库菜单处理溢出，上传入口保持独立可见。

package desktop

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// selectBank 切换题库并重置已失效的题型/错题筛选，随后开始新题序。
func (a *app) selectBank(name string) {
	if a.bank == name && !a.onlyWrong {
		a.bank = ""
	} else {
		a.bank = name
	}
	a.onlyWrong = false
	a.resetBankSelection()
}

// toggleWrongPractice keeps the ordinary bank selected for when the learner leaves the wrong library.
func (a *app) toggleWrongPractice() {
	a.onlyWrong = !a.onlyWrong
	a.resetBankSelection()
}

func (a *app) resetBankSelection() {
	a.clearStudyScope()
	a.savedWrong = false
	a.exportOpen = false
	a.finishOpen = false
	a.filter = "全部"
	a.filters = nil
	a.importantOnly = false
	a.reorder()
	a.navigate(0)
}

// bankDeleteButton gives the destructive target its own hover surface within the tab.
func bankDeleteButton(key, label string, ink s.Color, disabled bool, action func()) {
	button := control(key, "", closeIcon, ghostButton, action).
		Label(label).Tooltip(label).Style(s.Width(28), s.Height(28)).Style(s.Padding(7), s.TextColor(ink)).Disabled(disabled)
	if !disabled {
		button.Style(s.Hover(s.Background(s.Hex("#a44740")), s.TextColor(s.Hex("#fff6f3"))))
	}
}

func (a *app) bankBar() {
	names := a.bankNames()
	bar := ui.Row().Key("bank").Label("题库标签栏").Style(s.Width(s.Fill), s.Height(54), s.NoShrink(true), s.Padding(10, 20), s.Gap(8), s.Align(s.Center), s.BorderColor(s.Palette.Border.Alpha(.5)), s.BorderWidth(0, 0, 1, 0))
	if a.bankScroll == nil {
		a.bankScroll = ui.NewScrollState()
	}
	position := a.bankScroll
	// Handle the wheel only in this strip; do not scroll the question beneath it.
	bar.OnScroll(func(ev ui.ScrollEvent) bool {
		if ev.Mods&ui.Ctrl != 0 || position.MaxX() <= 0 {
			return false
		}
		delta := ev.DX
		if delta == 0 {
			delta = ev.DY
		}
		if delta == 0 {
			return false
		}
		position.ScrollTo(max(0, min(position.X()+delta, position.MaxX())), 0)
		return true
	})
	bar.Children(func() {
		if wrong := a.wrongPracticeCount(); wrong > 0 || a.onlyWrong {
			ink, fill, border := s.Hex("#8d3d32"), s.Palette.Danger.Alpha(.09), s.Palette.Danger.Alpha(.32)
			if a.dark {
				ink = s.Hex("#f0a89c")
			}
			if a.onlyWrong {
				fill, ink, border = s.Hex("#9d463c"), s.Hex("#fff6f3"), s.Palette.Danger
			}
			ui.Row().Key("wrong-library-tab").Style(s.Height(30), s.NoShrink(true), s.Align(s.Center), s.Radius(cornerRadius(30)), s.Overflow(s.Clip), s.Background(fill), s.BorderWidth(1), s.BorderColor(border)).Children(func() {
				button := control("wrong-library", fmt.Sprintf("错题库 %d", wrong), historyIcon, ghostButton, a.toggleWrongPractice).
					Label("选择错题库").Tooltip("集中重答所有题库中最近答错的题").Style(s.Height(28), s.Radius(0), s.Padding(0, 4, 0, 10), s.TextColor(ink), s.Background(s.Transparent))
				button.Style(s.Hover(s.Background(ink.Alpha(.10))))
				bankDeleteButton("delete-wrong-library", "删除错题库", ink, wrong == 0 || a.wrongClearBusy,
					func() { a.openWrongClear("") })
			})
		}
		scroller := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Grow(1), s.MinWidth(0), s.Height(32), s.Gap(8), s.Align(s.Center)).Key("bank-tabs").Label("题库标签滚动区域").TrackScroll(position)
		revealed := &a.bankRevealed
		if a.bank == "" || a.onlyWrong {
			*revealed = ""
		}
		scroller.Children(func() {
			for _, name := range names {
				selected := !a.onlyWrong && a.bank == name
				tab := ui.Row().Key("tab-"+name).Label("题库标签："+name).Style(s.Height(30), s.NoShrink(true), s.Radius(cornerRadius(30)), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(s.Transparent), s.Background(s.Palette.Surface.Alpha(.5)), s.Align(s.Center))
				if selected {
					tab.Style(s.BorderColor(s.Palette.Accent)).Style(s.Background(s.Palette.Accent.Alpha(.15)))
					if *revealed != name {
						tab.ScrollIntoView(ui.ScrollIntoViewOptions{})
						*revealed = name
					}
				}
				tab.Children(func() {
					button := ui.ButtonBase().Key("select-"+name).Label("选择题库："+name).Tooltip(name).Style(s.Height(28), s.Padding(0, 0, 0, 12), s.TextColor(s.Palette.TextMuted)).OnClick(afterViewChange(func() { a.selectBank(name) }))
					if selected {
						button.Style(s.TextColor(s.Palette.Accent))
					}
					button.Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
							ui.Icon(bookIcon).Style(s.Width(14), s.Height(14)).Style(s.NoShrink(true))
							ui.Text(name).Style(s.FontSize(12), s.FontWeight(500), s.MaxWidth(136), s.SingleLine(true))
						})
					})
					bankDeleteButton("delete-"+name, "删除题库："+name, s.Palette.TextMuted, a.importBusy || a.store == nil, func() {
						a.deleteName = name
						a.deleteOpen = true
					})
				})
			}
		})
		if len(names) > 3 {
			control("all-banks", fmt.Sprintf("全部 %d ▾", len(names)), nil, outlineButton, nil).Label("全部题库").Style(s.Height(30), s.NoShrink(true)).Tooltip("查看并切换全部题库").Menu(func(menu *ui.Menu) {
				for _, name := range names {
					menu.Item(name).Checked(!a.onlyWrong && a.bank == name).OnClick(afterViewChange(func() {
						*revealed = ""
						if a.onlyWrong || a.bank != name {
							a.selectBank(name)
						}
					}))
				}
			})
		}
		control("upload-bank", "上传题库", plusIcon, ghostButton, a.openImport).Label("上传题库").Style(s.Height(30), s.NoShrink(true), s.Padding(0, 12), s.BorderWidth(1), s.BorderColor(s.Palette.TextMuted.Alpha(.20)), s.BorderStyle(s.Dashed), s.Background(s.Palette.Surface.Alpha(.30))).Disabled(a.importBusy)
	})
}
