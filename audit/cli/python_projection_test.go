package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/report"
)

// pythonFixtureRegistry serves a runtime fixture's local PyPI documents from registry/pypi:
// <name>.json for the release list and <name>/<version>.json for one release. A missing
// document is a 404; status, when set, answers chosen paths with another code; any other host
// fails the test.
func pythonFixtureRegistry(t *testing.T, fixture string, status map[string]int) adviceTransport {
	dir := filepath.Join("..", "testdata", "runtime", fixture, "registry", "pypi")
	return func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "pypi.org" {
			t.Errorf("unexpected request: %s", req.URL)
			return nil, errors.New("refused")
		}
		path := strings.TrimSuffix(strings.TrimPrefix(req.URL.Path, "/pypi/"), "/json")
		if code := status[path]; code != 0 {
			return &http.Response{StatusCode: code, Body: http.NoBody}, nil
		}
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(path)+".json"))
		if err != nil {
			return &http.Response{StatusCode: 404, Body: http.NoBody}, nil
		}
		return releaseReply(data)
	}
}

// pythonFixtureRun ingests a Python runtime fixture's uv.lock (or, when the edited clone has
// none, its poetry.lock) with its saved OSV results, and a Pipfile.lock beside it with none,
// with remediation facts at lifecycleTime, after edit changes the clone.
func pythonFixtureRun(t *testing.T, fixture string, registry adviceTransport, edit func(target string)) string {
	t.Helper()
	fakeTools(t)
	target := runtimeFixtureTarget(t, fixture, edit)
	osv := filepath.Join(t.TempDir(), "osv-python.json")
	put(t, osv, get(t, filepath.Join(target, "osv-python.json")))
	if err := os.Remove(filepath.Join(target, "osv-python.json")); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "out")
	env := lifecycleEnv()
	env.publicPyPIDefaults = func(string) bool { return true }
	env.advisoryTransport, env.packageTransport = adviceTransport(noAdvisoryLookup), registry
	lock := "uv.lock"
	if _, err := os.Stat(filepath.Join(target, lock)); err != nil {
		lock = "poetry.lock"
	}
	args := []string{"ingest", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts",
		"--osv-python", ".::" + lock + "=" + osv}
	if _, err := os.Stat(filepath.Join(target, "Pipfile.lock")); err == nil {
		// A Pipfile.lock beside the uv.lock is audited too; its saved results report nothing.
		empty := filepath.Join(t.TempDir(), "pipfile.json")
		put(t, empty, []byte(`{"results":[]}`))
		args = append(args, "--osv-python", ".::Pipfile.lock="+empty)
	}
	expect(t, 0, env, args...)
	return out
}

// withPythonFiles writes the given files into a fixture clone; an empty content removes one.
func withPythonFiles(t *testing.T, files map[string]string) func(string) {
	return func(target string) {
		for name, content := range files {
			if content == "" {
				if err := os.Remove(filepath.Join(target, name)); err != nil {
					t.Fatal(err)
				}
				continue
			}
			put(t, filepath.Join(target, name), []byte(content))
		}
	}
}

func pipfileLockOn(version string) string {
	return `{"_meta":{"pipfile-spec":6,"requires":{"python_full_version":"` + version + `"},` +
		`"sources":[{"name":"pypi","url":"https://pypi.org/simple","verify_ssl":true}]},"default":{},"develop":{}}`
}

