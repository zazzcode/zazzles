package cli

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// uvLock writes a uv.lock. more has the further lines of a package, by its name and version.
func uvLock(requires string, packages []lockedPackage, more map[string]string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "version = 1\nrevision = 3\nrequires-python = %q\n", requires)
	for _, p := range packages {
		fmt.Fprintf(&b, "[[package]]\nname = %q\nversion = %q\nsource = { registry = \"https://pypi.org/simple\" }\n%s\n", p.name, p.version, more[p.name+" "+p.version])
	}
	return b.String()
}

// openPackages lists what stays open as "package version: reason", and checks that the counts, the severity at
// the end and the page have the same packages.
func openPackages(t *testing.T, out string, affected int) []string {
	t.Helper()
	p := onlyProject(t, out)
	if p.NoPlan != nil || p.Beside == nil || len(p.Ends) != 1 {
		t.Fatalf("no plan %+v, open %+v", p.NoPlan, p.Open)
	}
	page := htmlText(string(get(t, filepath.Join(out, planPageName))))
	var open []string
	for _, s := range p.Beside.StaysOpen {
		name := s.Packages[0].Name + " " + s.Packages[0].Version
		open = append(open, name+": "+s.Reason.Text)
		if !strings.Contains(page, name) {
			t.Errorf("the page does not name %s", name)
		}
	}
	cleared, end := p.Ends[0].Cleared, p.Beside.Severity[len(p.Beside.Severity)-1]
	if *p.Affected.Value != affected || cleared.Value == nil || *cleared.Value != affected-len(open) || end.Total() != len(open) {
		t.Errorf("cleared %+v of %+v, severity %+v, open %q", cleared, p.Affected, end, open)
	}
	if want := fmt.Sprintf("Fixes %d of %d", affected-len(open), affected); len(open) > 0 && !strings.Contains(page, want) {
		t.Errorf("the page does not say %q", want)
	}
	return open
}

var bothRanges = []string{">=3.9", "==3.12.4"}

// A vulnerable package that today's Python does not install stays open, with its name and what Audit knows about it.
func TestUnassessedPythonPackageStaysOpen(t *testing.T) {
	parallel(t)
	releases := map[string]string{"1.0.0": "", "1.0.5": "", "2.0.0": ">=3.9", "2.0.5": ">=3.9"}
	kestrel := lockedPackage{"kestrel", "1.0.0", "2.0.0", "7.5", releases}
	osprey := lockedPackage{"osprey", "1.0.0", "2.0.0", "9.8", releases}
	heron := lockedPackage{"heron", "1.0.0", "", "", nil}
	gull, later := lockedPackage{"gull", "1.0.0", "1.0.5", "9.8", releases}, lockedPackage{"gull", "2.0.0", "2.0.5", "5.0", releases}
	const notInstalled, notAssessed = "Not installed on Python 3.12.", "Audit did not assess it for Python 3.12."
	for _, tc := range []struct {
		name       string
		declared   []string
		vulnerable []lockedPackage
		others     []lockedPackage
		lock       map[string]string
		extra      string
		open       string
	}{
		{name: "for an older Python", declared: []string{"kestrel", "osprey; python_version < '3.11'"}, vulnerable: []lockedPackage{kestrel, osprey},
			open: "osprey 1.0.0: " + notInstalled},
		{name: "below a package for an older Python", declared: []string{"kestrel", "heron; python_version < '3.11'"}, vulnerable: []lockedPackage{kestrel, osprey},
			others: []lockedPackage{heron}, lock: map[string]string{"heron 1.0.0": `dependencies = [{ name = "osprey" }]`}, open: "osprey 1.0.0: " + notInstalled},
		{name: "two versions for two Pythons", declared: []string{"gull"}, vulnerable: []lockedPackage{gull, later},
			lock: map[string]string{"gull 1.0.0": `resolution-markers = ["python_full_version < '3.11'"]`, "gull 2.0.0": `resolution-markers = ["python_full_version >= '3.11'"]`},
			open: "gull 1.0.0: " + notInstalled},
		{name: "for another platform", declared: []string{"kestrel", "osprey; sys_platform == 'win32'"}, vulnerable: []lockedPackage{kestrel, osprey},
			open: "osprey 1.0.0: " + notAssessed},
		{name: "for another platform than the one of the project", declared: []string{"kestrel", "osprey; sys_platform == 'win32'"},
			vulnerable: []lockedPackage{kestrel, osprey}, extra: "[tool.uv]\nenvironments = [\"sys_platform == 'linux'\"]\n", open: "osprey 1.0.0: " + notAssessed},
		{name: "for an older Python and another platform", declared: []string{"kestrel", "osprey; python_version < '3.11' or sys_platform == 'win32'"},
			vulnerable: []lockedPackage{kestrel, osprey}, open: "osprey 1.0.0: " + notAssessed},
		{name: "two ways, and one is for another platform", declared: []string{"kestrel", "osprey; python_version < '3.11'", "heron; sys_platform == 'win32'"},
			vulnerable: []lockedPackage{kestrel, osprey}, others: []lockedPackage{heron}, lock: map[string]string{"heron 1.0.0": `dependencies = [{ name = "osprey" }]`},
			open: "osprey 1.0.0: " + notAssessed},
		{name: "perhaps part of an extra", declared: []string{"kestrel", "osprey; python_version < '3.11'", "heron[more]"}, vulnerable: []lockedPackage{kestrel, osprey},
			others: []lockedPackage{heron}, open: "osprey 1.0.0: " + notAssessed},
		{name: "an extra of the project", declared: []string{"kestrel"}, vulnerable: []lockedPackage{kestrel, osprey},
			extra: "[project.optional-dependencies]\nmore = [\"osprey\"]\n", open: "osprey 1.0.0: " + notAssessed},
		{name: "no longer in the project file", declared: []string{"kestrel"}, vulnerable: []lockedPackage{kestrel, osprey}, open: "osprey 1.0.0: " + notAssessed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, requires := range bothRanges {
				out := lockfilesRun(t, map[string]string{".python-version": "3.12.4\n", "pyproject.toml": projectFile(requires, tc.declared...) + tc.extra,
					"uv.lock": uvLock(requires, slices.Concat(tc.vulnerable, tc.others), tc.lock)}, map[string][]lockedPackage{"uv.lock": tc.vulnerable})
				if open := openPackages(t, out, 2); !slices.Equal(open, []string{tc.open}) {
					t.Errorf("%s: open %q, want %q", requires, open, tc.open)
				}
			}
		})
	}
}

