// 固定高度的题库选择栏。横向滚轮和全部题库菜单处理溢出，上传入口保持独立可见。

package desktop

import (
	"fmt"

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
func bankDeleteButton(c *ui.Context, key, label string, ink ui.Color, disabled bool, action func()) {
	button := control(c, key, "", closeIcon, ghostButton, action).
		Label(label).Tooltip(label).Size(28, 28).Padding(7).TextColor(ink).Disabled(disabled)
	if !disabled && button.Hovered() {
		button.Background(ui.Hex("#a44740")).TextColor(ui.Hex("#fff6f3"))
	}
}

func (a *app) bankBar(c *ui.Context) {
	t := c.Theme()
	names := a.bankNames()
	bar := ui.Row(c.Key("bank")).Label("题库标签栏").FillWidth().Height(54).Shrink(0).Padding(10, 20).Gap(8).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(t.Border.Alpha(.5))
	position := ui.Local(bar, "bank-scroll", func() ui.ScrollState { return ui.ScrollState{} })
	// Handle the wheel only in this strip; do not scroll the question beneath it.
	bar.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind != ui.InputScroll || ev.Mods&ui.Ctrl != 0 || position.MaxX <= 0 {
			return false
		}
		delta := ev.DX
		if delta == 0 {
			delta = ev.DY
		}
		if delta == 0 {
			return false
		}
		position.X = max(0, min(position.X+delta, position.MaxX))
		return true
	})
	bar.Children(func() {
		if wrong := a.wrongPracticeCount(); wrong > 0 || a.onlyWrong {
			ink, fill, border := ui.Hex("#8d3d32"), t.Danger.Alpha(.09), t.Danger.Alpha(.32)
			if a.dark {
				ink = ui.Hex("#f0a89c")
			}
			if a.onlyWrong {
				fill, ink, border = ui.Hex("#9d463c"), ui.Hex("#fff6f3"), t.Danger
			}
			ui.Row(c.Key("wrong-library-tab")).Height(30).Shrink(0).AlignItems(ui.Center).
				Radius(cornerRadius(c, 30)).Clip().Background(fill).Border(1, border).Children(func() {
				button := control(c, "wrong-library", fmt.Sprintf("错题库 %d", wrong), historyIcon, ghostButton, a.toggleWrongPractice).
					Label("选择错题库").Tooltip("集中重答所有题库中最近答错的题").Height(28).
					Radius(0).Padding(0, 4, 0, 10).TextColor(ink).Background(ui.Transparent)
				if button.Hovered() {
					button.Background(ink.Alpha(.10))
				}
				bankDeleteButton(c, "delete-wrong-library", "删除错题库", ink, wrong == 0 || a.wrongClearBusy,
					func() { a.openWrongClear("") })
			})
		}
		scroller := ui.ScrollHorizontal(c.Key("bank-tabs")).Label("题库标签滚动区域").TrackScroll(position).Grow(1).MinWidth(0).Height(32).Gap(8).AlignItems(ui.Center)
		revealed := ui.Local(scroller, "revealed-bank", func() string { return "" })
		if a.bank == "" || a.onlyWrong {
			*revealed = ""
		}
		scroller.Children(func() {
			for _, name := range names {
				selected := !a.onlyWrong && a.bank == name
				tab := ui.Row(c.Key("tab-"+name)).Label("题库标签："+name).Height(30).Shrink(0).Radius(cornerRadius(c, 30)).Clip().Border(1, ui.Transparent).Background(t.Surface.Alpha(.5)).AlignItems(ui.Center)
				if selected {
					tab.BorderColor(t.Accent).Background(t.Accent.Alpha(.15))
					if *revealed != name {
						tab.ScrollIntoView()
						*revealed = name
					}
				}
				tab.Children(func() {
					button := ui.ButtonBase(c.Key("select-"+name)).Label("选择题库："+name).Tooltip(name).Height(28).Padding(0, 0, 0, 12).TextColor(t.TextMuted).OnClick(func() { a.selectBank(name) })
					if selected {
						button.TextColor(t.Accent)
					}
					button.Children(func() {
						ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
							ui.Icon(c, bookIcon).Size(14, 14).Shrink(0)
							ui.Text(c, name).FontSize(12).FontWeight(500).MaxWidth(136).SingleLine()
						})
					})
					bankDeleteButton(c, "delete-"+name, "删除题库："+name, t.TextMuted, a.importBusy || a.store == nil, func() {
						a.deleteName = name
						a.deleteOpen = true
					})
				})
			}
		})
		if len(names) > 3 {
			control(c, "all-banks", fmt.Sprintf("全部 %d ▾", len(names)), nil, outlineButton, nil).Label("全部题库").Height(30).Shrink(0).Tooltip("查看并切换全部题库").Menu(func(menu *ui.Menu) {
				for _, name := range names {
					if menu.Item(name).Checked(!a.onlyWrong && a.bank == name).Chosen() {
						*revealed = ""
						if a.onlyWrong || a.bank != name {
							a.selectBank(name)
						}
					}
				}
			})
		}
		control(c, "upload-bank", "上传题库", plusIcon, ghostButton, a.openImport).Label("上传题库").Height(30).Shrink(0).Padding(0, 12).Border(1, t.TextMuted.Alpha(.20)).BorderStyle(ui.BorderDashed).Background(t.Surface.Alpha(.30)).Disabled(a.importBusy)
	})
}
