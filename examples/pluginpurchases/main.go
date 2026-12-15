// Command pluginpurchases is a PLUG-3 curated-plugin stub: a
// purchases panel widget with plugin lifecycle hooks. A real
// purchases plugin would attach the platform billing backend
// (Play Billing / StoreKit) from its Start hook, expose product
// queries behind an interface, and drive widgets like this panel
// with live price/entitlement state. The stub demonstrates the
// registration + lifecycle + widget shape with no billing
// dependency: Buy always reports that no backend is attached.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/graphics"
	"github.com/sixnineone/meui/plugin"
	"github.com/sixnineone/meui/qml"
)

// Product is one purchasable item (stub catalogue).
type Product struct {
	ID    string
	Title string
	Price string
}

// PurchasesPanel is a minimal storefront widget (plugin-owned type).
type PurchasesPanel struct {
	meui.BaseWidget
	Products []Product
	Status   string
	// OnBuy fires when the (stub) buy affordance is activated.
	OnBuy func(productID string)
}

func NewPurchasesPanel() *PurchasesPanel {
	return &PurchasesPanel{
		BaseWidget: *meui.NewBaseWidget(),
		Products: []Product{
			{ID: "coins.small", Title: "Pocket of coins", Price: "$0.99"},
			{ID: "pro.yearly", Title: "Pro — yearly", Price: "$29.99"},
		},
		Status: "no billing backend attached",
	}
}

// Buy reports the stub outcome for a product and updates Status.
func (p *PurchasesPanel) Buy(id string) {
	for _, prod := range p.Products {
		if prod.ID == id {
			p.Status = fmt.Sprintf("unavailable: no billing backend attached (%s)", id)
			break
		}
	}
	if p.OnBuy != nil {
		p.OnBuy(id)
	}
	p.MarkForRedraw()
}

func (p *PurchasesPanel) Paint(c *graphics.Canvas, rect graphics.Rect) {
	if !p.Visible() {
		return
	}
	bg := graphics.NewPaint()
	bg.SetColor(0xFF263238)
	c.DrawRoundedRect(rect, 10, 10, bg)
	fg := graphics.NewPaint()
	fg.SetColor(0xFFFFFFFF)
	f := graphics.SystemFont
	if f == nil {
		return
	}
	y := rect.Y + 22
	for _, prod := range p.Products {
		line := prod.Title + "  ·  " + prod.Price
		c.DrawText(line, rect.X+14, y, f, fg)
		y += 20
	}
	st := graphics.NewPaint()
	st.SetColor(0xFFFFC107)
	status := p.Status
	if status == "" {
		status = "no billing backend attached"
	}
	c.DrawText(status, rect.X+14, rect.Y+rect.Height-12, f, st)
}

// SetBoundProperty implements QML binding for products/status.
func (p *PurchasesPanel) SetBoundProperty(name string, value interface{}) {
	switch name {
	case "status":
		if s, ok := value.(string); ok {
			p.Status = s
		}
	case "products":
		if s, ok := value.(string); ok && s != "" {
			var prods []Product
			for _, part := range strings.Split(s, ",") {
				part = strings.TrimSpace(part)
				if part != "" {
					prods = append(prods, Product{ID: part, Title: part, Price: "—"})
				}
			}
			if len(prods) > 0 {
				p.Products = prods
			}
		}
	}
	p.MarkForRedraw()
}

type purchasesPlugin struct{ plugin.Base }

func (p *purchasesPlugin) Start() error {
	fmt.Println("pluginpurchases: started (stub: no billing backend attached)")
	return nil
}

func (p *purchasesPlugin) Stop() error {
	fmt.Println("pluginpurchases: stopped")
	return nil
}

func init() {
	p := &purchasesPlugin{Base: plugin.Base{M: plugin.Manifest{
		ID:         "meui.purchases",
		Version:    "0.1.0",
		APIVersion: plugin.APIVersion,
		Widgets:    []string{"PurchasesPanel"},
	}}}
	if err := plugin.Register(p); err != nil {
		fmt.Fprintln(os.Stderr, "pluginpurchases:", err)
	}
	qml.RegisterWidget("PurchasesPanel", func() meui.Widget {
		w := NewPurchasesPanel()
		w.SetFrameRect(graphics.Rect{Width: 320, Height: 120})
		return w
	}, []string{"products", "status"})
}

func main() {
	panel := NewPurchasesPanel()
	panel.OnBuy = func(id string) {
		fmt.Println("pluginpurchases: buy requested:", id, "→", panel.Status)
	}
	plugin.StartAll()
	defer plugin.StopAll()
	// Exercise the stub purchase path deterministically.
	panel.Buy("coins.small")
	if !strings.Contains(panel.Status, "no billing backend") {
		fmt.Fprintln(os.Stderr, "pluginpurchases: unexpected status:", panel.Status)
		os.Exit(1)
	}
	fmt.Println("plugins:", plugin.Registered())
	fmt.Println("pluginpurchases ok (PurchasesPanel registered; stub buy path exercised)")
}
