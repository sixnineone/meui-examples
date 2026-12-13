// PerfBench — MeUI twin of the Flutter parity scene.
//
//	go run ./examples/perfbench                 # interactive (vsync/pacer per env)
//	go run ./examples/perfbench -seconds 10     # measure 10s, print JSON, exit
//	go run ./examples/perfbench -seconds 10 -uncapped
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"runtime"
	"runtime/pprof"
	"sort"
	"strings"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui-gl/sdl3"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/view"
	"github.com/sixnineone/meui/widgets"
)

//go:generate true

func rowsQML(n int) string {
	var b strings.Builder
	b.WriteString("[")
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteString(",\n")
		}
		fmt.Fprintf(&b, `{ id: "row-%03d", title: "Row %03d — parity item", subtitle: "subtitle for row %03d", value: "%d" }`, i, i, i, i%97)
	}
	b.WriteString("]")
	return b.String()
}

type frameStat struct {
	MeanMS float64 `json:"mean_ms"`
	P50MS  float64 `json:"p50_ms"`
	P95MS  float64 `json:"p95_ms"`
	P99MS  float64 `json:"p99_ms"`
	MinMS  float64 `json:"min_ms"`
	MaxMS  float64 `json:"max_ms"`
	FPS    float64 `json:"fps"`
	Frames int     `json:"frames"`
}

type report struct {
	Engine    string    `json:"engine"`
	Backend   string    `json:"backend"`
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	Seconds   float64   `json:"seconds"`
	Uncapped  bool      `json:"uncapped"`
	Wall      frameStat `json:"wall_frame"`
	PaintMean float64   `json:"paint_mean_ms,omitempty"`
	Note      string    `json:"note,omitempty"`
}

