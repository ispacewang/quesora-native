package desktop

import (
	"github.com/egoist/mygo/ui"
	"github.com/ispacewang/quesora-native/internal/domain"
	"testing"
	"time"
)

func TestSearchFromToolbarAndRetainStoredHistory(t *testing.T) {
	a, store, updates := mistakeNoteFixture(t)
	q := a.questions[1]
	q.Meta = map[string]any{"试题编号": "EX-207"}
	a.questions[1] = q
	a.recordPracticeAnswer(q, domain.Response{Choice: 1})
	a.recordPracticeAnswer(q, domain.Response{Choice: 1})
	drainMistakeJobs(t, a, updates)
	saved, _, err := store.LoadPractice()
	if err != nil || len(saved[q.ID].Attempts) != 2 {
		t.Fatal("missing persisted attempts", err)
	}
	tt := ui.NewTester(a.view, 800, 500)
	click(t, tt, "选题练习")
	click(t, tt, "搜索题目")
	tt.Type("ex-207")
	click(t, tt, "定位题目："+q.ID)
	got, ok := a.current()
	if !ok || got.ID != q.ID || len(a.visible()) != 1 {
		t.Fatal("wrong search destination", got.ID)
	}
	click(t, tt, "返回全部题目")
	if len(a.visible()) != 2 {
		t.Fatal("could not exit search")
	}
}
func TestStudySelectionAndRecordedAttempts(t *testing.T) {
	a := newApp()
	q := a.questions[0]
	q.Meta = map[string]any{"一级纲要": "代数", "二级纲要": "函数", "试题编号": "032"}
	a.questions[0] = q
	a.answers[q.ID] = domain.Response{Note: "配方"}
	a.recordPracticeAnswer(q, domain.Response{Correct: false})
	a.recordPracticeAnswer(q, domain.Response{Correct: true})
	r := a.answers[q.ID]
	wrong, streak, last := r.PracticeSummary()
	if wrong != 2 || streak != 1 || last == 0 || last > time.Now().Unix() {
		t.Fatal(wrong, streak, last)
	}
	for _, needle := range []string{"032", "配方"} {
		f := studyFilter{Chapter: "代数", Topic: "函数", Query: needle, Repeated: true}
		if !f.matches(q, r) || f.matches(a.questions[1], r) {
			t.Fatal("wrong match", needle)
		}
		a.applyStudyFilter(f, q.ID)
		if len(a.visible()) != 1 || !a.isReattempting() {
			t.Fatal("scope not applied")
		}
	}
	a.clearStudyScope()
	a.restartCycle()
	if len(a.answers[q.ID].Attempts) != 3 {
		t.Fatal("restart discarded history")
	}
	if _, done := a.currentResponse(q); done {
		t.Fatal("old answer shown on fresh cycle")
	}
}
