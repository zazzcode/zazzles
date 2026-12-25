package parse

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestValueUsesShape(t *testing.T) {
	def := analysis.Span{File: "a.py", StartByte: 10, EndByte: 40, StartLine: 2, EndLine: 3}
	other := analysis.Span{File: "a.py", StartByte: 0, EndByte: 5, StartLine: 1, EndLine: 1}
	line := analysis.Span{File: "b.py", StartByte: 7, EndByte: 30, StartLine: 4, EndLine: 4}
	bound := analysis.Span{File: "b.py", StartByte: 0, EndByte: 6, StartLine: 1, EndLine: 1}
	var v ValueUses
	v.Add(ValueUse{Definition: def, DefinitionKind: ValueFunction, Site: SiteValue, Line: line, Receiver: "bus", ReceiverAt: &bound})
	v.Add(ValueUse{Definition: def, DefinitionKind: ValueFunction, Site: SiteValue, Line: line, Receiver: "bus", ReceiverAt: &bound}) // the same place twice
	v.Add(ValueUse{Definition: def, DefinitionKind: ValueFunction, Site: SiteValue, Line: line, ResultHanded: true, Receiver: "hub"})
	v.Add(ValueUse{Definition: other, DefinitionKind: ValueClass, Site: SiteBase, Line: other})
	v.Unread("z.py", UnreadSyntax)
	v.Unread("c.py", UnreadLoad)
	v.Unread("z.py", UnreadFailed)
	v.Sort()
	if len(v.Uses) != 3 {
		t.Fatalf("uses %d, want 3: a place is kept once", len(v.Uses))
	}
	if v.Uses[0].Definition != other {
		t.Errorf("first use %v, want the definition that starts first", v.Uses[0].Definition)
	}
	got := v.Of(def)
	if len(got) != 2 || got[0].ResultHanded || !got[1].ResultHanded {
		t.Fatalf("uses of the definition %+v", got)
	}
	if len(got[0].Limits) != 0 {
		t.Errorf("a resolved receiver has limits %v", got[0].Limits)
	}
	if !slices.Equal(got[1].Limits, []string{LimitReceiverUnresolved}) {
		t.Errorf("a receiver without a binding has limits %v, want %s", got[1].Limits, LimitReceiverUnresolved)
	}
	if !slices.Equal(v.FilesUnread, []string{"c.py", "z.py"}) {
		t.Errorf("files unread %v", v.FilesUnread)
	}
	if v.UnreadWhy["z.py"] != UnreadSyntax || v.UnreadWhy["c.py"] != UnreadLoad {
		t.Errorf("reasons %v, want the first reason of each file", v.UnreadWhy)
	}
}

