package judge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

// These tests record what the scheduler sends for the programs in
// invocation_evidence_test.go. Nothing leaves the process: requestRecorder keeps
// each request and refuses it.

// invSend is one captured request with the record that caused it.
type invSend struct {
	use      analysis.CandidateUse
	question invQuestion
}

// invObservation is one offline run. uses are copied before scheduling.
type invObservation struct {
	uses     []analysis.CandidateUse
	previews map[string][]byte
	sql      []invSend // in the order sent
	other    []string  // requests of other record kinds
	skipped  map[string]string
	groups   map[string]bool // equivalence signatures of the SQL records
}

func observeInvocations(t *testing.T, root string) invObservation {
	t.Helper()
	report, err := pipeline.Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	client, err := New("gemini", "gemini-decision-1", "test-key")
	if err != nil {
		t.Fatal(err)
	}
	provider := &requestRecorder{}
	client.UseEndpoint("http://provider.invalid", &http.Client{Transport: provider})
	o := invObservation{uses: slices.Clone(report.Uses), previews: map[string][]byte{}, skipped: map[string]string{}, groups: map[string]bool{}}
	for _, u := range o.uses {
		if !AssessableUse(u) {
			continue
		}
		preview, err := client.Preview(u)
		if err != nil || len(preview.Groups) > 0 {
			t.Fatalf("preview of %s: %d groups, %v", u.Kind, len(preview.Groups), err)
		}
		o.previews[u.ID] = preview.Request
		if u.Kind == writtenKinds["sql"] {
			signature, err := client.EquivalenceSignature(u)
			if err != nil {
				t.Fatal(err)
			}
			o.groups[signature] = true
		}
	}
	if len(provider.sent) != 0 {
		t.Fatal("a preview sent a request")
	}
	const limit = 50
	traces := map[string][]byte{}
	client.AssessScheduled(context.Background(), report, ScheduleOptions{Limit: limit, Concurrency: 1, SaveTrace: func(id string, trace DecisionTrace) error {
		if trace.HTTPStatus != 0 {
			traces[id] = trace.Request
		}
		return nil
	}})
	if len(o.uses) >= limit || !sameModuleRequests(traces, provider.sent) {
		t.Fatalf("%d records, %d traces and %d requests do not reconcile", len(o.uses), len(traces), len(provider.sent))
	}
	byID := map[string]analysis.CandidateUse{}
	for i, u := range o.uses {
		byID[u.ID] = u
		body, sent := traces[u.ID]
		if !sent {
			if o.skipped[u.ID] = report.Uses[i].Assessment.Reason; o.skipped[u.ID] == "" {
				t.Errorf("%s at %s:%d was not sent, with no reason", u.Kind, u.Sink.Span.File, u.Sink.Span.StartLine)
			}
		} else if !bytes.Equal(body, o.previews[u.ID]) {
			t.Errorf("preview and request differ for %s", u.ID)
		}
	}
	for _, body := range provider.sent {
		// Equal bodies belong to their records in record order.
		id := ""
		for _, u := range o.uses {
			if b, waiting := traces[u.ID]; waiting && bytes.Equal(b, body) {
				id = u.ID
				break
			}
		}
		delete(traces, id)
		if byID[id].Kind != writtenKinds["sql"] {
			o.other = append(o.other, byID[id].Kind)
			continue
		}
		q, err := decodeInvocationQuestion(body)
		if err != nil {
			t.Fatal(err)
		}
		o.sql = append(o.sql, invSend{byID[id], q})
	}
	return o
}

