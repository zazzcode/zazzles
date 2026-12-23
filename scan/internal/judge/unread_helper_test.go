package judge

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

// helperFiles has a file of every supported language and of the planned ones. The rule
// reads the kind of the gap only, so all of them behave the same.
var helperFiles = []string{"a.js", "a.ts", "a.py", "a.php", "A.java", "a.go"}

// callAnswers are the answers to the question about the calls, and none.
var callAnswers = []string{analysispacks.CallsLeaveValue, analysispacks.CallsStillUnsafe, analysispacks.CallsMakeSafe, analysispacks.CallsUnknown, ""}

func withHelper(use analysis.CandidateUse, file, kind string, code bool) analysis.CandidateUse {
	g := analysis.Gap{Kind: unreadHelperGap, Detail: "a call was not followed", At: analysis.Span{File: file, StartLine: 900, EndLine: 900, StartByte: 90000, EndByte: 90010}}
	c := *use.Completeness
	c.Blockers = append(slices.Clone(c.Blockers), g)
	use.Context = append(slices.Clone(use.Context), analysis.Evidence{Kind: kind, Span: g.At})
	if code {
		use.Context = append(use.Context, analysis.Evidence{Kind: unreadHelperDefinition, Span: g.At})
	}
	use.Completeness, use.Gaps = &c, append(slices.Clone(use.Gaps), g)
	return use
}

// TestUnreadHelperInEveryFamily adds an unread helper to a record of every kind and contract
// of the fixtures. The record is sent when it was sent before. Confirmed stays when the calls
// leave the value alone, or when their code is shown and lets an unsafe value through, and is
// Review for every other answer about them and for none. Protected becomes Review, and every
// other status stays.
func TestUnreadHelperInEveryFamily(t *testing.T) {
	c, err := New("gemini", "", "key")
	if err != nil {
		t.Fatal(err)
	}
	random := rand.New(rand.NewSource(1))
	seen, statuses := map[string]bool{}, map[string]map[string]int{}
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
			for _, use := range r.Uses {
				family := familyOf(use)
				key := family
				if use.APIModel != nil {
					key += " " + use.APIModel.ID
				}
				if seen[key] || use.Completeness == nil || sqlTextOperation(use) || !slices.Contains([]string{"sql", "nosql", "xss", "path", "command", "ssrf", "code", "redirect"}, family) {
					continue
				}
				if _, held := resolutionGate(use); held || len(use.Completeness.Blockers) > 0 {
					continue
				}
				payload, err := c.payload(use)
				if err != nil {
					continue
				}
				seen[key] = true
				questions := requestQuestions(use, payload)
				for i := range 240 {
					code := random.Intn(2) == 0
					kind := []string{unreadHelperCall, unreadHelperStatement}[random.Intn(2)]
					helped := withHelper(use, helperFiles[i%len(helperFiles)], kind, code)
					if _, held := resolutionGate(helped); held {
						t.Fatalf("%s: a record with an unread helper is held back", key)
					}
					answers := map[string]string{}
					for _, q := range questions {
						if !strings.HasPrefix(q.name, resolvePrefix) {
							answers[q.name] = questionChoices(q)[random.Intn(len(questionChoices(q)))]["value"]
						}
					}
					calls := callAnswers[random.Intn(len(callAnswers))]
					judged := func(u analysis.CandidateUse, calls string) analysis.Assessment {
						a := analysis.Assessment{Status: "completed", Answers: maps.Clone(answers), QuestionVersion: protocolVersion(use), Provider: "gemini", Model: "m"}
						if namedOperation(use) {
							a.Resolutions = append(a.Resolutions, analysis.Resolution{Question: namedQuestion, Answer: analysispacks.NamedOperationChoices(use.APIModel.ID)[0]["value"]})
						}
						if destinationStart(use) {
							a.Resolutions = append(a.Resolutions, analysis.Resolution{Question: startQuestion, Answer: analysispacks.SenderChoosesStart})
						}
						if calls != "" {
							a.Resolutions = append(a.Resolutions, analysis.Resolution{Question: unreadQuestion, Answer: calls})
						}
						applyPolicy(u, &a)
						return a
					}
					before, after := judged(use, ""), judged(helped, calls)
					want := before.FindingStatus
					stands := calls == analysispacks.CallsLeaveValue || calls == analysispacks.CallsStillUnsafe && code
					if want == "protected_for_claim" || want == "confirmed_vulnerability" && !stands {
						want = "needs_evidence"
					}
					// A record that is in Review for another reason too can name the call as well.
					named := hasGapKind(after.BlockingGaps, unreadUnresolved)
					if stands && named || before.FindingStatus == "confirmed_vulnerability" && !stands && !named {
						t.Errorf("%s: the gap that names the call, with answer %q: %v", key, calls, after.BlockingGaps)
					}
					if after.FindingStatus != want {
						t.Errorf("%s: %s without the helper, %s with it and the answer %q (answers %v)", key, before.FindingStatus, after.FindingStatus, calls, answers)
					}
					if statuses[family] == nil {
						statuses[family] = map[string]int{}
					}
					statuses[family][before.FindingStatus]++
				}
			}
		}
	}
	for _, family := range []string{"sql", "path", "command", "ssrf", "code", "redirect"} {
		if statuses[family]["confirmed_vulnerability"] == 0 {
			t.Errorf("%s: no answers gave Confirmed: %v", family, statuses[family])
		}
	}
	t.Logf("%d contracts: %v", len(seen), statuses)
}