// A package that only the new Python installs says so, whether the plan has a step for it or not. One for an older Python
// keeps its text.
func TestPackageThatTheNewPythonInstalls(t *testing.T) {
	parallel(t)
	releases := map[string]string{"1.0.0": "", "1.0.5": "", "2.0.0": ">=3.9", "2.0.5": ">=3.9"}
	kestrel := lockedPackage{"kestrel", "1.0.0", "2.0.0", "7.5", releases}
	osprey := lockedPackage{"osprey", "1.0.0", "2.0.0", "9.8", releases}
	wren := lockedPackage{"wren", "0.3.0", "", "9.8", map[string]string{"0.3.0": ""}}
	gull, later := lockedPackage{"gull", "1.0.0", "1.0.5", "9.8", releases}, lockedPackage{"gull", "2.0.0", "2.0.5", "5.0", releases}
	const open, way = ": Not installed on Python 3.9, but on Python 3.11.", "The upgrade of %s is blocked."
	const unsure = ": Audit did not assess it for Python 3.9, and Python 3.11 installs it."
	for _, tc := range []struct {
		name       string
		declared   []string
		vulnerable []lockedPackage
		lock       map[string]string
		open, way  string
		python     string // "" is 3.9.18
	}{
		{"with a step", []string{"kestrel", "osprey; python_version >= '3.10'"}, []lockedPackage{kestrel, osprey}, nil, "osprey 1.0.0" + open, fmt.Sprintf(way, "osprey to 2.0.0"), ""},
		{"an extra somewhere", []string{"kestrel", "osprey; python_version >= '3.10'", "heron[more]"}, []lockedPackage{kestrel, osprey}, nil, "osprey 1.0.0" + unsure, fmt.Sprintf(way, "osprey to 2.0.0"), ""},
		{"an extra somewhere, and no release", []string{"kestrel", "wren; python_version >= '3.10'", "heron[more]"}, []lockedPackage{kestrel, wren}, nil, "wren 0.3.0" + unsure, "Audit names no step for it.", ""},
		{"a Python that is not known", []string{"kestrel", "osprey; python_version >= '3.10'"}, []lockedPackage{kestrel, osprey}, nil, "kestrel 1.0.0: runtime unbound: python_full_version\nosprey 1.0.0: Audit did not assess it.", fmt.Sprintf(way, "osprey to 2.0.0"), "not known"},
		{"not the first line tried", []string{"kestrel", "osprey; python_version >= '3.10'"}, []lockedPackage{{"kestrel", "1.0.0", "2.0.0", "7.5", map[string]string{"1.0.0": "", "2.0.0": ">=3.13"}}, osprey}, nil, "kestrel 1.0.0: runtime incompatible: python_full_version >=3.13\nosprey 1.0.0: Not installed on Python 3.9, but on Python 3.13.", fmt.Sprintf(way, "osprey to 2.0.0"), ""},
		{"without a release", []string{"kestrel", "wren; python_version >= '3.10'"}, []lockedPackage{kestrel, wren}, nil, "wren 0.3.0" + open, "Audit names no step for it.", ""},
		{"two versions for two Pythons", []string{"gull"}, []lockedPackage{gull, later},
			map[string]string{"gull 1.0.0": `resolution-markers = ["python_full_version < '3.10'"]`, "gull 2.0.0": `resolution-markers = ["python_full_version >= '3.10'"]`},
			"gull 2.0.0" + open, fmt.Sprintf(way, "gull to 2.0.5"), ""},
		{"for an older Python", []string{"kestrel", "osprey; python_version < '3.9'"}, []lockedPackage{kestrel, osprey}, nil, "osprey 1.0.0: Not installed on Python 3.9.", "Audit names no step for it.", ""},
		{"for another platform", []string{"kestrel", "osprey; python_version >= '3.10' and sys_platform == 'win32'"}, []lockedPackage{kestrel, osprey}, nil,
			"osprey 1.0.0: Not installed on Python 3.9.", "Audit names no step for it.", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{".python-version": "3.9.18\n", "pyproject.toml": projectFile(">=3.9", tc.declared...), "uv.lock": uvLock(">=3.9", tc.vulnerable, tc.lock)}
			if tc.python != "" {
				delete(files, ".python-version")
				files["pyproject.toml"] = strings.Replace(files["pyproject.toml"], "requires-python = \">=3.9\"\n", "", 1)
			}
			out := lockfilesRun(t, files, map[string][]lockedPackage{"uv.lock": tc.vulnerable})
			if got := openPackages(t, out, 2); strings.Join(got, "\n") != tc.open {
				t.Fatalf("open %q, want %q", got, tc.open)
			}
			stays := onlyProject(t, out).Beside.StaysOpen
			if got := stays[len(stays)-1].Way.Text; got != tc.way {
				t.Errorf("way %q, want %q", got, tc.way)
			}
			if data := string(get(t, filepath.Join(out, "remediation.json"))); tc.name == "with a step" && !regexp.MustCompile(`"action": ?"upgrade-blocked",\s*"package": ?"osprey"[^}]*"current": ?"1.0.0",\s*"change_size": ?"major",\s*"refactor_required": ?true`).MatchString(data) {
				t.Error("the step has no size")
			}
		})
	}
}

