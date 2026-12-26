package codescan

import "testing"

// TestPacketEvidenceHasNoLineOfNames: an excerpt without text only names, in the report,
// the statements that the scan left out of its request. It cites no code, so a packet
// does not list its place as evidence.
func TestPacketEvidenceHasNoLineOfNames(t *testing.T) {
	at := span{File: "app.js", StartLine: 3, EndLine: 3, StartByte: 40, EndByte: 40}
	rows, omitted := useEvidence(scanUse{Context: []evidence{
		{Kind: "source_excerpt", Text: "const a = 1", Span: span{File: "app.js", StartLine: 1, EndLine: 1, EndByte: 11}},
		{Kind: "source_excerpt", Span: at},
		{Kind: "entry_registration", Span: at},
	}})
	var kinds []string
	for _, r := range rows {
		if r.Role == "context" {
			kinds = append(kinds, r.Kind)
		}
	}
	if omitted != 0 || len(kinds) != 2 || kinds[0] != "source_excerpt" || kinds[1] != "entry_registration" {
		t.Errorf("context rows %v, omitted %d", kinds, omitted)
	}
}
