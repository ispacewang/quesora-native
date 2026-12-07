// 根布局、工具栏、标题栏和快捷键作用域。打开模态窗口时阻止底层速刷快捷键。

package desktop

import (
	"github.com/egoist/mygo/ui"

	"github.com/ispacewang/quesora-native/internal/buildinfo"
)

const titleHeight float32 = 44
const toolbarHeight float32 = 40.667
const practiceFooterHeight float32 = 48

// view 在一次原生构建内组装页面和对话框；快捷键只有在对应练习作用域可用时才注册。
func (a *app) view(c *ui.Context) {
	practiceBlocked := a.exam != nil || a.appModalOpen()
	a.updateQuickAdvance(c, practiceBlocked)
	theme := previewTheme(a.dark)
	if a.macOS {
		theme.Font = "system-ui, PingFang SC, Noto Sans SC"
	}
	if a.rounded {
		theme.Radius = scaledCornerRadius(true, 40)
		if a.macOS {
			theme.Radius = 10
		}
	}
	c.SetTheme(theme)
	t := c.Theme()
	w, _ := c.Size()
	leftVisible, rightVisible := a.visiblePanels(w)
	bg := t.Background
	if c.Vibrancy() {
		bg = ui.Transparent
	}
	c.Root().Background(bg)
	ui.Column(c.Key("app-shell")).Fill().Background(bg).Disabled(a.restoreBusy || a.updates.installing || a.wrongClearBusy || a.examDiscarding).Children(func() {
		a.titlebar(c)
		ui.Row(c.Key("toolbar")).Background(chromeBackground(c)).FillWidth().Height(toolbarHeight).Shrink(0).Padding(6, 16).BorderWidth(0, 0, 1, 0).BorderColor(t.Border.Alpha(.5)).AlignItems(ui.Center).Children(func() {
			control(c, "help", "", helpIcon, ghostButton, func() { a.helpOpen = true }).Label("功能引导").TextColor(t.Text).Size(28, 28).Padding(0).Tooltip("功能引导")
			control(c, "settings", "设置", settingsIcon, ghostButton, a.openSettings).Label("设置").TextColor(t.Text).Tooltip("学习设置与数据备份")
			if a.exam == nil && a.bank != "" && !a.onlyWrong {
				control(c, "browse-questions", "选题练习", bookIcon, ghostButton, a.openStudy).Tooltip("按知识点、关键词、试题编号或错题记录选题")
			}
			ui.Spacer(c)
			if a.ai.Config.Enabled {
				control(c, "ai-open", "AI · Beta", aiSparkIcon, ghostButton, func() { a.openAI("generate") }).Label("AI助手").TextColor(t.Text).Disabled(a.exam != nil || a.ai.Busy || a.ai.Saving)
			}
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				control(c, "exam", "考试", plusIcon, primaryButton, a.openExamSetup).Disabled(a.exam != nil || a.ai.Busy || a.ai.Saving)
				control(c, "history", "我的", historyIcon, ghostButton, a.openHistory).TextColor(t.Text).Tooltip("查看保存的考试成绩和错题本")
			})
		})
		if a.exam != nil {
			a.examView(c)
		} else {
			ui.Row(c.Key("body")).Background(t.Background).FillWidth().Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
				if leftVisible {
					ui.Column(c.Key("stats")).Label("统计侧栏").Width(260).Shrink(0).BorderWidth(0, 1, 0, 0).BorderColor(t.Border.Alpha(.5)).Children(func() { a.stats(c) })
				}
				ui.Column(c.Key("quiz")).Label("答题主区域").Grow(1).MinWidth(0).Children(func() {
					ui.Box(c.Key("practice-viewport")).Label("题目滚动区域").FillWidth().Grow(1).MinHeight(0).Clip().Children(func() { a.quiz(c) })
					ui.Row(c.Key("panel-controls")).FillWidth().Height(practiceFooterHeight).Shrink(0).AlignItems(ui.Center).Justify(ui.Center).Gap(8).Children(func() {
						a.panelToggle(c, true)
						a.panelToggle(c, false)
					})
				})
				if rightVisible {
					ui.Column(c.Key("wrong")).Label("错题侧栏").Width(340).Shrink(0).BorderWidth(0, 0, 0, 1).BorderColor(t.Border.Alpha(.5)).Children(func() { a.wrongPanel(c) })
				}
			})
		}
	})
	a.examDialogs(c)
	a.historyView(c)
	a.libraryDialogs(c)
	a.settingsDialog(c)
	a.restoreDialog(c)
	a.updateInstallDialog(c)
	a.aiDialogs(c)
	a.shareDialog(c)
	a.releaseNotesDialog(c)
	a.examRetryDialog(c)
	a.studyDialog(c)
	if a.libraryStatus != "" && a.libraryStatus != "题库与答题记录自动保存" && a.libraryStatus != a.toastLast {
		a.toastLast = a.libraryStatus
		c.Toast(a.libraryStatus)
	}
	if !practiceBlocked && !a.finishOpen && !(a.ai.Busy && a.ai.Task == "answer") && a.quick && !a.answerHandle.FocusWithin(c) {
		if q, ok := a.current(); ok {
			order := a.displayOptions(q)
			for i, original := range order[:min(len(order), int(ui.KeyZ-ui.KeyA)+1)] {
				c.OnShortcut(0, ui.KeyA+ui.Key(i), func() { a.choose(original) })
			}
		}
		c.OnShortcut(0, ui.KeySpace, a.quickSpace)
	}
	nativeModal(c.Key("help-dialog"), &a.helpOpen, func() {
		ui.Column(c).Gap(16).FillWidth().Children(func() {
			ui.Text(c, "功能引导").FontSize(18).FontWeight(600)
			ui.Text(c, "选择题库后开始答题。可在题卡右上方筛选题型，使用底部按钮展开统计与错题本。").FillWidth().LineHeight(1.6)
			control(c, "reset", "重新练习", nil, outlineButton, func() { a.helpOpen = false; a.resetPracticeOpen = true })
			control(c, "help-close", "知道了", nil, primaryButton, func() { a.helpOpen = false })
		})
	}).Width(440)
	nativeModal(c.Key("reset-practice-dialog"), &a.resetPracticeOpen, func() {
		ui.Text(c, "重置练习记录").FontSize(18).FontWeight(600)
		ui.Text(c, "将清空所有题库的答题记录。已保存的考试成绩、错题本和题库内容会保留。").FillWidth().FontSize(14).LineHeight(1.6)
		ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Children(func() {
			control(c, "cancel", "取消", nil, outlineButton, func() { a.resetPracticeOpen = false })
			control(c, "confirm", "确认重置", nil, primaryButton, func() { a.resetPractice(); a.resetPracticeOpen = false })
		})
	}).Width(440)

}
func (a *app) titlebar(c *ui.Context) {
	bar := c.TitleBar()
	t := c.Theme()
	bg := chromeBackground(c)
	ui.Row(c.Key("title")).FillWidth().Height(titleHeight).Shrink(0).Background(bg).BorderWidth(0, 0, 1, 0).BorderColor(t.Border).AlignItems(ui.Center).DragWindow().Children(func() {
		if a.macOS {
			// AppKit supplies the traffic lights. Symmetric padding keeps the title
			// centered and reserves the control area even at the minimum width.
			inset := max(bar.Left, bar.Right) + 12
			ui.Row(c).FillWidth().Padding(0, inset).Justify(ui.Center).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, "Quesora").FontSize(14).FontWeight(600)
				ui.Text(c, "v"+buildinfo.Version).Label("应用版本").FontSize(11).TextColor(t.TextMuted).SingleLine()
			})
			return
		}
		ui.Row(c).Padding(0, 0, 0, 12).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Image(c, appIcon).Size(20, 20)
			ui.Text(c, "Quesora").FontSize(14).FontWeight(600)
			ui.Text(c, "v"+buildinfo.Version).Label("应用版本").FontSize(11).TextColor(t.Text).SingleLine()
		})
		ui.Spacer(c)
		if bar.Right > 0 {
			ui.Box(c).Width(bar.Right).Height(titleHeight).Shrink(0)
			return
		}
		for _, v := range []struct {
			key, label string
			s          *ui.SVG
			fn         func()
		}{
			{"minimize", "最小化", minusIcon, func() {
				if a.win != nil {
					a.win.Minimize()
				}
			}},
			{"maximize", "最大化", squareIcon, func() {
				if a.win != nil {
					a.win.ToggleMaximize()
				}
			}},
			{"close-window", "关闭窗口", closeIcon, func() {
				if a.win != nil {
					a.win.Close()
				}
			}},
		} {
			b := control(c, v.key, "", v.s, ghostButton, v.fn).Label(v.label).Tooltip(v.label).TextColor(t.Text).Size(46, 44).Radius(0).Padding(15).Background(ui.Transparent)
			if b.Hovered() {
				if v.key == "close-window" {
					b.Background(t.Danger.Alpha(.7)).TextColor(ui.RGB(255, 255, 255))
				} else {
					b.Background(t.Text.Alpha(.05))
				}
			}
		}
	})
}
