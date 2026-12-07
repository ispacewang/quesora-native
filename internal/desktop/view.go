// 根布局、工具栏、标题栏和快捷键作用域。打开模态窗口时阻止底层速刷快捷键。

package desktop

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ispacewang/quesora-native/internal/buildinfo"
)

const titleHeight float32 = 44
const toolbarHeight float32 = 40.667
const practiceFooterHeight float32 = 48

// view 在一次原生构建内组装页面和对话框；快捷键只有在对应练习作用域可用时才注册。
func (a *app) view() {
	c := ui.Current()
	revision := ui.NewSignal(uint64(0))
	a.practiceScroll = ui.NewScrollState()
	a.examScroll = ui.NewScrollState()
	a.settingsScroll = ui.NewScrollState()
	a.historyScroll = ui.NewScrollState()
	a.viewRevision = revision
	windowRevisions.Store(c, revision)
	ui.OnCleanup(func() {
		windowRevisions.Delete(c)
		if a.viewRevision == revision {
			a.viewRevision = nil
		}
	})
	type appearance struct{ dark, rounded, macOS bool }
	var applied appearance
	var ready bool
	ui.Dynamic(func() {
		revision.Get()
		current := appearance{a.dark, a.rounded, a.macOS}
		if !ready || applied != current {
			ready, applied = true, current
			c.SetTheme(a.windowTheme())
		}
		c.Size().Get()
		c.Vibrancy().Get()
		c.TitleBar().Get()
		ui.Untrack(func() struct{} {
			a.renderView()
			return struct{}{}
		})
	})
}

func (a *app) windowTheme() *ui.Theme {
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
	return theme
}

