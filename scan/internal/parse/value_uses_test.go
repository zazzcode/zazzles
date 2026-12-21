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
