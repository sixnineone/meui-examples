// Command pluginpush is a PLUG-3 curated-plugin stub: a badge
// widget with plugin lifecycle hooks. A real push plugin would
// register its platform service (FCM/APNs token provider) from its
// Start hook and surface messages through widgets like this badge;
// the stub demonstrates the registration + lifecycle shape with no
// platform dependency.
package main

import (
	"fmt"
	"os"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/plugin"
	"github.com/sixnineone/meui/qml"
)

// PushBadge is a minimal count badge widget (plugin-owned type).
type PushBadge struct {
	meui.BaseWidget
	Count int
	Text  string
}

func (b *PushBadge) Paint(c *graphics.Canvas, rect graphics.Rect) {
	label := b.Text
	if label == "" {
		if b.Count > 0 {
			label = fmt.Sprintf("%d", b.Count)
		} else {
			label = "•"
		}
	}
	p := graphics.NewPaint()
	p.SetColor(graphics.Color(0xFFD32F2F))
	c.DrawCircle(rect.X+rect.Width/2, rect.Y+rect.Height/2, rect.Width/2, p)
	tp := graphics.NewPaint()
	tp.SetColor(graphics.Color(0xFFFFFFFF))
	f := graphics.SystemFont
	tw := f.TextWidth(label)
	c.DrawText(label, rect.X+(rect.Width-tw)/2, rect.Y+rect.Height/2+5, f, tp)
}

type pushPlugin struct{ plugin.Base }

func (p *pushPlugin) Start() error {
	fmt.Println("pluginpush: started (stub: no platform push service attached)")
	return nil
}

func (p *pushPlugin) Stop() error {
	fmt.Println("pluginpush: stopped")
	return nil
}

func init() {
	p := &pushPlugin{Base: plugin.Base{M: plugin.Manifest{
		ID:         "meui.push",
		Version:    "0.1.0",
		APIVersion: plugin.APIVersion,
		Widgets:    []string{"PushBadge"},
	}}}
	if err := plugin.Register(p); err != nil {
		fmt.Fprintln(os.Stderr, "pluginpush:", err)
	}
	qml.RegisterWidget("PushBadge", func() meui.Widget {
		b := &PushBadge{BaseWidget: *meui.NewBaseWidget()}
		b.SetFrameRect(graphics.Rect{Width: 28, Height: 28})
		return b
	}, []string{"count", "text"})
}

func main() {
	plugin.StartAll()
	defer plugin.StopAll()
	ids := plugin.Registered()
	fmt.Println("plugins:", ids)
	fmt.Println("pluginpush ok (PushBadge registered; Start/Stop lifecycle exercised)")
}
