// Shares render a dedicated question-only view. The preview and downloaded PNG
// use the same immutable pixels, with no dependency on the window's state.
package desktop

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ispacewang/quesora-native/internal/domain"
)

const shareDirectoryKey = "share-download-directory"

type shareState struct {
	open, preparing, saving, picking                                 bool
	generation                                                       uint64
	directory, defaultDirectory, message, settingsMessage, savedPath string
	bitmap                                                           *ui.Bitmap
	pixels                                                           image.Image
	pick                                                             func(string) (string, error)
}

func (s *shareState) destination() string {
	if s.directory != "" {
		return s.directory
	}
	return s.defaultDirectory
}

type shareCard struct {
	prompt  string
	options []string
	figure  figureView
}

func captureShare(q domain.Question, order []int) shareCard {
	card := shareCard{prompt: q.Prompt, figure: loadFigure(q)}
	for _, i := range domain.ResponseOrder(q, domain.Response{OptionOrder: order}) {
		card.options = append(card.options, q.Options[i])
	}
	return card
}

func (s shareCard) view() {
	ink, muted := style.Hex("#28221D"), style.Hex("#6E584B")
	accent, lightAccent := style.Hex("#D55C24"), style.Hex("#F7E5D6")
	ui.Column().Key("share-canvas").Label("分享图正文").Style(style.Width(style.Fill), style.NoShrink(true), style.Padding(24), style.Background(style.Hex("#EEE5DA"))).Children(func() {
		ui.Column().Key("share-paper").Style(style.Width(style.Fill), style.Padding(36, 40, 42, 40), style.Radius(20), style.Background(style.Hex("#FFFDFA"))).Children(func() {
			ui.Row().Key("share-brand").Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8), style.Margin(0, 0, 30, 0)).Children(func() {
				ui.Box().Key("accent").Style(style.Width(34), style.Height(4)).Style(style.Radius(2), style.Background(accent))
				ui.Spacer()
				if appIcon != nil {
					ui.Image(appIcon).Fit(ui.Contain).Style(style.Width(18), style.Height(18)).Label("Quesora Logo")
				}
				ui.Text("Quesora").Style(style.FontSize(13), style.FontWeight(600), style.TextColor(muted))
			})
			mathTextPrefix("", s.prompt, 26, ink, 500).Style(style.Width(style.Fill), style.FontWeight(600), style.LineHeight(1.58))
			if s.figure.svg != nil {
				w, h := s.figure.svg.Size()
				ui.Box().Key("share-figure").Style(style.Width(style.Fill), style.Height(min(280, max(132, 500*h/w))), style.Margin(28, 0, 0, 0), style.Background(style.Hex("#F8F7F4")), style.Radius(14), style.Overflow(style.Clip)).Draw(func(p *ui.Painter, r ui.Rect) {
					const inset = 16
					p.Image(s.figure.svg, ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}, ui.Contain)
				})
			}
			if len(s.options) == 0 {
				return
			}
			ui.Column().Key("share-options").Style(style.Width(style.Fill), style.Gap(12), style.Margin(32, 0, 0, 0)).Children(func() {
				for i, opt := range s.options {
					ui.Row().Key(i).Style(style.Width(style.Fill), style.Padding(14, 16), style.Gap(16), style.Align(style.Start), style.Background(style.Hex("#F6F2ED")), style.Radius(12)).Children(func() {
						ui.Box().Style(style.Width(29), style.Height(29)).Style(style.NoShrink(true), style.Radius(14.5), style.Background(lightAccent), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
							ui.Text(string(rune('A'+i))).Style(style.FontSize(14), style.FontWeight(600), style.TextColor(style.Hex("#8A3F24")))
						})
						mathTextPrefix("", opt, 18, ink, 420).Style(style.Grow(1), style.MinWidth(0), style.LineHeight(1.6), style.Margin(1, 0, 0, 0))
					})
				}
			})
		})
	})
}

func renderShare(card shareCard) (*image.RGBA, error) {
	const width = 640
	const ceiling = 4096
	tester := ui.NewTester(card.view, width, ceiling)
	box, ok := tester.Find("分享图正文")
	if !ok || box.H <= 0 || box.H > ceiling {
		return nil, fmt.Errorf("题目太长，无法生成单张图片")
	}
	return ui.Render(card.view, width, int(math.Ceil(float64(box.H))), 2), nil
}