// TestPythonCurrentBinding: a .python-version governs, then a lock record, then the project
// floor as written; a local and a lock value on different lines leave Python unbound.
func TestPythonCurrentBinding(t *testing.T) {
	parallel(t)
	manifest := func(spec string) string {
		return "[project]\nname = \"zz-app\"\nversion = \"0.1.0\"\nrequires-python = \"" + spec +
			"\"\ndependencies = [\"zz-tool>=1.0.0\", \"zz-web>=1.0.0\"]\n"
	}
	for _, tc := range []struct {
		name                          string
		files                         map[string]string
		current, basis, source, limit string
	}{
		{"exact local", nil, "3.9.18", "exact", ".python-version", ""},
		{"patch floor", map[string]string{".python-version": "", "pyproject.toml": manifest(">=3.9.2")}, "3.9.2", "floor", "requires-python", ""},
		{"minor floor", map[string]string{".python-version": "", "pyproject.toml": manifest(">=3.9")}, "3.9", "floor", "requires-python", ""},
		{"range floor", map[string]string{".python-version": "", "pyproject.toml": manifest(">3.9,<4")}, "3.9", "floor", "requires-python", ""},
		{"local line wins over lock on its line", map[string]string{".python-version": "3.12\n", "Pipfile.lock": pipfileLockOn("3.12.7")},
			"3.12", "line", ".python-version", ""},
		{"lock exact", map[string]string{".python-version": "", "Pipfile.lock": pipfileLockOn("3.12.7")}, "3.12.7", "exact", "Pipfile.lock", ""},
		{"local and lock conflict", map[string]string{".python-version": "3.11.9\n", "Pipfile.lock": pipfileLockOn("3.12.7")},
			"", "unbound", "unbound", "python_current_conflict:3.11.9|3.12.7"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil), withPythonFiles(t, tc.files))
			base := baselineOf(t, out)
			if base.Current != tc.current || base.CurrentBasis != tc.basis || base.CurrentSource != tc.source ||
				(tc.limit != "") != slices.Contains(base.Limits, tc.limit) || base.Evaluated != base.Current {
				t.Errorf("current %q basis %q source %q evaluated %q limits %v, want %q %q %q %q",
					base.Current, base.CurrentBasis, base.CurrentSource, base.Evaluated, base.Limits, tc.current, tc.basis, tc.source, tc.limit)
			}
		})
	}
}

