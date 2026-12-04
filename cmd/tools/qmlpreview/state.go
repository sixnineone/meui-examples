package main

import "github.com/sixnineone/meui"

// snapshotState records WidgetState values by stable tree path. The path is the
// same walk AccessibilityTree uses, so a QML edit that keeps the structure
// restores the user's text/selection/scroll/tab state.
func snapshotState(root meui.Widget) map[string]any {
	out := map[string]any{}
	walkState(root, "0", func(path string, w meui.Widget) {
		if s, ok := w.(meui.Stateful); ok {
			out[path] = s.SaveState()
		}
	})
	return out
}

func restoreState(root meui.Widget, states map[string]any) {
	if root == nil || len(states) == 0 {
		return
	}
	walkState(root, "0", func(path string, w meui.Widget) {
		if v, ok := states[path]; ok {
			if s, ok := w.(meui.Stateful); ok {
				s.RestoreState(v)
			}
		}
	})
}

func walkState(w meui.Widget, path string, visit func(string, meui.Widget)) {
	if w == nil {
		return
	}
	visit(path, w)
	c, ok := w.(interface{ Children() []meui.Widget })
	if !ok {
		return
	}
	for i, child := range c.Children() {
		walkState(child, path+"."+itoa(i), visit)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
