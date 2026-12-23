package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	python "github.com/zazzcode/zazzles/audit/internal/parse/python"
)

// needsPyPI answers PyPI with releases that have a wheel and an sdist, so that the evaluation
// cannot read their requirements itself. It records each request for one release.
type needsPyPI struct {
	releases map[string][]string
	requires map[string]string
	asked    []string
}

func (p *needsPyPI) RoundTrip(req *http.Request) (*http.Response, error) {
	parts := strings.Split(strings.Trim(req.URL.Path, "/"), "/")
	name, files := parts[1], map[string]any{}
	for _, v := range p.releases[name] {
		files[v] = []any{
			map[string]any{"filename": name + "-" + v + "-py3-none-any.whl", "yanked": false, "digests": map[string]string{"sha256": strings.Repeat("a", 64)}},
			map[string]any{"filename": name + "-" + v + ".tar.gz", "yanked": false, "digests": map[string]string{"sha256": strings.Repeat("b", 64)}},
		}
	}
	document := map[string]any{"info": map[string]any{"name": name}, "releases": files}
	if len(parts) == 4 {
		p.asked = append(p.asked, name+"@"+parts[2])
		requires, ok := p.requires[name+"@"+parts[2]]
		if !ok {
			return releaseStatus(503)
		}
		document = map[string]any{"info": map[string]any{"name": name, "version": parts[2], "requires_dist": json.RawMessage(requires)}, "urls": files[parts[2]]}
	}
	data, _ := json.Marshal(document)
	return releaseReply(data)
}

func releaseStatus(status int) (*http.Response, error) {
	r, err := releaseReply(nil)
	r.StatusCode = status
	return r, err
}

const flaskNeeds = `["Werkzeug>=3.1.0","blinker>=1.9.0","importlib-metadata>=3.6.0; python_version < \"3.10\"","click>=8.1.3",
	"asgiref>=3.2; extra == \"async\"","python-dotenv; extra == \"dotenv\""]`

// needsRun ingests requirements files whose packages in fixes have an advisory with that fix.
func needsRun(t *testing.T, p *needsPyPI, public bool, files map[string]string, fixes map[string]string, extra ...string) (string, Env) {
	t.Helper()
	target, out := filepath.Join(t.TempDir(), "target"), filepath.Join(t.TempDir(), "out")
	args := []string{"ingest", "--target", target, "--out", out, "--sources", "osv", "--min-release-age=0"}
	for name, text := range files {
		put(t, filepath.Join(target, name), []byte(text))
		if !strings.HasPrefix(name, "requirements") {
			continue
		}
		var rows []any
		for _, pin := range python.FlatEntries(name, []byte(text)) {
			vulns := []any{}
			if fix := fixes[pin.Name]; fix != "" {
				vulns = []any{map[string]any{"id": "GHSA-2222-3333-4444", "fix_versions": []string{fix}}}
			}
			rows = append(rows, map[string]any{"name": pin.Name, "version": pin.Version, "vulns": vulns})
		}
		data, _ := json.Marshal(map[string]any{"dependencies": rows, "fixes": []any{}})
		report := filepath.Join(t.TempDir(), "pip.json")
		put(t, report, data)
		args = append(args, "--pip-all", ".::"+name+"="+report)
	}
	env := testEnv()
	env.publicPyPIDefaults = func(string) bool { return public }
	env.advisoryTransport, env.packageTransport = adviceTransport(noAdvisoryLookup), p
	// Exit 3 reports the lines that were not audited.
	if got := invoke(ownEnv(t, env), append(args, extra...)...); got.code != 0 && got.code != 3 {
		t.Fatalf("exit %d\n%s", got.code, got.stderr)
	}
	return out, env
}

