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
	"github.com/zazzcode/zazzles/audit/internal/platform"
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

// TestNormalize pins the declaration forms: exact releases, lines, floors, ranges and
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
		{"node", "nvmrc", "", "12345", "unsupported_syntax", nil},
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
	if local.Governing != "exact" || local.Status != "eol" || local.Suggested != "26" ||
		local.SuggestedReason != freshness.ReasonNewestMaintained || local.Fallback != "24" {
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
	// The refusal names the declaration in a stable sentence, without internal values.
	changed := clone(func(r *Raw) { r.Declarations[1].Normalized = []string{"18"} })
	want := "invalid saved runtime lifecycle: declaration " + raw.Declarations[1].ID + " differs from its declared text"
	if err := Validate(changed, recognized, s); err == nil || err.Error() != want {
		t.Errorf("refusal %v, want %q", err, want)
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

// TestCleanedDeclarations: the saved text is cleaned before it is read, so invisible runes never
// hide a pin and the saved text still validates; only text over 256 bytes is cut, and it is then
// oversized. An oversized mark on text that was not cut is refused.
func TestCleanedDeclarations(t *testing.T) {
	s := harness(t)
	long := strings.Repeat(">=16.0.0 || ", 18) + ">=14"
	for _, tc := range []struct {
		name, nvmrc, engines string
		declaration, kind    string
		lines, limits        []string
	}{
		{name: "byte order mark", nvmrc: "\ufeff16.20.2\n", declaration: "16.20.2", kind: "exact", lines: []string{"16"}},
		{name: "zero-width space", nvmrc: "16.20.2\u200b\n", declaration: "16.20.2", kind: "exact", lines: []string{"16"}},
		{name: "220 bytes", engines: long, declaration: long, kind: "range", lines: []string{"14"}},
		{name: "300 bytes", engines: ">=16" + strings.Repeat(" ", 2) + strings.Repeat("x", 294), kind: "unresolved", limits: []string{"declaration_oversized"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tree := map[string]string{"package.json": `{}`}
			if tc.nvmrc != "" {
				tree[".nvmrc"] = tc.nvmrc
			}
			if tc.engines != "" {
				tree["package.json"] = `{"engines":{"node":"` + tc.engines + `"}}`
			}
			raw := capture(t, []model.Project{{Dir: ".", Ecosystem: "npm"}}, tree, s)
			if len(raw.Declarations) != 1 {
				t.Fatalf("declarations %+v", raw.Declarations)
			}
			d := raw.Declarations[0]
			if tc.declaration != "" && d.Declaration != tc.declaration || len(d.Declaration) > 256 || d.Kind != tc.kind ||
				!slices.Equal(d.Normalized, append([]string{}, tc.lines...)) || !slices.Equal(d.Limits, append([]string{}, tc.limits...)) {
				t.Errorf("declaration %+v", d)
			}
			if err := Validate(raw, []Project{{Project: ".", Ecosystem: "npm", Status: "recognized"}}, s); err != nil {
				t.Error(err)
			}
		})
	}
	raw := capture(t, []model.Project{{Dir: ".", Ecosystem: "npm"}}, map[string]string{"package.json": `{}`, ".nvmrc": "16.20.2\n"}, s)
	raw.Declarations[0].Kind, raw.Declarations[0].Normalized, raw.Declarations[0].Limits = "unresolved", []string{}, []string{"declaration_oversized"}
	if err := Validate(raw, []Project{{Project: ".", Ecosystem: "npm", Status: "recognized"}}, s); err == nil {
		t.Error("accepted an oversized mark on text that was not cut")
	}
}

// TestFloorsNeverConflict: only single-valued exact or line declarations conflict. Two floors or
// ranges in one row, such as requires-python and Poetry's python, or two pdm.lock targets, are
// listed together without a conflict.
func TestFloorsNeverConflict(t *testing.T) {
	s := harness(t)
	raw := capture(t, []model.Project{{Dir: ".", Ecosystem: "python"}}, map[string]string{
		"pyproject.toml": "[project]\nrequires-python = \">=3.8\"\n\n[tool.poetry.dependencies]\npython = \"^3.10\"\n",
		"pdm.lock":       "[metadata]\n[[metadata.targets]]\nrequires_python = \">=3.9\"\n[[metadata.targets]]\nrequires_python = \">=3.11\"\n",
	}, s)
	derived, err := Derive(raw, s)
	if err != nil {
		t.Fatal(err)
	}
	for _, environment := range []string{"project", "lock"} {
		if r := row(t, derived, ".", environment); r.Governing != "floor" || len(r.Lines) != 2 || r.Conflict {
			t.Errorf("%s row: %+v", environment, r)
		}
	}
}

// TestValidateRefsRederivesContainers: every container declaration is derived again from the
// saved platform images, through stage aliases and unresolved bases, so a changed line, role,
// text or binding is refused. A literal setup step is read again from its text.
func TestValidateRefsRederivesContainers(t *testing.T) {
	s := harness(t)
	dir := t.TempDir()
	tree := map[string]string{
		"package.json":             `{}`,
		"Dockerfile":               "FROM node:24 AS build\nRUN true\nFROM node:22-slim\n",
		"api/requirements.txt":     "zz==1\n",
		"api/Dockerfile":           "FROM python:3.12-slim AS base\nRUN true\nFROM base AS runtime\n",
		"web/composer.json":        `{}`,
		"web/Dockerfile":           "ARG PHP_VERSION\nFROM php:${PHP_VERSION}-fpm\n",
		".github/workflows/ci.yml": "on: push\njobs:\n  test:\n    runs-on: ubuntu-latest\n    steps:\n      - uses: actions/setup-node@v4\n        with:\n          node-version: 16\n",
	}
	for name, content := range tree {
		if err := os.MkdirAll(path.Join(dir, path.Dir(name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	images, _, limits, sites := platform.DiscoverRuntimes(dir)
	projects := []model.Project{{Dir: ".", Ecosystem: "npm"}, {Dir: "api", Ecosystem: "python"}, {Dir: "web", Ecosystem: "php"}}
	raw, err := Discover(Input{Projects: projects, Images: images, Steps: sites.Steps, Aliases: sites.Aliases, Bases: sites.Bases,
		PlatformLimits: limits, Files: files(tree), Schedule: s, AssessedAt: assessed, CapturedBy: "run"})
	if err != nil {
		t.Fatal(err)
	}
	recognized := []Project{{Project: ".", Ecosystem: "npm", Status: "recognized"}, {Project: "api", Ecosystem: "python", Status: "recognized"},
		{Project: "web", Ecosystem: "php", Status: "recognized"}}
	if err := Validate(raw, recognized, s); err != nil {
		t.Fatal(err)
	}
	if err := ValidateRefs(raw, images); err != nil {
		t.Fatal(err)
	}
	find := func(r Raw, match func(d model.RuntimeDeclaration) bool) *model.RuntimeDeclaration {
		for i := range r.Declarations {
			if match(r.Declarations[i]) {
				return &r.Declarations[i]
			}
		}
		t.Fatal("no matching declaration")
		return nil
	}
	final := func(d model.RuntimeDeclaration) bool { return d.Project == "." && d.Environment == "runtime" }
	alias := func(d model.RuntimeDeclaration) bool { return d.Project == "api" && d.Environment == "runtime" }
	unresolved := func(d model.RuntimeDeclaration) bool { return d.Project == "web" && d.Source == "container_stage" }
	if d := find(raw, alias); d.Kind != "line" || !slices.Equal(d.Normalized, []string{"3.12"}) || d.Declaration != "base" {
		t.Fatalf("alias declaration %+v", d)
	}
	if d := find(raw, unresolved); d.Kind != "unresolved" || !slices.Equal(d.Limits, []string{"variable_unresolved"}) || d.ServerRole != "server" {
		t.Fatalf("unresolved declaration %+v", d)
	}
	for name, edit := range map[string]func(r Raw){
		"container line": func(r Raw) { d := find(r, final); d.Kind, d.Normalized = "exact", []string{"24"} },
		"container text": func(r Raw) { find(r, final).Declaration = "node:24-slim" },
		"stage role":     func(r Raw) { find(r, final).StageRole = "build" },
		"binding":        func(r Raw) { find(r, final).Binding = "indirect" },
		"alias line":     func(r Raw) { find(r, alias).Normalized = []string{"3.13"} },
		"alias stage":    func(r Raw) { find(r, alias).Declaration = "other" },
		"unresolved line": func(r Raw) {
			d := find(r, unresolved)
			d.Kind, d.Normalized, d.Limits = "line", []string{"8.4"}, []string{}
		},
		"unresolved server": func(r Raw) { find(r, unresolved).ServerRole = "none" },
	} {
		r := raw
		r.Declarations = slices.Clone(raw.Declarations)
		for i := range r.Declarations {
			r.Declarations[i].Normalized = slices.Clone(r.Declarations[i].Normalized)
			r.Declarations[i].Limits = slices.Clone(r.Declarations[i].Limits)
		}
		edit(r)
		if err := ValidateRefs(r, images); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	setup := slices.Clone(raw.Declarations)
	r := raw
	r.Declarations = setup
	d := find(r, func(d model.RuntimeDeclaration) bool { return d.Source == "setup_node" })
	d.Normalized = []string{"24"}
	if err := Validate(r, recognized, s); err == nil {
		t.Error("accepted a setup-node literal whose line was changed")
	}
}

// TestMatrixIncludeExtendsList: a matrix list that matrix.include entries extend keeps the
// listed lines and says the included values were not read.
func TestMatrixIncludeExtendsList(t *testing.T) {
	s := harness(t)
	dir := t.TempDir()
	workflow := "on: push\njobs:\n  test:\n    runs-on: ubuntu-latest\n    strategy:\n      matrix:\n        node: [18, 20]\n" +
		"        include:\n          - node: 22\n    steps:\n      - uses: actions/setup-node@v4\n        with:\n          node-version: ${{ matrix.node }}\n"
	if err := os.MkdirAll(path.Join(dir, ".github/workflows"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path.Join(dir, ".github/workflows/ci.yml"), []byte(workflow), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, _, sites := platform.DiscoverRuntimes(dir)
	raw, err := Discover(Input{Projects: []model.Project{{Dir: ".", Ecosystem: "npm"}}, Steps: sites.Steps,
		Files: files(map[string]string{"package.json": `{}`}), Schedule: s, AssessedAt: assessed, CapturedBy: "run"})
	if err != nil {
		t.Fatal(err)
	}
	if len(raw.Declarations) != 1 {
		t.Fatalf("declarations %+v", raw.Declarations)
	}
	if d := raw.Declarations[0]; d.Kind != "line" || !slices.Equal(d.Normalized, []string{"18", "20"}) ||
		!slices.Equal(d.Limits, []string{"matrix_include_unsupported"}) {
		t.Errorf("declaration %+v", d)
	}
}

// TestNodePinWalkFollowsBinding: like Node binding, the walk passes a directory whose pin files
// bind no exact release (a floating alias, a line or two disagreeing pins) and stops at the
// nearest directory that binds one. The passed declarations stay listed.
func TestNodePinWalkFollowsBinding(t *testing.T) {
	s := harness(t)
	projects := []model.Project{{Dir: ".", Ecosystem: "npm"}, {Dir: "lts", Ecosystem: "npm"}, {Dir: "pins", Ecosystem: "npm"},
		{Dir: "exact", Ecosystem: "npm"}}
	raw := capture(t, projects, map[string]string{
		"package.json":        `{}`,
		".nvmrc":              "20.11.0\n",
		"lts/package.json":    `{}`,
		"lts/.nvmrc":          "lts/*\n",
		"pins/package.json":   `{}`,
		"pins/.nvmrc":         "18.20.0\n",
		"pins/.node-version":  "22.1.0\n",
		"exact/package.json":  `{}`,
		"exact/.node-version": "24.1.0\n",
	}, s)
	derived, err := Derive(raw, s)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		project  string
		bindings []string
		lines    []string
		conflict bool
	}{
		{"lts", []string{"direct", "inherited"}, []string{"20"}, false},
		{"pins", []string{"direct", "direct", "inherited"}, []string{"18", "20", "22"}, true},
		{"exact", []string{"direct"}, []string{"24"}, false},
	} {
		local := row(t, derived, tc.project, "local")
		var bindings, lines []string
		for _, d := range raw.Declarations {
			if slices.Contains(local.Declarations, d.ID) {
				bindings = append(bindings, d.Binding)
			}
		}
		for _, line := range local.Lines {
			lines = append(lines, line.Line)
		}
		slices.Sort(bindings)
		if local.Governing != "exact" || !slices.Equal(bindings, tc.bindings) || !slices.Equal(lines, tc.lines) || local.Conflict != tc.conflict {
			t.Errorf("%s local: bindings %v %+v", tc.project, bindings, local)
		}
	}
}
