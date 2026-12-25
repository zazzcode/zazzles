package judge

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

func TestInvocationRequests(t *testing.T) {
	for _, p := range invocationCases(t) {
		t.Run(p.name, func(t *testing.T) {
			first := recordInvocations(t, p)
			second := recordInvocations(t, p)
			if !slices.Equal(first.facts, second.facts) || !slices.Equal(first.differences, second.differences) {
				t.Fatal("observations changed between runs")
			}
			checkInvocationDifferences(t, p, first.differences)
		})
	}
}

type invocationRun struct {
	facts, differences []string
}

func recordInvocations(t *testing.T, p invocationProgram) invocationRun {
	t.Helper()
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
	client, err := New("gemini", "gemini-decision-1", "test-key")
	if err != nil {
		t.Fatal(err)
	}
	recorder := &requestRecorder{}
	client.UseEndpoint("http://provider.invalid", &http.Client{Transport: recorder})
	opts := ScheduleOptions{Limit: 100, Concurrency: 1}
	uses := map[string]analysis.CandidateUse{}
	previews := map[string][]byte{}
	for _, use := range report.Uses {
		if _, ok := uses[use.ID]; ok || use.ID == "" {
			t.Fatalf("bad use ID %q", use.ID)
		}
		uses[use.ID] = use
		if _, fixed := sendGate(use, opts); fixed || !AssessableUse(use) {
			continue
		}
		preview, err := client.Preview(use)
		if err != nil || len(preview.Request) == 0 {
			t.Fatalf("preview %s: %v", use.Kind, err)
		}
		previews[use.ID] = preview.Request
	}
	if len(recorder.sent) != 0 {
		t.Fatal("preview sent a request")
	}
	traces := map[string][]byte{}
	opts.SaveTrace = func(id string, trace DecisionTrace) error {
		if _, ok := traces[id]; ok || !bytes.Equal(previews[id], trace.Request) || trace.HTTPStatus != http.StatusBadRequest {
			t.Errorf("duplicate or changed trace %s", id)
		}
		traces[id] = trace.Request
		return nil
	}
	account := NewAccounting(client, false, 0)
	client.AssessScheduled(WithAccounting(context.Background(), account), report, opts)
	return reconcileInvocations(t, p, uses, previews, traces, recorder.sent, account.Snapshot(report))
}

func invocationCaptures(t *testing.T, uses map[string]analysis.CandidateUse, previews, traces map[string][]byte, sent [][]byte, account analysis.Judgment) map[string][]byte {
	t.Helper()
	if !sameModuleRequests(traces, sent) || len(account.Attempts) != len(sent) || len(account.Uses) != len(uses) || len(previews) != len(sent) {
		t.Fatal("transport, trace or accounting mismatch")
	}
	// Consume one captured body per attempt, including identical sends.
	bodies := map[string][][]byte{}
	for _, body := range sent {
		key := fmt.Sprintf("%x", sha256.Sum256(body))
		bodies[key] = append(bodies[key], body)
	}
	captured := map[string][]byte{}
	for _, attempt := range account.Attempts {
		available := bodies[attempt.RequestSHA256]
		if attempt.UseID == nil || len(available) == 0 || !bytes.Equal(available[0], traces[*attempt.UseID]) || captured[*attempt.UseID] != nil {
			t.Fatal("unaccounted or repeated attempt")
		}
		captured[*attempt.UseID] = available[0]
		bodies[attempt.RequestSHA256] = available[1:]
	}
	return captured
}

func validationObservation(u analysis.CandidateUse, row analysis.JudgmentUse) string {
	return fmt.Sprintf("validation %s:%d byte %d %s %s", u.Sink.Span.File, u.Sink.Span.StartLine, u.Sink.Span.StartByte, row.Outcome, *row.Reason)
}

