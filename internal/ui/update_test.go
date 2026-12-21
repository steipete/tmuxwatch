package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/steipete/tmuxwatch/internal/tmux"
)

func TestCaptureLinesFor(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		height int
		want   int
	}{
		{name: "zero height uses min", height: 0, want: minCaptureLines},
		{name: "small height adds slack", height: 20, want: minCaptureLines},
		{name: "slack above minimum", height: 100, want: 140},
		{name: "large height caps", height: 1000, want: maxCaptureLines},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := captureLinesFor(tc.height); got != tc.want {
				t.Fatalf("captureLinesFor(%d) = %d, want %d", tc.height, got, tc.want)
			}
		})
	}
}

func TestCollapsedCapturePriority(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name            string
		focused, detail bool
	}{{"background", false, false}, {"focused", true, false}, {"detail", false, true}} {
		t.Run(tc.name, func(t *testing.T) {
			m := &Model{
				previews:  make(map[string]*sessionPreview),
				collapsed: map[string]struct{}{"$1": {}},
				width:     120, height: 60,
				sessions: []tmux.Session{{
					ID: "$1", Windows: []tmux.Window{{Active: true, Panes: []tmux.Pane{{ID: "%1", Active: true}}}},
				}},
			}
			if tc.detail {
				m.viewMode = viewModeDetail
				m.detailSession = "$1"
			}
			if tc.focused {
				m.focusedSession = "$1"
			}
			if captured := m.ensurePreviewsAndCapture() != nil; captured != (tc.focused || tc.detail) {
				t.Fatalf("got capture=%v", captured)
			}
		})
	}
}

func TestPreviewScrollOnOutput(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		scroll int
	}{{"follow bottom", 0}, {"preserve manual offset", 3}} {
		t.Run(tc.name, func(t *testing.T) {
			lines := make([]string, 16)
			for i := range lines {
				lines[i] = fmt.Sprintf("line%02d", i)
			}
			content := strings.Join(lines, "\n")
			vp := viewportFor(innerDimension{width: 80, height: 6})
			vp.SetContent(content)
			vp.GotoBottom()
			if tc.scroll > 0 {
				vp.ScrollUp(tc.scroll)
			}
			follow := tc.scroll == 0
			if vp.AtBottom() != follow {
				t.Fatal("incorrect initial scroll position")
			}
			offset := vp.YOffset()
			preview := &sessionPreview{viewport: &vp, paneID: "%1", lastContent: content, sampled: true}
			m := &Model{previews: map[string]*sessionPreview{"$1": preview}, stale: make(map[string]struct{})}
			next := content + "\nextra-line"
			m.Update(paneContentMsg{sessionID: "$1", paneID: "%1", text: next + "\n"})
			if vp.AtBottom() != follow || (!follow && vp.YOffset() != offset) {
				t.Fatalf("scroll offset changed from %d to %d, bottom=%v", offset, vp.YOffset(), vp.AtBottom())
			}
			if preview.lastContent != next {
				t.Fatalf("lastContent=%q, want %q", preview.lastContent, next)
			}
		})
	}
}