// pythonCurrentView compares the current package assessment independently of runtime policy.
func pythonCurrentView(t *testing.T, doc map[string]any) []byte {
	t.Helper()
	delete(doc, "schema")
	candidates, _ := doc["candidates"].([]any)
	for _, c := range candidates {
		entry := c.(map[string]any)
		delete(entry, "plan")
		delete(entry, "runtime")
	}
	data, err := json.MarshalIndent(doc, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	return append(data, '\n')
}

// checkPythonBase compares the current view with the one recorded at the slice base.
func checkPythonBase(t *testing.T, name, out string) {
	t.Helper()
	golden := filepath.Join("..", "testdata", "runtime", "ordering", name+".base.json")
	var base map[string]any
	if err := json.Unmarshal(get(t, golden), &base); err != nil {
		t.Fatal(err)
	}
	if got := pythonCurrentView(t, companionDocument(t, out)); !bytes.Equal(got, pythonCurrentView(t, base)) {
		t.Errorf("%s current assessment differs from the slice base:\n%s", name, got)
	}
}

// projectionOf returns the companion's one Python candidate entry and its projection.
func projectionOf(t *testing.T, out string) (facts.ProjectCandidates, facts.RuntimeProjection) {
	t.Helper()
	candidates := readRecommendationCompanion(t, out).Candidates
	if len(candidates) != 1 || candidates[0].Runtime == nil || len(candidates[0].Runtime.Projections) != 1 {
		t.Fatalf("expected one projected Python baseline: %+v", candidates)
	}
	return candidates[0], candidates[0].Runtime.Projections[0]
}

// changeFor returns the projection change of the current recommendation whose controller is name.
func changeFor(t *testing.T, entry facts.ProjectCandidates, p facts.RuntimeProjection, name string) (facts.Recommendation, facts.ProjectionChange) {
	t.Helper()
	for _, r := range *entry.Recommendations {
		if r.Controller.Name != name {
			continue
		}
		for _, change := range p.Changes {
			if change.Recommendation == r.ID {
				return r, change
			}
		}
		t.Fatalf("no change for %s in %+v", name, p.Changes)
	}
	t.Fatalf("no recommendation for %s", name)
	return facts.Recommendation{}, facts.ProjectionChange{}
}

// TestPythonProjectionPlan: an end-of-life Python line puts the runtime move first; a fix that
// needs the newer line is appended as a projected action behind it. The fallback records a
// blocker for the fix needing a newer line. The current assessment is unchanged, and raw
// replay reproduces the projection with no request.
func TestPythonProjectionPlan(t *testing.T) {
	parallel(t)
	out := pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil), nil)
	checkPythonBase(t, "python-eol-plan", out)
	entry, p := projectionOf(t, out)
	base := entry.Runtime
	if base.Current != "3.9.18" || base.CurrentBasis != "exact" || base.CurrentStatus != "eol" || base.Evaluated != "3.9.18" ||
		base.Recommended != "3.15.x" {
		t.Errorf("baseline %+v", base)
	}
	if p.Line != "3.15" || p.Tested != (facts.ProjectionTested{Kind: "range", Admitted: ">=3.15,<3.16"}) || p.Status != "conditional" {
		t.Errorf("projection %+v", p)
	}
	web, webChange := changeFor(t, entry, p, "zz-web")
	if webChange.Projected != (facts.ProjectionOutcome{Status: "conditional", Target: "2.0.0"}) || webChange.Current.Status == "candidate-found" {
		t.Errorf("zz-web change %+v", webChange)
	}
	tool, targetChange := changeFor(t, entry, p, "zz-tool")
	if targetChange.Projected != (facts.ProjectionOutcome{Status: "conditional", Target: "3.0.0"}) {
		t.Errorf("zz-tool target change %+v", targetChange)
	}
	fallback := fallbackProjection(t, entry)
	_, toolChange := changeFor(t, entry, fallback, "zz-tool")
	if toolChange.Projected != (facts.ProjectionOutcome{Status: "blocked", Target: "3.0.0", Reason: "requires_newer_than_recommended:3.13"}) {
		t.Errorf("zz-tool change %+v", toolChange)
	}
	wantBlocker := facts.ProjectionBlocker{Kind: "candidate_requires_python", Package: "zz-tool", Version: "3.0.0", File: "pyproject.toml", Requires: ">=3.13"}
	if len(p.Blockers) != 0 || !slices.Equal(fallback.Blockers, []facts.ProjectionBlocker{wantBlocker}) {
		t.Errorf("target blockers %+v, fallback blockers %+v", p.Blockers, fallback.Blockers)
	}
	actions := entry.Plan.Actions
	if len(actions) != 4 {
		t.Fatalf("plan actions %+v", actions)
	}
	if first := actions[0]; first.Action != "runtime-upgrade" || first.Package != "python" || first.Target != "3.15.x" ||
		first.Current != "3.9.18" || first.Basis != "" || first.Prerequisite != "" {
		t.Errorf("runtime action %+v", first)
	}
	// The fix whose release declares no Requires-Python is eligible now: it follows the runtime
	// action as judged on the current environment, with no basis and no prerequisite, and the
	// projection records no change for it.
	easy, easyRec := actions[1], (*entry.Recommendations)[0]
	if easy.Package != "zz-easy" || easy.Target != "1.0.1" || easy.Basis != "" || easy.Prerequisite != "" || easy.PrerequisiteReason != "" ||
		easyRec.Controller.Name != "zz-easy" || easyRec.Eligibility != "eligible" || !slices.Equal(easy.Recommendations, []string{easyRec.ID}) {
		t.Errorf("current action %+v of %+v", easy, easyRec)
	}
	if slices.ContainsFunc(p.Changes, func(c facts.ProjectionChange) bool { return c.Recommendation == easyRec.ID }) {
		t.Errorf("an unchanged current recommendation is listed: %+v", p.Changes)
	}
	if projected := actions[2]; projected.Package != "zz-tool" || projected.Target != "3.0.0" ||
		projected.Basis != "projected" || projected.Prerequisite != "runtime-upgrade" ||
		!slices.Equal(projected.Recommendations, []string{tool.ID}) {
		t.Errorf("zz-tool projected action %+v", projected)
	}
	last := actions[3]
	if last.Package != "zz-web" || last.Target != "2.0.0" || last.Basis != "projected" || last.Prerequisite != "runtime-upgrade" ||
		!slices.Equal(last.Recommendations, []string{web.ID}) {
		t.Errorf("projected action %+v", last)
	}
	if !slices.ContainsFunc(web.Remaining, func(c facts.RecommendationCopy) bool { return slices.Equal(c.AdvisoryIDs, []string{"ZZ-2026-WEB"}) }) {
		t.Errorf("zz-web keeps its advisory: %+v", web.Remaining)
	}
	replay := filepath.Join(t.TempDir(), "replay")
	expect(t, 0, replayEnv(t, lifecycleTime), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	if !bytes.Equal(get(t, filepath.Join(out, companionName)), get(t, filepath.Join(replay, companionName))) {
		t.Error("raw replay changed the companion")
	}
}

