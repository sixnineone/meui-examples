package phoneapp

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/mobile"
)

func TestAccessibilityTreeOnlyContainsActivePage(t *testing.T) {
	app, err := New(mobile.Android, 390, 844)
	if err != nil {
		t.Fatal(err)
	}
	app.Root.SetFrameRect(graphics.NewRect(0, 0, 390, 844))
	app.Layout()
	app.ShowPage(3) // Kit
	app.Layout()
	nodes := meui.AccessibilityTree(app.Root)
	labels := map[string]bool{}
	for _, n := range nodes {
		labels[n.Label] = true
	}
	if !labels["Bottom sheet"] {
		t.Fatalf("active Kit page missing from %v", labels)
	}
	if labels["Watchlist"] || labels["Create a price alert"] {
		t.Fatalf("inactive Explore page leaked into accessibility tree: %v", labels)
	}
}