// A recommended release names the pins that exclude what it requires, and changes no recommendation.
func TestRequiresMoves(t *testing.T) {
	parallel(t)
	fakeTools(t)
	files := map[string]string{".python-version": "3.9.18\n",
		"requirements.txt": "flask==1.0\nblinker==1.4\nclick==8.1.7\nimportlib-metadata==3.0\nasgiref==3.0\nwerkzeug==2.0.3\n"}
	p := &needsPyPI{releases: map[string][]string{"flask": {"1.0", "3.1.3"}}, requires: map[string]string{"flask@3.1.3": flaskNeeds}}
	fixes := map[string]string{"flask": "3.1.3"}
	out, env := needsRun(t, p, true, files, fixes, "--remediation-facts")
	want := []model.TargetNeeds{{Inputs: []string{"requirements.txt"}, Package: "flask", Version: "1.0", Target: "3.1.3", Python: "3.9.18", Status: "known",
		Moves: []model.NeedsMove{{Package: "werkzeug", Range: ">=3.1.0", Pinned: "2.0.3"}, {Package: "blinker", Range: ">=1.9.0", Pinned: "1.4"},
			{Package: "importlib-metadata", Range: ">=3.6.0", Pinned: "3.0", Marker: `python_version < "3.10"`}}}}
	got := bundleFindings(t, out).Projects[0].RequiresMoves
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
	if !slices.Equal(p.asked, []string{"flask@3.1.3"}) {
		t.Errorf("requests for a release: %v", p.asked)
	}
	for name, limit := range map[string]string{"digest.md": model.NeedsIntro, "summary.md": model.NeedsIntro, "report.html": "An installed package whose own requirements exclude"} {
		text := string(get(t, filepath.Join(out, name)))
		if !strings.Contains(text, limit) || !strings.Contains(text, "blinker") || !strings.Contains(text, "1.9.0") {
			t.Errorf("%s does not name the pin to move", name)
		}
	}
	// The saved answers give the same list without a request.
	again := filepath.Join(t.TempDir(), "again")
	p.asked = nil
	expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", again)
	if got := bundleFindings(t, again).Projects[0].RequiresMoves; !reflect.DeepEqual(got, want) || p.asked != nil {
		t.Errorf("replay: %+v, requests %v", got, p.asked)
	}
	expect(t, 0, env, "compare", "--before", out, "--after", again)
	// An enrichment without the flag drops the list with the other candidate data.
	expect(t, 0, env, "enrich", "--out", again, "--sources", "osv")
	if got := bundleFindings(t, again).Projects[0].RequiresMoves; got != nil || p.asked != nil {
		t.Errorf("enrich: %+v, requests %v", got, p.asked)
	}

	// Other requirements of the release change nothing but the list.
	other := &needsPyPI{releases: p.releases, requires: map[string]string{"flask@3.1.3": `[]`}}
	free, _ := needsRun(t, other, true, files, fixes, "--remediation-facts")
	if got := bundleFindings(t, free).Projects[0].RequiresMoves; len(got) != 1 || got[0].Status != "known" || got[0].Moves != nil {
		t.Errorf("no requirements: %+v", got)
	}
	if string(get(t, filepath.Join(out, companionName))) != string(get(t, filepath.Join(free, companionName))) {
		t.Error("the requirements changed a recommendation")
	}
	// A failed answer is unknown. A package that is not proven public, or a run without the flag, asks nothing.
	failed := &needsPyPI{releases: p.releases}
	down, _ := needsRun(t, failed, true, files, fixes, "--remediation-facts")
	if got := bundleFindings(t, down).Projects[0].RequiresMoves; len(got) != 1 || got[0].Status != "unknown" || got[0].Reason != "metadata_unavailable" {
		t.Errorf("failed: %+v", got)
	}
	if text := string(get(t, filepath.Join(down, "digest.md"))); !strings.Contains(text, "unknown, PyPI's answer could not be read") {
		t.Error("digest.md does not say that the requirements are unknown")
	}
	silent := &needsPyPI{releases: p.releases, requires: p.requires}
	private, _ := needsRun(t, silent, false, files, fixes, "--remediation-facts")
	if got := bundleFindings(t, private).Projects[0].RequiresMoves; len(got) != 1 || got[0].Reason != model.NeedsNotPublic {
		t.Errorf("private: %+v", got)
	}
	expect(t, 0, env, "ingest", "--raw", filepath.Join(private, "raw"), "--out", filepath.Join(t.TempDir(), "private"))
	plain, _ := needsRun(t, silent, true, files, fixes)
	if got := bundleFindings(t, plain).Projects[0].RequiresMoves; got != nil || silent.asked != nil {
		t.Errorf("without the flag: %+v, requests %v", got, silent.asked)
	}
}

