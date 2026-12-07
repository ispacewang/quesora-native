// 练习正文、题型筛选、模式开关和答题反馈；选项显示索引在事件入口转回原始索引。

package desktop

import (
	"fmt"
	"strings"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ispacewang/quesora-native/internal/domain"
)

func (a *app) quiz() {
	_, height := contextDimensions()
	ui.ScrollView().Key("quiz-scroll").TrackScroll(a.practiceScroll).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill)).Children(func() {
		ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinHeight(max(0, height-a.contentTitleHeight()-a.contentToolbarHeight()-practiceFooterHeight)), mygostyle.Padding(0, 0, 16, 0)).Children(func() {
			a.bankBar()
			if a.studyScope != (studyFilter{}) {
				ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(4, 16), mygostyle.Gap(8), mygostyle.Align(mygostyle.Center)).Children(func() {
					ui.Text(a.studyScope.summary()).Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.SingleLine(true), mygostyle.FontSize(12))
					control("clear-study", "返回全部题目", nil, ghostButton, func() { a.applyStudyFilter(studyFilter{}, "") })
				})
			}
			q, ok := a.current()
			if !ok {
				ui.Column().Key("empty-question").Style(mygostyle.Grow(1), mygostyle.Justify(mygostyle.Center), mygostyle.Width(mygostyle.Fill), mygostyle.Padding(80, 20), mygostyle.Align(mygostyle.Center), mygostyle.Gap(16)).Children(func() {
					ui.Box().Style(mygostyle.Width(48), mygostyle.Height(48)).Style(mygostyle.Radius(24), mygostyle.Background(mygostyle.Palette.Surface), mygostyle.Opacity(.4), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Children(func() { icon(infoIcon, 18) })
					text := "题库为空"
					switch {
					case a.onlyWrong && a.wrongPracticeCount() == 0:
						text = "暂无待重刷的错题"
					case a.onlyWrong:
						text = "当前筛选没有错题"
					case a.bank == "":
						text = "选择一个题库开始答题"
					}
					ui.Text(text).Style(mygostyle.FontSize(14), mygostyle.TextColor(mygostyle.Palette.TextMuted))
					if len(a.questions) == 0 {
						ui.Text("导入 Excel 或 CSV，开始积累你的学习记录。").Style(mygostyle.FontSize(12), mygostyle.Width(mygostyle.Fill), mygostyle.TextAlign(mygostyle.Center), mygostyle.TextColor(mygostyle.Palette.TextMuted))
						control("first-import", "导入第一个题库", uploadIcon, primaryButton, a.openImport).Label("导入第一个题库").Style(mygostyle.Height(34))
					}
					if a.onlyWrong {
						if a.wrongPracticeCount() > 0 {
							control("show-all-wrong", "查看全部错题", nil, ghostButton, func() { a.toggleFilter("全部") })
						}
					} else if a.bank != "" {
						control("show-all", "查看全部题目", nil, ghostButton, func() {
							a.clearStudyScope()
							a.filter = "全部"
							a.filters = nil
							a.importantOnly = false
							a.onlyWrong = false
							a.reorder()
							a.navigate(0)
						})
					}
				})
				return
			}
			ui.Column().Key("question-shell").Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(16)).Children(func() {
				ui.Column().Key("question-content").Label("题卡").Style(mygostyle.Width(mygostyle.Fill), mygostyle.MaxWidth(800), mygostyle.AlignSelf(mygostyle.Center), mygostyle.Padding(20, 16)).Children(func() {
					a.questionToolbar(q)
					mathText(q.Prompt, 16, mygostyle.Palette.Text).Label("题干").Style(mygostyle.FontWeight(600), mygostyle.LineHeight(1.625), mygostyle.Width(mygostyle.Fill), mygostyle.Margin(0, 0, 32, 0))
					questionDiagram(q, true)
					if q.Graph {
						a.functionGraph()
					}
					r, done := a.currentResponse(q)
					var typed *ui.Signal[string]
					if domain.IsTextQuestion(q) || len(q.Options) == 0 {
						typed = boundValue(&a.typed)
					}
					a.importantOptions(q, done, r.Correct, func() {
						if len(q.Options) == 0 || q.Kind == "简答题" || q.Kind == "填空题" {
							a.textAnswer(q, done, typed)
						} else {
							if q.Kind == "多选题" && !done {
								ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Margin(0, 0, 2, 0)).Children(func() {
									ui.Text("多选题 · 可多选").Style(mygostyle.FontSize(10), mygostyle.TextColor(mygostyle.Palette.TextMuted))
									ui.Spacer()
									mask := uint(1<<len(q.Options)) - 1
									label := "一键全选"
									if a.chosen == mask {
										label = "取消全选"
									}
									control("select-all", label, nil, ghostButton, func() {
										if a.chosen == mask {
											a.chosen = 0
										} else {
											a.chosen = mask
										}
									}).Style(mygostyle.Height(22))
								})
							}
							for display, original := range a.displayOptions(q) {
								a.option(q, display, original, done)
							}
						}
					})
					if a.notice != "" {
						ui.Text(a.notice).Style(mygostyle.FontSize(12), mygostyle.TextColor(mygostyle.Palette.Danger), mygostyle.Width(mygostyle.Fill), mygostyle.Margin(0, 0, 8, 0))
					}
					if done && !r.Correct {
						a.answerFeedback(q, r)
					}
					ui.Row().Key("question-actions").Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(16, 0, 0, 0), mygostyle.BorderColor(mygostyle.Palette.Border.Alpha(.4)), mygostyle.Gap(10), mygostyle.BorderWidth(1, 0, 0, 0)).Children(func() {
						control("prev", "上一题", leftIcon, outlineButton, func() { a.navigate(a.index - 1) }).Label("上一题").Style(mygostyle.Height(32)).Disabled(a.index == 0)
						if done {
							control("next", "下一题 →", nil, primaryButton, a.nextQuestion).Label("下一题").Style(mygostyle.Height(32))
						} else {
							label := "提交答案"
							if a.ai.Config.Enabled && a.ai.Config.AutoJudge {
								label = "提交并 AI 判题"
							}
							if a.ai.Busy && a.ai.Task == "answer" {
								label = "AI 正在判题…"
							}
							if a.quick {
								label = "提交并继续 →"
							}
							b := control("submit", label, nil, primaryButton, a.submit).Label("提交答案").Style(mygostyle.Height(32))
							judging := a.ai.Busy && a.ai.Task == "answer"
							if typed != nil {
								b.Disabled(func() bool { return judging || strings.TrimSpace(typed.Get()) == "" })
							} else {
								b.Disabled(judging || a.chosen == 0)
							}
							if judging {
								control("cancel-ai-answer", "取消判题", nil, outlineButton, a.cancelAITask).Label("取消AI判题")
							}
						}
					})
					if done {
						if r.Correct {
							a.answerFeedback(q, r)
						}
						if !r.Correct && (!a.quick || a.quickPauseWrong) {
							a.mistakeNoteEditor(q, r)
						}
						if a.ai.Config.Enabled {
							control("ai-review", "AI 复核本题", aiSparkIcon, outlineButton, a.judgeAIQuestion).Label("AI复核本题").Style(mygostyle.Margin(12, 0, 0, 0)).Disabled(a.ai.Busy)
						}
					}
				})
			})
		})
	})
	nativeModal(&a.finishOpen, false, func() {
		ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(16)).Children(func() {
			if a.studyScope != (studyFilter{}) {
				ui.Text("本轮选题练习已完成").Style(mygostyle.FontSize(18))
				control("restart-study", "再练一遍", nil, outlineButton, a.restartCycle)
				control("finish-study", "返回全部题目", nil, primaryButton, func() { a.applyStudyFilter(studyFilter{}, "") })
				return
			}
			if a.onlyWrong {
				remaining := a.wrongPracticeCount()
				if remaining == 0 {
					ui.Text("全部错题已答对").Style(mygostyle.FontSize(18), mygostyle.FontWeight(600))
					control("exit-wrong", "返回原题库", nil, primaryButton, a.toggleWrongPractice).Style(mygostyle.AlignSelf(mygostyle.End))
					return
				}
				ui.Text("本轮错题已刷完").Style(mygostyle.FontSize(18), mygostyle.FontWeight(600))
				ui.Textf("还有 %d 道错题，可以继续练习。", remaining).Style(mygostyle.FontSize(14))
				ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Justify(mygostyle.End), mygostyle.Gap(8)).Children(func() {
					control("exit-wrong", "返回原题库", nil, outlineButton, a.toggleWrongPractice)
					control("restart-wrong", "再练剩余错题", nil, primaryButton, func() {
						a.finishOpen = false
						a.toggleFilter("全部")
					})
				})
				return
			}
			ui.Text("你已答完整个题库").Style(mygostyle.FontSize(18), mygostyle.FontWeight(600))
			ui.Text("所有题目都已刷完，再来一遍或退出刷题？").Style(mygostyle.FontSize(14))
			ui.Row().Style(mygostyle.Gap(8)).Children(func() {
				ui.Spacer()
				control("exit-practice", "退出", nil, outlineButton, func() { a.finishOpen = false; a.bank = ""; a.navigate(0) })
				control("restart-cycle", "再来一遍", nil, primaryButton, a.restartCycle)
			})
		})
	}, mygostyle.Width(440))
}
func (a *app) questionToolbar(q domain.Question) {
	c := ui.Current()
	counts := map[string]int{}
	for _, item := range a.questions {
		if !a.inPracticeBank(item) || !a.inStudyScope(item) {
			continue
		}
		if a.onlyWrong {
			if r, ok := a.answers[item.ID]; !ok || !r.InWrongBook() {
				continue
			}
		}
		counts["全部"]++
		counts[item.Kind]++
		if a.starred[item.ID] {
			counts["重要"]++
		}
	}
	ui.Column().Key("question-heading").Label("刷题工具栏").Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(12), mygostyle.Padding(0, 0, 16, 0), mygostyle.Margin(0, 0, 20, 0), mygostyle.BorderColor(mygostyle.Palette.Border.Alpha(.5)), mygostyle.BorderWidth(0, 0, 1, 0)).Children(func() {
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(8), mygostyle.Wrap(true), mygostyle.Align(mygostyle.Center)).Children(func() {
			ui.Text(q.Kind).Style(mygostyle.FontSize(12), mygostyle.FontWeight(600), mygostyle.Padding(2, 10), mygostyle.Radius(cornerRadius(22)), mygostyle.Background(mygostyle.Palette.Accent), mygostyle.TextColor(mygostyle.Palette.AccentText))
			if a.starred[q.ID] {
				ui.Text("重要题目").Style(mygostyle.FontSize(12), mygostyle.Padding(2, 10), mygostyle.Radius(cornerRadius(22)), mygostyle.Background(mygostyle.Palette.Danger), mygostyle.TextColor(mygostyle.Palette.AccentText))
			}
			if name, _ := q.Meta["题目分类"].(string); name != "" {
				ui.Text(name).Style(mygostyle.FontSize(12), mygostyle.MaxWidth(200), mygostyle.SingleLine(true), mygostyle.Padding(2, 10), mygostyle.Radius(cornerRadius(22)), mygostyle.Background(mygostyle.Palette.Surface))
			}
			if a.onlyWrong {
				ui.Text(q.Bank).Label("错题来源："+q.Bank).Style(mygostyle.FontSize(12), mygostyle.MaxWidth(170), mygostyle.SingleLine(true), mygostyle.TextColor(mygostyle.Palette.TextMuted))
			}
			ui.Spacer()
			ui.Textf("%d / %d", a.index+1, len(a.visible())).Label("当前题目进度").Style(mygostyle.FontSize(12), mygostyle.TextColor(mygostyle.Palette.TextMuted))
			shareQuestionButton("share-question", func() { a.openShare(q, a.displayOptions(q)) })
		})
		ui.Row().Key("filters").Label("题型筛选").Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(4), mygostyle.Wrap(true), mygostyle.Align(mygostyle.Center)).Children(func() {
			ui.Text("题型").Style(mygostyle.FontSize(11), mygostyle.TextColor(mygostyle.Palette.TextMuted), mygostyle.Margin(0, 4, 0, 0))
			for _, kind := range []string{"全部", "单选题", "多选题", "判断题", "简答题", "填空题", "重要"} {
				label := kind
				if kind == "简答题" {
					label = "简答"
				}
				if kind == "填空题" {
					label = "填空"
				}
				active := a.filter == kind
				if len(a.filters) > 0 {
					active = a.filters[kind]
				}
				if kind == "重要" {
					active = a.importantOnly
				}
				button := ui.ButtonBase().Key("filter-"+kind).Label("筛选"+kind).Style(mygostyle.Height(26), mygostyle.Radius(cornerRadius(26)), mygostyle.Padding(2, 6), mygostyle.NoShrink(true), mygostyle.BorderWidth(1), mygostyle.BorderColor(mygostyle.Transparent), mygostyle.TextColor(mygostyle.Palette.TextMuted)).OnClick(afterViewChange(func() { a.toggleFilter(kind) }))
				if active {
					button.Style(mygostyle.BorderColor(mygostyle.Palette.Accent.Alpha(.4))).Style(mygostyle.Background(mygostyle.Palette.Accent.Alpha(.08))).Style(mygostyle.TextColor(mygostyle.Palette.Accent))
				}
				button.Children(func() {
					ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(4)).Children(func() {
						ui.Text(label).Style(mygostyle.FontSize(11), mygostyle.LineHeight(1.4))
						ui.Show(func() bool { return active || c.Modifiers()&ui.Shift != 0 }, func() {
							ui.Text(fmt.Sprint(counts[kind])).Label("题型数量："+kind).Style(mygostyle.FontSize(10), mygostyle.FontWeight(600))
						})
					})
				})
			}
		})
		ui.Row().Key("modes").Label("练习模式").Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(6), mygostyle.Wrap(true), mygostyle.Align(mygostyle.Center)).Children(func() {
			if a.ai.Config.Enabled {
				control("ai-grade-mode", "AI判题设置", aiSparkIcon, outlineButton, func() { a.openAI("settings") }).Tooltip("在服务商配置中选择是否使用 AI 判题").Style(mygostyle.Height(26))
			}
			ui.Text("练习").Style(mygostyle.FontSize(11), mygostyle.TextColor(mygostyle.Palette.TextMuted), mygostyle.Margin(0, 4, 0, 0))
			for _, mode := range []struct {
				name   string
				tip    string
				active bool
				s      *ui.SVG
				fn     func()
			}{
				{"重新作答", "开启后，做过的题也可重新作答；提交后更新该题记录。关闭后显示上次结果。", a.repeatPractice, historyIcon, a.toggleRepeatPractice},
				{"随机题序", "开启后随机排列题目顺序，一轮内不重复；关闭后按原顺序练习。", a.random, shuffleIcon, a.toggleRandom}, {"速刷", quickModeHint, a.quick, zapIcon, a.toggleQuick}, {"打乱选项", "开启后打乱选择题的选项顺序；关闭后恢复原顺序，正确答案随选项同步。", a.shuffle, shuffleIcon, a.toggleShuffle},
			} {
				if a.onlyWrong && mode.name == "重新作答" {
					continue
				}
				style := outlineButton
				if mode.active {
					style = primaryButton
				}
				control("mode-"+mode.name, mode.name, mode.s, style, mode.fn).Tooltip(mode.tip).Style(mygostyle.NoShrink(true))
			}
		})
	})
}
func (a *app) option(q domain.Question, display, original int, done bool) {
	selected := a.chosen&(1<<original) != 0
	correct := q.Answer&(1<<original) != 0
	border, bg, fg, letterBG, letterFG := mygostyle.Palette.Border.Alpha(.5), mygostyle.Palette.Background, mygostyle.Palette.Text, mygostyle.Transparent, mygostyle.Palette.TextMuted
	if selected {
		border = mygostyle.Palette.Accent
		bg = mygostyle.Palette.Accent.Alpha(.05)
		letterBG = mygostyle.Palette.Accent
		letterFG = mygostyle.Palette.AccentText
	}
	var resultIcon *ui.SVG
	if done {
		if correct {
			border = mygostyle.Palette.Success.Alpha(.3)
			bg = mygostyle.Palette.Success.Alpha(.06)
			letterBG = mygostyle.Palette.Success
			letterFG = mygostyle.Palette.AccentText
			resultIcon = checkIcon
		} else if selected {
			border = mygostyle.Palette.Danger.Alpha(.3)
			bg = mygostyle.Palette.Danger.Alpha(.05)
			letterBG = mygostyle.Palette.Danger
			letterFG = mygostyle.Palette.AccentText
			resultIcon = closeIcon
		} else {
			border = mygostyle.Palette.Border.Alpha(.2)
			fg = mygostyle.Palette.TextMuted
			letterFG = mygostyle.Palette.TextMuted.Alpha(.6)
		}
	}
	label := fmt.Sprintf("%c. %s", rune('A'+display), q.Options[original])
	key := fmt.Sprintf("option-%s-%d", q.ID, display)
	var b ui.Element
	if done {
		b = ui.Box().Key(key)
	} else {
		b = ui.ButtonBase().Key(key).OnClick(afterViewChange(func() { a.choose(original) }))
	}
	b.Label(label).Style(mygostyle.Width(mygostyle.Fill)).Style(mygostyle.MinHeight(50)).Style(mygostyle.Radius(cornerRadius(50))).Style(mygostyle.Padding(12, 14)).Style(mygostyle.BorderWidth(1), mygostyle.BorderColor(border)).Style(mygostyle.Background(bg))
	if !done && !selected {
		b.Style(mygostyle.Hover(mygostyle.BorderColor(mygostyle.Palette.Accent.Alpha(.4)), mygostyle.Background(mygostyle.Palette.Accent.Alpha(.02))))
	}
	b.Children(func() {
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(12), mygostyle.Align(mygostyle.Start)).Children(func() {
			lc := mygostyle.Palette.TextMuted.Alpha(.25)
			if selected || done && correct {
				lc = letterBG
			}
			ui.Box().Style(mygostyle.Width(24), mygostyle.Height(24)).Style(mygostyle.NoShrink(true), mygostyle.Radius(cornerRadius(24)), mygostyle.BorderWidth(1), mygostyle.BorderColor(lc), mygostyle.Background(letterBG), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Children(func() {
				ui.Text(string(rune('A'+display))).Style(mygostyle.FontSize(12), mygostyle.FontWeight(600), mygostyle.TextColor(letterFG))
			})
			mathText(q.Options[original], 14, fg).Style(mygostyle.LineHeight(1.625), mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Margin(2, 0, 0, 0))
			if resultIcon != nil {
				color := mygostyle.Palette.Success
				if !correct {
					color = mygostyle.Palette.Danger
				}
				status := "你的选择"
				if correct {
					status = "正确答案"
					if selected {
						status = "你的选择 · 正确"
					}
				}
				ui.Text(status).Style(mygostyle.FontSize(12), mygostyle.TextColor(color), mygostyle.NoShrink(true))
				ui.Icon(resultIcon).Style(mygostyle.Width(14), mygostyle.Height(14)).Style(mygostyle.TextColor(color), mygostyle.Margin(4, 0, 0, 0))
			}
		})
	})
}
func (a *app) textAnswer(q domain.Question, done bool, typed *ui.Signal[string]) {
	ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center)).Children(func() {
		ui.Text(q.Kind).Style(mygostyle.FontSize(10), mygostyle.TextColor(mygostyle.Palette.TextMuted))
		ui.Spacer()
		control("answer-preview", "预览", eyeIcon, ghostButton, func() { a.showPreview = !a.showPreview }).Style(mygostyle.Height(22))
	})
	placeholder := "输入你的答案..."
	if q.Kind == "填空题" {
		placeholder = "输入正确答案..."
	}
	ui.TextArea(typed).Placeholder(placeholder).Key("answer-"+q.ID).Label("填写答案").Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(110), mygostyle.FontSize(14), mygostyle.LineHeight(1.5), mygostyle.Padding(8, 12), mygostyle.Radius(cornerRadius(80)), mygostyle.BorderWidth(1), mygostyle.BorderColor(mygostyle.Palette.Border), mygostyle.Background(mygostyle.Palette.Background)).Disabled(done)
	if a.showPreview {
		ui.Dynamic(func() {
			if text := typed.Get(); text != "" {
				mathText(text, 14, mygostyle.Palette.Text).Style(mygostyle.Width(mygostyle.Fill), mygostyle.LineHeight(1.625), mygostyle.Padding(12), mygostyle.BorderWidth(1), mygostyle.BorderColor(mygostyle.Palette.Border.Alpha(.5)), mygostyle.Background(mygostyle.Palette.Surface.Alpha(.3)))
			}
		})
	}
}
func (a *app) answerFeedback(q domain.Question, r domain.Response) {
	color := mygostyle.Palette.Danger
	symbol := closeIcon
	label := "回答错误"
	if r.Correct {
		color = mygostyle.Palette.Success
		symbol = checkIcon
		label = "回答正确！"
	}
	ui.Column().Key("feedback").Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(12), mygostyle.Margin(20, 0, 0, 0)).Children(func() {
		status := ui.Row().Key("answer-status").Label("答题结果").Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(12, 16), mygostyle.Gap(8), mygostyle.Align(mygostyle.Center), mygostyle.Radius(cornerRadius(44)), mygostyle.Background(color.Alpha(.06)))
		ink := color
		if a.rounded {
			ink = mygostyle.Hex("#963b31")
			if r.Correct {
				ink = mygostyle.Hex("#356744")
			}
			if a.dark {
				ink = mygostyle.Hex("#f0a89c")
				if r.Correct {
					ink = mygostyle.Hex("#a7d5b1")
				}
			}
			status.Style(mygostyle.Background(color.Alpha(.085)))
		} else {
			status.Style(mygostyle.BorderWidth(0, 0, 0, 3)).Style(mygostyle.BorderColor(color))
		}
		status.Children(func() {
			ui.Icon(symbol).Style(mygostyle.Width(16), mygostyle.Height(16)).Style(mygostyle.TextColor(ink))
			ui.Text(label).Style(mygostyle.FontSize(14), mygostyle.FontWeight(500), mygostyle.TextColor(ink))
		})
		if !r.Correct {
			ui.Row().Style(mygostyle.Padding(0, 16), mygostyle.Gap(8)).Children(func() {
				caption("正确答案：")
				mathText(a.displayAnswer(q), 14, mygostyle.Palette.Success).Style(mygostyle.FontWeight(600), mygostyle.MinWidth(0))
			})
		}
		if r.AIExplanation != "" {
			mathTextPrefix("AI 复核：", r.AIExplanation, 13, mygostyle.Palette.TextMuted, 300).Style(mygostyle.Width(mygostyle.Fill), mygostyle.LineHeight(1.6))
		}
		if q.Explanation != "" {
			ui.Column().Key("explanation").Style(mygostyle.Width(mygostyle.Fill), mygostyle.Radius(cornerRadius(80)), mygostyle.Padding(16), mygostyle.Gap(4), mygostyle.Background(mygostyle.Palette.Surface.Alpha(.5))).Children(func() {
				ui.Text("解析").Style(mygostyle.FontSize(10), mygostyle.FontWeight(600), mygostyle.TextColor(mygostyle.Palette.TextMuted))
				mathText(q.Explanation, 14, mygostyle.Palette.Text).Style(mygostyle.LineHeight(1.625), mygostyle.Width(mygostyle.Fill))
			})
		}
	})
}
