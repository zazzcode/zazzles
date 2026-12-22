package analysis

// This file is about the function around an operation: the function,
// method or other callable whose own code holds the sink of a use. It is not
// about function entries (function_entries.go), which describe an entry: a
// function that the project never calls. No rule ties the two.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
)

// EnclosingFunction is one row of the report's functions table
// (AnalysisReport.Functions): the smallest callable whose own code holds
// the operation of one or more uses, which name it by CandidateUse.FunctionID.
// A callable without a name of its own that a function returns is named
// after that function (ReturnedFunctionLabel); any other one without a name,
// as one written in a call's arguments, has the label of its file and line
// (UnnamedFunctionLabel). Both keep their own range, so their work is never
// credited to the function around them. A report from a
// build before the table has none (nil); a new report always has one, empty
// when no operation is inside a callable. A use has no reference when
// its operation is outside any callable; when the smallest callable around it
// has a syntax error anywhere inside, as an unknown function is better than a
// wrong range; when that callable has a name that cannot be saved; when
// the operation has no byte range, or its file was not parsed or not at the
// operation's digest; and when the climb passes its step bound
// (parse.EnclosingCallable). Neither is sent to the decision model. Name is
// display text; the ID is the identity, so two callables without a name on
// one line are two rows with one label.
type EnclosingFunction struct {
	// ID is "fn:v1:" and the lowercase hexadecimal SHA-256 of the UTF-8
	// bytes of the compact JSON array ["function",file,file digest,start
	// byte,end byte] as encoding/json writes it: no white space, decimal
	// integers, and <, >, &, U+2028 and U+2029 escaped as \u003c, \u003e,
	// \u0026, \u2028 and \u2029 (FunctionID).
	ID string `json:"id"`
	// Name is the declared name, Class.method or Class::method, or the name
	// or fixed member the callable is bound to, as written, or "function
	// returned by" and such a name for a returned callable without a name,
	// or "function (no name) (file:line)" for any other one without a name.
	Name string `json:"name"`
	// Span is the whole callable with its signature.
	Span Span `json:"span"`
	// SHA256 is the digest of the whole file, as in every Evidence.
	SHA256 string `json:"sha256"`
}

// FunctionID derives the ID of a function row from its file, the file's
// digest and its byte range. An edit anywhere in the file changes the digest
// and so the ID: like every ID of a report, it belongs to one snapshot.
func FunctionID(file, sha string, start, end int) string {
	raw, _ := json.Marshal([]any{"function", file, sha, start, end})
	sum := sha256.Sum256(raw)
	return "fn:v1:" + hex.EncodeToString(sum[:])
}

// ValidFunctionLabel reports a name that both readers accept: one line of
// 1 to 120 Unicode characters without control or line separator characters.
func ValidFunctionLabel(s string) bool { return ValidSettingLabel(s) }

// ReturnedFunctionLabel is the label of a callable without a name of its own
// that a function returns: "function returned by" and the label of the
// nearest labelled function that returns it, its factory. ok is false when
// the label cannot be saved, as when it passes 120 characters: no label is
// better than a cut one. The test of an empty factory label is defence: the
// one caller (parse.EnclosingCallable) asks only for a factory with a label,
// and checks the result again as it does every label. Rule: contract 06,
// section 4, "a function returned without a name".
func ReturnedFunctionLabel(factory string) (string, bool) {
	label := "function returned by " + factory
	return label, factory != "" && ValidFunctionLabel(label)
}

// unnamedFunction starts the label of a callable without a name.
const unnamedFunction = "function " + noFunctionName

// UnnamedFunctionLabel is the label of a callable without a name that spans
// at: the line label that the entry of a function without a name has. When
// the place cannot be saved in a label, as a path past the 120 characters, the
// label is its first words alone: the row keeps the place in its range, and
// without a row the operations of one function would be no longer together.
func UnnamedFunctionLabel(at Span) string {
	if label := functionAt(noFunctionName, at); ValidFunctionLabel(label) {
		return label
	}
	return unnamedFunction
}

// UnnamedFunction reports a label of UnnamedFunctionLabel. No name that a
// language gives a function holds its white space and parentheses.
func UnnamedFunction(label string) bool { return strings.HasPrefix(label, unnamedFunction) }

func compareFunctions(a, b EnclosingFunction) int { return strings.Compare(a.ID, b.ID) }

// MergeFunctions adds rows to the report's functions table, one row for each
// ID, and keeps the table sorted by ID. A nil list is a report that recorded
// no table and changes nothing; any other list makes the table non-nil. Two
// different rows under one ID are an error.
func (r *AnalysisReport) MergeFunctions(rows []EnclosingFunction) error {
	if rows == nil {
		return nil
	}
	if r.Functions == nil {
		r.Functions = []EnclosingFunction{}
	}
	index := make(map[string]int, len(r.Functions)+len(rows))
	for i, f := range r.Functions {
		index[f.ID] = i
	}
	for _, f := range rows {
		if i, ok := index[f.ID]; ok {
			if r.Functions[i] != f {
				return fmt.Errorf("functions: two different rows under ID %s", f.ID)
			}
			continue
		}
		index[f.ID] = len(r.Functions)
		r.Functions = append(r.Functions, f)
	}
	slices.SortFunc(r.Functions, compareFunctions)
	return nil
}

// selectFunctions keeps the rows that a remaining use names. A report
// without the table keeps none.
func (r *AnalysisReport) selectFunctions() {
	if r.Functions == nil {
		return
	}
	named := map[string]bool{}
	for _, u := range r.Uses {
		if u.FunctionID != "" {
			named[u.FunctionID] = true
		}
	}
	rows := r.Functions[:0]
	for _, f := range r.Functions {
		if named[f.ID] {
			rows = append(rows, f)
		}
	}
	r.Functions = rows
}

