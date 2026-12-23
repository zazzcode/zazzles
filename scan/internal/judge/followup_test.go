package judge

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

const followUpHelpers = `def helper1(v):
    return v.strip()


def helper2(v):
    return v.lower()


def helper3(v):
    return v


def helper4(v):
    return v.upper()
`

// followUpReport is a snapshot holding helpers.py and one path record per
// named helper, each with a coverage gap naming its helper.
func followUpReport(t *testing.T, helpers ...string) *analysis.AnalysisReport {
	t.Helper()
	base := comprehensionPathUse(t)
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "helpers.py"), []byte(followUpHelpers), 0o644); err != nil {
		t.Fatal(err)
	}
	r := &analysis.AnalysisReport{Root: root, Files: []analysis.Evidence{{Kind: "file", Span: analysis.Span{File: "helpers.py"}, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(followUpHelpers)))}}}
	for i, h := range helpers {
		u := base
		c := *base.Completeness
		c.Blockers = nil
		c.Coverage = append(append([]analysis.Gap{}, base.Completeness.Coverage...), analysis.Gap{Kind: "unknown_transfer", Detail: "call may transform or discard its arguments: " + h, At: base.Sink.Span})
		u.Completeness = &c
		u.ID = fmt.Sprintf("%s-%d", base.ID, i)
		r.Uses = append(r.Uses, u)
	}
	return r
}

// followUpStub answers every path question unknown; in a first request it
// asks for the first offered item; a follow-up must offer no second one.
func followUpStub(t *testing.T) (*Client, func() (int, int)) {
	t.Helper()
	var mu sync.Mutex
	requests, followUps := 0, 0
	values := map[string]string{"path_traversal": "unknown", "containment_control": "none", "protection_coverage": "incomplete"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var body struct {
			Input     string `json:"input"`
			Questions []struct {
				Name    string              `json:"name"`
				Choices []map[string]string `json:"choices"`
			} `json:"questions"`
		}
		json.NewDecoder(req.Body).Decode(&body)
		followUp := strings.Contains(body.Input, followUpKind)
		mu.Lock()
		requests++
		if followUp {
			followUps++
		}
		mu.Unlock()
		answers := []map[string]string{}
		for _, q := range body.Questions {
			choice := values[q.Name]
			if q.Name == neededQuestion {
				if followUp {
					t.Error("a follow-up request must not ask for a second follow-up")
				}
				choice = q.Choices[0]["value"]
				for _, ch := range q.Choices {
					if strings.Contains(ch["value"], "helper") || strings.Contains(ch["value"], "missing") {
						choice = ch["value"]
					}
				}
			} else if strings.HasPrefix(q.Name, resolvePrefix) {
				choice = citeNone
			}
			answers = append(answers, map[string]string{"name": q.Name, "type": "choice", "choice": choice})
		}
		json.NewEncoder(w).Encode(map[string]any{"model": "fixture-model", "answers": answers})
	}))
	t.Cleanup(server.Close)
	c, _ := New("openai", "fixture-model", "synthetic-test-key")
	c.UseEndpoint(server.URL, server.Client())
	return c, func() (int, int) { mu.Lock(); defer mu.Unlock(); return requests, followUps }
}

// TestSingleEvidenceFollowUp (AC5): a named item the snapshot resolves yields
// exactly one follow-up carrying it; an unresolvable item yields none; no
// record gets a second follow-up.
func TestSingleEvidenceFollowUp(t *testing.T) {
	// Only the record whose item the snapshot resolves gets a follow-up.
	r := followUpReport(t, "helper1", "missing_a", "missing_b", "missing_c")
	c, counts := followUpStub(t)
	c.AssessScheduled(context.Background(), r, ScheduleOptions{Limit: 100, Concurrency: 2})
	requests, followUps := counts()
	if requests != 5 || followUps != 1 {
		t.Fatalf("requests %d follow-ups %d, want 4 assessments and 1 follow-up", requests, followUps)
	}
	got := r.Uses[0].Assessment.FollowUp
	if got == nil || got.Status != "sent" || got.Evidence == nil || !strings.Contains(got.Evidence.Text, "def helper1") || got.Symbol != "helper1" {
		t.Fatalf("follow-up: %+v", got)
	}
	for _, u := range r.Uses[1:] {
		if f := u.Assessment.FollowUp; f == nil || f.Status != "unresolved" {
			t.Fatalf("unresolvable item: %+v", f)
		}
	}
	summary := strings.Join(r.Limitations, "\n")
	if !strings.Contains(summary, "Evidence follow-ups: 1 sent beside 4 assessment requests") {
		t.Fatalf("follow-up counts missing from the run summary:\n%s", summary)
	}
}

