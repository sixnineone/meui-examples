// Command plugincamera is a PLUG-3 curated-plugin stub: it registers
// the CameraPreview widget under a plugin-specific QML name with a
// sensible default facing, demonstrating how a first-party camera
// plugin would package the PLUG-2 host. Real capture permissions and
// lifecycle remain the host app's job (see widgets.CameraPreview).
package main

import (
	"fmt"
	"os"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/platform"
	"github.com/sixnineone/meui/plugin"
	"github.com/sixnineone/meui/qml"
	"github.com/sixnineone/meui/view"
	"github.com/sixnineone/meui/widgets"
)

type cameraPlugin struct{ plugin.Base }

func init() {
	p := &cameraPlugin{Base: plugin.Base{M: plugin.Manifest{
		ID:         "meui.camera",
		Version:    "0.1.0",
		APIVersion: plugin.APIVersion,
		Widgets:    []string{"CameraView"},
	}}}
	if err := plugin.Register(p); err != nil {
		fmt.Fprintln(os.Stderr, "plugincamera:", err)
	}
	qml.RegisterWidget("CameraView", func() meui.Widget {
		cp := widgets.NewCameraPreview()
		cp.SetFacing(platform.CameraBack)
		return cp
	}, []string{"facing", "placeholder"})
}

func main() {
	plugin.StartAll()
	defer plugin.StopAll()
	if _, err := view.Parse(`Window { width: 320; height: 240 CameraView { width: 320; height: 240 } }`, "", 320, 240); err != nil {
		fmt.Fprintln(os.Stderr, "plugincamera:", err)
		os.Exit(1)
	}
	fmt.Println("plugincamera ok (CameraView parses; wire App.Camera() for live preview)")
}
