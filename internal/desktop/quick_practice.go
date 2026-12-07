// 速刷反馈在窗口帧内计时。下一次导航或打开弹窗即取消自动跳转。
package desktop

import (
	"time"

	"github.com/egoist/mygo/ui"
)

const quickFeedbackDuration = 600 * time.Millisecond
const quickModeHint = "用 A–Z 选择对应选项，空格提交或进入下一题；默认在判题后自动继续，可在设置中选择答错时停留。"

func (a *app) stopQuickAdvance() {
	a.quickFeedbackPending = false
	a.quickAdvanceAt = time.Time{}
}

// Start the timer on the first frame that shows the result, including after a slow AI response.
func (a *app) updateQuickAdvance(blocked bool) {
	c := ui.Current()
	if !a.quickFeedbackPending {
		return
	}
	if blocked || !a.quick {
		a.stopQuickAdvance()
		return
	}
	now := c.Now()
	if a.quickAdvanceAt.IsZero() {
		a.quickAdvanceAt = now.Add(quickFeedbackDuration)
	}
	if remaining := a.quickAdvanceAt.Sub(now); remaining > 0 {
		ui.OnCleanup(c.After(remaining, a.refreshView))
		return
	}
	a.nextQuestion()
}

func (a *app) quickSpace() {
	if q, ok := a.current(); ok {
		if _, done := a.currentResponse(q); done {
			a.nextQuestion()
			return
		}
	}
	a.submit()
}