// TestUnreadHelperBesideAnotherBlocker: the other blocker still holds the record back.
func TestUnreadHelperBesideAnotherBlocker(t *testing.T) {
	use := analysis.CandidateUse{Kind: "xss_candidate", Completeness: &analysis.Completeness{Blockers: []analysis.Gap{{Kind: "render_protection_unresolved"}}}}
	a, held := resolutionGate(withHelper(use, "A.java", unreadHelperCall, false))
	if !held || len(a.BlockingGaps) != 1 || a.BlockingGaps[0].Kind != "render_protection_unresolved" {
		t.Errorf("held %v, by %v", held, a.BlockingGaps)
	}
}

// TestAttachUnreadHelpers: a record gets the calls with exactly what the reader wrote in the
// table, whatever the language of the file is. Without a line in the table a call is named
// alone, also when it stands around the operation and when a file defines the same name.
func TestAttachUnreadHelpers(t *testing.T) {
	const source, helper = "check(run(x));\n", "check(v) {\n  stop();\n}\n"
	place := func(file, text, part string) analysis.Span {
		i := strings.Index(text, part)
		return analysis.Span{File: file, StartLine: 1, EndLine: 1, StartByte: i, EndByte: i + len(part)}
	}
	for _, file := range helperFiles {
		call, operation := place(file, source, "check(run(x))"), place(file, source, "run(x)")
		other := filepath.Join("lib", file)
		definition := &analysis.Evidence{Text: helper, ModelText: helper, Span: analysis.Span{File: other, StartLine: 1, EndLine: 3, EndByte: len(helper)}}
		for _, tt := range []struct {
			name  string
			table analysis.UnreadCalls
			kinds []string
			asked bool
		}{
			{"nothing known", nil, []string{unreadHelperCall}, true},
			{"result not used", analysis.UnreadCalls{call: {ResultUnused: true}}, []string{unreadHelperStatement}, true},
			{"definition", analysis.UnreadCalls{call: {Definition: definition}}, []string{unreadHelperCall, unreadHelperDefinition}, true},
			{"gets another operation", analysis.UnreadCalls{call: {Receives: []analysis.Span{call}}}, []string{unreadHelperCall}, true},
			{"gets the operation", analysis.UnreadCalls{call: {ResultUnused: true, Receives: []analysis.Span{operation}, Definition: definition}}, []string{unreadHelperAround}, false},
		} {
			t.Run(file+" "+tt.name, func(t *testing.T) {
				r := &analysis.AnalysisReport{Root: writeFixture(t, map[string]string{file: source, other: helper}), UnreadCalls: tt.table}
				r.Files = []analysis.Evidence{{SHA256: digestOf(source), Span: analysis.Span{File: file}}, {SHA256: digestOf(helper), Span: analysis.Span{File: other}}}
				shared := make([]analysis.Evidence, 0, 8)
				use := analysis.CandidateUse{ID: "u", Kind: "command_execution_candidate", Sink: analysis.Evidence{Span: operation}, Context: shared, Completeness: &analysis.Completeness{Blockers: []analysis.Gap{{Kind: unreadHelperGap, At: call}}}}
				r.Uses = []analysis.CandidateUse{use, {ID: "other", Kind: "command_execution_candidate", Context: shared, Completeness: &analysis.Completeness{}}}
				for range 2 { // a second run adds nothing
					attachUnreadHelpers(context.Background(), r, ScheduleOptions{})
				}
				kinds := []string{}
				for _, e := range r.Uses[0].Context {
					kinds = append(kinds, e.Kind)
				}
				if !slices.Equal(kinds, tt.kinds) || r.Uses[0].Context[0].Text != "check(run(x))" || len(r.Uses[1].Context) != 0 {
					t.Fatalf("context %+v, other record %+v", r.Uses[0].Context, r.Uses[1].Context)
				}
				c, _ := New("gemini", "", "key")
				p, err := c.withUnreadQuestion([]byte(`{"input":"{\"use\":1}","questions":{}}`), r.Uses[0])
				if err != nil || strings.Contains(string(p), unreadQuestion) != tt.asked || strings.Contains(string(p), `\"source\"`) != slices.Contains(tt.kinds, unreadHelperDefinition) || strings.Contains(string(p), "not_used\\\"") != slices.Contains(tt.kinds, unreadHelperStatement) {
					t.Errorf("request %s %v", p, err)
				}
				if p, _ := c.withUnreadQuestion([]byte(`{}`), r.Uses[1]); string(p) != `{}` {
					t.Error("the request of another record changed")
				}
				// The code of the operation runs first, so the call holds nothing and lowers nothing.
				a := analysis.Assessment{FindingStatus: "confirmed_vulnerability"}
				if applyUnreadCalls(r.Uses[0], &a); (a.FindingStatus == "confirmed_vulnerability") == tt.asked {
					t.Errorf("no answer about the call gives %s", a.FindingStatus)
				}
			})
		}
	}
}

