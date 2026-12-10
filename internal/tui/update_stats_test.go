package tui

import (
	"testing"

	"github.com/Camilo-845/type-cli/internal/config"
	tea "github.com/charmbracelet/bubbletea"
)

func TestStatsShortcutOpensStatsScreen(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	m := Model{
		screen: screenMenu,
		cfg:    config.DefaultConfig(),
		cursor: 0,
	}
	updated, _ := m.handleMenuKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	if got := updated.(Model).screen; got != screenStats {
		t.Errorf("screen = %v, want stats screen", got)
	}
}

func TestStatsShortcutDoesNotBreakLanguageFiltering(t *testing.T) {
	m := Model{
		screen: screenMenu,
		cfg:    config.DefaultConfig(),
		cursor: 2,
	}
	updated, _ := m.handleMenuKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	got := updated.(Model)
	if !got.filtering || got.filterText != "s" {
		t.Errorf("filter state = (%v, %q), want (true, \"s\")", got.filtering, got.filterText)
	}
}

func TestStatsScreenReturnsToMenu(t *testing.T) {
	m := Model{screen: screenStats}
	updated, _ := m.handleStatsKey(tea.KeyMsg{Type: tea.KeyEscape})
	if got := updated.(Model).screen; got != screenMenu {
		t.Errorf("screen = %v, want menu screen", got)
	}
}