func summarize(name string, durs []time.Duration) frameStat {
	if len(durs) == 0 {
		return frameStat{}
	}
	sorted := append([]time.Duration(nil), durs...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	ms := func(d time.Duration) float64 { return float64(d.Nanoseconds()) / 1e6 }
	var total time.Duration
	for _, d := range sorted {
		total += d
	}
	mean := float64(total.Nanoseconds()) / float64(len(sorted)) / 1e6
	at := func(p float64) float64 {
		idx := int(p * float64(len(sorted)-1))
		return ms(sorted[idx])
	}
	fps := 0.0
	if mean > 0 {
		fps = 1000.0 / mean
	}
	return frameStat{MeanMS: mean, P50MS: at(0.50), P95MS: at(0.95), P99MS: at(0.99), MinMS: ms(sorted[0]), MaxMS: ms(sorted[len(sorted)-1]), FPS: fps, Frames: len(sorted)}
}

// timedContent wraps the window panel and times its Paint call.
type timedContent struct {
	inner  platform.Drawable
	onDone func(completed bool)
	start  time.Time
	paint  []time.Duration
	frames int
}

func (t *timedContent) Paint(c *graphics.Canvas, r graphics.Rect) {
	s := time.Now()
	t.inner.Paint(c, r)
	d := time.Since(s)
	t.paint = append(t.paint, d)
	t.frames++
}

func main() {
	seconds := flag.Float64("seconds", 0, "if >0, run this many seconds then print JSON and exit")
	uncapped := flag.Bool("uncapped", false, "disable the 60Hz pacer (MEUI_FPS=0 semantics)")
	vsync := flag.Bool("vsync", false, "request GL swap interval 1")
	width := flag.Int("w", 1280, "width")
	height := flag.Int("h", 900, "height")
	out := flag.String("json", "", "write JSON report here")
	shot := flag.String("shot", "", "render first frame to PNG and exit")
	cpuprofile := flag.String("cpuprofile", "", "write CPU profile (pprof) to this path")
	memprofile := flag.String("memprofile", "", "write heap profile (pprof) to this path")
	flag.Parse()

	if *cpuprofile != "" {
		f, err := os.Create(*cpuprofile)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer f.Close()
		if err := pprof.StartCPUProfile(f); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer pprof.StopCPUProfile()
	}
	defer func() {
		if *memprofile != "" {
			f, err := os.Create(*memprofile)
			if err == nil {
				runtime.GC()
				_ = pprof.WriteHeapProfile(f)
				f.Close()
			}
		}
	}()

	if *uncapped {
		_ = os.Setenv("MEUI_FPS", "0")
	}
	if *vsync {
		_ = os.Setenv("MEUI_VSYNC", "1")
	}

	raw, err := os.ReadFile("examples/perfbench/perfbench.qml")
	if err != nil {
		// Allow running from the example dir.
		raw, err = os.ReadFile("perfbench.qml")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	qml := strings.ReplaceAll(string(raw), "__ROWS__", rowsQML(200))
	scene, err := view.Parse(qml, "web-light", *width, *height)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	root, ok := scene.Root.(*meui.Window)
	if !ok {
		fmt.Fprintf(os.Stderr, "root is %T\n", scene.Root)
		os.Exit(1)
	}
	root.SetFrameRect(graphics.NewRect(0, 0, float32(*width), float32(*height)))

	if *shot != "" {
		if err := scene.Shot(*width, *height, *shot); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("wrote %s\n", *shot)
		return
	}

	app := meui.NewApp(sdl3.NewApp(), meui.AppOptions{Title: "meui perfbench"})
	wnd, err := app.AddWindow(root, meui.WindowOptions{
		Title: "meui perfbench",
		Size:  graphics.NewSize(float32(*width), float32(*height)),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	moveBox, _ := scene.Get("moveBox").(*meui.Panel)
	barFill, _ := scene.Get("barFill").(*meui.Panel)

	var frameN int
	var t0 time.Time
	var wall []time.Duration
	var last time.Time
	running := true

	// Wrap content to time paints (workaround: sdl3 window content is the
	// window panel; measure via our own loop below instead).
	_ = wnd

	var tick func()
	tick = func() {
		if !running {
			return
		}
		now := time.Now()
		if t0.IsZero() {
			t0 = now
		}
		if !last.IsZero() && *seconds > 0 {
			wall = append(wall, now.Sub(last))
		}
		last = now
		frameN++
		phase := float64(frameN) * 0.045
		if moveBox != nil {
			x := 40 + (math.Sin(phase)*0.5+0.5)*640
			moveBox.SetFrameRect(graphics.NewRect(float32(x), 52, 72, 64))
		}
		if barFill != nil {
			w := 20 + (math.Sin(phase*0.7)*0.5+0.5)*700
			barFill.SetFrameRect(graphics.NewRect(20, 128, float32(w), 6))
		}
		scene.SetText("frameTxt", fmt.Sprintf("frame %d", frameN))
		root.MarkForRedraw()
		if *seconds > 0 && now.Sub(t0) >= time.Duration(*seconds*float64(time.Second)) {
			running = false
			rep := report{
				Engine: "meui", Backend: "gl", Width: *width, Height: *height,
				Seconds: *seconds, Uncapped: *uncapped, Wall: summarize("wall", wall),
				Note: "wall frame = callback-to-callback interval incl. paint+swap",
			}
			b, _ := json.MarshalIndent(rep, "", "  ")
			fmt.Println(string(b))
			if *out != "" {
				_ = os.WriteFile(*out, append(b, '\n'), 0o644)
			}
			app.Quit()
			return
		}
		platform.InvokeTaskAfter(tick, time.Millisecond)
	}
	platform.InvokeTaskAfter(tick, time.Millisecond)

	// HUD update inside the same tick is enough; fps text updates each frame.
	go func() {
		for {
			time.Sleep(500 * time.Millisecond)
			if !running {
				return
			}
			if len(wall) >= 20 {
				recent := wall[len(wall)-20:]
				var tot time.Duration
				for _, d := range recent {
					tot += d
				}
				fps := 1000.0 / (float64(tot.Nanoseconds()) / float64(len(recent)) / 1e6)
				scene.SetText("fpsHud", fmt.Sprintf("fps %.1f", fps))
			}
		}
	}()

	// Keep widgets import referenced (Scene.Get types above use it indirectly
	// via type assertions elsewhere in this file's history).
	_ = widgets.NewLabel

	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
