// 考试、结果和历史记录的原生视图。计时来自绝对截止时间，绘制回调不执行持久化 I/O。

package desktop

import (
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ispacewang/quesora-native/internal/domain"
)

func (a *app) examDialogs() {
	a.examSetupDialog()
	a.examResumeDialog()
	nativeModal(&a.examSubmitOpen, false, func() {
		ui.Text("交卷确认").Style(style.FontSize(18), style.FontWeight(600))
		ui.Text("交卷后立即判分。").Style(style.FontSize(14))
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.End), style.Gap(8)).Children(func() {
			control("cancel", "取消", nil, outlineButton, func() { a.examSubmitOpen = false })
			control("confirm", "确定", nil, primaryButton, func() {
				if a.exam != nil {
					a.exam.submit(time.Now())
					a.persistExamDraft()
				}
				a.examSubmitOpen = false
				a.examMessage = ""
			}).Label("确认交卷")
		})
	}, style.Width(440))
	nativeModal(&a.examExitOpen, false, func() {
		ui.Text("确认退出").Style(style.FontSize(18), style.FontWeight(600))
		ui.Text("确认退出后会清除本次考试进度。").Style(style.Width(style.Fill), style.FontSize(14))
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.End), style.Gap(8)).Children(func() {
			control("cancel", "取消", nil, outlineButton, func() { a.examExitOpen = false })
			control("exit", "退出", nil, primaryButton, func() {
				e := a.exam
				if e == nil {
					e = a.pendingExam
				}
				a.discardExam(e)
			}).Label("确认退出考试").Disabled(a.examDiscarding || a.examSaving)
		})
	}, style.Width(440))
}
func (a *app) examView() {
	c := ui.Current()
	e := a.exam
	e.tick(c.Now())
	if e.Submitted {
		a.examSubmitOpen = false
		a.examResult(e)
		return
	}
	remaining := ui.NewSignal(e.remaining(c.Now()))
	var schedule func()
	var cancel func()
	schedule = func() {
		cancel = c.After(time.Second, func() {
			now := c.Now()
			e.tick(now)
			if e.Submitted {
				a.refreshView()
				return
			}
			remaining.Set(e.remaining(now))
			schedule()
		})
	}
	schedule()
	ui.OnCleanup(func() { cancel() })

	w, _ := contextDimensions()
	left := float32(208)
	if w < 900 {
		left = 148
	}
	ui.Column().Key("exam").Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Background(style.Palette.Background)).Children(func() {
		ui.Row().Key("exam-header").Style(style.Width(style.Fill), style.MinHeight(46), style.Padding(12, 20), style.Gap(12), style.Wrap(true), style.Align(style.Center), style.Background(style.Palette.Surface.Alpha(.5)), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Text(e.Bank).Style(style.FontSize(12), style.FontWeight(500))
			ui.Textf("时长 %d 分钟", e.Minutes).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
			ui.Textf("进度 %d/%d", e.completed(), len(e.Questions)).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
			ui.Spacer()
			ui.Text(func() string {
				seconds := remaining.Get()
				return fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)
			}).Label("考试倒计时").Style(style.FontSize(14), style.FontWeight(600), style.TextColor(style.Palette.Danger))
			control("exit-exam", "退出考试", nil, outlineButton, a.exitExam).Style(style.Height(28))
		})
		ui.Row().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Align(style.Stretch)).Children(func() {
			ui.ScrollView().Key("answer-card").Style(style.Width(left), style.NoShrink(true), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 1, 0, 0)).Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.Padding(16), style.Gap(16)).Children(func() {
					ui.Text("答题卡").Style(style.FontSize(11), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
					for _, kind := range domain.QuestionKinds() {
						var indices []int
						for i, q := range e.Questions {
							if q.Kind == kind {
								indices = append(indices, i)
							}
						}
						if len(indices) == 0 {
							continue
						}
						ui.Column().Key(kind).Style(style.Gap(8), style.Width(style.Fill)).Children(func() {
							ui.Text(kind).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
							cols := 4
							if w < 900 {
								cols = 3
							}
							for start := 0; start < len(indices); start += cols {
								ui.Row().Key(fmt.Sprint(start)).Style(style.Gap(6)).Children(func() {
									for _, idx := range indices[start:min(start+cols, len(indices))] {
										bg, fg, border := style.Palette.Background, style.Palette.TextMuted, style.Palette.Border
										if e.answered(idx) {
											bg = style.Palette.Success.Alpha(.10)
											fg = style.Palette.Success
											border = style.Palette.Success.Alpha(.3)
										}
										if e.Marked[idx] {
											bg = style.Hex("#f59e0b").Alpha(.1)
											fg = style.Hex("#c4871c")
											border = fg.Alpha(.4)
										}
										if idx == e.Current {
											bg = style.Palette.Accent
											fg = style.Palette.AccentText
											border = style.Palette.Accent
										}
										ui.ButtonBase().Key(fmt.Sprint(idx)).Label(fmt.Sprintf("考试第%d题", idx+1)).Style(style.Width(28), style.Height(28)).Style(style.Radius(cornerRadius(28)), style.BorderWidth(1), style.BorderColor(border), style.Background(bg), style.Align(style.Center), style.Justify(style.Center)).OnClick(afterViewChange(func() { a.selectExamQuestion(idx) })).Children(func() {
											ui.Text(fmt.Sprint(idx+1)).Style(style.FontSize(11), style.TextColor(fg))
											if e.Important[idx] {
												img := importantShield
												if a.dark {
													img = importantShieldDark
												}
												ui.Image(img).Style(style.Position(style.Absolute), style.Right(-4), style.Top(-4)).Style(style.Width(14), style.Height(14))
											}
										})
									}
								})
							}
						})
					}
				})
			})
			ui.ScrollView().Key("exam-question-scroll").TrackScroll(a.examScroll).Style(style.Grow(1), style.MinWidth(0)).Children(func() { a.examQuestion(e) })
			if w >= 1100 {
				ui.Column().Key("exam-hints").Style(style.Width(300), style.NoShrink(true), style.Padding(20, 16), style.Gap(16), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 0, 1)).Children(func() {
					ui.Text("提示").Style(style.FontSize(11), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
					for _, s := range []string{"· 点击答题卡序号快速跳转", "· ☆ 标记可标记疑问题目", "· 交卷后自动判分"} {
						ui.Text(s).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.Width(style.Fill), style.LineHeight(1.6))
					}
				})
			}
		})
	})
}
func (a *app) selectExamQuestion(index int) {
	a.exam.Current = index
	if a.examScroll != nil {
		a.examScroll.ScrollTo(0, 0)
	}
	a.exam.preview = false
	a.examMessage = ""
	a.scheduleExamDraft()
}