func reconcileInvocations(t *testing.T, p invocationProgram, uses map[string]analysis.CandidateUse, previews, traces map[string][]byte, sent [][]byte, account analysis.Judgment) invocationRun {
	t.Helper()
	captured := invocationCaptures(t, uses, previews, traces, sent, account)
	var run invocationRun
	var observations, validations []string
	observed := map[int]int{}
	matched := invocationMatches{}
	duplicate := map[string]bool{}
	for _, row := range account.Uses {
		u := uses[row.UseID]
		body := captured[row.UseID]
		if u.ID == "" || len(body) == 0 && (row.Reason == nil || previews[row.UseID] != nil) {
			t.Fatalf("missing capture or skip explanation for %s", u.Kind)
		}
		run.facts = append(run.facts, fmt.Sprintf("%s %s:%d %s %s %x", u.Kind, u.Sink.Span.File, u.Sink.Span.StartLine, row.Outcome, u.Assessment.Reason, sha256.Sum256(body)))
		if u.Kind != "sql_query_candidate" {
			t.Logf("other %s %s:%d %s %s", u.Kind, u.Sink.Span.File, u.Sink.Span.StartLine, row.Outcome, u.Assessment.Reason)
			if u.Kind != "input_validation_candidate" || len(body) != 0 || row.Reason == nil {
				t.Fatalf("unexpected non-SQL observation %s", u.Kind)
			}
			run.facts = append(run.facts, "validation "+*row.Reason)
			validations = append(validations, validationObservation(u, row))
			continue
		}
		i := invocationUse(t, p, u)
		observed[i]++
		if i >= 0 {
			pair := p.pairs[i]
			run.facts = append(run.facts, pair.label())
			if pair.absent {
				observations = append(observations, "absent use "+pair.label())
			}
			if !pair.boundBy(u) {
				observations = append(observations, bindingObservation(pair, u.Dependencies))
			}
		}
		if i < 0 {
			observations = append(observations, "unresolved use")
		}
		if len(body) == 0 {
			observations = append(observations, "skipped "+*row.Reason)
			continue
		}
		q := decodeInvocation(t, body)
		if duplicate[string(body)] {
			observations = append(observations, "duplicate")
		}
		duplicate[string(body)] = true
		observations = append(observations, invocationScore(t, p, u, q, i, matched)...)
	}
	for i, pair := range p.pairs {
		if observed[i] > 1 {
			observations = append(observations, "repeated use "+pair.label())
		}
		if !pair.absent && observed[i] == 0 {
			observations = append(observations, "source to use "+pair.label())
		}
		if !pair.absent && matched[i] == 0 {
			observations = append(observations, "missing "+pair.label())
		}
	}
	if want := invocationValidations(p); !slices.Equal(validations, want) {
		t.Errorf("expected validation records %v, measured %v", want, validations)
	}
	slices.Sort(observations)
	slices.Sort(run.facts)
	run.differences = observations
	return run
}

func invocationScore(t *testing.T, p invocationProgram, u analysis.CandidateUse, q invocationQuestion, i int, matched invocationMatches) []string {
	t.Helper()
	indices := q.candidates(p)
	var observations []string
	count := 0
	for _, name := range p.unused {
		for _, block := range q.Source {
			if strings.Contains(block.Text, name+"(") {
				count++
				break
			}
		}
	}
	if count > 0 {
		observations = append(observations, fmt.Sprintf("unused %d", count))
		for _, e := range u.Context {
			if e.Kind == "source_excerpt" && strings.Contains(e.Text, p.unused[0]+"(") {
				t.Logf("unused source already in recorded use %s:%d", e.Span.File, e.Span.StartLine)
			}
		}
	}
	// Source coverage is independent of attribution. Inspect the recorded
	// caller and every possible wire target even when these disagree.
	for k := range p.pairs {
		if k == i || slices.Contains(indices, k) {
			pair := p.pairs[k]
			observations = append(observations, invocationOmissions(t, q, pair, u)...)
			if line := q.unrelatedCaller(p, pair); line != 0 {
				observations = append(observations, fmt.Sprintf("unrelated caller %s:%d for %s", pair.call.File, line, pair.label()))
			}
		}
	}
	j, targetProblem := matched.assign(p, q, indices)
	if j < 0 {
		observations = append(observations, targetProblem)
		t.Log("invocation target lost between recorded use and preview")
		return observations
	}
	if matched[j] > 1 {
		observations = append(observations, "repeated target "+p.pairs[j].label())
	}
	if i != j {
		observations = append(observations, "misattributed "+p.pairs[j].label())
	}
	if p.pairs[j].absent {
		observations = append(observations, "extra "+p.pairs[j].label())
	}
	return observations
}

