package ui

import "sort"

// sortSpec is one column a table can be sorted by. defaultDesc governs the
// direction newly selecting this column snaps to — numeric/time-ish fields
// default to "most/newest first" (descending), text fields to A-Z
// (ascending) — matching what a user reaching for that column usually wants
// first, without needing an extra keypress to flip it.
type sortSpec[T any] struct {
	label       string
	less        func(a, b T) bool // ascending comparator
	defaultDesc bool
}

// sortState tracks which of a fixed set of sortSpecs is active and in which
// direction, shared between the Nodes and Observers tables rather than
// duplicating the same cycle/toggle/apply logic in each.
type sortState[T any] struct {
	specs []sortSpec[T]
	idx   int
	desc  bool
}

func newSortState[T any](specs []sortSpec[T]) sortState[T] {
	s := sortState[T]{specs: specs}
	if len(specs) > 0 {
		s.desc = specs[0].defaultDesc
	}
	return s
}

// Cycle moves to the next sort column, resetting to that column's default
// direction (rather than carrying over whatever direction was active
// before, which usually wouldn't make sense for the new column).
func (s *sortState[T]) Cycle() {
	if len(s.specs) == 0 {
		return
	}
	s.idx = (s.idx + 1) % len(s.specs)
	s.desc = s.specs[s.idx].defaultDesc
}

func (s *sortState[T]) ToggleDirection() {
	s.desc = !s.desc
}

func (s sortState[T]) Label() string {
	if len(s.specs) == 0 {
		return ""
	}
	dir := "▲"
	if s.desc {
		dir = "▼"
	}
	return s.specs[s.idx].label + " " + dir
}

// Sort applies the current column/direction to items in place.
func (s sortState[T]) Sort(items []T) {
	if len(s.specs) == 0 {
		return
	}
	spec := s.specs[s.idx]
	sort.SliceStable(items, func(i, j int) bool {
		if s.desc {
			return spec.less(items[j], items[i])
		}
		return spec.less(items[i], items[j])
	})
}
