package desktop

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ispacewang/quesora-native/internal/domain"
)

func TestWrongLibraryRepracticeAcrossBanks(t *testing.T) {
	a := newApp()
	a.answers["m1"] = domain.Response{Choice: 1, Note: "检查函数的最小值"}
	a.answers["c1"] = domain.Response{Choice: 1}
	a.answers["m2"] = domain.Response{Correct: true}
	tt := ui.NewTester(a.view, 1450, 800)

	click(t, tt, "选择错题库")
	if len(a.visible()) != 2 || a.repeatPractice || tt.HasText("回答错误") {
		t.Fatal("the wrong library should start a fresh attempt across banks")
	}
	click(t, tt, "B. 0")
	click(t, tt, "提交答案")
	if !tt.HasText("回答正确！") || a.answers["m1"].Note == "" {
		t.Fatal("correcting a mistake should keep feedback visible and preserve its note")
	}
	click(t, tt, "下一题")
	if q, ok := a.current(); !ok || q.ID != "c1" || len(a.visible()) != 1 {
		t.Fatalf("removing the first corrected question skipped the next question: %+v", q)
	}
	click(t, tt, "B. 队列")
	click(t, tt, "提交答案")
	click(t, tt, "下一题")
	if !tt.HasText("全部错题已答对") || !a.answers["m2"].Correct {
		t.Fatal("clearing the queue should keep unrelated practice results")
	}
	click(t, tt, "返回原题库")
	if a.onlyWrong || a.bank != "数学基础" {
		t.Fatal("return did not restore the previous bank")
	}
}

func TestPracticeFilterCountsAndExtendedQuickShortcuts(t *testing.T) {
	a := newApp()
	a.questions[0].Options = []string{"甲", "乙", "丙", "丁", "戊", "己"}
	a.optionOrder = []int{2, 3, 4, 5, 1, 0}
	a.quick = true
	tt := ui.NewTester(a.view, 1450, 800)
	label := "题型数量：单选题"
	if _, ok := tt.Find(label); ok {
		t.Fatal("inactive type should show its count only when Shift is held")
	}
	tt.CodeDown(ui.Shift, ui.CodeShiftLeft)
	if _, ok := tt.Find(label); !ok {
		t.Fatal("holding Shift should show all type counts")
	}
	tt.CodeUp(0, ui.CodeShiftLeft)
	if _, ok := tt.Find(label); ok {
		t.Fatal("releasing Shift should hide inactive counts")
	}
	tt.KeyDown(ui.KeyE)
	if a.chosen != 1<<1 {
		t.Fatalf("E should select the fifth visible option: mask %b", a.chosen)
	}
}
