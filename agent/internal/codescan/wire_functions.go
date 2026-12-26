package codescan

// This file reads the function around an operation: the function,
// method or other callable whose own code holds the sink of a use. It is not
// about function entries (savedFunction), which describe an entry. No rule
// ties the two.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/zazzcode/zazzles/internal/scanreceipt"
)

// savedEnclosingFunction is one row of the report's functions table: the
// smallest callable whose own code holds the operation of the uses that
// name it by function_id, or a callable around such a one that a row names.
// One without a name has a label of its place; the
// name is display text and the ID is the identity. parent_id is the row of
// the callable directly around a callable without a name, or of the one that
// returns this callable (returned).
type savedEnclosingFunction struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Span     span    `json:"span"`
	SHA256   string  `json:"sha256"`
	ParentID *string `json:"parent_id"`
	Returned bool    `json:"returned"`
}

// unnamedFunctionLabel starts the label of a callable without a name.
const unnamedFunctionLabel = "function (no name)"

// savedBlocks gives the function whose block holds each row of the functions
// table (07 section 4, "The block of a function"). A callable without a name
// that names a function around it is part of that function's block, step by
// step outward, unless it is its own: a function returns it, it is the
// callable of an entry that is no function entry, or a registration of it is
// tied to entries. The scanner cuts the same blocks from the same rows.
type savedBlocks struct {
	rows map[string]savedEnclosingFunction
	// alone are the callables without a name that the server is handed.
	alone map[string]bool
	// ofEntry is the row of the function of each entry of the kind function.
	ofEntry map[string]string
}

// functionsOfEntries finds the row of each function entry: a location names
// the callable, or its signature alone, from its first byte.
func functionsOfEntries(r report) map[string]string {
	out := map[string]string{}
	starts := map[string][]savedEnclosingFunction{}
	for _, f := range r.Functions {
		starts[f.Span.File] = append(starts[f.Span.File], f)
	}
	for n := range r.Entries {
		e := &r.Entries[n]
		for _, f := range starts[e.Location.Span.File] {
			if f.Span.StartByte == e.Location.Span.StartByte && e.Location.SHA256 == f.SHA256 && holdsFunctionOf(f.Span, f.SHA256, e) {
				out[e.ID] = f.ID
			}
		}
	}
	return out
}

// newSavedBlocks reads the blocks; tied are the IDs of the registered
// definitions that a row ties to entries.
func newSavedBlocks(r report, tied map[string]bool) savedBlocks {
	b := savedBlocks{rows: map[string]savedEnclosingFunction{}, alone: map[string]bool{}, ofEntry: functionsOfEntries(r)}
	kinds := map[string]string{}
	for _, e := range r.Entries {
		kinds[e.ID] = e.Kind
	}
	handles := map[string]bool{}
	for _, d := range r.Dispatch {
		if kind := kinds[d.EntryID]; kind != "" && kind != "function" {
			handles[d.CallableID] = true
		}
	}
	// A callable is saved as the function or as its body, which end together.
	ends := map[string][]evidence{}
	for _, c := range r.Callables {
		if handles[c.ID] {
			ends[c.Definition.Span.File] = append(ends[c.Definition.Span.File], c.Definition)
		}
	}
	for _, f := range r.Functions {
		b.rows[f.ID] = f
		if f.ParentID == nil || f.Returned {
			continue
		}
		b.alone[f.ID] = tied[f.ID] || slices.ContainsFunc(ends[f.Span.File], func(c evidence) bool {
			return c.SHA256 == f.SHA256 && c.Span.EndByte == f.Span.EndByte && c.Span.StartByte >= f.Span.StartByte
		})
	}
	return b
}

// outward gives the row that id names around it.
func (b savedBlocks) outward(id string) (string, bool) {
	f := b.rows[id]
	outer, ok := b.rows[str(f.ParentID)]
	return outer.ID, ok && outer.Span != f.Span && outer.Span.File == f.Span.File && spanHoldsSpan(outer.Span, f.Span)
}

// block gives the function whose block holds the row id, or "" for no row.
func (b savedBlocks) block(id string) string {
	if _, ok := b.rows[id]; !ok {
		return ""
	}
	for !b.rows[id].Returned && !b.alone[id] {
		outer, ok := b.outward(id)
		if !ok {
			break
		}
		id = outer
	}
	return id
}