func digestOf(text string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(text))) }

func TestCalleeOf(t *testing.T) {
	for call, want := range map[string]string{
		"check(name)":                      "check",
		"(ROOMS / digest).mkdir(mode=(1))": "(ROOMS / digest).mkdir",
		"a.b(c)(d)":                        "a.b(c)",
		"$ledger->touch($x)":               "$ledger->touch",
		"check":                            "check",
	} {
		if got := calleeOf(call); got != want {
			t.Errorf("%s: %q, want %q", call, got, want)
		}
	}
}

// TestCallAroundTheOperation goes from the source to the outcome. A call that gets the result of
// the operation runs after it: it is not asked about and lowers nothing. A call that gets a
// function which holds the operation decides whether it runs: it is named, asked about, and
// takes a Confirmed away until the answer settles it. The readers of both languages have the
// same cases for the fact itself (TestUnreadCallPlace).
func TestCallAroundTheOperation(t *testing.T) {
	for body, asked := range map[string]bool{
		`check(req.query.url, () => { res.redirect(req.query.url); });`:              true,
		`check(req.query.url, function () { return res.redirect(req.query.url); });`: true,
		`check(req.query.url, res.redirect(req.query.url));`:                         false,
	} {
		t.Run(body, func(t *testing.T) {
			_, r := familyFixtureUse(t, map[string]string{"s.js": `const express=require('express');const {check}=require('v');const app=express();app.get('/go',(req,res)=>{ ` + body + ` });`}, "open_redirect_candidate")
			attachUnreadHelpers(context.Background(), r, ScheduleOptions{})
			use := redirectOf(r)
			if len(unreadHelpers(use)) != 1 {
				t.Fatalf("unread helpers %+v", unreadHelpers(use))
			}
			if _, held := resolutionGate(use); held || len(callsBefore(use)) == 1 != asked || asksUnreadCalls(use) != asked {
				t.Errorf("held %v, asked about %v", held, callsBefore(use))
			}
			sent := judgedApart(use)
			if c := sent.Completeness; len(unreadHelpers(sent)) != 0 || !hasGapKind(c.Coverage, unreadHelperGap) {
				t.Errorf("the request still states it as a blocker: %+v", c)
			}
			if slices.ContainsFunc(sent.Context, func(e analysis.Evidence) bool { return e.Kind == unreadHelperAround }) {
				t.Error("the request shows the evidence that only the policy reads")
			}
			for calls, want := range map[string]string{"": "needs_evidence", analysispacks.CallsMakeSafe: "needs_evidence", analysispacks.CallsLeaveValue: "confirmed_vulnerability"} {
				if !asked {
					want = "confirmed_vulnerability"
				}
				a := analysis.Assessment{FindingStatus: "confirmed_vulnerability", Resolutions: []analysis.Resolution{{Question: unreadQuestion, Answer: calls}}}
				if applyUnreadCalls(use, &a); a.FindingStatus != want {
					t.Errorf("%q: %s, want %s (%s)", calls, a.FindingStatus, want, a.Reason)
				}
			}
		})
	}
}

