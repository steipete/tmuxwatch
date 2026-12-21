# Tabs and mouse targets

The overview occupies index zero. The remaining tabs follow visible sessions in snapshot order. A tab's numeric index can change between refreshes, so detail mode tracks the session ID and resolves its current index before rendering. If the session disappears or no longer matches the filter, the dashboard returns to the overview.

The tab strip and cards use Lip Gloss. Each model marks its own tab titles, card borders and controls with temporary identifiers. After layout, `internal/zone` strips those markers and records terminal cell bounds. The next frame replaces them. A control inside a card takes precedence over the card itself.

Use `--trace-mouse` to inspect hit regions on stderr. For synthetic mouse input, use a disposable tmux server.
