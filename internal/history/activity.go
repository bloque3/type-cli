package history

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/Camilo-845/type-cli/internal/game"
	"github.com/Camilo-845/type-cli/internal/paths"
)

type Activity struct {
	TotalRuns       int            `json:"total_runs"`
	PersonalBestWPM float64        `json:"personal_best_wpm"`
	DailyRuns       map[string]int `json:"daily_runs"`
}

func activityPath() (string, error) {
	dir, err := paths.AppDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "activity.json"), nil
}

func LoadActivity() (Activity, error) {
	path, err := activityPath()
	if err != nil {
		return Activity{}, err
	}

	data, err := os.ReadFile(path)
	if err == nil {
		var activity Activity
		if err := json.Unmarshal(data, &activity); err != nil {
			return Activity{}, err
		}
		if activity.DailyRuns == nil {
			activity.DailyRuns = make(map[string]int)
		}
		return activity, nil
	}
	if !os.IsNotExist(err) {
		return Activity{}, err
	}

	// Migrate the history available before daily activity tracking existed.
	results, err := Load()
	if err != nil {
		return Activity{}, err
	}
	return ActivityFromResults(results), nil
}

func SaveActivity(activity Activity) error {
	dir, err := paths.AppDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	path, err := activityPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(activity, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func ActivityFromResults(results []game.Result) Activity {
	activity := Activity{
		TotalRuns: len(results),
		DailyRuns: make(map[string]int),
	}
	for _, result := range results {
		activity.DailyRuns[result.Date.Format("2006-01-02")]++
		if result.WPM > activity.PersonalBestWPM {
			activity.PersonalBestWPM = result.WPM
		}
	}
	return activity
}

func (a *Activity) Add(result game.Result) {
	if a.DailyRuns == nil {
		a.DailyRuns = make(map[string]int)
	}
	a.TotalRuns++
	a.DailyRuns[result.Date.Format("2006-01-02")]++
	if result.WPM > a.PersonalBestWPM {
		a.PersonalBestWPM = result.WPM
	}
}
