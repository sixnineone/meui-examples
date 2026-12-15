// Package featurelab is the FeatureLab demo: one scene, six tabs, each
// exercising a recent toolkit feature end-to-end on a real device:
//
//	Motion   — Qt-QML animations declared in QML, driven from Go buttons.
//	Gestures — pinch ScaleTarget + drag (PinchPad), double-tap MouseArea.
//	Scroll   — clamping vs bouncing ScrollPhysics (QML property).
//	Text     — keyboard input types, word-select + handles (readout).
//	Filter   — colour-matrix filters (FilterSwatch paints), path-clip
//	           planes (ClipDiamond) and the native WebView/NativeView/
//	           MapView/CameraPreview hosts (wired from the app facade).
//	Locale   — locale SpinBoxes (Go-set Locale) + STATE-1 persistence
//	           (single + multi-window; relaunch restores), the raster
//	           mode readout and the PLUG-1 registry listing.
//
// Wiring is in Go, like demoapp: the features under test are Go APIs
// as much as QML, and a button that does nothing is visible on screen.
package featurelab

import (
	_ "embed"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/plugin"
	"github.com/sixnineone/meui/qml"
	"github.com/sixnineone/meui/theme"
	"github.com/sixnineone/meui/widgets"
)

//go:embed featurelab.qml
var Scene string

// Lab is the built FeatureLab: root window, services needed to wire
// the platform-dependent pages, and handles for the harness.
type Lab struct {
	Root *meui.Window
	reg  *qml.BoundWidgetRegistry
	// WebHost, when set by the host app before Wire, feeds the
	// WebView widget (native view on Android).
	WebHost platform.WebViewHost
	// NativeHost feeds the generic NativeView widget (PLUG-2).
	NativeHost platform.NativeViewHost
	// CameraHost feeds the CameraPreview widget (PLUG-2).
	CameraHost platform.CameraHost
	// OnSaveNow is called by the "Save state now" button; the host
	// app's shell provides the real snapshot.
	OnSaveNow func()
	// OnOpenSecondary, when set by the host app, opens the secondary
	// demo window (its own root + platform window, bound into the
	// shell's multi-window persistence) and returns a status line
	// for the readout.
	OnOpenSecondary func() string
}

// New parses the scene WITHOUT wiring (same forced order as demoapp:
// parse → add window → wire).
func New() (*Lab, error) {
	if err := theme.LoadAutoPreset(); err != nil {
		return nil, fmt.Errorf("theme: %w", err)
	}
	res, err := qml.ParseWithBindings(Scene)
	if err != nil {
		return nil, fmt.Errorf("featurelab scene: %w", err)
	}
	root, ok := res.Widget.(*meui.Window)
	if !ok {
		return nil, fmt.Errorf("featurelab scene root is %T, want *meui.Window", res.Widget)
	}
	if res.Widgets == nil {
		return nil, fmt.Errorf("featurelab scene has no widget registry")
	}
	return &Lab{Root: root, reg: res.Widgets}, nil
}

// ShowPage selects a tab by index (0 Motion … 5 Locale).
func (l *Lab) ShowPage(i int) {
	if l == nil || l.reg == nil {
		return
	}
	if tp, ok := l.reg.Get("labPages").(*widgets.TabPanel); ok {
		tp.SetActiveTab(i)
	}
}

type boundSetter interface {
	SetBoundProperty(name string, value interface{})
}

func (l *Lab) setText(id, text string) {
	w := l.reg.Get(id)
	if w == nil {
		return
	}
	if b, ok := w.(boundSetter); ok {
		b.SetBoundProperty("text", text)
	}
}

func (l *Lab) onClick(id string, fn func()) {
	w := l.reg.Get(id)
	if w == nil {
		return
	}
	if b, ok := w.(*widgets.Button); ok {
		b.SetOnClicked(fn)
	}
}

