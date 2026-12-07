// 侧栏开关及窄窗口互斥布局；磨砂悬浮按钮只在必要区域采样背景。

package desktop

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) panelToggle(left bool) {
	good, bad := a.counts()
	if !left {
		bad = a.wrongCountForCurrentBank()
	}
	width, _ := contextDimensions()
	leftVisible, rightVisible := a.visiblePanels(width)
	key, label, open := "toggle-wrong", "错题本", rightVisible
	if left {
		key, label, open = "toggle-stats", "统计", leftVisible
	}
	radius := cornerRadius(34)
	button := ui.ButtonBase().Key(key).Style(s.Height(34), s.Radius(radius), s.Padding(8, 12), s.BorderWidth(1), s.BorderColor(s.Palette.Border.Alpha(.6)), s.Background(s.Transparent), s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 4, Spread: 0, Color: s.RGBA(0, 0, 0, .08)})).OnClick(afterViewChange(func() {
		a.togglePanel(width, left)
	}))
	if left {
		button.Label("切换统计面板")
	} else {
		button.Label("切换错题面板")
	}
	if open {
		button.Style(s.BorderColor(s.Palette.Accent.Alpha(.4)))
	}
	button.Style(s.Hover(s.BorderColor(s.Palette.Accent.Alpha(.4))))
	tint := ui.NewSignal(s.Palette.Background.Alpha(.86))
	button.OnHover(func(over bool) {
		color := s.Palette.Background.Alpha(.86)
		if over {
			color = s.Palette.Surface.Alpha(.9)
		}
		tint.Set(color)
		button.Repaint()
	})
	button.Draw(func(p *ui.Painter, r ui.Rect) {
		surface := ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}
		p.Clip(surface, max(0, radius-1), func() { paintFrostedSurface(p, surface, tint.Peek()) })
	})
	button.Children(func() {
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			if left {
				symbol := rightIcon
				if open {
					symbol = leftIcon
				}
				icon(symbol, 12)
			}
			ui.Text(label).Style(s.FontSize(12), s.FontWeight(500))
			if left && good+bad > 0 {
				ui.Textf("%d/%d", good, good+bad).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
			}
			if !left {
				if bad > 0 {
					ui.Text(fmt.Sprint(bad)).Style(s.FontSize(10), s.TextColor(s.Palette.Danger))
				}
				symbol := leftIcon
				if open {
					symbol = rightIcon
				}
				icon(symbol, 12)
			}
		})
	})
}

// Preserve a usable question column when a window cannot fit all three panes.
func (a *app) visiblePanels(width float32) (left, right bool) {
	left, right = a.leftOpen, a.rightOpen
	if width < 1100 && left && right {
		left = false
	}
	return
}
func (a *app) togglePanel(width float32, left bool) {
	a.leftOpen, a.rightOpen = a.visiblePanels(width)
	if left {
		a.leftOpen = !a.leftOpen
		if width < 1100 && a.leftOpen {
			a.rightOpen = false
		}
	} else {
		a.rightOpen = !a.rightOpen
		if width < 1100 && a.rightOpen {
			a.leftOpen = false
		}
	}
	a.persistPreferences()
}
