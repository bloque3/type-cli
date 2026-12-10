package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/Camilo-845/type-cli/internal/game"
	"github.com/charmbracelet/x/ansi"
)

func TestActivityCountsGroupsResultsByDate(t *testing.T) {
	first := time.Date(2026, time.January, 4, 9, 0, 0, 0, time.UTC)
	results := []game.Result{
		{Date: first},
		{Date: first.Add(8 * time.Hour)},
		{Date: first.AddDate(0, 0, 1)},
	}

	got := activityCounts(results)
	if got["2026-01-04"] != 2 {
		t.Errorf("activity on 2026-01-04 = %d, want 2", got["2026-01-04"])
	}
	if got["2026-01-05"] != 1 {
		t.Errorf("activity on 2026-01-05 = %d, want 1", got["2026-01-05"])
	}
}

func TestActivityLevelIncreasesWithDailyRuns(t *testing.T) {
	tests := []struct {
		runs int
		want int
	}{
		{runs: 0, want: 0},
		{runs: 1, want: 1},
		{runs: 2, want: 2},
		{runs: 3, want: 3},
		{runs: 4, want: 4},
		{runs: 8, want: 4},
	}

	for _, tt := range tests {
		if got := activityLevel(tt.runs); got != tt.want {
			t.Errorf("activityLevel(%d) = %d, want %d", tt.runs, got, tt.want)
		}
	}
}

func TestActivityCellsUseOpacityLevelsAndConsistentGlyph(t *testing.T) {
	for level := 0; level <= activityMaxLevel; level++ {
		cell := activityCell(level)
		if !strings.Contains(cell, "■") {
			t.Errorf("activityCell(%d) = %q, want ■ glyph", level, cell)
		}
		if strings.Contains(cell, "·") {
			t.Errorf("activityCell(%d) = %q, want only ■ glyph", level, cell)
		}
	}

	if !activityStyle(1).GetFaint() {
		t.Error("level 1 should use dim green")
	}
	if activityStyle(2).GetFaint() {
		t.Error("level 2 should use standard green")
	}
	if !activityStyle(4).GetBold() {
		t.Error("level 4 should use bold bright green")
	}
}

func TestActivityCalendarWrapsToFitNarrowWidth(t *testing.T) {
	now := time.Date(2026, time.June, 15, 12, 0, 0, 0, time.UTC)
	got := renderActivityCalendar(nil, now, 35)
	if got == "" {
		t.Fatal("expected a rendered calendar")
	}
	if !strings.Contains(ansi.Strip(got), "■ ■") {
		t.Error("calendar cells should be separated by spaces")
	}

	// A narrow layout splits the year into multiple calendar blocks.
	if lines := strings.Count(got, "\n") + 1; lines < 16 {
		t.Errorf("calendar has %d lines, want at least 16 for wrapped blocks", lines)
	}
}
