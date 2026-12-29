package tui

import (
	"fmt"
	"image/color"
	"strings"
	"time"

	"tuick-tack/internal/protocol"
	"tuick-tack/internal/stats"
	"tuick-tack/internal/tui/canvas"
	"tuick-tack/internal/tui/copy"
	"tuick-tack/internal/tui/theme"
)

const (
	statsDateLayout        = "2006-01-02"
	statsHistoryPageSize   = 24
	statsSessionHeaderRows = 2
)

func (m *Model) statsPeriodDays() []protocol.StatsDay {
	daily := m.statsData.Daily
	if m.statsRange == statsRangeAll {
		if len(m.statsData.OlderDays) == 0 {
			return daily
		}
		days := append([]protocol.StatsDay(nil), m.statsData.OlderDays...)
		return append(days, daily...)
	}
	return daily[max(0, len(daily)-m.statsRangeDays()):]
}

// Group longer periods in equal calendar spans so empty time is visible too.
func (m *Model) statsTrend() ([]protocol.StatsDay, int) {
	days := m.statsPeriodDays()
	switch m.statsRange {
	case statsRange7, statsRange30:
		return days, 1
	}
	first := 0
	if m.statsRange == statsRangeAll {
		for first < len(days) && days[first].N == 0 {
			first++
		}
	}
	if first == len(days) {
		return nil, 1
	}
	start, err := time.Parse(statsDateLayout, days[first].Date)
	if err != nil {
		return nil, 1
	}
	end, err := time.Parse(statsDateLayout, days[len(days)-1].Date)
	if err != nil || end.Before(start) {
		return nil, 1
	}
	const daySeconds = 24 * 60 * 60
	count := int((end.Unix()-start.Unix())/daySeconds) + 1
	bin := 3
	if m.statsRange == statsRangeAll {
		bin = (count + 11) / 12
	}
	bars := make([]protocol.StatsDay, (count+bin-1)/bin)
	for i := range bars {
		bars[i].Date = start.AddDate(0, 0, i*bin).Format(statsDateLayout)
	}
	for _, day := range days[first:] {
		date, err := time.Parse(statsDateLayout, day.Date)
		if err == nil && !date.Before(start) && !date.After(end) {
			i := int((date.Unix()-start.Unix())/daySeconds) / bin
			bars[i].MS += day.MS
			bars[i].N += day.N
		}
	}
	return bars, bin
}

var statsOutcomes = [...]stats.Outcome{"", stats.Completed, stats.Stopped, stats.Replaced}
var statsOutcomeKeys = [...]copy.Key{copy.StatsAnyOutcome, copy.StatsOutcomeCompleted, copy.StatsOutcomeStopped, copy.StatsOutcomeReplaced}

func (m *Model) statsToday() time.Time {
	if p := m.statsData; p != nil && len(p.Daily) != 0 {
		if day, err := time.ParseInLocation(statsDateLayout, p.Daily[len(p.Daily)-1].Date, m.statsLocation()); err == nil {
			return day
		}
	}
	now := m.now().In(m.statsLocation())
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
}

func (m *Model) statsCalendarStart() time.Time {
	today := m.statsToday()
	if m.statsRange != statsRangeAll {
		return today.AddDate(0, 0, 1-m.statsRangeDays())
	}
	start := today.AddDate(0, 0, -7*(heatWeeks-1)-(int(today.Weekday())+6)%7)
	if len(m.statsData.OlderDays) > 0 {
		if oldest, err := time.ParseInLocation(statsDateLayout, m.statsData.OlderDays[0].Date, today.Location()); err == nil && oldest.Before(start) {
			return oldest
		}
	}
	return start
}

func (m *Model) statsSelectedDay() time.Time {
	today := m.statsToday()
	if day, err := time.ParseInLocation(statsDateLayout, m.statsDay, today.Location()); err == nil {
		if day.Before(m.statsCalendarStart()) {
			return m.statsCalendarStart()
		}
		if !day.After(today) {
			return day
		}
	}
	return today
}

