package store

import (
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
	packets   *RingBuffer[client.Packet]
	active    map[string]time.Time // node pubkey -> last time it appeared in a live packet
}

func NewState(packetCap int) *State {
	return &State{
		nodes:     make(map[string]client.Node),
		observers: make(map[string]client.Observer),
		packets:   NewRingBuffer[client.Packet](packetCap),
		active:    make(map[string]time.Time),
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
	for _, o := range obs {
		m[o.ID] = o
	}
	s.observers = m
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
