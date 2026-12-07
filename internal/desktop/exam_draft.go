// 未完成考试按原试卷保存，在恢复时继续使用原截止时间。
package desktop

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ispacewang/quesora-native/internal/domain"
)

type examDraft struct {
	Version int
	Exam    *examSession
}

func (a *app) loadExamDraft() error {
	raw, err := a.store.ExamDraft()
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var draft examDraft
	if err := json.Unmarshal([]byte(raw), &draft); err != nil {
		return err
	}
	e := draft.Exam
	if draft.Version != 1 || e == nil || e.ID == "" || e.Bank == "" || e.Saved ||
		e.Started.IsZero() || e.Minutes < 1 || e.Minutes > 180 || e.Deadline.Sub(e.Started) != time.Duration(e.Minutes)*time.Minute ||
		e.Current < 0 || e.Current >= len(e.Questions) || len(e.Questions) != len(e.Responses) ||
		len(e.Questions) != len(e.Important) || len(e.Questions) != len(e.Marked) {
		return fmt.Errorf("考试进度格式不受支持")
	}
	for _, q := range e.Questions {
		if q.Bank != e.Bank || domain.CanonicalKind(q.Kind) != q.Kind || strings.TrimSpace(q.Prompt) == "" || len(q.Options) > 26 {
			return fmt.Errorf("考试进度中的题目无效")
		}
	}
	a.pendingExam = e
	a.examResumeOpen = true
	return nil
}

// scheduleExamDraft 合并连续输入的保存请求；退出窗口时会立即提交最新快照。
func (a *app) scheduleExamDraft() {
	if a.store == nil || a.jobs == nil || a.dispatch == nil {
		return
	}
	a.stopExamDraftTimer()
	generation := a.examDraftGeneration
	a.examDraftTimer = time.AfterFunc(350*time.Millisecond, func() {
		a.publish(func() {
			if generation == a.examDraftGeneration {
				a.persistExamDraft()
			}
		})
	})
}

func (a *app) stopExamDraftTimer() {
	a.examDraftGeneration++
	if a.examDraftTimer != nil {
		a.examDraftTimer.Stop()
		a.examDraftTimer = nil
	}
}

func (a *app) persistExamDraft() {
	a.stopExamDraftTimer()
	e := a.exam
	if e == nil || e.Saved || a.examSaving || a.examDiscarding || a.store == nil || a.jobs == nil {
		return
	}
	raw, err := json.Marshal(examDraft{Version: 1, Exam: e})
	if err != nil {
		a.examMessage = "考试进度保存失败：" + err.Error()
		return
	}
	store, id := a.store, e.ID
	a.enqueue(func() {
		if err := store.SaveExamDraft(id, string(raw)); err != nil {
			a.publish(func() { a.libraryStatus = "考试进度保存失败：" + err.Error() })
		}
	})
}

func (a *app) resumeExam() {
	if a.pendingExam == nil || a.examDiscarding {
		return
	}
	a.exam, a.pendingExam = a.pendingExam, nil
	a.examResumeOpen = false
	a.exam.tick(time.Now())
	a.persistExamDraft()
}

func (a *app) discardExam(e *examSession) {
	if e == nil || a.examDiscarding || a.examSaving {
		return
	}
	a.stopExamDraftTimer()
	finish := func(err error) {
		a.examDiscarding = false
		if err != nil {
			a.libraryStatus = "放弃考试失败：" + err.Error()
			return
		}
		if a.exam == e {
			a.exam = nil
		}
		if a.pendingExam == e {
			a.pendingExam = nil
		}
		a.examExitOpen, a.examSubmitOpen, a.examResumeOpen = false, false, false
		a.examMessage = ""
	}
	if a.store == nil {
		finish(nil)
		return
	}
	store, id := a.store, e.ID
	a.examDiscarding = true
	if !a.enqueue(func() {
		err := store.DeleteExamDraft(id)
		a.publish(func() { finish(err) })
	}) {
		finish(fmt.Errorf("后台任务繁忙，请稍后重试"))
	}
}

func (a *app) examResumeDialog() {
	c := ui.Current()
	if a.pendingExam == nil {
		return
	}
	e := a.pendingExam
	nativeModal(&a.examResumeOpen, false, func() {
		title, action := "继续上次考试？", "继续考试"
		message := fmt.Sprintf("「%s」已作答 %d / %d 题。截止时间为 %s，关闭程序期间仍计时。", e.Bank, e.completed(), len(e.Questions), e.Deadline.Local().Format("01-02 15:04"))
		if e.Submitted || !time.Now().Before(e.Deadline) {
			title, action = "查看上次考试结果", "查看结果"
			message = fmt.Sprintf("「%s」的作答已保留。考试已结束，可查看结果并保存成绩。", e.Bank)
		} else {
			ui.OnCleanup(c.After(time.Second, a.refreshView))
		}
		ui.Text(title).Style(s.FontSize(18), s.FontWeight(600))
		ui.Text(message).Style(s.Width(s.Fill), s.FontSize(14), s.LineHeight(1.55), s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			control("later", "稍后", nil, ghostButton, func() { a.examResumeOpen = false }).Disabled(a.examDiscarding)
			control("discard", "放弃考试", nil, outlineButton, func() {
				a.examExitOpen = true
			}).Style(s.TextColor(s.Palette.Danger)).Disabled(a.examDiscarding)
			control("resume", action, nil, primaryButton, a.resumeExam).Disabled(a.examDiscarding)
		})
	}, s.Width(500))
}