// observeTwice scans one directory two times and requires the same result.
func observeTwice(t *testing.T, p *invProgram) invObservation {
	t.Helper()
	root := t.TempDir()
	for file, src := range p.files {
		if err := os.WriteFile(filepath.Join(root, file), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	first, second := observeInvocations(t, root), observeInvocations(t, root)
	if !reflect.DeepEqual(first, second) {
		t.Errorf("%s: two runs differ", p.name)
	}
	dumpQuestions(t, p.name, first.sql)
	return first
}

func invSpan(s analysis.Span) invRange { return invRange{s.File, s.StartByte, s.EndByte} }

// recordedCalls lists the invocations whose call expression a record holds.
func recordedCalls(p *invProgram, u analysis.CandidateUse) []int {
	var out []int
	for i, c := range p.calls {
		if slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool {
			return (e.Kind == "helper_call" || e.Kind == "call_binding") && invSpan(e.Span) == c.call
		}) {
			out = append(out, i)
		}
	}
	return out
}

// recordedInputs lists the invocations whose input a record depends on.
func recordedInputs(p *invProgram, u analysis.CandidateUse) []int {
	var out []int
	for i, c := range p.calls {
		if slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool { return c.read.holds(invSpan(d.Source.Span)) }) {
			out = append(out, i)
		}
	}
	return out
}

// firstLoss names the first stage, or the interval of stages, where the pair is
// not as the source has it, and the observation that shows it.
func firstLoss(p *invProgram, o invObservation, call, op int) string {
	c := p.calls[call]
	seen, wrong := "", ""
	for _, u := range o.uses {
		if !slices.Contains(recordedCalls(p, u), call) {
			continue
		}
		seen = p.at(c.call)
		if u.Kind != writtenKinds["sql"] || invSpan(u.Sink.Span) != p.ops[op] {
			continue
		}
		for _, i := range recordedInputs(p, u) {
			if i != call {
				wrong = fmt.Sprintf("; that record depends on %s at %s", p.calls[i].input, p.at(p.calls[i].read))
			}
		}
	}
	for _, u := range o.uses {
		if u.Kind != writtenKinds["sql"] || invSpan(u.Sink.Span) != p.ops[op] || !slices.Contains(recordedInputs(p, u), call) {
			continue
		}
		q, err := decodeInvocationQuestion(o.previews[u.ID])
		if err != nil {
			return "assembly: " + err.Error()
		}
		if v := identifyInvocation(p, q); v.status != "identified" || v.call != call || v.op != op || len(v.omitted) > 0 {
			return fmt.Sprintf("assembly: the record holds the input at %s, the preview is %s", p.at(c.read), strings.TrimSpace(v.status+" "+strings.Join(v.omitted, ", ")))
		}
		if reason, skipped := o.skipped[u.ID]; skipped {
			return "scheduling: " + reason
		}
		return "none: the request was sent"
	}
	if seen != "" {
		return fmt.Sprintf("binding to recorded use: a record holds the call at %s, no SQL record has its input%s", seen, wrong)
	}
	return "discovery to recorded use: no record holds the call or its input"
}