func bindingObservation(pair invocationPair, deps []analysis.Dependency) string {
	var got []string
	for _, d := range deps {
		sp := d.Source.Span
		got = append(got, fmt.Sprintf("%s:%d-%d bytes %d-%d %q", sp.File, sp.StartLine, sp.EndLine, sp.StartByte, sp.EndByte, d.Source.Text))
	}
	return "wrong binding " + pair.label() + " to " + strings.Join(got, ", ")
}

func (pair invocationPair) boundBy(u analysis.CandidateUse) bool {
	if len(u.Dependencies) != 1 {
		return false
	}
	dep := u.Dependencies[0]
	span := dep.Source.Span
	return span.File == pair.call.File && span.StartLine == pair.inputLine && span.EndLine == span.StartLine && span.StartByte == pair.inputByte && span.EndByte == pair.inputByte+len(dep.Source.Text) && pair.accepts(dep.Source.Text)
}

func invocationUse(t *testing.T, p invocationProgram, u analysis.CandidateUse) int {
	t.Helper()
	index := -1
	for _, e := range u.Context {
		if e.Kind != "helper_call" && e.Kind != "call_binding" {
			continue
		}
		for i, pair := range p.pairs {
			if documentRef(e) == pair.call && documentRef(u.Sink) == pair.operation && e.Span.StartByte == pair.callByte && e.Span.EndByte == pair.callByte+len(pair.call.Text) && u.Sink.Span.StartByte == pair.operationByte && u.Sink.Span.EndByte == pair.operationByte+len(pair.operation.Text) {
				if index >= 0 && index != i {
					return -1
				}
				index = i
			}
		}
	}
	for _, d := range u.Dependencies {
		t.Logf("use %s:%d %q -> %s:%d %q", d.Source.Span.File, d.Source.Span.StartLine, d.Source.Text, u.Sink.Span.File, u.Sink.Span.StartLine, u.Sink.Text)
	}
	if index >= 0 {
		t.Logf("recorded %s", p.pairs[index].label())
	}
	return index
}

func invocationEnvelope(body []byte) (invocationQuestion, bool) {
	var envelope struct {
		Input, Model string
		Questions    map[string]struct {
			Type, Instructions string
			Criteria           map[string]string
		}
	}
	var q invocationQuestion
	if json.Unmarshal(body, &envelope) != nil || envelope.Model != "gemini-decision-1" || len(envelope.Questions) != 2 || json.Unmarshal([]byte(envelope.Input), &q) != nil {
		return q, false
	}
	for _, want := range analysispacks.SQLTextOperationQuestions() {
		got := envelope.Questions[want.Name]
		choices := analysispacks.SQLTextOperationChoices(want.Name)
		if got.Type != "choice" || got.Instructions != want.Instructions || len(got.Criteria) != len(choices) {
			return q, false
		}
		for _, choice := range choices {
			if got.Criteria[choice["value"]] != choice["description"] {
				return q, false
			}
		}
	}
	return q, q.Call.File != ""
}

func decodeInvocation(t *testing.T, body []byte) invocationQuestion {
	t.Helper()
	question, ok := invocationEnvelope(body)
	if !ok {
		t.Fatalf("cannot decode SQL request %s", body)
	}
	entry := ""
	if !strings.HasSuffix(question.Call.File, ".py") {
		entry = documentEntryNotes["express"]
	}
	if question.Entry != entry || question.Language != analysispacks.SQLTextLanguage || question.Task != sqlTextTask+sqlTextStatementTask || len(question.Stored) != 0 {
		t.Fatalf("unexpected instructions, entry or stored evidence for %s", question.Call.File)
	}
	excerpt := 0
	for _, block := range question.Source {
		excerpt += len(block.Text)
	}
	t.Logf("sent %d bytes excerpts %d %s", len(body), excerpt, body)
	return question
}

