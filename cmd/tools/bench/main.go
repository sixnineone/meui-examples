// Command bench measures MeUI scene paint cost through the software device.
//
// It is deliberately backend-neutral: the same scene and frame loop can later
// run through the GL and SDL GPU devices, and the JSON output is the contract
// used to compare against Flutter Impeller / Skia on identical hardware.
//
//	go run ./cmd/tools/bench -scene examples/parity/parity.qml -frames 120
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"time"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/theme"
	"github.com/sixnineone/meui/view"
)

type stat struct {
	MeanMS float64 `json:"mean_ms"`
	P50MS  float64 `json:"p50_ms"`
	P95MS  float64 `json:"p95_ms"`
	P99MS  float64 `json:"p99_ms"`
	MinMS  float64 `json:"min_ms"`
	MaxMS  float64 `json:"max_ms"`
}

type result struct {
	Scene        string  `json:"scene"`
	Backend      string  `json:"backend"`
	Width        int     `json:"width"`
	Height       int     `json:"height"`
	Warmup       int     `json:"warmup"`
	Frames       int     `json:"frames"`
	Paint        stat    `json:"paint"`
	AllocBytes   float64 `json:"alloc_bytes_per_frame"`
	AllocObjects float64 `json:"alloc_objects_per_frame"`
	GoVersion    string  `json:"go_version"`
	BuildVersion string  `json:"build_version,omitempty"`
}

type report struct {
	Mode    string   `json:"mode"`
	Results []result `json:"results"`
}

func main() {
	var scenes multiFlag
	flag.Var(&scenes, "scene", "QML scene to benchmark (repeatable)")
	frames := flag.Int("frames", 120, "measured frames per scene")
	warmup := flag.Int("warmup", 30, "discarded warmup frames per scene")
	width := flag.Int("w", 1280, "logical width")
	height := flag.Int("h", 900, "logical height")
	preset := flag.String("preset", "web-light", "theme preset before parsing")
	backend := flag.String("backend", "software", "software, gl or sdlgpu")
	jsonPath := flag.String("json", "", "write JSON result to this path")
	baselinePath := flag.String("baseline", "", "compare against an earlier JSON report")
	maxRegression := flag.Float64("max-regression", 5, "fail when p50/p95 regress more than this percent")
	flag.Parse()

	if len(scenes) == 0 {
		scenes = multiFlag{"examples/parity/parity.qml", "examples/mail/mail.qml"}
	}
	if *frames <= 0 {
		fmt.Fprintln(os.Stderr, "bench: -frames must be > 0")
		os.Exit(2)
	}
	if *warmup < 0 {
		*warmup = 0
	}

	buildVersion := ""
	if info, ok := runtimeBuildInfo(); ok {
		buildVersion = info
	}
	var baseline *report
	if *baselinePath != "" {
		b, err := readReport(*baselinePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "bench: baseline: %v\n", err)
			os.Exit(1)
		}
		baseline = &b
	}
	out := report{Mode: *backend}
	for _, path := range scenes {
		var r result
		var err error
		switch *backend {
		case "software":
			r, err = benchScene(path, *width, *height, *preset, *frames, *warmup, buildVersion)
		case "gl":
			if len(scenes) != 1 {
				fmt.Fprintln(os.Stderr, "bench: -backend gl supports one scene per process")
				os.Exit(2)
			}
			r, err = benchGL(path, *width, *height, *preset, *frames, *warmup, buildVersion)
		case "sdlgpu":
			if len(scenes) != 1 {
				fmt.Fprintln(os.Stderr, "bench: -backend sdlgpu supports one scene per process")
				os.Exit(2)
			}
			r, err = benchSDLGPU(path, *width, *height, *preset, *frames, *warmup, buildVersion)
		default:
			fmt.Fprintf(os.Stderr, "bench: unknown backend %q (software, gl or sdlgpu)\n", *backend)
			os.Exit(2)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "bench: %s: %v\n", path, err)
			os.Exit(1)
		}
		out.Results = append(out.Results, r)
		printResult(r)
	}

	regressed := false
	if baseline != nil {
		cmp, reg := compareReports(*baseline, out, *maxRegression)
		printComparisons(cmp)
		regressed = reg
	}

	if *jsonPath != "" {
		b, err := json.MarshalIndent(out, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "bench: json: %v\n", err)
			os.Exit(1)
		}
		if err := os.WriteFile(*jsonPath, append(b, '\n'), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "bench: write %s: %v\n", *jsonPath, err)
			os.Exit(1)
		}
		fmt.Printf("bench: wrote %s\n", *jsonPath)
	}
	if regressed {
		os.Exit(1)
	}
}

func loadScene(path, preset string, w, h int) (*view.Scene, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	src := string(data)
	if strings.Contains(src, "__ROWS__") {
		src = strings.ReplaceAll(src, "__ROWS__", benchRowsQML(200))
	}
	return view.Parse(src, preset, w, h)
}

func benchRowsQML(n int) string {
	var b strings.Builder
	b.WriteString("[")
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `{ id: "row-%03d", title: "Row %03d — parity item", subtitle: "subtitle for row %03d", value: "%d" }`, i, i, i, i%97)
	}
	b.WriteString("]")
	return b.String()
}

