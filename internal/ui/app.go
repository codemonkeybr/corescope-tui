package ui

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/tesso/corescope-tui/internal/client"
	"github.com/tesso/corescope-tui/internal/store"
)

type Tab int

const (
	TabLive Tab = iota
	TabMap
	TabNodes
	TabObservers
	TabAnalytics
)

var tabNames = []string{"Live", "Map", "Nodes", "Observers", "Analytics"}

const slowPollInterval = 30 * time.Second

// analyticsStaleAfter governs lazy (re)loading of the analytics tab: it's
// fetched on first visit and re-fetched if stale, rather than polled
// continuously like nodes/observers. /api/analytics/topology alone has been
// observed to return several MB on a busy real instance — polling that
// every 30s regardless of whether the user is even looking at the tab would
// undercut the whole point of a lightweight client.
const analyticsStaleAfter = 5 * time.Minute

// reservedRows accounts for the tab bar and status bar drawn around the
// active view.
const reservedRows = 2

type Model struct {
	rest *client.REST
	ws   *client.WSClient
	st   *store.State

	tab                Tab
	width, height      int
	connStatus         client.ConnStatus
	lastErr            error
	lastAnalyticsFetch time.Time

	live      liveModel
	mapv      mapModel
	nodes     nodesModel
	observers observersModel
	analytics analyticsModel
}

func NewModel(rest *client.REST, ws *client.WSClient, st *store.State) Model {
	return Model{
		rest:       rest,
		ws:         ws,
		st:         st,
		connStatus: client.StatusConnecting,
		live:       newLiveModel(),
		mapv:       newMapModel(),
		nodes:      newNodesModel(),
		observers:  newObserversModel(),
		analytics:  newAnalyticsModel(),
	}
}

func (m Model) Init() tea.Cmd {
	// Analytics is deliberately not fetched here: it's loaded lazily on
	// first visiting that tab (see the "5" key case below).
	return tea.Batch(
		loadNodesCmd(m.rest),
		loadObserversCmd(m.rest),
		loadPacketsCmd(m.rest),
		loadIATACoordsCmd(m.rest),
		waitForWSEvent(m.ws.Events()),
		waitForWSStatus(m.ws.Status()),
		tickCmd(),
		refreshCmd(slowPollInterval),
	)
}