func fallbackProjection(t *testing.T, entry facts.ProjectCandidates) facts.RuntimeProjection {
	t.Helper()
	fallback := entry.Runtime.Fallback
	if fallback == nil || fallback.Projection == nil || fallback.Projection.Line != "3.12" {
		t.Fatalf("want Python 3.12 fallback projection, got %+v", fallback)
	}
	return *fallback.Projection
}

// pythonVersionFields lists the Python version values a baseline, its projection and the
// runtime action hold.
func pythonVersionFields(entry facts.ProjectCandidates) []string {
	base := entry.Runtime
	fields := []string{base.Current, base.Evaluated, base.Recommended}
	for _, p := range base.Projections {
		fields = append(fields, p.Line, p.Tested.Admitted)
		for _, b := range p.Blockers {
			fields = append(fields, b.Requires)
		}
		for _, c := range p.Changes {
			fields = append(fields, c.Projected.Reason)
		}
	}
	if entry.Plan != nil {
		for _, a := range entry.Plan.Actions {
			if a.Action == "runtime-upgrade" {
				fields = append(fields, a.Current, a.Target)
			}
		}
	}
	return fields
}

// paddedPatch matches a release written with an invented .0 patch, such as 3.9.0.
var paddedPatch = regexp.MustCompile(`(^|[^0-9.])[0-9]+\.[0-9]+\.0($|[^0-9.])`)

// TestPythonNoInventedPatch: no Python baseline, projection or runtime action field holds an
// invented .99999 ceiling or a padded .0 patch, whether the line is bound exactly, by a floor or
// not at all.
func TestPythonNoInventedPatch(t *testing.T) {
	parallel(t)
	floor := "[project]\nname = \"zz-app\"\nversion = \"0.1.0\"\nrequires-python = \">=3.9\"\ndependencies = [\"zz-tool>=1.0.0\", \"zz-web>=1.0.0\"]\n"
	unbound := "[project]\nname = \"zz-app\"\nversion = \"0.1.0\"\ndependencies = [\"zz-tool>=1.0.0\", \"zz-web>=1.0.0\"]\n"
	for _, tc := range []struct {
		name  string
		files map[string]string
		basis string
	}{
		{"exact", nil, "exact"},
		{"floor", map[string]string{".python-version": "", "pyproject.toml": floor}, "floor"},
		{"unbound", map[string]string{".python-version": "", "pyproject.toml": unbound}, "unbound"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil), withPythonFiles(t, tc.files))
			entry, _ := projectionOf(t, out)
			if entry.Runtime.CurrentBasis != tc.basis {
				t.Errorf("basis %q, want %q", entry.Runtime.CurrentBasis, tc.basis)
			}
			for _, field := range pythonVersionFields(entry) {
				if strings.Contains(field, ".99999") || paddedPatch.MatchString(field) {
					t.Errorf("invented patch in %q", field)
				}
			}
		})
	}
}

