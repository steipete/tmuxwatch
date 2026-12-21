package tmux

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func listRows[T any](ctx context.Context, c *Client, cmd string, format string, parse func([]string) (T, error)) ([]T, error) {
	args := []string{cmd}
	if cmd != "list-sessions" {
		args = append(args, "-a")
	}
	out, err := c.runTmux(ctx, append(args, "-F", format)...)
	if err != nil {
		if isNoServerError(err) {
			return []T{}, nil
		}
		return nil, fmt.Errorf("%s: %w", cmd, err)
	}
	fieldsRequired := strings.Count(format, "\t") + 1
	scanner := bufio.NewScanner(bytes.NewReader(out))
	rows := []T{}
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < fieldsRequired {
			return nil, fmt.Errorf("%s: malformed line %q", cmd, line)
		}
		row, err := parse(fields)
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return rows, nil
}

func (c *Client) listSessions(ctx context.Context) ([]Session, error) {
	const format = "#{session_id}\t#{session_name}\t#{session_attached}\t#{session_created}\t#{session_activity}"
	return listRows(ctx, c, "list-sessions", format, func(fields []string) (Session, error) {
		attachedCount, err := strconv.Atoi(fields[2])
		if err != nil {
			return Session{}, fmt.Errorf("invalid session_attached %q: %w", fields[2], err)
		}

		createdUnix, err := strconv.ParseInt(fields[3], 10, 64)
		if err != nil {
			return Session{}, fmt.Errorf("invalid session_created %q: %w", fields[3], err)
		}
		lastActivity, err := parseUnix(fields[4])
		if err != nil {
			return Session{}, fmt.Errorf("invalid session_activity %q: %w", fields[4], err)
		}
		return Session{
			ID:           fields[0],
			Name:         fields[1],
			Attached:     attachedCount > 0,
			CreatedAt:    time.Unix(createdUnix, 0),
			LastActivity: lastActivity,
		}, nil
	})
}

func (c *Client) listWindows(ctx context.Context) ([]Window, error) {
	const format = "#{session_id}\t#{window_id}\t#{window_index}\t#{window_name}\t#{window_active}"
	return listRows(ctx, c, "list-windows", format, func(fields []string) (Window, error) {
		index, err := strconv.Atoi(fields[2])
		if err != nil {
			return Window{}, fmt.Errorf("invalid window_index %q: %w", fields[2], err)
		}

		return Window{
			Session: fields[0],
			ID:      fields[1],
			Index:   index,
			Name:    fields[3],
			Active:  fields[4] == "1",
		}, nil
	})
}

func (c *Client) listPanes(ctx context.Context) ([]Pane, error) {
	format := strings.Join([]string{
		"#{session_id}",
		"#{window_id}",
		"#{pane_id}",
		"#{pane_active}",
		"#{pane_current_command}",
		"#{pane_title}",
		"#{pane_last_activity}",
		"#{pane_created}",
		"#{pane_width}",
		"#{pane_height}",
		"#{pane_tty}",
		"#{pane_dead}",
		"#{pane_dead_status}",
		"#{window_index}",
	}, "\t")

	return listRows(ctx, c, "list-panes", format, func(fields []string) (Pane, error) {
		lastActivity, err := parseUnix(fields[6])
		if err != nil {
			return Pane{}, fmt.Errorf("invalid pane_last_activity %q: %w", fields[6], err)
		}
		created, err := parseUnix(fields[7])
		if err != nil {
			return Pane{}, fmt.Errorf("invalid pane_created %q: %w", fields[7], err)
		}
		width, err := strconv.Atoi(fields[8])
		if err != nil {
			return Pane{}, fmt.Errorf("invalid pane_width %q: %w", fields[8], err)
		}
		height, err := strconv.Atoi(fields[9])
		if err != nil {
			return Pane{}, fmt.Errorf("invalid pane_height %q: %w", fields[9], err)
		}
		index, err := strconv.Atoi(fields[13])
		if err != nil {
			return Pane{}, fmt.Errorf("invalid window_index %q: %w", fields[13], err)
		}
		pane := Pane{
			windowIndex:  index,
			Session:      fields[0],
			Window:       fields[1],
			ID:           fields[2],
			Active:       fields[3] == "1",
			CurrentCmd:   fields[4],
			Title:        fields[5],
			LastActivity: lastActivity,
			CreatedAt:    created,
			Width:        width,
			Height:       height,
			TTY:          fields[10],
			Dead:         fields[11] == "1",
		}
		if status := strings.TrimSpace(fields[12]); status != "" {
			if v, err := strconv.Atoi(status); err == nil {
				pane.DeadStatus = v
			}
		}
		return pane, nil
	})
}

func parseUnix(v string) (time.Time, error) {
	if strings.TrimSpace(v) == "" {
		return time.Time{}, nil
	}
	iv, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return time.Time{}, err
	}
	return time.Unix(iv, 0), nil
}
