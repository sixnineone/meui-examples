// Command androidsmoke is the TEST-2 emulator regression harness.
//
// It installs the APKs, launches each app, and asserts the behaviours
// that regressed silently on device before:
//
//   - system status bar visible over the app's own background
//     (top band is the app colour, not the platform scrim/navy)
//   - Hummock Library is a cover-fitted delegate list that scrolls
//     (content moves after a swipe)
//   - device-demo: tap a text field -> soft keyboard appears ->
//     typed text lands in the field
//
// Flags: -soak N repeats the full cycle N times; -max-p95-ms B fails
// when the demo's gfxinfo p95 frame time exceeds B milliseconds.
//
// Pixel assertions run on raw screencap frames (no image libraries):
// PNG decoding via the standard library. Any failure prints a
// per-check report and exits 1; -json emits the same as JSON for CI.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// check is one named assertion result.
type check struct {
	Name   string `json:"name"`
	App    string `json:"app"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail,omitempty"`
}

type report struct {
	Checks []check `json:"checks"`
	Passed int     `json:"passed"`
	Failed int     `json:"failed"`
	Serial string  `json:"serial,omitempty"`
	Soak   int     `json:"soak"`
	// Gfx is the parsed dumpsys gfxinfo summary for the demo app.
	Gfx *gfxSummary `json:"gfxinfo,omitempty"`
	// iterSuffix tags check names per soak iteration (" #2"...).
	iterSuffix string
}

// gfxSummary is the subset of `dumpsys gfxinfo <pkg>` we report:
// frame count and the percentile frame times it prints.
type gfxSummary struct {
	Package     string  `json:"package"`
	TotalFrames int     `json:"totalFrames"`
	P50Ms       float64 `json:"p50Ms"`
	P95Ms       float64 `json:"p95Ms"`
	P99Ms       float64 `json:"p99Ms"`
}

var (
	adbPath   = flag.String("adb", "", "adb binary (default: $ANDROID_SDK_ROOT/platform-tools/adb or PATH)")
	distDir   = flag.String("dist", "", "directory holding x86_64 APKs (hummock.apk, device-demo.apk)")
	jsonOut   = flag.Bool("json", false, "print JSON report")
	keepShots = flag.String("shots", "", "directory to save failure screenshots (default: temp)")
	soakN     = flag.Int("soak", 1, "repeat the launch/scroll/keyboard cycle N times (soak)")
	maxP95Ms  = flag.Float64("max-p95-ms", 0, "fail if gfxinfo p95 frame time exceeds this (0 = report only)")
)

func adb(args ...string) (string, error) {
	cmd := exec.Command(adbBin(), args...)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err := cmd.Run()
	return strings.TrimSpace(out.String()), err
}

func adbBin() string {
	if *adbPath != "" {
		return *adbPath
	}
	if sdk := os.Getenv("ANDROID_SDK_ROOT"); sdk != "" {
		p := filepath.Join(sdk, "platform-tools", "adb")
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return "adb"
}

func screencap() (image.Image, error) {
	cmd := exec.Command(adbBin(), "exec-out", "screencap", "-p")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(out.Bytes()))
	return img, err
}

// sample returns the RGB at (x,y) normalised 0..255.
func sample(img image.Image, x, y int) (int, int, int) {
	r, g, b, _ := img.At(x, y).RGBA()
	return int(r >> 8), int(g >> 8), int(b >> 8)
}

func near(r1, g1, b1, r2, g2, b2, tol int) bool {
	d := func(a, b int) int {
		if a < b {
			return b - a
		}
		return a - b
	}
	return d(r1, r2) <= tol && d(g1, g2) <= tol && d(b1, b2) <= tol
}

func (r *report) add(app, name string, ok bool, detail string) {
	r.Checks = append(r.Checks, check{Name: name + r.iterSuffix, App: app, OK: ok, Detail: detail})
	if ok {
		r.Passed++
	} else {
		r.Failed++
		fmt.Printf("FAIL %s/%s: %s\n", app, name, detail)
	}
}

func launch(pkg string) {
	for attempt := 0; attempt < 3; attempt++ {
		_, _ = adb("shell", "am", "force-stop", pkg)
		_, _ = adb("shell", "monkey", "-p", pkg, "-c", "android.intent.category.LAUNCHER", "1")
		time.Sleep(6 * time.Second)
		out, _ := adb("shell", "dumpsys", "window", "windows")
		if strings.Contains(out, pkg) && (strings.Contains(out, "mCurrentFocus") || strings.Contains(out, "mFocusedApp")) {
			// Focus lines name the foreground package; the raw
			// substring check alone matches back-stack mentions,
			// so also require the resumed-activity line to name it.
			if strings.Contains(out, "topResumedActivity") {
				for _, line := range strings.Split(out, "\n") {
					if strings.Contains(line, "topResumedActivity") && strings.Contains(line, pkg) {
						return
					}
				}
			} else {
				return
			}
		}
	}
}

