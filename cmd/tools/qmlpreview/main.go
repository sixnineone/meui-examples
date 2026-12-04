// Command qmlpreview runs a QML scene in a real SDL3 window and reloads it
// when the scene or its resources change on disk.
//
// It is the QML/asset half of the hot-reload story: widget state (text, selection,
// scroll, selected tab) is restored across reloads, but Go behaviour registered by
// the application is not preserved. Use it for design iteration; preserving Go
// closures/code is DEV-2.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui-gl/sdl3"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/view"
)

func main() {
	width := flag.Int("w", 1280, "width")
	height := flag.Int("h", 900, "height")
	preset := flag.String("preset", "web-light", "theme preset")
	interval := flag.Duration("interval", 400*time.Millisecond, "poll interval")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: qmlpreview [flags] <scene.qml>")
		os.Exit(2)
	}
	path := flag.Arg(0)

	scene, err := view.Load(path, *preset, *width, *height)
	if err != nil {
		log.Fatal(err)
	}
	root, ok := scene.Root.(*meui.Window)
	if !ok {
		log.Fatalf("qmlpreview: root is %T, want *meui.Window", scene.Root)
	}

	wnd, err := sdl3.NewWindowSized("qmlpreview", int32(*width), int32(*height))
	if err != nil {
		log.Fatal(err)
	}
	wnd.SetContentRect(graphics.NewRect(0, 0, float32(*width), float32(*height)))
	install(wnd, root)
	wnd.Show()
	currentRoot := root

	go watch(path, *interval, func() {
		next, err := view.Load(path, *preset, *width, *height)
		if err != nil {
			log.Printf("[qmlpreview] reload failed: %v", err)
			return
		}
		nr, ok := next.Root.(*meui.Window)
		if !ok {
			log.Printf("[qmlpreview] reload root is %T, want *meui.Window", next.Root)
			return
		}
		wnd.PostTask(func() {
			states := snapshotState(currentRoot)
			install(wnd, nr)
			restoreState(nr, states)
			currentRoot = nr
			wnd.ValidateLayout()
			log.Printf("[qmlpreview] reloaded %s", path)
		})
	})

	sdl3.Start(nil)
}

func install(wnd *sdl3.Window, root *meui.Window) {
	root.SetContentOrigin(0, 0)
	wnd.SetContent(root.AsPanel())
	wnd.SetSink(root)
	wnd.ValidateLayout()
}

// watch polls the scene and the sibling resources directory. It is deliberately
// dependency-free and debounced: a save often produces several stat changes,
// and reloading on each one would fight the editor.
func watch(path string, interval time.Duration, reload func()) {
	if interval <= 0 {
		interval = 400 * time.Millisecond
	}
	last := fingerprint(path)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		next := fingerprint(path)
		if next == last {
			continue
		}
		last = next
		// Give atomic-save/rename a moment to settle, then take one more
		// fingerprint so this change is not immediately reloaded again.
		time.Sleep(75 * time.Millisecond)
		last = fingerprint(path)
		reload()
	}
}

func fingerprint(path string) string {
	var newest int64
	var total int64
	add := func(p string) {
		if info, err := os.Stat(p); err == nil {
			if info.ModTime().UnixNano() > newest {
				newest = info.ModTime().UnixNano()
			}
			total += info.Size()
		}
	}
	add(path)
	dir := filepath.Join(filepath.Dir(path), "resources")
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			add(p)
		}
		return nil
	})
	return fmt.Sprintf("%d:%d", newest, total)
}
