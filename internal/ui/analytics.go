package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/tesso/corescope-tui/internal/store"
)

type analyticsModel struct {
	width, height int
	section       int // 0 = RF, 1 = topology
	rf            []store.Bar
	topology      []store.Bar
	rfErr         error
	topoErr       error
}

func newAnalyticsModel() analyticsModel {
	return analyticsModel{}
}

func (m *analyticsModel) SetSize(w, h int) {
	m.width, m.height = w, h
}

func (m analyticsModel) Update(msg tea.Msg) (analyticsModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "left", "h", "right", "l", "tab":
			m.section = 1 - m.section
		}
	}
	return m, nil
}

func (m analyticsModel) View() string {
	var title string
	var bars []store.Bar
	var err error
	if m.section == 0 {
		title, bars, err = "RF Signal Stats (SNR/RSSI)", m.rf, m.rfErr
	} else {
		title, bars, err = "Topology (hops / repeaters)", m.topology, m.topoErr
	}

	var b strings.Builder
	b.WriteString(titleStyle.Render(title))
	b.WriteString("\n\n")
	if err != nil {
		b.WriteString(errStyle.Render("failed to load: " + err.Error()))
	} else if len(bars) == 0 {
		b.WriteString(helpStyle.Render("loading... (topology can be several MB on a busy instance, may take a moment)"))
	} else {
		b.WriteString(renderBarChart(bars, m.width))
	}
	b.WriteString("\n\n")
	b.WriteString(helpStyle.Render("[←/→ or tab to switch RF / Topology]"))
	return b.String()
}

func renderBarChart(bars []store.Bar, width int) string {
	maxVal := 0.0
	labelWidth := 0
	for _, bar := range bars {
		if bar.Value > maxVal {
			maxVal = bar.Value
		}
		if len(bar.Label) > labelWidth {
			labelWidth = len(bar.Label)
		}
	}
	if labelWidth > 28 {
		labelWidth = 28
	}
	barMax := width - labelWidth - 14
	if barMax < 4 {
		barMax = 4
	}
	if maxVal <= 0 {
		maxVal = 1
	}

	barStyle := lipgloss.NewStyle().Foreground(colorAccent)
	var b strings.Builder
	limit := len(bars)
	if limit > 20 {
		limit = 20
	}
	for _, bar := range bars[:limit] {
		label := bar.Label
		if len(label) > labelWidth {
			label = label[:labelWidth-1] + "…"
		}
		filled := int(bar.Value / maxVal * float64(barMax))
		if filled < 0 {
			filled = 0
		}
		fmt.Fprintf(&b, "%-*s %s %.2f\n", labelWidth, label, barStyle.Render(strings.Repeat("█", filled)), bar.Value)
	}
	if len(bars) > limit {
		b.WriteString(helpStyle.Render(fmt.Sprintf("... and %d more\n", len(bars)-limit)))
	}
	return b.String()
}
