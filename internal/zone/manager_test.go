package zone

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestScanNestedStyledRegions(t *testing.T) {
	t.Parallel()
	var m Manager
	button := m.Mark("button", "\x1b[31m[x]\x1b[0m")
	card := m.Mark("card", "界 "+button+"\nsecond")
	got := m.Scan("header\n" + card)
	if got != "header\n界 \x1b[31m[x]\x1b[0m\nsecond" {
		t.Fatalf("rendered text %q", got)
	}
	if b := m.Get("button"); b == nil || b.StartX != 3 || b.EndX != 5 || b.StartY != 1 || b.EndY != 1 {
		t.Fatalf("button bounds %+v", b)
	}
	ids := m.IDsInBounds(tea.MouseClickMsg{X: 5, Y: 1})
	if len(ids) != 2 || ids[0] != "button" || ids[1] != "card" {
		t.Fatalf("nested hit %v", ids)
	}
	if m.Get("button").InBounds(tea.MouseClickMsg{X: 6, Y: 1}) {
		t.Fatal("hit beyond right edge")
	}
	m.Scan("next frame")
	if m.Get("card") != nil || len(m.markers) != 0 {
		t.Fatal("stale frame retained")
	}
}

func TestIndependentModels(t *testing.T) {
	t.Parallel()
	var first, second Manager
	first.Scan(first.Mark("tab", "one"))
	second.Scan("   " + second.Mark("tab", "two"))
	if first.Get("tab").StartX != 0 || second.Get("tab").StartX != 3 {
		t.Fatal("models shared bounds")
	}
}
