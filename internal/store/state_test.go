package store

import (
	"testing"

	"github.com/tesso/corescope-tui/internal/client"
)

// TestIsAlsoObserverCaseInsensitive guards against a real bug: CoreScope's
// node pubkeys are lowercase hex while observer IDs are uppercase in
// practice, so a naive exact-case comparison finds zero dual-purpose
// devices even when 84 exist in real data. This mirrors CoreScope's own
// frontend, which explicitly lowercases both sides before comparing.
func TestIsAlsoObserverCaseInsensitive(t *testing.T) {
	s := NewState(10)
	s.SetObservers([]client.Observer{
		{ID: "ABCDEF1234", Name: "Dual Purpose Station"},
	})

	if !s.IsAlsoObserver("abcdef1234") {
		t.Fatal("expected lowercase pubkey to match uppercase observer ID")
	}
	if !s.IsAlsoObserver("ABCDEF1234") {
		t.Fatal("expected exact-case match to also work")
	}
	if s.IsAlsoObserver("0000000000") {
		t.Fatal("expected a non-matching pubkey to return false")
	}
	if s.IsAlsoObserver("") {
		t.Fatal("expected empty pubkey to return false")
	}
}

func TestNodeAndObserverLookup(t *testing.T) {
	s := NewState(10)
	s.SetNodes([]client.Node{{PublicKey: "abc123", Name: "TestNode"}})
	s.SetObservers([]client.Observer{{ID: "OBS1", Name: "TestObserver"}})

	if n, ok := s.Node("abc123"); !ok || n.Name != "TestNode" {
		t.Fatalf("expected to find TestNode, got %+v ok=%v", n, ok)
	}
	if _, ok := s.Node("missing"); ok {
		t.Fatal("expected lookup of unknown pubkey to fail")
	}

	if o, ok := s.Observer("OBS1"); !ok || o.Name != "TestObserver" {
		t.Fatalf("expected to find TestObserver, got %+v ok=%v", o, ok)
	}
	if _, ok := s.Observer("missing"); ok {
		t.Fatal("expected lookup of unknown observer ID to fail")
	}
}
