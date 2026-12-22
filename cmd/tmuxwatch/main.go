package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/steipete/tmuxwatch/internal/tmux"
	"github.com/steipete/tmuxwatch/internal/ui"
)

var version = "0.10.5"

func main() {
	var (
		interval   = flag.Duration("interval", time.Second, "tmux poll interval")
		tmuxBin    string
		showVer    = flag.Bool("version", false, "print version and exit")
		dump       = flag.Bool("dump", false, "print current tmux snapshot as JSON and exit")
		debugMsgs  []tea.Msg
		traceMouse = flag.Bool("trace-mouse", false, "log mouse hit testing details to stderr")
	)
	flag.Func("tmux", "path to tmux binary (defaults to PATH lookup)", func(path string) error {
		if strings.TrimSpace(path) == "" || strings.HasPrefix(path, "-") {
			return fmt.Errorf("--tmux requires a binary path (omit it to search PATH)")
		}
		tmuxBin = path
		return nil
	})
	flag.Func("debug-click", "simulate a mouse left-click at the given coordinates (x,y)", func(sim string) error {
		xText, yText, ok := strings.Cut(sim, ",")
		if !ok || strings.Contains(yText, ",") {
			return fmt.Errorf("invalid --debug-click value %q (want x,y)", sim)
		}
		x, err := strconv.Atoi(strings.TrimSpace(xText))
		if err != nil {
			return fmt.Errorf("invalid debug-click x coordinate %q: %w", xText, err)
		}
		y, err := strconv.Atoi(strings.TrimSpace(yText))
		if err != nil {
			return fmt.Errorf("invalid debug-click y coordinate %q: %w", yText, err)
		}
		debugMsgs = []tea.Msg{tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft}}
		return nil
	})
	flag.Parse()
	if *showVer {
		fmt.Println("tmuxwatch", version)
		return
	}
	if len(debugMsgs) > 0 {
		*traceMouse = true
	}

	client, err := tmux.NewClient(tmuxBin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to set up tmux client: %v\n", err)
		os.Exit(1)
	}

	if *dump {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		snap, err := client.Snapshot(ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to fetch tmux snapshot: %v\n", err)
			os.Exit(1)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(snap); err != nil {
			fmt.Fprintf(os.Stderr, "failed to encode snapshot: %v\n", err)
			os.Exit(1)
		}
		return
	}

	model := ui.NewModel(client, *interval, debugMsgs, *traceMouse)
	program := tea.NewProgram(model)

	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "tmuxwatch exited with error: %v\n", err)
		os.Exit(1)
	}
}