// loadAnalyticsIfStale returns a fetch command only if analytics hasn't
// been loaded yet or has gone stale, and records the fetch time immediately
// (rather than on completion) so mashing the tab-switch key doesn't fire
// duplicate concurrent fetches of a multi-MB endpoint.
func (m *Model) loadAnalyticsIfStale() tea.Cmd {
	if time.Since(m.lastAnalyticsFetch) < analyticsStaleAfter {
		return nil
	}
	m.lastAnalyticsFetch = time.Now()
	return tea.Batch(
		loadAnalyticsCmd(m.rest, "rf", "/api/analytics/rf"),
		loadAnalyticsCmd(m.rest, "topology", "/api/analytics/topology"),
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		contentH := m.height - reservedRows
		m.live.SetSize(m.width, contentH)
		m.mapv.SetSize(m.width, contentH)
		m.nodes.SetSize(m.width, contentH)
		m.observers.SetSize(m.width, contentH)
		m.analytics.SetSize(m.width, contentH)
		m.mapv.Refresh(m.st)
		return m, nil

	case tea.KeyMsg:
		// While the map's fly-to search box is focused, every key (including
		// what would otherwise be the quit/tab-switch shortcuts below) must
		// go to the text input instead — only its own "esc" exits search mode.
		if m.tab == TabMap && m.mapv.IsSearching() {
			return m, m.updateActive(msg)
		}
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "1":
			m.tab = TabLive
			return m, nil
		case "2":
			m.tab = TabMap
			return m, animTickCmd()
		case "3":
			m.tab = TabNodes
			return m, nil
		case "4":
			m.tab = TabObservers
			return m, nil
		case "5":
			m.tab = TabAnalytics
			return m, m.loadAnalyticsIfStale()
		}
		return m, m.updateActive(msg)

	case nodesLoadedMsg:
		m.lastErr = msg.err
		if msg.err == nil {
			m.st.SetNodes(msg.nodes)
			m.nodes.Refresh(m.st)
			m.mapv.Refresh(m.st)
		}
		return m, nil

	case observersLoadedMsg:
		m.lastErr = msg.err
		if msg.err == nil {
			m.st.SetObservers(msg.observers)
			m.observers.Refresh(m.st)
		}
		return m, nil

	case backfillPacketsMsg:
		if msg.err == nil {
			// oldest-first so the ring buffer ends up newest-last, matching live pushes
			for i := len(msg.packets) - 1; i >= 0; i-- {
				m.st.PushPacket(msg.packets[i])
			}
			m.live.Refresh(m.st)
		}
		return m, nil

	case iataCoordsLoadedMsg:
		if msg.err == nil {
			m.mapv.SetIATA(msg.coords)
		}
		return m, nil

	case analyticsLoadedMsg:
		if msg.kind == "rf" {
			m.analytics.rfErr = msg.err
			if msg.err == nil {
				m.analytics.rf = store.FlattenNumeric(msg.data)
			}
		} else {
			m.analytics.topoErr = msg.err
			if msg.err == nil {
				m.analytics.topology = store.FlattenNumeric(msg.data)
			}
		}
		return m, nil

	case wsEventMsg:
		m.applyWSEvent(client.WSEvent(msg))
		// coalesce any burst already buffered on the channel before re-rendering
		ch := m.ws.Events()
	drain:
		for {
			select {
			case ev, ok := <-ch:
				if !ok {
					break drain
				}
				m.applyWSEvent(ev)
			default:
				break drain
			}
		}
		m.live.Refresh(m.st)
		m.mapv.Refresh(m.st)
		return m, waitForWSEvent(ch)

	case wsStatusMsg:
		m.connStatus = client.ConnStatus(msg)
		return m, waitForWSStatus(m.ws.Status())

	case wsClosedMsg:
		return m, nil

	case tickMsg:
		return m, tickCmd()

	case animTickMsg:
		if m.tab != TabMap {
			return m, nil // let the fast-tick loop lapse while the map isn't being viewed
		}
		return m, animTickCmd()

	case refreshMsg:
		cmds := []tea.Cmd{
			loadNodesCmd(m.rest),
			loadObserversCmd(m.rest),
			refreshCmd(slowPollInterval),
		}
		if m.tab == TabAnalytics {
			cmds = append(cmds, m.loadAnalyticsIfStale())
		}
		return m, tea.Batch(cmds...)
	}

	return m, m.updateActive(msg)
}

func (m *Model) applyWSEvent(ev client.WSEvent) {
	if ev.Type != client.WSEventPacket && ev.Type != client.WSEventMessage {
		return
	}
	var p client.Packet
	if err := json.Unmarshal(ev.Data, &p); err != nil {
		return
	}
	if p.FirstSeen.IsZero() {
		p.FirstSeen = client.Time{Time: time.Now()}
	}
	m.st.PushPacket(p)
	m.mapv.AnimatePacket(p, m.st)
}

func (m *Model) updateActive(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch m.tab {
	case TabLive:
		m.live, cmd = m.live.Update(msg)
	case TabMap:
		m.mapv, cmd = m.mapv.Update(msg)
	case TabNodes:
		m.nodes, cmd = m.nodes.Update(msg)
	case TabObservers:
		m.observers, cmd = m.observers.Update(msg)
	case TabAnalytics:
		m.analytics, cmd = m.analytics.Update(msg)
	}
	return cmd
}

func (m Model) View() string {
	var b strings.Builder

	var tabs []string
	for i, name := range tabNames {
		if Tab(i) == m.tab {
			tabs = append(tabs, tabActiveStyle.Render(fmt.Sprintf("%d:%s", i+1, name)))
		} else {
			tabs = append(tabs, tabInactiveStyle.Render(fmt.Sprintf("%d:%s", i+1, name)))
		}
	}
	b.WriteString(strings.Join(tabs, " "))
	b.WriteString("\n")

	switch m.tab {
	case TabLive:
		b.WriteString(m.live.View())
	case TabMap:
		b.WriteString(m.mapv.View(m.st))
	case TabNodes:
		b.WriteString(m.nodes.View())
	case TabObservers:
		b.WriteString(m.observers.View())
	case TabAnalytics:
		b.WriteString(m.analytics.View())
	}

	b.WriteString("\n")
	status := connStatusStyle(string(m.connStatus)).Render(string(m.connStatus))
	errPart := ""
	if m.lastErr != nil {
		errPart = "  " + errStyle.Render(m.lastErr.Error())
	}
	b.WriteString(statusBarStyle.Render(fmt.Sprintf("ws: %s%s", status, errPart)))
	return b.String()
}
