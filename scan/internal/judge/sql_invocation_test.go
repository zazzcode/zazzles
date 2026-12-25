package judge

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

func TestSQLInvocationTargets(t *testing.T) {
	c, err := New("gemini", "gemini-decision-1", "offline")
	if err != nil {
		t.Fatal(err)
	}
	u := sqlTextUse(false)
	original, err := c.sqlTextPayload(u)
	if err != nil || bytes.Contains(original, []byte("byte_range")) || bytes.Contains(original, []byte("invocation")) {
		t.Fatalf("direct operation changed: %v", err)
	}
	inv := analysis.Evidence{Kind: "sql_invocation", Span: analysis.Span{File: "handler.js", StartLine: 5, EndLine: 5, StartByte: 70, EndByte: 77}, Text: "read(x)"}
	via := inv
	via.Span.File = "middle.js"
	u.Context = append(u.Context, inv, via)
	var previous []byte
	for _, offset := range []int{70, 79} {
		u.Context[len(u.Context)-2].Span.StartByte = offset
		u.Context[len(u.Context)-2].Span.EndByte = offset + 7
		b, err := c.sqlTextPayload(u)
		if err != nil || bytes.Equal(previous, b) {
			t.Fatalf("identical expressions at separate byte ranges: %v", err)
		}
		previous = b
		var wire struct{ Input string }
		var q struct {
			Call, Invocation sqlTextTarget
			Via              []sqlTextTarget `json:"intermediate_calls"`
		}
		if json.Unmarshal(b, &wire) != nil || json.Unmarshal([]byte(wire.Input), &q) != nil ||
			q.Invocation.Range == nil || *q.Invocation.Range != (sqlTextRange{offset, offset + 7}) ||
			q.Invocation.Text != inv.Text || q.Call.Range == nil || q.Call.Range.Start != u.Sink.Span.StartByte ||
			q.Call.Range.End != u.Sink.Span.EndByte || len(q.Via) != 1 || q.Via[0].File != via.Span.File {
			t.Fatalf("wrong endpoint or intermediate call: %+v", q)
		}
	}
}

func TestSQLInvocationSelection(t *testing.T) {
	u := sqlTextUse(false)
	block := u.Sink
	block.Kind = "sql_source"
	block.ModelText = "masked"
	u.Context = []analysis.Evidence{u.Context[0], block}
	kept, err := sqlTextSource(u)
	if err != nil || len(kept) != 1 || documentText(kept[0]) != "masked" {
		t.Fatalf("wrong focused source %v %v", kept, err)
	}
	u.Context[1].Span.File = "elsewhere.js"
	if _, err = sqlTextSource(u); err == nil || !strings.Contains(err.Error(), "holds the call") {
		t.Fatal("lost operation accepted")
	}
}

// The later operation still receives its guard and the first operation.
// The first operation needs none of the trailing conditional.
func TestSQLInvocationBranchBlocks(t *testing.T) {
	for _, ext := range []string{"py", "js", "ts"} {
		p := invocationCase(t, ext, "B2b")
		root := t.TempDir()
		for file, source := range p.files {
			if err := os.WriteFile(filepath.Join(root, file), []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
		}
		report, err := pipeline.Analyze(root, "")
		if err != nil {
			t.Fatal(err)
		}
		if len(report.Uses) != 4 {
			t.Fatalf("%s: got %d uses", ext, len(report.Uses))
		}
		client, err := New("gemini", "gemini-decision-1", "offline")
		if err != nil {
			t.Fatal(err)
		}
		account := NewAccounting(client, false, 0)
		record := account.Snapshot(report)
		if record.WireVersion == nil || *record.WireVersion != "evidence-v9" {
			t.Fatalf("wrong wire identity %v", record.WireVersion)
		}
		for _, u := range report.Uses {
			body, err := client.sqlTextPayload(u)
			if err != nil {
				t.Fatal(err)
			}
			q := decodeInvocation(t, body)
			indices := q.candidates(p)
			if len(indices) != 1 || len(q.missing(p.pairs[indices[0]])) > 0 {
				t.Fatalf("%s incomplete %v", ext, q)
			}
			hasStock := bytes.Contains(body, []byte("FROM stock"))
			if hasStock != (q.Call.Line == 6) {
				t.Errorf("%s line %d includes stock: %v", ext, q.Call.Line, hasStock)
			}
		}
	}
}