func omissionLabel(stage string, pair invocationPair, fact documentSpan) string {
	return fmt.Sprintf("%s omitted %s:%d %q for %s", stage, fact.File, fact.Line, fact.Text, pair.label())
}

func invocationOmissions(t *testing.T, q invocationQuestion, pair invocationPair, u analysis.CandidateUse) []string {
	t.Helper()
	var out []string
	for _, fact := range q.missing(pair) {
		stage := "source to use"
		for _, e := range u.Context {
			record := invocationQuestion{Source: []sqlTextExcerpt{{e.Span.File, e.Span.StartLine, e.Text}}}
			if record.supplies(fact) {
				stage = "use to preview"
			}
		}
		t.Logf("%s omitted %s:%d %s", stage, fact.File, fact.Line, fact.Text)
		out = append(out, omissionLabel(stage, pair, fact))
	}
	return out
}

// Current discrepancies are checked independently of the source oracle.
// Strict mode bypasses this list. A fixed defect also changes the list.
func checkInvocationDifferences(t *testing.T, p invocationProgram, differences []string) {
	t.Helper()
	t.Logf("%s differences %s", p.name, strings.Join(differences, " | "))
	var expected []string
	if os.Getenv("ZAZZLES_INVOCATION_STRICT") != "1" {
		expected = invocationBaseline(p)
	}
	if !slices.Equal(expected, differences) {
		t.Errorf("expected %v, measured %v", expected, differences)
	}
}

// The separate validation row survives in the original analysis when
// the second caller has no SQL use. Check its disposition in both modes.
func invocationValidations(p invocationProgram) []string {
	switch p.name {
	case "py/A1b", "py/assignment", "py/reversed":
		for _, pair := range p.pairs {
			if pair.call.Line > 7 {
				return []string{fmt.Sprintf("validation app.py:8 byte %d skipped evidence_gate", pair.inputByte)}
			}
		}
	}
	return nil
}

func invocationBaseline(p invocationProgram) []string {
	ext, name, _ := strings.Cut(p.name, "/")
	var out []string
	for _, pair := range p.pairs {
		if pair.absent && ext == "py" {
			continue
		}
		if pair.absent {
			out = append(out, "absent use "+pair.label(), "extra "+pair.label())
		}
		if ext == "py" && (name == "A1b" || name == "assignment" || name == "reversed") {
			out = append(out, "missing "+pair.label())
			if pair.call.Line > 7 {
				out = append(out, "source to use "+pair.label(), "ambiguous "+p.pairs[0].label()+" or "+p.pairs[1].label())
			}
		}
		if ext != "py" && (name == "A1b" || name == "assignment" || name == "reversed") {
			if pair.call.Line == 6 {
				other := p.pairs[0]
				if other.call == pair.call {
					other = p.pairs[1]
				}
				wrong := fmt.Sprintf("wrong binding %s to %s:%d-%d bytes %d-%d %q", pair.label(), other.call.File, other.inputLine, other.inputLine, other.inputByte, other.inputByte+len(other.input), other.input)
				out = append(out, wrong, "missing "+pair.label())
			} else {
				out = append(out, "duplicate", "misattributed "+pair.label(), "repeated target "+pair.label())
			}
		}
		// Count coverage by source pair. The second JS/TS call appears
		// both as its own recorded use and in the first call's request.
		if ext == "py" {
			out = append(out, omissionLabel("source to use", pair, pair.required[0]), omissionLabel("source to use", pair, pair.required[3]))
		} else {
			omitted := []string{omissionLabel("source to use", pair, pair.required[0]), omissionLabel("use to preview", pair, pair.required[1])}
			out = append(out, omitted...)
			if pair.call.Line > 6 && (name == "A1b" || name == "assignment" || name == "reversed") {
				out = append(out, omitted...)
			}
		}
	}
	if len(p.unused) > 0 {
		count := map[string]int{"py": 464, "js": 398, "ts": 398}[ext]
		if len(p.files["store."+ext]) > 16000 {
			count = map[string]int{"py": 30, "js": 58, "ts": 59}[ext]
		}
		out = append(out, fmt.Sprintf("unused %d", count), fmt.Sprintf("unused %d", count))
	}
	slices.Sort(out)
	return out
}

