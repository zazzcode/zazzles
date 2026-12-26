package parse

import (
	"sort"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// follow adds to list each statement that binds or writes a name that one of its
// statements from i on reads, and so on, until there are more than limit. The nearest
// come first. seen has what is selected already.
func (x *sourceIndex) follow(list []int, i int, seen map[int]bool, limit int) []int {
	for ; i < len(list) && len(list) <= limit; i++ {
		for _, name := range x.all[list[i]].names {
			for _, b := range x.binders[name] {
				if !seen[b] {
					seen[b] = true
					list = append(list, b)
				}
			}
		}
	}
	return list
}

// runsBefore reports a statement that can run before the request of a record. In an
// opened function only what comes before the last place of sqlTextMountKinds in it can.
// mounts has that one by block.
func (x *sourceIndex) runsBefore(i int, mounts map[uint]int) bool {
	s := x.all[i]
	return s.block == 0 || i < mounts[s.block]
}

// slice returns the source of a file for a record with places in it. The unit is
// the top-level statement, or the statement of a function that opened has taken
// apart. One is sent whole or not at all. Sent are, in this order:
//
//   - the statements with a place, the needed ones first;
//   - those that do not only define something, such as app.use(check), and
//   - the other entries that the request of the record may reach too (EntryRoute.apart),
//     both only when they can run before it (runsBefore).
//
// Directly after each statement comes what binds or writes a name that it reads, and so
// on, before the next statement (after the needed ones together).
//
// The selection is not complete, because other files and frameworks call code that
// the file does not name. So notShown names what is left out.
//
// When that exceeds limit bytes, statements are left
// out from the end of that order until it fits, and cut is true. A statement with a
// needed place is never left out. ok is false when there is no selection: the file did
// not parse without errors, no statement holds a place, or the needed ones alone exceed
// limit.
func (f SourceFile) slice(file string, places []sourcePlace, entry EntryRoute, limit int) (blocks []analysis.Evidence, cut, ok bool) {
	if f.Root == nil || f.Root.HasError() {
		return nil, false, false
	}
	x := f.index
	seen, mounts := map[int]bool{}, map[uint]int{}
	var near, others []int // others are the statements of the places that are not needed
	for _, p := range places {
		held := false
		for i := sort.Search(len(x.all), func(i int) bool { return int(x.all[i].to) > p.span.StartByte }); i < len(x.all) && int(x.all[i].from) < p.span.EndByte; i++ {
			held = true
			if sqlTextMountKinds[p.kind] {
				mounts[x.all[i].block] = max(mounts[x.all[i].block], i)
			}
			if p.rank >= 2 {
				others = append(others, i)
			} else if !seen[i] {
				seen[i] = true
				near = append(near, i)
			}
		}
		if !held {
			return nil, false, false
		}
	}
	needed := len(near)
	near = x.follow(near, 0, seen, len(x.all))
	take := func(i int) { // with what it reads
		if !seen[i] {
			seen[i] = true
			near = x.follow(append(near, i), len(near), seen, len(x.all))
		}
	}
	for _, i := range others {
		take(i)
	}
	reached := map[int]bool{} // the entries, and whether the request may reach them
	for _, e := range f.Entries {
		if i := x.at(uint(e.From)); i >= 0 && x.all[i].from == uint(e.From) && x.all[i].to == uint(e.To) {
			reached[i] = reached[i] || !entry.apart(e.EntryRoute)
		}
	}
	for _, entries := range []bool{false, true} {
		for i := range x.all {
			may, isEntry := reached[i]
			if isEntry == entries && x.runsBefore(i, mounts) && (may || !isEntry && !x.all[i].defines) {
				take(i)
			}
		}
	}
	for {
		var lines []sourceLines
		for _, i := range near {
			lines = append(lines, f.wholeLines(x.all[i]))
		}
		blocks = f.blocks(file, lines)
		over := sentBytes(blocks) - limit
		if over <= 0 {
			return blocks, cut, true
		}
		if len(near) <= needed {
			return nil, true, false
		}
		cut = true
		for over > 0 && len(near) > needed {
			last := f.wholeLines(x.all[near[len(near)-1]])
			near, over = near[:len(near)-1], over-(last.to-last.from)
		}
	}
}