func (a *app) examQuestion(e *examSession) {
	idx := e.Current
	q := e.Questions[idx]
	ui.Column().Key("exam-question"+q.ID).Style(style.Width(style.Fill), style.MaxWidth(740), style.AlignSelf(style.Center), style.Padding(32, 28)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(8), style.Align(style.Center), style.Wrap(true), style.Margin(0, 0, 24, 0)).Children(func() {
			ui.Textf("第 %d 题", idx+1).Style(style.FontSize(16), style.FontWeight(600), style.TextColor(style.Palette.Accent))
			ui.Text(q.Kind).Style(style.FontSize(12), style.Padding(2, 10), style.Radius(cornerRadius(22)), style.Background(style.Palette.Accent), style.TextColor(style.Palette.AccentText))
			if e.Important[idx] {
				ui.Text("重要题目").Style(style.FontSize(12), style.Padding(2, 10), style.Radius(cornerRadius(22)), style.Background(style.Palette.Danger), style.TextColor(style.Palette.AccentText))
			}
			for _, key := range []string{"题目分类", "一级纲要"} {
				if text, _ := q.Meta[key].(string); text != "" {
					ui.Text(text).Style(style.FontSize(12), style.Padding(2, 8), style.Radius(cornerRadius(22)), style.Background(style.Palette.Surface))
				}
			}
			ui.Spacer()
			shareQuestionButton("share-exam", func() { a.openShare(q, domain.ResponseOrder(q, e.Responses[idx])) })
			label := "☆ 标记"
			if e.Marked[idx] {
				label = "★ 已标记"
			}
			control("mark", label, nil, ghostButton, func() { e.Marked[idx] = !e.Marked[idx]; a.scheduleExamDraft() }).Label("标记疑题")
		})
		mathText(q.Prompt, 16, style.Palette.Text).Style(style.FontWeight(600), style.LineHeight(1.625), style.Width(style.Fill), style.Margin(0, 0, 32, 0))
		questionDiagram(q, true)
		examAnswerEditor(e, func() { a.examMessage = ""; a.scheduleExamDraft() })
		if a.examMessage != "" {
			ui.Text(a.examMessage).Style(style.FontSize(12), style.TextColor(style.Palette.Danger), style.Margin(12, 0, 0, 0))
		}
		ui.Row().Style(style.Width(style.Fill), style.Margin(32, 0, 0, 0), style.Gap(8)).Children(func() {
			control("prev", "上一题", nil, outlineButton, func() { a.selectExamQuestion(idx - 1) }).Style(style.Height(40)).Disabled(idx == 0)
			control("next", "下一题", nil, outlineButton, func() { a.selectExamQuestion(idx + 1) }).Style(style.Height(40)).Disabled(idx == len(e.Questions)-1)
			ui.Spacer()
			control("submit", "交卷", nil, primaryButton, a.requestExamSubmit).Style(style.Height(40))
		})
	})
}
func examAnswerEditor(e *examSession, changed func()) {
	q := e.Questions[e.Current]
	r := &e.Responses[e.Current]
	if domain.IsTextQuestion(q) {
		ui.Row().Style(style.Width(style.Fill)).Children(func() {
			ui.Text("输入答案").Style(style.FontSize(10), style.TextColor(style.Palette.TextMuted))
			ui.Spacer()
			control("preview", "预览", eyeIcon, ghostButton, func() { e.preview = !e.preview })
		})
		draft := boundValue(&r.Text)
		ui.TextArea(draft).Placeholder("输入你的答案...").Key("exam-text").Label("考试填写答案").Style(style.Width(style.Fill), style.Height(110), style.FontSize(14), style.LineHeight(1.5), style.Padding(8, 12), style.Radius(cornerRadius(80)), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).OnChange(func() { r.Text = draft.Peek(); changed() })
		if e.preview {
			ui.DynamicOn(draft.Get, func(text string) {
				mathText(text, 14, style.Palette.Text).Style(style.Width(style.Fill), style.Radius(cornerRadius(80)), style.Padding(12), style.LineHeight(1.625), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Margin(8, 0, 0, 0))
			})
		}
	} else {
		ui.Column().Key("exam-options").Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
			for display, original := range domain.ResponseOrder(q, *r) {
				selected := r.Choice&(1<<original) != 0
				border, bg, fg := style.Palette.Border.Alpha(.5), style.Palette.Background, style.Palette.TextMuted
				if selected {
					border = style.Palette.Accent
					bg = style.Palette.Accent.Alpha(.05)
					fg = style.Palette.Accent
				}
				ui.ButtonBase().Key(fmt.Sprint(display)).Label(fmt.Sprintf("考试选项%c. %s", rune('A'+display), q.Options[original])).Style(style.Width(style.Fill), style.MinHeight(46), style.Padding(10, 14), style.Radius(cornerRadius(46)), style.Background(bg), style.BorderWidth(1), style.BorderColor(border)).OnClick(afterViewChange(func() { e.choose(original); changed() })).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Gap(12), style.Align(style.Start)).Children(func() {
						lb, lf := style.Transparent, style.Palette.TextMuted
						if selected {
							lb = style.Palette.Accent
							lf = style.Palette.AccentText
						}
						ui.Box().Style(style.Width(24), style.Height(24)).Style(style.NoShrink(true), style.Radius(cornerRadius(24)), style.BorderWidth(1), style.BorderColor(border), style.Background(lb), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
							ui.Text(string(rune('A'+display))).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(lf))
						})
						mathText(q.Options[original], 14, fg).Style(style.Grow(1), style.MinWidth(0), style.LineHeight(1.625), style.Margin(2, 0, 0, 0))
					})
				})
			}
		})
	}

}
func (a *app) examResult(e *examSession) {
	n := len(e.Questions)
	ratio := float32(e.Score) / float32(n)
	color := style.Palette.Danger
	if ratio >= .6 {
		color = style.Palette.Success
	}
	ui.ScrollView().Key("exam-result-scroll").Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Background(style.Palette.Background)).Children(func() {
		ui.Column().Key("exam-result").Style(style.Width(style.Fill), style.MaxWidth(resultWidth(e)), style.AlignSelf(style.Center), style.Padding(24, 32), style.Gap(24)).Children(func() {
			ui.Row().Style(style.Width(style.Fill)).Children(func() {
				control("back", "返回题库", nil, ghostButton, a.exitExam)
				ui.Spacer()
				label := "保存成绩"
				if e.Saved {
					label = "已保存"
				} else if a.examSaving {
					label = "保存中…"
				}
				control("save", label, downloadIcon, outlineButton, a.saveExam).Disabled(e.Saved || a.examSaving)
			})
			ui.Column().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(16)).Children(func() {
				ui.Box().Style(style.Width(144), style.Height(144)).Style(style.Align(style.Center), style.Justify(style.Center)).Draw(func(p *ui.Painter, r ui.Rect) {
					cx, cy := r.X+72, r.Y+72
					circle := &ui.Path{}
					circle.Circle(cx, cy, 62.4)
					p.StrokePath(circle, 7.2, style.Palette.Border)
					var points [][2]float32
					for i := 0; i <= 120; i++ {
						angle := -math.Pi/2 + float64(i)/120*float64(ratio)*2*math.Pi
						points = append(points, [2]float32{cx + 62.4*float32(math.Cos(angle)), cy + 62.4*float32(math.Sin(angle))})
					}
					if ratio > 0 {
						p.StrokePolyline(points, 7.2, color)
					}
				}).Children(func() {
					ui.Column().Style(style.Align(style.Center), style.Gap(4)).Children(func() {
						ui.Text("综合成绩").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
						ui.Text(fmt.Sprint(e.Score)).Style(style.FontSize(36), style.FontWeight(700))
						ui.Textf("/ %d", n).Style(style.FontSize(14), style.TextColor(style.Palette.TextMuted))
					})
				})
				ui.Text(e.gradeText()).Style(style.FontSize(18), style.FontWeight(600), style.TextColor(color))
				ui.Textf("实际正确率 %d%% · 答对 %d 题 · 答错 %d 题", roundedPercent(e.Correct, n), e.Correct, n-e.Correct).Style(style.FontSize(14), style.TextColor(style.Palette.TextMuted))
				if e.ImportantFailed {
					ui.Text(e.penaltyMessage()).Style(style.FontSize(12), style.TextColor(style.Palette.Danger))
				}
				if e.TimedOut {
					ui.Text("考试时间已到，试卷已自动提交。").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
				}
			})
			ui.Row().Style(style.Width(style.Fill), style.Height(8), style.Gap(6)).Children(func() {
				if e.Correct > 0 {
					ui.Box().Style(style.Grow(float32(e.Correct)), style.Height(8), style.Background(style.Palette.Success))
				}
				if n-e.Correct > 0 {
					ui.Box().Style(style.Grow(float32(n-e.Correct)), style.Height(8), style.Background(style.Palette.Danger))
				}
			})
			if a.examMessage != "" {
				ui.Text(a.examMessage).Style(style.TextColor(style.Palette.Danger), style.FontSize(12))
			}
			if e.Correct == n {
				ui.Text("没有错题，继续保持！").Style(style.FontSize(14), style.TextColor(style.Palette.TextMuted), style.AlignSelf(style.Center))
			} else {
				a.examRetryHeader(e)
				w, _ := contextDimensions()
				var wrong []int
				for i, r := range e.Responses {
					if !r.Correct {
						wrong = append(wrong, i)
					}
				}
				cols := 1
				if w >= 1000 {
					cols = 2
				}
				for start := 0; start < len(wrong); start += cols {
					ui.Row().Key(fmt.Sprint(start)).Style(style.Width(style.Fill), style.Gap(16), style.Align(style.Start)).Children(func() {
						for _, i := range wrong[start:min(start+cols, len(wrong))] {
							ui.Column().Key(fmt.Sprint(i)).Style(style.Grow(1), style.MinWidth(0)).Children(func() { reviewQuestion(e.Questions[i], e.Responses[i], e.Important[i], i+1) })
						}
						if cols == 2 && start+1 == len(wrong) {
							ui.Box().Style(style.Grow(1), style.MinWidth(0))
						}
					})
				}
			}
		})
	})
	if e.Score == n && !e.Finished.IsZero() {
		drawConfetti(e.Finished)
	}
}
func reviewQuestion(q domain.Question, r domain.Response, important bool, index int) {
	border := style.Palette.Border
	if important {
		border = style.Palette.Danger.Alpha(.7)
	}
	ui.Column().Style(style.Width(style.Fill), style.Radius(cornerRadius(100)), style.Padding(16), style.Gap(12), style.BorderWidth(1), style.BorderColor(border)).Children(func() {
		ui.Row().Style(style.Gap(6), style.Wrap(true)).Children(func() {
			ui.Textf("%d · %s", index, q.Kind).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
			if important {
				ui.Text("重要题目").Style(style.FontSize(11), style.TextColor(style.Palette.Danger))
			}
		})
		mathText(q.Prompt, 14, style.Palette.Text).Style(style.Width(style.Fill), style.FontWeight(600), style.LineHeight(1.625))
		questionDiagram(q, false)
		if !domain.IsTextQuestion(q) {
			for display, original := range domain.ResponseOrder(q, r) {
				fg := style.Palette.Text
				if q.Answer&(1<<original) != 0 {
					fg = style.Palette.Success
				} else if r.Choice&(1<<original) != 0 {
					fg = style.Palette.Danger
				}
				mathTextPrefix(fmt.Sprintf("%c. ", rune('A'+display)), q.Options[original], 13, fg, 300).Style(style.Width(style.Fill), style.LineHeight(1.6))
			}
		}
		given, expected := domain.ResponseLetters(q, r, r.Choice), domain.ResponseLetters(q, r, q.Answer)
		if domain.IsTextQuestion(q) {
			given, expected = r.Text, q.TextAnswer
		}
		if given == "" {
			given = "未作答"
		}
		givenColor := style.Palette.Danger
		if r.Correct {
			givenColor = style.Palette.Success
		}
		mathTextPrefix("你的答案：", given, 12, givenColor, 300).Style(style.Width(style.Fill))
		mathTextPrefix("正确答案：", expected, 12, style.Palette.Success, 300).Style(style.Width(style.Fill))
		if q.Explanation != "" {
			mathTextPrefix("解析：", q.Explanation, 12, style.Palette.TextMuted, 300).Style(style.Width(style.Fill), style.LineHeight(1.6))
		}
		mistakeNoteSummary(r.Note)
	})
}
func resultWidth(e *examSession) float32 {
	if e.Correct == len(e.Questions) {
		return 640
	}
	return 900
}
func smallScoreRing(e *examSession) {
	ratio := float32(e.Score) / float32(len(e.Questions))
	col := style.Palette.Danger
	if ratio >= .8 {
		col = style.Palette.Success
	} else if ratio >= .6 {
		col = style.Hex("#c58b2e")
	}
	ui.Box().Style(style.Width(52), style.Height(52)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).Draw(func(p *ui.Painter, r ui.Rect) {
		circle := &ui.Path{}
		circle.Circle(r.X+26, r.Y+26, 21)
		p.StrokePath(circle, 4.5, style.Palette.Border)
		if ratio > 0 {
			var points [][2]float32
			for i := 0; i <= 80; i++ {
				angle := -math.Pi/2 + float64(i)/80*float64(ratio)*2*math.Pi
				points = append(points, [2]float32{r.X + 26 + 21*float32(math.Cos(angle)), r.Y + 26 + 21*float32(math.Sin(angle))})
			}
			p.StrokePolyline(points, 4.5, col)
		}
	}).Children(func() { ui.Textf("%d%%", e.percentage()).Style(style.FontSize(11), style.FontWeight(700)) })
}
func (a *app) historyView() {
	_, h := contextDimensions()
	ui.DialogBase(boundOpen(&a.historyOpen), func(back, panel ui.Element) {
		back.Style(style.Top(a.contentTitleHeight())).Style(style.Background(style.RGBA(0, 0, 0, .1)))
		panel.Key("history-drawer").Label("我的记录面板").Style(style.Position(style.Absolute)).Style(style.Top(a.contentTitleHeight())).Style(style.Right(0)).Style(style.Width(380)).Style(style.Height(max(0, h-a.contentTitleHeight()))).Style(style.Padding(0)).Style(style.Radius(cornerRadius(120), 0, 0, cornerRadius(120))).Style(style.Overflow(style.Clip)).Style(style.Background(style.Palette.Background)).Style(style.BorderWidth(0, 0, 0, 1)).Style(style.BorderColor(style.Palette.Border)).Style(style.Shadow(style.BoxShadow{X: -6, Y: 0, Blur: 20, Spread: 0, Color: style.RGBA(0, 0, 0, .1)})).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Padding(16, 20), style.Gap(8), style.Align(style.Center), style.BorderColor(style.Palette.Border.Alpha(.5)), style.BorderWidth(0, 0, 1, 0)).Children(func() {
				ui.Icon(historyIcon).Style(style.Width(14), style.Height(14)).Style(style.TextColor(style.Palette.Accent))
				ui.Text("我的记录").Style(style.FontSize(14), style.FontWeight(600))
				ui.Spacer()
				control("close", "", closeIcon, ghostButton, func() { a.historyOpen = false }).Label("关闭我的").Style(style.Width(28), style.Height(28)).Style(style.Padding(7))
			})
			ui.ScrollView().Key("history-scroll").TrackScroll(a.historyScroll).Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.Padding(16), style.Gap(12)).Children(func() {
					if a.historyLoading {
						ui.Text("正在读取记录…").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
					}
					if a.historyMessage != "" {
						ui.Text(a.historyMessage).Style(style.FontSize(12), style.TextColor(style.Palette.Danger), style.Width(style.Fill))
					}
					if !a.historyLoading && len(a.history) == 0 {
						ui.Column().Style(style.Width(style.Fill), style.Padding(48, 16), style.Align(style.Center), style.Gap(20)).Children(func() {
							ui.Box().Style(style.Width(80), style.Height(80)).Style(style.Radius(40), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.BorderStyle(style.Dashed), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
								ui.Icon(historyIcon).Style(style.Width(28), style.Height(28)).Style(style.TextColor(style.Palette.TextMuted.Alpha(.4)))
							})
							ui.Text("暂无保存记录").Style(style.FontSize(14), style.FontWeight(500), style.TextColor(style.Palette.TextMuted))
							ui.Text("考试成绩或错题本点击保存后，会在这里展开查看").Style(style.Width(style.Fill), style.MaxWidth(240), style.FontSize(12), style.TextAlign(style.Center), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.625))
						})
					}
					for _, isExam := range []bool{false, true} {
						count := 0
						for _, r := range a.history {
							if (r.Exam != nil) == isExam {
								count++
							}
						}
						if count == 0 {
							continue
						}
						heading := "保存的错题本"
						if isExam {
							heading = "考试记录"
						}
						ui.Text(heading).Style(style.FontSize(11), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.Padding(0, 4))
						for _, record := range a.history {
							if (record.Exam != nil) != isExam {
								continue
							}
							expanded := a.historyExpanded == record.Key
							border, bg := style.Palette.Border.Alpha(.6), style.Palette.Background
							if expanded {
								border = style.Palette.Accent.Alpha(.3)
								bg = style.Palette.Accent.Alpha(.02)
							}
							ui.Column().Key(record.Key).Style(style.Width(style.Fill), style.Radius(cornerRadius(80)), style.Overflow(style.Clip), style.BorderWidth(1), style.BorderColor(border), style.Background(bg)).Children(func() {
								ui.Row().Style(style.Width(style.Fill), style.Padding(16), style.Gap(6), style.Align(style.Center)).Children(func() {
									ui.ButtonBase().Key("expand").Label("展开记录："+record.Key).Style(style.Grow(1), style.MinWidth(0)).OnClick(afterViewChange(func() {
										if a.historyExpanded == record.Key {
											a.historyExpanded = ""
										} else {
											a.historyExpanded = record.Key
										}
									})).Children(func() {
										ui.Row().Style(style.Width(style.Fill), style.Gap(14), style.Align(style.Center)).Children(func() {
											if e := record.Exam; e != nil {
												smallScoreRing(e)
												ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(4)).Children(func() {
													ui.Text(e.Bank).Style(style.FontSize(14), style.FontWeight(500), style.SingleLine(true))
													ui.Textf("%s · %d分钟", e.Finished.Local().Format("2006-01-02 15:04"), e.Minutes).Style(style.FontSize(10), style.TextColor(style.Palette.TextMuted))
													if e.ImportantFailed {
														ui.Text("重要题触发归零 · 综合成绩 0").Style(style.FontSize(11), style.TextColor(style.Palette.Danger))
													}
													ui.Row().Style(style.Gap(8), style.Wrap(true), style.Margin(2, 0, 0, 0)).Children(func() {
														ui.Textf("%d/%d 正确", e.Correct, len(e.Questions)).Style(style.FontSize(10), style.FontWeight(500), style.TextColor(style.Palette.Success))
														if wrong := len(e.Questions) - e.Correct; wrong > 0 {
															ui.Textf("%d 错误", wrong).Style(style.FontSize(10), style.FontWeight(500), style.TextColor(style.Palette.Danger))
														}
													})
												})
											} else {
												ui.Box().Style(style.Width(48), style.Height(48)).Style(style.NoShrink(true), style.Background(style.Palette.Danger.Alpha(.04)), style.BorderWidth(1), style.BorderColor(style.Palette.Danger.Alpha(.25)), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
													ui.Column().Style(style.Align(style.Center), style.Gap(2)).Children(func() {
														ui.Text(fmt.Sprint(len(record.Mistakes))).Style(style.FontSize(14), style.FontWeight(700), style.TextColor(style.Palette.Danger))
														ui.Text("错题").Style(style.FontSize(9), style.TextColor(style.Palette.Danger))
													})
												})
												title := "错题本"
												if len(record.Mistakes) > 0 {
													title = record.Mistakes[0].Question.Bank + " · 错题本"
												}
												ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(4)).Children(func() {
													ui.Text(title).Style(style.FontSize(14), style.FontWeight(500), style.SingleLine(true))
													ui.Textf("%d 题", len(record.Mistakes)).Style(style.FontSize(10), style.TextColor(style.Palette.TextMuted))
													if record.Error != "" {
														ui.Text(record.Error).Style(style.FontSize(10), style.TextColor(style.Palette.Danger))
													}
												})
											}
											arrow := ui.Icon(rightIcon).Style(style.Width(12), style.Height(12)).Style(style.NoShrink(true), style.TextColor(style.Palette.TextMuted))
											if expanded {
												arrow.Style(style.Rotate(90))
											}
										})
									})
									control("delete", "", closeIcon, ghostButton, func() { a.historyDeleteKey = record.Key; a.historyDeleteOpen = true }).Label("删除记录："+record.Key).Style(style.Width(20), style.Height(20)).Style(style.Padding(4))
								})
								if expanded {
									ui.Column().Style(style.Width(style.Fill), style.Padding(16), style.Gap(10), style.BorderColor(style.Palette.Border.Alpha(.3)), style.BorderWidth(1, 0, 0, 0)).Children(func() {
										if e := record.Exam; e != nil {
											if e.Correct == len(e.Questions) {
												ui.Text("满分通过！").Style(style.FontSize(12), style.FontWeight(500), style.TextColor(style.Palette.Success))
											} else {
												a.examRetryHeader(e)
												for i, q := range e.Questions {
													if !e.Responses[i].Correct {
														reviewQuestion(q, e.Responses[i], e.Important[i], i+1)
													}
												}
											}
										} else {
											for i, item := range record.Mistakes {
												reviewQuestion(item.Question, item.Response, false, i+1)
											}
										}
									})
								}
							})
						}
					}
				})
			})
		})
	})

	nativeModal(&a.historyDeleteOpen, false, func() {
		ui.Text("删除记录").Style(style.FontSize(18), style.FontWeight(600))
		ui.Text("确定删除这条已保存的记录？").Style(style.FontSize(14))
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.End), style.Gap(8)).Children(func() {
			control("cancel", "取消", nil, outlineButton, func() { a.historyDeleteOpen = false })
			control("confirm", "确认删除", nil, primaryButton, a.deleteHistory)
		})
	}, style.Width(440))
}