func TestInvocationRequestFocus(t *testing.T) {
	for _, ext := range []string{"py", "js", "ts"} {
		for _, threshold := range []int{0, 14500, 17500} {
			t.Run(fmt.Sprintf("%s/%d", ext, threshold), func(t *testing.T) {
				p := invocationFocusCase(t, ext, threshold)
				run := recordInvocations(t, p)
				checkInvocationDifferences(t, p, run.differences)
			})
		}
	}
}

// The ordinary gate must distinguish a known ambiguous caller from a
// different failure, even if the number of requests stays the same.
func TestInvocationRequestMutations(t *testing.T) {
	p := invocationCase(t, "py", "A1b")
	q := invocationExamples(p)[0]
	q.Values = []string{"request.args"}
	q.Invocation = documentSpan{}
	_, ambiguous := invocationMatches{}.add(p, q)
	if !strings.HasPrefix(ambiguous, "ambiguous ") {
		t.Fatal(ambiguous)
	}
	for _, change := range []func(*invocationQuestion){
		func(q *invocationQuestion) { q.Call.Line = 99 },
		func(q *invocationQuestion) { q.Values = nil },
	} {
		bad := q
		change(&bad)
		if i, why := (invocationMatches{}).add(p, bad); i >= 0 || !strings.HasPrefix(why, "no match") {
			t.Fatalf("masked by ambiguity: %s", why)
		}
	}
	client, err := New("gemini", "gemini-decision-1", "offline")
	if err != nil {
		t.Fatal(err)
	}
	body, err := client.sqlTextPayload(sqlTextUse(false))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := invocationEnvelope(body); !ok {
		t.Fatal("rejected intact questions")
	}
	for _, name := range []string{"operation", "request_control"} {
		var wire struct {
			Model, Input string
			Questions    map[string]json.RawMessage
		}
		if err := json.Unmarshal(body, &wire); err != nil {
			t.Fatal(err)
		}
		delete(wire.Questions, name)
		bad, err := json.Marshal(wire)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := invocationEnvelope(bad); ok {
			t.Errorf("accepted missing %s", name)
		}
	}
	js := invocationCase(t, "js", "A1a")
	pair := js.pairs[0]
	q = invocationExamples(js)[0]
	q.Source = q.Source[1:]
	var use analysis.CandidateUse
	early := invocationOmissions(t, q, pair, use)
	use.Context = []analysis.Evidence{{Text: js.files["app.js"], Span: analysis.Span{File: "app.js", StartLine: 1}}}
	late := invocationOmissions(t, q, pair, use)
	header := pair.required[1]
	if !slices.Contains(early, omissionLabel("source to use", pair, header)) || !slices.Contains(late, omissionLabel("use to preview", pair, header)) {
		t.Error("first loss of handler changed without changing the observation")
	}
}

func TestInvocationBaselineDrift(t *testing.T) {
	p := invocationCase(t, "py", "assignment")
	q := invocationExamples(p)[0]
	q.Invocation = documentSpan{}
	q.Values = []string{"request.args"}
	score := func() []string {
		return invocationScore(t, p, analysis.CandidateUse{}, q, 0, invocationMatches{})
	}
	ambiguous := score()
	title := p.pairs[1]
	fact := documentSpan{title.call.File, title.inputLine, title.assignment}
	q.omitLine(p, fact)
	if !slices.Equal(score(), append([]string{omissionLabel("source to use", title, fact)}, ambiguous...)) {
		t.Error("missing assignment masked by known ambiguity")
	}
	for _, ext := range []string{"js", "ts"} {
		js := invocationCase(t, ext, "A1b")
		first, second := js.pairs[0], js.pairs[1]
		dep := analysis.Dependency{Source: analysis.Evidence{Text: second.input, Span: analysis.Span{File: second.call.File, StartLine: second.call.Line, EndLine: second.call.Line, StartByte: second.inputByte, EndByte: second.inputByte + len(second.input)}}}
		expected := invocationBaseline(js)
		if !slices.Contains(expected, bindingObservation(first, []analysis.Dependency{dep})) {
			t.Errorf("%s second source unrecognized", ext)
		}
		dep.Source.Span.StartByte++
		if slices.Contains(expected, bindingObservation(first, []analysis.Dependency{dep})) || slices.Contains(expected, bindingObservation(first, nil)) {
			t.Errorf("%s accepted displaced or absent dependency", ext)
		}
	}
}

