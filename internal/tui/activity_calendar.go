package tui

import (
	"strings"
	"time"

	"github.com/Camilo-845/type-cli/internal/game"
	"github.com/charmbracelet/lipgloss"
)

const (
	activityCalendarWeeks = 52
	activityMaxLevel      = 4
	activityCellWidth     = 2
)

func activityCounts(results []game.Result) map[string]int {
	counts := make(map[string]int)
	for _, result := range results {
		counts[result.Date.Format("2006-01-02")]++
	}
	return counts
}

func activityLevel(count int) int {
	if count <= 0 {
		return 0
	}
	if count > activityMaxLevel {
		return activityMaxLevel
	}
	return count
}

func renderActivityCalendar(results []game.Result, now time.Time, width int) string {
	return renderActivityCalendarCounts(activityCounts(results), now, width)
}

func renderActivityCalendarCounts(counts map[string]int, now time.Time, width int) string {
	today := dateOnly(now)
	start := startOfWeek(today).AddDate(0, 0, -7*(activityCalendarWeeks-1))
	monthLabels := activityMonthLabels(start, today)

	// Keep the full year visible on a line when possible, and wrap the weeks
	// into additional calendar blocks on narrower terminals.
	weeksPerBlock := activityCalendarWeeks
	if width > 0 && width < activityCalendarWeeks*activityCellWidth+8 {
		weeksPerBlock = max((width-5)/activityCellWidth, 1)
	}

	var blocks []string
	for firstWeek := 0; firstWeek < activityCalendarWeeks; firstWeek += weeksPerBlock {
		lastWeek := min(firstWeek+weeksPerBlock, activityCalendarWeeks)
		blocks = append(blocks, renderCalendarBlock(
			start,
			today,
			counts,
			monthLabels,
			firstWeek,
			lastWeek,
			width >= activityCalendarWeeks*activityCellWidth+8,
		))
	}
	return strings.Join(blocks, "\n")
}

func renderCalendarBlock(
	start time.Time,
	today time.Time,
	counts map[string]int,
	monthLabels map[int]string,
	firstWeek int,
	lastWeek int,
	showWeekdays bool,
) string {
	const daysInWeek = 7

	gridWidth := lastWeek - firstWeek
	labelWidth := 0
	if showWeekdays {
		labelWidth = 3
	}

	monthRow := make([]rune, (gridWidth-1)*activityCellWidth+1)
	for i := range monthRow {
		monthRow[i] = ' '
	}
	for week, label := range monthLabels {
		if week < firstWeek || week >= lastWeek {
			continue
		}
		column := (week - firstWeek) * activityCellWidth
		for i, r := range label {
			if column+i < len(monthRow) {
				monthRow[column+i] = r
			}
		}
	}

	lines := []string{
		strings.Repeat(" ", labelWidth) + lipgloss.NewStyle().Foreground(subtle).Render(string(monthRow)),
	}

	weekdayNames := [...]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	for weekday := 0; weekday < daysInWeek; weekday++ {
		var row strings.Builder
		if showWeekdays && weekday%2 == 0 {
			row.WriteString(lipgloss.NewStyle().Foreground(subtle).Render(weekdayNames[weekday] + " "))
		} else if showWeekdays {
			row.WriteString("   ")
		}

		for week := firstWeek; week < lastWeek; week++ {
			date := start.AddDate(0, 0, week*daysInWeek+weekday)
			count := 0
			if !date.After(today) {
				count = counts[date.Format("2006-01-02")]
			}
			if week > firstWeek {
				row.WriteByte(' ')
			}
			row.WriteString(activityCell(count))
		}
		lines = append(lines, row.String())
	}

	return strings.Join(lines, "\n")
}

func activityCell(count int) string {
	level := activityLevel(count)
	if level == 0 {
		return activityStyle(level).Render("·")
	}
	return activityStyle(level).Render("■")
}

func activityStyle(level int) lipgloss.Style {
	switch level {
	case 0:
		return lipgloss.NewStyle().Foreground(subtle)
	case 1:
		return lipgloss.NewStyle().Foreground(green).Faint(true)
	case 2:
		return lipgloss.NewStyle().Foreground(green)
	case 3:
		return lipgloss.NewStyle().Foreground(brightGreen)
	default:
		return lipgloss.NewStyle().Foreground(brightGreen).Bold(true)
	}
}

func activityMonthLabels(start, today time.Time) map[int]string {
	labels := make(map[int]string)
	labels[0] = start.Month().String()[:3]

	for offset := range activityCalendarWeeks * 7 {
		date := start.AddDate(0, 0, offset)
		if date.After(today) {
			break
		}
		if date.Day() == 1 {
			labels[offset/7] = date.Month().String()[:3]
		}
	}
	return labels
}

func activityCalendarLegend() string {
	var items []string
	for level := 0; level <= activityMaxLevel; level++ {
		glyph := "■"
		if level == 0 {
			glyph = "·"
		}
		items = append(items, activityStyle(level).Render(glyph))
	}
	subtleStyle := lipgloss.NewStyle().Foreground(subtle)
	return subtleStyle.Render("Less ") + strings.Join(items, " ") + subtleStyle.Render(" More")
}

func dateOnly(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
}

func startOfWeek(date time.Time) time.Time {
	return date.AddDate(0, 0, -int(date.Weekday()))
}
