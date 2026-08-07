package ui

import (
	"fmt"
	"sort"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/tesso/corescope-tui/internal/store"
)

type observersModel struct {
	tbl table.Model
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
	return observersModel{tbl: t}
}

func (m *observersModel) SetSize(w, h int) {
	m.tbl.SetWidth(w)
	m.tbl.SetHeight(h)
}

func (m *observersModel) Refresh(s *store.State) {
	obs := s.Observers()
	sort.Slice(obs, func(i, j int) bool { return obs[i].PacketCount > obs[j].PacketCount })

	rows := make([]table.Row, 0, len(obs))
	for _, o := range obs {
		name := o.Name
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

func (m observersModel) Update(msg tea.Msg) (observersModel, tea.Cmd) {
	var cmd tea.Cmd
	m.tbl, cmd = m.tbl.Update(msg)
	return m, cmd
}

func (m observersModel) View() string {
	return m.tbl.View()
}