func spanHolds(outer, inner Span) bool {
	return outer.StartByte <= inner.StartByte && inner.EndByte <= outer.EndByte &&
		outer.StartLine <= inner.StartLine && inner.EndLine <= outer.EndLine
}

// functionSink is the operation of a use: file, file digest and byte range.
type functionSink struct {
	file, sha  string
	start, end int
}

// ValidateFunctions checks the functions table and the function references
// of the uses against each other. A report without the table, or with an
// empty one, is valid when no use names a function. Every row is valid,
// unique, sorted by ID and named by a use. A reference names a row of the
// same file and digest whose range holds the operation, and no smaller row
// holds it too. Uses at one operation name one row or none. Two rows of a
// file are nested or apart. A reader cannot know that a name is true; it
// checks that the records agree.
func ValidateFunctions(r *AnalysisReport) error {
	files := map[string]string{}
	for _, e := range r.Files {
		if _, seen := files[e.Span.File]; !seen {
			files[e.Span.File] = e.SHA256
		}
	}
	rows := make(map[string]int, len(r.Functions))
	for i, f := range r.Functions {
		at := fmt.Sprintf("functions[%d]", i)
		if err := validFunctionRow(f); err != nil {
			return fmt.Errorf("%s.%w", at, err)
		}
		if i > 0 && r.Functions[i-1].ID >= f.ID {
			return fmt.Errorf("%s.id: rows must be unique and sorted by ID", at)
		}
		if digest, listed := files[f.Span.File]; listed && digest != f.SHA256 {
			return fmt.Errorf("%s.sha256: the row's digest differs from the file's in files", at)
		}
		rows[f.ID] = i
	}
	nesting, err := nestFunctions(r.Functions)
	if err != nil {
		return err
	}
	used := make([]bool, len(r.Functions))
	holder := map[functionSink]string{}
	for i, u := range r.Uses {
		at := fmt.Sprintf("uses[%d].function_id", i)
		s := u.Sink.Span
		key := functionSink{s.File, u.Sink.SHA256, s.StartByte, s.EndByte}
		if prev, seen := holder[key]; seen && prev != u.FunctionID {
			return fmt.Errorf("%s: two uses at one operation name different functions", at)
		}
		holder[key] = u.FunctionID
		if u.FunctionID == "" {
			continue
		}
		if s.EndByte <= s.StartByte {
			return fmt.Errorf("%s: only an operation with a byte range has a function", at)
		}
		if r.Functions == nil {
			return fmt.Errorf("%s: a reference needs the report's functions table", at)
		}
		n, ok := rows[u.FunctionID]
		if !ok {
			return fmt.Errorf("%s: names no row of functions", at)
		}
		used[n] = true
		f := r.Functions[n]
		if f.Span.File != s.File || f.SHA256 != u.Sink.SHA256 {
			return fmt.Errorf("%s: the function is in another file or revision than the operation", at)
		}
		if !spanHolds(f.Span, s) {
			return fmt.Errorf("%s: the function's range does not hold the operation", at)
		}
		if inner := nesting.innermost(f.Span.File, f.SHA256, s); inner != n {
			return fmt.Errorf("%s: a smaller function of the table holds the operation", at)
		}
	}
	for i := range used {
		if !used[i] {
			return fmt.Errorf("functions[%d]: no use names this row", i)
		}
	}
	return nil
}

func validFunctionRow(f EnclosingFunction) error {
	s := f.Span
	switch {
	case !SafeInputPath(s.File) || s.StartByte < 0 || s.EndByte <= s.StartByte || s.StartLine < 1 || s.EndLine < s.StartLine:
		return errors.New("span: a source range of a safe relative path is required")
	case !validSavedDigest(f.SHA256):
		return errors.New("sha256: 64 lowercase hexadecimal digits are required")
	case !ValidFunctionLabel(f.Name):
		return errors.New("name: one line of 1 to 120 characters is required")
	case f.ID != FunctionID(s.File, f.SHA256, s.StartByte, s.EndByte):
		return errors.New("id: the ID must derive from the file, its digest and the range")
	}
	return nil
}

// functionNesting holds the rows of each file revision in source order with
// the index of the row around each one, or -1.
type functionNesting struct {
	files map[[2]string][]int
	rows  []EnclosingFunction
	outer []int
}

// nestFunctions orders the rows of each file revision by start, outer rows
// first, and finds the row around each row. Two rows that overlap without one
// holding the other are an error.
func nestFunctions(rows []EnclosingFunction) (functionNesting, error) {
	n := functionNesting{files: map[[2]string][]int{}, rows: rows, outer: make([]int, len(rows))}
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
					return n, fmt.Errorf("functions[%d].span: two rows of one file overlap without one holding the other", i)
				}
				n.outer[i] = top
			}
			open = append(open, i)
		}
	}
	return n, nil
}

// innermost returns the index of the smallest row of a file revision whose
// range holds s, or -1.
func (n functionNesting) innermost(file, sha string, s Span) int {
	list := n.files[[2]string{file, sha}]
	j := sort.Search(len(list), func(k int) bool { return n.rows[list[k]].Span.StartByte > s.StartByte }) - 1
	if j < 0 {
		return -1
	}
	i := list[j]
	for i >= 0 && !spanHolds(n.rows[i].Span, s) {
		i = n.outer[i]
	}
	return i
}
