# Snapshot and preview lifecycle

[Project scope](../VISION.md) and [user controls](../README.md) describe the intended behavior.

- `cmd/tmuxwatch` parses flags. The JSON path requests a single snapshot with a two-second deadline. Interactive mode starts Bubble Tea in the alternate screen.
- `internal/tmux` joins the output of `list-sessions`, `list-windows -a` and `list-panes -a`. A window ID can occur in more than one session. The join uses both IDs and the window index, and ignores rows whose parent disappeared between calls.
- `internal/ui` schedules snapshots and prioritizes active sessions when refreshing previews. The capture budget is six per pass. Remaining sessions rotate through later passes. Hidden sessions are skipped. Collapsed cards are skipped unless focused or in detail view.
- Preview height determines the number of history lines requested, bounded to 80–600. A result applies only to the session and pane it was requested for. A changed preview follows the bottom only if the user was already there.
- [Tabs and hit testing](tabs.md) use the same visible session list. Hiding, collapsing and filtering affect display state only.

The activity clock uses the newest session timestamp, pane timestamp or observed output change. Failed captures appear in the preview without replacing the last successful sample. A first successful capture, including an empty one, establishes the baseline.
