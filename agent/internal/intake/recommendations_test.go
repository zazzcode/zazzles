package intake

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	audit "github.com/zazzcode/zazzles/audit/cli"
)

// A copy-only companion on a clean project was previously indistinguishable
// from an empty recommendation assessment in the planning workflow.
func TestRecommendationEvidence(t *testing.T) {
	repo := t.TempDir()
	fixtureGit(t, repo, "init", "-q")
	req := fixtureRequest(t, t.TempDir(), repo, "1.1.0", false, false)
	inspect := func() Result {
		t.Helper()
		got, err := Inspect(req)
		if err != nil || !got.Qualified || len(got.Coverage) != 4 {
			t.Fatalf("unexpected intake: %v %v", err, got.Reasons)
		}
		return got
	}
	before := inspect()
	if before.RecommendationsAvailable {
		t.Fatal("copy evidence cannot replace recommendations")
	}
	for _, c := range before.Coverage {
		if r := c.RecommendationEvidence; r.Status != "missing" || r.Recovery != "enrich_copy" || r.Recommendations != nil {
			t.Fatalf("missing candidate evidence not reported for %s/%s", c.ProjectID, c.Scope)
		}
	}
	dir := req.Bundles[0].Directory
	var log bytes.Buffer
	if code := audit.Run([]string{"enrich", "--out", dir, "--remediation-facts", "--offline", "--no-cache"}, audit.Env{}, &log, &log); code != 0 {
		t.Fatalf("offline enrich %d: %s", code, log.String())
	}
	if stale, err := Inspect(req); err != nil || stale.Qualified {
		t.Fatalf("stale pins accepted %v", err)
	}
	repin := func() {
		for i := range req.Bundles {
			req.Bundles[i].ManifestSHA256 = digest(fixtureFile(t, filepath.Join(dir, manifestPath)))
			req.Bundles[i].FindingsSHA256 = digest(fixtureFile(t, filepath.Join(dir, findingsPath)))
		}
	}
	repin()
	after := inspect()
	if !after.RecommendationsAvailable {
		t.Fatalf("assessment unavailable: %+v", after.Coverage)
	}
	for _, c := range after.Coverage {
		r := c.RecommendationEvidence
		if r.Status != "available" || r.CaptureScope != "all" || r.Recommendations == nil || len(r.Recommendations) != 0 || r.Evaluator == 0 || r.CompanionSHA256 == "" {
			t.Fatalf("empty assessment missing %+v", r)
		}
	}
	file := filepath.Join(dir, companionPath)
	if err := os.WriteFile(file, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if bad, err := Inspect(req); err != nil || bad.Qualified {
		t.Fatalf("changed evidence accepted %v", err)
	}
}

func TestPartialRecommendationPlan(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "audit", "testdata", "recommendations", "bundle")
	bundle, err := diagnosticBundle(dir)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := loadCapture(bundle)
	if err != nil {
		t.Fatal(err)
	}
	for id := range saved.reports {
		evidence := saved.recommendations(id, true)
		if evidence.Status != "partial" || evidence.Recovery != "review_gaps" || len(evidence.Reasons) == 0 || len(evidence.Recommendations) == 0 || len(evidence.Runtime) == 0 || evidence.Plan == nil || len(evidence.Plan.Actions) < 1 {
			t.Fatalf("partial recommendations lost: %+v", evidence)
		}
		step := evidence.Plan.Actions[0]
		if step.Action != "parent-upgrade" || step.Package != "zazzles-fixture-parent" || step.Target != "1.0.2" {
			t.Fatalf("lost the first action: %+v", step)
		}
		return
	}
	t.Fatal("no project")
}

