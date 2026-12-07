package desktop

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ispacewang/quesora-native/internal/domain"
)

func TestWrongLibraryClearRequiresConfirmationAndKeepsPractice(t *testing.T) {
	a, store, updates := mistakeNoteFixture(t)
	q := a.questions[0]
	r := a.answers[q.ID]
	r.Note = "保留这个备注"
	a.answers[q.ID] = r
	if err := store.SaveMistakeNote(q.ID, r.Note); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(a.view, 1450, 800)
	click(t, tt, "选择错题库")
	click(t, tt, "删除错题库")
	click(t, tt, "取消清空错题")
	if a.wrongPracticeCount() != 1 {
		t.Fatal("cancel should leave the wrong library untouched")
	}

	click(t, tt, "删除错题库")
	click(t, tt, "确认清空错题")
	drainMistakeJobs(t, a, updates)
	tt.Frame()
	if a.wrongPracticeCount() != 0 || a.onlyWrong {
		t.Fatal("cleared entries must disappear and return to the previous bank")
	}
	if _, wrong := a.counts(); wrong != 1 {
		t.Fatalf("clearing the wrong library changed the practice statistics: %d", wrong)
	}
	saved, _, err := store.LoadPractice()
	if err != nil || !saved[q.ID].WrongDismissed || saved[q.ID].Note != r.Note {
		t.Fatal("the persisted response and note must survive", saved, err)
	}
	a.recordPracticeAnswer(q, domain.Response{Choice: 1})
	drainMistakeJobs(t, a, updates)
	if a.wrongPracticeCount() != 1 || a.answers[q.ID].Note != r.Note {
		t.Fatal("a later wrong answer must enter the wrong library again")
	}
}

func TestBankDeleteHoverChangesOnlyTheDeleteTarget(t *testing.T) {
	a, _, _ := mistakeNoteFixture(t)
	tt := ui.NewTester(a.view, 1450, 800)
	target, ok := tt.Find("删除题库：数学基础")
	if !ok {
		t.Fatal("bank delete target not available")
	}
	x, y := int(target.X+target.W/2), int(target.Y+4)
	tt.MoveTo(ui.Point{X: target.X + target.W/2, Y: target.Y + target.H/2})
	r, g, b, _ := tt.Image().At(x, y).RGBA()
	if r>>8 != 0xa4 || g>>8 != 0x47 || b>>8 != 0x40 {
		t.Fatalf("delete hover is not the expected red: #%02x%02x%02x", r>>8, g>>8, b>>8)
	}
	tt.MoveTo(ui.Point{X: 0, Y: 0})
	r, g, b, _ = tt.Image().At(x, y).RGBA()
	if r>>8 == 0xa4 && g>>8 == 0x47 && b>>8 == 0x40 {
		t.Fatal("delete background stayed red after leaving the target")
	}
}