// discrepancies compares the requests of one run with the source.
func discrepancies(t *testing.T, p *invProgram, o invObservation) []string {
	t.Helper()
	var questions []invQuestion
	size := []string{}
	for _, s := range o.sql {
		questions = append(questions, s.question)
		size = append(size, fmt.Sprint(len(s.question.body)))
	}
	a := reconcileInvocations(p, questions)
	var out []string
	asked := map[[2]int][]int{}
	bodies := map[string]int{}
	recordMismatch := 0
	for i, v := range a.verdicts {
		n := i + 1
		if v.status != "identified" {
			out = append(out, fmt.Sprintf("request %d is %s: %s", n, v.status, v.detail))
		} else {
			pair := [2]int{v.call, v.op}
			if first := asked[pair]; len(first) > 0 {
				out = append(out, fmt.Sprintf("request %d is a duplicate of request %d: %s", n, first[0], p.pair(v.call, v.op)))
			}
			asked[pair] = append(asked[pair], n)
			if !p.calls[v.call].reach[v.op] {
				out = append(out, fmt.Sprintf("request %d is extra: %s is not reachable [discovery to recorded use: a record already joins them]", n, p.pair(v.call, v.op)))
			}
			if calls := recordedCalls(p, o.sql[i].use); len(calls) == 1 && calls[0] != v.call {
				recordMismatch++
				out = append(out, fmt.Sprintf("request %d is misattributed: its record is for the call at %s, its question names %s", n, p.at(p.calls[calls[0]].call), p.calls[v.call].input))
			}
		}
		if first, same := bodies[questions[i].body]; same && v.status != "identified" {
			out = append(out, fmt.Sprintf("request %d repeats request %d", n, first))
		} else if !same {
			bodies[questions[i].body] = n
		}
		for _, what := range v.omitted {
			out = append(out, fmt.Sprintf("request %d omits %s", n, what))
		}
		if shown := unusedShown(p, questions[i]); shown > 0 {
			out = append(out, fmt.Sprintf("request %d holds %d unused functions", n, shown))
		}
	}
	for _, pair := range a.missing {
		out = append(out, fmt.Sprintf("missing %s [%s]", p.pair(pair[0], pair[1]), firstLoss(p, o, pair[0], pair[1])))
	}
	for _, kind := range o.other {
		out = append(out, "request of another kind: "+kind)
	}
	t.Logf("RESULT %s: sends %d (%d if each answer completes), bytes [%s], matched %d, missing %d, ambiguous %d, misattributed %d, incomplete %d, duplicate %d, extra %d",
		p.name, len(o.sql), len(o.groups), strings.Join(size, " "), a.matched, len(a.missing), a.ambiguous, a.misattributed+recordMismatch, a.incomplete, a.duplicate, a.extra)
	for i, c := range p.calls {
		for op := range p.ops {
			state := "matched"
			if slices.Contains(a.missing, [2]int{i, op}) {
				state = "missing"
			}
			if !c.reach[op] {
				state = fmt.Sprintf("absent, asked %d times", len(asked[[2]int{i, op}]))
			} else if len(asked[[2]int{i, op}]) > 0 {
				state = fmt.Sprintf("asked by request %v", asked[[2]int{i, op}])
			}
			t.Logf("  %s: %s", p.pair(i, op), state)
		}
	}
	for id, reason := range o.skipped {
		i := slices.IndexFunc(o.uses, func(u analysis.CandidateUse) bool { return u.ID == id })
		t.Logf("  not sent: %s at %s:%d: %s", o.uses[i].Kind, o.uses[i].Sink.Span.File, o.uses[i].Sink.Span.StartLine, reason)
	}
	return out
}

// checkDiscrepancies fails on every discrepancy in strict mode. Otherwise the
// discrepancies must be exactly the known ones.
func checkDiscrepancies(t *testing.T, name string, got, known []string) {
	t.Helper()
	for _, d := range got {
		if os.Getenv("ZAZZLES_INVOCATION_STRICT") == "1" || !slices.Contains(known, d) {
			t.Errorf("%s: %s", name, d)
		}
	}
	for _, d := range known {
		if !slices.Contains(got, d) {
			t.Errorf("%s: no longer observed; check the source and delete this known discrepancy: %s", name, d)
		}
	}
}

// knownInvocationDiscrepancies is what the scanner does today. It is not the
// expected behavior: that is in the programs. Delete an entry when it is repaired.
var knownInvocationDiscrepancies = withTypeScript(map[string][]string{
	"A1b-py": {
		"request 1 is ambiguous: the question fits name and shelf",
		"missing name -> store.py:5 [assembly: the record holds the input at app.py:7, the preview is ambiguous]",
		"missing shelf -> store.py:5 [binding to recorded use: a record holds the call at app.py:8, no SQL record has its input]",
	},
	"A1b-reversed-py": {
		"request 1 is ambiguous: the question fits name and shelf",
		"missing shelf -> store.py:5 [assembly: the record holds the input at app.py:7, the preview is ambiguous]",
		"missing name -> store.py:5 [binding to recorded use: a record holds the call at app.py:8, no SQL record has its input]",
	},
	"A1b-variant-py": {
		"request 1 is ambiguous: the question fits rack and title",
		"missing rack -> store.py:4 [assembly: the record holds the input at app.py:6, the preview is ambiguous]",
		"missing title -> store.py:4 [binding to recorded use: a record holds the call at app.py:9, no SQL record has its input]",
	},
	"A1b-js": {
		"request 1 is misattributed: its record is for the call at app.js:6, its question names shelf",
		"request 2 is a duplicate of request 1: shelf -> store.js:4",
		"missing name -> store.js:4 [binding to recorded use: a record holds the call at app.js:6, no SQL record has its input; that record depends on shelf at app.js:7]",
	},
	"A1b-reversed-js": {
		"request 1 is misattributed: its record is for the call at app.js:6, its question names name",
		"request 2 is a duplicate of request 1: name -> store.js:4",
		"missing shelf -> store.js:4 [binding to recorded use: a record holds the call at app.js:6, no SQL record has its input; that record depends on name at app.js:7]",
	},
	"A1b-variant-js": {
		"request 1 is misattributed: its record is for the call at app.js:6, its question names title",
		"request 2 is a duplicate of request 1: title -> store.js:4",
		"missing rack -> store.js:4 [binding to recorded use: a record holds the call at app.js:6, no SQL record has its input; that record depends on title at app.js:7]",
	},
	"B2a-js": {
		"request 4 is extra: section -> store.js:6 is not reachable [discovery to recorded use: a record already joins them]",
	},
})

