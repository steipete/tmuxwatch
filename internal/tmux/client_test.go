package tmux

import (
	"context"
	"os/exec"
	"strings"
	"testing"
)

func TestNewClientMissingTmux(t *testing.T) {
	t.Parallel()

	_, err := newClient("", func(string) (string, error) {
		return "", exec.ErrNotFound
	})
	if err == nil {
		t.Fatal("expected error when tmux is missing")
	}
	if !strings.Contains(err.Error(), "install tmux") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestListSessionsNoServer(t *testing.T) {
	t.Parallel()

	c := &Client{bin: "tmux", run: func(context.Context, string, ...string) ([]byte, error) {
		return nil, &exec.ExitError{Stderr: []byte("failed to connect to server")}
	}}

	sessions, err := c.listSessions(context.Background())
	if err != nil {
		t.Fatalf("listSessions returned error: %v", err)
	}
	if len(sessions) != 0 {
		t.Fatalf("expected no sessions, got %d", len(sessions))
	}
}

func TestListSessionsCountsEveryAttachedClient(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		attached string
		want     bool
	}{
		{attached: "0", want: false},
		{attached: "1", want: true},
		{attached: "2", want: true},
	} {
		c := &Client{bin: "tmux", run: func(context.Context, string, ...string) ([]byte, error) {
			line := "$1\tone\t" + tc.attached + "\t1\t1\n"
			return []byte(line), nil
		}}
		sessions, err := c.listSessions(context.Background())
		if err != nil {
			t.Fatalf("attached %s: %v", tc.attached, err)
		}
		if len(sessions) != 1 {
			t.Fatalf("attached %s: got %d sessions", tc.attached, len(sessions))
		}
		if sessions[0].Attached != tc.want {
			t.Fatalf("attached %s: Attached=%v, want %v", tc.attached, sessions[0].Attached, tc.want)
		}
	}
}

func TestListWindowsNoServer(t *testing.T) {
	t.Parallel()

	c := &Client{bin: "tmux", run: func(context.Context, string, ...string) ([]byte, error) {
		return nil, &exec.ExitError{Stderr: []byte("no server running")}
	}}

	windows, err := c.listWindows(context.Background())
	if err != nil {
		t.Fatalf("listWindows returned error: %v", err)
	}
	if len(windows) != 0 {
		t.Fatalf("expected no windows, got %d", len(windows))
	}
}

func TestListPanesNoServer(t *testing.T) {
	t.Parallel()

	c := &Client{bin: "tmux", run: func(context.Context, string, ...string) ([]byte, error) {
		return nil, &exec.ExitError{Stderr: []byte("failed to connect to server")}
	}}

	panes, err := c.listPanes(context.Background())
	if err != nil {
		t.Fatalf("listPanes returned error: %v", err)
	}
	if len(panes) != 0 {
		t.Fatalf("expected no panes, got %d", len(panes))
	}
}

func TestSnapshotSharedWindow(t *testing.T) {
	t.Parallel()
	c := &Client{run: func(_ context.Context, _ string, args ...string) ([]byte, error) {
		switch args[0] {
		case "list-sessions":
			return []byte("$0\tone\t0\t1\t1\n$1\ttwo\t0\t1\t1\n"), nil
		case "list-windows":
			return []byte("$0\t@1\t0\tshared\t1\n$0\t@1\t7\tshared\t0\n$1\t@1\t1\tshared\t1\n"), nil
		case "list-panes":
			return []byte("$0\t@1\t%3\t1\tsh\tshared\t42\t1\t80\t24\ttty\t0\t\t0\n$0\t@1\t%3\t1\tsh\tshared\t42\t1\t80\t24\ttty\t0\t\t7\n$1\t@1\t%3\t1\tsh\tshared\t42\t1\t80\t24\ttty\t0\t\t1\n"), nil
		default:
			t.Fatalf("unexpected request: %v", args)
			return nil, nil
		}
	}}
	snap, err := c.Snapshot(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Sessions) != 2 {
		t.Fatalf("sessions: %v", snap.Sessions)
	}
	for i, s := range snap.Sessions {
		if len(s.Windows) != []int{2, 1}[i] {
			t.Fatalf("%s windows: %v", s.ID, s.Windows)
		}
		for _, w := range s.Windows {
			if len(w.Panes) != 1 || w.Panes[0].Session != s.ID || w.Panes[0].ID != "%3" || w.LastPane.Unix() != 42 {
				t.Errorf("%s: wrong linked window: %+v", s.ID, w)
			}
		}
	}
}
