# Go guidelines

Follow the [Go code review comments](https://go.dev/wiki/CodeReviewComments) and the source minimum in [go.mod](../go.mod).

- Keep command execution and output parsing in `internal/tmux`. Pass a context with a deadline to tmux operations. Wrap failures with the operation name and `%w`.
- Keep terminal state in the Bubble Tea model. Commands perform I/O and return messages. Check session and pane identity before applying asynchronous results.
- Test behavior beside its package. Prefer table cases for parsing and key handling. Use a fake tmux executable or a private server socket for integration tests. Never direct test keystrokes or cleanup at a user's server.
- Run the [development checks](../README.md#development). If govulncheck rejects syntax in the Go standard library, rebuild the scanner with the current compiler.
- For dependency changes, verify the minimum Go build and regenerate the Nix vendor hash. See the [release guide](../RELEASE.md) for the macOS deployment target checks.