func redirectOf(r *analysis.AnalysisReport) analysis.CandidateUse {
	return r.Uses[slices.IndexFunc(r.Uses, func(u analysis.CandidateUse) bool { return u.Kind == "open_redirect_candidate" })]
}

// TestStillUnsafeNeedsEveryDefinition: "the calls let unsafe values through" is read from code.
// When one of the named calls has no code in the request, it can be the one that stops them.
func TestStillUnsafeNeedsEveryDefinition(t *testing.T) {
	const notes = "class Ledger:\n    def note(self, value):\n        self.items.append(value)\n"
	judged := func(calls string, omitted bool) (string, int) {
		_, r := familyFixtureUse(t, map[string]string{"notes.py": notes, "a.py": "from flask import Flask, redirect, request\nfrom notes import Ledger\nfrom pkg import check\napp = Flask(__name__)\nledger = Ledger()\n@app.get('/go')\ndef go():\n    u = request.args['u']\n    " + calls + "\n    return redirect(u)\n"}, "open_redirect_candidate")
		attachUnreadHelpers(context.Background(), r, ScheduleOptions{})
		u := redirectOf(r)
		a := analysis.Assessment{Status: "completed", QuestionVersion: analysispacks.RedirectProtocol, Answers: map[string]string{"destination_control": "full_url", "destination_restriction": "none", "protection_coverage": "incomplete"},
			Resolutions: []analysis.Resolution{{Question: unreadQuestion, Answer: analysispacks.CallsStillUnsafe}}}
		for _, e := range u.Context {
			if omitted && e.Kind == unreadHelperDefinition {
				a.EvidenceOmissions = append(a.EvidenceOmissions, analysis.EvidenceOmission{Kind: e.Kind, Span: e.Span})
			}
		}
		applyPolicy(u, &a)
		return a.FindingStatus, len(callsBefore(u))
	}
	for _, tt := range []struct {
		calls   string
		omitted bool
		named   int
		want    string
	}{
		{"ledger.note(u)", false, 1, "confirmed_vulnerability"},
		{"ledger.note(u); ledger.note(u)", false, 2, "confirmed_vulnerability"},
		{"ledger.note(u)", true, 1, "needs_evidence"}, // the request had no room for the code
		{"check(u)", false, 1, "needs_evidence"},
		{"ledger.note(u); check(u)", false, 2, "needs_evidence"},
		{"check(u); ledger.note(u)", false, 2, "needs_evidence"},
	} {
		if got, named := judged(tt.calls, tt.omitted); got != tt.want || named != tt.named {
			t.Errorf("%s, omitted %v: %s with %d calls, want %s with %d", tt.calls, tt.omitted, got, named, tt.want, tt.named)
		}
	}
}

