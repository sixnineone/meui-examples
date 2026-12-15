package featurelab

import (
	"strconv"
	"strings"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/plugin"
	"github.com/sixnineone/meui/qml"
)

func parseHexColor(s string) (graphics.Color, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) == 6 {
		s = "FF" + s
	}
	if len(s) != 8 {
		return 0, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, false
	}
	return graphics.Color(v), true
}

// This file is the PLUG-1 worked example made useful: FeatureLab's
// two custom widgets register through the plugin contract (manifest
// + APIVersion handshake), exactly like an external plugin module
// would. They exist because the features they showcase need a
// widget whose Paint/pointer behaviour is Go-defined:
//
//   PinchPad    — implements meui.ScaleTarget (pinch) and drags.
//   FilterSwatch— paints its colour through a colour-matrix Paint.
//
// Registered types: "PinchPad", "FilterSwatch", "TapBox", "ClipDiamond".

type featurePlugin struct{ plugin.Base }

func init() {
	p := &featurePlugin{Base: plugin.Base{M: plugin.Manifest{
		ID:         "example.featurelab",
		Version:    "1.0.0",
		APIVersion: plugin.APIVersion,
		Widgets:    []string{"PinchPad", "FilterSwatch", "TapBox"},
	}}}
	if err := plugin.Register(p); err != nil {
		panic("featurelab plugin: " + err.Error())
	}
	qml.RegisterWidget("PinchPad", func() meui.Widget { return NewPinchPad() },
		[]string{"label"})
	qml.RegisterWidget("FilterSwatch", func() meui.Widget { return NewFilterSwatch() },
		[]string{"color", "filter"})
	qml.RegisterWidget("TapBox", func() meui.Widget { return NewTapBox() },
		[]string{"label", "color"})
	qml.RegisterWidget("ClipDiamond", func() meui.Widget { return NewClipDiamond() },
		[]string{"label"})
}

// --- PinchPad ---------------------------------------------------------------

// PinchPad is a scale/drag demo surface: it implements
// meui.ScaleTarget (the window's ScaleRecognizer walks ancestors to
// find one) and drags its inner box with one finger.
type PinchPad struct {
	meui.BaseWidget
	Label string

	scale    float32
	boxX     float32
	boxY     float32
	dragging bool
	lastX    float32
	lastY    float32
	// OnScale is called with the formatted readout scale.
	OnScale func(scale float32)
	// OnSettled is called when a drag ends with the box position.
	OnSettled func(x, y float32)
}

func NewPinchPad() *PinchPad {
	p := &PinchPad{BaseWidget: *meui.NewBaseWidget(), scale: 1, boxX: 110, boxY: 60}
	p.SetOnMouseDown(func(x, y float32, button int) {
		// Only start a drag when the press lands on the box.
		if x >= p.boxX && y >= p.boxY && x <= p.boxX+100 && y <= p.boxY+100 {
			p.dragging = true
			p.lastX, p.lastY = x, y
		}
	})
	p.SetOnMouseMove(func(x, y float32) {
		if !p.dragging {
			return
		}
		p.boxX += x - p.lastX
		p.boxY += y - p.lastY
		p.lastX, p.lastY = x, y
		p.MarkForRedraw()
	})
	p.SetOnMouseUp(func(x, y float32, button int) {
		if p.dragging {
			p.dragging = false
			if p.OnSettled != nil {
				p.OnSettled(p.boxX, p.boxY)
			}
		}
	})
	return p
}

// OnScaleStart implements meui.ScaleTarget.
func (p *PinchPad) OnScaleStart(focal graphics.Point) {}

// OnScaleUpdate implements meui.ScaleTarget.
func (p *PinchPad) OnScaleUpdate(scale float32, focal graphics.Point) {
	if scale < 0.25 {
		scale = 0.25
	}
	if scale > 4 {
		scale = 4
	}
	p.scale = scale
	p.MarkForRedraw()
	if p.OnScale != nil {
		p.OnScale(scale)
	}
}

// OnScaleEnd implements meui.ScaleTarget.
func (p *PinchPad) OnScaleEnd() {}

