// 练习统计和错题侧栏视图。统计以每题最近一次提交为准，与当前重新作答的临时输入分开。

package desktop

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ispacewang/quesora-native/internal/domain"
)

func emptyIcon(s *ui.SVG) {
	ui.Box().Style(style.Width(40), style.Height(40)).Style(style.Radius(20), style.Background(style.Palette.Surface), style.Opacity(.4), style.Align(style.Center), style.Justify(style.Center)).Children(func() { icon(s, 16) })
}
func (a *app) stats() {
	good, bad := a.counts()
	total := good + bad
	rate := 0
	if total > 0 {
		rate = roundedPercent(good, total)
	}
	ui.Row().Style(style.Height(38), style.NoShrink(true), style.Width(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.BorderColor(style.Palette.Border.Alpha(.5)), style.BorderWidth(0, 0, 1, 0)).Children(func() {
		ui.Text("统计").Style(style.FontSize(12), style.FontWeight(500), style.TextColor(style.Palette.TextMuted))
	})
	ui.ScrollView().Key("stats-scroll").Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.Padding(20, 16), style.Gap(20)).Children(func() {
			title := "答题统计"
			if a.onlyWrong {
				title = "所有题库答题统计"
			}
			ui.Text(title).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
			if total == 0 {
				ui.Column().Style(style.Width(style.Fill), style.Padding(32, 0), style.Align(style.Center)).Children(func() {
					emptyIcon(chartIcon)
					ui.Text("暂无答题记录").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.Margin(12, 0, 0, 0))
				})
				return
			}
			ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
				for i, value := range []string{fmt.Sprint(good), fmt.Sprint(bad), fmt.Sprintf("%d%%", rate)} {
					color := []style.Color{style.Palette.Success, style.Palette.Danger, style.Palette.Text}[i]
					label := []string{"正确", "错误", "正确率"}[i]
					ui.Column().Style(style.Grow(1), style.Basis(0), style.Align(style.Center)).Children(func() {
						ui.Text(value).Style(style.FontSize(24), style.FontWeight(700), style.TextColor(color))
						ui.Text(label).Style(style.FontSize(10), style.TextColor(style.Palette.TextMuted))
					})
				}
			})
			if a.ai.Config.Enabled && !a.onlyWrong {
				control("ai-diagnose", "AI 薄弱点诊断", aiSparkIcon, outlineButton, a.diagnoseAI).Label("AI薄弱点诊断").Disabled(a.ai.Busy)
			}
			ui.ProgressBar(float64(rate)/100).Style(style.Width(style.Fill), style.Height(4))
			ui.Column().Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
				ui.Text("题型正确率").Style(style.FontSize(10), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
				a.radar()
			})
			ui.Column().Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
				ui.Text("题型明细 · 正确 / 错误").Style(style.FontSize(10), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
				for _, kind := range []string{"单选题", "多选题", "判断题", "简答题", "填空题"} {
					correct, wrong := a.typeCounts(kind)
					if correct+wrong == 0 {
						continue
					}
					ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
						caption(kind)
						ui.Spacer()
						ui.Text(fmt.Sprint(correct)).Style(style.FontSize(12), style.TextColor(style.Palette.Success))
						ui.Text(" / ").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
						ui.Text(fmt.Sprint(wrong)).Style(style.FontSize(12), style.TextColor(style.Palette.Danger))
						ui.Textf(" (%d%%)", roundedPercent(correct, correct+wrong)).Style(style.FontSize(10), style.TextColor(style.Palette.TextMuted))
					})
				}
			})
		})
	})
}
func (a *app) typeCounts(kind string) (good, bad int) {
	for _, q := range a.questions {
		if a.inPracticeBank(q) && q.Kind == kind {
			if r, ok := a.answers[q.ID]; ok {
				if r.Correct {
					good++
				} else {
					bad++
				}
			}
		}
	}
	return
}
func (a *app) wrongPanel() {
	bad := a.wrongCountForCurrentBank()
	ui.Column().Key("wrong-content").Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Padding(0, 0, 12, 0), style.Margin(0, 0, 12, 0), style.BorderColor(style.Palette.Border.Alpha(.5)), style.Align(style.Center), style.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Text("错题本").Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
			ui.Spacer()
			if bad > 0 {
				ui.Textf("%d 题", bad).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
				control("clear-wrong", "清空", nil, ghostButton, func() {
					bank := a.bank
					if a.onlyWrong {
						bank = ""
					}
					a.openWrongClear(bank)
				}).Style(style.Height(20), style.Padding(0, 4)).Disabled(a.wrongClearBusy)
			}
		})
		if bad == 0 {
			ui.Column().Key("wrong-empty").Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				emptyIcon(pulseIcon)
				ui.Text("暂无错题").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.Margin(12, 0, 0, 0))
				ui.Text("答题后错题自动收集").Style(style.FontSize(10), style.TextColor(style.Palette.TextMuted.Alpha(.6)), style.Margin(4, 0, 0, 0))
			})
		} else {
			ui.ScrollView().Key("wrong-scroll").Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
					for _, q := range a.questions {
						r, ok := a.answers[q.ID]
						if !ok || !r.InWrongBook() || !a.inPracticeBank(q) {
							continue
						}
						ui.ButtonBase().Key("review-"+q.ID).Label("查看解析").Style(style.Width(style.Fill), style.Padding(12, 0), style.BorderColor(style.Palette.Border.Alpha(.3)), style.BorderWidth(0, 0, 1, 0)).OnClick(afterViewChange(func() {
							if !a.inStudyScope(q) {
								a.setStudyScope(studyFilter{})
							}
							a.filter = "全部"
							a.filters = nil
							a.importantOnly = false
							a.reorder()
							for i, item := range a.visible() {
								if item.ID == q.ID {
									a.navigateForReview(i)
									break
								}
							}
						})).Children(func() {
							ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
								mathTextPrefix("", q.Prompt, 14, style.Palette.Text, 160).Style(style.FontWeight(500), style.LineHeight(1.625), style.Width(style.Fill))
								if a.onlyWrong {
									ui.Text("查看解析").Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
									return
								}
								ui.Column().Style(style.Width(style.Fill), style.Gap(2)).Children(func() {
									for display, i := range domain.ResponseOrder(q, r) {
										opt := q.Options[i]
										color := style.Palette.TextMuted
										if q.Answer&(1<<i) != 0 {
											color = style.Palette.Success
										}
										mathTextPrefix(fmt.Sprintf("%c. ", rune('A'+display)), opt, 11, color, 160).Style(style.LineHeight(1.5), style.Width(style.Fill))
									}
								})
								given, expected := domain.ResponseLetters(q, r, r.Choice), domain.ResponseLetters(q, r, q.Answer)
								if domain.IsTextQuestion(q) {
									given, expected = r.Text, q.TextAnswer
								}
								ui.Row().Style(style.Width(style.Fill), style.Gap(12), style.Wrap(true)).Children(func() {
									mathTextPrefix("你的 ", given, 12, style.Palette.Danger, 125).Style(style.MinWidth(0))
									mathTextPrefix("正确 ", expected, 12, style.Palette.Success, 125).Style(style.MinWidth(0))
								})
								mistakeNoteSummary(r.Note)
							})
						})
					}
				})
			})
		}
		ui.Column().Key("wrong-footer").Style(style.Width(style.Fill), style.NoShrink(true), style.Padding(10, 0, 0, 0), style.BorderColor(style.Palette.Border.Alpha(.5)), style.Gap(8), style.BorderWidth(1, 0, 0, 0)).Children(func() {
			label := "保存到我的"
			if a.savedWrong {
				label = "已保存到我的"
			} else if a.wrongSaving {
				label = "保存中…"
			}
			control("save-wrong", label, nil, primaryButton, a.saveWrongBook).Style(style.Width(style.Fill), style.Height(32)).Disabled(a.savedWrong || a.wrongSaving || a.mistakeNoteSaving || bad == 0 || a.store == nil)
			control("export-wrong", "导出错题 ▾", nil, outlineButton, func() { a.exportOpen = !a.exportOpen }).Style(style.Width(style.Fill), style.Height(32)).Disabled(bad == 0 || a.mistakeNoteSaving)
			if a.exportOpen {
				ui.Row().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
					control("export-md", "Markdown", nil, ghostButton, func() { a.exportWrong("md") })
					control("export-txt", "纯文本", nil, ghostButton, func() { a.exportWrong("txt") })
				})
			}
		})
	})
}
