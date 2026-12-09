package phoneapp

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/mobile"
	"github.com/sixnineone/meui/platform"
)

type fakePlatformWindow struct {
	w, h int32
}

func (f *fakePlatformWindow) SetTextInput(bool, graphics.Rect) {}
func (f *fakePlatformWindow) SetTitle(string)                  {}
func (f *fakePlatformWindow) Title() string                    { return "phone" }
func (f *fakePlatformWindow) SetContentRect(graphics.Rect)     {}
func (f *fakePlatformWindow) ContentRect() graphics.Rect {
	return graphics.NewRect(0, 0, float32(f.w), float32(f.h))
}
func (f *fakePlatformWindow) Width() int32                                 { return f.w }
func (f *fakePlatformWindow) Height() int32                                { return f.h }
func (f *fakePlatformWindow) Scale() float32                               { return 1 }
func (f *fakePlatformWindow) Insets() platform.Insets                      { return platform.Insets{} }
func (f *fakePlatformWindow) FormFactor() platform.FormFactor              { return platform.FormFactorPhone }
func (f *fakePlatformWindow) SetContent(platform.Drawable)                 {}
func (f *fakePlatformWindow) Content() platform.Drawable                   { return nil }
func (f *fakePlatformWindow) SetSink(platform.Sink)                        {}
func (f *fakePlatformWindow) ValidateLayout()                              {}
func (f *fakePlatformWindow) Show()                                        {}
func (f *fakePlatformWindow) Close()                                       {}
func (f *fakePlatformWindow) Minimize()                                    {}
func (f *fakePlatformWindow) Maximize()                                    {}
func (f *fakePlatformWindow) Restore()                                     {}
func (f *fakePlatformWindow) ToggleMaximize()                              {}
func (f *fakePlatformWindow) SetFullscreen(bool)                           {}
func (f *fakePlatformWindow) Raise()                                       {}
func (f *fakePlatformWindow) SetCursor(string)                             {}
func (f *fakePlatformWindow) PostTask(fn func())                           { fn() }
func (f *fakePlatformWindow) SetOnClose(func() bool)                       {}
func (f *fakePlatformWindow) SetOnResize(func(graphics.Size))              {}
func (f *fakePlatformWindow) SetOnLifecycle(func(platform.LifecycleEvent)) {}
func (f *fakePlatformWindow) SetOnInsets(func(platform.Insets))            {}

func TestKitSheetRequiresAndUsesBoundWindow(t *testing.T) {
	app, err := New(mobile.Android, 390, 844)
	if err != nil {
		t.Fatal(err)
	}
	app.Bind(&fakePlatformWindow{w: 390, h: 844})
	app.Root.SetFrameRect(graphics.NewRect(0, 0, 390, 844))
	app.Root.SetTouchProfile(true)
	app.ShowPage(3)
	app.Layout()

	btn := app.Scene.Get("kitSheetBtn")
	if btn == nil {
		t.Fatal("kitSheetBtn missing")
	}
	pfr, ok := btn.(interface {
		PointToRoot(float32, float32) graphics.Point
	})
	if !ok {
		t.Fatalf("kitSheetBtn %T lacks PointToRoot", btn)
	}
	fr := btn.FrameRect()
	pt := pfr.PointToRoot(fr.Width/2, fr.Height/2)
	before := len(app.Root.LayerManager.Layers)
	app.Root.DispatchMouseDown(pt.X, pt.Y, 0)
	app.Root.DispatchMouseUp(pt.X, pt.Y, 0)
	if len(app.Root.LayerManager.Layers) == before {
		t.Fatalf("bound sheet action did not open a layer: before=%d after=%d", before, len(app.Root.LayerManager.Layers))
	}
}
