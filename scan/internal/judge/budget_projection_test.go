package judge

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A surrounding call can be kept in the record but removed from the request.
// Check the serialized request independently of the budget's list of holders.
func TestRequestBudgetProjectedHolder(t *testing.T) {
	c, err := New("openai", "fixture-model", "offline")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name      string
		holder    string
		forceLoss bool
	}{
		{"filtered holder keeps the smaller item", unreadHelperAround, false},
		{"filtered holder cannot hide a real loss", unreadHelperAround, true},
		{"visible holder keeps the text", "handler", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := identityUse()
			const marker = "uniqueInnerText"
			inner := u.Sink
			inner.Kind, inner.Text = "helper_definition", marker
			inner.Span.StartByte = u.Sink.Span.EndByte + 2
			if tc.forceLoss {
				inner.Text += strings.Repeat("x", requestLimit)
			}
			inner.Span.EndByte = inner.Span.StartByte + len(inner.Text)

			holder := u.Sink
			holder.Kind = tc.holder
			holder.Text = "wrap(" + u.Sink.Text + ", " + inner.Text + ")"
			holder.Span.StartByte -= len("wrap(")
			holder.Span.EndByte = inner.Span.EndByte + 1
			u.Context = []analysis.Evidence{holder, inner}
			u.Completeness = &analysis.Completeness{}
			if tc.holder == unreadHelperAround {
				u.Completeness.Blockers = []analysis.Gap{{Kind: unreadHelperGap, At: holder.Span}}
			}
			if !tc.forceLoss {
				u.Context = append(u.Context, analysis.Evidence{
					Kind: analysis.SourceExcerptKind, Text: strings.Repeat("z", requestLimit),
					Span: analysis.Span{File: "extra.js", StartLine: 1, EndLine: 1, EndByte: requestLimit},
				})
			}
			full, err := c.payloadForm(u, true)
			if err != nil || len(full) <= requestLimit || !bytes.Contains(full, []byte(marker)) {
				t.Fatalf("expected the inner text in an oversized request, got %d bytes, err %v", len(full), err)
			}
			sent, omitted, err := c.budgetedPayload(u)
			if err != nil || len(sent) > requestLimit {
				t.Fatalf("sent %d bytes, err %v", len(sent), err)
			}
			visible := bytes.Contains(sent, []byte(marker))
			i := slices.IndexFunc(omitted, func(o analysis.EvidenceOmission) bool { return o.Span == inner.Span })
			if visible == tc.forceLoss {
				t.Errorf("inner text visible=%t, want %t", visible, !tc.forceLoss)
			}
			if want := tc.forceLoss || tc.holder == "handler"; (i >= 0) != want {
				t.Errorf("inner text omitted=%t, want %t, omissions=%+v", i >= 0, want, omitted)
			}
			if i >= 0 && omitted[i].Lossless != visible {
				t.Errorf("lossless=%t but inner text visible=%t", omitted[i].Lossless, visible)
			}
		})
	}
}
