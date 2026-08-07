package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/tesso/corescope-tui/internal/client"
	"github.com/tesso/corescope-tui/internal/store"
)

var roleFilters = []string{"all", "repeater", "companion", "room", "sensor", "observer"}

func nodeSortSpecs() []sortSpec[client.Node] {
	return []sortSpec[client.Node]{
		{label: "Last Seen", defaultDesc: true, less: func(a, b client.Node) bool {
			return a.LastSeen.Time.Before(b.LastSeen.Time)
		}},
		{label: "First Seen", defaultDesc: true, less: func(a, b client.Node) bool {
			return a.FirstSeen.Time.Before(b.FirstSeen.Time)
		}},
		{label: "Adverts", defaultDesc: true, less: func(a, b client.Node) bool {
			return a.AdvertCount < b.AdvertCount
		}},
		{label: "Name", less: func(a, b client.Node) bool {
			return strings.ToLower(a.Name) < strings.ToLower(b.Name)
		}},
		{label: "Role", less: func(a, b client.Node) bool {
			return a.Role < b.Role
		}},
	}
}

type nodesModel struct {
	tbl        table.Model
	allNodes   []client.Node // full set from the last Refresh, before filter/sort
	nodes      []client.Node // rows currently backing the table, same order
	roleFilter int
	sortBy     sortState[client.Node]
}

func newNodesModel() nodesModel {
	cols := []table.Column{
		{Title: "Role", Width: 10},
		{Title: "Name", Width: 24},
		{Title: "Pubkey", Width: 14},
		{Title: "Last Seen", Width: 12},
		{Title: "Adverts", Width: 8},
	}
	t := table.New(
		table.WithColumns(cols),
		table.WithFocused(true),
	)
	return nodesModel{tbl: t, sortBy: newSortState(nodeSortSpecs())}
}

func (m *nodesModel) SetSize(w, h int) {
	m.tbl.SetWidth(w)
	m.tbl.SetHeight(h - 1) // reserve a line for the filter/help hint
}

func (m *nodesModel) Refresh(s *store.State) {
	m.allNodes = s.Nodes()
	m.applyFilterSort()
}

// applyFilterSort rebuilds the visible rows from the already-cached
// allNodes using the current filter/sort settings — called both when fresh
// data arrives (Refresh) and immediately on every filter/sort keypress
// (Update), so toggling f/s/S doesn't wait for the next REST poll (up to
// 30s later) to take visible effect.
func (m *nodesModel) applyFilterSort() {
	filter := roleFilters[m.roleFilter]
	filtered := m.allNodes[:0:0]
	for _, n := range m.allNodes {
		if filter == "all" || n.Role == filter {
			filtered = append(filtered, n)
		}
	}
	m.sortBy.Sort(filtered)
	m.nodes = filtered

	rows := make([]table.Row, 0, len(filtered))
	for _, n := range filtered {
		name := safeName(n.Name)
		if name == "" {
			name = "(unnamed)"
		}
		rows = append(rows, table.Row{
			roleGlyph(n.Role) + " " + n.Role,
			name,
			shortHash(n.PublicKey),
			relTime(n.LastSeen.Time),
			fmt.Sprint(n.AdvertCount),
		})
	}
	m.tbl.SetRows(rows)
}

func (m nodesModel) Update(msg tea.Msg) (nodesModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "f":
			m.roleFilter = (m.roleFilter + 1) % len(roleFilters)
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

func (m nodesModel) View() string {
	hint := helpStyle.Render(fmt.Sprintf("filter: %s  sort: %s  [f filter, s/S sort, ↑/↓ select]", roleFilters[m.roleFilter], m.sortBy.Label()))
	detail := ""
	if idx := m.tbl.Cursor(); idx >= 0 && idx < len(m.nodes) {
		n := m.nodes[idx]
		detail = "  " + lipgloss.NewStyle().Foreground(colorMuted).Render(
			fmt.Sprintf("pubkey=%s observer=%s first_seen=%s", n.PublicKey, n.ObserverID, relTime(n.FirstSeen.Time)))
	}
	return m.tbl.View() + "\n" + hint + detail
}

func relTime(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds ago", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
}
