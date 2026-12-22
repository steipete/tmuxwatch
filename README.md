# tmuxwatch

Monitor local tmux sessions from the terminal. Each card previews a session's active pane. A window shared by two sessions appears under both, including in JSON snapshots. You need tmux 3.1 or later.

## Install

```sh
brew install steipete/tap/tmuxwatch
tmuxwatch --version  # should print tmuxwatch 0.10.4
```

You can also use `go install github.com/steipete/tmuxwatch/cmd/tmuxwatch@latest` or `nix run github:steipete/tmuxwatch`. The [signed, notarized macOS downloads](https://github.com/steipete/tmuxwatch/releases/latest) require macOS 12 or newer. See the [release guide](RELEASE.md) for verification and the no-publish rehearsal.

## Run

```sh
tmuxwatch
tmuxwatch --interval 2s
tmuxwatch --tmux "$(command -v tmux)" --dump
```

Omit `--tmux` to search PATH. An explicit `--tmux` needs a nonblank path. Prefix relative paths starting with a dash with `./`. Snapshots and previews use tmux UTF-8 mode even in the C locale.

The default refresh interval is one second. `--dump` prints the session, window and pane hierarchy as JSON and exits. It omits pane contents. For mouse diagnostics use `--trace-mouse` or simulate a left click with `--debug-click 30,10`.

## Controls

| Key | Action |
| --- | --- |
| Arrow keys | Move the cursor in the overview before focusing a pane |
| Enter | Focus the selected session. Press again to send Enter to the pane |
| Up, Down, Page Up, Page Down, Ctrl+U, Ctrl+D, g, G | Scroll the focused preview |
| / or Ctrl+F | Filter by session, window or pane label. Filtering out a session clears its input focus |
| Esc | Close the palette or search editor, leave a detail tab, or clear a filter. Double Esc releases pane focus |
| Shift+Left, Shift+Right | Select an adjacent tab |
| Ctrl+M, z, Z | Toggle detail, collapse the focused card, or expand all cards while focused |
| H | Restore hidden sessions |
| Ctrl+P | Open the command palette |
| X, Ctrl+X | Kill the focused stale session or **all** stale sessions, including hidden ones |
| q | Quit outside search and the palette |

While focused, unbound text goes to the pane. Ctrl+C interrupts a live focused pane. Press it twice quickly to quit. If you only want to hide a session, click `[x]` on its card. Use `[^]` or `[v]` for detail and `[-]` or `[+]` to collapse or expand. Click a card to focus it or use the wheel to scroll.

Attached sessions never qualify for cleanup. A detached session is stale if all its panes have exited or its last known activity is at least an hour old. Initial previews establish a baseline. Recovering from a capture error counts as activity only if successful output changed. Cleanup requires an explicit action.

## Development

The source minimum is Go 1.25.12. The module selects Go 1.27.5. CI also tests Go 1.26.12, the release compiler for macOS 12 compatibility. Install [gofumpt](https://github.com/mvdan/gofumpt) v0.12.0 and [golangci-lint](https://github.com/golangci/golangci-lint) v2.16.0 on PATH.

```sh
make check
go test ./...
go test -race ./...
govulncheck ./...
go build ./cmd/tmuxwatch
```

See [architecture](docs/spec.md), [Go guidelines](docs/idiomatic-go.md), [development helpers](docs/hotreload.md), [project scope](VISION.md) and the [MIT license](LICENSE).
