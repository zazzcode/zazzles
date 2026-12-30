package cli

import (
	"bytes"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// setPlanText writes the plan of a Python project in one line: its planned pull requests in their order with
// what each stands on, what each step takes, what the plan fixes, the severity at its end and what is open.
func setPlanText(p remediationplan.Project) string {
	if p.NoPlan != nil {
		return "no order"
	}
	var out []string
	for _, u := range p.Units {
		text := u.Kind
		if u.Parent != "" {
			text += " on " + u.Parent
		}
		out = append(out, text)
	}
	var steps []string
	for _, s := range p.Steps {
		steps = append(steps, s.Name+" "+s.Edits[0].After)
	}
	slices.Sort(steps)
	out = append(out, strings.Join(steps, ", "))
	for _, r := range p.Runtimes {
		out = append(out, r.Line+" to "+r.TargetLine)
	}
	last := p.Beside.Severity[len(p.Beside.Severity)-1]
	out = append(out, fmt.Sprintf("fixes %d of %d, %d open at the end", *p.Ends[0].Cleared.Value, *p.Affected.Value,
		last.Critical+last.High+last.Moderate+last.Low+last.Unknown))
	for _, e := range p.Beside.StaysOpen {
		out = append(out, e.Packages[0].Name+" "+e.Reason.Code)
	}
	return strings.Join(out, "; ")
}

// Each found set is one planned pull request, and the counts at the end agree with its steps. An ended Python
// is raised after a set for today's, and before one that needs the newer Python.
func TestPinSetPlans(t *testing.T) {
	parallel(t)
	fakeTools(t)
	newer := made()
	fix := newer.Releases["a@2"]
	fix.Python = ">=3.10"
	newer.Releases["a@2"] = fix
	sample := func(name string) *setPyPI { return readSetPyPI(t, name) }
	for name, tc := range map[string]struct {
		pypi                       *setPyPI
		python, requirements, want string
	}{
		"a supported Python": {sample("threatbyte"), "3.13.3", "", "tests; steps on tests; flask 3.1.3, pyjwt 2.15.0, requests 2.33.0, werkzeug 3.1.9; fixes 4 of 4, 0 open at the end"},
		"an ended Python": {sample("capital"), "3.9.10", "",
			"tests; steps on tests; runtime on common; fastapi 0.109.1, pydantic 1.10.13, pyjwt 2.15.0; 3.9.x to 3.11.x; fixes 3 of 3, 0 open at the end"},
		"others move too": {sample("dvga"), "3.10", "", "tests; steps on tests; runtime on common; certifi 2026.10.18, flask 3.1.3, gevent 23.9.0, h11 0.16.0, idna 3.15, itsdangerous 2.2.0, " +
			"jinja2 3.1.6, pluggy 1.5.0, pyjwt 2.15.0, pytest 9.0.3, python-engineio 4.13.2, python-socketio 5.16.2, requests 2.33.0, simple-websocket 0.10.0, urllib3 2.8.0, werkzeug 3.1.9" +
			"; 3.10 to 3.11.x; fixes 13 of 13, 0 open at the end"},
		"a fix that does not fit": {sample("threatbyte"), "3.9", "",
			"tests; steps on tests; runtime on common; flask 3.1.3, pyjwt 2.15.0, werkzeug 3.1.9; 3.9 to 3.11.x; fixes 3 of 4, 1 open at the end; requests does_not_fit"},
		"a set for the newer Python": {newer, "3.8", "a==1\nb==1\n", "tests; runtime on tests; steps on runtime:python; a 2, b 2; 3.8 to 3.11.x; fixes 1 of 1, 0 open at the end"},
		"no set":                     {newer, "3.13", "a==1\nb==1\nb==2\n", "no order"},
	} {
		if tc.requirements == "" {
			tc.requirements = strings.Join(tc.pypi.Requirements, "\n") + "\n"
		}
		out, _ := setRun(t, tc.pypi, map[string]string{".python-version": tc.python + "\n", "requirements.txt": tc.requirements})
		p := onlyProject(t, out)
		if got := setPlanText(p); got != tc.want {
			t.Errorf("%s:\ngot  %s\nwant %s", name, got, tc.want)
		}
		if len(p.Runtimes) > 0 && p.Runtimes[0].Upgrade != remediationplan.UpgradeEnded {
			t.Errorf("%s: the runtime is raised because %q", name, p.Runtimes[0].Upgrade)
		}
		again := filepath.Join(t.TempDir(), "again")
		if got := invoke(ownEnv(t, replayEnv(t, setNow())), "ingest", "--raw", filepath.Join(out, "raw"), "--out", again); got.code != 0 && got.code != 3 {
			t.Fatalf("%s: exit %d\n%s", name, got.code, got.stderr)
		}
		for _, file := range []string{"remediation-plan.json", "remediation-plan.html"} {
			if !bytes.Equal(get(t, filepath.Join(out, file)), get(t, filepath.Join(again, file))) {
				t.Errorf("%s: the replay changed %s", name, file)
			}
		}
	}
}

// A change names each line that states the package, and says which of them have hashes of today's version.
func TestPinSetNamesTheLines(t *testing.T) {
	parallel(t)
	fakeTools(t)
	out, _ := setRun(t, made(), map[string]string{".python-version": "3.12.4\n",
		"requirements.txt": "-r base.txt\na==1" + setHash + "\n", "base.txt": "b==1\n"})
	var got []string
	for _, c := range bundleFindings(t, out).Projects[0].PinSet.Changes {
		for _, at := range c.At {
			got = append(got, fmt.Sprintf("%s %s:%d %t", c.Package, at.File, at.Line, at.Hashes))
		}
	}
	if want := []string{"a requirements.txt:2 true", "b base.txt:1 false"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
