package parse

import (
	"slices"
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

// TestValueUsesFilesHidingUses checks that a file the scan leaves out by design is listed
// with its own reason and is not one in which a use may be hidden.
func TestValueUsesFilesHidingUses(t *testing.T) {
	var v ValueUses
	v.Unread("tests/a_test.py", UnreadOutOfScope)
	v.Unread("tests/b_test.py", UnreadTestWithoutEntry)
	v.Unread("bad.py", UnreadSyntax)
	v.Unread("big.py", UnreadLoad)
	v.Unread("odd.py", UnreadFailed)
	v.Sort()
	if got := v.FilesHidingUses(); !slices.Equal(got, []string{"bad.py", "big.py", "odd.py"}) {
		t.Errorf("files hiding uses %v, want the three that were not read", got)
	}
	if len(v.FilesUnread) != 5 || v.UnreadWhy["tests/a_test.py"] != UnreadOutOfScope || v.UnreadWhy["tests/b_test.py"] != UnreadTestWithoutEntry {
		t.Errorf("unread %v %v, want the two files left out by design listed with their reasons", v.FilesUnread, v.UnreadWhy)
	}
	var none ValueUses
	none.Unread("tests/a_test.py", UnreadOutOfScope)
	none.Unread("tests/b_test.py", UnreadTestWithoutEntry)
	if got := none.FilesHidingUses(); len(got) != 0 {
		t.Errorf("files hiding uses %v, want none", got)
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
	s.Entry("tests/later.py")
	for _, tc := range []struct {
		file        string
		test, reads bool
	}{
		{"app.py", false, true},
		{"lib.py", false, true}, // no entry, and the walk of the uses reads it
		{"tests/app.py", true, true},
		{"tests/named.py", true, true},
		{"tests/later.py", true, true},
		{"tests/test_bus.py", true, false},
	} {
		if got := s.Reads(tc.file, tc.test); got != tc.reads {
			t.Errorf("%s (test %v): read %v, want %v", tc.file, tc.test, got, tc.reads)
		}
	}
	if whole := ScopeOfReport(nil, ""); whole.Reads("", true) || !whole.Reads("lib.py", false) || whole.HasEntry("") {
		t.Error("a whole scan without a report reads a test, or not the application")
	}
}
