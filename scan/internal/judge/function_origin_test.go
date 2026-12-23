package judge

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

func functionUse() analysis.CandidateUse {
	at := func(line int, text string) analysis.Evidence {
		return analysis.Evidence{Text: text, Span: analysis.Span{File: "worker.js", StartLine: line, EndLine: line}}
	}
	e := analysis.NewFunctionEntry("entry:1", "app", "resize", analysis.Evidence{Text: "function resize(job) { /* only the operator */ exec('convert ' + job.data.name) }", ModelText: "function resize(job) {                         exec('convert ' + job.data.name) }", Span: at(3, "").Span},
		[]analysis.Evidence{at(1, "const Queue = require('bull')"), at(9, "queue.process(resize) // started by cron only")}, nil)
	e.Function.Mentions = []analysis.Evidence{at(20, "jobs.add('resize', {name: req.query.n}) /* a fixed name */")}
	return analysis.CandidateUse{EntryID: e.ID, EntryKind: e.Kind, EntryFacts: &e,
		Sink: at(3, "exec('convert ' + job.data.name)"), Dependencies: []analysis.Dependency{{Source: at(3, "job")}}}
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
				Mentions     []map[string]string `json:"mentions"`
				Values       []map[string]string `json:"values"`
				Source       string              `json:"source"`
			} `json:"function_origin"`
		}
		if err := json.Unmarshal([]byte(text), &input); err != nil {
			t.Fatalf("%s: the input is no longer JSON: %v", provider, err)
		}
		o := input.Origin
		if o.Function != "resize" || o.At != "worker.js:3" || len(o.HandedOver) != 2 || strings.TrimSpace(o.HandedOver[1]["text"]) != "queue.process(resize)" || o.ProjectCalls == nil ||
			len(o.Values) != 1 || o.Values[0]["text"] != "job" || len(o.Mentions) != 1 || o.Mentions[0]["at"] != "worker.js:20" || strings.TrimSpace(o.Mentions[0]["text"]) != "jobs.add('resize', {name: req.query.n})" {
			t.Errorf("%s: facts %+v", provider, o)
		}
		for _, comment := range []string{"only the operator", "cron only", "a fixed name"} {
			if strings.Contains(text, comment) {
				t.Errorf("%s: the comment %q reaches the model", provider, comment)
			}
		}
		if !strings.Contains(o.Source, "exec('convert '") {
			t.Errorf("%s: the source does not reach the model: %q", provider, o.Source)
		}
		asked, _ := json.Marshal(body["questions"])
		for _, want := range []string{originQuestion, `"outside"`, `"operator"`, `"project_code_only"`, `"cannot_tell"`} {
			if !strings.Contains(string(asked), want) {
				t.Errorf("%s: the questions lack %s", provider, want)
			}
		}
	}
}

// commandUse is a record whose harm needs a value from outside.
func commandUse() analysis.CandidateUse {
	u := functionUse()
	u.Kind = "command_execution_candidate"
	return u
}