func TestRecommendationLimits(t *testing.T) {
	for _, tc := range []struct {
		name, ecosystem, status string
		bound                   bool
		want, recovery          string
	}{
		{"partial from sources", "python", "computed", false, "partial", "recapture"},
		{"unsupported", "php", "unsupported", true, "unsupported", "review_capability"},
		{"unhandled ecosystem", "other", "computed", true, "unsupported", "review_capability"},
		{"incomplete assessment", "pnpm", "partial", true, "partial", "review_gaps"},
		{"unavailable runtime", "php", "computed", true, "partial", "review_gaps"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id := tc.ecosystem + ":."
			c := candidateAssessment{Status: tc.status, Recommendations: []recommendation{}}
			if tc.name != "unavailable runtime" {
				c.Runtime = []byte(`{"runtime":"test"}`)
			}
			s := capture{
				evaluator:   10,
				projects:    map[string]*projectRun{id: {Outcome: "audited"}},
				reports:     map[string]*projectReport{id: {Ecosystem: tc.ecosystem, Status: "audited"}},
				assessments: map[string]candidateAssessment{id: c},
			}
			r := s.recommendations(id, tc.bound)
			if r.Status != tc.want || r.Recovery != tc.recovery || len(r.Reasons) == 0 {
				t.Fatalf("%+v", r)
			}
		})
	}
}

func TestPythonRecommendationInventory(t *testing.T) {
	const id = "python:."
	for _, tc := range []struct {
		name, kind, status, scope string
		lock, missing             bool
	}{
		{"requirements-prod.txt", "requirements", "held", "prod", false, true},
		{"requirements/dev.in", "requirements", "held", "prod", false, false},
		{"requirements/dev.in", "requirements", "held", "all", false, true},
		{"requirements/common.in", "requirements", "bound", "all", false, false},
		{"requirements.txt", "requirements", "held", "all", true, false},
		{"uv.lock", "lock", "held", "prod", true, true},
	} {
		inputs := map[string]*diagnosticInput{tc.name: {ProjectID: id, Path: tc.name, Kind: tc.kind, Status: tc.status}}
		if got := missingPythonSource(inputs, id, tc.scope, tc.lock); got != tc.missing {
			t.Errorf("%s in %s: missing=%t, want %t", tc.name, tc.scope, got, tc.missing)
		}
	}
}

// Flat Python requirements have no controller to recommend from, so their exact published fixes
// reach the agent as the companion's groups. A project with recommendations keeps only those.
func TestFlatRequirementGroups(t *testing.T) {
	const id = "python:."
	group := json.RawMessage(`{"action":"published-fix","package":"requests","current":"2.32.3","target":"2.33.0"}`)
	s := &capture{evaluator: 14,
		reports:  map[string]*projectReport{id: {Dir: ".", Ecosystem: "python", Status: "audited"}},
		projects: map[string]*projectRun{id: {Outcome: "audited"}},
		assessments: map[string]candidateAssessment{id: {Status: "partial", Reasons: []string{"flat_directness_unknown"},
			Recommendations: []recommendation{}, Groups: []json.RawMessage{group}}},
	}
	r := s.recommendations(id, true)
	if r.Status != "partial" || len(r.Groups) != 1 || string(r.Groups[0]) != string(group) {
		t.Fatalf("flat requirement fixes lost: %+v", r)
	}
	out, err := json.Marshal(r)
	if err != nil || !bytes.Contains(out, []byte(`"groups":[{"action":"published-fix"`)) {
		t.Fatalf("groups not serialized: %s %v", out, err)
	}
	c := s.assessments[id]
	c.Recommendations = []recommendation{{ID: "r1", Status: "candidate-found"}}
	s.assessments[id] = c
	if r := s.recommendations(id, true); r.Groups != nil {
		t.Fatalf("groups duplicated recommendations: %+v", r.Groups)
	}
}

// A capture without a comparison context has no assessment time; the result omits it rather
// than writing the zero time.
func TestAssessedAtOmittedWhenUnknown(t *testing.T) {
	out, err := json.Marshal(Result{})
	if err != nil || bytes.Contains(out, []byte("assessed_at")) {
		t.Fatalf("zero assessment time serialized: %s %v", out, err)
	}
}
