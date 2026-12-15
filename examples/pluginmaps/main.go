// Command pluginmaps is a PLUG-3 curated-plugin stub: it registers
// the MapView widget under a plugin-specific QML name. On Android
// builds with Play Services linked, the generic NativeView host
// instantiates the real MapView; everywhere else the widget shows
// its placeholder (see widgets.MapView).
package main

import (
	"fmt"
	"os"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/plugin"
	"github.com/sixnineone/meui/qml"
	"github.com/sixnineone/meui/view"
	"github.com/sixnineone/meui/widgets"
)

type mapsPlugin struct{ plugin.Base }

func init() {
	p := &mapsPlugin{Base: plugin.Base{M: plugin.Manifest{
		ID:         "meui.maps",
		Version:    "0.1.0",
		APIVersion: plugin.APIVersion,
		Widgets:    []string{"MapSurface"},
	}}}
	if err := plugin.Register(p); err != nil {
		fmt.Fprintln(os.Stderr, "pluginmaps:", err)
	}
	qml.RegisterWidget("MapSurface", func() meui.Widget {
		return widgets.NewMapView()
	}, []string{"placeholder"})
}

func main() {
	plugin.StartAll()
	defer plugin.StopAll()
	if _, err := view.Parse(`Window { width: 320; height: 240 MapSurface { width: 320; height: 240 } }`, "", 320, 240); err != nil {
		fmt.Fprintln(os.Stderr, "pluginmaps:", err)
		os.Exit(1)
	}
	fmt.Println("pluginmaps ok (MapSurface parses; wire App.NativeView() for a live map)")
}
