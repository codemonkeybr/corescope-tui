package ui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/tesso/corescope-tui/internal/client"
	"github.com/tesso/corescope-tui/internal/store"
)

func observerSortSpecs() []sortSpec[client.Observer] {
	return []sortSpec[client.Observer]{
		{label: "Packets", defaultDesc: true, less: func(a, b client.Observer) bool {
			return a.PacketCount < b.PacketCount
		}},
		{label: "Last Seen", defaultDesc: true, less: func(a, b client.Observer) bool {
			return a.LastSeen.Time.Before(b.LastSeen.Time)
		}},
		{label: "Name", less: func(a, b client.Observer) bool {
			return strings.ToLower(a.Name) < strings.ToLower(b.Name)
		}},
		{label: "IATA", less: func(a, b client.Observer) bool {
			return a.IATA < b.IATA
		}},
	}
}

type observersModel struct {
	tbl          table.Model
	allObservers []client.Observer // full set from the last Refresh, before filter/sort
	observers    []client.Observer
	sortBy       sortState[client.Observer]

	// iataFilters is rebuilt from whatever IATA codes are actually present
	// each Refresh (unlike node roles, observer regions aren't a fixed
	// enum known in advance). iataFilter is stored as the selected value
	// rather than an index so the selection survives the option list being
	// rebuilt around it between refreshes.
	iataFilters []string
	iataFilter  string
}

func newObserversModel() observersModel {
	cols := []table.Column{
		{Title: "IATA", Width: 6},
		{Title: "Name", Width: 24},
		{Title: "Model", Width: 16},
		{Title: "Packets", Width: 10},
		{Title: "Last Seen", Width: 12},
	}
	t := table.New(
		table.WithColumns(cols),
		table.WithFocused(true),
	)
	return observersModel{tbl: t, sortBy: newSortState(observerSortSpecs()), iataFilter: "all"}
}

func (m *observersModel) SetSize(w, h int) {
	m.tbl.SetWidth(w)
	m.tbl.SetHeight(h - 1) // reserve a line for the filter/help hint
}

func (m *observersModel) Refresh(s *store.State) {
	m.allObservers = s.Observers()

	seen := map[string]struct{}{}
	var codes []string
	for _, o := range m.allObservers {
		if o.IATA == "" {
			continue
		}
		if _, ok := seen[o.IATA]; !ok {
			seen[o.IATA] = struct{}{}
			codes = append(codes, o.IATA)
		}
	}
	sort.Strings(codes)
	m.iataFilters = append([]string{"all"}, codes...)

	m.applyFilterSort()
}

// applyFilterSort rebuilds the visible rows from the already-cached
// allObservers using the current filter/sort settings — called both when
// fresh data arrives (Refresh) and immediately on every filter/sort
// keypress (Update), so toggling f/s/S doesn't wait for the next REST poll
// (up to 30s later) to take visible effect. Unlike the IATA option list
// itself (only meaningful to rebuild from fresh server data), this is safe
// to re-run purely from cached data.
func (m *observersModel) applyFilterSort() {
	filtered := m.allObservers[:0:0]
	for _, o := range m.allObservers {
		if m.iataFilter == "all" || o.IATA == m.iataFilter {
			filtered = append(filtered, o)
		}
	}
	m.sortBy.Sort(filtered)
	m.observers = filtered

	rows := make([]table.Row, 0, len(filtered))
	for _, o := range filtered {
		name := safeName(o.Name)
		if name == "" {
			name = o.ID
		}
		rows = append(rows, table.Row{
			o.IATA,
			name,
			o.Model,
			fmt.Sprint(o.PacketCount),
			relTime(o.LastSeen.Time),
		})
	}
	m.tbl.SetRows(rows)
}

// cycleIATAFilter advances to the next value in the current option list,
// finding the current selection's position fresh each time rather than
// tracking an index, so a filter list that's changed since the last
// keypress doesn't jump somewhere unexpected.
func (m *observersModel) cycleIATAFilter() {
	if len(m.iataFilters) == 0 {
		return
	}
	idx := 0
	for i, v := range m.iataFilters {
		if v == m.iataFilter {
			idx = i
			break
		}
	}
	m.iataFilter = m.iataFilters[(idx+1)%len(m.iataFilters)]
}

func (m observersModel) Update(msg tea.Msg) (observersModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "f":
			m.cycleIATAFilter()
			m.applyFilterSort()
			return m, nil
		case "s":
			m.sortBy.Cycle()
			m.applyFilterSort()
			return m, nil
		case "S":
			m.sortBy.ToggleDirection()
			m.applyFilterSort()
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.tbl, cmd = m.tbl.Update(msg)
	return m, cmd
}

func (m observersModel) View() string {
	hint := helpStyle.Render(fmt.Sprintf("filter: %s  sort: %s  [f filter, s/S sort, ↑/↓ select]", m.iataFilter, m.sortBy.Label()))
	return m.tbl.View() + "\n" + hint
}