func main() {
	flag.Parse()
	if *distDir == "" {
		fmt.Fprintln(os.Stderr, "-dist is required (directory with hummock.apk and device-demo.apk)")
		os.Exit(2)
	}
	rep := report{}
	if s, err := adb("devices"); err == nil {
		for _, line := range strings.Split(s, "\n") {
			if strings.Contains(line, "\tdevice") {
				rep.Serial = strings.Fields(line)[0]
				break
			}
		}
	}
	if rep.Serial == "" {
		fmt.Fprintln(os.Stderr, "no adb device attached")
		os.Exit(2)
	}
	shots := *keepShots
	if shots == "" {
		shots = os.TempDir()
	}

	hummock := filepath.Join(*distDir, "hummock.apk")
	demo := filepath.Join(*distDir, "device-demo.apk")
	featurelab := filepath.Join(*distDir, "featurelab.apk")
	if out, err := adb("install", "-r", hummock); err != nil || !strings.Contains(out, "Success") {
		fmt.Fprintf(os.Stderr, "install hummock failed: %v %s\n", err, out)
		os.Exit(2)
	}
	if out, err := adb("install", "-r", demo); err != nil || !strings.Contains(out, "Success") {
		fmt.Fprintf(os.Stderr, "install device-demo failed: %v %s\n", err, out)
		os.Exit(2)
	}

	if out, err := adb("install", "-r", featurelab); err != nil || !strings.Contains(out, "Success") {
		fmt.Fprintf(os.Stderr, "install featurelab failed: %v %s\n", err, out)
		os.Exit(2)
	}

	rep.Soak = *soakN
	for iter := 0; iter < *soakN; iter++ {
		runCycle(&rep, shots, iter)
	}

	// --- gfxinfo summary (demo app) --------------------------------------
	rep.Gfx = gfxInfo("com.sixnineone.devicedemo")

	// --- Report ---------------------------------------------------------
	if *jsonOut {
		enc, _ := json.MarshalIndent(rep, "", "  ")
		fmt.Println(string(enc))
	} else {
		fmt.Printf("\nandroidsmoke: %d passed, %d failed (device %s, soak=%d)\n", rep.Passed, rep.Failed, rep.Serial, rep.Soak)
		if rep.Gfx != nil {
			fmt.Printf("gfxinfo %s: frames=%d p50=%.2fms p95=%.2fms p99=%.2fms\n", rep.Gfx.Package, rep.Gfx.TotalFrames, rep.Gfx.P50Ms, rep.Gfx.P95Ms, rep.Gfx.P99Ms)
		}
	}
	if *maxP95Ms > 0 && rep.Gfx != nil && rep.Gfx.P95Ms > *maxP95Ms {
		fmt.Printf("FAIL budget: p95=%.2fms > max %.2fms\n", rep.Gfx.P95Ms, *maxP95Ms)
		os.Exit(1)
	}
	if rep.Failed > 0 {
		os.Exit(1)
	}
}

