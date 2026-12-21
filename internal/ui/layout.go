// File layout.go contains helpers for sizing viewports and mapping mouse
// coordinates to cards.
package ui

import (
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	zone "github.com/steipete/tmuxwatch/internal/zone"

	"github.com/steipete/tmuxwatch/internal/tmux"
)

type innerDimension struct {
	width  int
	height int
}

// viewportFor builds a viewport with sane defaults for capturing pane output.
func viewportFor(dim innerDimension) viewport.Model {
	opts := []viewport.Option{}
	if dim.width > 0 {
		opts = append(opts, viewport.WithWidth(dim.width))
	}
	height := minPreviewHeight
	if dim.height > 0 {
		height = dim.height
	}
	opts = append(opts, viewport.WithHeight(height))

	vp := viewport.New(opts...)
	vp.MouseWheelEnabled = false
	vp.MouseWheelDelta = scrollStep
	return vp
}

func (m *Model) gridHeight() int {
	const separatorHeight = 1
	return max(0, m.height-m.previewOffset-max(1, m.footerHeight)-separatorHeight-gridSpacing)
}

func (m *Model) updatePreviewDimensions(count int) {
	if count <= 0 || m.width <= 0 || m.height <= 0 {
		return
	}
	const (
		frameHeight    = 3 // header and both borders
		minInnerWidth  = 20
		columnOverhead = cardPadding*2 + 2
	)
	m.cardCols = min(count, max(1, m.width/(minInnerWidth+columnOverhead)))
	if m.viewMode == viewModeDetail {
		m.cardCols = 1
	}
	rows := (count + m.cardCols - 1) / m.cardCols
	m.cardInnerWidth = max(1, m.width/m.cardCols-columnOverhead)
	m.cardInnerHeight = max(0, m.gridHeight()/rows-frameHeight)
	for _, preview := range m.previews {
		if preview.viewport != nil {
			preview.viewport.SetWidth(m.cardInnerWidth)
			preview.viewport.SetHeight(m.cardInnerHeight)
		}
	}
}

// cardAt resolves the card located at the given mouse coordinates.
func (m *Model) cardAt(msg tea.MouseMsg) (cardBounds, bool) {
	for _, card := range m.cardLayout {
		if info := zone.Get(card.zoneID); info != nil && info.InBounds(msg) {
			return card, true
		}
	}
	return cardBounds{}, false
}

// ensureCursor keeps the cursor pointing at a visible session entry.
func (m *Model) ensureCursor(sessions []tmux.Session) {
	if len(sessions) == 0 {
		m.cursorSession = ""
		return
	}
	if m.cursorSession == "" {
		m.cursorSession = sessions[0].ID
		return
	}
	for _, session := range sessions {
		if session.ID == m.cursorSession {
			return
		}
	}
	m.cursorSession = sessions[0].ID
}

// moveCursorLeft shifts the cursor one column to the left when possible.
func (m *Model) moveCursorLeft() bool {
	return m.moveCursorByDelta(-1, true)
}

// moveCursorRight shifts the cursor one column to the right when possible.
func (m *Model) moveCursorRight() bool {
	return m.moveCursorByDelta(1, true)
}

// moveCursorUp moves the cursor up one row in the card grid.
func (m *Model) moveCursorUp() bool {
	cols := max(1, m.cardCols)
	return m.moveCursorByDelta(-cols, false)
}

// moveCursorDown moves the cursor down one row in the card grid.
func (m *Model) moveCursorDown() bool {
	cols := max(1, m.cardCols)
	return m.moveCursorByDelta(cols, false)
}

// moveCursorByDelta advances the cursor by the provided delta if permitted.
func (m *Model) moveCursorByDelta(delta int, enforceRow bool) bool {
	sessions := m.filteredSessions()
	if len(sessions) == 0 {
		m.cursorSession = ""
		return false
	}
	m.ensureCursor(sessions)
	cols := max(1, m.cardCols)
	currentIndex := -1
	for idx, session := range sessions {
		if session.ID == m.cursorSession {
			currentIndex = idx
			break
		}
	}
	if currentIndex == -1 {
		return false
	}
	nextIndex := currentIndex + delta
	if nextIndex < 0 || nextIndex >= len(sessions) {
		return false
	}
	if enforceRow {
		currentRow := currentIndex / cols
		nextRow := nextIndex / cols
		if currentRow != nextRow {
			return false
		}
	}
	m.cursorSession = sessions[nextIndex].ID
	return true
}
