// 原生配色、按钮层级及标题栏材质回退；Mica 可用时顶栏不叠加不透明背景。

package desktop

import (
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func previewTheme(dark bool) *ui.Theme {
	t := ui.LightTheme()
	t.Background = mygostyle.Hex("#fafaf9")
	t.Surface = mygostyle.Hex("#f0f0ee")
	t.Text = mygostyle.Hex("#2c2c2e")
	t.TextMuted = mygostyle.Hex("#737379")
	t.Border = mygostyle.RGBA(0, 0, 0, .10)
	t.Accent = mygostyle.Hex("#4a7dbf")
	t.AccentText = mygostyle.Hex("#ffffff")
	t.Success = mygostyle.Hex("#5d9b6a")
	t.Danger = mygostyle.Hex("#c2655a")
	if dark {
		t = ui.DarkTheme()
		t.Background = mygostyle.Hex("#1c1c1e")
		t.Surface = mygostyle.Hex("#2c2c2e")
		t.Text = mygostyle.Hex("#e5e5ea")
		t.TextMuted = mygostyle.Hex("#a5a5ad")
		t.Border = mygostyle.RGBA(255, 255, 255, .10)
		t.Accent = mygostyle.Hex("#6b9fd4")
		t.AccentText = mygostyle.Hex("#1c1c1e")
		t.Success = mygostyle.Hex("#6fa87a")
		t.Danger = mygostyle.Hex("#d4786d")
	}
	t.SurfaceHover = t.Accent.Alpha(.05)
	t.SurfacePressed = t.Accent.Alpha(.10)
	t.Radius = 0
	t.FontSize = 14
	t.Font = "Noto Sans SC, Microsoft YaHei, Segoe UI"
	t.Spacing = 4
	return t
}
func caption(s string) {
	ui.Text(s).Style(mygostyle.FontSize(12), mygostyle.LineHeight(1.5), mygostyle.TextColor(mygostyle.Palette.TextMuted))
}
func line() {
	ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(1), mygostyle.NoShrink(true), mygostyle.Background(mygostyle.Palette.Border.Alpha(.5)))
}

type buttonStyle int

const (
	outlineButton buttonStyle = iota
	primaryButton
	ghostButton
)

func control(key, label string, s *ui.SVG, style buttonStyle, fn func()) ui.Element {
	b := ui.ButtonBase().Key(key).Label(label).Style(mygostyle.Height(28), mygostyle.Padding(0, 10), mygostyle.Radius(cornerRadius(28)), mygostyle.BorderWidth(1), mygostyle.BorderColor(mygostyle.Palette.Border.Alpha(.6)), mygostyle.Background(mygostyle.Palette.Background), mygostyle.TextColor(mygostyle.Palette.Text), mygostyle.FontSize(12), mygostyle.FontWeight(500)).OnClick(afterViewChange(fn))
	if style == primaryButton {
		b.Style(mygostyle.Background(mygostyle.Palette.Accent)).Style(mygostyle.TextColor(mygostyle.Palette.AccentText)).Style(mygostyle.BorderColor(mygostyle.Transparent))
	}
	if style == ghostButton {
		b.Style(mygostyle.Background(mygostyle.Transparent)).Style(mygostyle.BorderColor(mygostyle.Transparent)).Style(mygostyle.TextColor(mygostyle.Palette.TextMuted))
	}
	if style == primaryButton {
		b.Style(mygostyle.Hover(mygostyle.Opacity(.9)))
	} else {
		b.Style(mygostyle.Hover(mygostyle.Background(mygostyle.Palette.Surface)))
	}
	b.Children(func() {
		ui.Row().Style(mygostyle.Gap(6), mygostyle.Align(mygostyle.Center)).Children(func() {
			if s != nil {
				icon(s, 14)
			}
			if label != "" {
				ui.Text(label).Style(mygostyle.FontSize(12), mygostyle.FontWeight(500), mygostyle.SingleLine(true))
			}
		})
	})
	return b
}
func action(key, label string, active bool, fn func()) ui.Element {
	style := outlineButton
	if active {
		style = primaryButton
	}
	return control(key, label, nil, style, fn)
}

// Let Windows draw the material directly; an opaque tint would hide its blur.
func chromeBackground() mygostyle.Color {
	c := ui.Current()
	if c.Vibrancy().Peek() {
		return mygostyle.Transparent
	}
	return mygostyle.Palette.Background
}