func (p *PinchPad) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !p.Visible() {
		return
	}
	bg := graphics.NewPaint()
	bg.SetColor(0xFF263238)
	canvas.DrawRoundedRect(rect, 12, 12, bg)

	// Inner box, scaled about its centre (the widget transform does
	// the same thing visually, but we draw scaled geometry directly
	// so the pad itself stays put).
	cx, cy := p.boxX+50, p.boxY+50
	hw, hh := 50*p.scale, 50*p.scale
	box := graphics.NewPaint()
	box.SetColor(0xFF3949AB)
	canvas.DrawRoundedRect(graphics.NewRect(rect.X+cx-hw, rect.Y+cy-hh, hw*2, hh*2), 16, 16, box)

	label := p.Label
	if label == "" {
		label = "pinch me"
	}
	fg := graphics.NewPaint()
	fg.SetColor(0xFFFFFFFF)
	font := graphics.SystemFont
	if font != nil {
		tw := font.TextWidth(label)
		canvas.DrawText(label, rect.X+cx-tw/2, rect.Y+cy+5, font, fg)
	}
}

// SetBoundProperty implements QML binding for `label`.
func (p *PinchPad) SetBoundProperty(name string, value interface{}) {
	if name == "label" {
		if s, ok := value.(string); ok {
			p.Label = s
			p.MarkForRedraw()
		}
	}
}

var _ meui.ScaleTarget = (*PinchPad)(nil)

// --- FilterSwatch -----------------------------------------------------------

// FilterSwatch paints a rounded rect through a colour-matrix Paint,
// so the Filter tab's grayscale/tint buttons exercise the GPU
// colour-matrix path (mgPaint seam → text/SDF uniforms).
type FilterSwatch struct {
	meui.BaseWidget
	Color  graphics.Color
	Filter string // "none" | "grayscale" | "tint"
}

func NewFilterSwatch() *FilterSwatch {
	return &FilterSwatch{BaseWidget: *meui.NewBaseWidget(), Color: 0xFFD32F2F, Filter: "none"}
}

// SetFilter applies a named matrix (called from Go buttons).
func (f *FilterSwatch) SetFilter(name string) {
	f.Filter = name
	f.MarkForRedraw()
}

func (f *FilterSwatch) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !f.Visible() {
		return
	}
	paint := graphics.NewPaint()
	paint.SetColor(f.Color)
	switch f.Filter {
	case "grayscale":
		paint.SetColorMatrix(graphics.GrayscaleColorMatrix())
	case "tint":
		paint.SetColorMatrix(graphics.TintColorMatrix(0xFFFFC107))
	}
	canvas.DrawRoundedRect(rect, 10, 10, paint)
}

// SetBoundProperty implements QML binding for color/filter.
func (f *FilterSwatch) SetBoundProperty(name string, value interface{}) {
	switch name {
	case "color":
		if c, ok := value.(graphics.Color); ok {
			f.Color = c
		} else if s, ok := value.(string); ok {
			if col, ok2 := parseHexColor(s); ok2 {
				f.Color = col
			}
		}
		f.MarkForRedraw()
	case "filter":
		if s, ok := value.(string); ok {
			f.SetFilter(s)
		}
	}
}

// --- TapBox -----------------------------------------------------------------

// TapBox is a double-tap surface: it implements meui.DoubleTapTarget
// directly (the arena recognizer walks ancestors from the hit
// widget), paints its own rounded rect + label, and reports taps.
type TapBox struct {
	meui.BaseWidget
	Label string
	Color graphics.Color
	// OnDoubleTapCb fires on each recognised double-tap.
	OnDoubleTapCb func()
}

func NewTapBox() *TapBox {
	return &TapBox{BaseWidget: *meui.NewBaseWidget(), Label: "double-tap me", Color: 0xFFC62828}
}

// OwnsPressAt implements meui.PressOwner: without it, an enclosing
// ScrollPane becomes the press owner and the arena hit is the pane,
// so nearestDoubleTapTarget never reaches this box (found on
// emulator: double-tap inside a ScrollPane silently dead).
func (t *TapBox) OwnsPressAt(x, y float32) bool {
	return t.Enabled() && t.ContainsPoint(x, y)
}

