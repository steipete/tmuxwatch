# Local development helpers

`./gorunfresh --dump` rebuilds and prints a snapshot. The fresh runner clears the Go build cache first. For an incremental build use `go run ./cmd/tmuxwatch --dump`.

With [Poltergeist](https://github.com/steipete/poltergeist) and a `polter` binary that supports `--watch`, run `./gorunfresh --watch` in a development tmux session. The `tmuxwatch-cli` target watches Go sources in `cmd/` and `internal/`, plus `go.mod` and `go.sum`. Its output is `dist/dev/tmuxwatch`. Set `TMUXWATCH_FORCE_TMUX=1` to make the fresh and watch runners refuse to run outside tmux.

`./scripts/run-hot.sh` can use a sibling Poltergeist checkout or binaries selected with `POLTERGEIST_BIN` and `POLTER_BIN`. It starts the daemon if needed. Set `TMUXWATCH_DAEMON_LOG` to choose a log path.
