package desktop

import (
	"github.com/ispacewang/quesora-native/internal/domain"
	"testing"
	"time"
)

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
}