func benchScene(path string, w, h int, preset string, frames, warmup int, buildVersion string) (result, error) {
	scene, err := loadScene(path, preset, w, h)
	if err != nil {
		return result{}, err
	}
	root := scene.Root
	root.SetFrameRect(graphics.NewRect(0, 0, float32(w), float32(h)))
	if v, ok := root.(interface{ ValidateLayout() }); ok {
		v.ValidateLayout()
	}

	canvas, _ := graphics.NewSoftwareCanvas(w, h)
	bg := uint32(theme.DefaultTheme.Background)
	rect := graphics.NewRect(0, 0, float32(w), float32(h))

	// Warm caches, glyph atlases and the layout tree before measuring.
	for i := 0; i < warmup; i++ {
		canvas.Clear(bg)
		root.Paint(canvas, rect)
	}
	if warmup > 0 {
		runtime.GC()
	}

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	samples := make([]time.Duration, 0, frames)
	for i := 0; i < frames; i++ {
		frameStart := time.Now()
		canvas.Clear(bg)
		root.Paint(canvas, rect)
		samples = append(samples, time.Since(frameStart))
	}
	runtime.ReadMemStats(&after)

	return summarize(path, "software", w, h, warmup, frames, samples, float64(after.TotalAlloc-before.TotalAlloc)/float64(frames), float64(after.Mallocs-before.Mallocs)/float64(frames), buildVersion), nil
}

func summarize(path, backend string, w, h, warmup, frames int, samples []time.Duration, allocBytes, allocObjects float64, buildVersion string) result {
	sort.Slice(samples, func(i, j int) bool { return samples[i] < samples[j] })
	ms := func(d time.Duration) float64 { return float64(d.Nanoseconds()) / 1e6 }
	total := time.Duration(0)
	for _, d := range samples {
		total += d
	}
	mean := 0.0
	if len(samples) > 0 {
		mean = float64(total.Nanoseconds()) / float64(len(samples)) / 1e6
	}
	at := func(p float64) float64 {
		if len(samples) == 0 {
			return 0
		}
		idx := int(p * float64(len(samples)-1))
		return ms(samples[idx])
	}
	st := stat{MeanMS: mean, P50MS: at(0.50), P95MS: at(0.95), P99MS: at(0.99)}
	if len(samples) > 0 {
		st.MinMS, st.MaxMS = ms(samples[0]), ms(samples[len(samples)-1])
	}
	return result{
		Scene: path, Backend: backend, Width: w, Height: h, Warmup: warmup, Frames: frames,
		Paint: st, AllocBytes: allocBytes, AllocObjects: allocObjects,
		GoVersion: runtime.Version(), BuildVersion: buildVersion,
	}
}

type comparison struct {
	Scene      string
	Backend    string
	Metric     string
	BaselineMS float64
	CurrentMS  float64
	DeltaPct   float64
	Regressed  bool
}

func readReport(path string) (report, error) {
	var r report
	data, err := os.ReadFile(path)
	if err != nil {
		return r, err
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return r, err
	}
	return r, nil
}

// compareReports matches scenes by path and compares paint p50/p95. A missing
// baseline scene is skipped rather than treated as a regression.
func compareReports(base, cur report, maxPct float64) ([]comparison, bool) {
	byScene := make(map[string]result, len(base.Results))
	for _, r := range base.Results {
		byScene[r.Scene] = r
	}
	var out []comparison
	regressed := false
	for _, c := range cur.Results {
		b, ok := byScene[c.Scene]
		if !ok || b.Paint.P50MS <= 0 {
			continue
		}
		for _, m := range []struct {
			name string
			b, c float64
		}{
			{"p50", b.Paint.P50MS, c.Paint.P50MS},
			{"p95", b.Paint.P95MS, c.Paint.P95MS},
		} {
			delta := (m.c - m.b) / m.b * 100
			reg := delta > maxPct
			if reg {
				regressed = true
			}
			out = append(out, comparison{
				Scene: c.Scene, Backend: c.Backend, Metric: m.name,
				BaselineMS: m.b, CurrentMS: m.c, DeltaPct: delta, Regressed: reg,
			})
		}
	}
	return out, regressed
}

func printComparisons(cmp []comparison) {
	if len(cmp) == 0 {
		fmt.Println("bench: no matching baseline scenes")
		return
	}
	for _, c := range cmp {
		mark := ""
		if c.Regressed {
			mark = " REGRESSED"
		}
		fmt.Printf("%-34s %-8s %s %8.2fms -> %8.2fms  %+6.1f%%%s\n",
			short(c.Scene), c.Backend, c.Metric, c.BaselineMS, c.CurrentMS, c.DeltaPct, mark)
	}
}

func printResult(r result) {
	fmt.Printf("%-34s %4dx%-4d  paint p50 %.3fms p95 %.3fms p99 %.3fms  alloc %.0f B/frame\n",
		short(r.Scene), r.Width, r.Height, r.Paint.P50MS, r.Paint.P95MS, r.Paint.P99MS, r.AllocBytes)
}

func short(p string) string {
	p = strings.TrimPrefix(p, "./")
	if len(p) <= 34 {
		return p
	}
	return "…" + p[len(p)-33:]
}

type multiFlag []string

func (m *multiFlag) String() string { return strings.Join(*m, ",") }
func (m *multiFlag) Set(s string) error {
	*m = append(*m, s)
	return nil
}

func runtimeBuildInfo() (string, bool) {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return "", false
	}
	if bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version, true
	}
	return bi.Main.Path, true
}