// withTypeScript adds the TypeScript entries. Today they equal the JavaScript
// ones apart from the file names; split them when only one language is repaired.
func withTypeScript(known map[string][]string) map[string][]string {
	for name, list := range known {
		if base, ok := strings.CutSuffix(name, "-js"); ok {
			var ts []string
			for _, d := range list {
				ts = append(ts, strings.ReplaceAll(d, ".js", ".ts"))
			}
			known[base+"-ts"] = ts
		}
	}
	return known
}

func TestInvocationRequests(t *testing.T) {
	programs := invocationPrograms(t)
	for _, p := range programs {
		t.Run(p.name, func(t *testing.T) {
			checkDiscrepancies(t, p.name, discrepancies(t, p, observeTwice(t, p)), knownInvocationDiscrepancies[p.name])
		})
	}
	for name := range knownInvocationDiscrepancies {
		if !slices.ContainsFunc(programs, func(p *invProgram) bool { return p.name == name }) {
			t.Errorf("known discrepancies for an unknown program %s", name)
		}
	}
}

// invUnused is one unused function per language. It has no side effect and names
// nothing of the fixture.
var invUnused = map[string]string{
	"py": "\ndef unused_label_%03d(text):\n    trimmed = text.strip()\n    return trimmed.title()\n",
	"js": "\nfunction unused_label_%03d(text) {\n  const trimmed = text.trim()\n  return trimmed.toUpperCase()\n}\n",
	"ts": "\nfunction unused_label_%03d(text: string): string {\n  const trimmed = text.trim()\n  return trimmed.toUpperCase()\n}\n",
}

// padStore appends unused functions to the helper file until it first reaches size.
func padStore(t *testing.T, p *invProgram, size int) *invProgram {
	t.Helper()
	app, store := p.calls[0].call.file, p.helper.file
	src := p.files[store]
	var unused []string
	for len(src) < size {
		src += fmt.Sprintf(invUnused[p.lang], len(unused))
		unused = append(unused, fmt.Sprintf("unused_label_%03d", len(unused)))
	}
	padded, err := deriveProgram(fmt.Sprintf("%s-%d", p.name, size), p.lang, map[string]string{app: p.files[app], store: src}, len(p.ops), invTwoHandlers)
	if err != nil {
		t.Fatal(err)
	}
	padded.unused = unused
	if padded.helper != p.helper || padded.receiver != p.receiver || padded.driver != p.driver || !slices.Equal(padded.ops, p.ops) {
		t.Fatalf("%s: the original positions moved", padded.name)
	}
	return padded
}

// unusedShown counts the added functions that the question supplies.
func unusedShown(p *invProgram, q invQuestion) int {
	n := 0
	for _, name := range p.unused {
		if slices.ContainsFunc(q.source, func(e invExcerpt) bool { return strings.Contains(e.Text, name+"(") }) {
			n++
		}
	}
	return n
}

