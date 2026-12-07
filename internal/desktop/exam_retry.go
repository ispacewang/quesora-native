package desktop

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ispacewang/quesora-native/internal/domain"
)

// Each retry owns fresh responses. The source may be a historic paper whose bank was deleted.
type examRetry struct {
	paper     examSession
	numbers   []int
	graded    bool
	corrected int
}

func newExamRetry(source *examSession) *examRetry {
	s := &examRetry{}
	for i, q := range source.Questions {
		if source.Responses[i].Correct {
			continue
		}
		s.paper.Questions = append(s.paper.Questions, q)
		s.paper.Responses = append(s.paper.Responses, domain.Response{OptionOrder: append([]int(nil), source.Responses[i].OptionOrder...)})
		s.numbers = append(s.numbers, i+1)
	}
	return s
}

func (s *examRetry) grade() {
	e := &s.paper
	if s.graded || e.Current >= len(e.Questions) || !e.answered(e.Current) {
		return
	}
	r := &e.Responses[e.Current]
	r.Correct = domain.JudgeQuestion(e.Questions[e.Current], *r)
	if r.Correct {
		s.corrected++
	}
	s.graded = true
}

func (a *app) examRetryHeader(e *examSession) {
	ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8)).Children(func() {
		ui.Text("错题回顾").Style(style.FontSize(15), style.FontWeight(600))
		ui.Spacer()
		control("retry-paper", fmt.Sprintf("重练这 %d 题", len(e.Questions)-e.Correct), nil, outlineButton, func() {
			a.retry = newExamRetry(e)
			a.retryOpen = true
		}).Disabled(a.exam != nil && !a.exam.Submitted)
	})
}

func (a *app) examRetryDialog() {
	if !a.retryOpen {
		a.retry = nil
		return
	}
	s := a.retry
	_, h := contextDimensions()
	nativeModal(&a.retryOpen, false, func() {
		e := &s.paper
		ui.Text("本场错题重练").Style(style.FontSize(18), style.FontWeight(600))
		if e.Current >= len(e.Questions) {
			ui.Textf("本次已改正 %d/%d 题", s.corrected, len(e.Questions)).Style(style.FontSize(16))
			control("done", "完成重练", nil, primaryButton, func() { a.retryOpen = false }).Style(style.AlignSelf(style.End))
			return
		}
		q := e.Questions[e.Current]
		answered := ui.NewSignal(e.answered(e.Current))
		ui.Textf("%d/%d · 原卷第 %d 题 · %s", e.Current+1, len(e.Questions), s.numbers[e.Current], q.Kind).Style(style.FontSize(12))
		ui.ScrollView().Key(fmt.Sprintf("retry-body-%d-%t", e.Current, s.graded)).Style(style.Width(style.Fill), style.MaxHeight(max(100, h-250))).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
				if s.graded {
					verdict := "还需巩固"
					if e.Responses[e.Current].Correct {
						verdict = "已改正"
					}
					ui.Text(verdict).Style(style.FontSize(15), style.FontWeight(600))
					reviewQuestion(q, e.Responses[e.Current], false, s.numbers[e.Current])
				} else {
					mathText(q.Prompt, 16, style.Palette.Text).Style(style.Width(style.Fill), style.FontWeight(600))
					questionDiagram(q, false)
					examAnswerEditor(e, func() { answered.Set(e.answered(e.Current)) })
				}
			})
		})
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.End), style.Gap(8)).Children(func() {
			control("back", "返回记录", nil, outlineButton, func() { a.retryOpen = false })
			if s.graded {
				label := "下一道错题"
				if e.Current+1 == len(e.Questions) {
					label = "查看重练结果"
				}
				control("next", label, nil, primaryButton, func() { e.Current++; e.preview = false; s.graded = false })
			} else {
				control("grade", "提交重练答案", nil, primaryButton, s.grade).Disabled(func() bool { return !answered.Get() })
			}
		})
	}, style.Width(680))
}
