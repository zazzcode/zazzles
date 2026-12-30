package cli

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// Two files that state different versions of a package are not installed together. Each gets a set with what it
// includes, whatever its name is, and the plan has one pull request with the changes of both.
func TestFilesThatAreNotInstalledTogether(t *testing.T) {
	parallel(t)
	fakeTools(t)
	apart := func(files string) string {
		return "These files state two versions of one package, so they are not installed together: " + files + ". Audit looked at each of them alone, with the files that it includes."
	}
	const fits = "These versions fit together on Python 3.13. Take them together or not at all."
	for name, tc := range map[string]struct {
		files map[string]string
		fixes map[string]string
		set   string
		at    string // each changed line
		says  []string
		lacks string
	}{
		"both include one file": {map[string]string{"requirements.txt": "-r base.txt\nb==1\n", "requirements-x.txt": "-r base.txt\nb==2\n", "base.txt": "a==1\n"},
			map[string]string{"a": "2"}, "found; fix a 2; needed b 2", "a 1 2 base.txt:1; b 1 2 requirements.txt:2",
			[]string{apart("requirements-x.txt and requirements.txt"), fits, "Fixes the one vulnerable package"}, "No ordered plan"},
		"only one has a fix": {map[string]string{"requirements.txt": "a==1\nb==1\n", "requirements-x.txt": "b==3\n"},
			map[string]string{"a": "2"}, "found; fix a 2; needed b 2", "a 1 2 requirements.txt:1; b 1 2 requirements.txt:2",
			[]string{apart("requirements-x.txt and requirements.txt"), fits}, "No ordered plan"},
		"both change one package": {map[string]string{"requirements.txt": "a==1\nb==1\n", "requirements-x.txt": "b==2\n"},
			map[string]string{"b": "3"}, "found; fix b 3; fix b 3", "b 1 3 requirements.txt:2; b 2 3 requirements-x.txt:1",
			[]string{apart("requirements-x.txt and requirements.txt"), "Fixes all 2"}, "No ordered plan"},
		"no set": {map[string]string{"requirements.txt": "a==1\nb==1\nd==1\n", "requirements-x.txt": "b==2\n"},
			map[string]string{"a": "2"}, "none no_fix_fits; without a [a 2 b >=2] [d 1 b <2]", "",
			[]string{apart("requirements-x.txt and requirements.txt") + " No set of versions fits together with any of the fixes."}, fits},
		// One file with two versions is no environment, and nothing says which line counts.
		"two versions in one file": {map[string]string{"requirements.txt": "a==1\nb==1\nb==2\n", "requirements-x.txt": "b==3\n"},
			map[string]string{"a": "2"}, "not_known two_versions b requirements.txt:3", "", []string{"the package has two versions in the files"}, fits},
	} {
		p := made()
		p.Fixes = tc.fixes
		p.Releases["d@1"] = setRelease{Needs: []string{"b<2"}, Wheels: []string{"py3-none"}, Published: "2026-01-01"}
		tc.files[".python-version"] = "3.13\n"
		out, _ := setRun(t, p, tc.files)
		if got := setText(t, out); got != tc.set {
			t.Errorf("%s: %s", name, got)
		}
		var at []string
		for _, c := range bundleFindings(t, out).Projects[0].PinSet.Changes {
			text := c.Package + " " + c.From + " " + c.To
			for _, line := range c.At {
				text += fmt.Sprintf(" %s:%d", line.File, line.Line)
			}
			at = append(at, text)
		}
		if got := strings.Join(at, "; "); got != tc.at {
			t.Errorf("%s: the lines %s", name, got)
		}
		page := setPage(t, out)
		for _, text := range tc.says {
			if !strings.Contains(page, text) {
				t.Errorf("%s: the page lacks %q: %s", name, text, page[strings.Index(page, "evidence assessed"):])
			}
		}
		if strings.Contains(page, tc.lacks) {
			t.Errorf("%s: the page says %q", name, tc.lacks)
		}
		again := filepath.Join(t.TempDir(), "again")
		if got := invoke(ownEnv(t, replayEnv(t, setNow())), "ingest", "--raw", filepath.Join(out, "raw"), "--out", again); got.code != 0 && got.code != 3 {
			t.Fatalf("%s: exit %d\n%s", name, got.code, got.stderr)
		}
		for _, file := range []string{"remediation-plan.json", "remediation-plan.html", "findings.json"} {
			if !bytes.Equal(get(t, filepath.Join(out, file)), get(t, filepath.Join(again, file))) {
				t.Errorf("%s: the replay changed %s", name, file)
			}
		}
	}
}

func TestFirstInputs(t *testing.T) {
	input := func(name string, includes ...string) pythonRun {
		entry := pythonRun{Source: name, Sources: []pythonSource{{Source: name}}}
		for _, file := range includes {
			entry.Sources = append(entry.Sources, pythonSource{Source: file})
		}
		return entry
	}
	for name, tc := range map[string]struct {
		inputs []pythonRun
		want   string
	}{
		"one file for two":        {[]pythonRun{input("common"), input("one", "common"), input("two", "common")}, "one two"},
		"a chain":                 {[]pythonRun{input("a", "b", "c"), input("b", "c"), input("c")}, "a"},
		"each includes the other": {[]pythonRun{input("a", "b"), input("b", "a"), input("c")}, "a c"},
		"nothing in common":       {[]pythonRun{input("a"), input("b")}, "a b"},
	} {
		var got []string
		for _, entry := range firstInputs(tc.inputs) {
			got = append(got, entry.Source)
		}
		if strings.Join(got, " ") != tc.want {
			t.Errorf("%s: %q", name, got)
		}
	}
}
