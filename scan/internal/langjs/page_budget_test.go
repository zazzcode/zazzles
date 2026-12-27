package langjs

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestEarlierValuesGiveWay: when the budget of evidence is full, a page call without a record gets room from one that has several.
// A record is an entry (r is a route, whose records are not charged), a page call, and for the value of an earlier line its name.
func TestEarlierValuesGiveWay(t *testing.T) {
	entry, scan := maxEntryEvidence, maxScanEvidence
	defer func() { maxEntryEvidence, maxScanEvidence = entry, scan }()
	for name, tt := range map[string]struct {
		entry, scan int // records of a full budget
		add, want   string
	}{
		"room for all":                        {4, 9, "a1x a1y a2x", "a1x a1y a2x"},
		"the last one that is not the only":   {3, 9, "a1x a1y a2x a3x", "a1x a2x a3x"},
		"only for a call that has none":       {3, 9, "a1x a1y a1z a2x a2y", "a1x a1y a2x"},
		"every call has one":                  {3, 9, "a1x a2x a3x a4x", "a1x a2x a3x"},
		"never the last one of a call":        {2, 9, "a1x a1y a2x a3x", "a1x a2x"},
		"a record without an earlier value":   {2, 9, "a1x a1 a2x", "a1 a2x"},
		"none of another entry":               {2, 9, "a1x a1y b1x b2x b3x", "a1x a1y b1x b2x"},
		"of another entry for a whole scan":   {9, 3, "a1x a1y a1z b1x", "a1x a1y b1x"},
		"a record that costs nothing stays":   {9, 2, "a1x a1y r1x r1y b1x", "a1x r1x r1y b1x"},
		"nothing for a record too large":      {3, 9, "a1x a1y a2x a2y! a3x!", "a1x a1y a2x"},
		"the same call of two entries is two": {9, 2, "a1x a1y b1x", "a1x b1x"},
	} {
		p := newRecordPicker(&analysis.AnalysisReport{}, func(entry string) bool { return entry != "r" })
		size := 0
		for _, r := range strings.Fields(tt.add) {
			line := int(r[1] - '0')
			u := analysis.CandidateUse{ID: r, EntryID: r[:1], Kind: "xss_candidate", Sink: analysis.Evidence{Text: strings.Repeat("s", 100), Span: analysis.Span{File: "a.js", StartLine: line, StartByte: line, EndByte: line + 1}}}
			if strings.HasSuffix(r, "!") { // larger than the whole budget
				u.Sink.Text = strings.Repeat("s", 1000)
			}
			if value := r[2:]; value != "" {
				u.Context = []analysis.Evidence{{Kind: analysis.PageValueName, Text: value}, {Kind: analysis.PageValueGiven, Text: "g", Span: analysis.Span{File: "a.js", EndByte: int(value[0])}}}
			} else {
				u.Context = []analysis.Evidence{{Text: "xx"}}
			}
			if size == 0 {
				size = evidenceText(u)
			}
			maxEntryEvidence, maxScanEvidence = tt.entry*size, tt.scan*size
			p.add(u, 0, 0, false)
		}
		var got []string
		for _, f := range p.found {
			got = append(got, f.use.ID)
		}
		if left := len(strings.Fields(tt.add)) - len(got); fmt.Sprint(got) != "["+tt.want+"]" || p.overBudget != left || (left > 0) != (len(p.dropped) > 0) {
			t.Errorf("%s: %v, want %s; %d left out", name, got, tt.want, p.overBudget)
		}
	}
}

// TestEvidenceTextOfAValue: the code around an earlier value is a part of the function, which the record has already.
func TestEvidenceTextOfAValue(t *testing.T) {
	u := analysis.CandidateUse{Context: []analysis.Evidence{{Kind: "function", Text: "0123456789"}, {Kind: analysis.PageValueBefore, Text: "01234"}, {Kind: analysis.PageValueCode, Text: "567"}}}
	if n := evidenceText(u); n != 10 {
		t.Errorf("%d bytes, want 10", n)
	}
}
