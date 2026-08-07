package ui

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/tesso/corescope-tui/internal/client"
	"github.com/tesso/corescope-tui/internal/store"
)

func TestObserversIATAFilterCyclesAndFilters(t *testing.T) {
	s := store.NewState(10)
	s.SetObservers([]client.Observer{
		{ID: "1", Name: "Alpha", IATA: "SFO", PacketCount: 5},
		{ID: "2", Name: "Beta", IATA: "YOW", PacketCount: 10},
		{ID: "3", Name: "Gamma", IATA: "SFO", PacketCount: 1},
	})

	m := newObserversModel()
	m.SetSize(80, 24)
	m.Refresh(s)

	if len(m.observers) != 3 {
		t.Fatalf("expected all 3 observers with filter=all, got %d", len(m.observers))
	}
	// options should be "all" plus sorted distinct IATA codes
	want := []string{"all", "SFO", "YOW"}
	if len(m.iataFilters) != len(want) {
		t.Fatalf("expected filters %v, got %v", want, m.iataFilters)
	}
	for i := range want {
		if m.iataFilters[i] != want[i] {
			t.Fatalf("expected filters %v, got %v", want, m.iataFilters)
		}
	}

	m.cycleIATAFilter() // all -> SFO
	if m.iataFilter != "SFO" {
		t.Fatalf("expected filter SFO after one cycle, got %q", m.iataFilter)
	}
	m.Refresh(s)
	if len(m.observers) != 2 {
		t.Fatalf("expected 2 SFO observers, got %d", len(m.observers))
	}
	for _, o := range m.observers {
		if o.IATA != "SFO" {
			t.Fatalf("expected only SFO observers, got %+v", o)
		}
	}

	m.cycleIATAFilter() // SFO -> YOW
	if m.iataFilter != "YOW" {
		t.Fatalf("expected filter YOW after second cycle, got %q", m.iataFilter)
	}
	m.cycleIATAFilter() // YOW -> all (wraps around)
	if m.iataFilter != "all" {
		t.Fatalf("expected filter to wrap back to all, got %q", m.iataFilter)
	}
}

func TestObserversIATAFilterSurvivesOptionListChange(t *testing.T) {
	s := store.NewState(10)
	s.SetObservers([]client.Observer{{ID: "1", Name: "Alpha", IATA: "SFO"}})

	m := newObserversModel()
	m.SetSize(80, 24)
	m.Refresh(s)
	m.cycleIATAFilter() // all -> SFO
	if m.iataFilter != "SFO" {
		t.Fatalf("expected SFO selected, got %q", m.iataFilter)
	}

	// simulate the observer set changing to no longer include SFO at all
	s.SetObservers([]client.Observer{{ID: "2", Name: "Beta", IATA: "YOW"}})
	m.Refresh(s)
	if len(m.observers) != 0 {
		t.Fatalf("expected 0 observers matching a now-nonexistent SFO filter, got %d", len(m.observers))
	}
	// cycling from a filter value no longer present should land on the
	// first available option rather than panicking or getting stuck
	m.cycleIATAFilter()
	if m.iataFilter == "SFO" {
		t.Fatal("expected cycling away from a stale filter value")
	}
}

// TestObserversFilterAndSortApplyImmediatelyOnKeypress guards against a
// real bug: pressing f/s/S only updated the filter/sort *state*, and row
// rebuilding only happened inside Refresh() — which key presses don't call.
// The result was that the hint label changed instantly but the table
// itself didn't visibly update until the next background data poll (up to
// 30s later). This drives the model exactly the way bubbletea would (via
// Update with a real tea.KeyMsg, no direct method calls, no intervening
// Refresh) to confirm the fix takes effect the same render cycle.
func TestObserversFilterAndSortApplyImmediatelyOnKeypress(t *testing.T) {
	s := store.NewState(10)
	s.SetObservers([]client.Observer{
		{ID: "1", Name: "Alpha", IATA: "SFO", PacketCount: 5, LastSeen: client.Time{Time: time.Now()}},
		{ID: "2", Name: "Beta", IATA: "YOW", PacketCount: 10, LastSeen: client.Time{Time: time.Now().Add(-time.Hour)}},
	})

	m := newObserversModel()
	m.SetSize(80, 24)
	m.Refresh(s)
	if len(m.observers) != 2 {
		t.Fatalf("expected 2 observers before filtering, got %d", len(m.observers))
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("f")})
	if len(m.observers) != 1 || m.observers[0].IATA != "SFO" {
		t.Fatalf("expected filtering to SFO to apply immediately from the keypress alone, got %+v", m.observers)
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("f")})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("f")}) // SFO -> YOW -> all
	if len(m.observers) != 2 {
		t.Fatalf("expected cycling back to 'all' to restore both observers immediately, got %d", len(m.observers))
	}

	// Sort correctness itself is covered by sort_test.go; what matters here
	// is just that pressing 's' rebuilds the table from the keypress alone.
	before := m.tbl.Rows()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("s")})
	after := m.tbl.Rows()
	if len(after) != 2 {
		t.Fatalf("expected 2 rows after cycling sort, got %d", len(after))
	}
	if before[0][0] == after[0][0] && before[1][0] == after[1][0] {
		t.Fatalf("expected cycling sort (Packets -> Last Seen) to change row order immediately, got same order %v", after)
	}
}

func TestObserverSortSpecsIncludeExpectedColumns(t *testing.T) {
	specs := observerSortSpecs()
	labels := map[string]bool{}
	for _, sp := range specs {
		labels[sp.label] = true
	}
	for _, want := range []string{"Packets", "Last Seen", "Name", "IATA"} {
		if !labels[want] {
			t.Fatalf("expected a %q sort option, got %v", want, labels)
		}
	}
}

func TestNodeSortSpecsIncludeExpectedColumns(t *testing.T) {
	specs := nodeSortSpecs()
	labels := map[string]bool{}
	for _, sp := range specs {
		labels[sp.label] = true
	}
	for _, want := range []string{"Last Seen", "First Seen", "Adverts", "Name", "Role"} {
		if !labels[want] {
			t.Fatalf("expected a %q sort option, got %v", want, labels)
		}
	}
}
