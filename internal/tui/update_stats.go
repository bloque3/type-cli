package tui

import tea "github.com/charmbracelet/bubbletea"

func (m Model) handleStatsKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "tab":
		m.screen = m.previousScreen
		return m, nil
	case "q":
		return m, tea.Quit
	}

	return m, nil
}
