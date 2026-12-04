package main

import (
	"testing"

	"github.com/sixnineone/meui"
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