func (m *Model) moveStatsDay(delta int) {
	if m.statsData == nil || m.statsData.Retained == 0 {
		return
	}
	day := m.statsSelectedDay().AddDate(0, 0, delta)
	if first := m.statsCalendarStart(); day.Before(first) {
		day = first
	}
	if today := m.statsToday(); day.After(today) {
		day = today
	}
	m.statsDay = day.Format(statsDateLayout)
	m.statsHeatHover = ""
	m.statsScroll = 0
}

func (m *Model) statsPeriod() protocol.StatsPeriod {
	if m.statsData == nil {
		return protocol.StatsPeriod{}
	}
	return m.statsData.Periods[m.statsRange]
}

func (m *Model) moveStatsPreset(delta int) {
	n := len(m.statsPeriod().Labels)
	if n == 0 {
		return
	}
	m.statsPreset = min(max(0, m.statsPreset+delta), n-1)
	_, _, _, h := m.statsContentArea()
	// The ranking begins after its heading and the selected preset summary.
	row := m.statsPreset + 4
	if row < m.statsScroll {
		m.statsScroll = row
	} else if row >= m.statsScroll+h {
		m.statsScroll = row - h + 1
	}
}

func (m *Model) openStatsPreset(index int) {
	labels := m.statsPeriod().Labels
	if index >= 0 && index < len(labels) {
		m.statsPreset = index
		m.openStatsDrill(statsTabPresets, labels[index].Label)
	}
}

func (m *Model) openStatsDay() {
	if m.statsData != nil && m.statsData.Retained > 0 {
		m.openStatsDrill(statsTabActivity, m.statsSelectedDay().Format(statsDateLayout))
	}
}

func (m *Model) openStatsDrill(from int, filter string) {
	m.statsTab = statsTabRecent
	m.statsFrom = from
	m.statsFilter = filter
	m.statsOutcome = 0
	m.statsHistoryPage = 0
	m.statsScroll = 0
}

func (m *Model) cycleStatsOutcome() {
	m.statsOutcome = (m.statsOutcome + 1) % len(statsOutcomes)
	m.statsHistoryPage = 0
	m.statsScroll = 0
}

func (m *Model) statsHistory() []protocol.StatsEvent {
	if m.statsData == nil {
		return nil
	}
	history := m.statsData.History
	loc := m.statsLocation()
	today := m.statsToday()
	start := today.AddDate(0, 0, 1-m.statsRangeDays())
	outcome := statsOutcomes[m.statsOutcome]
	var matches []protocol.StatsEvent
	for _, event := range history {
		when := time.UnixMilli(event.StartedMS).In(loc)
		if m.statsRange != statsRangeAll && (when.Before(start) || !when.Before(today.AddDate(0, 0, 1))) {
			continue
		}
		if outcome != "" && event.Outcome != string(outcome) {
			continue
		}
		if m.statsFrom == statsTabActivity && when.Format(statsDateLayout) != m.statsFilter {
			continue
		}
		if m.statsFrom == statsTabPresets && strings.TrimSpace(event.Label) != m.statsFilter {
			continue
		}
		matches = append(matches, event)
	}
	return matches
}

func statsLastHistoryPage(count int) int {
	return max(0, (count-1)/statsHistoryPageSize)
}

func (m *Model) clampStatsHistoryPage() {
	if m.statsTab == statsTabRecent {
		m.statsHistoryPage = min(m.statsHistoryPage, statsLastHistoryPage(len(m.statsHistory())))
	}
}

func (m *Model) moveStatsHistoryPage(delta int) {
	next := min(max(0, m.statsHistoryPage+delta), statsLastHistoryPage(len(m.statsHistory())))
	if next != m.statsHistoryPage {
		m.statsHistoryPage = next
		m.statsScroll = 0
	}
}

func statsLabelName(label string) string {
	if strings.TrimSpace(label) == "" {
		return copy.T(copy.StatsQuickCountdown)
	}
	return label
}

