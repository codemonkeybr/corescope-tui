package ui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/tesso/corescope-tui/internal/client"
	"github.com/tesso/corescope-tui/internal/geo"
	"github.com/tesso/corescope-tui/internal/store"
)

const (
	flashWindow   = 8 * time.Second
	flyToSpanLat  = 6.0 // degrees of latitude shown after jumping to a location
	maxSearchRows = 12
	selectedGlyph = "◉"
	// fineZoomFactor is a much smaller step than the regular +/- zoom
	// (which changes span by 30-40%), for fine-tuning zoom level the same
	// way Shift+arrows fine-tune position. Terminals can't distinguish
	// Shift++/Shift+- from plain +/- (unlike arrow keys, which have a real
	// modifier protocol — Shift+- just sends "_", already bound to zoom
	// out), so this uses dedicated [ ] keys instead.
	fineZoomFactor = 0.9
)

type mapModel struct {
	width, height int
	proj          geo.Projector
	fitted        bool // whether AutoFit has run at least once
	nodes         []client.Node

	selectedPubkey string // persists across renders; cycled via Tab/Shift+Tab

	iataCoords map[string]client.LatLon
	iataCodes  []string // sorted keys of iataCoords, cached once on load

	searching     bool
	searchInput   textinput.Model
	searchMatches []string
	searchSel     int

	anims []mapAnim

	// showDualObserver, when true, displays a node that's also an observer
	// station (dual-purpose hardware — see store.State.IsAlsoObserver) with
	// the observer glyph/color instead of its primary role's. Off by
	// default since CoreScope's own web UI shows both facts at once (a
	// small star overlay atop the normal role icon) rather than replacing
	// one with the other — our single-character-per-cell grid can't overlay
	// two glyphs, so this is a toggle instead.
	showDualObserver bool
}

func newMapModel() mapModel {
	ti := textinput.New()
	ti.Placeholder = "e.g. SFO"
	ti.CharLimit = 8
	return mapModel{searchInput: ti}
}

func (m *mapModel) SetSize(w, h int) {
	m.width, m.height = w, h-1 // reserve a line for the legend/help
	m.proj.Width, m.proj.Height = m.width, m.height
}

