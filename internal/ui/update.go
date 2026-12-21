// File update.go contains the Bubble Tea update loop and helper workflow that
// react to incoming messages.
package ui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/steipete/tmuxwatch/internal/tmux"
)

// Update processes Bubble Tea messages and routes them to specialised
// handlers, returning the next command to execute.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updatePreviewDimensions(m.filteredSessionCount())
	case tea.KeyMsg:
		if _, ok := msg.(tea.KeyPressMsg); !ok {
			return m, nil
		}
		if m.paletteOpen {
			return m.handlePaletteKey(msg)
		}
		if m.searching {
			return m.handleSearchKey(msg)
		}
		if handled, cmd := m.handleGlobalKey(msg); handled {
			return m, cmd
		}
		if handled, cmd := m.handleFocusedKey(msg); handled {
			return m, cmd
		}
	case tea.MouseMsg:
		return m.handleMouse(msg)
	case snapshotMsg:
		m.inflight = false
		m.err = nil
		m.lastUpdated = msg.snapshot.Timestamp
		m.sessions = msg.snapshot.Sessions
		m.clearUnavailableFocus()
		if m.detailSession != "" && !m.sessionExists(m.detailSession) {
			m.leaveDetail(true)
		}
		for id := range m.collapsed {
			if !m.sessionExists(id) {
				delete(m.collapsed, id)
			}
		}
		m.updateStaleSessions()
		cmd := m.ensurePreviewsAndCapture()
		m.updatePreviewDimensions(m.filteredSessionCount())
		return m, tea.Batch(scheduleTick(m.pollInterval), cmd)
	case errMsg:
		m.inflight = false
		m.err = msg.err
		return m, scheduleTick(m.pollInterval)
	case statusMsg:
		m.showToast(string(msg))
	case paneContentMsg:
		if preview, ok := m.previews[msg.sessionID]; ok && preview.paneID == msg.paneID {
			content := strings.TrimRight(msg.text, "\n")
			if msg.err != nil {
				content = "Pane capture error: " + msg.err.Error()
			}
			changed := content != preview.lastContent
			if changed || preview.captureFailed || msg.err != nil {
				wasAtBottom := preview.viewport.AtBottom()
				preview.viewport.SetContent(content)
				if wasAtBottom {
					preview.viewport.GotoBottom()
				}
			}
			// Compare against the last successful sample, never an error banner.
			preview.captureFailed = msg.err != nil
			if msg.err == nil {
				if changed && preview.sampled {
					preview.lastChanged = time.Now()
					m.updateStaleSessions()
				}
				preview.lastContent = content
				preview.sampled = true
			}
		}
	case paneVarsMsg:
		if preview, ok := m.previews[msg.sessionID]; ok && preview.paneID == msg.paneID {
			if msg.err != nil {
				preview.vars = map[string]string{"error": msg.err.Error()}
			} else {
				preview.vars = msg.vars
			}
		}
	case killSessionsMsg:
		if len(msg.ids) == 0 {
			return m, nil
		}
		for _, id := range msg.ids {
			if m.focusedSession == id {
				m.focusedSession = ""
			}
			if m.detailSession == id {
				m.leaveDetail(true)
			}
			if m.cursorSession == id {
				m.cursorSession = ""
			}
			delete(m.previews, id)
			delete(m.hidden, id)
			delete(m.stale, id)
			delete(m.collapsed, id)
		}
		m.inflight = true
		return m, fetchSnapshotCmd(m.client)
	case tickMsg:
		if m.inflight {
			return m, nil
		}
		m.inflight = true
		return m, fetchSnapshotCmd(m.client)
	}
	return m, nil
}