func TestFunctionOriginDecidesTheStatus(t *testing.T) {
	exposure := functionUse()
	exposure.Kind = analysis.ExposureKind
	noValue := commandUse()
	noValue.Dependencies = nil
	for _, tc := range []struct {
		name                    string
		use                     analysis.CandidateUse
		operation, origin, want string
	}{
		{"", commandUse(), "confirmed_vulnerability", "outside", "confirmed_vulnerability"},
		{"", commandUse(), "poor_practice", "outside", "poor_practice"},
		{"", commandUse(), "confirmed_vulnerability", "operator", "not_applicable"},
		{"", commandUse(), "confirmed_vulnerability", "project_code_only", "not_applicable"},
		{"", commandUse(), "needs_evidence", "operator", "not_applicable"},
		{"", commandUse(), "protected_for_claim", "operator", "not_applicable"},
		{"", commandUse(), "confirmed_vulnerability", "cannot_tell", "needs_evidence"},
		{"", commandUse(), "poor_practice", "cannot_tell", "needs_evidence"},
		{"", commandUse(), "confirmed_vulnerability", "", "needs_evidence"},
		{"", commandUse(), "protected_for_claim", "cannot_tell", "needs_evidence"},
		{"", commandUse(), "protected_for_claim", "outside", "needs_evidence"},
		// The harm of an exposure does not depend on who sets a value.
		{"exposure", exposure, "confirmed_vulnerability", "operator", "confirmed_vulnerability"},
		{"exposure", exposure, "needs_evidence", "project_code_only", "needs_evidence"},
		{"exposure", exposure, "protected_for_claim", "operator", "needs_evidence"},
		{"exposure", exposure, "not_applicable", "operator", "not_applicable"},
		// Without values the model judged values that it did not see.
		{"no value", noValue, "confirmed_vulnerability", "operator", "confirmed_vulnerability"},
		{"no value", noValue, "needs_evidence", "project_code_only", "needs_evidence"},
		{"no value", noValue, "protected_for_claim", "operator", "needs_evidence"},
	} {
		a := analysis.Assessment{FindingStatus: tc.operation, Reason: "The family's reason."}
		if tc.origin != "" {
			a.Resolutions = []analysis.Resolution{{Question: originQuestion, Answer: tc.origin}}
		}
		applyFunctionOrigin(tc.use, &a)
		if a.FindingStatus != tc.want {
			t.Errorf("%s %s with the origin %q: %s, want %s", tc.name, tc.operation, tc.origin, a.FindingStatus, tc.want)
		}
		if tc.want == "needs_evidence" && tc.operation != "needs_evidence" && len(a.BlockingGaps) == 0 {
			t.Errorf("%s %s with the origin %q names no limit", tc.name, tc.operation, tc.origin)
		}
		if !strings.HasSuffix(a.Reason, "The family's reason.") {
			t.Errorf("%s %s with the origin %q loses the family's reason: %q", tc.name, tc.operation, tc.origin, a.Reason)
		}
	}
	a := analysis.Assessment{FindingStatus: "confirmed_vulnerability", Resolutions: []analysis.Resolution{{Question: originQuestion, Answer: "operator"}}}
	other := functionUse()
	other.EntryFacts = &analysis.EntryPoint{Kind: "http", HTTP: &analysis.HTTPEntryMetadata{}}
	if applyFunctionOrigin(other, &a); a.FindingStatus != "confirmed_vulnerability" {
		t.Error("the answer changed a record of a route")
	}
	// A record that the family itself found not applicable keeps its reason and its gaps.
	gap := analysis.Gap{Kind: "dynamic_path", Detail: "x"}
	own := analysis.Assessment{FindingStatus: "not_applicable", Reason: "The insert has no selector.", BlockingGaps: []analysis.Gap{gap},
		Resolutions: []analysis.Resolution{{Question: originQuestion, Answer: "operator"}}}
	if applyFunctionOrigin(commandUse(), &own); own.FindingStatus != "not_applicable" || own.Reason != "The insert has no selector." || len(own.BlockingGaps) != 1 {
		t.Errorf("the family's own result changed: %+v", own)
	}
}

// An answer that the model itself holds unlikely counts as "cannot tell", and so does a
// closing answer when the model gives outside more than its ceiling.
func TestFunctionOriginNeedsAProbableAnswer(t *testing.T) {
	for _, tc := range []struct {
		probability, outside float64
		want                 string
	}{{.9, .05, "operator"}, {.5, .25, "operator"}, {.4, .2, "cannot_tell"}, {.5, .5, "cannot_tell"}, {.6, .3, "cannot_tell"}} {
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
				probabilities := map[string]float64{}
				if name == originQuestion {
					choice = "operator"
					rest := (1 - p - tc.outside) / 2
					probabilities = map[string]float64{"operator": p, "outside": tc.outside, "project_code_only": rest, "cannot_tell": rest}
				} else {
					rest := (1 - p) / float64(len(q.Criteria)-1)
					for value := range q.Criteria {
						probabilities[value] = rest
					}
					probabilities[choice] = p
				}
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
			if got.Status != "completed" || len(found) != 1 || found[0].Answer != tc.want || found[0].Verified || found[0].Blocker == nil ||
				found[0].OutsideProbability == nil || math.Abs(*found[0].OutsideProbability-tc.outside) > 1e-9 || (tc.want == "cannot_tell") != (found[0].Rejection != "") {
				t.Errorf("%s at %.2f and outside %.2f: status %s %s, resolutions %+v", name, tc.probability, tc.outside, got.Status, got.Reason, found)
			}
		}
	}
}

