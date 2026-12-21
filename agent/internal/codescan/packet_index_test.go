package codescan

import (
	"slices"
	"testing"
)

// TestIndexLineOrder holds the order of index lines: by rank, then the lines
// without one by ID.
func TestIndexLineOrder(t *testing.T) {
	one, two := 1, 2
	lines := []indexLine{{ID: "d"}, {ID: "b", Rank: &two}, {ID: "a"}, {ID: "c", Rank: &one}}
	slices.SortStableFunc(lines, compareIndexLines)
	var got []string
	for _, l := range lines {
		got = append(got, l.ID)
	}
	if !slices.Equal(got, []string{"c", "b", "a", "d"}) {
		t.Errorf("lines are in the order %v", got)
	}
	page, cursor, err := pageOfLines("report", []string{"card"}, lines, nil)
	if err != nil || cursor != nil || len(page) != 4 {
		t.Errorf("one page gives %d lines, cursor %v, %v", len(page), cursor, err)
	}
	// A cursor on a line without a rank resumes after it.
	next := encodeCursor(indexCursorTag, "report", selectionDigest("kinds", []string{"card"}), lines[2].Rank, lines[2].ID)
	if page, _, err = pageOfLines("report", []string{"card"}, lines, &next); err != nil || len(page) != 1 || page[0].ID != "d" {
		t.Errorf("the next page is %v, %v", page, err)
	}
	// A cursor of the kind-first order names the same line, and is refused.
	old := encodeCursor("i1", "report", selectionDigest("kinds", []string{"card"}), lines[2].Rank, lines[2].ID)
	if _, _, err = pageOfLines("report", []string{"card"}, lines, &old); err != errForeignCursor {
		t.Errorf("a cursor i1 gives %v", err)
	}
}