func (a *app) renderView() {
	c := ui.Current()
	practiceBlocked := a.exam != nil || a.appModalOpen()
	a.updateQuickAdvance(practiceBlocked)
	w, _ := contextDimensions()
	leftVisible, rightVisible := a.visiblePanels(w)
	bg := style.Palette.Background
	if c.Vibrancy().Get() {
		bg = style.Transparent
	}
	c.Root().Style(style.Background(bg))
	ui.Column().Key("app-shell").Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(bg)).Disabled(a.restoreBusy || a.updates.installing || a.wrongClearBusy || a.examDiscarding).Children(func() {
		if !a.macOS {
			a.titlebar()
		}
		if !a.macToolbar {
			ui.Row().Key("toolbar").Style(style.Background(chromeBackground()), style.Width(style.Fill), style.Height(toolbarHeight), style.NoShrink(true), style.Padding(6, 16), style.BorderColor(style.Palette.Border.Alpha(.5)), style.Align(style.Center), style.BorderWidth(0, 0, 1, 0)).Children(func() {
				control("help", "", helpIcon, ghostButton, func() { a.helpOpen = true }).Label("功能引导").Style(style.TextColor(style.Palette.Text), style.Padding(0)).Style(style.Width(28), style.Height(28)).Tooltip("功能引导")
				control("settings", "设置", settingsIcon, ghostButton, a.openSettings).Label("设置").Style(style.TextColor(style.Palette.Text)).Tooltip("学习设置与数据备份")
				if a.exam == nil && a.bank != "" && !a.onlyWrong {
					control("browse-questions", "选题练习", bookIcon, ghostButton, a.openStudy).Tooltip("按知识点、关键词、试题编号或错题记录选题")
				}
				ui.Spacer()
				if a.ai.Config.Enabled {
					control("ai-open", "AI · Beta", aiSparkIcon, ghostButton, func() { a.openAI("generate") }).Label("AI助手").Style(style.TextColor(style.Palette.Text)).Disabled(a.exam != nil || a.ai.Busy || a.ai.Saving)
				}
				ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
					control("exam", "考试", plusIcon, primaryButton, a.openExamSetup).Disabled(a.exam != nil || a.ai.Busy || a.ai.Saving)
					control("history", "我的", historyIcon, ghostButton, a.openHistory).Style(style.TextColor(style.Palette.Text)).Tooltip("查看保存的考试成绩和错题本")
				})
			})
		}
		if a.exam != nil {
			a.examView()
		} else {
			ui.Row().Key("body").Style(style.Background(style.Palette.Background), style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Align(style.Stretch)).Children(func() {
				if leftVisible {
					ui.Column().Key("stats").Label("统计侧栏").Style(style.Width(260), style.NoShrink(true), style.BorderColor(style.Palette.Border.Alpha(.5)), style.BorderWidth(0, 1, 0, 0)).Children(func() { a.stats() })
				}
				ui.Column().Key("quiz").Label("答题主区域").Style(style.Grow(1), style.MinWidth(0)).Children(func() {
					ui.Box().Key("practice-viewport").Label("题目滚动区域").Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Overflow(style.Clip)).Children(func() { a.quiz() })
					ui.Row().Key("panel-controls").Style(style.Width(style.Fill), style.Height(practiceFooterHeight), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Gap(8)).Children(func() {
						a.panelToggle(true)
						a.panelToggle(false)
					})
				})
				if rightVisible {
					ui.Column().Key("wrong").Label("错题侧栏").Style(style.Width(340), style.NoShrink(true), style.BorderColor(style.Palette.Border.Alpha(.5)), style.BorderWidth(0, 0, 0, 1)).Children(func() { a.wrongPanel() })
				}
			})
		}
	})
	a.examDialogs()
	a.historyView()
	a.libraryDialogs()
	a.settingsDialog()
	a.restoreDialog()
	a.updateInstallDialog()
	a.aiDialogs()
	a.shareDialog()
	a.releaseNotesDialog()
	a.examRetryDialog()
	a.studyDialog()
	if a.libraryStatus != "" && a.libraryStatus != "题库与答题记录自动保存" && a.libraryStatus != a.toastLast {
		a.toastLast = a.libraryStatus
		c.Toast(a.libraryStatus)
	}
	if !practiceBlocked && !a.finishOpen && !(a.ai.Busy && a.ai.Task == "answer") && a.quick {
		if q, ok := a.current(); ok {
			order := a.displayOptions(q)
			for i, original := range order[:min(len(order), int(ui.KeyZ-ui.KeyA)+1)] {
				ui.Shortcut(0, ui.KeyA+ui.Key(i), afterViewChange(func() {
					if !c.FocusTakesText() {
						a.choose(original)
					}
				}))
			}
		}
		ui.Shortcut(0, ui.KeySpace, afterViewChange(func() {
			if !c.FocusTakesText() {
				a.quickSpace()
			}
		}))
	}
	nativeModal(&a.helpOpen, false, func() {
		ui.Column().Style(style.Gap(16), style.Width(style.Fill)).Children(func() {
			ui.Text("功能引导").Style(style.FontSize(18), style.FontWeight(600))
			ui.Text("选择题库后开始答题。可在题卡右上方筛选题型，使用底部按钮展开统计与错题本。").Style(style.Width(style.Fill), style.LineHeight(1.6))
			control("reset", "重新练习", nil, outlineButton, func() { a.helpOpen = false; a.resetPracticeOpen = true })
			control("help-close", "知道了", nil, primaryButton, func() { a.helpOpen = false })
		})
	}, style.Width(440))
	nativeModal(&a.resetPracticeOpen, false, func() {
		ui.Text("重置练习记录").Style(style.FontSize(18), style.FontWeight(600))
		ui.Text("将清空所有题库的答题记录。已保存的考试成绩、错题本和题库内容会保留。").Style(style.Width(style.Fill), style.FontSize(14), style.LineHeight(1.6))
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.End), style.Gap(8)).Children(func() {
			control("cancel", "取消", nil, outlineButton, func() { a.resetPracticeOpen = false })
			control("confirm", "确认重置", nil, primaryButton, func() { a.resetPractice(); a.resetPracticeOpen = false })
		})
	}, style.Width(440))

}
func (a *app) titlebar() {
	c := ui.Current()
	bar := c.TitleBar().Peek()

	bg := chromeBackground()
	ui.Row().Key("title").Style(style.Width(style.Fill), style.Height(titleHeight), style.NoShrink(true), style.Background(bg), style.BorderColor(style.Palette.Border), style.Align(style.Center), style.BorderWidth(0, 0, 1, 0)).DragWindow().Children(func() {
		ui.Row().Style(style.Padding(0, 0, 0, 12), style.Gap(10), style.Align(style.Center)).Children(func() {
			ui.Image(appIcon).Style(style.Width(20), style.Height(20))
			ui.Text("Quesora").Style(style.FontSize(14), style.FontWeight(600))
			ui.Text("v"+buildinfo.Version).Label("应用版本").Style(style.FontSize(11), style.TextColor(style.Palette.Text), style.SingleLine(true))
		})
		ui.Spacer()
		if bar.Right > 0 {
			ui.Box().Style(style.Width(bar.Right), style.Height(titleHeight), style.NoShrink(true))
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
			b := control(v.key, "", v.s, ghostButton, v.fn).Label(v.label).Tooltip(v.label).Style(style.TextColor(style.Palette.Text), style.Radius(0), style.Padding(15), style.Background(style.Transparent)).Style(style.Width(46), style.Height(44))
			if v.key == "close-window" {
				b.Style(style.Hover(style.Background(style.Palette.Danger.Alpha(.7)), style.TextColor(style.RGB(255, 255, 255))))
			} else {
				b.Style(style.Hover(style.Background(style.Palette.Text.Alpha(.05))))
			}
		}
	})
}