func (m *Model) statsSessionControls(c *canvas.Canvas, x, y, w int) {
	if m.statsTab != statsTabRecent {
		return
	}
	filter := "[f] " + copy.T(statsOutcomeKeys[m.statsOutcome])
	c.Text(x, y, filter, canvas.Fg(m.pal.Accent))
	m.addHit(x, y, canvas.Width(filter), 1, hitStatsOutcome, 0)
	count := len(m.statsHistory())
	if last := statsLastHistoryPage(count); last > 0 {
		page := fmt.Sprintf("[ %d/%d ]", m.statsHistoryPage+1, last+1)
		px := x + w - canvas.Width(page)
		c.Text(px, y, page, canvas.Fg(m.pal.Accent))
		m.addHit(px, y, 2, 1, hitStatsPage, -1)
		m.addHit(x+w-2, y, 2, 1, hitStatsPage, 1)
	}
}

func (m *Model) statsSessionRows(w int) ([]statLine, []int) {
	history := m.statsHistory()
	title := copy.T(copy.StatsRecent)
	switch m.statsFrom {
	case statsTabActivity:
		title = m.statsFilter
	case statsTabPresets:
		title = statsLabelName(m.statsFilter)
	}
	rows := []statLine{m.statsHeader(title, copy.T(copy.StatsSessionCount, len(history)), w)}
	if len(history) == 0 {
		return append(rows, statLine{statTxt(copy.T(copy.StatsNoMatches), m.pal.Muted)}), nil
	}
	page := min(m.statsHistoryPage, statsLastHistoryPage(len(history)))
	first := page * statsHistoryPageSize
	events := history[first:min(first+statsHistoryPageSize, len(history))]
	name, planned := copy.StatsSessionColumn, copy.StatsPlanned
	gap := 3
	if w < 48 {
		name, planned = copy.StatsSessionShort, copy.StatsPlanShort
		gap = 1
	}
	nameWidth := canvas.Width(copy.T(name))
	for _, event := range events {
		nameWidth = max(nameWidth, canvas.Width(statsLabelName(event.Label)))
	}
	fixedWidth := 5 + 7 + 7 + 9 + 4*gap
	nameWidth = min(nameWidth, w-fixedWidth)
	widths := [5]int{5, nameWidth, 7, 7, 9}
	header := [5]string{copy.T(copy.StatsStart), copy.T(name), copy.T(copy.StatsElapsed), copy.T(planned), copy.T(copy.StatsOutcome)}
	headerColors := [5]color.RGBA{m.pal.Muted, m.pal.Muted, m.pal.Muted, m.pal.Muted, m.pal.Muted}
	rows = append(rows, statsSessionLine(header, widths, gap, headerColors, true))
	dateBG := theme.Lerp(m.pal.Panel, m.pal.Border, 0.23)
	var day string
	var dateRows []int
	for _, event := range events {
		when := time.UnixMilli(event.StartedMS).In(m.statsLocation())
		date := when.Format(statsDateLayout)
		if date != day {
			if day != "" {
				rows = append(rows, nil)
			}
			day = date
			band := statBG(padRight(date, fixedWidth+nameWidth), m.pal.Accent, dateBG)
			band.bold = true
			dateRows = append(dateRows, len(rows))
			rows = append(rows, statLine{band})
		}
		outcome, col := copy.StatsOutcomeCompleted, m.pal.Accent2
		switch stats.Outcome(event.Outcome) {
		case stats.Stopped:
			outcome, col = copy.StatsOutcomeStopped, m.pal.Warn
		case stats.Replaced:
			outcome, col = copy.StatsOutcomeReplaced, m.pal.Muted
		}
		values := [5]string{when.Format("15:04"), statsLabelName(event.Label),
			statDuration(event.ElapsedMS), statDuration(event.PlannedMS), copy.T(outcome)}
		colors := [5]color.RGBA{m.pal.Muted, m.pal.Text, m.pal.Text, m.pal.Muted, col}
		rows = append(rows, statsSessionLine(values, widths, gap, colors, false))
	}
	return rows, dateRows
}

func statsSessionLine(values [5]string, widths [5]int, gap int, colors [5]color.RGBA, header bool) statLine {
	line := make(statLine, 0, 9)
	for i, value := range values {
		if i > 0 {
			line = append(line, statPad(gap))
		}
		text := fitText(value, widths[i])
		if i == 2 || i == 3 {
			text = padLeft(text, widths[i])
		} else {
			text = padRight(text, widths[i])
		}
		cell := statTxt(text, colors[i])
		cell.bold = header || i == 1
		line = append(line, cell)
	}
	return line
}
