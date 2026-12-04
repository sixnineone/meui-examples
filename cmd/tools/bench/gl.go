package main

import (
	"fmt"
	"os"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui-gl/sdl3"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/view"
)

// timedDrawable measures the toolkit paint section inside the real SDL/GL
// frame. Clear, flush and swap are outside this measurement, matching the
// software result's definition (tree paint only).
type timedDrawable struct {
	inner  platform.Drawable
	warmup int
	frames int
	done   chan struct{}
	times  []time.Duration
	seen   int
}

func (d *timedDrawable) Paint(c *graphics.Canvas, r graphics.Rect) {
	start := time.Now()
	d.inner.Paint(c, r)
	d.seen++
	if d.seen > d.warmup && len(d.times) < d.frames {
		d.times = append(d.times, time.Since(start))
		if len(d.times) == d.frames {
			close(d.done)
		}
	}
}

func benchGL(path string, w, h int, preset string, frames, warmup int, buildVersion string) (result, error) {
	scene, err := view.Load(path, preset, w, h)
	if err != nil {
		return result{}, err
	}
	root, ok := scene.Root.(*meui.Window)
	if !ok {
		return result{}, fmt.Errorf("root is %T, want *meui.Window", scene.Root)
	}
	wnd, err := sdl3.NewWindowSized("meui-bench", int32(w), int32(h))
	if err != nil {
		return result{}, err
	}
	wnd.SetContentRect(graphics.NewRect(0, 0, float32(w), float32(h)))
	root.SetContentOrigin(0, 0)
	td := &timedDrawable{inner: root.AsPanel(), warmup: warmup, frames: frames, done: make(chan struct{}), times: make([]time.Duration, 0, frames)}
	wnd.SetContent(td)
	wnd.SetSink(root)
	wnd.ValidateLayout()
	wnd.Show()

	// The real loop is paced by default. A benchmark wants one frame after
	// another, without sleeping away the measurement.
	oldFPS, hadFPS := os.LookupEnv("MEUI_FPS")
	if err := os.Setenv("MEUI_FPS", "0"); err != nil {
		return result{}, err
	}
	defer func() {
		if hadFPS {
			_ = os.Setenv("MEUI_FPS", oldFPS)
		} else {
			_ = os.Unsetenv("MEUI_FPS")
		}
	}()

	go func() {
		<-td.done
		wnd.PostTask(func() { wnd.Close() })
	}()
	sdl3.Start(nil)
	select {
	case <-td.done:
	default:
		return result{}, fmt.Errorf("window closed before %d measured frames", frames)
	}

	samples := td.times
	if len(samples) != frames {
		return result{}, fmt.Errorf("measured %d frames, want %d", len(samples), frames)
	}
	return summarize(path, "gl", w, h, warmup, frames, samples, 0, 0, buildVersion), nil
}
