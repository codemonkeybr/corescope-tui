package ui

import (
	"time"

	"github.com/tesso/corescope-tui/internal/client"
)

type wsEventMsg client.WSEvent
type wsStatusMsg client.ConnStatus
type wsClosedMsg struct{}

type nodesLoadedMsg struct {
	nodes []client.Node
	err   error
}

type observersLoadedMsg struct {
	observers []client.Observer
	err       error
}

type backfillPacketsMsg struct {
	packets []client.Packet
	err     error
}

type statsLoadedMsg struct {
	stats *client.Stats
	err   error
}

type analyticsLoadedMsg struct {
	kind string
	data any
	err  error
}

type iataCoordsLoadedMsg struct {
	coords map[string]client.LatLon
	err    error
}

// tickMsg drives cosmetic refresh (elapsed-time labels, map activity decay).
type tickMsg time.Time

// animTickMsg drives the faster redraw cadence needed for smooth ray/pulse
// animation on the map tab; only kept alive while that tab is active.
type animTickMsg time.Time

// refreshMsg drives the periodic REST safety-net poll.
type refreshMsg time.Time