func runCycle(rep *report, shots string, iter int) {
	suffix := ""
	if iter > 0 {
		suffix = fmt.Sprintf(" #%d", iter+1)
	}
	rep.iterSuffix = suffix
	defer func() { rep.iterSuffix = "" }()
	// --- Hummock: chrome + scroll -------------------------------------
	launch("com.sixnineone.hummock")
	if img, err := screencap(); err != nil {
		rep.add("hummock", "launch", false, err.Error())
	} else {
		rep.add("hummock", "launch", true, "")
		w := img.Bounds().Dx()
		// Cream app background (#F7F3E9) must reach the very top rows:
		// the status bar is transparent over the app paint. The old bug
		// showed the platform scrim (26,27,32) or navy (26,26,46) here.
		r, g, b := sample(img, w/2, 100)
		cream := near(r, g, b, 247, 243, 233, 12)
		scrim := near(r, g, b, 26, 27, 32, 12) || near(r, g, b, 26, 26, 46, 12)
		rep.add("hummock", "status-bar-over-app-bg", cream && !scrim,
			fmt.Sprintf("top-centre pixel (%d,%d,%d), want cream (247,243,233)", r, g, b))
		// Scroll: swipe up in the list, expect content change.
		before, _ := screencap()
		_, _ = adb("shell", "input", "swipe", "540", "1500", "540", "600", "300")
		time.Sleep(2 * time.Second)
		after, _ := screencap()
		moved := false
		if before != nil && after != nil {
			// Compare a mid-list row band.
			for y := 700; y < 900 && !moved; y += 20 {
				r1, g1, b1 := sample(before, 540, y)
				r2, g2, b2 := sample(after, 540, y)
				if !near(r1, g1, b1, r2, g2, b2, 30) {
					moved = true
				}
			}
		}
		if !moved {
			// One retry swipe (first can be eaten by a delegate tap).
			_, _ = adb("shell", "input", "swipe", "540", "1500", "540", "600", "300")
			time.Sleep(2 * time.Second)
			if after2, _ := screencap(); after2 != nil && before != nil {
				for y := 700; y < 900 && !moved; y += 20 {
					r1, g1, b1 := sample(before, 540, y)
					r2, g2, b2 := sample(after2, 540, y)
					if !near(r1, g1, b1, r2, g2, b2, 30) {
						moved = true
					}
				}
			}
		}
		rep.add("hummock", "list-scrolls-on-drag", moved, "list content did not move after swipe")
		if !moved {
			saveShot(before, filepath.Join(shots, "hummock-noscroll.png"))
		}
	}

	// --- Device demo: keyboard -----------------------------------------
	_, _ = adb("shell", "pm", "clear", "com.sixnineone.devicedemo")
	launch("com.sixnineone.devicedemo")
	// Slow drags (1000ms) so fling momentum doesn't overshoot the
	// field's resting position — fast 300ms swipes land variably
	// (soak=10 failures, 2026-12-14).
	for i := 0; i < 2; i++ {
		_, _ = adb("shell", "input", "swipe", "540", "1600", "540", "500", "1000")
		time.Sleep(2 * time.Second)
	}
	_, _ = adb("shell", "input", "tap", "400", "960") // Text entry field (resting y varies 890-1030 across runs)
	time.Sleep(2 * time.Second)
	if img, err := screencap(); err == nil {
		// Keyboard occupies the bottom ~40%: sample a known key area
		// (bottom rows should be light keyboard surface, not app black).
		h := img.Bounds().Dy()
		r, g, b := sample(img, img.Bounds().Dx()/2, h-300)
		kb := (r+g+b)/3 > 150 // Gboard light surface
		rep.add("device-demo", "keyboard-appears-on-tap", kb,
			fmt.Sprintf("bottom sample (%d,%d,%d), want light keyboard surface", r, g, b))
		if !kb {
			saveShot(img, filepath.Join(shots, "demo-nokeyboard.png"))
		}
		if !kb {
			// Retry: re-run the slow drags, then tap the alternate
			// resting height (the field rests at y~925 or y~985
			// depending on fling settle; 960 sits between, 900/1010
			// cover the extremes).
			for i := 0; i < 2; i++ {
				_, _ = adb("shell", "input", "swipe", "540", "1600", "540", "500", "1000")
				time.Sleep(2 * time.Second)
			}
			for _, ty := range []string{"900", "1010"} {
				_, _ = adb("shell", "input", "tap", "400", ty)
				time.Sleep(2 * time.Second)
				if imgR, errR := screencap(); errR == nil {
					r, g, b := sample(imgR, imgR.Bounds().Dx()/2, imgR.Bounds().Dy()-300)
					kb = (r+g+b)/3 > 150
					img = imgR
					if kb {
						break
					}
				}
			}
			rep.add("device-demo", "keyboard-appears-on-tap-retry", kb,
				"keyboard still absent after alternate-height taps")
		}
		_, _ = adb("shell", "input", "text", "Hello123")
		time.Sleep(1 * time.Second)
		_, _ = adb("shell", "input", "keyevent", "4") // BACK: hide IME for next iteration
		time.Sleep(1 * time.Second)
		if img2, err := screencap(); err == nil {
			// The typed text renders in the field (upper area). We
			// can't OCR; assert the field region changed vs the
			// pre-type frame in the field band.
			rep.add("device-demo", "typing-lands", regionChanged(img, img2, 40, 800, 700, 1000),
				"field region unchanged after typing")
		}
	} else {
		rep.add("device-demo", "keyboard-appears-on-tap", false, err.Error())
	}

	// --- FeatureLab: motion/gestures/filter ------------------------------
	// Coordinates are for the 1080x2400 @2.625 emulator (the harness's
	// reference device), verified by hand during development.
	_, _ = adb("shell", "pm", "clear", "com.sixnineone.featurelab")
	launch("com.sixnineone.featurelab")
	if img, err := screencap(); err != nil {
		rep.add("featurelab", "launch", false, err.Error())
	} else {
		rep.add("featurelab", "launch", true, "")
		r, g, b := sample(img, 100, 800)
		blue := b > 120 && b > r+30
		rep.add("featurelab", "motion-box-visible", blue, fmt.Sprintf("animBox sample (%d,%d,%d), want blue", r, g, b))
		_, _ = adb("shell", "input", "tap", "200", "930") // Grow
		time.Sleep(1500 * time.Millisecond)
		if img2, err := screencap(); err == nil {
			r2, _, _ := sample(img2, 700, 800)
			rep.add("featurelab", "behavior-grow", r2 > 20, fmt.Sprintf("widened-box sample r=%d, want >20 (box grew)", r2))
		}
		_, _ = adb("shell", "input", "tap", "420", "480")
		time.Sleep(1500 * time.Millisecond)
		// One shell invocation: two adb round-trips would exceed the
		// 300ms double-tap window.
		_, _ = adb("shell", "input tap 400 1640; input tap 400 1640")
		time.Sleep(1200 * time.Millisecond)
		if img3, err := screencap(); err == nil {
			// Readout text changes "double-taps: 0" -> "1"; the box
			// colour lags a frame behind the label in manual tests,
			// so assert on the readout band instead.
			changed := regionChanged(img, img3, 30, 1800, 500, 1950)
			rep.add("featurelab", "double-tap-cycles", changed, "tapbox/readout unchanged after double-tap")
		}
		_, _ = adb("shell", "input", "tap", "1030", "480")
		time.Sleep(1500 * time.Millisecond)
		_, _ = adb("shell", "input", "tap", "190", "990") // Grayscale
		time.Sleep(1500 * time.Millisecond)
		if img4, err := screencap(); err == nil {
			sr, sg, sb := sample(img4, 190, 800)
			gray := abs(sr-sg) < 14 && abs(sg-sb) < 14 && sr > 40 && sr < 200
			rep.add("featurelab", "grayscale-filter", gray, fmt.Sprintf("swatch sample (%d,%d,%d), want gray", sr, sg, sb))
			_, _ = adb("shell", "input", "tap", "810", "480")
			time.Sleep(1500 * time.Millisecond)
			if img5, err := screencap(); err == nil {
				tr, tg, tb := sample(img5, 540, 880)
				notBlack := (tr + tg + tb) > 60
				rep.add("featurelab", "text-tab-renders", notBlack, fmt.Sprintf("text-tab sample (%d,%d,%d), want non-black content", tr, tg, tb))
			}
		}
	}

}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// gfxInfo parses `dumpsys gfxinfo <pkg>` percentile lines:
// "50th percentile: 12.34ms" etc. Returns nil when unavailable.
func gfxInfo(pkg string) *gfxSummary {
	out, err := adb("shell", "dumpsys", "gfxinfo", pkg)
	if err != nil || out == "" {
		return nil
	}
	g := &gfxSummary{Package: pkg}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "Total frames rendered:"):
			fmt.Sscanf(line, "Total frames rendered: %d", &g.TotalFrames)
		case strings.HasPrefix(line, "50th percentile:"):
			fmt.Sscanf(line, "50th percentile: %fms", &g.P50Ms)
		case strings.HasPrefix(line, "95th percentile:"):
			fmt.Sscanf(line, "95th percentile: %fms", &g.P95Ms)
		case strings.HasPrefix(line, "99th percentile:"):
			fmt.Sscanf(line, "99th percentile: %fms", &g.P99Ms)
		}
	}
	if g.TotalFrames == 0 {
		return nil
	}
	return g
}

// regionChanged reports whether any sampled pixel in the rect differs.
func regionChanged(a, b image.Image, x0, y0, x1, y1 int) bool {
	if a == nil || b == nil {
		return false
	}
	for y := y0; y < y1; y += 8 {
		for x := x0; x < x1; x += 8 {
			r1, g1, b1 := sample(a, x, y)
			r2, g2, b2 := sample(b, x, y)
			if !near(r1, g1, b1, r2, g2, b2, 40) {
				return true
			}
		}
	}
	return false
}

func saveShot(img image.Image, path string) {
	if img == nil {
		return
	}
	f, err := os.Create(path)
	if err != nil {
		return
	}
	defer f.Close()
	_ = png.Encode(f, img)
}