// OnDoubleTap implements meui.DoubleTapTarget.
func (t *TapBox) OnDoubleTap(x, y float32) {
	if t.OnDoubleTapCb != nil {
		t.OnDoubleTapCb()
	}
}

func (t *TapBox) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !t.Visible() {
		return
	}
	paint := graphics.NewPaint()
	paint.SetColor(t.Color)
	canvas.DrawRoundedRect(rect, 12, 12, paint)
	fg := graphics.NewPaint()
	fg.SetColor(0xFFFFFFFF)
	font := graphics.SystemFont
	if font != nil && t.Label != "" {
		tw := font.TextWidth(t.Label)
		canvas.DrawText(t.Label, rect.X+(rect.Width-tw)/2, rect.Y+rect.Height/2, font, fg)
	}
}

// SetBoundProperty implements QML binding for label/color.
func (t *TapBox) SetBoundProperty(name string, value interface{}) {
	switch name {
	case "label":
		if s, ok := value.(string); ok {
			t.Label = s
		}
	case "color":
		if c, ok := value.(graphics.Color); ok {
			t.Color = c
		} else if s, ok := value.(string); ok {
			if col, ok2 := parseHexColor(s); ok2 {
				t.Color = col
			}
		}
	}
	t.MarkForRedraw()
}

var _ meui.DoubleTapTarget = (*TapBox)(nil)
var _ meui.PressOwner = (*TapBox)(nil)

// --- ClipDiamond ------------------------------------------------------------

// ClipDiamond paints a full-rect fill through a diamond ClipPath, so
// only the diamond interior shows. Exercises the path-clip plane
// plumbing: GL backend (clip planes in sdf8 uniforms) and the SDL
// GPU adapter (planes on SDF quads, rect-clip bounds on textured
// draws). If ClipPath is unsupported it reports false and the demo
// falls back to an unclipped rect with a note.
type ClipDiamond struct {
	meui.BaseWidget
	Label string
}

func NewClipDiamond() *ClipDiamond {
	return &ClipDiamond{BaseWidget: *meui.NewBaseWidget(), Label: "clip path (diamond)"}
}

func (d *ClipDiamond) Paint(canvas *graphics.Canvas, rect graphics.Rect) {
	if !d.Visible() {
		return
	}
	path := graphics.NewPath()
	cx, cy := rect.X+rect.Width/2, rect.Y+rect.Height/2
	path.MoveTo(graphics.Point{X: cx, Y: rect.Y + 4})
	path.LineTo(graphics.Point{X: rect.X + rect.Width - 4, Y: cy})
	path.LineTo(graphics.Point{X: cx, Y: rect.Y + rect.Height - 4})
	path.LineTo(graphics.Point{X: rect.X + 4, Y: cy})
	path.Close()

	paint := graphics.NewPaint()
	paint.SetColor(0xFF00897B)
	canvas.Save()
	clipped := canvas.ClipPath(path)
	// Rounded-rect fill takes the SDF batch path, which carries the
	// clip planes; plain DrawRect (rect program) is scissor-only on
	// both backends and would ignore them.
	canvas.DrawRoundedRect(rect, 0, 0, paint)
	canvas.Restore()

	if !clipped {
		// No clip support on this backend: note it on the surface.
		paint.SetColor(0xFFC62828)
		canvas.DrawRect(graphics.Rect{X: rect.X, Y: rect.Y, Width: rect.Width, Height: 6}, paint)
	}
	fg := graphics.NewPaint()
	fg.SetColor(0xFFFFFFFF)
	font := graphics.SystemFont
	if font != nil && d.Label != "" {
		tw := font.TextWidth(d.Label)
		canvas.DrawText(d.Label, rect.X+(rect.Width-tw)/2, cy+5, font, fg)
	}
}

// SetBoundProperty implements QML binding for label.
func (d *ClipDiamond) SetBoundProperty(name string, value interface{}) {
	if name == "label" {
		if s, ok := value.(string); ok {
			d.Label = s
			d.MarkForRedraw()
		}
	}
}
