package intake

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	audit "github.com/zazzcode/zazzles/audit/cli"
)

// pythonEOLPlan loads the python-eol-plan bundle, which the Audit module writes from its own
// run, and returns the capture and its one project ID.
func pythonEOLPlan(t *testing.T) (*capture, string) {
	t.Helper()
	bundle, err := diagnosticBundle(filepath.Join("..", "..", "..", "audit", "testdata", "agent-intake", "python-eol-plan"))
	if err != nil {
		t.Fatal(err)
	}
	saved, err := loadCapture(bundle)
	if err != nil {
		t.Fatal(err)
	}
	for id := range saved.reports {
		return saved, id
	}
	t.Fatal("no project")
	return nil, ""
}

// TestIntakePythonProjectionLayers: intake keeps the plan's basis and prerequisite, puts the
// runtime-upgrade action first in the runtime layer, a current action in the independent layer
// and a projected action in the dependent layer, and leaves a fix the projection blocks out of
// the plan. A plan whose basis or
// prerequisite it cannot read holds every non-runtime action as dependent.
func TestIntakePythonProjectionLayers(t *testing.T) {
	saved, id := pythonEOLPlan(t)
	evidence := saved.recommendations(id, true)
	if evidence.Plan == nil || len(evidence.Plan.Actions) == 0 {
		t.Fatalf("no plan: %+v", evidence)
	}
	actions := evidence.Plan.Actions
	if first := actions[0]; first.Action != "runtime-upgrade" || first.Package != "python" || first.Target != "3.12.x" || first.Layer != "runtime" {
		t.Errorf("runtime action %+v", first)
	}
	web := slices.IndexFunc(actions, func(a recommendedAction) bool { return a.Package == "zz-web" })
	if web < 0 {
		t.Fatalf("zz-web not planned: %+v", actions)
	}
	if a := actions[web]; a.Target != "2.0.0" || a.Basis != "projected" || a.Prerequisite != "runtime-upgrade" || a.Layer != "dependent" {
		t.Errorf("zz-web action %+v", a)
	}
	// The fix eligible on the current environment stays independent between the runtime action
	// and the projected one: it is planned on the base revision, never stacked on the runtime.
	easy := slices.IndexFunc(actions, func(a recommendedAction) bool { return a.Package == "zz-easy" })
	if easy != 1 || web != 2 {
		t.Fatalf("plan order: runtime-upgrade, zz-easy, zz-web; got %+v", actions)
	}
	if a := actions[easy]; a.Target != "1.0.1" || a.Basis != "" || a.Prerequisite != "" || a.Layer != "independent" {
		t.Errorf("current action %+v", a)
	}
	if slices.ContainsFunc(actions, func(a recommendedAction) bool { return a.Package == "zz-tool" }) {
		t.Errorf("blocked zz-tool planned: %+v", actions)
	}
	if len(evidence.Plan.Excluded) == 0 || slices.Contains(evidence.Reasons, "plan_prerequisite_invalid") {
		t.Errorf("plan excluded %s, reasons %v", evidence.Plan.Excluded, evidence.Reasons)
	}

	for name, change := range map[string]func(*recommendedAction){
		"unknown basis":          func(a *recommendedAction) { a.Basis = "guessed" },
		"prerequisite no action": func(a *recommendedAction) { a.Prerequisite = "platform-upgrade" },
		"projected alone":        func(a *recommendedAction) { a.Prerequisite = "" },
	} {
		t.Run(name, func(t *testing.T) {
			saved, id := pythonEOLPlan(t)
			c := saved.assessments[id]
			plan := *c.Plan
			plan.Actions = slices.Clone(plan.Actions)
			independent := plan.Actions[web]
			independent.Basis, independent.Prerequisite = "", ""
			independent.Package = "zz-other"
			plan.Actions = append(plan.Actions, independent)
			change(&plan.Actions[web])
			c.Plan = &plan
			saved.assessments[id] = c
			evidence := saved.recommendations(id, true)
			if evidence.Status != "partial" || !slices.Contains(evidence.Reasons, "plan_prerequisite_invalid") {
				t.Errorf("status %s reasons %v", evidence.Status, evidence.Reasons)
			}
			for _, a := range evidence.Plan.Actions {
				want := "dependent"
				if a.Action == "runtime-upgrade" {
					want = "runtime"
				}
				if a.Layer != want {
					t.Errorf("%s %s: layer %q, want %q", a.Action, a.Package, a.Layer, want)
				}
			}
		})
	}
}