// TestPythonProjectionPartialProvider: a registry failure for one candidate leaves that change
// unknown with metadata_unavailable and appends no action for it; the other change is kept and
// the finding stays.
func TestPythonProjectionPartialProvider(t *testing.T) {
	parallel(t)
	registry := pythonFixtureRegistry(t, "python-eol-plan", map[string]int{"zz-web/2.0.0": 500})
	out := pythonFixtureRun(t, "python-eol-plan", registry, nil)
	entry, p := projectionOf(t, out)
	web, webChange := changeFor(t, entry, p, "zz-web")
	if webChange.Projected != (facts.ProjectionOutcome{Status: "unknown", Target: "2.0.0", Reason: "metadata_unavailable"}) {
		t.Errorf("zz-web change %+v", webChange)
	}
	// The projected pass's own reason for the unread release is kept beside the limit.
	if !slices.Equal(p.Limits, []string{"child_routes_unverified", "metadata_unavailable:zz-web"}) {
		t.Errorf("limits %+v", p.Limits)
	}
	_, toolChange := changeFor(t, entry, fallbackProjection(t, entry), "zz-tool")
	if toolChange.Projected != (facts.ProjectionOutcome{Status: "blocked", Target: "3.0.0", Reason: "requires_newer_than_recommended:3.13"}) {
		t.Errorf("zz-tool fallback change %+v", toolChange)
	}
	if len(entry.Plan.Actions) != 3 || entry.Plan.Actions[0].Action != "runtime-upgrade" ||
		entry.Plan.Actions[1].Package != "zz-easy" || entry.Plan.Actions[2].Package != "zz-tool" {
		t.Errorf("plan actions %+v", entry.Plan.Actions)
	}
	if !slices.ContainsFunc(web.Remaining, func(c facts.RecommendationCopy) bool { return c.Name == "zz-web" }) {
		t.Errorf("the zz-web finding was cleared: %+v", web.Remaining)
	}
	if p.Status == "compatible" {
		t.Errorf("status %s", p.Status)
	}
}

// TestPythonProjectionMarkers: on the projected line, Requires-Python and markers are evaluated
// over the whole line. A patch-only minimum is patch dependent, an excluded minor blocks, a
// locked release capped below the line blocks and asks for uv.lock regeneration, marker edges
// that the line excludes are removed with their group and affected flag, an extra group is not
// evaluated, missing metadata is unknown, and implementation and platform markers stay open. The
// Pipfile.lock bound to 3.9.18 is still evaluated on 3.12. Raw replay reproduces it.
func TestPythonProjectionMarkers(t *testing.T) {
	parallel(t)
	out := pythonFixtureRun(t, "python-markers", pythonFixtureRegistry(t, "python-markers", nil), nil)
	entry, target := projectionOf(t, out)
	if target.Line != "3.15" || !slices.Contains(entry.Runtime.Limits, "projection_blocked:3.14") {
		t.Errorf("target %s, limits %v", target.Line, entry.Runtime.Limits)
	}
	p := fallbackProjection(t, entry)
	outcomes := map[string]facts.ProjectionOutcome{}
	for _, name := range []string{"zz-patch", "zz-minor", "zz-gone"} {
		_, change := changeFor(t, entry, p, name)
		outcomes[name] = change.Projected
	}
	want := map[string]facts.ProjectionOutcome{
		"zz-patch": {Status: "conditional", Target: "1.1.0", Reason: "patch_dependent"},
		"zz-minor": {Status: "blocked", Target: "2.0.0", Reason: "excludes_recommended:!=3.12.*"},
		"zz-gone":  {Status: "unknown", Target: "2.0.0", Reason: "metadata_unavailable"},
	}
	for name, outcome := range want {
		if outcomes[name] != outcome {
			t.Errorf("%s: %+v, want %+v", name, outcomes[name], outcome)
		}
	}
	for _, blocker := range []facts.ProjectionBlocker{
		{Kind: "candidate_requires_python", Package: "zz-minor", Version: "2.0.0", File: "pyproject.toml", Requires: "!=3.12.*"},
		{Kind: "locked_release_requires_python", Package: "zz-capped", Version: "1.0.0", File: "uv.lock", Requires: "<3.12"},
		{Kind: "lock_requires_python", File: "Pipfile.lock", Requires: "==3.9.18"},
	} {
		if !slices.Contains(p.Blockers, blocker) {
			t.Errorf("missing blocker %+v in %+v", blocker, p.Blockers)
		}
	}
	for _, regeneration := range []facts.ProjectionRegeneration{
		{File: "uv.lock", Reason: "lock_requires_python_excludes"},
		{File: "uv.lock", Reason: "marker_edges_changed"},
		{File: "Pipfile.lock", Reason: "lock_requires_python_excludes"},
	} {
		if !slices.Contains(p.Regeneration, regeneration) {
			t.Errorf("missing regeneration %+v in %+v", regeneration, p.Regeneration)
		}
	}
	backport := facts.ProjectionEdge{From: "pyproject.toml", To: "uv.lock#zz-backport@1.0.0:2", Marker: "python_version < '3.11'",
		Change: "removed", Locked: true, Affected: true, Group: "default"}
	lint := facts.ProjectionEdge{From: "pyproject.toml", To: "uv.lock#zz-lint@1.0.0:6", Marker: "python_version < '3.12'",
		Change: "removed", Locked: true, Affected: false, Group: "lint"}
	// The Pipfile.lock entry its interpreter selects is removed on the line, from the lock itself.
	pipold := facts.ProjectionEdge{From: "Pipfile.lock", To: "Pipfile.lock#zz-pipold@1.0.0:default", Marker: "python_version < '3.10'",
		Change: "removed", Locked: true, Group: "default"}
	if !slices.Contains(p.Regeneration, facts.ProjectionRegeneration{File: "Pipfile.lock", Reason: "marker_edges_changed"}) {
		t.Errorf("Pipfile.lock regeneration missing in %+v", p.Regeneration)
	}
	for _, edge := range []facts.ProjectionEdge{backport, lint, pipold} {
		if !slices.Contains(p.Edges, edge) {
			t.Errorf("missing edge %+v in %+v", edge, p.Edges)
		}
		// The lock's copy of a root declaration is the same dependency: it is listed once.
		if n := len(slices.DeleteFunc(slices.Clone(p.Edges), func(e facts.ProjectionEdge) bool {
			return e.To != edge.To || e.Change != edge.Change
		})); n != 1 {
			t.Errorf("%s %s listed %d times in %+v", edge.To, edge.Change, n, p.Edges)
		}
	}
	for _, limit := range []string{"group_not_evaluated:docs", "implementation_unknown", "marker_unbound:sys_platform",
		"metadata_unavailable:zz-gone", "patch_dependent"} {
		if !slices.Contains(p.Limits, limit) {
			t.Errorf("missing limit %s in %v", limit, p.Limits)
		}
	}
	if p.Status != "conditional" {
		t.Errorf("status %s", p.Status)
	}
	// The removed affected copy still counts: the projection never changes the findings.
	findings, err := report.ReadFindings(get(t, filepath.Join(out, "findings.json")))
	if err != nil {
		t.Fatal(err)
	}
	if counts := findings.Projects[0].Counts; counts.Advisories() != 4 || counts.Libraries != 4 {
		t.Errorf("counts %+v", counts)
	}
	replay := filepath.Join(t.TempDir(), "replay")
	expect(t, 0, replayEnv(t, lifecycleTime), "ingest", "--raw", filepath.Join(out, "raw"), "--out", replay)
	if !bytes.Equal(get(t, filepath.Join(out, companionName)), get(t, filepath.Join(replay, companionName))) {
		t.Error("raw replay changed the companion")
	}
}

