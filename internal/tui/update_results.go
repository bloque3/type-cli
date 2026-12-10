package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) handleResultKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	switch key {
	case "q":
		return m, tea.Quit

	case "h":
		m.previousScreen = m.screen
		m.screen = screenHistory
		m.historyScroll = 0
		m.refreshHistory()
		return m, nil

	case "s":
		m.previousScreen = m.screen
		m.screen = screenStats
		m.refreshHistory()
		return m, nil

	case "r", "enter", " ":
		fallthrough
	case "esc", "tab":
		m.screen = screenMenu
		m.result = nil
		m.gm = nil
		return m, nil
	}

	return m, nil
}

func (m Model) handleHistoryKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	maxScroll := max(len(m.results)-m.historyPageSize(), 0)
	m.historyScroll = min(max(m.historyScroll, 0), maxScroll)

	switch key {
	case "q":
		return m, tea.Quit

	case "j", "down":
		if m.historyScroll < maxScroll {
			m.historyScroll++
		}

	case "k", "up":
		if m.historyScroll > 0 {
			m.historyScroll--
		}

	case "esc", "tab":
		m.screen = m.previousScreen
		m.historyScroll = 0
		return m, nil

	case "r", "enter", " ":
		m.screen = screenMenu
		m.result = nil
		m.gm = nil
		return m, nil
	}

	return m, nil
}
