package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/tesso/corescope-tui/internal/client"
	"github.com/tesso/corescope-tui/internal/store"
)

type liveModel struct {
	vp    viewport.Model
	ready bool
}

func newLiveModel() liveModel {
	return liveModel{}
}

func (m liveModel) Update(msg tea.Msg) (liveModel, tea.Cmd) {
	var cmd tea.Cmd
	m.vp, cmd = m.vp.Update(msg)
	return m, cmd
}

func (m *liveModel) SetSize(w, h int) {
	if !m.ready {
		m.vp = viewport.New(w, h)
		m.ready = true
	} else {
		m.vp.Width = w
		m.vp.Height = h
	}
}

// Refresh rebuilds the feed content from the current packet ring buffer and
// snaps the view to the bottom (newest) unless the user has scrolled up.
func (m *liveModel) Refresh(s *store.State) {
	if !m.ready {
		return
	}
	atBottom := m.vp.AtBottom()
	packets := s.Packets()
	lines := make([]string, 0, len(packets))
	for _, p := range packets {
		lines = append(lines, formatPacketLine(p))
	}
	m.vp.SetContent(strings.Join(lines, "\n"))
	if atBottom {
		m.vp.GotoBottom()
	}
}

func formatPacketLine(p client.Packet) string {
	ts := p.FirstSeen.Format("15:04:05")
	obs := safeName(p.ObserverName)
	if obs == "" {
		obs = p.ObserverID
	}
	typeStyle := lipgloss.NewStyle().Foreground(colorAccent).Bold(true).Width(10)
	return fmt.Sprintf("%s  %s  obs=%-10s hops=%-16s snr=%5.1f rssi=%6.1f  hash=%s",
		helpStyle.Render(ts),
		typeStyle.Render(p.TypeLabel()),
		obs,
		p.RouteType.String(),
		p.SNR,
		p.RSSI,
		shortHash(p.Hash))
}

func shortHash(h string) string {
	if len(h) > 12 {
		return h[:12]
	}
	return h
}

func (m liveModel) View() string {
	if !m.ready {
		return "loading..."
	}
	return m.vp.View()
}
