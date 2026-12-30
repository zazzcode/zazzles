package cli

import (
	"bytes"
	"fmt"
	"html"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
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

// c has no wheel, and in truth it refuses the new version of a. Audit cannot know that, so the page says what it
// could not check where it says that the versions fit, and where it counts the fixes.
func TestAnUncheckedPinCanRefuseTheSet(t *testing.T) {
	parallel(t)
	fakeTools(t)
	p := made()
	p.Releases["c@1"] = setRelease{Needs: []string{"a==1"}, Published: "2026-01-01"}
	out, _ := setRun(t, p, map[string]string{".python-version": "3.13\n", "requirements.txt": "a==1\nb==1\nc==1\n"})
	if got := setText(t, out); got != "found; fix a 2; needed b 2; not checked c no_wheel" {
		t.Fatal(got)
	}
	page := setPage(t, out)
	for _, want := range []string{"As far as Audit could read, these versions fit together on Python 3.13, but the package manager can refuse them because of c 1, which Audit could not check.",
		"1 fixed if accepted", "Audit does not know what c 1 needs: it has no wheel.",
		"Fixes the one vulnerable package, if the package manager accepts the set", "End of the plan: 1 of 1 fixed, if the package manager accepts the set",
		"Whether the package manager accepts the whole set: the plan names the parts that can stop it.",
		"Each new version of a listed package was at least 1440 minutes (24 hours) old when Audit looked."} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	for _, text := range []string{page, string(get(t, filepath.Join(out, "digest.md")))} {
		if strings.Contains(text, "These versions fit together") || strings.Contains(text, "no minimum age") {
			t.Errorf("a sentence has no limit: %s", text)
		}
	}
}

// c has a wheel for another Python only. Audit reads what it needs and decides with it, so the page does not call it
// unchecked. What is open is the build.
func TestAPinToBuildIsNotUnchecked(t *testing.T) {
	parallel(t)
	fakeTools(t)
	for needs, want := range map[string]string{"a>=1": "found; fix a 2; needed b 2; not checked c no_wheel_for_python", "a==1": "none"} {
		p := made()
		p.Releases["c@1"] = setRelease{Needs: []string{needs}, Wheels: []string{"cp39-cp39"}, Published: "2026-01-01"}
		out, _ := setRun(t, p, map[string]string{".python-version": "3.13\n", "requirements.txt": "a==1\nb==1\nc==1\n"})
		if got := setText(t, out); !strings.HasPrefix(got, want) {
			t.Fatalf("%s: %s", needs, got)
		}
		page := setPage(t, out)
		if strings.Contains(page, "could not check") || strings.Contains(page, "does not know what") || strings.Contains(page, "as far as Audit could read") {
			t.Errorf("%s: the page calls c unchecked: %s", needs, page)
		}
		if want == "none" {
			continue
		}
		for _, said := range []string{"These versions fit together on Python 3.13. Audit read what c 1 needs, but the package manager has to build it on Python 3.13, which can fail. Take them together or not at all.",
			"Fixes the one vulnerable package, if the package manager accepts the set"} {
			if !strings.Contains(page, said) {
				t.Errorf("the page lacks %q: %s", said, page)
			}
		}
	}
}

// Audit has one reason for all that it cannot decide. No condition stands in these files, and the page does not
// speak of one. It names what is in the way.
func TestWhatCannotBeDecidedIsNoCondition(t *testing.T) {
	parallel(t)
	fakeTools(t)
	p := made()
	fix := p.Releases["a@2"]
	fix.Python = "!=3.9.0,!=3.9.1,>=3.9"
	p.Releases["a@2"] = fix
	out, _ := setRun(t, p, map[string]string{".python-version": "3.9\n", "requirements.txt": "a==1\nb==1\n"})
	if s := bundleFindings(t, out).Projects[0].PinSet; s.Reason != model.PinConditionUnknown {
		t.Fatalf("%+v", s)
	}
	page := setPage(t, out)
	if !strings.Contains(page, "Audit does not know whether a 2 fits: it depends on something that Audit could not decide. In its way: it needs Python !=3.9.0,!=3.9.1,>=3.9, and Audit looked for a set on Python 3.9.") ||
		strings.Contains(page, "a condition") {
		t.Errorf("the page says %s", page)
	}
}

// setPage is the page of the plan as text.
func setPage(t *testing.T, out string) string {
	t.Helper()
	text := regexp.MustCompile(`<[^>]*>`).ReplaceAllString(string(get(t, filepath.Join(out, planPageName))), "")
	return strings.Join(strings.Fields(html.UnescapeString(text)), " ")
}
