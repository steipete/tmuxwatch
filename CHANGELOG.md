# Changelog

## [Unreleased]

## [0.10.5] - 2026-12-22

**Highlights:** Restore snapshots in the C locale and catch blank `--tmux` and `--debug-click` values before startup.

### Fixed
- Preserve tmux field separators in the C locale so snapshots work in minimal shell environments.
- Reject blank `--tmux` and `--debug-click` values before starting the dashboard or dumping a snapshot.

### Changed
- Update go-colorful and go-runewidth while retaining Go 1.25.12.

## [0.10.4] - 2026-12-21

**Highlights:** Keep keystrokes in the intended session when the list changes, show linked panes in every session, and update the Go toolchain for the GO-2026-7038 security fix.

### Fixed
- Treat all attached clients as attached and keep detail views and pane input on the same session when the session list changes. Thanks @SebTardif.
- Keep linked window panes in the correct session in the dashboard and `--dump`, and stop forwarding keys to sessions excluded by search.
- Keep unchanged previews stale after capture errors, reserve room for the bottom card border and correct the refresh timestamp.

### Changed
- Use Go 1.27.5 for source builds and Go 1.26.12 for macOS 12-compatible releases, retaining the Go 1.25.12 minimum.
- Update terminal rendering dependencies, Nix inputs and CI tools while keeping the Go 1.25.12 minimum.

## [0.10.3] - 2026-11-15

**Highlights:** Fix pane input and navigation, keep old sessions stale on first preview, and update patched Go toolchains.

### Fixed
- Forward Enter to an already focused pane, leave every detail tab with Escape, reject detail requests for filtered-out sessions, and keep pane input on the displayed tab. Thanks @SebTardif.
- Keep old sessions stale on the first preview capture, including empty captures, and recognize subsequent output as activity. Thanks @SebTardif.

### Changed
- Use patched Go 1.27.4 for source builds and Go 1.26.11 for macOS 12-compatible releases; update pflag to 1.1.0.

## [0.10.2] - 2026-10-23

**Highlights:** Fix certificate validation in release binaries while retaining macOS 12 compatibility.

### Security
- Select Go 1.27.3 for source builds and Go 1.26.10 for macOS 12-compatible releases to fix GO-2026-6809, preserving the Go 1.25.12 language minimum.

### Changed
- Move macOS CI and release verification to macOS 27 runners while retaining the macOS 12 minimum; add a release dry run without tags, publication, or Homebrew updates.

## [0.10.1] - 2026-09-14

**Highlights:** macOS downloads are signed and notarized

### Changed
- Release binaries for macOS are now Developer ID signed and notarized, so direct downloads pass Gatekeeper.

## [0.10.0] - 2026-09-13

**Highlights:** Search reliably accepts typing, with TUI redraw, keyboard restoration, and Unicode width fixes.

### Fixed
- Search now accepts typing when opened or reopened with `/`, `ctrl+f`, or the command palette.
- Restored the compatible go-header dependency so the pinned golangci-lint tool also builds from the repository's module graph.

### Changed
- Refreshed the Charmbracelet TUI libraries for terminal redraw, keyboard restoration, and Unicode width fixes; updated gofumpt and pnpm, and prefer Go 1.25.14 while retaining Go 1.25.12 source compatibility.
- Updated the Go toolchain, Nix package set, Charmbracelet TUI stack, and pnpm development tooling to their latest stable releases.

## [0.9.3] - 2026-06-11

### Added
- Added Nix flake packaging for `nix run` installs and NixOS/system integration (thanks @mipmip).
- Added Poltergeist-powered hot reload helpers for local tmuxwatch development.
- `pnpm start`, `build`, `test`, `lint`, and `format` scripts for a uniform local workflow alongside the Go tooling.
- Added CLI flag integration tests and full-path Makefile tool resolution (thanks @micahstubbs).
- GitHub Actions CI for formatting, tests, and lint checks on pull requests and `main`.
- Added GoReleaser archives for macOS, Linux, and Windows, with automatic Homebrew tap updates.

### Changed
- Updated the Charmbracelet stack and aligned the UI with the stable `tea.View` API, including an internal mouse-zone adapter for the new module paths.
- Made the dashboard layout more adaptive with wrapped tabs, centered empty state content, stretched headers, and active/stale session counts.
- Reduced pane capture load, rotated background capture work, preserved manual scroll positions, and truncated oversized stale-session footer summaries.
- Expanded tmux no-server detection for macOS socket errors.
- Updated Go dependencies, Nix lockfile, pnpm package-manager pin, and GitHub Actions versions.

### Fixed
- Validate `--debug-click` before tmux discovery so argument errors work without an installed tmux binary and Nix package checks pass.

## [0.9.2] - 2025-11-05

### Added
- Graceful empty state panel when no tmux sessions are present, highlighting how to start a new one.
- Tests covering `clampHeight`, empty state rendering, tmux “no server” detection, and layout viewport spacing.

### Changed
- Footer layout now reserves explicit vertical spacing, keeping the status legend visible regardless of grid height.
- Card viewports trimmed to prevent clipping at the bottom of the grid while preserving tab/hover affordances.
- Homebrew release process documented in `RELEASE.md` and cross-linked from `AGENTS.md`.

### Fixed
- Handling the “tmux not running” and “tmux missing” cases without surfacing errors; UI shows the empty state instead of partial rendering.
- Mouse hit-testing and footer placement when the card grid empties or shrinks quickly.

## [0.9.1] - 2025-11-05

### Added
- Per-session tabs alongside the Overview tab so each tmux session can be opened directly; tabs support mouse selection and keyboard cycling (`shift+left/right`).
- Hover affordances for cards and controls (`[^]`, `[-]`, `[x]`) to make clickable targets more discoverable.
- Footer viewport that keeps the key legend visible regardless of card height, plus `gorunfresh` helper for quick rebuilds.

### Changed
- Session headers now suppress the default tmux hostname title, keeping pane names focused on meaningful commands.
- Grid layout clamps card heights and spacing to prevent overlap with the footer on short terminals.
- README refreshed with Homebrew install instructions and idiomatic Go guide linked from docs.

### Fixed
- Mouse hit-testing across cards and tab bar to ensure clicks land on the correct session.
- Stale session detection recalculated on new pane output, reducing false positives.
- Status footer clipping when cards occupied the entire terminal height.

## [0.9] - 2025-11-05

- Initial implementation of the `tmuxwatch` CLI with Bubble Tea interface.
- tmux session/window/pane polling and auto-refresh.
- Added debug `--dump` mode for printing snapshots and hardened tmux timestamp parsing to accept missing data.
- Rebuilt the UI around session preview cards that capture active panes, auto-scroll, and share terminal space intelligently.
- Added live search/filter across sessions, windows, and panes.
- Mouse support: click to focus, scroll, and close cards; printable keys now forward to the focused tmux pane.
- Cards pulse briefly when new output arrives to highlight active panes.
- Headers now surface pane last activity timestamps and exit statuses.
- Ctrl+C now forwards to the live pane; press twice quickly to exit tmuxwatch (single press still quits if no live pane is focused).
- Added `.golangci.yml`, gofumpt formatting, `Makefile` helpers, and documentation for modern Go lint/format tooling.
- Integrated Bubble Tea viewport to clamp pane height, enable scrolling (ctrl+d/u, ctrl+f/b, g/G), and prevent oversized buffers from blowing up the layout.
- Documented tmuxwatch intent and primary use cases in the README.
