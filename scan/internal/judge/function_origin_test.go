package judge

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func functionUse() analysis.CandidateUse {
	at := func(line int, text string) analysis.Evidence {
		return analysis.Evidence{Text: text, Span: analysis.Span{File: "worker.js", StartLine: line, EndLine: line}}
	}
	e := analysis.NewFunctionEntry("entry:1", "app", "resize", at(3, "function resize(job) { exec('convert ' + job.data.name) }"),
		[]analysis.Evidence{at(1, "const Queue = require('bull')"), at(9, "queue.process(resize)")}, nil)
	return analysis.CandidateUse{EntryID: e.ID, EntryKind: e.Kind, EntryFacts: &e,
		Sink: at(3, "exec('convert ' + job.data.name)")}
}

func TestFunctionOriginQuestionIsAdded(t *testing.T) {
	use := functionUse()
	plain := use
	plain.EntryFacts = nil
	for provider, model := range map[string]string{"openai": "gpt-6-luna", "gemini": "", "jev": "jev-1.14.0"} {
		c, err := New(provider, model, "key")
		if err != nil {
			t.Fatal(err)
		}
		before, err := c.payload(plain)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(before), "function_origin") {
			t.Errorf("%s: a record of another entry gets the question", provider)
		}
		p, err := c.payload(use)
		if err != nil {
			t.Fatal(err)
		}
		var body map[string]any
		if err := json.Unmarshal(p, &body); err != nil {
			t.Fatal(err)
		}
		text, _ := body["input"].(string)
		if provider == "jev" {
			text, _ = body["state"].(string)
		}
		var input struct {
			Origin struct {
				Function     string              `json:"function"`
				At           string              `json:"at"`
				HandedOver   []map[string]string `json:"handed_over"`
				ProjectCalls []map[string]string `json:"project_calls"`
			} `json:"function_origin"`
		}
		if err := json.Unmarshal([]byte(text), &input); err != nil {
			t.Fatalf("%s: the input is no longer JSON: %v", provider, err)
		}
		o := input.Origin
		if o.Function != "resize" || o.At != "worker.js:3" || len(o.HandedOver) != 2 || o.HandedOver[1]["text"] != "queue.process(resize)" || o.ProjectCalls == nil {
			t.Errorf("%s: facts %+v", provider, o)
		}
		asked, _ := json.Marshal(body["questions"])
		for _, want := range []string{originQuestion, `"outside"`, `"operator"`, `"project_code_only"`, `"cannot_tell"`} {
			if !strings.Contains(string(asked), want) {
				t.Errorf("%s: the questions lack %s", provider, want)
			}
		}
	}
}

func TestFunctionOriginDecidesTheStatus(t *testing.T) {
	for _, tc := range []struct{ operation, origin, want string }{
		{"confirmed_vulnerability", "outside", "confirmed_vulnerability"},
		{"poor_practice", "outside", "poor_practice"},
		{"confirmed_vulnerability", "operator", "not_applicable"},
		{"confirmed_vulnerability", "project_code_only", "not_applicable"},
		{"needs_evidence", "operator", "not_applicable"},
		{"confirmed_vulnerability", "cannot_tell", "needs_evidence"},
		{"poor_practice", "cannot_tell", "needs_evidence"},
		{"confirmed_vulnerability", "", "needs_evidence"},
		{"protected_for_claim", "cannot_tell", "protected_for_claim"},
	} {
		a := analysis.Assessment{FindingStatus: tc.operation}
		if tc.origin != "" {
			a.Resolutions = []analysis.Resolution{{Question: originQuestion, Answer: tc.origin}}
		}
		applyFunctionOrigin(functionUse(), &a)
		if a.FindingStatus != tc.want {
			t.Errorf("%s with the origin %q: %s, want %s", tc.operation, tc.origin, a.FindingStatus, tc.want)
		}
		if tc.want == "needs_evidence" && len(a.BlockingGaps) == 0 {
			t.Errorf("%s with the origin %q names no limit", tc.operation, tc.origin)
		}
	}
	a := analysis.Assessment{FindingStatus: "confirmed_vulnerability", Resolutions: []analysis.Resolution{{Question: originQuestion, Answer: "operator"}}}
	other := functionUse()
	other.EntryFacts = &analysis.EntryPoint{Kind: "http", HTTP: &analysis.HTTPEntryMetadata{}}
	if applyFunctionOrigin(other, &a); a.FindingStatus != "confirmed_vulnerability" {
		t.Error("the answer changed a record of a route")
	}
}

// An answer that the model itself holds unlikely counts as "cannot tell".
func TestFunctionOriginNeedsAProbableAnswer(t *testing.T) {
	for _, tc := range []struct {
		probability float64
		want        string
	}{{.9, "operator"}, {.5, "operator"}, {.4, "cannot_tell"}} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				Questions map[string]struct{ Criteria map[string]string }
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			answers := map[string]any{}
			for name, q := range body.Questions {
				choice, p := "", tc.probability
				for value := range q.Criteria {
					if choice == "" || value < choice {
						choice = value
					}
				}
				if name == originQuestion {
					choice = "operator"
				}
				rest := (1 - p) / float64(len(q.Criteria)-1)
				probabilities := map[string]float64{}
				for value := range q.Criteria {
					probabilities[value] = rest
				}
				probabilities[choice] = p
				answers[name] = map[string]any{"type": "choice", "choice": choice, "confidence": p, "probabilities": probabilities}
			}
			b, _ := json.Marshal(map[string]any{"answers": answers})
			fmt.Fprint(w, string(b))
		}))
		c, err := New("gemini", "", "key")
		if err != nil {
			t.Fatal(err)
		}
		c.UseEndpoint(server.URL, server.Client())
		use := functionUse()
		a, trace := c.AssessTrace(context.Background(), use)
		server.Close()
		replayed := c.Replay(use, trace)
		for name, got := range map[string]analysis.Assessment{"scan": a, "replay": replayed} {
			var found []analysis.Resolution
			for _, r := range got.Resolutions {
				if r.Question == originQuestion {
					found = append(found, r)
				}
			}
			if got.Status != "completed" || len(found) != 1 || found[0].Answer != tc.want || found[0].Verified || found[0].Blocker == nil {
				t.Errorf("%s at %.1f: status %s %s, resolutions %+v", name, tc.probability, got.Status, got.Reason, found)
			}
		}
	}
}