// inside reports a function entry whose function is in the block of the
// function id: no caller of it.
func (b savedBlocks) inside(entry, id string) bool {
	f, ok := b.ofEntry[entry]
	return ok && id != "" && b.block(f) == id
}

// neededFunctions are the rows that the report needs: the function of a use,
// the function of an entry of a use when it names one around it, and every row
// that one of these names, outward.
func neededFunctions(r report) map[string]bool {
	rows := map[string]savedEnclosingFunction{}
	for _, f := range r.Functions {
		rows[f.ID] = f
	}
	var queue []string
	ofEntry := functionsOfEntries(r)
	for _, u := range r.Uses {
		queue = append(queue, str(u.FunctionID))
		if f := rows[ofEntry[u.EntryID]]; f.ParentID != nil {
			queue = append(queue, f.ID)
		}
	}
	needed := map[string]bool{"": true}
	for ; len(queue) > 0; queue = queue[1:] {
		if id := queue[0]; !needed[id] {
			needed[id] = true
			queue = append(queue, str(rows[id].ParentID))
		}
	}
	return needed
}

// enclosingFunctionID is "fn:v1:" and the SHA-256 of the compact JSON array
// ["function", file, file digest, start byte, end byte].
func enclosingFunctionID(file, sha string, start, end int) string {
	raw, _ := json.Marshal([]any{"function", file, sha, start, end})
	sum := sha256.Sum256(raw)
	return "fn:v1:" + hex.EncodeToString(sum[:])
}

func spanHoldsSpan(outer, inner span) bool {
	return outer.StartByte <= inner.StartByte && inner.EndByte <= outer.EndByte &&
		outer.StartLine <= inner.StartLine && inner.EndLine <= outer.EndLine
}

// validateFunctions checks the functions table and the function references of
// a native report. The rules are the scanner's, written again here because
// the Agent does not import the scanner: a report without the table, or with
// an empty one, is valid when no use names a function; a reference is not
// empty and needs the table; every row has a safe range, a lowercase digest,
// a one-line name of at most 120 characters and the ID of its coordinates,
// rows are unique, sorted by ID and each needed (neededFunctions), a row's
// parent_id names the smallest other row of its file and digest that holds it,
// only from a function without a name or a returned one, and a row carries
// the digest of its file in files[] where the file is listed; a reference
// names a row of the operation's file and digest whose bytes and lines hold
// the operation, and no smaller row
// holds it too; only an operation with a byte range has one; uses at one
// operation name one row or none; two rows of a file are nested or apart.
func validateFunctions(r report) error {
	files := map[string]string{}
	for _, e := range r.Files {
		if _, seen := files[e.Span.File]; !seen {
			files[e.Span.File] = e.SHA256
		}
	}
	rows := make(map[string]int, len(r.Functions))
	for n, f := range r.Functions {
		s := f.Span
		switch {
		case !safePath(s.File) || !utf8.ValidString(s.File) || s.StartByte < 0 || s.EndByte <= s.StartByte || s.StartLine < 1 || s.EndLine < s.StartLine:
			return errors.New("invalid_schema: a function row needs a source range of a safe relative path")
		case !isHex(f.SHA256, 64):
			return errors.New("invalid_schema: a function row needs 64 lowercase hexadecimal digits of digest")
		case !settingLabel(f.Name):
			return errors.New("invalid_schema: a function row needs a name of one line of 1 to 120 characters")
		case f.ID != enclosingFunctionID(s.File, f.SHA256, s.StartByte, s.EndByte):
			return errors.New("invalid_schema: a function row's ID must derive from the file, its digest and the range")
		}
		if n > 0 && r.Functions[n-1].ID >= f.ID {
			return errors.New("invalid_schema: functions must be unique and sorted by ID")
		}
		if digest, listed := files[s.File]; listed && digest != f.SHA256 {
			return referenceError("a function row's digest differs from the file's in files")
		}
		rows[f.ID] = n
	}
	nesting, err := nestEnclosingFunctions(r.Functions)
	if err != nil {
		return err
	}
	for n, f := range r.Functions {
		if f.ParentID == nil {
			if f.Returned {
				return errors.New("invalid_schema: only a function with a parent_id is returned by it")
			}
			continue
		}
		if *f.ParentID == "" {
			return errors.New("invalid_schema: parent_id is left out when there is none")
		}
		outer, ok := rows[*f.ParentID]
		if !ok {
			return referenceError("a function row's parent_id names no row of functions")
		}
		if p := r.Functions[outer]; p.SHA256 != f.SHA256 || p.Span.File != f.Span.File || p.Span == f.Span || !spanHoldsSpan(p.Span, f.Span) {
			return referenceError("the function around a function does not hold it")
		}
		if nesting.outer[n] != outer {
			return referenceError("a smaller function of the table holds the function")
		}
		if !f.Returned && !strings.HasPrefix(f.Name, unnamedFunctionLabel) {
			return referenceError("a function with a name is part of no other one")
		}
	}
	type sink struct {
		file, sha  string
		start, end int
	}
	var visits scanreceipt.JavaVisits
	holder := map[sink]string{}
	for _, u := range r.Uses {
		s := u.Sink.Span
		if u.FunctionID != nil && *u.FunctionID == "" {
			return errors.New("invalid_schema: function_id is left out when there is none")
		}
		id := str(u.FunctionID)
		key := sink{s.File, u.Sink.SHA256, s.StartByte, s.EndByte}
		if prev, seen := holder[key]; seen && prev != id {
			return referenceError("two uses at one operation name different functions")
		}
		holder[key] = id
		if u.Kind == "outbound_http_candidate" {
			var function scanreceipt.Site
			if n, exists := rows[id]; exists {
				f := r.Functions[n]
				function = citationSite(evidence{Span: f.Span, SHA256: f.SHA256})
			}
			if problem := scanreceipt.RecordObservation(&visits, u.InvocationID, citationSite(u.Sink), function, u.Context, citationSite); problem != "" {
				return referenceError(problem)
			}
		}
		if id == "" {
			continue
		}
		if s.EndByte <= s.StartByte {
			return referenceError("only an operation with a byte range has a function")
		}
		if r.Functions == nil {
			return referenceError("a function reference needs the functions table")
		}
		n, ok := rows[id]
		if !ok {
			return referenceError("function_id names no row of functions")
		}
		f := r.Functions[n]
		if f.Span.File != s.File || f.SHA256 != u.Sink.SHA256 {
			return referenceError("the function is in another file or revision than the operation")
		}
		if !spanHoldsSpan(f.Span, s) {
			return referenceError("the function's range does not hold the operation")
		}
		if nesting.innermost(f.Span.File, f.SHA256, s) != n {
			return referenceError("a smaller function of the table holds the operation")
		}
	}
	needed := neededFunctions(r)
	for _, f := range r.Functions {
		if !needed[f.ID] {
			return referenceError("a function row is named by no use and no row")
		}
	}
	return nil
}

