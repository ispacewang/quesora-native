// 界面边角偏好。按组件短边/标称高度计算半径，并封顶，避免大卡片变成胶囊。
package desktop

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const defaultRounded = true

func scaledCornerRadius(rounded bool, extent float32) float32 {
	if !rounded {
		return 0
	}
	return min(16, max(0, extent/5))
}
func cornerRadius(extent float32) float32 {
	c := ui.Current()
	base := c.Theme().Radius
	return min(base*2, max(0, extent*base/40))
}
func (a *app) setRounded(rounded bool) { a.rounded = rounded; a.persistPreferences() }
func (a *app) cornerSettings() {
	ui.Column().Key("corner-style").Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Text("界面边角").Style(s.FontSize(13), s.FontWeight(500))
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			for _, v := range []struct {
				Name    string
				Rounded bool
			}{{"直角", false}, {"圆角", true}} {
				style := outlineButton
				if a.rounded == v.Rounded {
					style = primaryButton
				}
				control(v.Name, v.Name, nil, style, func() { a.setRounded(v.Rounded) }).Label("边角："+v.Name).Style(s.Grow(1), s.Basis(0))
			}
		})
		ui.Text("圆角随组件尺寸调整：小标签更小，按钮与输入框适中，卡片和弹窗更大。").Style(s.Width(s.Fill), s.FontSize(11), s.LineHeight(1.5), s.TextColor(s.Palette.TextMuted))
	})
}
