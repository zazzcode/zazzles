package lifecycle

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	python "github.com/zazzcode/zazzles/audit/internal/parse/python"
)

// TestCandidateOnLine: a release's Requires-Python is judged over the whole projected line, and
// one that admits none of it names the newer line it needs only when it admits no older line.
func TestCandidateOnLine(t *testing.T) {
	schedule := harness(t)
	for _, tc := range []struct{ requires, status, reason string }{
		{">=3.8", "conditional", ""},
		{">=3.12.4", "conditional", "patch_dependent"},
		{">=3.13", "blocked", "requires_newer_than_recommended:3.13"},
		{"!=3.12.*", "blocked", "excludes_recommended:!=3.12.*"},
		{"<3.12", "blocked", "excludes_recommended:<3.12"},
		{">=4.0", "blocked", "requires_unscheduled_line:>=4.0"},
		{"~=banana", "unknown", "runtime_selector_unknown"},
	} {
		if status, reason := CandidateOnLine(tc.requires, "3.12", schedule); status != tc.status || reason != tc.reason {
			t.Errorf("%s: %s %s, want %s %s", tc.requires, status, reason, tc.status, tc.reason)
		}
	}
}

// TestProjectedStatus: a release the line admits is conditional only when nothing but the
// runtime holds it. One admitted on part of the line, which the projected assessment can only
// leave open, stays conditional and patch dependent; any other hold makes it unknown with that
// hold, still patch dependent.
func TestProjectedStatus(t *testing.T) {
	for _, tc := range []struct {
		status, why   string
		found         bool
		hold          string
		want, wantWhy string
		patch         bool
	}{
		{"conditional", "", true, "", "conditional", "", false},
		{"conditional", "", false, "release_age", "unknown", "release_age", false},
		{"conditional", "patch_dependent", false, "runtime_selector_unknown", "conditional", "patch_dependent", true},
		{"conditional", "patch_dependent", false, "release_age", "unknown", "release_age", true},
		{"conditional", "patch_dependent", false, "peer_conflict", "unknown", "peer_conflict", true},
		{"blocked", "requires_newer_than_recommended:3.13", false, "runtime_incompatible", "blocked", "requires_newer_than_recommended:3.13", false},
	} {
		status, why, patch := ProjectedStatus(tc.status, tc.why, tc.found, tc.hold)
		if status != tc.want || why != tc.wantWhy || patch != tc.patch {
			t.Errorf("%+v: %s %s %t", tc, status, why, patch)
		}
	}
}

// TestProjectedPolicyAndLimits: the projected policy matches a line token over the whole line
// and leaves the base policy for a release; marker limits name what keeps a marker open.
func TestProjectedPolicyAndLimits(t *testing.T) {
	policy := ProjectedPolicy(facts.VersionPolicy{Match: model.MatchPythonSpecifier})
	for _, tc := range []struct {
		version, specifier string
		match, known       bool
	}{
		{"line:3.12", ">=3.10", true, true},
		{"line:3.12", ">=3.13", false, true},
		{"line:3.12", ">=3.12.4", false, false},
		{"3.12.7", ">=3.12.4", true, true},
	} {
		if match, known := policy.Match(tc.version, tc.specifier); match != tc.match || known != tc.known {
			t.Errorf("%s %s: %t %t", tc.version, tc.specifier, match, known)
		}
	}
	env := ProjectedEnvironment(map[string]string{"sys_platform": "linux"}, "3.12")
	if env["python_version"] != "3.12" || env["python_full_version"] != "line:3.12" || env["sys_platform"] != "linux" {
		t.Errorf("environment %v", env)
	}
	got := MarkerLimits("platform_python_implementation == 'PyPy' and platform_machine == 'arm64' and python_full_version >= '3.12.4'", env)
	if !slices.Equal(got, []string{"implementation_unknown", "marker_unbound:platform_machine", "patch_dependent"}) {
		t.Errorf("limits %v", got)
	}
	// A python_full_version comparison the line decides is not patch dependent, even when another
	// variable keeps the marker open; a flipped comparison is read the same way.
	for marker, want := range map[string][]string{
		"python_full_version >= '3.8' and platform_machine == 'arm64'":    {"marker_unbound:platform_machine"},
		"'3.12.4' <= python_full_version and platform_machine == 'arm64'": {"marker_unbound:platform_machine", "patch_dependent"},
		"python_full_version < '3.13' or os_name == 'nt'":                 {"marker_unbound:os_name"},
	} {
		got := MarkerLimits(marker, env)
		if slices.Sort(got); !slices.Equal(got, want) {
			t.Errorf("%s: limits %v, want %v", marker, got, want)
		}
	}
}

