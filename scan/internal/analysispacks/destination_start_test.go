package analysispacks

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestLiteralStart: what the fixed text at the start of a destination settles is computed with
// attack values, and is a fact only where the reading is exact.
func TestLiteralStart(t *testing.T) {
	for text, want := range map[string]string{
		"/members/": StartKeepsHost, "/members": StartKeepsHost, "/a": StartKeepsHost, "?next=": StartKeepsHost, "#": StartKeepsHost,
		"https://site.example/": StartKeepsHost, "https://site.example/shop?item=": StartKeepsHost, "HTTP://site.example/": StartKeepsHost, "members/": StartKeepsHost,
		"/": StartLeavesHost, "//": StartLeavesHost, `/\`: StartLeavesHost, "https://site.example": StartLeavesHost, "https://": StartLeavesHost, "https:": StartLeavesHost,
		"https://tickets-": StartLeavesHost, "https://site.example:8080": StartLeavesHost, "https://user@": StartLeavesHost, " /": StartLeavesHost,
		// No fact: nothing fixed, a text that can become a scheme, another scheme, an escape.
		"": "", "go": "", "javascript:": "", "mailto:": "", "/%2f": "", "/a\x00": "",
	} {
		if got := LiteralStart(text); got != want {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}

// TestLiteralStartEvidence: the evidence is the text as it stands in the source.
func TestLiteralStartEvidence(t *testing.T) {
	operand := analysis.Evidence{Text: `'Location: /members/' . $section`, Span: analysis.Span{File: "a.php", StartLine: 3, EndLine: 3, StartByte: 100, EndByte: 131}, SHA256: "h"}
	e, ok := LiteralStartEvidence(operand, 10, "/members/")
	if !ok || e.Kind != DestinationLiteralStart || e.Text != "/members/" || e.Span.StartByte != 111 || e.Span.EndByte != 120 || e.SHA256 != "h" {
		t.Errorf("evidence %+v %v", e, ok)
	}
	// The text of another line, found again later in the operand, is not its start.
	if _, ok := LiteralStartEvidence(analysis.Evidence{Text: `'Location: ' . $url . '/members/'`}, 10, "/members/"); ok {
		t.Error("a later text gives evidence")
	}
	for _, text := range []string{`f"/members/{x}"`, "`/members/${x}`", `("/members/" + x)`, `"/members/%s" % x`} {
		if _, ok := LiteralStartEvidence(analysis.Evidence{Text: text}, 0, "/members/"); !ok {
			t.Errorf("%s gives no evidence", text)
		}
	}
	for _, literal := range []string{"", "/other/", `/a\n`, "/a\nb"} {
		if _, ok := LiteralStartEvidence(operand, 0, literal); ok {
			t.Errorf("%q gives evidence", literal)
		}
	}
}
