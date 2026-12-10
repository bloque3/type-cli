package tui

import (
	"fmt"
	"strings"

	hg "github.com/Camilo-845/type-cli/internal/history"
	"github.com/charmbracelet/lipgloss"
)

const maxHistoryVisibleEntries = 15

func (m Model) viewHistory() string {
	title := titleStyle.Render("History")

	if len(m.results) == 0 {
		return renderContainer(m.width,
			lipgloss.JoinVertical(lipgloss.Center,
				title,
				"",
				subtitleStyle.Render("No tests completed yet"),
				"",
				helpStyle.Render("[tab/esc] back    [q] quit"),
			),
		)
	}

	narrow := m.width < 60
	summary := hg.Summarize(m.results)
	summary.TotalRuns = m.activity.TotalRuns
	if m.activity.PersonalBestWPM > summary.PersonalBestWPM {
		summary.PersonalBestWPM = m.activity.PersonalBestWPM
	}
	summaryLines := renderHistorySummary(summary, narrow)

	var header string
	if narrow {
		header = historyHeaderStyle.Render(fmt.Sprintf("  %-8s  %-5s  %6s  %5s",
			"date", "mode", "wpm", "acc"))
	} else {
		header = historyHeaderStyle.Render(fmt.Sprintf("  %-12s  %-6s  %-12s  %8s  %6s",
			"date", "mode", "words", "wpm", "acc"))
	}

	total := len(m.results)
	pageSize := m.historyPageSize()
	maxScroll := max(total-pageSize, 0)
	scroll := min(max(m.historyScroll, 0), maxScroll)
	newest := total - 1 - scroll
	oldest := max(newest-pageSize+1, 0)

	var items []string
	items = append(items, title)
	for _, line := range summaryLines {
		items = append(items, line)
	}
	items = append(items, "")
	items = append(items, header)

	for i := newest; i >= oldest; i-- {
		r := m.results[i]

		style := historyItemStyle
		if i == newest {
			style = historySelectedStyle
		}

		durationText := fmt.Sprintf("%ds", r.Duration)
		if r.Mode == "words" {
			durationText = fmt.Sprintf("%dw", r.WordCount)
		}

		wordList := r.WordList
		if narrow {
			wordList = truncateHistoryText(wordList, 8)
		} else {
			wordList = truncateHistoryText(wordList, 12)
		}

		var line string
		if narrow {
			line = style.Render(fmt.Sprintf("  %-8s  %-5s  %6.0f  %5.1f%%",
				r.Date.Format("01-02"),
				durationText,
				r.WPM,
				r.Accuracy,
			))
		} else {
			line = style.Render(fmt.Sprintf("  %-12s  %-6s  %s  %6.0f  %5.1f%%",
				r.Date.Format("2006-01-02"),
				durationText,
				padHistoryText(wordList, 12),
				r.WPM,
				r.Accuracy,
			))
		}
		items = append(items, line)
	}

	firstShown := oldest + 1
	lastShown := newest + 1
	var helpText string
	if narrow {
		helpText = fmt.Sprintf("[↑/↓] scroll · %d-%d/%d\n[tab/esc] back  [q] quit",
			firstShown, lastShown, total)
	} else {
		helpText = fmt.Sprintf("[↑/↓] scroll  ·  %d-%d/%d  ·  [tab/esc] back  [q] quit",
			firstShown, lastShown, total)
	}
	help := helpStyle.Render(helpText)

	items = append(items, "")
	items = append(items, help)

	return renderContainer(m.width,
		lipgloss.JoinVertical(lipgloss.Left, items...),
	)
}

func renderHistorySummary(summary hg.Summary, narrow bool) []string {
	labelStyle := lipgloss.NewStyle().Foreground(subtle)
	valueStyle := lipgloss.NewStyle().Bold(true).Foreground(green)

	if narrow {
		return []string{
			fmt.Sprintf("%s %s  •  %s %s",
				valueStyle.Render(fmt.Sprint(summary.TotalRuns)),
				labelStyle.Render("runs"),
				labelStyle.Render("best"),
				resultWpmStyle.Render(fmt.Sprintf("%.0f WPM", summary.PersonalBestWPM))),
			fmt.Sprintf("%s %s  •  %s",
				labelStyle.Render(fmt.Sprintf("Last%d", summary.RecentRuns)),
				valueStyle.Render(fmt.Sprintf("%.0fWPM", summary.RecentAverageWPM)),
				valueStyle.Render(fmt.Sprintf("%.1f%% acc", summary.RecentAverageAccuracy))),
		}
	}

	return []string{
		fmt.Sprintf("%s %s  •  %s %s",
			labelStyle.Render("Runs:"),
			valueStyle.Render(fmt.Sprint(summary.TotalRuns)),
			labelStyle.Render("Personal best:"),
			resultWpmStyle.Render(fmt.Sprintf("%.0f WPM", summary.PersonalBestWPM))),
		fmt.Sprintf("%s %s  •  %s %s",
			labelStyle.Render(fmt.Sprintf("Last %d avg:", summary.RecentRuns)),
			valueStyle.Render(fmt.Sprintf("%.0f WPM", summary.RecentAverageWPM)),
			valueStyle.Render(fmt.Sprintf("%.1f%%", summary.RecentAverageAccuracy)),
			labelStyle.Render("accuracy")),
	}
}

func (m Model) historyPageSize() int {
	if m.height <= 0 {
		return maxHistoryVisibleEntries
	}
	return min(max(m.height-9, 1), maxHistoryVisibleEntries)
}

func truncateHistoryText(value string, maxWidth int) string {
	if lipgloss.Width(value) <= maxWidth {
		return value
	}
	if maxWidth <= 0 {
		return ""
	}

	const ellipsis = "…"
	targetWidth := maxWidth - lipgloss.Width(ellipsis)
	var result strings.Builder
	width := 0
	for _, r := range value {
		char := string(r)
		charWidth := lipgloss.Width(char)
		if width+charWidth > targetWidth {
			break
		}
		result.WriteRune(r)
		width += charWidth
	}
	return result.String() + ellipsis
}

func padHistoryText(value string, width int) string {
	return value + strings.Repeat(" ", max(width-lipgloss.Width(value), 0))
}