func shareQuestionButton(key string, open func()) {
	const label = "分享题目"
	control(key, "", shareIcon, ghostButton, open).Label(label).Tooltip(label).Style(style.Width(28), style.Height(28)).Style(style.Padding(0), style.NoShrink(true))
}

func (a *app) openShare(q domain.Question, order []int) {
	if a.share.open || a.share.saving {
		return
	}
	a.share.generation++
	id := a.share.generation
	a.share.open, a.share.preparing = true, true
	a.share.bitmap, a.share.pixels = nil, nil
	a.share.message, a.share.savedPath = "", ""
	card := captureShare(q, order)
	// Offscreen views use the same MyGo UI runtime as the live window.
	a.publish(func() {
		if id != a.share.generation || !a.share.open {
			return
		}
		img, err := renderShare(card)
		a.share.preparing = false
		if err != nil {
			a.share.message = err.Error()
			return
		}
		a.share.pixels = img
		a.share.bitmap = ui.NewBitmap(img)
	})
}

// saveShareImage chooses a unique name independent of the question content.
func saveShareImage(dir string, img image.Image, now time.Time) (string, error) {
	if !filepath.IsAbs(dir) {
		return "", fmt.Errorf("请在设置里选择下载目录")
	}
	var data bytes.Buffer
	if err := png.Encode(&data, img); err != nil {
		return "", err
	}
	file, err := os.CreateTemp(dir, "Quesora-题目-"+now.Format("20060102-150405")+"-*.png")
	if err != nil {
		return "", err
	}
	name := file.Name()
	_, err = file.Write(data.Bytes())
	closeErr := file.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(name)
		return "", err
	}
	return name, nil
}

func (a *app) downloadShare() {
	if !a.share.open || a.share.pixels == nil || a.share.saving {
		return
	}
	img, dir, id := a.share.pixels, a.share.destination(), a.share.generation
	a.share.saving = true
	a.share.message, a.share.savedPath = "", ""
	go func() {
		filename, err := saveShareImage(dir, img, time.Now())
		a.publish(func() {
			a.share.saving = false
			if id != a.share.generation || !a.share.open {
				return
			}
			if err != nil {
				a.share.message = "保存失败。请检查设置里的下载目录和写入权限。"
				return
			}
			a.share.savedPath = filename
			a.share.message = "已保存到下载目录"
		})
	}()
}

func (a *app) shareDialog() {
	if !a.share.open {
		a.share.pixels, a.share.bitmap = nil, nil
		return
	}
	_, height := contextDimensions()
	nativeModal(&a.share.open, false, func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
			ui.Text("分享题目").Style(style.FontSize(18), style.FontWeight(600))
			ui.Spacer()
			dialogClose("close-share", &a.share.open)
		})
		previewHeight := max(100, height-220)
		ui.ScrollView().Key("share-preview").Style(style.Width(style.Fill), style.MaxHeight(previewHeight)).Children(func() {
			if a.share.bitmap != nil {
				b := a.share.pixels.Bounds()
				ratio := float32(b.Dx()) / float32(b.Dy())
				ui.Image(a.share.bitmap).Fit(ui.Contain).Style(style.Width(style.Fill), style.MaxWidth(min(550, max(335, (previewHeight-6)*ratio))), style.AspectRatio(ratio), style.AlignSelf(style.Center), style.Radius(10)).Label("分享图片预览")
			} else if a.share.preparing {
				ui.Text("正在生成预览…").Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted))
			}
		})
		ui.Text("保存到 "+a.share.destination()).Style(style.Width(style.Fill), style.FontSize(11), style.LineHeight(1.45), style.TextColor(style.Palette.TextMuted))
		if a.share.message != "" {
			color := style.Palette.TextMuted
			if a.share.savedPath == "" {
				color = style.Palette.Danger
			}
			ui.Text(a.share.message).Style(style.Width(style.Fill), style.FontSize(12), style.TextColor(color))
		}
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.End), style.Gap(8)).Children(func() {
			if filename := a.share.savedPath; filename != "" && a.win != nil {
				control("show-share", "打开文件位置", nil, outlineButton, func() { mygo.Shell.ShowItemInFolder(filename) })
			}
			label := "下载图片"
			if a.share.saving {
				label = "正在保存…"
			}
			control("download-share", label, nil, primaryButton, a.downloadShare).Disabled(a.share.bitmap == nil || a.share.saving)
		})
	}, style.Width(624))
}