// TestPythonProjectionPoetryRequiresPython: a Poetry project's own python constraint and its
// lock's python-versions, read from the lifecycle capture in Poetry's syntax, block a line
// they exclude, and the lock must be regenerated.
func TestPythonProjectionPoetryRequiresPython(t *testing.T) {
	parallel(t)
	manifest := "[tool.poetry]\nname = \"zz-app\"\nversion = \"0.1.0\"\n\n[tool.poetry.dependencies]\n" +
		"python = \"~3.9\"\nzz-tool = \">=1.0.0\"\nzz-web = \">=1.0.0\"\n"
	lock := "[[package]]\nname = \"zz-tool\"\nversion = \"1.0.0\"\noptional = false\npython-versions = \"*\"\n" +
		"groups = [\"main\"]\nfiles = []\n\n[[package]]\nname = \"zz-web\"\nversion = \"1.0.0\"\noptional = false\n" +
		"python-versions = \"*\"\ngroups = [\"main\"]\nfiles = []\n\n[metadata]\nlock-version = \"2.1\"\n" +
		"python-versions = \"~3.9\"\ncontent-hash = \"0\"\n"
	edit := withPythonFiles(t, map[string]string{"uv.lock": "", "pyproject.toml": manifest, "poetry.lock": lock})
	out := pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil), edit)
	_, p := projectionOf(t, out)
	for _, blocker := range []facts.ProjectionBlocker{
		{Kind: "project_requires_python", File: "pyproject.toml", Requires: ">=3.9,<3.10"},
		{Kind: "lock_requires_python", File: "poetry.lock", Requires: ">=3.9,<3.10"},
	} {
		if !slices.Contains(p.Blockers, blocker) {
			t.Errorf("missing blocker %+v in %+v", blocker, p.Blockers)
		}
	}
	if !slices.Contains(p.Regeneration, facts.ProjectionRegeneration{File: "poetry.lock", Reason: "lock_requires_python_excludes"}) {
		t.Errorf("regeneration %+v", p.Regeneration)
	}
	if p.Status != "blocked" || p.Tested.Admitted != "" {
		t.Errorf("status %s, admitted %q", p.Status, p.Tested.Admitted)
	}
}

