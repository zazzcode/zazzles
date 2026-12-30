package cli

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// answerPins makes the stand-in for pip-audit answer for the lines that it gets.
const answerPins = `sep=""; found=""; printf '{"fixes":[],"dependencies":['
while read -r line; do
  case "$line" in
    django==*) printf '%s{"name":"django","version":"3.2.0","vulns":[{"id":"GHSA-2222-3333-4444","fix_versions":["3.2.25"]}]}' "$sep"; sep=,; found=1 ;;
    pytest==*) printf '%s{"name":"pytest","version":"8.3.4","vulns":[]}' "$sep"; sep=, ;;
  esac
done < "$2"
printf ']}'
if [ "$found" ]; then exit 1; fi`

// The production file is audited when the development file only names it with -c.
func TestRunAuditsAConstrainingFile(t *testing.T) {
	parallel(t)
	const (
		django = "django==3.2.0\n"
		dev    = "requirements-dev.txt dev audited"
		prod   = "requirements.txt prod audited"
	)
	for _, tc := range []struct {
		name   string
		files  map[string]string
		args   []string
		exit   int
		inputs string
		found  string
		limit  string // the file that is left out
	}{
		{"-c", map[string]string{"requirements.txt": django, "requirements-dev.txt": "-c requirements.txt\npytest==8.3.4\n"}, nil, 0,
			dev + "; " + prod, "django prod", ""},
		{"-c, production only", map[string]string{"requirements.txt": django, "requirements-dev.txt": "-c requirements.txt\npytest==8.3.4\n"}, []string{"--scope", "prod"}, 0,
			prod, "django prod", ""},
		{"-c and -r", map[string]string{"requirements.txt": django, "requirements-dev.txt": "-c requirements.txt\n-r requirements.txt\npytest==8.3.4\n"}, nil, 0,
			dev + "; " + prod, "django prod", ""},
		// pip refuses it too. Both files are named, and nothing is said to be clean.
		{"a cycle", map[string]string{"requirements.txt": "-c requirements-dev.txt\n" + django, "requirements-dev.txt": "-c requirements.txt\npytest==8.3.4\n"}, nil, 3,
			"requirements-dev.txt dev failed; requirements.txt prod failed", "", ""},
		{"a constraints file", map[string]string{"requirements.txt": "-c constraints.txt\n" + django, "constraints.txt": "pytest==8.3.4\n"}, nil, 0,
			prod, "django prod", "constraints.txt"},
		{"constraints beside the requirements", map[string]string{"requirements/base.txt": "-c constraints.txt\n" + django, "requirements/constraints.txt": "pytest==8.3.4\n"}, nil, 0,
			"requirements/base.txt prod audited", "django prod", "requirements/constraints.txt"},
		// Without an advisory in what is checked, the one sentence of the result names the file.
		{"nothing found", map[string]string{"requirements.txt": "-c constraints.txt\npytest==8.3.4\n", "constraints.txt": django}, nil, 0,
			prod, "", "constraints.txt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setenv(t, "PATH", t.TempDir())
			parent := t.TempDir()
			target, out := filepath.Join(parent, "target"), filepath.Join(parent, "out")
			for name, data := range tc.files {
				put(t, filepath.Join(target, name), []byte(data))
			}
			pythonToolOnScan(t, "pip-audit", "2.10.1", "", nil, 0, answerPins)
			expect(t, tc.exit, testEnv(), append([]string{"run", "--target", target, "--out", out}, tc.args...)...)
			f := findings(t, out)
			var inputs, found []string
			for _, in := range f.Projects[0].PythonInputs {
				inputs = append(inputs, in.Source+" "+in.Scope+" "+in.Status)
			}
			for _, l := range f.Projects[0].Libraries {
				if len(l.Advisories) > 0 {
					found = append(found, l.Name+" "+l.Scope)
				}
			}
			if got := strings.Join(inputs, "; "); got != tc.inputs {
				t.Errorf("inputs %q, want %q", got, tc.inputs)
			}
			if got := strings.Join(found, "; "); got != tc.found {
				t.Errorf("found %q, want %q", got, tc.found)
			}
			if tc.limit == "" {
				return
			}
			says := map[string]string{"report.html": tc.limit, "remediation-plan.html": "The packages in the constraints file `" + tc.limit + "` that no requirements file lists."}
			if tc.found == "" {
				says["digest.md"] = "No known advisories found. Not checked: the packages in the constraints file `" + tc.limit + "` that no requirements file lists."
			}
			for file, text := range says {
				if !strings.Contains(string(get(t, filepath.Join(out, file))), text) {
					t.Errorf("%s lacks %q", file, text)
				}
			}
		})
	}
}

