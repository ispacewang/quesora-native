package desktop

import (
	"database/sql"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestExamDraftResumesWithOriginalAnswersAndDeadline(t *testing.T) {
	a, store, updates := mistakeNoteFixture(t)
	t.Cleanup(a.stopExamDraftTimer)
	a.examForm = examSettings{Bank: "数学基础", Minutes: 20, Counts: [5]float64{1, 1}}
	a.startExam()
	if a.exam == nil {
		t.Fatal(a.examMessage)
	}
	e := a.exam
	e.Marked[0] = true
	e.choose(e.Responses[0].OptionOrder[0])
	e.Current = 1
	a.persistExamDraft()
	drainMistakeJobs(t, a, updates)

	reopened := newApp()
	reopened.store, reopened.jobs, reopened.dispatch = a.store, a.jobs, a.dispatch
	if err := reopened.loadExamDraft(); err != nil || !reopened.examResumeOpen {
		t.Fatal("missing resume prompt", err)
	}
	tt := ui.NewTesterWith(reopened.view, 1200, 800, ui.TesterOptions{Now: time.Now()})
	click(t, tt, "继续考试")
	drainMistakeJobs(t, a, updates)
	got := reopened.exam
	if got == nil || got.ID != e.ID || got.Current != 1 || !got.Marked[0] ||
		!got.Deadline.Equal(e.Deadline) || !reflect.DeepEqual(got.Responses, e.Responses) {
		t.Fatal("saved progress changed on resume")
	}
	reopened.examExitOpen = true
	reopened.refreshView()
	tt.Frame()
	click(t, tt, "确认退出考试")
	drainMistakeJobs(t, a, updates)
	if reopened.exam != nil {
		t.Fatal("confirmed discard should exit the exam")
	}
	if _, err := store.ExamDraft(); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("discarded draft still exists: %v", err)
	}
}

func TestExpiredExamDraftOpensResultsAndSavesOnce(t *testing.T) {
	a, store, updates := mistakeNoteFixture(t)
	t.Cleanup(a.stopExamDraftTimer)
	e, err := newExamSession(a.questions, examSettings{Bank: "数学基础", Minutes: 1, Counts: [5]float64{1, 1}}, a.starred, time.Now().Add(-2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	e.Responses[0].Choice = e.Questions[0].Answer
	a.exam = e
	a.persistExamDraft()
	drainMistakeJobs(t, a, updates)

	reopened := newApp()
	reopened.store, reopened.jobs, reopened.dispatch = a.store, a.jobs, a.dispatch
	if err := reopened.loadExamDraft(); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTesterWith(reopened.view, 1200, 800, ui.TesterOptions{Now: time.Now()})
	click(t, tt, "查看结果")
	got := reopened.exam
	if got == nil || !got.Submitted || !got.TimedOut || got.Correct != 1 {
		t.Fatal("expired exam did not honor the original deadline")
	}
	click(t, tt, "保存成绩")
	drainMistakeJobs(t, a, updates)
	if !got.Saved {
		t.Fatal(reopened.examMessage)
	}
	if _, err := store.ExamDraft(); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("saved result retained a draft: %v", err)
	}
	history, err := store.History()
	if err != nil || len(history) != 1 {
		t.Fatal(history, err)
	}
}