// One index line in any requirements file keeps every package of the project from PyPI.
func TestRequiresMovesOtherIndex(t *testing.T) {
	parallel(t)
	fakeTools(t)
	p := &needsPyPI{releases: map[string][]string{"flask": {"1.0", "3.1.3"}}, requires: map[string]string{"flask@3.1.3": flaskNeeds}}
	out, _ := needsRun(t, p, true, map[string]string{"requirements.txt": "flask==1.0\nblinker==1.4\n",
		"requirements-dev.txt": "--index-url https://packages.example.com/simple\npytest==7.0\n"}, map[string]string{"flask": "3.1.3"}, "--remediation-facts")
	if got := bundleFindings(t, out).Projects[0].RequiresMoves; len(got) != 1 || got[0].Reason != model.NeedsNotPublic || slices.Contains(p.asked, "flask@3.1.3") {
		t.Errorf("%+v, requests %v", got, p.asked)
	}
}

// What cannot be decided is named as unknown, and an extra of the pin counts.
func TestTargetNeeds(t *testing.T) {
	pins := func(text string) []inputPin {
		in := pinnedInput{}
		in.add(python.CopyGraphForProjection("requirements.txt", []byte(text), nil, nil, false, nil, "all"), "")
		return in.pins
	}
	on := map[string]string{"python_version": "3.12", "python_full_version": model.LinePrefix + "3.12"}
	for _, tc := range []struct {
		name, pins, requires string
		environment          map[string]string
		incomplete           bool
		status               string
		moves                []model.NeedsMove
	}{
		{"fits", "a==1\nb==2.1", `b<3,>=2`, on, false, "known", nil},
		{"not pinned", "a==1", `b>=2`, on, false, "known", nil},
		{"outside", "a==1\nb==1.4", `b (>=1.9)`, on, false, "known", []model.NeedsMove{{Package: "b", Range: ">=1.9", Pinned: "1.4"}}},
		{"names are normalized", "a==1\nFoo_Bar==1", `foo.bar>=2`, on, false, "known", []model.NeedsMove{{Package: "foo-bar", Range: ">=2", Pinned: "1"}}},
		{"spaces before the version", "a==1\nb == 1", `b>=2`, on, false, "known", []model.NeedsMove{{Package: "b", Range: ">=2", Pinned: "1"}}},
		{"condition false", "a==1\nb==1", `b>=2; python_version < '3.10'`, on, false, "known", nil},
		{"condition true", "a==1\nb==1", `b>=2; python_version >= '3.10'`, on, false, "known",
			[]model.NeedsMove{{Package: "b", Range: ">=2", Pinned: "1", Marker: "python_version >= '3.10'"}}},
		{"Python unknown", "a==1\nb==1", `b>=2; python_version < '3.10'`, nil, false, "partial",
			[]model.NeedsMove{{Package: "b", Range: ">=2", Pinned: "1", Marker: "python_version < '3.10'", Reason: model.MoveConditionUnknown}}},
		{"platform unknown", "a==1\nb==1", `b>=2; sys_platform == 'win32'`, on, false, "partial",
			[]model.NeedsMove{{Package: "b", Range: ">=2", Pinned: "1", Marker: "sys_platform == 'win32'", Reason: model.MoveConditionUnknown}}},
		{"unknown condition on a pin that fits", "a==1\nb==2", `b>=2; sys_platform == 'win32'`, on, false, "known", nil},
		{"condition of the pin", "a==1\nb==1; sys_platform == 'win32'\nb==1; python_version < '3'", `b>=2`, on, false, "partial",
			[]model.NeedsMove{{Package: "b", Range: ">=2", Pinned: "1", Reason: model.MovePinUnknown}}},
		{"extra not requested", "a==1\nb==1", `b>=2; extra == 'x'`, on, false, "known", nil},
		{"extra requested", "a[X_y]==1\nb==1", `b>=2; extra == "x-Y"`, on, false, "known",
			[]model.NeedsMove{{Package: "b", Range: ">=2", Pinned: "1", Marker: `extra == "x-Y"`}}},
		{"extra that bundles another", "a[all]==1\nb==1", `a[x]; extra == 'all'|b>=2; extra == 'x'`, on, false, "known",
			[]model.NeedsMove{{Package: "b", Range: ">=2", Pinned: "1", Marker: `extra == 'x'`}}},
		{"unread lines", "a==1", `b>=2`, on, true, "partial", nil},
	} {
		in := pinnedInput{name: "requirements.txt", environment: tc.environment, pins: pins(tc.pins), incomplete: tc.incomplete}
		got := in.needs(in.pins[0], "2", freshness.TargetRequirements{Requirements: new(strings.Split(tc.requires, "|"))})
		if got.Status != tc.status || !reflect.DeepEqual(got.Moves, tc.moves) {
			t.Errorf("%s: %+v", tc.name, got)
		}
	}
	// A line without an exact version can hold any range.
	in := pinnedInput{name: "requirements.txt", pins: append(pins("a==1"), inputPin{name: "b"})}
	got := in.needs(in.pins[0], "2", freshness.TargetRequirements{Requirements: new([]string{"b>=2"})})
	if want := []model.NeedsMove{{Package: "b", Range: ">=2", Reason: model.MoveNoExactVersion}}; got.Status != "partial" || !reflect.DeepEqual(got.Moves, want) {
		t.Errorf("no exact version: %+v", got)
	}
	if got := in.needs(in.pins[0], "2", freshness.TargetRequirements{Requirements: new([]string{"b"})}); got.Status != "known" || got.Moves != nil {
		t.Errorf("any version: %+v", got)
	}
}

