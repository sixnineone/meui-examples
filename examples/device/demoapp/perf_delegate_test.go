package demoapp

import (
	"testing"

	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/widgets"
)

func TestPerfPageUsesDelegateListView(t *testing.T) {
	d, err := New()
	if err != nil {
		t.Fatal(err)
	}
	d.Root.SetFrameRect(graphics.NewRect(0, 0, 390, 844))
	d.Root.SetTouchProfile(true)
	d.ShowPage(5)
	d.Root.ValidateLayout()
	d.Root.Paint(graphics.NewCanvas(graphics.NewTestDevice(390, 844)), graphics.NewRect(0, 0, 390, 844))

	lv, ok := d.reg.Get("perfList").(*widgets.DelegateListView)
	if !ok {
		t.Fatalf("perfList = %T, want *widgets.DelegateListView", d.reg.Get("perfList"))
	}
	if len(lv.Children()) == 0 {
		t.Fatal("delegate list built no visible rows")
	}
}