// knownFocusDiscrepancies is what the scanner does today: up to 16,000 bytes the
// whole helper file is sent, above that a window of lines.
var knownFocusDiscrepancies = map[string][]string{
	"A1a-py-14500": {"request 1 holds 173 unused functions", "request 2 holds 173 unused functions"},
	"A1a-py-17500": {"request 1 holds 15 unused functions", "request 2 holds 15 unused functions"},
	"A1a-js-14500": {"request 1 holds 146 unused functions", "request 2 holds 146 unused functions"},
	"A1a-js-17500": {"request 1 holds 12 unused functions", "request 2 holds 12 unused functions"},
	"A1a-ts-14500": {"request 1 holds 126 unused functions", "request 2 holds 126 unused functions"},
	"A1a-ts-17500": {"request 1 holds 12 unused functions", "request 2 holds 12 unused functions"},
}

func TestInvocationRequestFocus(t *testing.T) {
	for _, control := range invocationPrograms(t) {
		if control.name != "A1a-"+control.lang {
			continue
		}
		small, large := padStore(t, control, 14500), padStore(t, control, 17500)
		store := control.helper.file
		if a, b := len(small.files[store]), len(large.files[store]); a < 14500 || a >= 16000 || b <= 16000 {
			t.Fatalf("%s: sizes %d and %d do not straddle 16000", control.name, a, b)
		}
		for _, p := range []*invProgram{control, small, large} {
			t.Run(p.name, func(t *testing.T) {
				o := observeTwice(t, p)
				got := discrepancies(t, p, o)
				for i, s := range o.sql {
					excerpt := 0
					for _, e := range s.question.source {
						excerpt += len(e.Text)
					}
					t.Logf("FOCUS %s: request %d, store file %d bytes, %d unused functions added, %d shown, excerpts %d bytes, request %d bytes",
						p.name, i+1, len(p.files[store]), len(p.unused), unusedShown(p, s.question), excerpt, len(s.question.body))
				}
				checkDiscrepancies(t, p.name, got, knownFocusDiscrepancies[p.name])
			})
		}
		t.Run(control.name+"-dropped-definition", func(t *testing.T) { testDroppedDefinition(t, large) })
	}
}

// testDroppedDefinition shows that fewer bytes are no success when a required
// definition goes with them.
func testDroppedDefinition(t *testing.T, p *invProgram) {
	full := idealQuestions(t, p)
	if a := reconcileInvocations(p, full); !a.clean() {
		t.Fatalf("the focused questions are rejected: %+v", a)
	}
	source := slices.DeleteFunc(slices.Clone(full[0].source), func(e invExcerpt) bool { return e.Text == p.text(p.receiver) })
	smaller := full[0].changed(t, "source", source)
	a := reconcileInvocations(p, []invQuestion{smaller, full[1]})
	if len(smaller.body) >= len(full[0].body) || a.incomplete != 1 || a.matched != 1 || !slices.Equal(a.verdicts[0].omitted, []string{"receiver"}) {
		t.Errorf("a smaller request without the receiver was accepted: %+v", a)
	}
}

// dumpQuestions writes each decoded question and its source for a person to read.
func dumpQuestions(t *testing.T, program string, sends []invSend) {
	t.Helper()
	dir := os.Getenv("ZAZZLES_INVOCATION_DUMP")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for i, s := range sends {
		var b strings.Builder
		var envelope map[string]any
		if err := json.Unmarshal([]byte(s.question.body), &envelope); err != nil {
			t.Fatal(err)
		}
		fields := map[string]any{"questions": envelope["questions"]}
		for key, value := range s.question.fields {
			if key != "source" {
				fields[key] = value
			}
		}
		encoder := json.NewEncoder(&b)
		encoder.SetEscapeHTML(false)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(fields); err != nil {
			t.Fatal(err)
		}
		for _, e := range s.question.source {
			fmt.Fprintf(&b, "\n--- source %s from line %d\n%s\n", e.File, e.StartLine, e.Text)
		}
		name := filepath.Join(dir, fmt.Sprintf("%s-request-%02d.txt", program, i+1))
		if err := os.WriteFile(name, []byte(b.String()), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