// TestPythonProjectionExtraNeverClears: a dependency requested with an extra stays undecided,
// because extras are not bound, so the projection lists it as unknown with extras_unbound and
// is never compatible behind it, even when the extra's own dependency is affected and unreached.
func TestPythonProjectionExtraNeverClears(t *testing.T) {
	parallel(t)
	manifest := "[project]\nname = \"zz-app\"\nversion = \"0.1.0\"\nrequires-python = \">=3.9\"\n" +
		"dependencies = [\"zz-fast[speed]>=1.0.0\", \"zz-web>=1.0.0\"]\n"
	lock := "version = 1\nrevision = 3\nrequires-python = \">=3.9\"\n\n[[package]]\nname = \"zz-app\"\nversion = \"0.1.0\"\n" +
		"source = { virtual = \".\" }\ndependencies = [{ name = \"zz-fast\", extra = [\"speed\"] }, { name = \"zz-web\" }]\n\n" +
		"[package.metadata]\nrequires-dist = [{ name = \"zz-fast\", extras = [\"speed\"], specifier = \">=1.0.0\" }, " +
		"{ name = \"zz-web\", specifier = \">=1.0.0\" }]\n\n[[package]]\nname = \"zz-fast\"\nversion = \"1.0.0\"\n" +
		"source = { registry = \"https://pypi.org/simple\" }\n\n[package.optional-dependencies]\n" +
		"speed = [{ name = \"zz-tool\", marker = \"python_full_version >= '3.12'\" }]\n\n[[package]]\nname = \"zz-tool\"\n" +
		"version = \"1.0.0\"\nsource = { registry = \"https://pypi.org/simple\" }\n\n[[package]]\nname = \"zz-web\"\n" +
		"version = \"1.0.0\"\nsource = { registry = \"https://pypi.org/simple\" }\n"
	edit := withPythonFiles(t, map[string]string{"pyproject.toml": manifest, "uv.lock": lock})
	out := pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil), edit)
	_, p := projectionOf(t, out)
	if !slices.Contains(p.Limits, "extras_unbound:zz-fast") {
		t.Errorf("limits %v", p.Limits)
	}
	if !slices.ContainsFunc(p.Edges, func(e facts.ProjectionEdge) bool {
		return e.From == "pyproject.toml" && strings.HasPrefix(e.To, "uv.lock#zz-fast@1.0.0") && e.Change == "unknown" && e.Locked
	}) {
		t.Errorf("edges %+v", p.Edges)
	}
	if p.Status == "compatible" {
		t.Errorf("status %s", p.Status)
	}
}