// agentIntakeBundle loads one bundle the Audit module writes into audit/testdata from its own
// run and returns the capture and its one project ID.
func agentIntakeBundle(t *testing.T, elem ...string) (*capture, string) {
	t.Helper()
	bundle, err := diagnosticBundle(filepath.Join(append([]string{"..", "..", "..", "audit", "testdata"}, elem...)...))
	if err != nil {
		t.Fatal(err)
	}
	saved, err := loadCapture(bundle)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.reports) != 1 {
		t.Fatalf("want one project, got %d", len(saved.reports))
	}
	for id := range saved.reports {
		return saved, id
	}
	return nil, ""
}

// compact returns the compact form of a JSON value, or "" for an absent one.
func compact(t *testing.T, raw json.RawMessage) string {
	t.Helper()
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var b bytes.Buffer
	if err := json.Compact(&b, raw); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// TestIntakeAudit19RecommendationsBundle: on the golden recommendations bundle and the Agent
// intake bundles, coverage keeps the companion's eligibility, runtime_option, plan conflicts and
// excluded byte for byte, attaches the project's findings.runtimes rows in summary order, and
// puts the runtime-upgrade action first in the runtime layer.
func TestIntakeAudit19RecommendationsBundle(t *testing.T) {
	for _, elem := range [][]string{
		{"recommendations", "bundle"},
		{"agent-intake", "python-eol-plan"},
		{"agent-intake", "node-ordering"},
		{"agent-intake", "node-floor"},
		{"agent-intake", "node-floor-observed"},
	} {
		t.Run(strings.Join(elem, "/"), func(t *testing.T) {
			saved, id := agentIntakeBundle(t, elem...)
			dir := filepath.Join(append([]string{"..", "..", "..", "audit", "testdata"}, elem...)...)
			var companion struct {
				Candidates []struct {
					Dir             string `json:"dir"`
					Ecosystem       string `json:"ecosystem"`
					Recommendations []struct {
						ID            string          `json:"id"`
						Eligibility   json.RawMessage `json:"eligibility"`
						RuntimeOption json.RawMessage `json:"runtime_option"`
					} `json:"recommendations"`
					Plan struct {
						Conflicts json.RawMessage `json:"conflicts"`
						Excluded  json.RawMessage `json:"excluded"`
					} `json:"plan"`
				} `json:"candidates"`
			}
			if err := json.Unmarshal(fixtureFile(t, filepath.Join(dir, companionPath)), &companion); err != nil {
				t.Fatal(err)
			}
			var report struct {
				Runtimes struct {
					Summary []json.RawMessage `json:"summary"`
				} `json:"runtimes"`
			}
			if err := json.Unmarshal(fixtureFile(t, filepath.Join(dir, findingsPath)), &report); err != nil {
				t.Fatal(err)
			}
			evidence := saved.recommendations(id, true)
			if len(evidence.Lifecycle) == 0 || len(evidence.Lifecycle) != len(report.Runtimes.Summary) {
				t.Fatalf("lifecycle rows %d, summary rows %d", len(evidence.Lifecycle), len(report.Runtimes.Summary))
			}
			for i, row := range evidence.Lifecycle {
				if compact(t, row) != compact(t, report.Runtimes.Summary[i]) {
					t.Errorf("lifecycle row %d = %s, want %s", i, row, report.Runtimes.Summary[i])
				}
			}
			if len(companion.Candidates) != 1 || evidence.Plan == nil {
				t.Fatalf("candidates %d, plan %v", len(companion.Candidates), evidence.Plan)
			}
			want := companion.Candidates[0]
			if compact(t, evidence.Plan.Conflicts) != compact(t, want.Plan.Conflicts) || compact(t, evidence.Plan.Excluded) != compact(t, want.Plan.Excluded) {
				t.Errorf("plan conflicts %s excluded %s, want %s and %s", evidence.Plan.Conflicts, evidence.Plan.Excluded, want.Plan.Conflicts, want.Plan.Excluded)
			}
			if len(evidence.Recommendations) != len(want.Recommendations) {
				t.Fatalf("recommendations %d, want %d", len(evidence.Recommendations), len(want.Recommendations))
			}
			for i, r := range evidence.Recommendations {
				w := want.Recommendations[i]
				var eligibility string
				_ = json.Unmarshal(w.Eligibility, &eligibility)
				if r.ID != w.ID || r.Eligibility != eligibility || compact(t, r.RuntimeOption) != compact(t, w.RuntimeOption) {
					t.Errorf("recommendation %s: eligibility %q runtime_option %s, want %q and %s", r.ID, r.Eligibility, r.RuntimeOption, eligibility, w.RuntimeOption)
				}
			}
			for i, a := range evidence.Plan.Actions {
				if (a.Action == "runtime-upgrade") != (i == 0) || (a.Action == "runtime-upgrade") != (a.Layer == layerRuntime) {
					t.Errorf("action %d %s %s in layer %q", i, a.Action, a.Package, a.Layer)
				}
			}
		})
	}
}

// eolNodeRequest captures, with the Agent's own harness and without remediation facts, a
// repository holding the Audit eol-node fixture (engines >=16, .nvmrc 16.20.2, no advisories).
// nvmrc replaces the pin when set; extra flags go to audit run.
func eolNodeRequest(t *testing.T, nvmrc string, extra ...string) Request {
	t.Helper()
	return nodeRequest(t, nvmrc, nil, extra...)
}

// lockedMinimumRequest captures the eol-node fixture with remediation facts and one locked
// package, zz-modern, whose engines need Node 26: the recommended line is below a locked
// package's minimum.
func lockedMinimumRequest(t *testing.T) Request {
	t.Helper()
	return nodeRequest(t, "", map[string]string{
		"package.json": `{"name":"zz-eol-node","version":"1.0.0","engines":{"node":">=16"},"dependencies":{"zz-modern":"1.0.0"}}`,
		"package-lock.json": `{"name":"zz-eol-node","version":"1.0.0","lockfileVersion":3,"requires":true,"packages":{` +
			`"":{"name":"zz-eol-node","version":"1.0.0","dependencies":{"zz-modern":"1.0.0"},"engines":{"node":">=16"}},` +
			`"node_modules/zz-modern":{"version":"1.0.0","engines":{"node":">=26"}}}}`,
	}, "--remediation-facts")
}

// nodeRequest is eolNodeRequest with files replacing the fixture's package.json or
// package-lock.json.
func nodeRequest(t *testing.T, nvmrc string, files map[string]string, extra ...string) Request {
	t.Helper()
	base := t.TempDir()
	repo := filepath.Join(base, "fixture")
	source := filepath.Join("..", "..", "..", "audit", "testdata", "runtime", "eol-node")
	for _, name := range []string{"package.json", "package-lock.json", ".nvmrc"} {
		data := fixtureFile(t, filepath.Join(source, name))
		if name == ".nvmrc" && nvmrc != "" {
			data = []byte(nvmrc + "\n")
		}
		if replaced, ok := files[name]; ok {
			data = []byte(replaced)
		}
		if err := os.MkdirAll(repo, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	fixtureGit(t, repo, "init", "-q")
	fixtureGit(t, repo, "add", ".")
	fixtureGit(t, repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "eol-node")
	revision := fixtureGit(t, repo, "rev-parse", "HEAD")
	tree, projects, err := Inventory(repo, revision)
	if err != nil {
		t.Fatal(err)
	}
	fakeNPM(t, string(bytes.TrimSpace(fixtureFile(t, filepath.Join(source, "all.json")))), 0, "")
	all := auditCapture(t, repo, filepath.Join(base, "saved"), 0, extra...)
	prod := all
	prod.Scope = "production"
	return Request{Revision: revision, Tree: tree, Projects: projects, Bundles: []Bundle{all, prod}}
}

// repin points every bundle of the request at the current bytes of its manifest and findings.
func repin(t *testing.T, request *Request) {
	t.Helper()
	for i := range request.Bundles {
		dir := request.Bundles[i].Directory
		request.Bundles[i].ManifestSHA256 = digest(fixtureFile(t, filepath.Join(dir, manifestPath)))
		request.Bundles[i].FindingsSHA256 = digest(fixtureFile(t, filepath.Join(dir, findingsPath)))
	}
}

// editJSON rewrites the top-level members of one bundle file through edit. Every other member
// keeps its bytes.
func editJSON(t *testing.T, file string, edit func(map[string]json.RawMessage)) {
	t.Helper()
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(fixtureFile(t, file), &doc); err != nil {
		t.Fatal(err)
	}
	edit(doc)
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, data, 0600); err != nil {
		t.Fatal(err)
	}
}

// TestIntakeZeroFindingsEOLRuntime: a zero-finding capture of an end-of-life Node project
// without remediation facts qualifies, reports recommendations as not collected, and still
// carries the eol lifecycle rows and a required runtime layer from the exact .nvmrc row, so no
// runtime evidence is missing. The same capture without its lifecycle (a bundle written before
// lifecycle evidence) has no rows and no runtime layer.
func TestIntakeZeroFindingsEOLRuntime(t *testing.T) {
	request := eolNodeRequest(t, "")
	got, err := Inspect(request)
	if err != nil || !got.Qualified || len(got.Keys) != 0 || len(got.Coverage) != 2 {
		t.Fatalf("qualified=%t keys=%v reasons=%v coverage=%d err=%v", got.Qualified, got.Keys, got.Reasons, len(got.Coverage), err)
	}
	for _, c := range got.Coverage {
		r := c.RecommendationEvidence
		if !c.Qualified || r.Status != "missing" || r.Recovery != "enrich_copy" || !slices.Equal(r.Reasons, []string{"recommendations_not_collected"}) {
			t.Errorf("%s/%s: qualified=%t evidence %s %s %v", c.ProjectID, c.Scope, c.Qualified, r.Status, r.Recovery, r.Reasons)
		}
		if len(r.Lifecycle) == 0 {
			t.Fatalf("%s/%s: no lifecycle rows", c.ProjectID, c.Scope)
		}
		for _, raw := range r.Lifecycle {
			var row lifecycleRow
			if err := json.Unmarshal(raw, &row); err != nil || row.Status != "eol" {
				t.Errorf("lifecycle row %s", raw)
			}
		}
		if r.RuntimeLayer == nil || r.RuntimeLayer.State != runtimeRequired {
			t.Errorf("runtime layer %+v", r.RuntimeLayer)
		}
	}

	// A bundle written before lifecycle evidence: no runtime_lifecycle or runtime_schedules in
	// raw/run.json and no findings.runtimes. Audit replays it without rows, and intake reports
	// none.
	dir := request.Bundles[0].Directory
	editJSON(t, filepath.Join(dir, manifestPath), func(m map[string]json.RawMessage) {
		delete(m, "runtime_lifecycle")
		delete(m, "runtime_schedules")
	})
	editJSON(t, filepath.Join(dir, findingsPath), func(m map[string]json.RawMessage) { delete(m, "runtimes") })
	repin(t, &request)
	older, err := Inspect(request)
	if err != nil || !older.Qualified {
		t.Fatalf("bundle without lifecycle evidence: qualified=%t reasons=%v err=%v", older.Qualified, older.Reasons, err)
	}
	for _, c := range older.Coverage {
		r := c.RecommendationEvidence
		if len(r.Lifecycle) != 0 || r.RuntimeLayer == nil || r.RuntimeLayer.State != runtimeNone || r.Status != "missing" {
			t.Errorf("without lifecycle evidence %s/%s: lifecycle %d layer %+v status %s", c.ProjectID, c.Scope, len(r.Lifecycle), r.RuntimeLayer, r.Status)
		}
	}
}

// TestIntakeMovedEvaluationLayers: on node-ordering, whose evaluation moved to the recommended
// line, the one package action links to the runtime move and is dependent. Without the move, its
// evaluated line and the links, every action is independent. On node-floor the evaluation moved
// too, yet the fix admitted on the current floor stays independent: only Audit's prerequisite
// link stacks an action on the runtime layer.
func TestIntakeMovedEvaluationLayers(t *testing.T) {
	saved, id := agentIntakeBundle(t, "agent-intake", "node-ordering")
	var base struct {
		Current   string `json:"current"`
		Evaluated string `json:"evaluated"`
	}
	if err := json.Unmarshal(saved.assessments[id].Runtime, &base); err != nil || base.Evaluated == "" || base.Evaluated == base.Current {
		t.Fatalf("node-ordering evaluation did not move: %+v %v", base, err)
	}
	evidence := saved.recommendations(id, true)
	if evidence.Plan == nil || len(evidence.Plan.Actions) < 2 {
		t.Fatalf("plan %+v", evidence.Plan)
	}
	for _, a := range evidence.Plan.Actions[1:] {
		if a.Layer != layerDependent || a.Prerequisite != "runtime-upgrade" {
			t.Errorf("%s %s: layer %q prerequisite %q", a.Action, a.Package, a.Layer, a.Prerequisite)
		}
	}

	c := saved.assessments[id]
	var runtime map[string]any
	if err := json.Unmarshal(c.Runtime, &runtime); err != nil {
		t.Fatal(err)
	}
	delete(runtime, "evaluated")
	c.Runtime, _ = json.Marshal(runtime)
	plan := *c.Plan
	plan.Actions = nil
	for _, a := range c.Plan.Actions {
		if a.Action != "runtime-upgrade" {
			a.Basis, a.Prerequisite, a.PrerequisiteReason = "", "", ""
			plan.Actions = append(plan.Actions, a)
		}
	}
	c.Plan = &plan
	saved.assessments[id] = c
	unmoved := saved.recommendations(id, true)
	if unmoved.Plan == nil || len(unmoved.Plan.Actions) == 0 || slices.Contains(unmoved.Reasons, "plan_prerequisite_invalid") {
		t.Fatalf("unmoved plan %+v reasons %v", unmoved.Plan, unmoved.Reasons)
	}
	for _, a := range unmoved.Plan.Actions {
		if a.Layer != layerIndependent {
			t.Errorf("unmoved %s %s: layer %q", a.Action, a.Package, a.Layer)
		}
	}

	floor, id := agentIntakeBundle(t, "agent-intake", "node-floor")
	layers := map[string]string{}
	for _, a := range floor.recommendations(id, true).Plan.Actions {
		layers[a.Package] = a.Layer
	}
	if layers["node"] != layerRuntime || layers["zz-easy"] != layerIndependent || layers["zz-hard"] != layerDependent {
		t.Errorf("node-floor layers %v", layers)
	}
}

// eolNodeCollected captures the eol-node fixture with remediation facts and returns the capture
// of the all scope. nvmrc replaces the pin when set. Zero findings give Audit no plan, yet its
// baseline still records the evaluated line.
func eolNodeCollected(t *testing.T, nvmrc string) (*capture, string) {
	t.Helper()
	request := eolNodeRequest(t, nvmrc, "--remediation-facts")
	saved, err := loadCapture(request.Bundles[0])
	if err != nil {
		t.Fatal(err)
	}
	return saved, "npm:."
}

// TestRuntimeLayerBasis: the runtime layer state settles the newest-line versus stale-floor
// choice from the baseline's current_basis and measured releases. A runtime move exists when the
// plan holds a runtime-upgrade action or the baseline was evaluated on another line, and an eol
// row bound by an exact or line declaration in any environment requires the upgrade whatever
// the plan holds.
func TestRuntimeLayerBasis(t *testing.T) {
	// withRow adds one lifecycle row of another environment to the project.
	withRow := func(environment, status, governing string) func(*capture, string) {
		return func(saved *capture, id string) {
			row := map[string]any{"project": ".", "ecosystem": "npm", "runtime": "node", "environment": environment,
				"status": status, "governing": governing}
			raw, _ := json.Marshal(row)
			saved.lifecycle[id] = append(slices.Clone(saved.lifecycle[id]), raw)
		}
	}
	// withoutRuntimeAction drops the runtime-upgrade action and every link to it.
	withoutRuntimeAction := func(saved *capture, id string) {
		c := saved.assessments[id]
		plan := *c.Plan
		plan.Actions = nil
		for _, a := range c.Plan.Actions {
			if a.Action != "runtime-upgrade" {
				a.Basis, a.Prerequisite, a.PrerequisiteReason = "", "", ""
				plan.Actions = append(plan.Actions, a)
			}
		}
		c.Plan = &plan
		saved.assessments[id] = c
	}
	observedEOL := func(saved *capture, id string) {
		c := saved.assessments[id]
		var runtime map[string]any
		if err := json.Unmarshal(c.Runtime, &runtime); err != nil {
			t.Fatal(err)
		}
		runtime["observed"] = []any{map[string]any{"environment": "production", "version": "18.20.4", "line": "18",
			"status": "eol", "end": "2025-04-30", "end_precision": "day"}}
		c.Runtime, _ = json.Marshal(runtime)
		saved.assessments[id] = c
	}
	for _, tc := range []struct {
		name, state, basis string
		load               func(t *testing.T) (*capture, string)
		edit               func(*capture, string)
	}{
		{"node-floor", runtimeUnverified, "floor", func(t *testing.T) (*capture, string) {
			return agentIntakeBundle(t, "agent-intake", "node-floor")
		}, nil},
		{"node-floor-observed", runtimeFloorOnly, "floor", func(t *testing.T) (*capture, string) {
			return agentIntakeBundle(t, "agent-intake", "node-floor-observed")
		}, nil},
		{"node-floor-observed with a record 18.x eol", runtimeRequired, "floor", func(t *testing.T) (*capture, string) {
			return agentIntakeBundle(t, "agent-intake", "node-floor-observed")
		}, observedEOL},
		{"node-ordering", runtimeRequired, "exact", func(t *testing.T) (*capture, string) {
			return agentIntakeBundle(t, "agent-intake", "node-ordering")
		}, nil},
		{"python-eol-plan", runtimeRequired, "exact", func(t *testing.T) (*capture, string) {
			return agentIntakeBundle(t, "agent-intake", "python-eol-plan")
		}, nil},
		{"supported line with no move", runtimeNone, "exact", func(t *testing.T) (*capture, string) {
			return eolNodeCollected(t, "24.11.1")
		}, nil},
		// Zero findings: Audit writes no plan, so no runtime-upgrade action, for the eol pin.
		{"eol pin with zero findings, collected", runtimeRequired, "exact", func(t *testing.T) (*capture, string) {
			return eolNodeCollected(t, "")
		}, nil},
		{"eol pin with zero findings, without rows", runtimeRequired, "exact", func(t *testing.T) (*capture, string) {
			return eolNodeCollected(t, "")
		}, func(saved *capture, id string) { saved.lifecycle[id] = nil }},
		{"node-floor moved without a runtime action", runtimeUnverified, "floor", func(t *testing.T) (*capture, string) {
			return agentIntakeBundle(t, "agent-intake", "node-floor")
		}, withoutRuntimeAction},
		{"supported line with an eol pin in ci", runtimeRequired, "exact", func(t *testing.T) (*capture, string) {
			return eolNodeCollected(t, "24.11.1")
		}, withRow("ci", "eol", "exact")},
		{"supported line with an eol floor in ci", runtimeNone, "exact", func(t *testing.T) (*capture, string) {
			return eolNodeCollected(t, "24.11.1")
		}, withRow("ci", "eol", "floor")},
		{"supported line with an ending pin in ci", runtimeNone, "exact", func(t *testing.T) (*capture, string) {
			return eolNodeCollected(t, "24.11.1")
		}, withRow("ci", "ending", "exact")},
		{"supported line with an eol detector interpreter", runtimeNone, "exact", func(t *testing.T) (*capture, string) {
			return eolNodeCollected(t, "24.11.1")
		}, withRow("audit_tool", "eol", "exact")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			saved, id := tc.load(t)
			if tc.edit != nil {
				tc.edit(saved, id)
			}
			evidence := saved.recommendations(id, true)
			if evidence.RuntimeLayer == nil || evidence.RuntimeLayer.State != tc.state || evidence.RuntimeLayer.Basis != tc.basis {
				t.Fatalf("runtime layer %+v, want %s on %s; reasons %v", evidence.RuntimeLayer, tc.state, tc.basis, evidence.Reasons)
			}
			if compact(t, evidence.RuntimeLayer.Observed) == "" {
				t.Errorf("observed not copied: %+v", evidence.RuntimeLayer)
			}
			floor := strings.HasPrefix(tc.name, "node-floor")
			if slices.Contains(evidence.Reasons, "recommended_below_locked_minimum") != floor {
				t.Errorf("reasons %v", evidence.Reasons)
			}
		})
	}
}

// TestLockedMinimumIsAPlanningDecision: a recommended line below a locked package's minimum keeps
// the rows partial with review_gaps and names the limit, yet recommendations stay available, so
// the strict check does not hold on it alone.
func TestLockedMinimumIsAPlanningDecision(t *testing.T) {
	got, err := Inspect(lockedMinimumRequest(t))
	if err != nil || !got.Qualified || len(got.Coverage) != 2 {
		t.Fatalf("qualified=%t reasons=%v coverage=%d err=%v", got.Qualified, got.Reasons, len(got.Coverage), err)
	}
	for _, c := range got.Coverage {
		r := c.RecommendationEvidence
		if r.Status != "partial" || r.Recovery != "review_gaps" || !slices.Equal(r.Reasons, []string{limitBelowLockedMinimum}) {
			t.Errorf("%s/%s: evidence %s %s %v", c.ProjectID, c.Scope, r.Status, r.Recovery, r.Reasons)
		}
	}
	if !got.RecommendationsAvailable {
		t.Error("recommended_below_locked_minimum alone held recommendations_available")
	}
}

// TestRuntimeEvidenceMissingNeedsBothAbsent: runtime evidence is missing only when neither the
// companion baseline nor a lifecycle row exists; findings runtimes that differ from the replay
// fail intake.
func TestRuntimeEvidenceMissingNeedsBothAbsent(t *testing.T) {
	const id = "npm:."
	row := json.RawMessage(`{"project":".","ecosystem":"npm","runtime":"node","environment":"project","status":"unknown","governing":"floor"}`)
	for _, tc := range []struct {
		name          string
		runtime, rows bool
		missing       bool
		state         string
	}{
		{"both present", true, true, false, runtimeNone},
		{"companion runtime only", true, false, false, runtimeNone},
		{"lifecycle rows only", false, true, false, runtimeUnverified},
		{"both absent", false, false, true, runtimeNone},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := candidateAssessment{Status: "computed", Recommendations: []recommendation{}}
			if tc.runtime {
				c.Runtime = json.RawMessage(`{"runtime":"node","current_basis":"exact","observed":[]}`)
			}
			s := capture{
				evaluator:   11,
				projects:    map[string]*projectRun{id: {Outcome: "audited"}},
				reports:     map[string]*projectReport{id: {Ecosystem: "npm", Dir: ".", Status: "audited"}},
				assessments: map[string]candidateAssessment{id: c},
				lifecycle:   map[string][]json.RawMessage{},
			}
			if tc.rows {
				s.lifecycle[id] = []json.RawMessage{row}
			}
			r := s.recommendations(id, true)
			if slices.Contains(r.Reasons, "runtime_evidence_missing") != tc.missing {
				t.Errorf("reasons %v", r.Reasons)
			}
			if r.RuntimeLayer == nil || r.RuntimeLayer.State != tc.state {
				t.Errorf("runtime layer %+v", r.RuntimeLayer)
			}
		})
	}

	t.Run("replay mismatch", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", "..", "audit", "testdata", "agent-intake", "python-eol-plan"))); err != nil {
			t.Fatal(err)
		}
		// One row's status changes; the manifest's reference to findings.json follows it.
		name := filepath.Join(dir, findingsPath)
		original := fixtureFile(t, name)
		edited := bytes.Replace(original, []byte(`"status":"eol"`), []byte(`"status":"supported"`), 1)
		if bytes.Equal(original, edited) {
			t.Fatal("fixture lacks an eol row")
		}
		if err := os.WriteFile(name, edited, 0600); err != nil {
			t.Fatal(err)
		}
		run := filepath.Join(dir, manifestPath)
		if err := os.WriteFile(run, bytes.ReplaceAll(fixtureFile(t, run), []byte(digest(original)), []byte(digest(edited))), 0600); err != nil {
			t.Fatal(err)
		}
		bundle, err := diagnosticBundle(dir)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := loadCapture(bundle); err == nil || !strings.Contains(err.Error(), "lifecycle_replay_mismatch") {
			t.Fatalf("changed findings runtimes accepted: %v", err)
		}
	})
}

