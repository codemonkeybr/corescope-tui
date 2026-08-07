package ui

import (
	"context"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/tesso/corescope-tui/internal/client"
)

// REST calls deliberately use context.Background() rather than a
// command-level deadline: client.REST already bounds each call to a finite
// number of per-attempt timeouts internally (see REST.get), and wrapping it
// in an equal-length outer deadline here would starve its retry of any time
// to run at all.

func loadNodesCmd(rest *client.REST) tea.Cmd {
	return func() tea.Msg {
		nodes, err := rest.Nodes(context.Background())
		return nodesLoadedMsg{nodes: nodes, err: err}
	}
}

func loadObserversCmd(rest *client.REST) tea.Cmd {
	return func() tea.Msg {
		obs, err := rest.Observers(context.Background())
		return observersLoadedMsg{observers: obs, err: err}
	}
}

func loadPacketsCmd(rest *client.REST) tea.Cmd {
	return func() tea.Msg {
		packets, err := rest.Packets(context.Background(), 200)
		return backfillPacketsMsg{packets: packets, err: err}
	}
}

func loadAnalyticsCmd(rest *client.REST, kind, path string) tea.Cmd {
	return func() tea.Msg {
		data, err := rest.RawJSON(context.Background(), path)
		return analyticsLoadedMsg{kind: kind, data: data, err: err}
	}
}

func loadIATACoordsCmd(rest *client.REST) tea.Cmd {
	return func() tea.Msg {
		coords, err := rest.IATACoords(context.Background())
		return iataCoordsLoadedMsg{coords: coords, err: err}
	}
}

func waitForWSEvent(ch <-chan client.WSEvent) tea.Cmd {
	return func() tea.Msg {
		ev, ok := <-ch
		if !ok {
			return wsClosedMsg{}
		}
		return wsEventMsg(ev)
	}
}

func waitForWSStatus(ch <-chan client.ConnStatus) tea.Cmd {
	return func() tea.Msg {
		s, ok := <-ch
		if !ok {
			return wsClosedMsg{}
		}
		return wsStatusMsg(s)
	}
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// animTickCmd drives map ray/pulse animation at a much faster cadence than
// the general 1s tick. The caller is responsible for only re-issuing this
// while the map tab is actually being viewed (see app.go's animTickMsg
// handler), so idle CPU use elsewhere in the app is unaffected.
func animTickCmd() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(t time.Time) tea.Msg { return animTickMsg(t) })
}

func refreshCmd(interval time.Duration) tea.Cmd {
	return tea.Tick(interval, func(t time.Time) tea.Msg { return refreshMsg(t) })
}
