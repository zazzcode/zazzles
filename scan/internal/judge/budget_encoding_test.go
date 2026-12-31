package judge

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Tests forcing a split or omission must size the full request after the
// lossless encoding retry. Keep the client under test on its normal path.
func unescapedBudgetForm(c *Client, u analysis.CandidateUse) ([]byte, error) {
	sizer := *c
	sizer.unescapedHTML = true
	return sizer.payloadForm(u, true)
}

func TestBudgetEncodingPreservesNestedJSON(t *testing.T) {
	const sample = `"<tag>&" \u003c \\ café 東京`
	for _, provider := range []string{"openai", "gemini", "jev"} {
		t.Run(provider, func(t *testing.T) {
			c := Client{provider: provider, model: "fixture-model"}
			u := functionUse()
			u.EntryFacts.Function.Mentions[0].Text = sample
			u.Sink.Text = sample + strings.Repeat("<>&", 3500)
			full, err := c.payloadForm(u, true)
			if err != nil || len(full) <= requestLimit {
				t.Fatalf("expected an oversized request, got %d bytes, err=%v", len(full), err)
			}
			tr, err := c.Preview(u)
			if err != nil || len(tr.Request) > requestLimit || len(tr.EvidenceOmissions) != 0 || !bytes.Contains(tr.Request, []byte("<tag>&")) {
				t.Fatalf("expected unescaped, complete request, got %d bytes, err=%v", len(tr.Request), err)
			}
			if !reflect.DeepEqual(decodeBudgetRequest(t, provider, full), decodeBudgetRequest(t, provider, tr.Request)) {
				t.Fatal("encoding changed evidence or questions")
			}
			again, err := c.Preview(u)
			if err != nil || !bytes.Equal(tr.Request, again.Request) {
				t.Fatal("request changed on repeat")
			}
			u.Sink.Text = sample
			small, err := c.payloadForm(u, true)
			if err != nil || !bytes.Contains(small, []byte(`\\u003ctag\\u003e\\u0026`)) {
				t.Fatal("expected the original escaped encoding")
			}
			got, err := c.Preview(u)
			if err != nil || !bytes.Equal(small, got.Request) {
				t.Fatal("changed the bytes of a request that already fit")
			}
		})
	}
}

func TestBudgetEncodingReplay(t *testing.T) {
	c := Client{provider: "openai", model: "fixture-model"}
	u := xssClaim("raw")
	u.Sink.Text = strings.Repeat("<>&", 3500)
	tr, err := c.Preview(u)
	if err != nil || len(tr.Request) > requestLimit || !bytes.Contains(tr.Request, []byte("<>&")) {
		t.Fatalf("expected unescaped request, got %d bytes, err=%v", len(tr.Request), err)
	}
	tr.HTTPStatus, tr.Response = 200, xssAnswer(u, c.provider, "unknown")
	data, err := json.Marshal(tr)
	if err != nil {
		t.Fatal(err)
	}
	var saved DecisionTrace
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if a := c.Replay(u, saved); a.Status != "completed" {
		t.Fatal(a.Reason)
	}
	saved.RequestDigest = ""
	if c.Replay(u, saved).Status != "failed" {
		t.Fatal("replayed escaped trace missing the wire digest")
	}
	saved.RequestDigest = tr.RequestDigest
	saved.RequestBytes++
	if c.Replay(u, saved).Status != "failed" {
		t.Fatal("replayed escaped trace with incorrect wire length")
	}
	saved.RequestBytes--
	saved.Request = bytes.Replace(saved.Request, []byte("fixture-model"), []byte("changed-model"), 1)
	if c.Replay(u, saved).Status != "failed" {
		t.Fatal("replayed a different request")
	}
}

func decodeBudgetRequest(t *testing.T, provider string, payload []byte) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(payload, &body); err != nil {
		t.Fatal(err)
	}
	key := "input"
	if provider == "jev" {
		key = "state"
	}
	text, ok := body[key].(string)
	if !ok {
		t.Fatalf("missing nested JSON string in %s", key)
	}
	var input map[string]any
	if err := json.Unmarshal([]byte(text), &input); err != nil {
		t.Fatal(err)
	}
	body[key] = input
	return body
}
