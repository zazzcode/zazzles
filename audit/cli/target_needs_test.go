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
	document := map[string]any{"info": map[string]any{"name": name, "project_urls": map[string]string{"Source": "https://github.com/pypi/" + name}}, "releases": files}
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
	// The search for one set of versions also reads what a pin needs today, and ends at the first answer that is missing.
	if !slices.Equal(p.asked, []string{"flask@3.1.3", "asgiref@3.0"}) {
		t.Errorf("requests for a release: %v", p.asked)
	}
	for name, limit := range map[string]string{"digest.md": model.NeedsIntro, "summary.md": model.NeedsIntro} {
		text := string(get(t, filepath.Join(out, name)))
		if !strings.Contains(text, limit) || !strings.Contains(text, "blinker") || !strings.Contains(text, "1.9.0") {
			t.Errorf("%s does not name the pin to move", name)
		}
	}
	if strings.Contains(reportDoc(t, out), "An installed package whose own requirements exclude") {
		t.Error("report.html names the pins that have to move with a recommended release")
	}
	if text := string(get(t, filepath.Join(out, "digest.md"))); !strings.Contains(text, "(`requirements.txt`, Python `3.9.18`)") {
		t.Error("digest.md does not name the Python that decided the conditions")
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
		{"condition written the other way", "a[X_y]==1\nb==1", `b>=2; 'x.Y' == extra`, on, false, "known",
			[]model.NeedsMove{{Package: "b", Range: ">=2", Pinned: "1", Marker: `'x.Y' == extra`}}},
		{"extra that may bundle another", "a[all]==1\nb==1\nc==1", `a[x]; sys_platform != 'win32' and extra == 'all'|b>=2; extra == 'x'|c>=2; extra == 'y'`, on, false, "partial",
			[]model.NeedsMove{{Package: "b", Range: ">=2", Pinned: "1", Marker: `extra == 'x'`, Reason: model.MoveConditionUnknown}}},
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

// A Pipfile.lock is compared, also with an extra written in another way. Another lockfile is not.
func TestRequiresMovesPipfile(t *testing.T) {
	parallel(t)
	target := filepath.Join(t.TempDir(), "target")
	uvProject(t, filepath.Join(target, "uv"), "urllib3", "2.7.0")
	report := get(t, filepath.Join(target, "uv", "audit.json"))
	put(t, filepath.Join(target, "pipenv", "audit.json"), report)
	put(t, filepath.Join(target, "pipenv", "Pipfile.lock"), []byte(`{"_meta":{"pipfile-spec":6,"requires":{"python_version":"3.12"},"sources":[{"name":"pypi","url":"https://pypi.org/simple","verify_ssl":true}]},
		"default":{"urllib3":{"version":"==2.7.0","extras":["Foo_Bar"]},"blinker":{"version":"==1.4"},"click":{"version":"==7.0"}},"develop":{}}`))
	registry := &needsPyPI{releases: map[string][]string{"urllib3": {"2.7.0", "2.8.1"}},
		requires: map[string]string{"urllib3@2.8.1": `["blinker>=1.8; extra == 'foo-bar'","click>=8; python_version < '3.10'"]`}}
	publishers := recordedPublishers(t)
	env := testEnv()
	env.advisoryTransport, env.packageTransport, env.publicPyPIDefaults = publishers, registry, func(string) bool { return true }
	out, got := ingestPublishers(t, env, target, [][2]string{{"python", "pipenv"}, {"python", "uv"}}, "--remediation-facts")
	if got.code != 0 {
		t.Fatalf("exit %d\n%s", got.code, got.stderr)
	}
	projects := bundleFindings(t, out).Projects
	want := []model.TargetNeeds{{Inputs: []string{"Pipfile.lock"}, Package: "urllib3", Version: "2.7.0", Extras: []string{"foo-bar"}, Target: "2.8.1", Python: "3.12", Status: "known",
		Moves: []model.NeedsMove{{Package: "blinker", Range: ">=1.8", Pinned: "1.4", Marker: "extra == 'foo-bar'"}}}}
	if !reflect.DeepEqual(projects[0].RequiresMoves, want) || projects[1].RequiresMoves != nil {
		t.Errorf("%+v\n%+v", projects[0].RequiresMoves, projects[1].RequiresMoves)
	}
	if !slices.Contains(registry.asked, "urllib3@2.8.1") {
		t.Errorf("requests: %v", registry.asked)
	}
}

// Lines that Audit cannot read for certain leave the list open, and equal files share one entry.
func TestRequiresMovesUncertain(t *testing.T) {
	parallel(t)
	fakeTools(t)
	for _, tc := range []struct {
		name     string
		files    map[string]string
		requires string
		inputs   int
		status   string
		moves    []model.NeedsMove
	}{
		// This repository installs pymongo.
		{"repository name", map[string]string{"requirements.txt": "flask==1.0\ngit+https://github.com/mongodb/mongo-python-driver@3.13.0\n"}, `["pymongo>=4"]`, 1, "partial", nil},
		{"unread condition", map[string]string{"requirements.txt": "flask==1.0\nblinker==1.4; platform_version != 'a:b'\n"}, `["blinker>=1.9"]`, 1, "partial", nil},
		{"constraint without the condition", map[string]string{".python-version": "3.12.1\n", "constraints.txt": "blinker==1.4\n",
			"requirements.txt": "-c constraints.txt\nflask==1.0\nblinker==1.4; python_version < '3.8'\n"}, `["blinker>=1.9"]`, 1, "known",
			[]model.NeedsMove{{Package: "blinker", Range: ">=1.9", Pinned: "1.4", Constraint: "constraints.txt"}}},
		{"no exact version", map[string]string{"requirements.txt": "\ufeff-r more.txt\nflask==1.0\n", "more.txt": "blinker==1.4.*\n"}, `["blinker>=1.9"]`, 1, "partial",
			[]model.NeedsMove{{Package: "blinker", Range: ">=1.9", Reason: model.MoveNoExactVersion}}},
		{"no exact version in constraints", map[string]string{"requirements.txt": "flask==1.0\n-c constraints.txt\n", "constraints.txt": "blinker==1.4,!=1.5\n"}, `["blinker>=1.9"]`, 1, "partial",
			[]model.NeedsMove{{Package: "blinker", Range: ">=1.9", Constraint: "constraints.txt", Reason: model.MoveNoExactVersion}}},
		{"two lines in constraints", map[string]string{".python-version": "3.12.1\n", "requirements.txt": "flask==1.0\n-c constraints.txt\n",
			"constraints.txt": "blinker==1.3.*; python_version < '3.12'\nblinker==1.4.*; python_version >= '3.12'\n"}, `["blinker>=1.9"]`, 1, "partial",
			[]model.NeedsMove{{Package: "blinker", Range: ">=1.9", Constraint: "constraints.txt", Reason: model.MoveNoExactVersion}}},
		{"second line without an exact version", map[string]string{".python-version": "3.12.1\n",
			"requirements.txt": "flask==1.0\nblinker==1.3; python_version < '3.12'\nblinker===1.4; python_version >= '3.12'\n"}, `["blinker>=1.9"]`, 1, "partial",
			[]model.NeedsMove{{Package: "blinker", Range: ">=1.9", Reason: model.MoveNoExactVersion}}},
		{"include of a constraints file", map[string]string{"requirements.txt": "flask==1.0\n-c constraints.txt\n", "constraints.txt": "-r base.txt\n",
			"base.txt": "blinker==1.4.*\nclick==7.0\n"}, `["blinker>=1.9","click>=8"]`, 1, "partial",
			[]model.NeedsMove{{Package: "blinker", Range: ">=1.9", Reason: model.MoveNoExactVersion}, {Package: "click", Range: ">=8", Pinned: "7.0"}}},
		{"option after the version", map[string]string{"requirements.txt": "flask==1.0\nblinker==1.4 --config-settings x=y\n"}, `["blinker>=1.9"]`, 1, "partial",
			[]model.NeedsMove{{Package: "blinker", Range: ">=1.9", Reason: model.MoveNoExactVersion}}},
		{"equal files", map[string]string{"requirements.txt": "flask==1.0\nblinker==1.4\n", "requirements-dev.txt": "blinker==1.4\nflask==1.0\n"}, `["blinker>=1.9"]`, 2, "known",
			[]model.NeedsMove{{Package: "blinker", Range: ">=1.9", Pinned: "1.4"}}},
	} {
		p := &needsPyPI{releases: map[string][]string{"flask": {"1.0", "3.1.3"}}, requires: map[string]string{"flask@3.1.3": tc.requires}}
		out, _ := needsRun(t, p, true, tc.files, map[string]string{"flask": "3.1.3"}, "--remediation-facts")
		got := bundleFindings(t, out).Projects[0].RequiresMoves
		if len(got) != 1 || len(got[0].Inputs) != tc.inputs || got[0].Status != tc.status || !reflect.DeepEqual(got[0].Moves, tc.moves) {
			t.Errorf("%s: %+v", tc.name, got)
		}
		// The search for one set of versions asks for more releases, and for none twice.
		if len(p.asked) == 0 || p.asked[0] != "flask@3.1.3" || len(slices.Compact(slices.Sorted(slices.Values(p.asked)))) != len(p.asked) {
			t.Errorf("%s: requests %v", tc.name, p.asked)
		}
	}
}

// A version in Pipfile.lock that Audit cannot read leaves the list open.
func TestRequiresMovesPipfileUnread(t *testing.T) {
	b := bundle{Raw: map[string][]byte{}, Manifest: manifest{Projects: []projectRun{{Project: model.Project{Dir: ".", Ecosystem: "python"},
		Python: []pythonRun{{Source: "Pipfile.lock", Snapshot: &model.Input{Path: "lock"}}}}}}}
	for version, want := range map[string]bool{"==1.4": false, "===1.4": true, "==1.4.*": true, "== 1.4": true} {
		b.Raw["lock"] = fmt.Appendf(nil, `{"_meta":{"pipfile-spec":6},"default":{"blinker":{"version":%q}},"develop":{}}`, version)
		if in := b.pinnedInputs(0); len(in) != 1 || in[0].incomplete != want {
			t.Errorf("%s: %+v", version, in)
		}
	}
}

// Declarations that name different Python versions leave the project's Python unknown.
func TestRequiresMovesPythonConflict(t *testing.T) {
	parallel(t)
	target := filepath.Join(t.TempDir(), "target")
	put(t, filepath.Join(target, "audit.json"), []byte(`{"results":[]}`))
	put(t, filepath.Join(target, ".python-version"), []byte("3.9.18\n"))
	put(t, filepath.Join(target, "Pipfile.lock"), []byte(`{"_meta":{"pipfile-spec":6,"requires":{"python_full_version":"3.12.1"},"sources":[{"name":"pypi","url":"https://pypi.org/simple","verify_ssl":true}]},
		"default":{"urllib3":{"version":"==2.7.0"},"blinker":{"version":"==1.4"}},"develop":{}}`))
	registry := &needsPyPI{releases: map[string][]string{"urllib3": {"2.7.0", "2.8.1"}}, requires: map[string]string{"urllib3@2.8.1": `["blinker>=1.8; python_version < '3.10'"]`}}
	env := testEnv()
	env.advisoryTransport, env.packageTransport, env.publicPyPIDefaults = recordedPublishers(t), registry, func(string) bool { return true }
	out, _ := ingestPublishers(t, env, target, [][2]string{{"python", "."}}, "--remediation-facts")
	got := bundleFindings(t, out).Projects[0].RequiresMoves
	if len(got) != 1 || got[0].Python != "" || len(got[0].Moves) != 1 || got[0].Moves[0].Reason != model.MoveConditionUnknown {
		t.Errorf("%+v", got)
	}
	if text := string(get(t, filepath.Join(out, "digest.md"))); !strings.Contains(text, "The project's Python is unknown.") {
		t.Error("digest.md does not say that the Python is unknown")
	}
}

// A bundle of an earlier build has no answers, so it gets no list.
func TestRequiresMovesOlderBundle(t *testing.T) {
	b := bundle{candidates: &candidateEvidence{}}
	if _, asked := b.targetRequirements("flask", "3.1.3", true); asked {
		t.Error("an older bundle has an answer")
	}
	b.candidates.snapshot.TargetRequirements = map[string]freshness.TargetRequirements{}
	if got, asked := b.targetRequirements("flask", "3.1.3", true); !asked || got.Reason != "metadata_missing" {
		t.Errorf("%+v", got)
	}
}

// A line that the graph reader leaves out is added beside a pin of the same package on another condition.
func TestAddUnread(t *testing.T) {
	in := pinnedInput{pins: []inputPin{{name: "b", version: "1.3", marker: "python_version < '3.8'"}}}
	in.addUnread([]byte("b==1.3; python_version < '3.8'\nb===1.4; python_version >= '3.8'\nc<2\n# d==1\n"), "")
	want := []inputPin{in.pins[0], {name: "b", marker: "python_version >= '3.8'"}}
	if !reflect.DeepEqual(in.pins, want) || in.incomplete {
		t.Errorf("%+v", in)
	}
}
