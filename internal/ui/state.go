package ui

import (
	"fmt"
	"slices"

	"charm.land/lipgloss/v2"
	zone "github.com/steipete/tmuxwatch/internal/zone"

	"github.com/steipete/tmuxwatch/internal/tmux"
)

var (
	tabActiveStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("231")).
			Background(lipgloss.Color("62")).
			Bold(true).
			Padding(0, 1).
			MarginRight(1)

	tabInactiveStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color(headerColorCursor)).
				Padding(0, 1).
				MarginRight(1)
)

func (m *Model) tabTitles() []string {
	sessions := m.filteredSessionsFull()
	titles := make([]string, 1, len(sessions)+1)
	titles[0] = "Overview"
	m.tabSessionIDs = m.tabSessionIDs[:0]
	for _, session := range sessions {
		label := session.Name
		if label == "" {
			label = sessionLabel(session.ID)
		}
		m.tabSessionIDs = append(m.tabSessionIDs, session.ID)
		titles = append(titles, label)
	}
	return titles
}

// renderTabBar produces the tab strip view based on the active selection.
func (m *Model) renderTabBar(width int) string {
	titles := m.tabTitles()
	// Session order may change between snapshots. Rebind by ID before rendering.
	if m.viewMode == viewModeDetail {
		m.activeTab = m.indexForSession(m.detailSession)
		if m.activeTab == 0 {
			m.focusedSession = ""
			m.cursorSession = ""
		}
	}
	m.applyActiveTabSelection()
	targetWidth := max(1, width)
	var rows, current []string
	currentWidth := 0
	flush := func() {
		row := lipgloss.JoinHorizontal(lipgloss.Left, current...)
		rows = append(rows, lipgloss.NewStyle().Width(max(targetWidth, lipgloss.Width(row))).Render(row))
		current = current[:0]
		currentWidth = 0
	}
	for i, title := range titles {
		style := tabInactiveStyle
		if i == m.activeTab {
			style = tabActiveStyle
		}
		zoneID := fmt.Sprintf("%s###tab:%d", m.zonePrefix, i)
		rendered := style.Render(title)
		segmentWidth := lipgloss.Width(rendered)
		if currentWidth > 0 && currentWidth+segmentWidth > targetWidth {
			flush()
		}
		current = append(current, zone.Mark(zoneID, rendered))
		currentWidth += segmentWidth
	}
	flush()
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

// shiftActiveTab moves the active tab by the provided delta, clamping to range.
func (m *Model) shiftActiveTab(delta int) {
	m.setActiveTab(m.activeTab + delta)
}

// setActiveTab activates the provided tab index and adjusts the view mode.
func (m *Model) setActiveTab(idx int) {
	m.tabTitles()
	m.activeTab = idx
	m.applyActiveTabSelection()
}

func (m *Model) enterDetail(sessionID string) {
	if sessionID == "" {
		return
	}
	m.tabTitles()
	if idx := m.indexForSession(sessionID); idx != 0 {
		m.activeTab = idx
		m.applyActiveTabSelection()
	}
}

// leaveDetail returns to overview mode and optionally clears detail metadata.
func (m *Model) leaveDetail(clear bool) {
	m.viewMode = viewModeOverview
	m.activeTab = 0
	if clear {
		m.detailSession = ""
	}
}

// handleDetailToggle toggles the detail view for the selected session.
func (m *Model) handleDetailToggle(sessionID string) {
	if sessionID == "" {
		return
	}
	if m.viewMode == viewModeDetail && m.detailSession == sessionID {
		m.leaveDetail(true)
		return
	}
	m.enterDetail(sessionID)
}

func (m *Model) indexForSession(id string) int {
	// Overview occupies index zero. Index returns -1 for a missing session.
	return slices.Index(m.tabSessionIDs, id) + 1
}

func (m *Model) applyActiveTabSelection() {
	m.activeTab = min(max(m.activeTab, 0), len(m.tabSessionIDs))
	if m.activeTab == 0 {
		m.leaveDetail(true)
		return
	}
	id := m.tabSessionIDs[m.activeTab-1]
	m.detailSession = id
	m.viewMode = viewModeDetail
	m.focusedSession = id
	m.cursorSession = id
}

// sessionByID locates a session by identifier if it exists in the snapshot.
func (m *Model) sessionByID(id string) (tmux.Session, bool) {
	for _, session := range m.sessions {
		if session.ID == id {
			return session, true
		}
	}
	return tmux.Session{}, false
}

// sessionExists reports whether the snapshot currently contains the session.
func (m *Model) sessionExists(id string) bool {
	_, ok := m.sessionByID(id)
	return ok
}

// isCollapsed reports whether the session card body is collapsed.
func (m *Model) isCollapsed(id string) bool {
	_, ok := m.collapsed[id]
	return ok
}

// toggleCollapsed flips the collapse state for the supplied session.
func (m *Model) toggleCollapsed(id string) {
	if id == "" {
		return
	}
	if m.isCollapsed(id) {
		delete(m.collapsed, id)
		return
	}
	m.collapsed[id] = struct{}{}
}

// clearCollapsed expands all sessions by clearing the collapsed set.
func (m *Model) clearCollapsed() {
	clear(m.collapsed)
}
