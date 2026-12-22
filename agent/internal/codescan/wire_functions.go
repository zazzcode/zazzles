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
	"unicode/utf8"
)

// savedEnclosingFunction is one row of the report's functions table: the
// smallest callable whose own code holds the operation of the uses that
// name it by function_id. One without a name has a label of its place; the
// name is display text and the ID is the identity.
type savedEnclosingFunction struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Span   span   `json:"span"`
	SHA256 string `json:"sha256"`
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
// rows are unique, sorted by ID and each named by a use, and a row carries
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
	type sink struct {
		file, sha  string
		start, end int
	}
	used := make([]bool, len(r.Functions))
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
		used[n] = true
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
	if slices.Contains(used, false) {
		return referenceError("a function row is named by no use")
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