// The celebration repaints for 1.2 seconds only; it schedules no idle frames.
func drawConfetti(start time.Time) {
	c := ui.Current()
	if elapsed := c.Now().Sub(start); elapsed < 0 || elapsed >= 1200*time.Millisecond {
		return
	}
	colors := []string{"#4a7dbf", "#5d9b6a", "#c2655a", "#e6b95c", "#8b72b5", "#e4946c", "#6ba8a8", "#db8f9b"}
	type particle struct {
		x, y, vx, vy, angle, size float32
		color                     style.Color
	}
	rng := rand.New(rand.NewSource(start.UnixNano()))
	ps := make([]particle, 120)
	for i := range ps {
		ps[i] = particle{rng.Float32(), rng.Float32()*.4 - 0.4, (rng.Float32() - .5) * 5, rng.Float32()*3 + 1, rng.Float32() * 360, rng.Float32()*4 + 3, style.Hex(colors[i%len(colors)])}
	}
	ui.Box().Key("confetti").Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0)).Draw(func(p *ui.Painter, r ui.Rect) {
		elapsed := p.Now().Sub(start)
		if elapsed < 0 || elapsed >= 1200*time.Millisecond {
			return
		}
		frames := float32(elapsed.Seconds() * 60)
		alpha := float32(1)
		progress := float32(elapsed) / float32(1200*time.Millisecond)
		if progress > .7 {
			alpha = (1 - progress) / .3
		}
		for _, v := range ps {
			x := r.X + v.x*r.W + v.vx*frames
			y := r.Y + v.y*r.H + v.vy*frames + .025*frames*frames
			p.Transform(ui.Rotation(v.angle+frames*3).Around(x, y), func() { p.Fill(ui.Rect{X: x, Y: y, W: v.size, H: v.size * .5}, v.color.Alpha(alpha), 0) })
		}
		p.AnimationFrame()
	})
}
