package main

import (
	"testing"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/widgets"
)

type stateWidget struct {
	meui.BaseWidget
	value int
}

func (w *stateWidget) SaveState() any { return w.value }
func (w *stateWidget) RestoreState(v any) bool {
	n, ok := v.(int)
	if !ok {
		return false
	}
	w.value = n
	return true
}

func TestSnapshotRestoreState(t *testing.T) {
	root := meui.NewWindow()
	w := &stateWidget{BaseWidget: *meui.NewBaseWidget()}
	w.value = 42
	root.AddChild(w)
	states := snapshotState(root)
	w.value = 0
	restoreState(root, states)
	if w.value != 42 {
		t.Fatalf("value = %d, want 42", w.value)
	}
}

func TestSnapshotRestoresTextField(t *testing.T) {
	oldRoot := meui.NewWindow()
	tf := widgets.NewTextField()
	tf.Text = "preserved"
	tf.CursorPos = 4
	oldRoot.AddChild(tf)
	states := snapshotState(oldRoot)

	newRoot := meui.NewWindow()
	tf2 := widgets.NewTextField()
	newRoot.AddChild(tf2)
	restoreState(newRoot, states)
	if tf2.Text != "preserved" || tf2.CursorPos != 4 {
		t.Fatalf("restored %q/%d", tf2.Text, tf2.CursorPos)
	}
}
