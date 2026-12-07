// 原生组卷表单与数字编辑状态。临时输入文本独立于有效数值，非法值在开始/导出前提示。

package desktop

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ispacewang/quesora-native/internal/domain"
)

func (a *app) examSetupDialog() {
	_, h := contextDimensions()
	nativeModal(&a.examSetupOpen, false, func() {
		status := ui.NewSignal(a.examSetupStatus())
		initial := a.examMessage
		message := ui.NewSignal(initial)
		updateStatus := func() {
			a.examFormEdited()
			message.Set(a.examMessage)
			status.Set(a.examSetupStatus())
		}
		statusMessage := func() string {
			if problem := status.Get().Problem; problem != "" {
				return problem
			}
			return message.Get()
		}
		formHeight := max(float32(120), h-244)
		ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.Padding(0, 24, 0, 0)).Children(func() {
				ui.Text("新建考试").Style(s.FontSize(18), s.FontWeight(600))
				ui.Text("选择题库，设置题量与作答时间。").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			ui.ScrollView().Key("exam-setup-fields").Style(s.Width(s.Fill), s.MaxHeight(func() float32 {
				if statusMessage() != "" {
					return max(120, formHeight-40)
				}
				return formHeight
			}), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(20)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.Text("题库").Style(s.FontSize(13), s.FontWeight(500))
						a.examBankSelect()
						if len(a.bankNames()) == 0 {
							ui.Text("暂无题库，请先上传题库。").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						}
					})
					ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
							ui.Text("各题型数量").Style(s.FontSize(13), s.FontWeight(500))
							ui.Spacer()
							ui.Text(func() string { return fmt.Sprintf("实际抽取 %d 题", status.Get().Actual) }).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						})
						// Grid keeps the last two fields the same width as the first three.
						ui.Box().Key("exam-count-grid").Style(s.Width(s.Fill), s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(12)).Children(func() {
							for i, kind := range domain.QuestionKinds() {
								ui.Column().Key(kind).Style(s.MinWidth(0), s.Gap(6)).Children(func() {
									available := status.Peek().Available[i]
									ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center)).Children(func() {
										ui.Text(kind).Style(s.FontSize(11), s.FontWeight(500))
										ui.Spacer()
										ui.Textf("共%d", available).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
									})
									examNumberField("考试"+kind+"数量", &a.examForm.Counts[i], 0, 100, "题", updateStatus)
								})
							}
						})
						ui.DynamicOn(status.Get, func(current examFormStatus) {
							if current.Shortage {
								ui.Textf("按当前题库可抽取 %d 题，题量不足的题型将全部抽取。", current.Actual).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill), s.LineHeight(1.5))
							}
						})
					})
					ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.Text("时长（分钟）").Style(s.FontSize(13), s.FontWeight(500))
						examNumberField("考试时长", &a.examForm.Minutes, 1, 180, "分钟", updateStatus)
						ui.Text("若试卷含重要题，答错或未答将使综合成绩归零。").Style(s.Width(s.Fill), s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						ui.Text("可设置 1–180 分钟").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
					})
				})
			})
			ui.DynamicOn(statusMessage, func(message string) {
				if message != "" {
					color := s.Palette.Danger
					if a.paperBusy {
						color = s.Palette.TextMuted
					}
					ui.Text(message).Style(s.Width(s.Fill), s.FontSize(12), s.LineHeight(1.5), s.TextColor(color))
				}
			})
			ui.Row().Key("exam-setup-actions").Style(s.Width(s.Fill), s.Padding(16, 0, 0, 0), s.BorderColor(s.Palette.Border.Alpha(.6)), s.Align(s.Center), s.Gap(8), s.BorderWidth(1, 0, 0, 0)).Children(func() {
				ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
					examExportButton("paper", "试卷", downloadIcon, func() { a.exportExamPDF(false) }).Disabled(func() bool { return a.paperBusy || !status.Get().Valid })
					examExportButton("answers", "答案", checkIcon, func() { a.exportExamPDF(true) }).Disabled(func() bool { return a.paperBusy || !status.Get().Valid })
					ui.Text("Beta").Style(s.FontSize(9), s.FontWeight(600), s.Padding(1, 4), s.Background(s.Palette.TextMuted.Alpha(.08)), s.TextColor(s.Palette.TextMuted))
				})
				ui.Spacer()
				control("cancel", "取消", nil, outlineButton, func() { a.examSetupOpen = false }).Style(s.Height(36), s.MinWidth(64), s.Padding(0, 14), s.Align(s.Center), s.Justify(s.Center))
				ui.DynamicOn(status.Get, func(current examFormStatus) {
					control("start", fmt.Sprintf("开始考试 · %d 题", current.Actual), nil, primaryButton, a.startExam).Label("开始考试").Style(s.Height(36), s.MinWidth(92), s.Padding(0, 16), s.Align(s.Center), s.Justify(s.Center)).Disabled(a.paperBusy || !current.Valid)
				})
			})
		})
		dialogClose("setup-close", &a.examSetupOpen)
	}, s.Width(440), s.Gap(0))
}
func (a *app) examBankSelect() {
	selected := ui.NewSignal(a.examForm.Bank)
	ui.Watch(selected.Get, func(value, _ string) {
		if value != a.examForm.Bank {
			a.examForm.Bank = value
			a.examFormEdited()
			a.refreshView()
		}
	})
	sel := ui.SelectBase(selected)
	trigger := sel.Trigger.Key("exam-bank").Label("考试题库").Style(s.Width(s.Fill)).Style(s.MinWidth(0)).Style(s.Height(38)).Style(s.Padding(0, 12)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Background(s.Palette.Background)).Style(s.Radius(cornerRadius(38)))
	trigger.Style(s.Hover(s.BorderColor(s.Palette.TextMuted.Alpha(.5))), s.Focused(s.BorderColor(s.Palette.Accent)))
	trigger.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
			name := a.examForm.Bank
			fg := s.Palette.Text
			if name == "" {
				name = "请选择题库"
				fg = s.Palette.TextMuted
			}
			ui.Text(name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontSize(13), s.TextColor(fg))
			ui.Icon(rightIcon).Style(s.Rotate(90)).Style(s.Width(12), s.Height(12)).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
		})
	})
	sel.Popup(func(panel ui.Element) {
		panel.Style(s.Padding(4)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Radius(cornerRadius(80))).Style(s.Overflow(s.Clip)).Style(s.Background(s.Palette.Background)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: 0, Color: s.RGBA(0, 0, 0, .12)}))
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(200)).Children(func() {
			for _, bank := range a.bankNames() {
				item := sel.Item(bank).Label("选择考试题库：" + bank).Style(s.Width(s.Fill)).Style(s.Padding(8, 10))
				item.Style(s.Focused(s.Background(s.Palette.Surface)))
				item.Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Text(bank).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontSize(13))
						if bank == a.examForm.Bank {
							ui.Icon(checkIcon).Style(s.Width(13), s.Height(13)).Style(s.NoShrink(true), s.TextColor(s.Palette.Accent))
						}
					})
				})
			}
		})
	})
}
func examExportButton(key, label string, symbol *ui.SVG, fn func()) ui.Element {
	b := ui.ButtonBase().Key(key).Label(label).Style(s.Height(28), s.Padding(0, 6), s.TextColor(s.Palette.TextMuted)).OnClick(afterViewChange(fn))
	b.Style(s.Hover(s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text)))
	b.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() { ui.Icon(symbol).Style(s.Width(12), s.Height(12)); ui.Text(label).Style(s.FontSize(11)) })
	})
	return b
}

