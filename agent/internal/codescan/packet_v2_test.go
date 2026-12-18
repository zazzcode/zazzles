package codescan

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// packetContextOf builds the context of a saved capture for selected records.
func packetContextOf(t *testing.T, findings []byte, selected ...int) *packetContext {
	t.Helper()
	c, prose := loadTestCapture(t, findings)
	return newPacketContext(newPacketIndex(c, nil, nil), newHomeIndex(c, prose), nil, selected, nil)
}

// TestPacketContextLimits holds the limits of context: a selected record and
// its entry cost nothing, a roster and the response each stop at their limit
// and a record in a second roster adds no second entry.
func TestPacketContextLimits(t *testing.T) {
	findings := readTestFile(t, cardCaptureRoot, cardRule, "cards", "findings.json")
	other := func(p *packetContext) int {
		return slices.IndexFunc(p.c.items, func(item Item) bool { return !p.ownEntries[item.EntryID] })
	}
	p := packetContextOf(t, findings, 0)
	n := other(p)
	first, second := &roster{}, &roster{}
	if !p.take(first, 0) || p.relations != 0 || p.extra != 0 {
		t.Error("a selected record costs context")
	}
	if !p.take(first, n) || !p.take(second, n) || p.relations != 2 || p.extra == 0 || len(first.entries) != 1 {
		t.Errorf("a record in two rosters costs %d relations and %d entries", p.relations, p.extra)
	}
	extra := p.extra
	if p.take(&roster{}, n); p.extra != extra {
		t.Error("an entry of the response is counted again")
	}
	for name, fill := range map[string]func(p *packetContext, r *roster){
		"records of a roster":     func(_ *packetContext, r *roster) { r.members = maxRosterMembers },
		"entries of a roster":     func(_ *packetContext, r *roster) { r.entries = fullEntries(maxRosterEntries) },
		"records of the response": func(p *packetContext, _ *roster) { p.relations = maxContextRelations },
		"entries of the response": func(p *packetContext, _ *roster) { p.extra = maxContextEntries },
	} {
		p, r := packetContextOf(t, findings, 0), &roster{}
		fill(p, r)
		if p.take(r, n) || p.records[n] {
			t.Errorf("%s: a record past the limit is kept", name)
		}
		if !p.take(r, 0) {
			t.Errorf("%s: the selected record is cut", name)
		}
	}
	if p := packetContextOf(t, findings, 0); true {
		p.extra = maxContextEntries
		if p.takeEntry(&roster{}, p.c.items[n].EntryID) {
			t.Error("an entry past the limit is kept")
		}
		if p.omit(0); !p.complete {
			t.Error("a list that leaves out nothing makes the context incomplete")
		}
		if p.omit(1) != 1 || p.complete {
			t.Error("a cut list leaves the context complete")
		}
	}
}

func fullEntries(n int) map[string]bool {
	out := map[string]bool{}
	for k := range n {
		out[strings.Repeat("e", k+1)] = true
	}
	return out
}

// TestPacketV2Overflow holds the one error of a response that does not fit
// and that no part of it is written.
func TestPacketV2Overflow(t *testing.T) {
	var result packetResponseV2
	if _, err := encodePacketV2(result, 64); err == nil || err.Error() != "size_limit: packet response exceeds limit" {
		t.Errorf("a response past its limit gives %v", err)
	}
	p := packetContextOf(t, readTestFile(t, cardCaptureRoot, cardRule, "cards", "findings.json"), 0)
	result.Packets = []packet{p.facts(p.c.items[0], packetProse{})}
	if err := p.fill(&result, &budget{references: maxReferences}); err == nil {
		t.Error("the tables of a response are not counted as references")
	}
	dir := t.TempDir()
	request := filepath.Join(dir, "request.json")
	if err := os.WriteFile(request, []byte(`{"schema":"zazzles.agent.scan-packet/v2","capture":{},"work_ids":["b","a"]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if code, err := RunPacket(request, &out); code != 1 || err == nil || out.Len() != 0 {
		t.Errorf("a wrong request gives exit %d, %v and %d bytes", code, err, out.Len())
	}
}

// TestPacketCursor holds a cursor to its version, report, selection and
// exact text.
func TestPacketCursor(t *testing.T) {
	cursor := encodeCursor("c1", "report", "selection", "sc-1")
	var last string
	if !decodeCursor(cursor, "c1", "report", "selection", &last) || last != "sc-1" {
		t.Fatalf("a cursor does not read back: %q", last)
	}
	for name, tc := range map[string][4]string{
		"version":   {cursor, "i1", "report", "selection"},
		"report":    {cursor, "c1", "other", "selection"},
		"selection": {cursor, "c1", "report", "other"},
		"padding":   {cursor + "=", "c1", "report", "selection"},
		"no base64": {"%", "c1", "report", "selection"},
		"no list":   {"e30", "c1", "report", "selection"},
		"empty":     {"", "c1", "report", "selection"},
	} {
		if decodeCursor(tc[0], tc[1], tc[2], tc[3], &last) {
			t.Errorf("a cursor with another %s is taken", name)
		}
	}
}
