package tui

import (
	"testing"

	"github.com/Camilo-845/type-cli/internal/game"
	tea "github.com/charmbracelet/bubbletea"
)

func TestHistoryPageSizeAdaptsToTerminalHeight(t *testing.T) {
	tests := []struct {
		height int
		want   int
	}{
		{height: 24, want: 15},
		{height: 15, want: 6},
		{height: 2, want: 1},
		{height: 0, want: 15},
	}

	for _, tt := range tests {
		m := Model{height: tt.height}
		if got := m.historyPageSize(); got != tt.want {
			t.Errorf("historyPageSize() at height %d = %d, want %d", tt.height, got, tt.want)
		}
	}
}

func TestTruncateHistoryTextRespectsDisplayWidth(t *testing.T) {
	tests := []struct {
		value string
		width int
		want  string
	}{
		{value: "spanish", width: 4, want: "spa…"},
		{value: "日本語", width: 5, want: "日本…"},
		{value: "go", width: 4, want: "go"},
	}

	for _, tt := range tests {
		if got := truncateHistoryText(tt.value, tt.width); got != tt.want {
			t.Errorf("truncateHistoryText(%q, %d) = %q, want %q",
				tt.value, tt.width, got, tt.want)
		}
	}
}

func TestHistoryTabReturnsToPreviousScreen(t *testing.T) {
	m := Model{
		screen:         screenHistory,
		previousScreen: screenResults,
		results:        []game.Result{{}},
		height:         24,
	}
	updated, _ := m.handleHistoryKey(tea.KeyMsg{Type: tea.KeyTab})
	if got := updated.(Model).screen; got != screenResults {
		t.Errorf("screen after tab = %v, want results screen", got)
	}
}
