package desktop

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/ispacewang/quesora-native/internal/domain"
)

func TestExamRetryKeepsHistoryAndOriginalOrder(t *testing.T) {
	a := newApp()
	source := &examSession{Submitted: true, Saved: true, Bank: "已删除的历史题库", Correct: 1, ImportantFailed: true,
		Questions: []domain.Question{{Kind: "单选题", Prompt: "已答对"}, {Kind: "单选题", Prompt: "选择第二个原始选项", Options: []string{"甲", "乙"}, Answer: 2}, {Kind: "填空题", Prompt: "填写数字", TextAnswer: "4"}},
		Responses: []domain.Response{{Correct: true}, {Choice: 1, OptionOrder: []int{1, 0}}, {Text: "3"}}, Important: []bool{false, true, false}, Marked: make([]bool, 3)}
	original, _ := json.Marshal(source)
	a.exam = source
	tt := ui.NewTesterWith(a.view, 1200, 1000, ui.TesterOptions{Now: time.Now()})
	if !tt.HasText("实际正确率 33%") || !tt.HasText("第 2 题为重要题") {
		t.Fatal("missing actual accuracy or failing question")
	}
	click(t, tt, "重练这 2 题")
	if a.retry == nil || !a.retryOpen || a.retry.paper.answered(0) || a.retry.paper.Responses[0].OptionOrder[0] != 1 {
		t.Fatal("retry starts with original order and blank answer")
	}
	click(t, tt, "考试选项A. 乙")
	click(t, tt, "提交重练答案")
	if !a.retry.graded || !tt.HasText("已改正") {
		t.Fatal("first answer failed")
	}
	click(t, tt, "下一道错题")
	click(t, tt, "考试填写答案")
	tt.Type("3")
	click(t, tt, "提交重练答案")
	click(t, tt, "查看重练结果")
	if !tt.HasText("本次已改正 1/2 题") {
		t.Fatal("retry summary")
	}
	click(t, tt, "完成重练")
	after, _ := json.Marshal(source)
	if string(after) != string(original) || len(a.answers) != 0 {
		t.Fatal("retry modified source paper or practice")
	}
	a.exam = nil
	a.historyOpen = true
	a.history = []historyRecord{{Key: "exam:example", Exam: source}}
	a.historyExpanded = "exam:example"
	a.refreshView()
	tt.Frame()
	if !tt.HasText("1/3 正确") {
		t.Fatal("history used penalty score as correct count")
	}
	click(t, tt, "重练这 2 题")
	if a.retry.paper.answered(0) {
		t.Fatal("history retry leaked old answers")
	}
}

func TestQuickPauseOnWrongPreference(t *testing.T) {
	a := newApp()
	a.quick = true
	a.quickPauseWrong = true
	q, _ := a.current()
	a.recordPracticeAnswer(q, domain.Response{})
	if a.quickFeedbackPending {
		t.Fatal("wrong answer advanced")
	}
	a.recordPracticeAnswer(q, domain.Response{Correct: true})
	if !a.quickFeedbackPending {
		t.Fatal("correct answer did not advance")
	}
	encoded, _ := json.Marshal(a.preferences())
	p, err := decodeLearningPreferences(string(encoded))
	if err != nil || !p.QuickPauseWrong {
		t.Fatal("missing preference", err)
	}
	old, err := decodeLearningPreferences(`{"Version":2,"Appearance":"system","Quick":true}`)
	if err != nil || old.QuickPauseWrong {
		t.Fatal("legacy quick mode changed")
	}
}
