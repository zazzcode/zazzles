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

func reconcileInvocations(t *testing.T, p invocationProgram, uses map[string]analysis.CandidateUse, previews, traces map[string][]byte, sent [][]byte, account analysis.Judgment) invocationRun {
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
	var run invocationRun
	var observations []string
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
			t.Logf("validation skip %s", *row.Reason)
			if *row.Reason != "evidence_gate" {
				t.Fatalf("unexpected validation gate %s", *row.Reason)
			}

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
				observations = append(observations, "wrong binding "+pair.label())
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
		j := matched.add(p, q)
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
		if duplicate[string(body)] {
			observations = append(observations, "duplicate")
		}
		duplicate[string(body)] = true
		if j < 0 {
			observations = append(observations, "ambiguous")
			t.Log("invocation target lost between recorded use and preview")
			if i >= 0 {
				observations = append(observations, invocationOmissions(t, q, p.pairs[i], u)...)
			}
			continue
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
		observations = append(observations, invocationOmissions(t, q, p.pairs[j], u)...)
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
	slices.Sort(observations)
	slices.Sort(run.facts)
	run.differences = observations
	return run
}

func (pair invocationPair) boundBy(u analysis.CandidateUse) bool {
	if len(u.Dependencies) != 1 {
		return false
	}
	dep := u.Dependencies[0]
	span := dep.Source.Span
	return span.File == pair.call.File && span.StartByte == pair.inputByte && span.EndByte == pair.inputByte+len(dep.Source.Text) && pair.accepts(dep.Source.Text)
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

func decodeInvocation(t *testing.T, body []byte) invocationQuestion {
	t.Helper()
	var envelope struct{ Input string }
	var question invocationQuestion
	if json.Unmarshal(body, &envelope) != nil || json.Unmarshal([]byte(envelope.Input), &question) != nil || question.Call.File == "" {
		t.Fatalf("cannot decode SQL request %s", body)
	}
	excerpt := 0
	for _, block := range question.Source {
		excerpt += len(block.Text)
	}
	t.Logf("sent %d bytes excerpts %d %s", len(body), excerpt, body)
	return question
}

func invocationOmissions(t *testing.T, q invocationQuestion, pair invocationPair, u analysis.CandidateUse) []string {
	t.Helper()
	var out []string
	for _, fact := range q.missing(pair) {
		stage := "source to use"
		for _, e := range u.Context {
			if e.Span.File == fact.File && e.Span.StartLine == fact.Line && strings.Contains(e.Text, fact.Text) {
				stage = "use to preview"
			}
		}
		t.Logf("%s omitted %s:%d %s", stage, fact.File, fact.Line, fact.Text)
		out = append(out, fmt.Sprintf("omitted %s:%d", fact.File, fact.Line))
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
				out = append(out, "source to use "+pair.label(), "ambiguous")
				continue
			}
		}
		if ext != "py" && (name == "A1b" || name == "assignment" || name == "reversed") {
			if pair.call.Line == 6 {
				out = append(out, "wrong binding "+pair.label(), "missing "+pair.label())
			} else {
				out = append(out, "duplicate", "misattributed "+pair.label(), "repeated target "+pair.label())
			}
		}
		// The handler body omits the app import and the registration.
		header := pair.required[1]
		if ext == "py" {
			header = pair.required[3]
		}
		out = append(out, "omitted app."+ext+":2", fmt.Sprintf("omitted app.%s:%d", ext, header.Line))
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
			p := invocationCase(t, ext, "A1a")
			t.Run(fmt.Sprintf("%s/%d", ext, threshold), func(t *testing.T) {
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
				run := recordInvocations(t, p)
				checkInvocationDifferences(t, p, run.differences)
			})
		}
	}
}