func examInteger(text string, lo, hi float64) float64 {
	v, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || float64(v) < lo || float64(v) > hi {
		return math.NaN()
	}
	return float64(v)
}

// Keep partially edited text in the field, while form validation uses the parsed value.
func examNumberField(label string, value *float64, lo, hi float64, suffix string, onEdit func()) {
	initial := ""
	if !math.IsNaN(*value) {
		initial = strconv.FormatFloat(*value, 'f', 0, 64)
	}
	edited := ui.NewSignal(initial)
	validNumber := func() bool { return !math.IsNaN(examInteger(edited.Get(), lo, hi)) }
	update := func(number float64) {
		*value = number
		if onEdit != nil {
			onEdit()
		}
	}
	row := ui.Row().Label(label+"输入框").Style(s.Width(s.Fill), s.MinWidth(0), s.Height(36), s.Radius(cornerRadius(36)), s.Padding(0, 10), s.Gap(8), s.Align(s.Center), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background), s.Hover(s.BorderColor(s.Palette.TextMuted.Alpha(.5))), s.FocusWithin(s.BorderColor(s.Palette.Accent)), s.When(func() bool { return !validNumber() }, s.BorderColor(s.Palette.Danger)))
	row.Children(func() {
		numeric := *value
		if math.IsNaN(numeric) {
			numeric = lo
		}
		adjust := func(delta float64) {
			current := *value
			if math.IsNaN(current) {
				current = lo
			}
			number := max(lo, min(hi, current+delta))
			edited.Set(strconv.FormatFloat(number, 'f', 0, 64))
			update(number)
		}
		ui.TextInputBase(edited).Key("input").Label(label).
			Style(s.Grow(1), s.MinWidth(0), s.Height(34), s.Padding(0), s.FontSize(13)).
			Range(lo, hi, numeric).Step(1).
			OnChange(func() { update(examInteger(edited.Peek(), lo, hi)) }).
			OnShortcut(0, ui.KeyUp, func() { adjust(1) }).
			OnShortcut(0, ui.KeyDown, func() { adjust(-1) })
		ui.Text(suffix).Style(s.FontSize(11), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
	})
}
