package featurelab

import (
	"testing"
	"time"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
)

// End-to-end: parse the real scene, wire it, drive two taps at the
// TapBox through Window.HandleEvent (the production dispatch),
// assert the double-tap fires. Catches hit/promotion/arena breaks
// that synthetic-widget tests miss.
func TestSceneDoubleTapFires(t *testing.T) {
	lab, err := New()
	if err != nil {
		t.Fatal(err)
	}
	lab.Wire()
	win := lab.Root
	win.SetFrameRect(graphics.NewRect(0, 0, 360, 640))
	win.SetTouchProfile(true)
	lab.ShowPage(1)
	win.ValidateLayout()

	tb, ok := lab.reg.Get("dtapBox").(*TapBox)
	if !ok {
		t.Fatalf("dtapBox is %T, want *TapBox", lab.reg.Get("dtapBox"))
	}
	fired := 0
	tb.OnDoubleTapCb = func() { fired++ }

	// TapBox centre in VISUAL (window) coords via PointToRoot —
	// FrameRect is parent-local, not window coords.
	fr := tb.FrameRect()
	centre := tb.PointToRoot(fr.Width/2, fr.Height/2)
	cx, cy := centre.X, centre.Y

	at := time.Now()
	tap := func(t0 time.Time) {
		win.HandleEvent(&platform.Event{Type: platform.EventMouseDown, Pos: graphics.NewPoint(cx, cy), Button: 0, PointerID: 3, When: t0})
		win.HandleEvent(&platform.Event{Type: platform.EventMouseUp, Pos: graphics.NewPoint(cx, cy), Button: 0, PointerID: 3, When: t0.Add(40 * time.Millisecond)})
	}
	tap(at)
	tap(at.Add(120 * time.Millisecond))
	if fired != 1 {
		t.Fatalf("double-tap fired=%d, want 1", fired)
	}
}
