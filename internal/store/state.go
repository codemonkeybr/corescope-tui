package store

import (
	"strings"
	"sync"
	"time"

	"github.com/tesso/corescope-tui/internal/client"
)

// State is the shared in-memory model: REST snapshots kept fresh by polling,
// overlaid with live activity pushed in from the WebSocket. All access is
// mutex-guarded since REST refreshes, the WS reader, and the UI goroutine
// touch it concurrently.
type State struct {
	mu        sync.RWMutex
	nodes     map[string]client.Node
	observers map[string]client.Observer
	// observerIDsLower supports IsAlsoObserver's dual-purpose-hardware
	// check: CoreScope's own frontend links a node to an observer by
	// comparing node.public_key to observer.id case-insensitively (nodes
	// use lowercase hex, observer IDs are uppercase in practice), so a
	// plain map[string]client.Observer keyed by the as-received ID isn't
	// enough — this keeps a separate lowercased index for that comparison
	// without disturbing Observer()'s existing exact-case lookup (used for
	// packet.ObserverID, which already matches Observer.ID's case as-is).
	observerIDsLower map[string]struct{}
	packets          *RingBuffer[client.Packet]
	active           map[string]time.Time // node pubkey -> last time it appeared in a live packet
}

func NewState(packetCap int) *State {
	return &State{
		nodes:            make(map[string]client.Node),
		observers:        make(map[string]client.Observer),
		observerIDsLower: make(map[string]struct{}),
		packets:          NewRingBuffer[client.Packet](packetCap),
		active:           make(map[string]time.Time),
	}
}

func (s *State) SetNodes(nodes []client.Node) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := make(map[string]client.Node, len(nodes))
	for _, n := range nodes {
		m[n.PublicKey] = n
	}
	s.nodes = m
}

func (s *State) SetObservers(obs []client.Observer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := make(map[string]client.Observer, len(obs))
	lower := make(map[string]struct{}, len(obs))
	for _, o := range obs {
		m[o.ID] = o
		lower[strings.ToLower(o.ID)] = struct{}{}
	}
	s.observers = m
	s.observerIDsLower = lower
}

func (s *State) Nodes() []client.Node {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]client.Node, 0, len(s.nodes))
	for _, n := range s.nodes {
		out = append(out, n)
	}
	return out
}

// Node looks up a single node by public key, e.g. to resolve a live
// packet's ResolvedPath hop pubkeys to positions for map animation.
func (s *State) Node(pubkey string) (client.Node, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n, ok := s.nodes[pubkey]
	return n, ok
}

func (s *State) Observers() []client.Observer {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]client.Observer, 0, len(s.observers))
	for _, o := range s.observers {
		out = append(out, o)
	}
	return out
}

// Observer looks up a single observer by ID, e.g. to resolve a live
// packet's ObserverID to a position for map animation.
func (s *State) Observer(id string) (client.Observer, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	o, ok := s.observers[id]
	return o, ok
}

// IsAlsoObserver reports whether a node's public key also identifies an
// observer station — CoreScope's own dual-purpose-hardware indicator (e.g.
// a repeater that also hosts an observer), matching its frontend's
// case-insensitive node.public_key == observer.id comparison.
func (s *State) IsAlsoObserver(pubkey string) bool {
	if pubkey == "" {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.observerIDsLower[strings.ToLower(pubkey)]
	return ok
}

// PushPacket records a live packet observation and marks its origin/observer
// as recently active for the map view's flash highlighting.
func (s *State) PushPacket(p client.Packet) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.packets.Push(p)
	if p.ObserverID != "" {
		s.active[p.ObserverID] = time.Now()
	}
}

func (s *State) Packets() []client.Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.packets.Slice()
}

func (s *State) IsActive(key string, within time.Duration) bool {
	if key == "" {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.active[key]
	return ok && time.Since(t) < within
}
