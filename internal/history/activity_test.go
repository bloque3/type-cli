package history

import (
	"testing"
	"time"

	"github.com/Camilo-845/type-cli/internal/game"
)

func TestActivityPersistsRunsBeyondHistoryLimit(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	date := time.Date(2026, time.April, 3, 10, 0, 0, 0, time.UTC)
	results := make([]game.Result, MaxHistoryEntries)
	for i := range results {
		wpm := float64(i)
		if i == 0 {
			wpm = 1000
		}
		results[i] = game.Result{
			Date: date.AddDate(0, 0, i),
			WPM:  wpm,
		}
	}
	if err := Save(results); err != nil {
		t.Fatalf("seed history: %v", err)
	}

	// With no activity file yet, existing history seeds the all-time totals.
	activity, err := LoadActivity()
	if err != nil {
		t.Fatalf("load migrated activity: %v", err)
	}
	if activity.TotalRuns != MaxHistoryEntries {
		t.Fatalf("migrated total = %d, want %d", activity.TotalRuns, MaxHistoryEntries)
	}
	if got := activity.DailyRuns["2026-04-03"]; got != 1 {
		t.Fatalf("migrated daily total = %d, want 1", got)
	}

	newResult := game.Result{Date: date.AddDate(0, 0, MaxHistoryEntries), WPM: 200}
	if err := Append(newResult); err != nil {
		t.Fatalf("append result: %v", err)
	}

	results, err = Load()
	if err != nil {
		t.Fatalf("load capped history: %v", err)
	}
	if len(results) != MaxHistoryEntries {
		t.Fatalf("history length = %d, want %d", len(results), MaxHistoryEntries)
	}
	if results[len(results)-1].WPM != newResult.WPM {
		t.Errorf("newest WPM = %.0f, want %.0f", results[len(results)-1].WPM, newResult.WPM)
	}
	for _, result := range results {
		if result.Date.Format("2006-01-02") == "2026-04-03" {
			t.Fatal("oldest result should have rolled out of capped history")
		}
		if result.WPM == 1000 {
			t.Fatal("old personal-best result should have rolled out of capped history")
		}
	}

	activity, err = LoadActivity()
	if err != nil {
		t.Fatalf("load persisted activity: %v", err)
	}
	if activity.TotalRuns != MaxHistoryEntries+1 {
		t.Errorf("all-time total = %d, want %d", activity.TotalRuns, MaxHistoryEntries+1)
	}
	if got := activity.DailyRuns["2026-04-03"]; got != 1 {
		t.Errorf("old activity total = %d, want 1", got)
	}
	if got := activity.DailyRuns["2026-07-12"]; got != 1 {
		t.Errorf("new activity total = %d, want 1", got)
	}
	if activity.PersonalBestWPM != 1000 {
		t.Errorf("all-time personal best = %.0f, want 1000", activity.PersonalBestWPM)
	}
}
