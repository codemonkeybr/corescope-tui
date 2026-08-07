package ui

import "testing"

func TestSortStateCycleResetsToDefaultDirection(t *testing.T) {
	specs := []sortSpec[int]{
		{label: "A", defaultDesc: true, less: func(a, b int) bool { return a < b }},
		{label: "B", defaultDesc: false, less: func(a, b int) bool { return a < b }},
	}
	s := newSortState(specs)
	if !s.desc {
		t.Fatal("expected initial direction to match first spec's default (desc)")
	}
	s.ToggleDirection()
	if s.desc {
		t.Fatal("expected ToggleDirection to flip to ascending")
	}
	s.Cycle()
	if s.idx != 1 {
		t.Fatalf("expected cycle to move to index 1, got %d", s.idx)
	}
	if s.desc {
		t.Fatal("expected cycling to a new column to reset to that column's default (asc), not carry over the previous toggle")
	}
	s.Cycle()
	if s.idx != 0 {
		t.Fatalf("expected cycle to wrap back to index 0, got %d", s.idx)
	}
}

func TestSortStateSortAscendingAndDescending(t *testing.T) {
	specs := []sortSpec[int]{
		{label: "value", less: func(a, b int) bool { return a < b }},
	}
	s := newSortState(specs) // defaultDesc is false -> ascending
	items := []int{3, 1, 2}
	s.Sort(items)
	if items[0] != 1 || items[1] != 2 || items[2] != 3 {
		t.Fatalf("expected ascending sort, got %v", items)
	}

	s.ToggleDirection()
	items = []int{3, 1, 2}
	s.Sort(items)
	if items[0] != 3 || items[1] != 2 || items[2] != 1 {
		t.Fatalf("expected descending sort after toggle, got %v", items)
	}
}

func TestSortStateLabel(t *testing.T) {
	specs := []sortSpec[int]{{label: "Foo", defaultDesc: true, less: func(a, b int) bool { return a < b }}}
	s := newSortState(specs)
	if s.Label() != "Foo ▼" {
		t.Fatalf("expected descending label, got %q", s.Label())
	}
	s.ToggleDirection()
	if s.Label() != "Foo ▲" {
		t.Fatalf("expected ascending label, got %q", s.Label())
	}
}

func TestSortStateEmptySpecsIsSafe(t *testing.T) {
	var s sortState[int]
	s.Cycle() // must not panic on an empty spec list
	s.ToggleDirection()
	if got := s.Label(); got != "" {
		t.Fatalf("expected empty label for no specs, got %q", got)
	}
	items := []int{2, 1}
	s.Sort(items) // must not panic / must leave items unchanged
	if items[0] != 2 || items[1] != 1 {
		t.Fatalf("expected Sort with no specs to be a no-op, got %v", items)
	}
}