// ensurePreviewsAndCapture keeps track of per-session previews and captures
// fresh content for their active panes.
func (m *Model) ensurePreviewsAndCapture() tea.Cmd {
	captureOrder := m.captureOrder()
	active := make(map[string]struct{}, len(m.sessions))
	var cmds []tea.Cmd
	captureBudget := maxCapturesPerTick
	for _, session := range captureOrder {
		if m.isHidden(session.ID) {
			continue
		}
		active[session.ID] = struct{}{}

		collapsed := m.isCollapsed(session.ID)
		isFocused := session.ID == m.focusedSession
		inDetail := m.viewMode == viewModeDetail && m.detailSession == session.ID
		window, ok := activeWindow(session)
		if !ok {
			continue
		}
		pane, ok := activePane(window)
		if !ok {
			continue
		}
		preview := m.previews[session.ID]
		if preview == nil {
			vp := viewportFor(innerDimension{
				width:  m.width,
				height: m.height,
			})
			preview = &sessionPreview{viewport: &vp}
			m.previews[session.ID] = preview
		}
		if preview.paneID != pane.ID {
			preview.viewport.SetContent("")
			preview.paneID = pane.ID
			preview.lastContent = ""
			preview.captureFailed = false
			preview.sampled = false
			preview.vars = nil
		}
		if isFocused || inDetail || (!collapsed && captureBudget > 0) {
			captureBudget--
			lines := captureLinesFor(preview.viewport.Height())
			cmds = append(cmds, fetchPaneContentCmd(m.client, session.ID, pane.ID, lines))
		}
		if session.ID == m.focusedSession {
			cmds = append(cmds, fetchPaneVarsCmd(m.client, session.ID, pane.ID))
		}
	}
	for sessionID := range m.previews {
		if _, ok := active[sessionID]; !ok {
			delete(m.previews, sessionID)
		}
	}
	if len(cmds) == 0 {
		return nil
	}
	return tea.Batch(cmds...)
}

// captureOrder returns sessions in the order we should attempt pane captures,
// prioritising focused/detail sessions and rotating through the rest so work
// is spread across ticks.
func (m *Model) captureOrder() []tmux.Session {
	if len(m.sessions) == 0 {
		return nil
	}

	ordered := make([]tmux.Session, 0, len(m.sessions))
	seen := make(map[string]struct{}, len(m.sessions))

	add := func(id string) {
		if id == "" {
			return
		}
		if _, ok := seen[id]; ok {
			return
		}
		if session, ok := m.sessionByID(id); ok {
			ordered = append(ordered, session)
			seen[id] = struct{}{}
		}
	}

	add(m.focusedSession)
	if m.viewMode == viewModeDetail {
		add(m.detailSession)
	}
	add(m.cursorSession)

	start := m.captureOffset % len(m.sessions)
	for i := 0; i < len(m.sessions); i++ {
		session := m.sessions[(start+i)%len(m.sessions)]
		if _, ok := seen[session.ID]; ok {
			continue
		}
		ordered = append(ordered, session)
	}

	m.captureOffset = (start + 1) % len(m.sessions)

	return ordered
}

// filteredSessions applies the active search filter and hidden toggles to the
// current snapshot.
func (m *Model) filteredSessions() []tmux.Session {
	if m.viewMode == viewModeDetail && m.detailSession != "" {
		if session, ok := m.sessionByID(m.detailSession); ok {
			return []tmux.Session{session}
		}
		m.leaveDetail(true)
	}
	return m.filteredSessionsFull()
}

func (m *Model) clearUnavailableFocus() {
	if m.focusedSession == "" {
		return
	}
	session, ok := m.sessionByID(m.focusedSession)
	if !ok || m.isHidden(session.ID) || (m.searchQuery != "" && !sessionMatches(session, strings.ToLower(m.searchQuery))) {
		m.focusedSession = ""
		m.resetCtrlC()
	}
}

func (m *Model) filteredSessionsFull() []tmux.Session {
	var out []tmux.Session
	query := strings.ToLower(m.searchQuery)
	for _, session := range m.sessions {
		if m.isHidden(session.ID) {
			continue
		}
		if query == "" || sessionMatches(session, query) {
			out = append(out, session)
		}
	}
	return out
}

// filteredSessionCount provides a quick count for layout calculations.
func (m *Model) filteredSessionCount() int {
	return len(m.filteredSessions())
}

// captureLinesFor determines how many lines to capture for a viewport height.
func captureLinesFor(height int) int {
	return min(maxCaptureLines, max(minCaptureLines, height+captureSlackLines))
}
