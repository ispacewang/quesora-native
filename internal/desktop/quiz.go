// 练习正文、题型筛选、模式开关和答题反馈；选项显示索引在事件入口转回原始索引。

package desktop

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ispacewang/quesora-native/internal/domain"
)

func (a *app) quiz(c *ui.Context) {
	_, height := c.Size()
	ui.Scroll(c.Key("quiz-scroll")).Fill().Children(func() {
		ui.Column(c).FillWidth().MinHeight(max(0, height-a.contentTitleHeight()-a.contentToolbarHeight()-practiceFooterHeight)).Padding(0, 0, 16, 0).Children(func() {
			a.bankBar(c)
			if a.studyScope != (studyFilter{}) {
				ui.Row(c).FillWidth().Padding(4, 16).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, a.studyScope.summary()).Grow(1).MinWidth(0).SingleLine().FontSize(12)
					control(c, "clear-study", "返回全部题目", nil, ghostButton, func() { a.applyStudyFilter(studyFilter{}, "") })
				})
			}
			q, ok := a.current()
			if !ok {
				ui.Column(c.Key("empty-question")).Grow(1).Justify(ui.Center).FillWidth().Padding(80, 20).AlignItems(ui.Center).Gap(16).Children(func() {
					ui.Box(c).Size(48, 48).Radius(24).Background(c.Theme().Surface).Opacity(.4).Center().Children(func() { icon(c, infoIcon, 18) })
					text := "题库为空"
					switch {
					case a.onlyWrong && a.wrongPracticeCount() == 0:
						text = "暂无待重刷的错题"
					case a.onlyWrong:
						text = "当前筛选没有错题"
					case a.bank == "":
						text = "选择一个题库开始答题"
					}
					ui.Text(c, text).FontSize(14).TextColor(c.Theme().TextMuted)
					if len(a.questions) == 0 {
						ui.Text(c, "导入 Excel 或 CSV，开始积累你的学习记录。").FontSize(12).FillWidth().TextAlign(ui.Center).TextColor(c.Theme().TextMuted)
						control(c, "first-import", "导入第一个题库", uploadIcon, primaryButton, a.openImport).Label("导入第一个题库").Height(34)
					}
					if a.onlyWrong {
						if a.wrongPracticeCount() > 0 {
							control(c, "show-all-wrong", "查看全部错题", nil, ghostButton, func() { a.toggleFilter("全部") })
						}
					} else if a.bank != "" {
						control(c, "show-all", "查看全部题目", nil, ghostButton, func() {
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
			ui.Column(c.Key("question-shell")).FillWidth().Padding(16).Children(func() {
				ui.Column(c.Key("question-content")).Label("题卡").FillWidth().MaxWidth(800).AlignSelf(ui.Center).Padding(20, 16).Children(func() {
					a.questionToolbar(c, q)
					mathText(c, q.Prompt, 16, c.Theme().Text).Label("题干").FontWeight(600).LineHeight(1.625).FillWidth().Margin(0, 0, 32, 0)
					questionDiagram(c, q, true)
					if q.Graph {
						a.functionGraph(c)
					}
					r, done := a.currentResponse(q)
					a.importantOptions(c, q, done, r.Correct, func() {
						if len(q.Options) == 0 || q.Kind == "简答题" || q.Kind == "填空题" {
							a.textAnswer(c, q, done)
						} else {
							if q.Kind == "多选题" && !done {
								ui.Row(c).FillWidth().AlignItems(ui.Center).Margin(0, 0, 2, 0).Children(func() {
									ui.Text(c, "多选题 · 可多选").FontSize(10).TextColor(c.Theme().TextMuted)
									ui.Spacer(c)
									mask := uint(1<<len(q.Options)) - 1
									label := "一键全选"
									if a.chosen == mask {
										label = "取消全选"
									}
									control(c, "select-all", label, nil, ghostButton, func() {
										if a.chosen == mask {
											a.chosen = 0
										} else {
											a.chosen = mask
										}
									}).Height(22)
								})
							}
							for display, original := range a.displayOptions(q) {
								a.option(c, q, display, original, done)
							}
						}
					})
					if a.notice != "" {
						ui.Text(c, a.notice).FontSize(12).TextColor(c.Theme().Danger).FillWidth().Margin(0, 0, 8, 0)
					}
					if done && !r.Correct {
						a.answerFeedback(c, q, r)
					}
					ui.Row(c.Key("question-actions")).FillWidth().Padding(16, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border.Alpha(.4)).Gap(10).Children(func() {
						control(c, "prev", "上一题", leftIcon, outlineButton, func() { a.navigate(a.index - 1) }).Label("上一题").Height(32).Disabled(a.index == 0)
						if done {
							control(c, "next", "下一题 →", nil, primaryButton, a.nextQuestion).Label("下一题").Height(32)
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
							b := control(c, "submit", label, nil, primaryButton, a.submit).Label("提交答案").Height(32)
							enabled := a.chosen != 0
							if domain.IsTextQuestion(q) {
								enabled = strings.TrimSpace(a.typed) != ""
							}
							if a.ai.Busy && a.ai.Task == "answer" {
								enabled = false
								control(c, "cancel-ai-answer", "取消判题", nil, outlineButton, a.cancelAITask).Label("取消AI判题")
							}
							if !enabled {
								b.Disabled(true)
							}
						}
					})
					if done {
						if r.Correct {
							a.answerFeedback(c, q, r)
						}
						if !r.Correct && (!a.quick || a.quickPauseWrong) {
							a.mistakeNoteEditor(c, q, r)
						}
						if a.ai.Config.Enabled {
							control(c, "ai-review", "AI 复核本题", aiSparkIcon, outlineButton, a.judgeAIQuestion).Label("AI复核本题").Margin(12, 0, 0, 0).Disabled(a.ai.Busy)
						}
					}
				})
			})
		})
	})
	nativeModal(c.Key("finish-dialog"), &a.finishOpen, func() {
		ui.Column(c).FillWidth().Gap(16).Children(func() {
			if a.studyScope != (studyFilter{}) {
				ui.Text(c, "本轮选题练习已完成").FontSize(18)
				control(c, "restart-study", "再练一遍", nil, outlineButton, a.restartCycle)
				control(c, "finish-study", "返回全部题目", nil, primaryButton, func() { a.applyStudyFilter(studyFilter{}, "") })
				return
			}
			if a.onlyWrong {
				remaining := a.wrongPracticeCount()
				if remaining == 0 {
					ui.Text(c, "全部错题已答对").FontSize(18).FontWeight(600)
					control(c, "exit-wrong", "返回原题库", nil, primaryButton, a.toggleWrongPractice).AlignSelf(ui.End)
					return
				}
				ui.Text(c, "本轮错题已刷完").FontSize(18).FontWeight(600)
				ui.Text(c, fmt.Sprintf("还有 %d 道错题，可以继续练习。", remaining)).FontSize(14)
				ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Children(func() {
					control(c, "exit-wrong", "返回原题库", nil, outlineButton, a.toggleWrongPractice)
					control(c, "restart-wrong", "再练剩余错题", nil, primaryButton, func() {
						a.finishOpen = false
						a.toggleFilter("全部")
					})
				})
				return
			}
			ui.Text(c, "你已答完整个题库").FontSize(18).FontWeight(600)
			ui.Text(c, "所有题目都已刷完，再来一遍或退出刷题？").FontSize(14)
			ui.Row(c).Gap(8).Children(func() {
				ui.Spacer(c)
				control(c, "exit-practice", "退出", nil, outlineButton, func() { a.finishOpen = false; a.bank = ""; a.navigate(0) })
				control(c, "restart-cycle", "再来一遍", nil, primaryButton, a.restartCycle)
			})
		})
	}).Width(440)
}
func (a *app) questionToolbar(c *ui.Context, q domain.Question) {
	t := c.Theme()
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
	showAllCounts := c.Modifiers()&ui.Shift != 0
	ui.Column(c.Key("question-heading")).Label("刷题工具栏").FillWidth().Gap(12).Padding(0, 0, 16, 0).Margin(0, 0, 20, 0).BorderWidth(0, 0, 1, 0).BorderColor(t.Border.Alpha(.5)).Children(func() {
		ui.Row(c).FillWidth().Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
			ui.Text(c, q.Kind).FontSize(12).FontWeight(600).Padding(2, 10).Radius(cornerRadius(c, 22)).Background(t.Accent).TextColor(t.AccentText)
			if a.starred[q.ID] {
				ui.Text(c, "重要题目").FontSize(12).Padding(2, 10).Radius(cornerRadius(c, 22)).Background(t.Danger).TextColor(t.AccentText)
			}
			if name, _ := q.Meta["题目分类"].(string); name != "" {
				ui.Text(c, name).FontSize(12).MaxWidth(200).SingleLine().Padding(2, 10).Radius(cornerRadius(c, 22)).Background(t.Surface)
			}
			if a.onlyWrong {
				ui.Text(c, q.Bank).Label("错题来源：" + q.Bank).FontSize(12).MaxWidth(170).SingleLine().TextColor(t.TextMuted)
			}
			ui.Spacer(c)
			ui.Text(c, fmt.Sprintf("%d / %d", a.index+1, len(a.visible()))).Label("当前题目进度").FontSize(12).TextColor(t.TextMuted)
			shareQuestionButton(c, "share-question", func() { a.openShare(q, a.displayOptions(q)) })
		})
		ui.Row(c.Key("filters")).Label("题型筛选").FillWidth().Gap(4).Wrap().AlignItems(ui.Center).Children(func() {
			ui.Text(c, "题型").FontSize(11).TextColor(t.TextMuted).Margin(0, 4, 0, 0)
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
				button := ui.ButtonBase(c.Key("filter-"+kind)).Label("筛选"+kind).Height(26).Radius(cornerRadius(c, 26)).Padding(2, 6).Shrink(0).Border(1, ui.Transparent).TextColor(t.TextMuted).OnClick(func() { a.toggleFilter(kind) })
				if active {
					button.BorderColor(t.Accent.Alpha(.4)).Background(t.Accent.Alpha(.08)).TextColor(t.Accent)
				}
				button.Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
						ui.Text(c, label).FontSize(11).LineHeight(1.4)
						if active || showAllCounts {
							ui.Text(c, fmt.Sprint(counts[kind])).Label("题型数量：" + kind).FontSize(10).FontWeight(600)
						}
					})
				})
			}
		})
		ui.Row(c.Key("modes")).Label("练习模式").FillWidth().Gap(6).Wrap().AlignItems(ui.Center).Children(func() {
			if a.ai.Config.Enabled {
				control(c, "ai-grade-mode", "AI判题设置", aiSparkIcon, outlineButton, func() { a.openAI("settings") }).Tooltip("在服务商配置中选择是否使用 AI 判题").Height(26)
			}
			ui.Text(c, "练习").FontSize(11).TextColor(t.TextMuted).Margin(0, 4, 0, 0)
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
				control(c, "mode-"+mode.name, mode.name, mode.s, style, mode.fn).Tooltip(mode.tip).Shrink(0)
			}
		})
	})
}
func (a *app) option(c *ui.Context, q domain.Question, display, original int, done bool) {
	t := c.Theme()
	selected := a.chosen&(1<<original) != 0
	correct := q.Answer&(1<<original) != 0
	border, bg, fg, letterBG, letterFG := t.Border.Alpha(.5), t.Background, t.Text, ui.Transparent, t.TextMuted
	if selected {
		border = t.Accent
		bg = t.Accent.Alpha(.05)
		letterBG = t.Accent
		letterFG = t.AccentText
	}
	var resultIcon *ui.SVG
	if done {
		if correct {
			border = t.Success.Alpha(.3)
			bg = t.Success.Alpha(.06)
			letterBG = t.Success
			letterFG = t.AccentText
			resultIcon = checkIcon
		} else if selected {
			border = t.Danger.Alpha(.3)
			bg = t.Danger.Alpha(.05)
			letterBG = t.Danger
			letterFG = t.AccentText
			resultIcon = closeIcon
		} else {
			border = t.Border.Alpha(.2)
			fg = t.TextMuted
			letterFG = t.TextMuted.Alpha(.6)
		}
	}
	label := fmt.Sprintf("%c. %s", rune('A'+display), q.Options[original])
	key := c.Key(fmt.Sprintf("option-%s-%d", q.ID, display))
	var b ui.Element
	if done {
		b = ui.Box(key)
	} else {
		b = ui.ButtonBase(key).OnClick(func() { a.choose(original) })
	}
	b.Label(label).FillWidth().MinHeight(50).Radius(cornerRadius(c, 50)).Padding(12, 14).Border(1, border).Background(bg)
	if b.Hovered() && !done && !selected {
		b.BorderColor(t.Accent.Alpha(.4)).Background(t.Accent.Alpha(.02))
	}
	b.Children(func() {
		ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Start).Children(func() {
			lc := t.TextMuted.Alpha(.25)
			if selected || done && correct {
				lc = letterBG
			}
			ui.Box(c).Size(24, 24).Shrink(0).Radius(cornerRadius(c, 24)).Border(1, lc).Background(letterBG).Center().Children(func() { ui.Text(c, string(rune('A'+display))).FontSize(12).FontWeight(600).TextColor(letterFG) })
			mathText(c, q.Options[original], 14, fg).LineHeight(1.625).Grow(1).MinWidth(0).Margin(2, 0, 0, 0)
			if resultIcon != nil {
				color := t.Success
				if !correct {
					color = t.Danger
				}
				status := "你的选择"
				if correct {
					status = "正确答案"
					if selected {
						status = "你的选择 · 正确"
					}
				}
				ui.Text(c, status).FontSize(12).TextColor(color).Shrink(0)
				ui.Icon(c, resultIcon).Size(14, 14).TextColor(color).Margin(4, 0, 0, 0)
			}
		})
	})
}
func (a *app) textAnswer(c *ui.Context, q domain.Question, done bool) {
	t := c.Theme()
	ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
		ui.Text(c, q.Kind).FontSize(10).TextColor(t.TextMuted)
		ui.Spacer(c)
		control(c, "answer-preview", "预览", eyeIcon, ghostButton, func() { a.showPreview = !a.showPreview }).Height(22)
	})
	placeholder := "输入你的答案..."
	if q.Kind == "填空题" {
		placeholder = "输入正确答案..."
	}
	ui.TextArea(c.Key("answer-"+q.ID), &a.typed).Label("填写答案").Bind(&a.answerHandle).Placeholder(placeholder).FillWidth().Height(110).FontSize(14).LineHeight(1.5).Padding(8, 12).Radius(cornerRadius(c, 80)).Border(1, t.Border).Background(t.Background).Disabled(done)
	if a.showPreview && a.typed != "" {
		mathText(c, a.typed, 14, t.Text).FillWidth().LineHeight(1.625).Padding(12).Border(1, t.Border.Alpha(.5)).Background(t.Surface.Alpha(.3))
	}
}
func (a *app) answerFeedback(c *ui.Context, q domain.Question, r domain.Response) {
	t := c.Theme()
	color := t.Danger
	symbol := closeIcon
	label := "回答错误"
	if r.Correct {
		color = t.Success
		symbol = checkIcon
		label = "回答正确！"
	}
	ui.Column(c.Key("feedback")).FillWidth().Gap(12).Margin(20, 0, 0, 0).Children(func() {
		status := ui.Row(c.Key("answer-status")).Label("答题结果").FillWidth().Padding(12, 16).Gap(8).
			AlignItems(ui.Center).Radius(cornerRadius(c, 44)).Background(color.Alpha(.06))
		ink := color
		if a.rounded {
			ink = ui.Hex("#963b31")
			if r.Correct {
				ink = ui.Hex("#356744")
			}
			if a.dark {
				ink = ui.Hex("#f0a89c")
				if r.Correct {
					ink = ui.Hex("#a7d5b1")
				}
			}
			status.Background(color.Alpha(.085))
		} else {
			status.BorderWidth(0, 0, 0, 3).BorderColor(color)
		}
		status.Children(func() {
			ui.Icon(c, symbol).Size(16, 16).TextColor(ink)
			ui.Text(c, label).FontSize(14).FontWeight(500).TextColor(ink)
		})
		if !r.Correct {
			ui.Row(c).Padding(0, 16).Gap(8).Children(func() {
				caption(c, "正确答案：")
				mathText(c, a.displayAnswer(q), 14, t.Success).FontWeight(600).MinWidth(0)
			})
		}
		if r.AIExplanation != "" {
			mathTextPrefix(c, "AI 复核：", r.AIExplanation, 13, t.TextMuted, 300).FillWidth().LineHeight(1.6)
		}
		if q.Explanation != "" {
			ui.Column(c.Key("explanation")).FillWidth().Radius(cornerRadius(c, 80)).Padding(16).Gap(4).Background(t.Surface.Alpha(.5)).Children(func() {
				ui.Text(c, "解析").FontSize(10).FontWeight(600).TextColor(t.TextMuted)
				mathText(c, q.Explanation, 14, t.Text).LineHeight(1.625).FillWidth()
			})
		}
	})
}