// TestValueUsesFilesHidingUsesOf checks the one rule about the unread files: a file that
// was not read by failure hides a use of anything, and a file that is left unread by
// design (out of scope, a test without an entry) hides no use of the application and
// hides one of an entry or a definition in a file of its own kind, read or not.
func TestValueUsesFilesHidingUsesOf(t *testing.T) {
	entry := func(file string) analysis.EntryPoint {
		return analysis.EntryPoint{Location: analysis.Evidence{Span: analysis.Span{File: file}}}
	}
	scope := ScopeOfReport(&analysis.AnalysisReport{Entries: []analysis.EntryPoint{entry("app.py"), entry("tests/app.py")}}, "")
	var v ValueUses
	v.OutOfScope("docs/a_test.py", false)
	v.OutOfScope("docs/main.py", true) // the file that --entry names
	for file, want := range map[string]bool{"app.py": true, "tests/app.py": true, "tests/b_test.py": false, "tests/views.py": false} {
		if got := v.InScope(scope, file, strings.HasPrefix(file, "tests/")); got != want {
			t.Errorf("%s: in scope %v, want %v", file, got, want)
		}
	}
	v.Unread("bad.py", UnreadSyntax)
	v.Unread("big.py", UnreadLoad)
	v.Unread("odd.py", UnreadFailed)
	v.Sort()
	failed := []string{"bad.py", "big.py", "odd.py"}
	inTest := []string{"bad.py", "big.py", "odd.py", "tests/b_test.py", "tests/views.py"}
	for _, tc := range []struct {
		name  string
		files []string
		want  []string
	}{
		{"the application", nil, failed},
		{"an entry and a definition outside the tests", []string{"app.py", "lib.py"}, failed},
		{"a file that the collection does not know", []string{"gone.py"}, failed},
		{"a definition in a file out of scope", []string{"docs/a_test.py"}, []string{"bad.py", "big.py", "docs/a_test.py", "odd.py"}},
		{"an entry in a file out of scope that is read", []string{"docs/main.py"}, []string{"bad.py", "big.py", "docs/a_test.py", "odd.py"}},
		{"a record in a test and out of scope", []string{"tests/app.py", "docs/main.py"}, []string{"bad.py", "big.py", "docs/a_test.py", "odd.py", "tests/b_test.py", "tests/views.py"}},
		{"an entry in a test that is read", []string{"tests/app.py"}, inTest},
		{"a definition in a test that is not read", []string{"tests/views.py"}, inTest},
		{"an entry of the application with a definition in a test", []string{"app.py", "tests/views.py"}, inTest},
	} {
		if got := v.FilesHidingUsesOf(tc.files...); !slices.Equal(got, tc.want) {
			t.Errorf("%s: files hiding uses %v, want %v", tc.name, got, tc.want)
		}
	}
	if len(v.FilesUnread) != 6 || v.UnreadWhy["docs/a_test.py"] != UnreadOutOfScope || v.UnreadWhy["tests/b_test.py"] != UnreadTestWithoutEntry {
		t.Errorf("unread %v %v, want the files left out by design listed with their reasons", v.FilesUnread, v.UnreadWhy)
	}
	var none ValueUses
	none.OutOfScope("docs/a_test.py", false)
	none.InScope(scope, "tests/b_test.py", true)
	if got := none.FilesHidingUsesOf("app.py"); len(got) != 0 {
		t.Errorf("files hiding uses of the application %v, want none", got)
	}
}

// TestValueUsesLimitOfOnePlace checks that a place found twice keeps a limit only when both
// readings have it, in either order and also after Sort.
func TestValueUsesLimitOfOnePlace(t *testing.T) {
	def := analysis.Span{File: "a.py", StartByte: 10, EndByte: 40}
	line := analysis.Span{File: "a.py", StartByte: 50, EndByte: 60}
	firm := ValueUse{Definition: def, Site: SiteValue, Line: line}
	unclear := ValueUse{Definition: def, Site: SiteValue, Line: line, Limits: []string{LimitUnclear}}
	for name, order := range map[string][]ValueUse{"firm first": {firm, unclear}, "unclear first": {unclear, firm}} {
		var v ValueUses
		v.Add(order[0])
		v.Sort()
		v.Add(order[1])
		if len(v.Uses) != 1 || len(v.Uses[0].Limits) != 0 {
			t.Errorf("%s: uses %+v, want one use without a limit", name, v.Uses)
		}
	}
	var v ValueUses
	v.Add(unclear)
	v.Add(unclear)
	if !slices.Equal(v.Uses[0].Limits, []string{LimitUnclear}) {
		t.Errorf("limits %v, want the limit that both readings have", v.Uses[0].Limits)
	}
}

// TestValueUsesRecover checks that a failure of the collection leaves the file unread, with
// its reason, and does not reach the walk that the hook runs in.
func TestValueUsesRecover(t *testing.T) {
	var v ValueUses
	func() {
		defer v.Recover("a.py")
		var none map[string]bool
		none["x"] = true
	}()
	if !slices.Equal(v.FilesUnread, []string{"a.py"}) || v.UnreadWhy["a.py"] != UnreadFailed {
		t.Errorf("unread %v %v, want a.py as %s", v.FilesUnread, v.UnreadWhy, UnreadFailed)
	}
}