func (m *mapModel) SetIATA(coords map[string]client.LatLon) {
	m.iataCoords = coords
	codes := make([]string, 0, len(coords))
	for code := range coords {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	m.iataCodes = codes
}

func (m *mapModel) Refresh(s *store.State) {
	m.nodes = s.Nodes()
	if !m.fitted {
		var lats, lons []float64
		for _, n := range m.nodes {
			if n.HasPosition() {
				lats = append(lats, n.Lat)
				lons = append(lons, n.Lon)
			}
		}
		if len(lats) > 0 {
			m.proj = geo.AutoFit(lats, lons, m.width, m.height)
			m.fitted = true
		}
	} else {
		m.proj.Width, m.proj.Height = m.width, m.height
	}
}

// IsSearching reports whether the fly-to search box is active, so the root
// model can route every keystroke here (including keys it would otherwise
// treat as global shortcuts, like quit or tab-switch) while typing.
func (m mapModel) IsSearching() bool { return m.searching }

// visibleNodes returns nodes currently projected inside the viewport, in a
// stable order, for Tab-cycling and selection.
func (m mapModel) visibleNodes() []client.Node {
	var out []client.Node
	for _, n := range m.nodes {
		if !n.HasPosition() {
			continue
		}
		if _, _, ok := m.proj.Project(n.Lat, n.Lon); ok {
			out = append(out, n)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PublicKey < out[j].PublicKey })
	return out
}

func (m *mapModel) cycleSelection(delta int) {
	visible := m.visibleNodes()
	if len(visible) == 0 {
		m.selectedPubkey = ""
		return
	}
	idx := -1
	for i, n := range visible {
		if n.PublicKey == m.selectedPubkey {
			idx = i
			break
		}
	}
	idx = (idx + delta + len(visible)) % len(visible)
	m.selectedPubkey = visible[idx].PublicKey
}

func (m *mapModel) startSearch() {
	m.searching = true
	m.searchInput.SetValue("")
	m.searchInput.Focus()
	m.searchSel = 0
	m.filterMatches()
}

func (m *mapModel) filterMatches() {
	q := strings.ToUpper(strings.TrimSpace(m.searchInput.Value()))
	if q == "" {
		m.searchMatches = m.iataCodes
	} else {
		matches := make([]string, 0, len(m.iataCodes))
		for _, code := range m.iataCodes {
			if strings.Contains(code, q) {
				matches = append(matches, code)
			}
		}
		m.searchMatches = matches
	}
	if m.searchSel >= len(m.searchMatches) {
		m.searchSel = 0
	}
}

func (m *mapModel) flyTo(code string) {
	loc, ok := m.iataCoords[code]
	if !ok {
		return
	}
	m.proj.CenterLat, m.proj.CenterLon = loc.Lat, loc.Lon
	m.proj.SpanLat = flyToSpanLat
	m.fitted = true // don't let the next Refresh() auto-fit override the jump
}

func (m mapModel) Update(msg tea.Msg) (mapModel, tea.Cmd) {
	keyMsg, isKey := msg.(tea.KeyMsg)

	if m.searching {
		if isKey {
			switch keyMsg.String() {
			case "esc":
				m.searching = false
				m.searchInput.Blur()
				return m, nil
			case "enter":
				if len(m.searchMatches) > 0 {
					m.flyTo(m.searchMatches[m.searchSel])
				}
				m.searching = false
				m.searchInput.Blur()
				return m, nil
			case "up", "ctrl+p":
				if len(m.searchMatches) > 0 {
					m.searchSel = (m.searchSel - 1 + len(m.searchMatches)) % len(m.searchMatches)
				}
				return m, nil
			case "down", "ctrl+n":
				if len(m.searchMatches) > 0 {
					m.searchSel = (m.searchSel + 1) % len(m.searchMatches)
				}
				return m, nil
			}
		}
		var cmd tea.Cmd
		m.searchInput, cmd = m.searchInput.Update(msg)
		m.filterMatches()
		return m, cmd
	}

	if isKey {
		switch keyMsg.String() {
		case "+", "=":
			m.proj = m.proj.Zoom(0.7)
		case "-", "_":
			m.proj = m.proj.Zoom(1.4)
		case "[":
			m.proj = m.proj.Zoom(1 / fineZoomFactor)
		case "]":
			m.proj = m.proj.Zoom(fineZoomFactor)
		case "left", "h":
			m.proj = m.proj.Pan(0, -0.2)
		case "right", "l":
			m.proj = m.proj.Pan(0, 0.2)
		case "up", "k":
			m.proj = m.proj.Pan(0.2, 0)
		case "down", "j":
			m.proj = m.proj.Pan(-0.2, 0)
		case "shift+left":
			m.proj = m.proj.PanCells(0, -1)
		case "shift+right":
			m.proj = m.proj.PanCells(0, 1)
		case "shift+up":
			m.proj = m.proj.PanCells(1, 0)
		case "shift+down":
			m.proj = m.proj.PanCells(-1, 0)
		case "0":
			m.fitted = false
		case "tab":
			m.cycleSelection(1)
		case "shift+tab":
			m.cycleSelection(-1)
		case "g":
			m.startSearch()
		case "o":
			m.showDualObserver = !m.showDualObserver
		}
	}
	return m, nil
}

func (m mapModel) View(s *store.State) string {
	if m.width <= 0 || m.height <= 0 {
		return ""
	}
	if m.searching {
		return m.renderSearch()
	}
	return m.renderMap(s)
}

func (m mapModel) renderMap(s *store.State) string {
	grid := make([][]rune, m.height)
	styleGrid := make([][]lipgloss.Style, m.height)
	for r := range grid {
		grid[r] = make([]rune, m.width)
		styleGrid[r] = make([]lipgloss.Style, m.width)
		for c := range grid[r] {
			grid[r][c] = ' '
		}
	}

	m.drawCoastlines(grid, styleGrid)
	m.drawBorders(grid, styleGrid)

	var selected *client.Node
	plotted := 0
	for i, n := range m.nodes {
		if !n.HasPosition() {
			continue
		}
		col, row, ok := m.proj.Project(n.Lat, n.Lon)
		if !ok {
			continue
		}
		plotted++
		// CoreScope's own web UI shows dual-purpose hardware (e.g. a
		// repeater that's also an observer station) as its normal role icon
		// with a small star overlay — both facts at once. A single
		// character cell can't overlay two glyphs, so showDualObserver
		// instead substitutes the observer glyph/color entirely, gated
		// behind the "o" toggle rather than always replacing the role.
		effectiveRole := n.Role
		if m.showDualObserver && s.IsAlsoObserver(n.PublicKey) {
			effectiveRole = "observer"
		}
		glyph := []rune(roleGlyph(effectiveRole))[0]
		var style lipgloss.Style
		switch {
		case n.PublicKey == m.selectedPubkey:
			glyph = []rune(selectedGlyph)[0]
			style = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15"))
			selected = &m.nodes[i]
		case s.IsActive(n.PublicKey, flashWindow) || s.IsActive(n.ObserverID, flashWindow):
			style = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15"))
		default:
			style = lipgloss.NewStyle().Foreground(roleColor(effectiveRole))
		}
		grid[row][col] = glyph
		styleGrid[row][col] = style
	}

	m.drawAnims(grid, styleGrid)

	var b strings.Builder
	for r := range grid {
		for c := range grid[r] {
			ch := grid[r][c]
			if ch == ' ' {
				b.WriteRune(ch)
				continue
			}
			b.WriteString(styleGrid[r][c].Render(string(ch)))
		}
		b.WriteRune('\n')
	}
	const kmPerDegreeLat = 111.0 // rough conversion for a human-readable view-width readout
	dualObserverHint := "o dual-observer view: off"
	if m.showDualObserver {
		dualObserverHint = lipgloss.NewStyle().Bold(true).Render("o dual-observer view: on")
	}
	legend := fmt.Sprintf(
		"%s repeater  %s companion  %s room  %s sensor  %s observer   shown: %d   center: %.2f,%.2f ~%.0fkm   %s   [+/- zoom, [ ] fine zoom, arrows pan, shift+arrows nudge, tab select, g fly-to, 0 reset]",
		lipgloss.NewStyle().Foreground(colorRepeater).Render(roleGlyph("repeater")),
		lipgloss.NewStyle().Foreground(colorCompanion).Render(roleGlyph("companion")),
		lipgloss.NewStyle().Foreground(colorRoom).Render(roleGlyph("room")),
		lipgloss.NewStyle().Foreground(colorSensor).Render(roleGlyph("sensor")),
		lipgloss.NewStyle().Foreground(colorObserver).Render(roleGlyph("observer")),
		plotted,
		m.proj.CenterLat, m.proj.CenterLon, m.proj.SpanLat*kmPerDegreeLat,
		dualObserverHint,
	)
	b.WriteString(helpStyle.Render(legend))
	if selected != nil {
		b.WriteRune('\n')
		b.WriteString(selectedNodeDetail(*selected))
	}
	return b.String()
}

func selectedNodeDetail(n client.Node) string {
	name := safeName(n.Name)
	if name == "" {
		name = "(unnamed)"
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color("15")).Render(selectedGlyph) + " " +
		lipgloss.NewStyle().Bold(true).Render(name) + "  " +
		helpStyle.Render(fmt.Sprintf("role=%s pubkey=%s last_seen=%s", n.Role, shortHash(n.PublicKey), relTime(n.LastSeen.Time)))
}

func (m mapModel) renderSearch() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("Fly to IATA code"))
	b.WriteString("\n\n")
	b.WriteString("> " + m.searchInput.View())
	b.WriteString("\n\n")

	switch {
	case len(m.iataCoords) == 0:
		b.WriteString(helpStyle.Render("loading airport codes..."))
	case len(m.searchMatches) == 0:
		b.WriteString(helpStyle.Render("no matches"))
	default:
		limit := len(m.searchMatches)
		if limit > maxSearchRows {
			limit = maxSearchRows
		}
		for i, code := range m.searchMatches[:limit] {
			loc := m.iataCoords[code]
			line := fmt.Sprintf("  %-4s (%.1f, %.1f)", code, loc.Lat, loc.Lon)
			if i == m.searchSel {
				line = lipgloss.NewStyle().Bold(true).Foreground(colorAccent).Render(fmt.Sprintf("> %-4s (%.1f, %.1f)", code, loc.Lat, loc.Lon))
			}
			b.WriteString(line + "\n")
		}
		if len(m.searchMatches) > limit {
			b.WriteString(helpStyle.Render(fmt.Sprintf("... and %d more\n", len(m.searchMatches)-limit)))
		}
	}
	b.WriteString("\n")
	b.WriteString(helpStyle.Render("[type to filter, ↑/↓ to move, enter to jump, esc to cancel]"))
	return b.String()
}
