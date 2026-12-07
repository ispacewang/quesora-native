package desktop

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ispacewang/quesora-native/internal/diagram"
	"github.com/ispacewang/quesora-native/internal/domain"
)

type figureView struct {
	svg             *ui.SVG
	paperBackground bool
	viewport        ui.Rect
	config          diagram.Config
	sliders         []sliderValue
	points          []diagram.MovablePoint
	positions       map[string]diagram.Point
	dragKey         string
}

type sliderValue struct {
	param diagram.Parameter
	value float64
}

func loadFigure(q domain.Question) figureView {
	raw, err := diagram.FromMeta(q.Meta)
	if err != nil || raw == "" {
		return figureView{}
	}
	svg, err := ui.ParseSVG([]byte(raw))
	if err != nil {
		return figureView{}
	}
	w, h := svg.Size()
	if !(w > 0 && h > 0) || w > 4096 || h > 4096 {
		return figureView{}
	}
	state := figureView{svg: svg}
	if original, ok := q.Meta["diagramSvg"].(string); ok && original != "" {
		_, err := diagram.SanitizeSVG(original)
		state.paperBackground = err == nil
	}
	if !state.paperBackground {
		if data, e := json.Marshal(q.Meta["diagram"]); e == nil {
			state.config, _ = diagram.Parse(data)
			_, state.points, _ = state.config.Interactive(nil, nil)
			for _, pa := range state.config.Parameters() {
				state.sliders = append(state.sliders, sliderValue{pa, pa.Value})
			}
		}
	}
	return state
}

// questionDiagram keeps zoom and pan local to a question card. Exported figures
// always use the original framing, regardless of the current viewport.
func questionDiagram(q domain.Question, interactive bool) {
	if q.Meta["diagram"] == nil && q.Meta["diagramSvg"] == nil {
		return
	}

	figure := loadFigure(q)
	ui.Column().Key("figure-"+q.ID).Style(style.Width(style.Fill), style.Margin(0, 0, 16, 0), style.Gap(6)).Children(func() {
		zoom := ui.NewSignal(float32(1))
		offset := ui.NewSignal(ui.Point{})
		adjusted := ui.NewSignal(false)
		var canvas ui.Element
		if figure.svg == nil {
			ui.Text("无法显示此题配图").Style(style.TextColor(style.Palette.TextMuted), style.FontSize(11))
			return
		}
		w, h := figure.svg.Size()
		background := style.Palette.Surface
		if figure.paperBackground {
			background = style.Hex("#F8FAFC")
		}
		ui.Box().Key("figure-board").Label("题目配图").
			Style(style.Width(style.Fill), style.MaxWidth(560), style.AlignSelf(style.Center), style.Overflow(style.Clip),
				style.Height(min(300, max(110, 440*h/w))), style.Radius(10), style.Background(background),
				style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.6))).Children(func() {
			ui.Dynamic(func() {
				level := zoom.Get()
				canvas = ui.Box().Key("figure-canvas").Style(style.Width(style.Fill), style.Height(style.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
					figure.viewport = r
					x := r.X + r.W*(1-level)/2
					y := r.Y + r.H*(1-level)/2
					p.Image(figure.svg, ui.Rect{X: x, Y: y, W: r.W * level, H: r.H * level}, ui.Contain)
				})
				if interactive && level == 1 && len(figure.points) > 0 {
					canvas.Label("拖动几何点").OnPointer(func(ev ui.PointerEvent) {
						if figure.dragPoint(ev, figure.viewport) {
							canvas.Repaint()
							adjusted.Set(len(figure.positions) > 0 || figure.hasChangedSlider())
						}
					})
				}
				if interactive && level > 1 {
					limit := (level - 1) * 95
					canvas.Draggable(offset, ui.DraggableOptions{Bounds: &ui.Rect{X: -limit, Y: -limit, W: 2 * limit, H: 2 * limit}, Rigid: true})
				}
			})
		})
		if !interactive {
			return
		}
		sliders := make([]*ui.Signal[float64], len(figure.sliders))
		for i, slider := range figure.sliders {
			value := ui.NewSignal(slider.value)
			sliders[i] = value
			ui.Watch(value.Get, func(next, _ float64) {
				figure.sliders[i].value = next
				figure.redraw()
				adjusted.Set(len(figure.positions) > 0 || figure.hasChangedSlider())
				canvas.Repaint()
			})
			ui.Row().Key(fmt.Sprintf("figure-slider-%d", i)).Style(style.Width(style.Fill), style.MaxWidth(500), style.AlignSelf(style.Center), style.Gap(10), style.Align(style.Center)).Children(func() {
				ui.Text(func() string { return fmt.Sprintf("%s = %.3g", slider.param.Name, value.Get()) }).Style(style.FontSize(11), style.Width(78))
				ui.Slider(value, slider.param.Min, slider.param.Max).Key("value").Label("图形参数 " + slider.param.Name).Style(style.Grow(1))
			})
		}
		if len(figure.points) > 0 {
			ui.Dynamic(func() {
				if zoom.Get() == 1 {
					ui.Text("可拖动图中的活动点").Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.AlignSelf(style.Center))
				}
			})
		}
		ui.Row().Key("figure-tools").Style(style.Width(style.Fill), style.Justify(style.Center), style.Gap(6)).Children(func() {
			control("zoom-out", "−", nil, outlineButton, nil).Label("缩小配图").
				Disabled(func() bool { return zoom.Get() <= 1 }).OnClick(func() {
				zoom.Set(max(1, zoom.Peek()/1.25))
				offset.Set(ui.Point{})
			})
			control("zoom-in", "＋", nil, outlineButton, nil).Label("放大配图").
				Disabled(func() bool { return zoom.Get() >= 4 }).OnClick(func() { zoom.Set(min(4, zoom.Peek()*1.25)) })
			ui.Dynamic(func() {
				if zoom.Get() <= 1 {
					return
				}
				for i, arrow := range []struct {
					label, name string
					x, y        float32
				}{{"←", "左移配图", -1, 0}, {"↑", "上移配图", 0, -1}, {"↓", "下移配图", 0, 1}, {"→", "右移配图", 1, 0}} {
					control(fmt.Sprintf("pan-%d", i), arrow.label, nil, ghostButton, nil).Label(arrow.name).OnClick(func() {
						limit := (zoom.Peek() - 1) * 95
						point := offset.Peek()
						offset.Set(ui.Point{
							X: min(limit, max(-limit, point.X+34*arrow.x)),
							Y: min(limit, max(-limit, point.Y+34*arrow.y)),
						})
					})
				}
			})
			control("zoom-reset", "重置", nil, ghostButton, nil).Label("重置配图视图").
				Disabled(func() bool { return zoom.Get() <= 1 && !adjusted.Get() }).OnClick(func() {
				figure = loadFigure(q)
				for i, value := range sliders {
					value.Set(figure.sliders[i].value)
				}
				adjusted.Set(false)
				zoom.Set(1)
				offset.Set(ui.Point{})
				canvas.Repaint()
			})
		})
	})
}

