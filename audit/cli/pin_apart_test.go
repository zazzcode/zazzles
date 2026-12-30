package cli

import (
	"bytes"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Two files that state different versions of a package are not installed together. Each gets a set with what it
// includes, whatever its name is, and the plan has one pull request with the changes of both.
func TestFilesThatAreNotInstalledTogether(t *testing.T) {
	parallel(t)
	fakeTools(t)
	apart := func(name, files string) string {
		return files + " are not installed together, because they have different versions of " + name + "."
	}
	const both = "requirements-x.txt and requirements.txt"
	free := setRelease{Needs: []string{}, Wheels: []string{"py3-none"}, Published: "2026-01-01"}
	needs := func(text string) setRelease {
		r := free
		r.Needs = []string{text}
		return r
	}
	const fits = "The versions of each file that installs a new one fit together on Python 3.13. Take them together or not at all. Audit did not check whether the other files can be installed."
	for name, tc := range map[string]struct {
		files map[string]string
		fixes map[string]string
		set   string
		at    string // each changed line
		says  []string
		lacks string
		more  map[string]setRelease
	}{
		"both include one file": {map[string]string{"requirements.txt": "-r base.txt\nb==1\n", "requirements-x.txt": "-r base.txt\nb==2\n", "base.txt": "a==1\n"},
			map[string]string{"a": "2"}, "found; fix a 2; needed b 2", "a 1 2 base.txt:1; b 1 2 requirements.txt:2",
			[]string{apart("b", both), fits, "Fixes the one vulnerable package"}, "No ordered plan", nil},
		"only one has a fix": {map[string]string{"requirements.txt": "a==1\nb==1\n", "requirements-x.txt": "b==3\n"},
			map[string]string{"a": "2"}, "found; fix a 2; needed b 2", "a 1 2 requirements.txt:1; b 1 2 requirements.txt:2",
			[]string{apart("b", both), fits}, "No ordered plan", nil},
		"both change one package": {map[string]string{"requirements.txt": "a==1\nb==1\n", "requirements-x.txt": "b==2\n"},
			map[string]string{"b": "3"}, "found; fix b 3; fix b 3", "b 1 3 requirements.txt:2; b 2 3 requirements-x.txt:1",
			[]string{apart("b", both), "Fixes all 2"}, "No ordered plan", nil},
		// The box and the details tell the two changes of b apart.
		"the same package twice": {map[string]string{"requirements.txt": "b==1\n", "requirements-x.txt": "b==2\n", "requirements-z.txt": "d==1\n"},
			map[string]string{"b": "3"}, "found; fix b 3; fix b 3", "b 1 3 requirements.txt:1; b 2 3 requirements-x.txt:1",
			[]string{apart("b", both), "b 1, b 2"}, "requirements-z.txt", nil},
		"another package too": {map[string]string{"requirements.txt": "a==1\nb==1\nc==1\n", "requirements-x.txt": "b==3\nc==2\n"},
			map[string]string{"a": "2"}, "found; fix a 2; needed b 2", "a 1 2 requirements.txt:1; b 1 2 requirements.txt:2",
			[]string{apart("b and c", both)}, "No ordered plan", nil},
		// c 2 does not fit in the file with b, and the other one gets it, whatever the names of the files are.
		"a fix that one file refuses": {map[string]string{"requirements.txt": "b==1\nc==1\nw==2\n", "requirements-a.txt": "c==1\nd==1\nw==1\n"},
			map[string]string{"c": "2", "d": "2"}, "found; fix c 2; without c [b 1 <2]; without d [c 2 <2]", "c 1 2 requirements-a.txt:1",
			[]string{"Fixes 0 of 2", "The set puts c 2 in requirements-a.txt. requirements.txt keeps c 1, because b 1 needs c <2. c counts as still open.", "requirements-a.txt keeps d 1, because c 2 needs d <2."}, "No ordered plan",
			map[string]setRelease{"b@1": needs("c<2"), "b@2": needs("c<2"), "b@3": needs("c<2"), "c@2": needs("d<2"), "d@1": free, "d@2": free}},
		"the same with other names": {map[string]string{"requirements-x.txt": "b==1\nc==1\nw==2\n", "requirements.txt": "c==1\nd==1\nw==1\n"},
			map[string]string{"c": "2", "d": "2"}, "found; fix c 2; without c [b 1 <2]; without d [c 2 <2]", "c 1 2 requirements.txt:1",
			[]string{"Fixes 0 of 2", "The set puts c 2 in requirements.txt. requirements-x.txt keeps c 1, because b 1 needs c <2. c counts as still open.", "requirements.txt keeps d 1, because c 2 needs d <2."}, "No ordered plan",
			map[string]setRelease{"b@1": needs("c<2"), "b@2": needs("c<2"), "b@3": needs("c<2"), "c@2": needs("d<2"), "d@1": free, "d@2": free}},
		"files that share no line": {map[string]string{"requirements.txt": "a==1\nb==1\nw==1\n", "requirements-x.txt": "b==1\nd==1\nw==2\n"},
			map[string]string{"a": "2"}, "found; fix a 2; needed b 2", "a 1 2 requirements.txt:1; b 1 2 requirements.txt:2", nil, "No ordered plan", nil},
		"one version, two new ones": {map[string]string{"requirements.txt": "z==1\nb==1\nw==1\n", "requirements-x.txt": "y==1\nb==1\nw==2\n"},
			map[string]string{"z": "2", "y": "2"}, "found; fix y 2; fix z 2; needed b 3; needed b 2", "y 1 2 requirements-x.txt:1; z 1 2 requirements.txt:1; b 1 3 requirements-x.txt:2; b 1 2 requirements.txt:2",
			[]string{fits, "b 1 to 3, y, b 1 to 2, z"}, "these versions fit together", map[string]setRelease{"z@1": free, "z@2": needs("b==2"), "y@1": free, "y@2": needs("b>=3")}},
		"no set": {map[string]string{"requirements.txt": "a==1\nb==1\nd==1\n", "requirements-x.txt": "b==2\n"},
			map[string]string{"a": "2"}, "none no_fix_fits; without a [a 2 b >=2] [d 1 b <2]", "",
			[]string{apart("b", both) + " No set of versions fits together with any of the fixes."}, fits, nil},
		// One file with two versions is no environment, and nothing says which line counts.
		"two versions in one file": {map[string]string{"requirements.txt": "a==1\nb==1\nb==2\n", "requirements-x.txt": "b==3\n"},
			map[string]string{"a": "2"}, "not_known two_versions b requirements.txt:3", "", []string{"the package has two versions in the files"}, fits, nil},
	} {
		p := made()
		p.Fixes = tc.fixes
		p.Releases["d@1"] = needs("b<2")
		for _, id := range []string{"c@1", "c@2", "w@1", "w@2"} {
			p.Releases[id] = free
		}
		maps.Copy(p.Releases, tc.more)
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

// The second search on a newer Python reads the files again for that one.
func TestFilesOnANewerPython(t *testing.T) {
	parallel(t)
	fakeTools(t)
	p := made()
	fix := p.Releases["a@2"]
	fix.Python = ">=3.10"
	p.Releases["a@2"] = fix
	for name, tc := range map[string]struct {
		files map[string]string
		want  string
	}{
		"two files that disagree only there": {map[string]string{"requirements.txt": "a==1\nb==1; python_version >= '3.9'\n", "requirements-dev.txt": "b==3; python_version >= '3.9'\n"},
			"found; fix a 2; needed b 2"},
		// Without the pin that has the fix there is nothing to find, and what stands in the way today stays.
		"the fix does not count there": {map[string]string{"requirements.txt": "a==1; python_version < '3.9'\nb==1\n"}, "none no_fix_fits; without a [a 2 Python >=3.10]"},
	} {
		tc.files[".python-version"] = "3.8\n"
		out, _ := setRun(t, p, tc.files)
		if got := setText(t, out); got != tc.want {
			t.Errorf("%s: %s", name, got)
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
	installs := func(a, b pythonRun) bool {
		return slices.ContainsFunc(a.Sources, func(s pythonSource) bool { return s.Source == b.Source })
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
		for _, entry := range firstInputs(tc.inputs, installs) {
			got = append(got, entry.Source)
		}
		if strings.Join(got, " ") != tc.want {
			t.Errorf("%s: %q", name, got)
		}
	}
}