// Neither copy of a repeated question may silently lose the recorded
// input's source, even when the wire identifies a different input.
func TestInvocationRepeatedSource(t *testing.T) {
	for _, ext := range []string{"js", "ts"} {
		p := invocationCase(t, ext, "assignment")
		app := "app." + ext
		lines := strings.Split(p.files[app], "\n")
		q := invocationExamples(p)[1]
		q.Invocation = documentSpan{}
		for _, line := range []int{5, 7} {
			fact := documentSpan{app, line, lines[line-1]}
			changed := q
			changed.omitLine(p, fact)
			if !changed.faithful(p) || !slices.Equal(changed.candidates(p), []int{1}) {
				t.Fatal("changed the wire target")
			}
			seen := invocationMatches{}
			for i := range p.pairs {
				got := invocationScore(t, p, analysis.CandidateUse{}, changed, i, seen)
				for k, pair := range p.pairs {
					want := (k == i || k == 1) && pair.inputLine == line
					if slices.Contains(got, omissionLabel("source to use", pair, fact)) != want {
						t.Errorf("%s line %d recorded %d target %d: %v", ext, line, i, k, got)
					}
				}
			}
		}
	}
}

func invocationFocusCase(t *testing.T, ext string, threshold int) invocationProgram {
	t.Helper()
	p := invocationCase(t, ext, "A1a")
	store := "store." + ext
	var unused []string
	for len(p.files[store]) < threshold {
		name := fmt.Sprintf("unused%04d", len(unused))
		definition := "function " + name + "() { return 0; }\n"
		if ext == "py" {
			definition = "def " + name + "():\n    return 0\n"
		}
		p.files[store] += definition
		unused = append(unused, name)
	}
	size := len(p.files[store])
	if (threshold == 14500 && size >= 16000) || (threshold == 17500 && size <= 16000) {
		t.Fatalf("wrong size %d", size)
	}
	t.Logf("store %d bytes, added %d unused functions", size, len(unused))
	p.unused = unused

	return p
}

// These line ranges come directly from A1a in the three fixture archives.
// Keep the invocation explicit so excess context cannot change target credit.
func TestInvocationCallerRanges(t *testing.T) {
	for _, ext := range []string{"py", "js", "ts"} {
		for _, size := range []int{0, 14500, 17500} {
			t.Run(fmt.Sprintf("%s/%d", ext, size), func(t *testing.T) {
				p := invocationFocusCase(t, ext, size)
				app, store := "app."+ext, "store."+ext
				lines := strings.Split(p.files[app], "\n")
				segment := func(start, end int) sqlTextExcerpt {
					return sqlTextExcerpt{app, start, strings.Join(lines[start-1:end], "\n")}
				}
				handlers := []sqlTextExcerpt{segment(5, 8), segment(10, 13)}
				for i, q := range invocationExamples(p) {
					q.Source = []sqlTextExcerpt{segment(1, 3), handlers[i], {store, 1, invocationSources(t, ext, "A1a")[store]}}
					score := func(extra ...sqlTextExcerpt) []string {
						test := q
						test.Source = append(slices.Clone(q.Source), extra...)
						if !slices.Equal(test.candidates(p), []int{i}) {
							t.Fatal("changed the target")
						}
						return invocationScore(t, p, analysis.CandidateUse{}, test, i, invocationMatches{})
					}
					if got := score(); len(got) != 0 {
						t.Fatalf("focused question %d: %v", i, got)
					}
					sibling := handlers[1-i]
					for _, extra := range []sqlTextExcerpt{sibling, segment(sibling.StartLine+1, sibling.StartLine+1), segment(1, 13)} {
						if len(score(extra)) == 0 {
							t.Errorf("accepted unrelated source for caller %d at line %d", i, extra.StartLine)
						}
					}
				}
			})
		}
	}
}