// The model sees 8 calls. When there are more, it cannot know that only the project or the
// operator sets the values: a call that it did not see can pass a request value.
func TestFunctionOriginWithCallsThatWereLeftOut(t *testing.T) {
	use := functionUse()
	use.Kind = "command_execution_candidate"
	calls := make([]analysis.Evidence, 9)
	for i := range calls {
		calls[i] = analysis.Evidence{Text: "resize('a')", Span: analysis.Span{File: "app.js", StartLine: i + 1}}
	}
	e := analysis.NewFunctionEntry("entry:1", "app", "resize", use.EntryFacts.Location, nil, calls)
	use.EntryFacts = &e
	c, err := New("gemini", "", "key")
	if err != nil {
		t.Fatal(err)
	}
	if facts := originFacts(use, &e); facts["calls_left_out"] != 1 || len(facts["project_calls"].([]map[string]string)) != 8 {
		t.Errorf("facts %v", facts)
	}
	for answer, want := range map[string]string{"project_code_only": "cannot_tell", "operator": "cannot_tell", "outside": "outside"} {
		if r := c.originResolution(use, nil, map[string]string{originQuestion: answer}, "m"); len(r) != 1 || r[0].Answer != want {
			t.Errorf("%s: %+v, want %s", answer, r, want)
		}
	}
}

// Long lines around a function never use up the space of the evidence.
func TestFunctionOriginFactsAreSmall(t *testing.T) {
	use := functionUse()
	long := analysis.Evidence{Text: strings.Repeat("x", 5000), Span: use.Sink.Span}
	lines := slices.Repeat([]analysis.Evidence{long}, 8)
	e := analysis.NewFunctionEntry("entry:1", "app", "resize", long, lines, lines)
	if facts, _ := json.Marshal(originFacts(use, &e)); len(facts) > 12000 {
		t.Errorf("%d bytes", len(facts))
	}
}

func TestOneValueHasOneOrigin(t *testing.T) {
	record := func(id, value string, line int, answer string) analysis.CandidateUse {
		u := commandUse()
		u.ID = id
		u.Dependencies = []analysis.Dependency{{Source: analysis.Evidence{Text: value, Span: analysis.Span{File: "worker.js", StartLine: line}}}}
		u.Assessment = analysis.Assessment{Status: "completed", FindingStatus: "confirmed_vulnerability", Reason: "The command is built from the value.",
			BlockingGaps: []analysis.Gap{{Kind: "dynamic_path", Detail: "x"}}, Resolutions: []analysis.Resolution{{Question: originQuestion, Answer: answer}}}
		applyFunctionOrigin(u, &u.Assessment)
		return u
	}
	uses := []analysis.CandidateUse{record("a", "name", 3, "operator"), record("b", "name", 3, "outside"), record("c", "verbose", 4, "operator")}
	reopenFunctionRecords(uses)
	for i, want := range []string{"needs_evidence", "confirmed_vulnerability", "not_applicable"} {
		if got := uses[i].Assessment.FindingStatus; got != want {
			t.Errorf("record %s: %s, want %s", uses[i].ID, got, want)
		}
	}
	if a := uses[0].Assessment; !strings.HasSuffix(a.Reason, "The command is built from the value.") || strings.Contains(a.Reason, analysis.NotFromOutside) ||
		!slices.Contains(a.BlockingGaps, analysis.Gap{Kind: "dynamic_path", Detail: "x"}) {
		t.Errorf("the reopened record lost the family's reason or gaps: %+v", a)
	}
}

