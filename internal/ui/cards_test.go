package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/steipete/tmuxwatch/internal/tmux"
)

func TestHeaderPaneLabel(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		title   string
		visible bool
	}{{"dev-host", false}, {"DEV-HOST", false}, {"npm run dev", true}} {
		t.Run(tc.title, func(t *testing.T) {
			pane := tmux.Pane{Title: tc.title, LastActivity: time.Now().Add(-time.Minute)}
			header := formatHeader(80, tmux.Session{Name: "s"}, tmux.Window{Name: "win"}, pane, false, false, false, false, "[x]", "dev-host")
			if strings.Contains(header, tc.title) != tc.visible {
				t.Fatalf("unexpected header %q", header)
			}
		})
	}
}