// refuseNetwork replaces http.DefaultTransport, for the test, with a clone whose dialer refuses
// and counts every connection. A clone keeps the *http.Transport type, so a client that clones
// the default transport, as Audit's registry client does, inherits the refusing dialer instead
// of failing its type assertion.
func refuseNetwork(t *testing.T) *atomic.Int64 {
	t.Helper()
	var requests atomic.Int64
	saved := http.DefaultTransport
	refusing := saved.(*http.Transport).Clone()
	refusing.Proxy = nil
	refusing.DialContext = func(_ context.Context, network, address string) (net.Conn, error) {
		requests.Add(1)
		return nil, errors.New("network refused in test: " + network + " " + address)
	}
	http.DefaultTransport = refusing
	t.Cleanup(func() { http.DefaultTransport = saved })
	return &requests
}

// treeDigests maps every file under dir to its SHA-256.
func treeDigests(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(name string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		out[name] = digest(fixtureFile(t, name))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestIntakeEvaluatorRecovery: a bundle from evaluator 10 passes intake through an offline
// reevaluated replay, reports its recommendations as missing with reevaluate_copy, and after
// the documented ingest --raw --reevaluate into a new folder reports evaluator 11 evidence.
// The source copy never changes and no request leaves the process.
func TestIntakeEvaluatorRecovery(t *testing.T) {
	requests := refuseNetwork(t)

	source := filepath.Join(t.TempDir(), "legacy10")
	if err := os.CopyFS(source, os.DirFS(filepath.Join("..", "..", "..", "audit", "testdata", "recommendations", "legacy10"))); err != nil {
		t.Fatal(err)
	}
	before := treeDigests(t, source)
	bundle, err := diagnosticBundle(source)
	if err != nil {
		t.Fatal(err)
	}
	old, err := loadCapture(bundle)
	if err != nil {
		t.Fatalf("intake refused the evaluator-10 bundle: %v", err)
	}
	if len(old.reports) != 1 {
		t.Fatalf("projects %d", len(old.reports))
	}
	for id := range old.reports {
		r := old.recommendations(id, true)
		if r.Status != "missing" || r.Recovery != "reevaluate_copy" || !slices.Equal(r.Reasons, []string{"candidate_evaluator_outdated:10"}) ||
			r.Recommendations != nil || r.Plan != nil || r.Runtime != nil {
			t.Errorf("outdated evidence %+v", r)
		}
		if associations, reasons := exactAssociations(id, old.reports[id], old.copies[id]); len(associations) == 0 && len(reasons) == 0 {
			t.Errorf("copy evidence lost: %v", reasons)
		}
	}

	// The documented recovery: reevaluate a private copy offline into a new folder, re-pin it
	// and read it again.
	migrated := filepath.Join(t.TempDir(), "migrated")
	var log bytes.Buffer
	if code := audit.Run([]string{"ingest", "--raw", filepath.Join(source, "raw"), "--reevaluate", "--out", migrated}, audit.Env{}, &log, &log); code != 0 && code != 1 {
		t.Fatalf("ingest --raw --reevaluate exited %d: %s", code, log.String())
	}
	bundle, err = diagnosticBundle(migrated)
	if err != nil {
		t.Fatal(err)
	}
	recovered, err := loadCapture(bundle)
	if err != nil {
		t.Fatalf("intake refused the reevaluated bundle: %v", err)
	}
	for id := range recovered.reports {
		r := recovered.recommendations(id, true)
		if r.Evaluator != 11 || (r.Status != "available" && r.Status != "partial") || slices.ContainsFunc(r.Reasons, func(s string) bool {
			return strings.HasPrefix(s, "candidate_evaluator_outdated")
		}) {
			t.Errorf("recovered evidence %+v", r)
		}
	}
	if after := treeDigests(t, source); !maps.Equal(before, after) {
		t.Error("intake or recovery changed the source copy")
	}
	if n := requests.Load(); n != 0 {
		t.Errorf("%d network requests", n)
	}
}

// nodeFloorCompanion copies the node-floor bundle and rewrites its companion and manifest through
// edit. The companion digest in findings.json and raw/run.json, and the findings digest in
// raw/run.json, follow the edit.
func nodeFloorCompanion(t *testing.T, edit func(companion, manifest []byte) ([]byte, []byte)) Bundle {
	t.Helper()
	source := filepath.Join(t.TempDir(), "node-floor")
	if err := os.CopyFS(source, os.DirFS(filepath.Join("..", "..", "..", "audit", "testdata", "agent-intake", "node-floor"))); err != nil {
		t.Fatal(err)
	}
	companion, report, run := filepath.Join(source, companionPath), filepath.Join(source, findingsPath), filepath.Join(source, manifestPath)
	before, original := fixtureFile(t, companion), fixtureFile(t, report)
	after, manifest := edit(before, fixtureFile(t, run))
	if bytes.Equal(before, after) {
		t.Fatal("the edit left the companion unchanged")
	}
	edited := bytes.ReplaceAll(original, []byte(digest(before)), []byte(digest(after)))
	manifest = bytes.ReplaceAll(manifest, []byte(digest(before)), []byte(digest(after)))
	manifest = bytes.ReplaceAll(manifest, []byte(digest(original)), []byte(digest(edited)))
	for name, data := range map[string][]byte{companion: after, report: edited, run: manifest} {
		if err := os.WriteFile(name, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	bundle, err := diagnosticBundle(source)
	if err != nil {
		t.Fatal(err)
	}
	return bundle
}

// TestIntakeNewerEvaluator: a bundle from a newer candidate evaluator than this build's is never
// sent down the reevaluate_copy path, which would downgrade its evaluation. Its projects report
// candidate_evaluator_newer with recovery recapture, for a matching Audit build. A companion
// changed under the same evaluator still fails intake: the reevaluated replay verifies only a
// bundle from another evaluator.
func TestIntakeNewerEvaluator(t *testing.T) {
	bundle := nodeFloorCompanion(t, func(companion, manifest []byte) ([]byte, []byte) {
		return bytes.Replace(companion, []byte(`"candidate_evaluation_version":11`), []byte(`"candidate_evaluation_version":12`), 1),
			bytes.Replace(manifest, []byte(`"candidate_evaluation_version": 11`), []byte(`"candidate_evaluation_version": 12`), 1)
	})
	saved, err := loadCapture(bundle)
	if err != nil {
		t.Fatalf("intake refused the evaluator-12 bundle: %v", err)
	}
	if len(saved.reports) != 1 {
		t.Fatalf("projects %d", len(saved.reports))
	}
	for id := range saved.reports {
		r := saved.recommendations(id, true)
		if r.Status != "missing" || r.Recovery != "recapture" || !slices.Equal(r.Reasons, []string{"candidate_evaluator_newer:12"}) ||
			r.Recommendations != nil || r.Plan != nil || r.Runtime != nil {
			t.Errorf("newer evidence %+v", r)
		}
	}

	tampered := nodeFloorCompanion(t, func(companion, manifest []byte) ([]byte, []byte) {
		return bytes.Replace(companion, []byte(`"target":"1.0.1"`), []byte(`"target":"1.0.2"`), 1), manifest
	})
	if _, err := loadCapture(tampered); err == nil {
		t.Fatal("intake accepted a changed companion under the same evaluator")
	}
}
