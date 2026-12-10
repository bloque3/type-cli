package tui

import (
	"fmt"
	"time"

	hg "github.com/Camilo-845/type-cli/internal/history"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) viewStats() string {
	summary := hg.Summarize(m.results)
	summary.TotalRuns = m.activity.TotalRuns
	if m.activity.PersonalBestWPM > summary.PersonalBestWPM {
		summary.PersonalBestWPM = m.activity.PersonalBestWPM
	}
	title := titleStyle.Render("Typing Stats")

	labelStyle := lipgloss.NewStyle().Foreground(subtle)
	valueStyle := lipgloss.NewStyle().Bold(true).Foreground(green)
	var summaryLines []string
	if m.width < 50 {
		summaryLines = []string{
			fmt.Sprintf("%s %s  •  %s %s",
				labelStyle.Render("Tests:"),
				valueStyle.Render(fmt.Sprint(summary.TotalRuns)),
				labelStyle.Render("Best:"),
				resultWpmStyle.Render(fmt.Sprintf("%.0f WPM", summary.PersonalBestWPM))),
			fmt.Sprintf("%s %s  •  %s %s",
				labelStyle.Render(fmt.Sprintf("Last %d avg:", summary.RecentRuns)),
				valueStyle.Render(fmt.Sprintf("%.0f WPM", summary.RecentAverageWPM)),
				valueStyle.Render(fmt.Sprintf("%.1f%%", summary.RecentAverageAccuracy)),
				labelStyle.Render("acc")),
		}
	} else {
		summaryLines = []string{
			fmt.Sprintf("%s %s  •  %s %s",
				labelStyle.Render("Completed tests:"),
				valueStyle.Render(fmt.Sprint(summary.TotalRuns)),
				labelStyle.Render("Personal best:"),
				resultWpmStyle.Render(fmt.Sprintf("%.0f WPM", summary.PersonalBestWPM))),
			fmt.Sprintf("%s %s  •  %s %s",
				labelStyle.Render(fmt.Sprintf("Last %d average:", summary.RecentRuns)),
				valueStyle.Render(fmt.Sprintf("%.0f WPM", summary.RecentAverageWPM)),
				valueStyle.Render(fmt.Sprintf("%.1f%%", summary.RecentAverageAccuracy)),
				labelStyle.Render("accuracy")),
		}
	}

	calendarTitle := historyHeaderStyle.Render("Activity — last 12 months")
	calendar := renderActivityCalendarCounts(m.activity.DailyRuns, time.Now(), m.width)
	legend := activityCalendarLegend()

	message := ""
	if m.activity.TotalRuns == 0 {
		messageText := "Complete a typing test to start your activity calendar"
		if m.width < 60 {
			messageText = "Complete a test to start your activity calendar"
		}
		if m.width < 40 {
			messageText = "Complete a test to begin"
		}
		message = subtitleStyle.Render(messageText)
	}

	help := helpStyle.Render("[tab/esc] back    [q] quit")
	items := []string{title}
	for _, line := range summaryLines {
		items = append(items, line)
	}
	items = append(items, "", calendarTitle, calendar, legend)
	if message != "" {
		items = append(items, "", message)
	}
	items = append(items, "", help)

	return renderContainer(m.width,
		lipgloss.JoinVertical(lipgloss.Center, items...),
	)
}