// The pins of an included file and of a constraints file count, with their hashes and comments.
func TestRequiresMovesFiles(t *testing.T) {
	parallel(t)
	fakeTools(t)
	hash := " --hash=sha256:" + strings.Repeat("a", 64)
	p := &needsPyPI{releases: map[string][]string{"flask": {"1.0", "3.1.3"}}, requires: map[string]string{"flask@3.1.3": `["blinker>=1.9","click>=8.1.3","itsdangerous>=2.2"]`}}
	out, _ := needsRun(t, p, true, map[string]string{
		"requirements.txt":     "flask==1.0\n-c constraints.txt\nitsdangerous<2\n",
		"requirements-dev.txt": "flask==1.0\nclick==8.0\n",
		"constraints.txt":      "flask==1.0\nblinker==1.4" + hash + "\nclick==8.2  # new\n",
	}, map[string]string{"flask": "3.1.3"}, "--remediation-facts")
	got := fmt.Sprintf("%+v", bundleFindings(t, out).Projects[0].RequiresMoves)
	want := fmt.Sprintf("%+v", []model.TargetNeeds{
		{Inputs: []string{"requirements-dev.txt"}, Package: "flask", Version: "1.0", Target: "3.1.3", Status: "known",
			Moves: []model.NeedsMove{{Package: "click", Range: ">=8.1.3", Pinned: "8.0"}}},
		{Inputs: []string{"requirements.txt"}, Package: "flask", Version: "1.0", Target: "3.1.3", Status: "partial",
			Moves: []model.NeedsMove{{Package: "blinker", Range: ">=1.9", Pinned: "1.4", Constraint: "constraints.txt"},
				{Package: "itsdangerous", Range: ">=2.2", Reason: model.MoveNoExactVersion}}}})
	if got != want || len(p.asked) != 1 {
		t.Errorf("got  %s\nwant %s\nrequests %v", got, want, p.asked)
	}
}
