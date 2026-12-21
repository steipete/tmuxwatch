package zone

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/muesli/ansi"
)

// Manager belongs to one Bubble Tea model. Mark builds a frame, then Scan
// replaces the hit regions synchronously before the next input event.
type Manager struct {
	next    int
	markers map[string]string
	zones   map[string]*ZoneInfo
}

func (m *Manager) Mark(id, text string) string {
	if id == "" || text == "" {
		return text
	}
	if m.markers == nil {
		m.markers = make(map[string]string)
	}
	m.next++
	marker := "\x1b[" + strconv.Itoa(1000+m.next) + "z"
	m.markers[marker] = id
	return marker + text + marker
}

func (m *Manager) Get(id string) *ZoneInfo {
	return m.zones[id]
}

func (m *Manager) IDsInBounds(mouse tea.MouseMsg) []string {
	var ids []string
	for id, region := range m.zones {
		if region.InBounds(mouse) {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids
}

var markerPattern = regexp.MustCompile("\x1b\\[[0-9]+z")

func (m *Manager) Scan(view string) string {
	defer clear(m.markers)
	m.zones = make(map[string]*ZoneInfo)
	open := make(map[string]*ZoneInfo)
	var output strings.Builder
	output.Grow(len(view))
	start, lineStart, row := 0, 0, 0
	for _, match := range markerPattern.FindAllStringIndex(view, -1) {
		text := view[start:match[0]]
		if last := strings.LastIndexByte(text, '\n'); last >= 0 {
			row += strings.Count(text, "\n")
			lineStart = output.Len() + last + 1
		}
		output.WriteString(text)
		marker := view[match[0]:match[1]]
		start = match[1]
		id := m.markers[marker]
		if id == "" {
			continue
		}
		// Count terminal cells after stripping markers, preserving ordinary ANSI styles.
		col := ansi.PrintableRuneWidth(output.String()[lineStart:])
		if bounds, ok := open[marker]; ok {
			bounds.EndX, bounds.EndY = col-1, row
			m.zones[id] = bounds
			delete(open, marker)
		} else {
			open[marker] = &ZoneInfo{StartX: col, StartY: row}
		}
	}
	output.WriteString(view[start:])
	return output.String()
}
