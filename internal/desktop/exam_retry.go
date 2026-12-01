package desktop

import (
	"fmt"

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

func (a *app) examRetryHeader(c *ui.Context, e *examSession) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, "错题回顾").FontSize(15).FontWeight(600)
		ui.Spacer(c)
		control(c, "retry-paper", fmt.Sprintf("重练这 %d 题", len(e.Questions)-e.Correct), nil, outlineButton, func() {
			a.retry = newExamRetry(e)
			a.retryOpen = true
		}).Disabled(a.exam != nil && !a.exam.Submitted)
	})
}

func (a *app) examRetryDialog(c *ui.Context) {
	if !a.retryOpen {
		a.retry = nil
		return
	}
	s := a.retry
	_, h := c.Size()
	nativeModal(c.Key("exam-retry"), &a.retryOpen, func() {
		e := &s.paper
		ui.Text(c, "本场错题重练").FontSize(18).FontWeight(600)
		if e.Current >= len(e.Questions) {
			ui.Text(c, fmt.Sprintf("本次已改正 %d/%d 题", s.corrected, len(e.Questions))).FontSize(16)
			control(c, "done", "完成重练", nil, primaryButton, func() { a.retryOpen = false }).AlignSelf(ui.End)
			return
		}
		q := e.Questions[e.Current]
		ui.Text(c, fmt.Sprintf("%d/%d · 原卷第 %d 题 · %s", e.Current+1, len(e.Questions), s.numbers[e.Current], q.Kind)).FontSize(12)
		ui.Scroll(c.Key(fmt.Sprintf("retry-body-%d-%t", e.Current, s.graded))).FillWidth().MaxHeight(max(100, h-250)).Children(func() {
			ui.Column(c).FillWidth().Gap(12).Children(func() {
				if s.graded {
					verdict := "还需巩固"
					if e.Responses[e.Current].Correct {
						verdict = "已改正"
					}
					ui.Text(c, verdict).FontSize(15).FontWeight(600)
					reviewQuestion(c, q, e.Responses[e.Current], false, s.numbers[e.Current])
				} else {
					mathText(c, q.Prompt, 16, c.Theme().Text).FillWidth().FontWeight(600)
					questionDiagram(c, q, false)
					examAnswerEditor(c, e, func() {})
				}
			})
		})
		ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Children(func() {
			control(c, "back", "返回记录", nil, outlineButton, func() { a.retryOpen = false })
			if s.graded {
				label := "下一道错题"
				if e.Current+1 == len(e.Questions) {
					label = "查看重练结果"
				}
				control(c, "next", label, nil, primaryButton, func() { e.Current++; e.preview = false; s.graded = false })
			} else {
				control(c, "grade", "提交重练答案", nil, primaryButton, s.grade).Disabled(!e.answered(e.Current))
			}
		})
	}).Width(680)
}