func (s *figureView) hasChangedSlider() bool {
	for _, v := range s.sliders {
		if v.value != v.param.Value {
			return true
		}
	}
	return false
}

func (s *figureView) redraw() {
	values := make(map[string]float64, len(s.sliders))
	for _, v := range s.sliders {
		values[v.param.Name] = v.value
	}
	raw, points, err := s.config.Interactive(values, s.positions)
	if err != nil {
		return
	}
	if svg, err := ui.ParseSVG([]byte(raw)); err == nil {
		s.svg = svg
		s.points = points
	}
}

func (s *figureView) dragPoint(ev ui.PointerEvent, b ui.Rect) bool {
	pt, unit := s.config.BoardPointer(float64(ev.X), float64(ev.Y), float64(b.W), float64(b.H))
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button != 0 || unit == 0 {
			return false
		}
		radius := 12 * unit
		s.dragKey = ""
		for _, candidate := range s.points {
			d := math.Hypot(pt.X-candidate.Position.X, pt.Y-candidate.Position.Y)
			if d <= radius {
				radius = d
				s.dragKey = candidate.Key
			}
		}
		return s.dragKey != ""
	case ui.PointerMove:
		if s.dragKey == "" || unit == 0 {
			return false
		}
		if s.positions == nil {
			s.positions = map[string]diagram.Point{}
		}
		s.positions[s.dragKey] = pt
		s.redraw()
		return true
	case ui.PointerRelease, ui.PointerCancel:
		if s.dragKey == "" {
			return false
		}
		s.dragKey = ""
		return true
	}
	return false
}

// rasterizePaperSVG adapts the native renderer for the platform-neutral PDF writer.
func rasterizePaperSVG(source string, maximum int) (image.Image, error) {
	svg, err := ui.ParseSVG([]byte(source))
	if err != nil {
		return nil, err
	}
	w, h := svg.Size()
	if !(w > 0 && h > 0) || w > 4096 || h > 4096 {
		return nil, fmt.Errorf("配图尺寸无效")
	}
	scale := min(float32(maximum)/w, float32(maximum)/h)
	return svg.Image(max(1, int(math.Round(float64(w*scale)))), max(1, int(math.Round(float64(h*scale)))), color.NRGBA{R: 25, G: 32, B: 45, A: 255}), nil
}