// Every family below a function: one record for each kind and contract of the fixtures,
// with many combinations of the family's answers. The status table of the specification
// "Functions that are called from outside the project" holds for all.
func TestFunctionOriginInEveryFamily(t *testing.T) {
	c, err := New("gemini", "", "key")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	random := rand.New(rand.NewSource(1))
	for _, root := range []string{"../langjs/testdata/javascript", "../langjs/testdata/typescript", "../langpy/testdata", "../langphp/testdata"} {
		dirs, err := os.ReadDir(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, dir := range dirs {
			r, err := pipeline.Analyze(filepath.Join(root, dir.Name()), "")
			if err != nil {
				continue // a fixture of one file
			}
			attachUnreadHelpers(context.Background(), r, ScheduleOptions{})
			for _, use := range r.Uses {
				key := use.Kind
				if use.APIModel != nil {
					key += " " + use.APIModel.ID
				}
				if seen[key] || !AssessableUse(use) || use.EntryFacts == nil || use.EntryFacts.Location.Text == "" {
					continue
				}
				e := analysis.NewFunctionEntry("f:1", "app", "job", use.EntryFacts.Location, nil, nil)
				use.EntryFacts, use.EntryKind, use.InputFacts = &e, e.Kind, nil
				use.Gaps = append(slices.Clone(use.Gaps), e.Gaps...)
				if use.Components, err = analysispacks.Select(use); err != nil {
					t.Errorf("%s: no components below a function: %v", key, err)
					continue
				}
				seen[key] = true
				payload, err := c.payload(use)
				if err != nil {
					t.Errorf("%s: %v", key, err)
					continue
				}
				asked := false
				choices := map[string][]map[string]string{}
				for _, q := range requestQuestions(use, payload) {
					if asked = asked || q.name == originQuestion; !strings.HasPrefix(q.name, resolvePrefix) {
						choices[q.name] = questionChoices(q)
					}
				}
				if !asked {
					t.Errorf("%s: the request lacks the question about the function", key)
				}
				for range 150 {
					answers, details := map[string]string{}, map[string]analysis.AnswerDetail{}
					for name, list := range choices {
						answers[name] = list[random.Intn(len(list))]["value"]
						details[name] = analysis.AnswerDetail{Choice: answers[name], Probabilities: []analysis.ChoiceProbability{{Value: answers[name], Probability: .99}}}
					}
					completed := func() analysis.Assessment {
						a := analysis.Assessment{Status: "completed", Answers: maps.Clone(answers), AnswerDetails: details, QuestionVersion: protocolVersion(use), Provider: "gemini", Model: "m"}
						if namedOperation(use) {
							// A call known by its name is the operation; named_operation_test.go
							// tests the other answers.
							a.Resolutions = []analysis.Resolution{{Question: namedQuestion, Answer: analysispacks.NamedOperationChoices(use.APIModel.ID)[0]["value"]}}
						}
						if len(unreadHelpers(use)) > 0 {
							// unread_helper_test.go tests the other answers.
							a.Resolutions = append(a.Resolutions, analysis.Resolution{Question: unreadQuestion, Answer: analysispacks.CallsLeaveValue})
						}
						if destinationStart(use) {
							// destination_start_test.go tests the other answers.
							a.Resolutions = append(a.Resolutions, analysis.Resolution{Question: startQuestion, Answer: analysispacks.SenderChoosesStart})
						}
						return a
					}
					family := completed()
					applyHandlerPolicy(use, &family)
					for _, origin := range []string{"outside", "operator", "project_code_only", "cannot_tell", ""} {
						a := completed()
						if origin != "" {
							a.Resolutions = append(a.Resolutions, analysis.Resolution{Question: originQuestion, Answer: origin})
						}
						applyPolicy(use, &a)
						want := family.FindingStatus
						closing := origin == "operator" || origin == "project_code_only"
						switch {
						case closing && analysispacks.HarmNeedsOutsideValues(use.Kind) && len(originValues(use)) > 0:
							want = "not_applicable"
						case want == "protected_for_claim", !closing && origin != "outside" && want != "not_applicable" && want != "needs_review":
							want = "needs_evidence"
						}
						if a.FindingStatus != want {
							t.Errorf("%s: the family says %s and the origin is %q: %s, want %s (answers %v)", key, family.FindingStatus, origin, a.FindingStatus, want, answers)
						}
					}
				}
			}
		}
	}
	t.Logf("%d kinds and contracts", len(seen))
	if len(seen) < 25 {
		t.Errorf("only %d kinds and contracts were tested: %v", len(seen), slices.Sorted(maps.Keys(seen)))
	}
}