// A file that serves one project as constraints can be audited as an input of another one. Only a file that this run
// does not audit is named.
func TestConstraintsThatTheRunAudits(t *testing.T) {
	parallel(t)
	const pin, django = "pytest==8.3.4\n", "django==3.2.0\n"
	lines := func(text string) string {
		return "the packages in the constraints file `" + text + "` that no requirements file lists"
	}
	for _, tc := range []struct {
		name  string
		files map[string]string
		scope string
		exit  int
		named string // the file that is left out
	}{
		{"an input of another project", map[string]string{"requirements-dev.txt": "-c app/requirements.txt\n" + pin, "app/requirements.txt": django}, "all", 0, ""},
		// Discovery meets this folder in another place.
		{"with another order of the names", map[string]string{"requirements-dev.txt": "-c (app)/requirements.txt\n" + pin, "(app)/requirements.txt": django}, "all", 0, ""},
		{"two projects below", map[string]string{"b/requirements.txt": "-c app/requirements.txt\n" + pin, "b/app/requirements.txt": pin, "a/requirements.txt": pin}, "all", 0, ""},
		// No tool for the lockfile is there, so the run is incomplete.
		{"the other project has a lockfile", map[string]string{"requirements.txt": "-c app/requirements.txt\n" + pin, "app/requirements.txt": django, "app/uv.lock": "version = 1\n"}, "all", 3, "app/requirements.txt"},
		{"an input that the scope leaves out", map[string]string{"requirements.txt": "-c app/requirements-dev.txt\n" + pin, "app/requirements-dev.txt": django}, "prod", 3, "app/requirements-dev.txt"},
		{"the same with every scope", map[string]string{"requirements.txt": "-c app/requirements-dev.txt\n" + pin, "app/requirements-dev.txt": django}, "all", 0, ""},
		{"installed by a production file", map[string]string{"requirements.txt": "-r requirements-test.txt\n", "requirements-more.txt": "-c requirements-test.txt\n" + pin, "requirements-test.txt": pin}, "prod", 0, ""},
		{"only for development, production asked", map[string]string{"requirements.txt": pin, "requirements-dev.txt": "-c dev-constraints.txt\n" + pin, "dev-constraints.txt": django}, "prod", 0, ""},
		{"only for development, all asked", map[string]string{"requirements.txt": pin, "requirements-dev.txt": "-c dev-constraints.txt\n" + pin, "dev-constraints.txt": django}, "all", 0, "dev-constraints.txt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setenv(t, "PATH", t.TempDir())
			parent := t.TempDir()
			target, out := filepath.Join(parent, "target"), filepath.Join(parent, "out")
			for name, data := range tc.files {
				put(t, filepath.Join(target, name), []byte(data))
			}
			pythonToolOnScan(t, "pip-audit", "2.10.1", "", nil, 0, answerPins)
			expect(t, tc.exit, testEnv(), "run", "--target", target, "--out", out, "--scope", tc.scope)
			var named []string
			for _, limit := range findings(t, out).Limits {
				if _, file, ok := strings.Cut(limit, model.LimitConstraintsOnly); ok {
					named = append(named, file)
				}
			}
			if got := strings.Join(named, " "); got != tc.named {
				t.Errorf("limits name %q, want %q", got, tc.named)
			}
			for _, file := range []string{"digest.md", "remediation-plan.html"} {
				text := strings.ToLower(string(get(t, filepath.Join(out, file))))
				if said := strings.Contains(text, "in the constraints file"); said && tc.named == "" || file != "digest.md" && tc.named != "" && !strings.Contains(text, lines(tc.named)) {
					t.Errorf("%s: a constraints file is named: %t", file, said)
				}
			}
		})
	}
}

