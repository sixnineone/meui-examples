// Command pluginhello is the worked PLUG-1 example: a compile-time
// plugin module that registers a widget with the QML loader and a
// manifest with the plugin registry, then runs a tiny app using it.
//
// Plugins are ordinary Go modules the app imports (blank import or
// explicit Register in init). There is no dynamic loading: Go has
// no stable plugin ABI across toolchains, so versioning is handled
// by the APIVersion handshake in meui/plugin.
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

// helloPlugin is the whole plugin: a manifest, empty lifecycle, and
// a widget registration in init (the idiomatic shape).
type helloPlugin struct{ plugin.Base }

func init() {
	p := &helloPlugin{Base: plugin.Base{M: plugin.Manifest{
		ID:         "example.hello",
		Version:    "1.0.0",
		APIVersion: plugin.APIVersion,
		Widgets:    []string{"HelloBadge"},
	}}}
	if err := plugin.Register(p); err != nil {
		fmt.Fprintln(os.Stderr, "pluginhello:", err)
	}
	qml.RegisterWidget("HelloBadge", func() meui.Widget {
		return widgets.NewLabel()
	}, []string{"text"})
}

func main() {
	plugin.StartAll()
	defer plugin.StopAll()

	ids := plugin.Registered()
	fmt.Println("plugins:", ids)
	if m, ok := plugin.ManifestOf("example.hello"); ok {
		fmt.Printf("example.hello v%s widgets=%v\n", m.Version, m.Widgets)
	}

	// The QML type is registered (see init); a scene naming it parses.
	scene, err := view.Parse(`Window { width: 320; height: 60 HelloBadge { text: "hi" } }`, "", 320, 60)
	if err != nil {
		fmt.Fprintln(os.Stderr, "pluginhello: scene:", err)
		os.Exit(1)
	}
	_ = scene
	fmt.Println("pluginhello ok (HelloBadge parses from QML)")
}