// A package that two lockfiles have counts once, and it is fixed only when no lockfile keeps it.
func TestPackageOfTwoLockfilesCountsOnce(t *testing.T) {
	parallel(t)
	dunlin := lockedPackage{"dunlin", "1.0.0", "1.0.1", "7.5", map[string]string{"1.0.0": "", "1.0.1": ">=3.9"}}
	kestrel := lockedPackage{"kestrel", "1.0.0", "2.0.0", "9.8", map[string]string{"1.0.0": "", "2.0.0": ">=3.9"}}
	wren := lockedPackage{"wren", "0.3.0", "", "5.0", map[string]string{"0.3.0": ""}}
	older := func(lock string) string {
		return strings.Replace(lock, "name = \"kestrel\"\n", "name = \"kestrel\"\nmarkers = \"python_version < '3.11'\"\n", 1)
	}
	for _, tc := range []struct {
		name, second string
		packages     []lockedPackage
		change       func(string) string
		open         []string
	}{
		{"both are fixed", "pylock.toml", []lockedPackage{dunlin, kestrel}, nil, nil},
		{"one has no fix", "poetry.lock", []lockedPackage{dunlin, wren}, nil, []string{"wren 0.3.0: no clearing release"}},
		{"one lockfile has it for an older Python", "poetry.lock", []lockedPackage{dunlin, kestrel}, older,
			[]string{"kestrel 1.0.0: Not installed on Python 3.12 (poetry.lock)."}},
		{"one lockfile has no steps", "Pipfile.lock", []lockedPackage{dunlin, kestrel}, nil,
			[]string{"dunlin 1.0.0: Audit has no step for it in Pipfile.lock.", "kestrel 1.0.0: Audit has no step for it in Pipfile.lock."}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, requires := range bothRanges {
				second := pythonLockfile(tc.second, requires, tc.packages)
				if tc.change != nil {
					second = tc.change(second)
				}
				out := lockfilesRun(t, map[string]string{".python-version": "3.12.4\n", "pyproject.toml": projectFile(requires, tc.packages[0].name, tc.packages[1].name),
					"uv.lock": uvLock(requires, tc.packages, nil), tc.second: second}, map[string][]lockedPackage{"uv.lock": tc.packages, tc.second: tc.packages})
				if open := openPackages(t, out, 2); !slices.Equal(open, tc.open) {
					t.Errorf("%s: open %q, want %q", requires, open, tc.open)
				}
				if steps := planSteps(onlyProject(t, out)); !slices.Contains(steps, "dunlin 1.0.1") {
					t.Errorf("%s: steps %q", requires, steps)
				}
			}
		})
	}
}

// The rule is the same for the other projects that count packages.
func TestUnassessedPHPPackageStaysOpen(t *testing.T) {
	parallel(t)
	out := phpFixtureRunOn(t, "php-conflict", runtimeFixtureRegistry(t, "php-conflict"), func(target string) {
		file := filepath.Join(target, "composer.json")
		put(t, file, []byte(strings.Replace(string(get(t, file)), ",\n    \"zz/fixable\": \"^1.0\"", "", 1)))
	})
	if open, want := openPackages(t, out, 2), []string{"zz/fixable 1.0.0: Audit did not assess it."}; !slices.Equal(open, want) {
		t.Errorf("open %q, want %q", open, want)
	}
}