// TestUnreadCallsReplay goes from the source through a scan and a saved record to a replay. The
// table of the reader is not saved, so what the request and the policy need of it is in the
// evidence of the record. The questions about the calls and about the start of a redirect cite
// nothing, so each of them gives one resolution and no rejected citation.
func TestUnreadCallsReplay(t *testing.T) {
	js := func(body string) map[string]string {
		return map[string]string{"s.js": `const express=require('express');const {check,wrap}=require('v');const app=express();app.get('*',(req,res)=>{ ` + body + ` });`}
	}
	for _, tt := range []struct {
		question, answer string
		files            map[string]string
		calls, before    int
		shown            string
	}{
		{unreadQuestion, analysispacks.CallsLeaveValue, js("check(req.query.to); wrap(res.redirect('/'+req.query.to), req.query.to);"), 2, 1, "check(req.query.to)"},
		{unreadQuestion, analysispacks.CallsStillUnsafe, map[string]string{"notes.py": "class Ledger:\n    def note(self, value):\n        self.items.append(value)\n",
			"a.py": "from flask import Flask, redirect, request\nfrom notes import Ledger\napp = Flask(__name__)\n@app.get('/go')\ndef go():\n    u = request.args['u']\n    Ledger().note(u)\n    return redirect(u)\n"}, 1, 1, "self.items.append(value)"},
		{startQuestion, analysispacks.SenderChoosesStart, js("res.redirect(req.path);"), 0, 0, "res.redirect(req.path)"},
	} {
		t.Run(tt.question+" "+tt.answer, func(t *testing.T) {
			stub := fixedAnswerStub(t, map[string]string{"destination_control": "path_only", "destination_restriction": "none", "protection_coverage": "incomplete", tt.question: tt.answer, neededQuestion: citeNone})
			defer stub.Close()
			c, _ := New("openai", "fixture-model", "key")
			c.UseEndpoint(stub.URL, stub.Client())
			_, r := familyFixtureUse(t, tt.files, "open_redirect_candidate")
			attachUnreadHelpers(context.Background(), r, ScheduleOptions{})
			use := redirectOf(r)
			if len(unreadHelpers(use)) != tt.calls || len(callsBefore(use)) != tt.before {
				t.Fatalf("unread helpers %+v, before the operation %+v", unreadHelpers(use), callsBefore(use))
			}
			a, trace := c.AssessTrace(context.Background(), use)
			if a.FindingStatus != "confirmed_vulnerability" || len(a.Resolutions) != 1 || a.Resolutions[0].Question != tt.question || a.Resolutions[0].Rejection != "" {
				t.Errorf("%s (%s), resolutions %+v", a.FindingStatus, a.Reason, a.Resolutions)
			}
			if !strings.Contains(string(trace.Request), tt.shown) {
				t.Errorf("the request does not show %s", tt.shown)
			}
			if strings.Contains(string(trace.Request), unreadHelperAround) {
				t.Error("the request shows the evidence that only the policy reads")
			}
			data, err := json.Marshal(use)
			if err != nil {
				t.Fatal(err)
			}
			var saved analysis.CandidateUse
			if err := json.Unmarshal(data, &saved); err != nil {
				t.Fatal(err)
			}
			again := use // the facts of its entry are kept in memory only
			again.Context, again.Completeness, again.Gaps = saved.Context, saved.Completeness, saved.Gaps
			if replay := c.Replay(again, trace); replay.RequestDigest != a.RequestDigest || replay.FindingStatus != a.FindingStatus || !sameJSON(replay.Resolutions, a.Resolutions) {
				t.Errorf("replay %s (%s), %+v", replay.FindingStatus, replay.Reason, replay.Resolutions)
			}
		})
	}
}

// TestNamedHelperIsNotOffered: the choice of one missing item does not list a call whose code
// was already looked up, and still lists it when the request does not name it.
func TestNamedHelperIsNotOffered(t *testing.T) {
	g := analysis.Gap{Kind: unreadHelperGap, Detail: "a call was not followed: check", At: analysis.Span{File: "a.go", StartByte: 1, EndByte: 9}}
	u := analysis.CandidateUse{Completeness: &analysis.Completeness{Blockers: []analysis.Gap{g}}}
	if len(neededChoices(u)) != 2 {
		t.Fatalf("choices %v", neededChoices(u))
	}
	u.Context = []analysis.Evidence{{Kind: unreadHelperCall, Span: g.At}}
	if got := neededChoices(u); got != nil {
		t.Errorf("choices %v", got)
	}
}