// TestFollowUpEveryRecord (owner, 2026-12-15): no share limits follow-ups.
// Every record whose named item resolves gets its one follow-up, and the
// recorded ledger, which says follow_up_percent 100, validates.
func TestFollowUpEveryRecord(t *testing.T) {
	r := followUpReport(t, "helper1", "helper2", "helper3", "helper4")
	c, counts := followUpStub(t)
	rec := NewAccounting(c, false, 0)
	c.AssessScheduled(WithAccounting(context.Background(), rec), r, ScheduleOptions{Limit: noLimitForTest, Concurrency: 4})
	requests, followUps := counts()
	if requests != 8 || followUps != 4 {
		t.Fatalf("requests %d follow-ups %d, want 4 assessments and 4 follow-ups", requests, followUps)
	}
	for _, u := range r.Uses {
		if f := u.Assessment.FollowUp; f == nil || f.Status != "sent" {
			t.Fatalf("follow-up: %+v", f)
		}
	}
	j := rec.Snapshot(r)
	if err := analysis.ValidateJudgment(&j, r, analysispacks.FamilySlugForKind); err != nil {
		t.Fatalf("ledger without a share: %v", err)
	}
	if j.Caps.FollowUpPercent != 100 || j.Counts.FollowUpRequests != 4 || j.FollowUpBaseRequests != 4 {
		t.Fatalf("caps %+v counts %+v base %d", j.Caps, j.Counts, j.FollowUpBaseRequests)
	}
	if summary := strings.Join(r.Limitations, "\n"); !strings.Contains(summary, "Evidence follow-ups: 4 sent beside 4 assessment requests, at most one per record") || strings.Contains(summary, "cap") {
		t.Fatalf("summary:\n%s", summary)
	}
}

// noLimitForTest is the request slot count of an ordinary scan.
const noLimitForTest = 1<<31 - 1

func TestFollowUpSnapshotRecordsRejectedLateRead(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "helper.py")
	original := []byte("def helper(v): return v\n")
	changed := []byte("def helper(v): return x\n")
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	inputs := analysis.NewInputRecorder(root)
	if _, err := inputs.ReadFile(path, "source"); err != nil {
		t.Fatal(err)
	}
	report := &analysis.AnalysisReport{
		Root: root, Files: []analysis.Evidence{{Span: analysis.Span{File: "helper.py"}, SHA256: fmt.Sprintf("%x", sha256.Sum256(original))}},
	}
	if err := os.WriteFile(path, changed, 0600); err != nil {
		t.Fatal(err)
	}
	if snapshot := newSnapshot(report, inputs); len(snapshot.files) != 0 {
		t.Fatal("late bytes that differ from the finding snapshot became judge evidence")
	}
	got := inputs.Snapshot()
	if len(got.Inputs) != 2 || !slices.Contains(got.Limits, "input_changed") {
		t.Fatalf("late rejected read disappeared from run receipt: %+v", got)
	}
	for _, obs := range got.Inputs {
		if obs.SHA256 != nil && *obs.SHA256 == fmt.Sprintf("%x", sha256.Sum256(changed)) &&
			slices.Contains(obs.Roles, "judge_followup") {
			return
		}
	}
	t.Fatal("late follow-up role or exact consumed bytes were lost")
}

// TestDefinitionsOfEveryReadExtension: a symbol of a file that the scanner reads as JavaScript
// or TypeScript is looked up whatever its extension is. A language without a pattern, as Go
// and Java, resolves nothing.
func TestDefinitionsOfEveryReadExtension(t *testing.T) {
	s := &snapshot{files: []censusFile{{path: "lib/clean.js", sha: "h", src: []byte("function clean(value) {\n  return value;\n}\n")}}}
	for _, extension := range []string{".js", ".ts", ".mts", ".cts", ".vue", ".tsx"} {
		if _, ok := s.resolve("helper_body", "clean", extension); !ok {
			t.Errorf("%s resolves nothing", extension)
		}
	}
	for _, extension := range []string{".go", ".java"} {
		if _, ok := s.resolve("helper_body", "clean", extension); ok {
			t.Errorf("%s resolves a definition of another language", extension)
		}
	}
}
