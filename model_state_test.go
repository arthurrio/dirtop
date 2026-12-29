package main

import (
	"slices"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func pressKey(m Model, key rune) Model {
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{key}})
	return next.(Model)
}

func TestRefreshIntervals(t *testing.T) {
	m := Model{}
	if got := pressKey(m, 'i').interval(); got != time.Second {
		t.Errorf("no intervals: got %v, want 1s", got)
	}

	const start = 3
	m.intervals = parseIntervals("5, 1, 5,,1", start)
	want := []time.Duration{time.Second, 3 * time.Second, 5 * time.Second}
	if !slices.Equal(m.intervals, want) {
		t.Fatalf("intervals: got %v, want %v", m.intervals, want)
	}
	m.intervalIdx = findIntervalIdx(m.intervals, start)
	for _, i := range []int{1, 2, 0, 1} {
		if m.intervalIdx != i {
			t.Fatalf("got index %d, want %d", m.intervalIdx, i)
		}
		if got := m.interval(); got != want[i] {
			t.Fatalf("interval %d: got %v, want %v", i, got, want[i])
		}
		m = pressKey(m, 'i')
	}
}

func TestCycleMetrics(t *testing.T) {
	m := Model{}
	for _, stats := range []Stats{{Lines: 90, Files: 8, Dirs: 2}, {Lines: 110, Files: 9, Dirs: 3}} {
		next, _ := m.Update(ScanMsg(stats))
		m = next.(Model)
	}

	values := [][]int{{90, 110}, {8, 9}, {2, 3}}
	for _, i := range []int{0, 1, 2, 0} {
		if got := m.metricValues(); m.metricIdx != i || !slices.Equal(got, values[i]) {
			t.Fatalf("got metric %d: %v, want %d: %v", m.metricIdx, got, i, values[i])
		}
		m = pressKey(m, 'm')
	}
}

func TestCycleChartModes(t *testing.T) {
	m := Model{chartMode: ChartHorizBar, metricIdx: 1}
	for _, want := range []ChartMode{ChartBraille, ChartSparkline, ChartMultiLine, ChartDelta, ChartHorizBar} {
		m = pressKey(m, 'c')
		if m.chartMode != want {
			t.Fatalf("got chart mode %d, want %d", m.chartMode, want)
		}
		if want == ChartMultiLine {
			m = pressKey(m, 'm')
			if m.metricIdx != 1 || m.chartMode != ChartMultiLine {
				t.Fatalf("m changed multi-line selection: mode %d, metric %d", m.chartMode, m.metricIdx)
			}
		}
	}
}

func TestFormatIntervalAndAgo(t *testing.T) {
	for _, tc := range []struct {
		d        time.Duration
		interval string
		ago      string
	}{
		{0, "0s", "now"},
		{59 * time.Second, "59s", "-59s"},
		{time.Minute, "1m", "-1m"},
		{5 * time.Minute, "5m", "-5m"},
		{time.Hour, "60m", "-1h"},
	} {
		if got := formatInterval(tc.d); got != tc.interval {
			t.Errorf("formatInterval(%v) = %q, want %q", tc.d, got, tc.interval)
		}
		if got := formatAgo(tc.d); got != tc.ago {
			t.Errorf("formatAgo(%v) = %q, want %q", tc.d, got, tc.ago)
		}
	}
}
