package lifecycle

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

var assessed = time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)

func harness(t *testing.T) *freshness.Snapshot {
	t.Helper()
	data, err := os.ReadFile("../../testdata/runtime/schedules/harness.json")
	if err != nil {
		t.Fatal(err)
	}
	s, err := freshness.LoadSnapshot(data)
	if err == nil {
		err = s.Validate()
	}
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestNormalize pins the declaration forms of §4.1: exact releases, lines, floors, ranges and
// floating or unsupported text, by source.
func TestNormalize(t *testing.T) {
	s := harness(t)
	for _, tc := range []struct {
		runtime, source, field, text string
		kind                         string
		lines                        []string
	}{
		{"node", "nvmrc", "", "16.20.2", "exact", []string{"16"}},
		{"node", "nvmrc", "", "v20", "line", []string{"20"}},
		{"node", "nvmrc", "", "20.x", "line", []string{"20"}},
		{"node", "nvmrc", "", "lts/*", "floating", nil},
		{"node", "node_version_file", "", "lts/iron", "floating", nil},
		{"node", "engines", "", ">=16", "floor", []string{"16"}},
		{"node", "engines", "", "^18 || ^20", "range", []string{"18"}},
		{"node", "engines", "", "*", "missing_minimum", nil},
		{"python", "python_version_file", "", "3.9.18", "exact", []string{"3.9"}},
		{"python", "python_version_file", "", "3.12", "line", []string{"3.12"}},
		{"python", "python_version_file", "", "pypy3.10", "unsupported_implementation", nil},
		{"python", "requires_python", "", ">=3.7", "floor", []string{"3.7"}},
		{"python", "requires_python", "", ">=3.9,<3.13", "range", []string{"3.9"}},
		{"python", "poetry_python", "", "^3.10", "range", []string{"3.10"}},
		{"python", "lock_requires_python", "metadata.python-versions", "^3.7", "range", []string{"3.7"}},
		{"python", "lock_requires_python", "requires-python", ">=3.8", "floor", []string{"3.8"}},
		{"python", "detector_interpreter", "", "3.12.7", "exact", []string{"3.12"}},
		{"python", "detector_interpreter", "", "unknown", "unresolved", nil},
		{"php", "composer_require", "", "^7.3 || ^8.1", "range", []string{"7.3"}},
		{"php", "composer_require", "", ">=8.1", "floor", []string{"8.1"}},
		{"php", "composer_platform", "", "8.1.27", "exact", []string{"8.1"}},
		{"php", "composer_platform", "", "false", "disabled", nil},
		{"php", "php_version_file", "", "8.3", "line", []string{"8.3"}},
		{"node", "runtime_evidence", "", "22.11.0", "exact", []string{"22"}},
	} {
		n, known := normalizeText(tc.runtime, tc.source, tc.field, tc.text, s)
		if !known || n.kind != tc.kind || !slices.Equal(n.lines, tc.lines) {
			t.Errorf("%s %s %q: %s %v, want %s %v", tc.runtime, tc.source, tc.text, n.kind, n.lines, tc.kind, tc.lines)
		}
	}
	for _, tc := range []struct {
		runtime, tag, kind string
		lines              []string
	}{
		{"node", "24", "line", []string{"24"}}, {"node", "24-alpine", "line", []string{"24"}},
		{"node", "24.11.1", "exact", []string{"24"}}, {"python", "3.11-slim", "line", []string{"3.11"}},
		{"python", "3.9-slim-bookworm", "line", []string{"3.9"}}, {"php", "8.3-fpm", "line", []string{"8.3"}},
		{"python", "3", "floating", nil}, {"php", "8", "floating", nil}, {"node", "lts", "floating", nil},
		{"node", "", "floating", nil}, {"node", "latest", "floating", nil},
	} {
		if n := containerTag(tc.runtime, tc.tag); n.kind != tc.kind || !slices.Equal(n.lines, tc.lines) {
			t.Errorf("%s:%s: %s %v", tc.runtime, tc.tag, n.kind, n.lines)
		}
	}
}

// files serves an in-memory tree as Input.Files does.
func files(tree map[string]string) func(string) ([]byte, error) {
	return func(rel string) ([]byte, error) {
		if data, ok := tree[rel]; ok {
			return []byte(data), nil
		}
		return nil, fs.ErrNotExist
	}
}

func capture(t *testing.T, projects []model.Project, tree map[string]string, s *freshness.Snapshot) Raw {
	t.Helper()
	raw, err := Discover(Input{Projects: projects, Files: files(tree), Schedule: s, AssessedAt: assessed, CapturedBy: "run"})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func row(t *testing.T, r model.Runtimes, project, environment string) model.RuntimeRow {
	t.Helper()
	for _, row := range r.Summary {
		if row.Project == project && row.Environment == environment {
			return row
		}
	}
	t.Fatalf("no %s %s row", project, environment)
	return model.RuntimeRow{}
}

// TestDeriveRules: an exact pin governs over a floor, single-valued pins that differ conflict,
// suggestions never fall below the project floor, and a project without a deployed row says so.
func TestDeriveRules(t *testing.T) {
	s := harness(t)
	projects := []model.Project{{Dir: ".", Ecosystem: "npm"}, {Dir: "pins", Ecosystem: "npm"}, {Dir: "none", Ecosystem: "npm"}}
	raw := capture(t, projects, map[string]string{
		"package.json":       `{}`,
		".nvmrc":             "20.11.0\n",
		"pins/package.json":  `{"engines":{"node":">=22"}}`,
		"pins/.nvmrc":        "18\n",
		"pins/.node-version": "20\n",
	}, s)
	derived, err := Derive(raw, s)
	if err != nil {
		t.Fatal(err)
	}
	local := row(t, derived, ".", "local")
	if local.Governing != "exact" || local.Status != "eol" || local.Suggested != "24" {
		t.Errorf("root local: %+v", local)
	}
	// The local pins conflict; their suggestion is never below the project's engines floor.
	if pins := row(t, derived, "pins", "local"); !pins.Conflict || len(pins.Lines) != 2 || pins.Lines[0].Line != "18" ||
		pins.Lines[1].Line != "20" || freshness.CompareLineKeys(pins.Suggested, "22") < 0 {
		t.Errorf("pins local: %+v", pins)
	}
	if inherited := row(t, derived, "none", "local"); inherited.Lines[0].Line != "20" ||
		rowBinding(derived, inherited) != "inherited" {
		t.Errorf("none inherits the root .nvmrc: %+v", inherited)
	}
	none := row(t, derived, "none", "project")
	if none.Status != "unknown" || !slices.Contains(none.Reasons, "no_declaration") || !slices.Contains(none.Limits, "deployment_unobserved") {
		t.Errorf("none: %+v", none)
	}
	if _, err := Derive(raw, nil); err == nil {
		t.Error("derived without the snapshot the object names")
	}
}

func rowBinding(r model.Runtimes, row model.RuntimeRow) string {
	for _, d := range r.Declarations {
		if d.ID == row.Declarations[0] {
			return d.Binding
		}
	}
	return ""
}

// TestValidateRefusesTampering: closed codes, provenance, order, projects, schedule and the
// declared text are all checked.
func TestValidateRefusesTampering(t *testing.T) {
	s := harness(t)
	projects := []model.Project{{Dir: ".", Ecosystem: "npm"}}
	raw := capture(t, projects, map[string]string{"package.json": `{"engines":{"node":">=16"}}`, ".nvmrc": "16.20.2\n"}, s)
	recognized := []Project{{Project: ".", Ecosystem: "npm", Status: "recognized"}}
	if err := Validate(raw, recognized, s); err != nil {
		t.Fatal(err)
	}
	clone := func(edit func(r *Raw)) Raw {
		r := raw
		r.Declarations = slices.Clone(raw.Declarations)
		r.Limits = slices.Clone(raw.Limits)
		edit(&r)
		return r
	}
	for name, r := range map[string]Raw{
		"unknown kind":    clone(func(r *Raw) { r.Declarations[0].Kind = "guess" }),
		"changed line":    clone(func(r *Raw) { r.Declarations[1].Normalized = []string{"18"} }),
		"unsorted":        clone(func(r *Raw) { slices.Reverse(r.Declarations) }),
		"duplicate":       clone(func(r *Raw) { r.Declarations[1].ID = r.Declarations[0].ID }),
		"absolute file":   clone(func(r *Raw) { r.Declarations[0].File = "/etc/package.json" }),
		"schedule":        clone(func(r *Raw) { r.Schedule.SHA256 = strings.Repeat("0", 64) }),
		"unknown limit":   clone(func(r *Raw) { r.Limits = append(r.Limits, "anything") }),
		"wrong ecosystem": clone(func(r *Raw) { r.Declarations[0].Runtime = "python" }),
	} {
		if err := Validate(r, recognized, s); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if err := Validate(raw, []Project{{Project: "other", Ecosystem: "npm", Status: "recognized"}}, s); err == nil {
		t.Error("accepted an object of other projects")
	}
}

// TestReadLimits: an unreadable file is a limit, an absent one is silent, and an excluded
// project is named without rows.
func TestReadLimits(t *testing.T) {
	s := harness(t)
	unreadable := errors.New("not a regular file")
	read := func(rel string) ([]byte, error) {
		switch path.Base(rel) {
		case ".python-version":
			return nil, unreadable
		case "requirements.txt":
			return []byte("zz==1\n"), nil
		}
		return nil, fs.ErrNotExist
	}
	raw, err := Discover(Input{Projects: []model.Project{{Dir: "api", Ecosystem: "python"}, {Dir: "web", Ecosystem: "npm", Status: "excluded"}},
		Files: read, Schedule: s, AssessedAt: assessed, CapturedBy: "run"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(raw.Limits, []string{"runtime_declaration_unreadable:api/.python-version", "runtime_project_excluded:web"}) ||
		len(raw.Projects) != 1 || len(raw.Declarations) != 0 {
		t.Fatalf("limits %v projects %v declarations %v", raw.Limits, raw.Projects, raw.Declarations)
	}
}