// TestPythonRequires: project and lock Requires-Python declarations read as PEP 440, with
// Poetry's forms rewritten and a lock's bare interpreter as an exact release or a line.
func TestPythonRequires(t *testing.T) {
	for _, tc := range []struct {
		source, field, text, want string
		ok                        bool
	}{
		{"requires_python", "project.requires-python", ">=3.9", ">=3.9", true},
		{"poetry_python", "tool.poetry.dependencies.python", "^3.9", ">=3.9,<4", true},
		{"lock_requires_python", "metadata.python-versions", "~3.9", ">=3.9,<3.10", true},
		{"lock_requires_python", "requires-python", ">=3.10", ">=3.10", true},
		{"lock_requires_python", "_meta.requires.python_full_version", "3.9.18", "==3.9.18", true},
		{"lock_requires_python", "_meta.requires.python_version", "3.9", "==3.9.*", true},
		{"environment_marker", "metadata.targets.requires_python", ">=3.11", ">=3.11", true},
		{"python_version_file", "", "3.9.18", "", false},
	} {
		got, ok := PythonRequires(model.RuntimeDeclaration{Runtime: "python", Source: tc.source, Field: tc.field, Declaration: tc.text})
		if got != tc.want || ok != tc.ok {
			t.Errorf("%s %s %q: %q %t, want %q %t", tc.source, tc.field, tc.text, got, ok, tc.want, tc.ok)
		}
	}
}

// TestFlatEdgeChanges: a requirements file keeps no graph edge for an entry its marker
// excludes or leaves open, so its entries are compared directly. An affected pin the line
// deselects is removed with its flag, a pin it selects is activated, a pin a patch-only marker
// leaves open is unknown and patch dependent, and a pin that requests extras is unknown with
// extras_unbound.
func TestFlatEdgeChanges(t *testing.T) {
	data := []byte("zz-web==1.0.0\nzz-backport==1.0.0; python_version < \"3.11\"\nzz-new==1.0.0; python_version >= \"3.12\"\n" +
		"zz-patch==1.0.0; python_full_version >= \"3.12.4\"\nzz-fast[speed]==1.0.0\n")
	current := map[string]string{"python_version": "3.9", "python_full_version": "3.9.18"}
	affected := map[string]bool{"requirements.txt#zz-backport@1.0.0": true}
	edges, limits := FlatEdgeChanges("requirements.txt", python.FlatEntries("requirements.txt", data), current,
		ProjectedEnvironment(current, "3.12"), affected)
	want := []facts.ProjectionEdge{
		{From: "requirements.txt", To: "requirements.txt#zz-backport@1.0.0", Marker: `python_version < "3.11"`, Change: "removed", Locked: true, Affected: true},
		{From: "requirements.txt", To: "requirements.txt#zz-new@1.0.0", Marker: `python_version >= "3.12"`, Change: "activated", Locked: true},
		{From: "requirements.txt", To: "requirements.txt#zz-patch@1.0.0", Marker: `python_full_version >= "3.12.4"`, Change: "unknown", Locked: true},
		{From: "requirements.txt", To: "requirements.txt#zz-fast@1.0.0", Change: "unknown", Locked: true},
	}
	if !slices.Equal(edges, want) {
		t.Errorf("edges %+v", edges)
	}
	slices.Sort(limits)
	if !slices.Equal(limits, []string{"extras_unbound:zz-fast", "marker_change_unverified", "patch_dependent"}) {
		t.Errorf("limits %v", limits)
	}
}