// A line that one file installs and another one obeys as a constraint has one version, and both have to accept it.
func TestSetWithAConstrainingFile(t *testing.T) {
	parallel(t)
	fakeTools(t)
	free := setRelease{Needs: []string{}, Wheels: []string{"py3-none"}, Published: "2026-01-01"}
	needs := func(text string) setRelease {
		r := free
		r.Needs = []string{text}
		return r
	}
	const both = "a==1\nb==1\n"
	for name, tc := range map[string]struct {
		files map[string]string
		want  string
		at    string
	}{
		"nothing in the way": {map[string]string{"requirements.txt": both, "requirements-dev.txt": "-c requirements.txt\nd==1\n"},
			"found; fix a 2; needed b 2", "requirements.txt:1 requirements.txt:2"},
		"the development file asks for the package": {map[string]string{"requirements.txt": both, "requirements-dev.txt": "-c requirements.txt\na\nd==1\n"},
			"found; fix a 2; needed b 2", "requirements.txt:1 requirements.txt:2"},
		"it refuses the new version": {map[string]string{"requirements.txt": both, "requirements-dev.txt": "-c requirements.txt\ntool==1\n"},
			"none no_fix_fits; without a [a 2 b >=2] [tool 1 b <2]", ""},
		// tool 1 asks for b, so the version that the production file states counts for it.
		"it refuses it, and a third file is apart": {map[string]string{"requirements.txt": both, "requirements-dev.txt": "-c requirements.txt\ntool==1\n", "requirements-z.txt": "b==3\n"},
			"none no_fix_fits; without a [a 2 b >=2] [tool 1 b <2]", ""},
		// The production file is installed by itself too, although another file names it.
		"a third file is apart": {map[string]string{"requirements.txt": both, "requirements-dev.txt": "-c requirements.txt\nd==1\n", "requirements-z.txt": "b==3\n"},
			"found; fix a 2; needed b 2", "requirements.txt:1 requirements.txt:2"},
		"-c and -r": {map[string]string{"requirements.txt": both, "requirements-dev.txt": "-c requirements.txt\n-r requirements.txt\nd==1\n"},
			"found; fix a 2; needed b 2", "requirements.txt:1 requirements.txt:2"},
		"an address in it": {map[string]string{"requirements.txt": both + "git+https://github.com/example/c@main\n", "requirements-dev.txt": "-c requirements.txt\nd==1\n"},
			"found; fix a 2; needed b 2; not checked c requirements.txt address", "requirements.txt:1 requirements.txt:2"},
	} {
		p := made()
		p.Releases["d@1"], p.Releases["tool@1"] = free, needs("b<2")
		tc.files[".python-version"] = "3.13\n"
		out, _ := setRun(t, p, tc.files)
		if got := setText(t, out); got != tc.want {
			t.Errorf("%s:\ngot  %s\nwant %s", name, got, tc.want)
			continue
		}
		var at []string
		for _, c := range bundleFindings(t, out).Projects[0].PinSet.Changes {
			for _, line := range c.At {
				at = append(at, fmt.Sprintf("%s:%d", line.File, line.Line))
			}
		}
		if got := strings.Join(at, " "); got != tc.at {
			t.Errorf("%s: the lines %q, want %q", name, got, tc.at)
		}
	}
}