// enclosingNesting holds the rows of each file revision in source order with
// the index of the row around each one, or -1.
type enclosingNesting struct {
	files map[[2]string][]int
	rows  []savedEnclosingFunction
	outer []int
}

func nestEnclosingFunctions(rows []savedEnclosingFunction) (enclosingNesting, error) {
	n := enclosingNesting{files: map[[2]string][]int{}, rows: rows, outer: make([]int, len(rows))}
	for i, f := range rows {
		key := [2]string{f.Span.File, f.SHA256}
		n.files[key] = append(n.files[key], i)
	}
	for _, list := range n.files {
		slices.SortFunc(list, func(a, b int) int {
			if d := rows[a].Span.StartByte - rows[b].Span.StartByte; d != 0 {
				return d
			}
			return rows[b].Span.EndByte - rows[a].Span.EndByte
		})
		var open []int
		for _, i := range list {
			s := rows[i].Span
			for len(open) > 0 && rows[open[len(open)-1]].Span.EndByte <= s.StartByte {
				open = open[:len(open)-1]
			}
			n.outer[i] = -1
			if len(open) > 0 {
				top := open[len(open)-1]
				if rows[top].Span.EndByte < s.EndByte {
					return n, errors.New("invalid_schema: two function rows of one file overlap without one holding the other")
				}
				n.outer[i] = top
			}
			open = append(open, i)
		}
	}
	return n, nil
}

func (n enclosingNesting) innermost(file, sha string, s span) int {
	list := n.files[[2]string{file, sha}]
	j := sort.Search(len(list), func(k int) bool { return n.rows[list[k]].Span.StartByte > s.StartByte }) - 1
	if j < 0 {
		return -1
	}
	i := list[j]
	for i >= 0 && !spanHoldsSpan(n.rows[i].Span, s) {
		i = n.outer[i]
	}
	return i
}
