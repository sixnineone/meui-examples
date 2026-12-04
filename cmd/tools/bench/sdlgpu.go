package main

import (
	"fmt"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui-render-sdlgpu"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/view"
)

// benchSDLGPU measures a full clear + paint + present frame on the SDL GPU
// backend. Unlike the GL mode (paint only), this includes texture upload and
// presentation, because that is where the SDL GPU path's cost lives.
func benchSDLGPU(path string, w, h int, preset string, frames, warmup int, buildVersion string) (result, error) {
	d, err := sdlgpu.New(false)
	if err != nil {
		return result{}, err
	}
	win := d.CreateWindow("meui-bench-sdlgpu", int32(w), int32(h))
	if win == nil {
		d.Close()
		return result{}, fmt.Errorf("sdlgpu: create window failed")
	}
	defer func() { d.DestroyWindow(win); d.Close() }()
	if err := d.Claim(win); err != nil {
		return result{}, err
	}
	r, err := sdlgpu.NewRendererForDevice(d, win, w, h)
	if err != nil {
		return result{}, err
	}
	defer r.Close()

	scene, err := view.Load(path, preset, w, h)
	if err != nil {
		return result{}, err
	}
	root, ok := scene.Root.(*meui.Window)
	if !ok {
		return result{}, fmt.Errorf("root is %T, want *meui.Window", scene.Root)
	}
	root.SetFrameRect(graphics.NewRect(0, 0, float32(w), float32(h)))
	root.SetContentOrigin(0, 0)
	root.ValidateLayout()
	c := graphics.NewCanvas(r)
	rect := graphics.NewRect(0, 0, float32(w), float32(h))
	for i := 0; i < warmup; i++ {
		r.Clear(0xFF10141C)
		root.Paint(c, rect)
		if err := r.Present(); err != nil {
			return result{}, err
		}
	}
	samples := make([]time.Duration, 0, frames)
	for i := 0; i < frames; i++ {
		start := time.Now()
		r.Clear(0xFF10141C)
		root.Paint(c, rect)
		if err := r.Present(); err != nil {
			return result{}, err
		}
		samples = append(samples, time.Since(start))
	}
	return summarize(path, "sdlgpu", w, h, warmup, frames, samples, 0, 0, buildVersion), nil
}