// TestUnnamedUnreadHelper: the request names a limited number of calls. An answer about them
// does not keep a finding when one more call receives the value and was not named.
func TestUnnamedUnreadHelper(t *testing.T) {
	u, _ := familyFixtureUse(t, map[string]string{"server.js": `const express=require('express');const app=express();app.get('/go',(req,res)=>{res.redirect('/'+req.query.url)});`}, "open_redirect_candidate")
	judged := func(u analysis.CandidateUse, calls string) analysis.Assessment {
		a := analysis.Assessment{Status: "completed", QuestionVersion: analysispacks.RedirectProtocol, Answers: map[string]string{"destination_control": "path_only", "destination_restriction": "none", "protection_coverage": "incomplete"},
			Resolutions: []analysis.Resolution{{Question: unreadQuestion, Answer: calls}}}
		applyPolicy(u, &a)
		return a
	}
	named := withHelper(u, "server.js", unreadHelperCall, true)
	other := analysis.Gap{Kind: unreadHelperGap, Detail: "a call was not followed", At: analysis.Span{File: "server.js", StartLine: 901, EndLine: 901, StartByte: 91000, EndByte: 91010}}
	c := *named.Completeness
	c.Blockers = append(slices.Clone(c.Blockers), other)
	unnamed := named
	unnamed.Completeness, unnamed.Gaps = &c, append(slices.Clone(named.Gaps), other)
	for _, calls := range []string{analysispacks.CallsLeaveValue, analysispacks.CallsStillUnsafe} {
		if a := judged(named, calls); a.FindingStatus != "confirmed_vulnerability" {
			t.Fatalf("%s, every call named: %s (%s)", calls, a.FindingStatus, a.Reason)
		}
		if a := judged(unnamed, calls); a.FindingStatus != "needs_evidence" || !hasGapKind(a.BlockingGaps, unreadUnresolved) {
			t.Errorf("%s, one call not named: %s (%s)", calls, a.FindingStatus, a.Reason)
		}
	}
}

// TestUnreadCallsInAScan: what the readers of two languages know about their calls reaches the
// judge through a scan of one project, and each finding is judged with it.
func TestUnreadCallsInAScan(t *testing.T) {
	_, r := familyFixtureUse(t, map[string]string{
		"s.js":     `const express=require('express');const {check}=require('v');const app=express();app.get('/a',(req,res)=>{ check(req.query.u); res.redirect(req.query.u); });`,
		"notes.py": "class Ledger:\n    def note(self, value):\n        self.items.append(value)\n",
		"a.py":     "from flask import Flask, redirect, request\nfrom notes import Ledger\napp = Flask(__name__)\n@app.get('/go')\ndef go():\n    u = request.args['u']\n    Ledger().note(u)\n    return redirect(u)\n"}, "open_redirect_candidate")
	stub := fixedAnswerStub(t, map[string]string{"destination_control": "full_url", "destination_restriction": "none", "protection_coverage": "incomplete", unreadQuestion: analysispacks.CallsStillUnsafe, neededQuestion: citeNone})
	defer stub.Close()
	c, _ := New("openai", "fixture-model", "key")
	c.UseEndpoint(stub.URL, stub.Client())
	c.AssessScheduled(context.Background(), r, ScheduleOptions{Limit: 10, SkippedFamilies: []string{"xss"}})
	got := map[string]string{}
	for _, u := range r.Uses {
		if u.Kind == "open_redirect_candidate" {
			got[u.Sink.Span.File] = u.Assessment.FindingStatus
			if !slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return e.Kind == unreadHelperStatement }) {
				t.Errorf("%s: the result of the call is not known to be unused: %+v", u.Sink.Span.File, u.Context)
			}
		}
	}
	// The code of the call in the Python file is shown, the one of the package is not.
	if want := map[string]string{"a.py": "confirmed_vulnerability", "s.js": "needs_evidence"}; !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
