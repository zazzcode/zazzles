package cli

import (
	"encoding/json"
	"html"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	python "github.com/zazzcode/zazzles/audit/internal/parse/python"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

const (
	checkedTogether = "What must move together."
	checkedNoOrder  = "In which order they can move."
)

// besideSaved is what stands beside the plan of the only project of a run.
func besideSaved(t *testing.T, out string) remediationplan.Beside {
	t.Helper()
	p := savedPlan(t, out).Projects[0]
	if noPlanReason(p) != remediationplan.NoPlanPinsWithoutOrder || p.Beside == nil {
		t.Fatalf("the project has the reason %q and the open entries %+v", noPlanReason(p), p.Open)
	}
	return *p.Beside
}

func factsJSON(t *testing.T, v any) string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// pinnedRun ingests requirements files, the second one named requirements-dev.txt, whose packages in fixes have an advisory with that fix. Each release
// is one wheel, which Audit can judge, so the packages get an entry in the plan's data.
func pinnedRun(t *testing.T, requirements []string, fixes, requires map[string]string) (string, Env, *atomic.Int64) {
	t.Helper()
	target, out := filepath.Join(t.TempDir(), "target"), filepath.Join(t.TempDir(), "out")
	command := []string{"ingest", "--target", target, "--out", out, "--sources", "osv", "--min-release-age=0", "--remediation-facts"}
	put(t, filepath.Join(target, ".python-version"), []byte("3.12.4\n"))
	for i, text := range requirements {
		file, report := []string{"requirements.txt", "requirements-dev.txt"}[i], filepath.Join(t.TempDir(), "pip.json")
		put(t, filepath.Join(target, file), []byte(text))
		var rows []any
		for _, pin := range python.FlatEntries(file, []byte(text)) {
			vulns := []any{}
			if fix, affected := fixes[pin.Name]; affected {
				vulns = []any{map[string]any{"id": "GHSA-2222-3333-4444", "fix_versions": slices.DeleteFunc([]string{fix}, func(v string) bool { return v == "" })}}
			}
			rows = append(rows, map[string]any{"name": pin.Name, "version": pin.Version, "vulns": vulns})
		}
		put(t, report, []byte(factsJSON(t, map[string]any{"dependencies": rows, "fixes": []any{}})))
		command = append(command, "--pip-all", ".::"+file+"="+report)
	}
	requests := new(atomic.Int64)
	env := testEnv()
	env.publicPyPIDefaults = func(string) bool { return true }
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = adviceTransport(func(r *http.Request) (*http.Response, error) {
		requests.Add(1)
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		name := parts[1]
		wheel := func(version string) []any {
			return []any{map[string]any{"filename": name + "-" + version + "-py3-none-any.whl", "yanked": false, "requires_python": "",
				"digests": map[string]string{"sha256": strings.Repeat("a", 64)}}}
		}
		if len(parts) == 3 {
			return releaseReply([]byte(factsJSON(t, map[string]any{"info": map[string]any{"name": name}, "releases": map[string]any{fixes[name]: wheel(fixes[name])}})))
		}
		stated, ok := requires[name]
		if !ok {
			return releaseStatus(503)
		}
		return releaseReply([]byte(factsJSON(t, map[string]any{"info": map[string]any{"name": name, "version": parts[2], "requires_dist": json.RawMessage(stated)}, "urls": wheel(parts[2])})))
	})
	if got := invoke(ownEnv(t, env), command...); got.code != 0 && got.code != 3 {
		t.Fatalf("exit %d\n%s", got.code, got.stderr)
	}
	return out, env, requests
}

// What the registry answered about the recommended releases stands in the record and on the page. The two runs
// differ in the answer: of every release, and of one of two.
func TestPlanSaysWhatMustMoveTogether(t *testing.T) {
	parallel(t)
	fakeTools(t)
	const requirements = "flask==1.0\njinja2==3.0\nwerkzeug==2.0.3\n"
	const moves, free = "needs <code>werkzeug >=3.1.0</code>. The pin of today is <code>2.0.3</code>.", "For these no other pin must move: <code>jinja2 3.1.6</code>"
	const flask = `{"package":"flask","today":"1.0","release":"3.1.3","moves":[{"package":"werkzeug","today":"2.0.3","range":">=3.1.0"}],"open":[]}`
	fixes := map[string]string{"flask": "3.1.3", "jinja2": "3.1.6"}
	for _, tc := range []struct {
		name     string
		requires map[string]string
		want     []string
		known    bool
		page     []string
	}{
		{"every release", map[string]string{"flask": flaskNeeds, "jinja2": `["MarkupSafe>=2.0"]`},
			[]string{flask, `{"package":"jinja2","today":"3.0","release":"3.1.6","moves":[],"open":[]}`}, true, []string{"<h3>What must move together</h3>", moves, free}},
		{"one of two", map[string]string{"flask": flaskNeeds},
			[]string{flask, `{"package":"jinja2","today":"3.0","release":"3.1.6","moves":[],"open":[{"code":"REASON","text":"TEXT"}]}`}, false,
			[]string{moves, "Whether other pins must move with these is not known, because TEXT: <code>jinja2 3.1.6</code>"}},
	} {
		out, env, requests := pinnedRun(t, []string{requirements}, fixes, tc.requires)
		b := besideSaved(t, out)
		// A reason has the code of the run and the words of its report.
		words := strings.NewReplacer()
		for _, n := range bundleFindings(t, out).Projects[0].RequiresMoves {
			if n.Reason != "" {
				words = strings.NewReplacer("REASON", n.Reason, "TEXT", model.NeedsReasonText(n.Reason))
			}
		}
		want := words.Replace("[" + strings.Join(tc.want, ",") + "]")
		if got := factsJSON(t, b.PinNeeds); got != strings.ReplaceAll(want, ">", `\u003e`) {
			t.Errorf("%s: %s, want %s", tc.name, got, want)
		}
		if done := slices.Contains(b.Checks.Done, checkedTogether); done != tc.known || slices.Contains(b.Checks.NotDone, checkedTogether) == tc.known ||
			slices.Contains(b.Checks.NotDone, checkedNoOrder) != tc.known {
			t.Errorf("%s: the checks are %+v", tc.name, b.Checks)
		}
		page := html.UnescapeString(string(get(t, filepath.Join(out, planPageName))))
		for _, statement := range tc.page {
			if statement = words.Replace(statement); !strings.Contains(page, statement) {
				t.Errorf("%s: the page lacks %q", tc.name, statement)
			}
		}
		// The saved answers give the same facts without a request.
		again := filepath.Join(t.TempDir(), "again")
		requests.Store(0)
		expect(t, 0, env, "ingest", "--raw", filepath.Join(out, "raw"), "--out", again)
		if requests.Load() > 0 || factsJSON(t, besideSaved(t, again)) != factsJSON(t, b) {
			t.Errorf("%s: a replay made %d requests and gave %s", tc.name, requests.Load(), factsJSON(t, besideSaved(t, again)))
		}
	}
}

// Two files that write one version in two ways have one vulnerable package, so they have one pin and one answer.
func TestPlanHasEqualPinsOnce(t *testing.T) {
	parallel(t)
	fakeTools(t)
	out, _, _ := pinnedRun(t, []string{"jinja2==3.0\nlone==1.0\n", "jinja2==3.0.0\n"}, map[string]string{"jinja2": "3.1.6", "lone": ""}, map[string]string{"jinja2": `[]`})
	b := besideSaved(t, out)
	if len(b.Pins) != 1 || len(b.PinsOpen) != 1 || len(b.PinNeeds) != 1 || !slices.Contains(b.Checks.Done, checkedTogether) {
		t.Errorf("pins %+v, open %+v, needs %+v, checks %+v", b.Pins, b.PinsOpen, b.PinNeeds, b.Checks)
	}
	if page := string(get(t, filepath.Join(out, planPageName))); !strings.Contains(page, "A release with a fix for 1 of 2 vulnerable packages") {
		t.Error("the page does not count one of two")
	}
	// Where the text of a version is the version, two texts are two versions.
	for ecosystem, equal := range map[string]bool{"python": true, "npm": false, "nobody": false} {
		if (planProject{Ecosystem: ecosystem}).source("", nil, nil).SameVersion("3.0", "3.0.0") != equal {
			t.Errorf("%s: 3.0 and 3.0.0 are one version: %v", ecosystem, !equal)
		}
	}
}

// Every affected package of the saved ThreatByte run is named once, with a release or with what is known. That
// run did not ask what must move together, and so the record and the page do not say it.
func TestPlanNamesEveryPin(t *testing.T) {
	parallel(t)
	out := copyBundle(t, filepath.Join(planFixtures, "ThreatByte"))
	expect(t, 0, replayEnv(t, lifecycleTime), "report", "--out", out)
	b := besideSaved(t, out)
	var names []string
	for _, pin := range b.Pins {
		names = append(names, pin.Package)
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"flask", "requests", "werkzeug"}) || len(b.PinsOpen) != 1 {
		t.Fatalf("pins %v, open %+v", names, b.PinsOpen)
	}
	open := b.PinsOpen[0]
	if open.Package != "pyjwt" || open.Reason.Code != remediationplan.PinFixIncomplete || open.Release == nil || len(open.Advisories) != 1 {
		t.Errorf("the open pin is %+v", open)
	}
	if b.PinNeeds != nil || !slices.Contains(b.Checks.NotDone, checkedTogether) || slices.Contains(b.Checks.NotDone, checkedNoOrder) {
		t.Errorf("nobody asked, and there is %+v with the checks %+v", b.PinNeeds, b.Checks)
	}
	page := string(get(t, filepath.Join(out, planPageName)))
	if strings.Contains(page, "<h3>What must move together</h3>") || !strings.Contains(page, "What must move together is not known.") {
		t.Error("the page says what must move together")
	}
	if !strings.Contains(page, "<h3>Without a complete fix</h3>") || !strings.Contains(page, "<code>pyjwt "+*open.Release+"</code> fixes the others. It is not known to fix: ") {
		t.Error("the page does not say what is known about pyjwt")
	}
}