// TestValueUsesPartBesideValue checks that one line can hold a value and a part of it:
// bus.use(Guard.table, Guard) gives the class to the call, and a part of it too.
func TestValueUsesPartBesideValue(t *testing.T) {
	def := analysis.Span{File: "a.py", StartByte: 1, EndByte: 9}
	line := analysis.Span{File: "a.py", StartByte: 20, EndByte: 40}
	for _, order := range [][]string{{HandedPart, HandedCall}, {HandedCall, HandedPart}} {
		var v ValueUses
		for _, to := range order {
			v.Add(ValueUse{Definition: def, Site: SiteValue, Line: line, HandedTo: to})
		}
		v.Sort()
		if len(v.Uses) != 2 || v.Uses[0].HandedTo != HandedCall || v.Uses[1].HandedTo != HandedPart {
			t.Errorf("order %v: uses %+v, want the call, then the part", order, v.Uses)
		}
	}
	if !Handed(HandedCall) || !Handed(HandedMark) || Handed(HandedPart) || Handed("") {
		t.Error("Handed: only a call and a mark get the value itself")
	}
}

// TestValueScope checks the one rule for the files that a collection reads: every file
// that the walk of the uses reads, and every file in which the report has an entry, the
// file that --entry names included. A file of tests without an entry is not read.
func TestValueScope(t *testing.T) {
	entry := func(file string) analysis.EntryPoint {
		return analysis.EntryPoint{Location: analysis.Evidence{Span: analysis.Span{File: file}}}
	}
	r := &analysis.AnalysisReport{Entries: []analysis.EntryPoint{entry("app.py"), entry("tests/app.py")}}
	s := ScopeOfReport(r, "tests/named.py")
	for _, tc := range []struct {
		file        string
		test, reads bool
	}{
		{"app.py", false, true},
		{"lib.py", false, true}, // no entry, and the walk of the uses reads it
		{"tests/app.py", true, true},
		{"tests/named.py", true, true},
		{"tests/test_bus.py", true, false},
	} {
		if got := s.Reads(tc.file, tc.test); got != tc.reads {
			t.Errorf("%s (test %v): read %v, want %v", tc.file, tc.test, got, tc.reads)
		}
	}
	if whole := ScopeOfReport(nil, ""); whole.Reads("", true) || !whole.Reads("lib.py", false) || whole.HasEntry("") {
		t.Error("a whole scan without a report reads a test, or not the application")
	}
	var zero ValueScope // a scope that ScopeOfReport did not make reads the application only
	if zero.Reads("tests/app.py", true) || !zero.Reads("lib.py", false) || zero.HasEntry("tests/app.py") {
		t.Error("a scope without a report reads a test, or not the application")
	}
}

func TestHoldsUse(t *testing.T) {
	span := func(start, end int) analysis.Span {
		return analysis.Span{File: "app", StartByte: start, EndByte: end}
	}
	arg := span(10, 20)
	for _, tc := range []struct {
		name string
		held []analysis.Span
		want bool
	}{
		{"none", nil, false},
		{"equal", []analysis.Span{arg}, true},
		{"inside", []analysis.Span{span(11, 19)}, true},
		{"touches", []analysis.Span{span(5, 10), span(20, 25)}, false},
		{"overlaps", []analysis.Span{span(9, 15), span(12, 21)}, false},
		{"skip wider", []analysis.Span{span(10, 21), span(10, 19)}, true},
		{"first fits", []analysis.Span{span(10, 19), span(10, 21)}, true},
		{"later ends exactly", []analysis.Span{span(9, 13), span(11, 22), span(12, 20)}, true},
		{"empty at end", []analysis.Span{span(20, 20)}, false},
	} {
		if got := HoldsUse(tc.held, arg); got != tc.want {
			t.Errorf("%s: HoldsUse(%v, %v) = %v, want %v", tc.name, tc.held, arg, got, tc.want)
		}
	}
}
