package main

// The admin console's contract: the search and role filters project the member list, the
// invite validates before it mutates, and removing a member needs a selection.

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/view"
)

func loadAdmin(t *testing.T) *admin {
	t.Helper()
	scene, err := view.Load("admin.qml", "windows11-dark", 1280, 800)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return wire(scene)
}

func TestSearchAndRoleFilterTheMembers(t *testing.T) {
	a := loadAdmin(t)
	if got := len(a.table.Rows); got != 9 {
		t.Fatalf("unfiltered table has %d rows, want 9", got)
	}

	a.search.SetText("mira")
	a.rebuild()
	if got := len(a.table.Rows); got != 1 {
		t.Fatalf("search 'mira' left %d rows, want 1", got)
	}
	if got := a.table.Cell(0, 0); got == nil || got.Text != "Mira Chen" {
		t.Fatalf("search kept %v, want Mira Chen", got)
	}

	a.search.SetText("")
	a.filterRole = "Viewer"
	a.rebuild()
	if got := len(a.table.Rows); got != 2 {
		t.Fatalf("Viewer has %d rows, want 2", got)
	}

	// The two filters compose: no Admin matches both.
	a.search.SetText("mira")
	a.rebuild()
	if got := len(a.table.Rows); got != 0 {
		t.Fatalf("search and role together left %d rows, want 0", got)
	}
}

func TestInviteValidatesBeforeItAdds(t *testing.T) {
	a := loadAdmin(t)
	before := len(a.all)

	a.openInvite()
	if !a.dialog.Visible() || !a.scrim.Visible() {
		t.Fatal("the invite overlay did not open")
	}

	a.invite.SetText("not-an-email")
	a.sendInvite()
	if len(a.all) != before {
		t.Fatal("an invalid address was added")
	}
	if !a.errMsg.Visible() {
		t.Fatal("the validation message is not visible")
	}

	a.invite.SetText("noor@atlas.dev")
	a.sendInvite()
	if len(a.all) != before+1 {
		t.Fatalf("the invite added %d members, want 1", len(a.all)-before)
	}
	if a.dialog.Visible() {
		t.Fatal("the dialog stayed open after sending")
	}
	if got := a.all[0]; got.email != "noor@atlas.dev" || got.status != "Invited" {
		t.Fatalf("the new member is %+v, want noor invited", got)
	}

	// A duplicate is refused with its own message.
	a.openInvite()
	a.invite.SetText("noor@atlas.dev")
	a.sendInvite()
	if len(a.all) != before+1 {
		t.Fatal("a duplicate address was added")
	}
}

func TestRemovingNeedsASelection(t *testing.T) {
	a := loadAdmin(t)
	before := len(a.all)

	a.removeSelected()
	if len(a.all) != before {
		t.Fatal("removing with no selection changed the list")
	}

	a.table.SelectedRow = 0
	a.inspect(0)
	a.removeSelected()
	if len(a.all) != before-1 {
		t.Fatalf("remove took %d members, want 1", before-len(a.all))
	}
	for _, m := range a.all {
		if m.email == "port@atlas.dev" {
			t.Fatal("the removed member is still in the model")
		}
	}
}

func TestLayoutFillsTheWindowWidth(t *testing.T) {
	load := func(w, h int) (*admin, *view.Scene) {
		scene, err := view.Load("admin.qml", "windows11-dark", w, h)
		if err != nil {
			t.Fatal(err)
		}
		a := wire(scene)
		if w, ok := scene.Root.(*meui.Window); ok {
			w.ValidateLayout()
		}
		return a, scene
	}
	_, narrowScene := load(1024, 768)
	_, wideScene := load(1440, 900)
	nw := narrowScene.Get("membersTable").FrameRect().Width
	ww := wideScene.Get("membersTable").FrameRect().Width
	if nw <= 0 || ww <= 0 {
		t.Fatalf("table widths = %v/%v", nw, ww)
	}
	if ww <= nw {
		t.Fatalf("table did not grow with the window: %v -> %v", nw, ww)
	}
	if got := narrowScene.Get("statusBar").FrameRect().Width; got < 1020 {
		t.Fatalf("status bar width at 1024 = %v", got)
	}
}

func TestFilterPreservesTheSelectedMember(t *testing.T) {
	a := loadAdmin(t)
	a.table.SelectedRow = 1 // Mira Chen
	a.inspect(1)
	a.search.SetText("mira")
	a.rebuild()
	if a.table.SelectedRow != 0 {
		t.Fatalf("selected row = %d, want 0 after filtering to Mira", a.table.SelectedRow)
	}
	if a.detail.Text != "Mira Chen" {
		t.Fatalf("detail = %q, want Mira Chen", a.detail.Text)
	}

	a.search.SetText("ben")
	a.rebuild()
	if a.table.SelectedRow != -1 || a.detail.Text != "Select a member." {
		t.Fatalf("filtering away selection left row=%d detail=%q", a.table.SelectedRow, a.detail.Text)
	}
}