// Wire connects buttons, gesture targets, filters and the WebView.
func (l *Lab) Wire() {
	reg := l.reg

	// Arena gestures (double-tap, pinch) resolve their target from
	// the window hit test, which descends into ScrollPane content
	// only when hitTestContent is on (opt-in: the pane otherwise
	// owns presses and routes clicks internally — buttons still
	// work, but DoubleTapTarget/ScaleTarget descendants are
	// invisible to the recognizers).
	for _, id := range []string{"pane0", "pane1", "pane2", "pane3", "pane4"} {
		if sp, ok := reg.Get(id).(*widgets.ScrollPane); ok && sp != nil {
			sp.SetHitTestContent(true)
		}
	}

	// ── Motion: Behavior-driven width (QML Behavior on width) ───────────
	if box := reg.Get("animBox"); box != nil {
		setW := func(w float32) {
			fr := box.FrameRect()
			box.SetFrameRect(graphics.NewRect(fr.X, fr.Y, w, fr.Height))
			box.MarkForRedraw()
		}
		l.onClick("btnGrow", func() { setW(236) })
		l.onClick("btnShrink", func() { setW(120) })
	}
	// Color cycle on tap (Panel mouse-down → ColorAnimation).
	colors := []graphics.Color{0xFFC62828, 0xFF2E7D32, 0xFF1565C0, 0xFF6A1B9A, 0xFFEF6C00}
	ci := 0
	if cb, ok := reg.Get("colorBox").(*meui.Panel); ok && cb != nil {
		cb.SetOnMouseDown(func(x, y float32, button int) {
			ci = (ci + 1) % len(colors)
			a := &meui.ColorAnimation{
				Target: cb, Property: "color", To: colors[ci],
				Duration: 350 * time.Millisecond,
			}
			a.Start()
		})
	}
	// State toggle with a Go transition (width/height animate).
	big := false
	tr := &meui.Transition{Duration: 350 * time.Millisecond, Properties: []string{"width", "height"}}
	if sb, ok := reg.Get("stateBox").(*meui.Panel); ok && sb != nil {
		sb.SetOnMouseDown(func(x, y float32, button int) {
			big = !big
			w, h := float32(120), float32(60)
			label := "normal"
			if big {
				w, h, label = 236, 92, "big"
			}
			meui.ApplyState(&meui.State{Name: "toggle", Changes: []meui.StateChange{
				{Target: sb, Property: "width", Value: w},
				{Target: sb, Property: "height", Value: h},
			}}, tr)
			l.setText("stateLabel", label)
		})
	}
	// scale/opacity transforms.
	if sb := reg.Get("scaleBox"); sb != nil {
		scaled := false
		l.onClick("btnScale", func() {
			scaled = !scaled
			s := float32(1.0)
			if scaled {
				s = 1.5
			}
			if sc, ok := sb.(interface{ SetScaleFactor(float32) }); ok {
				sc.SetScaleFactor(s)
			}
			sb.MarkForRedraw()
		})
	}
	if fb, ok := reg.Get("fadeBox").(*meui.Panel); ok && fb != nil {
		faded := false
		l.onClick("btnFade", func() {
			faded = !faded
			o := float32(0.45)
			if faded {
				o = 0.12
			}
			fb.SetOpacity(o)
			fb.MarkForRedraw()
		})
	}

	// ── Gestures ──────────────────────────────────────────────────────────
	if pp, ok := reg.Get("pinchPad").(*PinchPad); ok && pp != nil {
		pp.OnScale = func(s float32) {
			l.setText("pinchReadout", fmt.Sprintf("scale: %.2f", s))
		}
		pp.OnSettled = func(x, y float32) {
			l.setText("dragReadout", fmt.Sprintf("settled at (%.0f, %.0f)", x, y))
		}
	}
	// Double-tap reset (TapBox implements DoubleTapTarget).
	dtaps := 0
	cols := []graphics.Color{0xFF2E7D32, 0xFFC62828, 0xFF1565C0}
	if tb, ok := reg.Get("dtapBox").(*TapBox); ok && tb != nil {
		tb.OnDoubleTapCb = func() {
			dtaps++
			tb.Color = cols[dtaps%len(cols)]
			tb.MarkForRedraw()
			l.setText("dtapReadout", fmt.Sprintf("double-taps: %d", dtaps))
		}
	}

	// ── Text lab ──────────────────────────────────────────────────────────
	l.onClick("btnShowSelection", func() {
		ta, _ := reg.Get("taWords").(*widgets.TextArea)
		if ta == nil {
			return
		}
		sel := ta.GetSelectedText()
		if sel == "" {
			l.setText("textReadout", "selection: (none — double-tap a word)")
		} else {
			l.setText("textReadout", fmt.Sprintf("selection: %q", sel))
		}
	})

	// ── Filter ────────────────────────────────────────────────────────────
	swatches := []string{"filtRed", "filtGreen", "filtBlue"}
	applyFilter := func(name string) {
		for _, id := range swatches {
			if sw, ok := reg.Get(id).(*FilterSwatch); ok && sw != nil {
				sw.SetFilter(name)
			}
		}
		l.setText("filterReadout", "filter: "+name)
	}
	l.onClick("btnGray", func() { applyFilter("grayscale") })
	l.onClick("btnTint", func() { applyFilter("tint") })
	l.onClick("btnClearFilter", func() { applyFilter("none") })

	// WebView.
	if wv, ok := reg.Get("labWeb").(*widgets.WebView); ok && wv != nil {
		if l.WebHost != nil {
			wv.SetHost(l.WebHost)
			wv.Load("https://example.com/")
			l.setText("webReadout", "web: loading example.com…")
		} else {
			l.setText("webReadout", "web: no native host (desktop)")
		}
	}
	l.onClick("btnWebReload", func() {
		if wv, ok := reg.Get("labWeb").(*widgets.WebView); ok && wv != nil {
			wv.Load("https://example.com/")
			l.setText("webReadout", "web: reloading…")
		}
	})
	l.onClick("btnWebBack", func() {
		if wv, ok := reg.Get("labWeb").(*widgets.WebView); ok && wv != nil {
			wv.GoBack()
		}
	})

	// Generic native view + camera preview (PLUG-2).
	if nv, ok := reg.Get("labNative").(*widgets.NativeView); ok && nv != nil {
		if l.NativeHost != nil {
			nv.SetHost(l.NativeHost)
		}
	}
	if mv, ok := reg.Get("labMap").(*widgets.MapView); ok && mv != nil {
		if l.NativeHost != nil {
			mv.SetHost(l.NativeHost)
		}
	}
	if cp, ok := reg.Get("labCam").(*widgets.CameraPreview); ok && cp != nil {
		if l.CameraHost != nil {
			cp.SetHost(l.CameraHost)
		}
	}

	// ── Locale ────────────────────────────────────────────────────────────
	setLocale := func(id, tag string, decimals int) {
		sp, ok := reg.Get(id).(*widgets.SpinBox)
		if !ok || sp == nil {
			return
		}
		sp.Locale = meui.LookupLocale(tag)
		sp.LocaleSet = true
		sp.Decimals = decimals
	}
	setLocale("spUS", "en-US", 2)
	setLocale("spDE", "de-DE", 2)
	setLocale("spIN", "en-IN", 2)
	setLocale("spJP", "ja-JP", 0)

	l.onClick("btnSaveNow", func() {
		if l.OnSaveNow != nil {
			l.OnSaveNow()
		}
		l.setText("persistReadout", fmt.Sprintf("saved at %s — relaunch to verify", time.Now().Format("15:04:05")))
	})

	// Multi-window STATE-1: host opens + binds the secondary window.
	l.onClick("btnOpenSecondary", func() {
		if l.OnOpenSecondary == nil {
			l.setText("secondaryReadout", "secondary: host does not support it")
			return
		}
		l.setText("secondaryReadout", l.OnOpenSecondary())
	})

	// Renderer raster mode (env-gated in the shim; on Android the
	// sysprops debug.meui.meui_raster_* don't reach os.Getenv, so
	// this readout is accurate on desktop and best-effort there).
	rasterMode := "direct"
	switch {
	case envIsSet("MEUI_RASTER_THREAD"):
		rasterMode = "raster-thread (shared ctx, 2 frames in flight)"
	case envIsSet("MEUI_RASTER_RECORD"):
		rasterMode = "record+replay (same thread)"
	}
	l.setText("rasterReadout", "raster: "+rasterMode)

	// Plugin registry (PLUG-1): featurelab's own plugin plus any the
	// host app linked (plugincamera/pluginmaps/pluginpush stubs...).
	ids := plugin.Registered()
	if len(ids) == 0 {
		l.setText("pluginReadout", "plugins: (none)")
	} else {
		l.setText("pluginReadout", "plugins: "+fmt.Sprint(ids))
	}
}

// envIsSet reports whether an env var is set to "1".
func envIsSet(name string) bool { return os.Getenv(name) == "1" }

var _ = strings.TrimSpace // (kept for future readout formatting)