// TestPythonProjectionActivatedKeepsAdvisory: a fix the line makes reachable through a marker
// is appended with the current recommendation of its affected copy, so the action keeps the
// original advisory, and the change is recorded. No appended action is ever unlinked.
func TestPythonProjectionActivatedKeepsAdvisory(t *testing.T) {
	parallel(t)
	manifest := "[project]\nname = \"zz-app\"\nversion = \"0.1.0\"\nrequires-python = \">=3.9\"\n" +
		"dependencies = [\"zz-tool>=1.0.0\", \"zz-web>=1.0.0; python_full_version >= '3.10'\"]\n"
	lock := "version = 1\nrevision = 3\nrequires-python = \">=3.9\"\n\n[[package]]\nname = \"zz-app\"\nversion = \"0.1.0\"\n" +
		"source = { virtual = \".\" }\ndependencies = [{ name = \"zz-tool\" }, { name = \"zz-web\", marker = \"python_full_version >= '3.10'\" }]\n\n" +
		"[package.metadata]\nrequires-dist = [{ name = \"zz-tool\", specifier = \">=1.0.0\" }, " +
		"{ name = \"zz-web\", marker = \"python_full_version >= '3.10'\", specifier = \">=1.0.0\" }]\n\n" +
		"[[package]]\nname = \"zz-tool\"\nversion = \"1.0.0\"\nsource = { registry = \"https://pypi.org/simple\" }\n\n" +
		"[[package]]\nname = \"zz-web\"\nversion = \"1.0.0\"\nsource = { registry = \"https://pypi.org/simple\" }\n"
	edit := withPythonFiles(t, map[string]string{"pyproject.toml": manifest, "uv.lock": lock})
	out := pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil), edit)
	entry, p := projectionOf(t, out)
	for _, a := range entry.Plan.Actions {
		if a.Basis == "projected" && len(a.Recommendations) == 0 {
			t.Errorf("unlinked projected action %+v", a)
		}
	}
	web := slices.IndexFunc(entry.Plan.Actions, func(a facts.PlanAction) bool { return a.Package == "zz-web" })
	if web < 0 {
		t.Fatalf("zz-web not appended: %+v", entry.Plan.Actions)
	}
	action := entry.Plan.Actions[web]
	if action.Target != "2.0.0" || action.Basis != "projected" || len(action.Recommendations) != 1 {
		t.Fatalf("zz-web action %+v", action)
	}
	// The current graph never reached zz-web, so no current recommendation exists: the change
	// names the projected one, from absent, with the copy's original advisory.
	if slices.ContainsFunc(*entry.Recommendations, func(r facts.Recommendation) bool { return r.Controller.Name == "zz-web" }) {
		t.Fatalf("fixture premise: a current zz-web recommendation exists")
	}
	want := facts.ProjectionChange{Recommendation: action.Recommendations[0], Current: facts.ProjectionOutcome{Status: "absent"},
		Projected: facts.ProjectionOutcome{Status: "conditional", Target: "2.0.0"}, AdvisoryIDs: []string{"ZZ-2026-WEB"}}
	if !slices.ContainsFunc(p.Changes, func(c facts.ProjectionChange) bool {
		return c.Recommendation == want.Recommendation && c.Current == want.Current && c.Projected == want.Projected &&
			slices.Equal(c.AdvisoryIDs, want.AdvisoryIDs)
	}) {
		t.Errorf("no change %+v in %+v", want, p.Changes)
	}
}

// TestPythonProjectionGraphUnavailable: an input whose graph cannot be built on the line is
// named in the limits, and a projection that could judge no recommendation is unknown, never
// conditional.
func TestPythonProjectionGraphUnavailable(t *testing.T) {
	parallel(t)
	t.Run("one input", func(t *testing.T) {
		pipfile := `{"_meta":{"pipfile-spec":5,"requires":{"python_full_version":"3.9.18"}},"default":{},"develop":{}}`
		out := pythonFixtureRun(t, "python-markers", pythonFixtureRegistry(t, "python-markers", nil),
			withPythonFiles(t, map[string]string{"Pipfile.lock": pipfile}))
		_, p := projectionOf(t, out)
		if !slices.Contains(p.Limits, "projected_graph_unavailable:Pipfile.lock") || p.Status != "conditional" {
			t.Errorf("status %s limits %v", p.Status, p.Limits)
		}
	})
	t.Run("nothing judged", func(t *testing.T) {
		registry := pythonFixtureRegistry(t, "python-eol-plan", map[string]int{"zz-web/2.0.0": 500, "zz-tool/3.0.0": 500, "zz-easy/1.0.1": 500})
		out := pythonFixtureRun(t, "python-eol-plan", registry, nil)
		_, p := projectionOf(t, out)
		if p.Status != "unknown" || len(p.Changes) != 3 || slices.ContainsFunc(p.Changes, func(c facts.ProjectionChange) bool {
			return c.Projected.Status != "unknown"
		}) {
			t.Errorf("status %s changes %+v", p.Status, p.Changes)
		}
	})
}
