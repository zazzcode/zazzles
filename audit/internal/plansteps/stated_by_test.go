package plansteps

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// supportIn gives the support of the one runtime that a project with this baseline has.
func supportIn(t *testing.T, base *facts.RuntimeBaseline, change func(*Source)) remediationplan.Support {
	t.Helper()
	s := rowsProject()
	s.Candidates.Runtime = base
	if change != nil {
		change(&s)
	}
	_, b := besideIn(t, s)
	if len(b.Support) != 1 {
		t.Fatalf("support %+v", b.Support)
	}
	return b.Support[0]
}

// The record says what states the version of each runtime, and the version where it is more exact than the line.
func TestSupportSaysWhatStatesTheVersion(t *testing.T) {
	by := func(file, text, place string) *facts.StatedBy {
		return &facts.StatedBy{RuntimeStatement: facts.RuntimeStatement{File: file, Text: text, Place: place}}
	}
	var many []RuntimeNamed
	var tenSaid []remediationplan.InFile
	for i := range remediationplan.MaxOthers + 4 {
		one := remediationplan.InFile{File: fmt.Sprintf("ci%d.yml", i), Text: "3.9"}
		many = append(many, namesLine("python", one.File, one.Text, "3.9"), namesLine("python", one.File, one.Text, "3.9"))
		if len(tenSaid) < remediationplan.MaxOthers {
			tenSaid = append(tenSaid, one)
		}
	}
	for name, tc := range map[string]struct {
		base  facts.RuntimeBaseline
		want  *remediationplan.StatedBy
		named []RuntimeNamed
	}{
		"Node, an exact version and another line": {facts.RuntimeBaseline{Runtime: "node", Current: "18.5.0", Recommended: "24.x",
			StatedBy: by("web/dockerfile", "node:18.5.0", "image")},
			&remediationplan.StatedBy{Version: "18.5.0", File: "web/dockerfile", Others: []remediationplan.InFile{{File: "ops/Dockerfile", Text: "node:20-slim"}}},
			[]RuntimeNamed{namesLine("node", "ops/Dockerfile", "node:20-slim", "20"), namesLine("node", "web/dockerfile", "node:18.5.0", "18"), namesLine("php", "ops/Dockerfile", "php:8.1", "8.1")}},
		"Node, a line":           {facts.RuntimeBaseline{Runtime: "node", Current: "24", Recommended: "26.x", StatedBy: by(".nvmrc", "24", "pin")}, &remediationplan.StatedBy{File: ".nvmrc", Others: []remediationplan.InFile{}}, nil},
		"PHP, a lower bound":     {facts.RuntimeBaseline{Runtime: "php", Current: "8.1.0", CurrentBasis: "floor", Recommended: "8.3.x", StatedBy: by("composer.json", ">=8.1", "floor")}, &remediationplan.StatedBy{Version: "8.1.0", File: "composer.json", Others: []remediationplan.InFile{}}, nil},
		"Python, without target": {facts.RuntimeBaseline{Runtime: "python", Current: "3.11", StatedBy: by("Dockerfile", "python:3.11-slim", "image")}, &remediationplan.StatedBy{File: "Dockerfile", Others: []remediationplan.InFile{}}, nil},
		"Python, a long list":    {facts.RuntimeBaseline{Runtime: "python", Current: "3.13.3", StatedBy: by("Dockerfile", "python:3.13.3", "image")}, &remediationplan.StatedBy{Version: "3.13.3", File: "Dockerfile", Others: tenSaid, OthersMore: 4}, many},
		"Node, measured":         {facts.RuntimeBaseline{Runtime: "node", Current: "22.4.1", StatedBy: by("", "22.4.1", "measured")}, &remediationplan.StatedBy{Version: "22.4.1", Others: []remediationplan.InFile{}}, nil},
		"what does not print":    {facts.RuntimeBaseline{Runtime: "php", Current: "8.3", StatedBy: by("a\u202e/b", "8.3", "pin")}, &remediationplan.StatedBy{File: "a/b", Others: []remediationplan.InFile{}}, nil},
		"a name that is no path": {facts.RuntimeBaseline{Runtime: "php", Current: "8.3", StatedBy: by("a/\u200b/b", "8.3", "pin")}, nil, nil},
		"another name that is no path": {facts.RuntimeBaseline{Runtime: "php", Current: "8.3", StatedBy: by("b", "8.3", "pin")},
			&remediationplan.StatedBy{File: "b", Others: []remediationplan.InFile{{File: "c", Text: "8.2"}}, OthersMore: 1},
			[]RuntimeNamed{namesLine("php", "a//b", "8.1", "8.1"), namesLine("php", "c", "8.2", "8.2")}},
		"an older run": {facts.RuntimeBaseline{Runtime: "php", Current: "8.3.1"}, nil, nil},
	} {
		t.Run(name, func(t *testing.T) {
			same(t, name, supportIn(t, &tc.base, func(s *Source) { s.Named = tc.named }).StatedBy, tc.want)
		})
	}
}

func namesLine(runtime, file, text string, lines ...string) RuntimeNamed {
	return RuntimeNamed{RuntimeText: RuntimeText{RuntimeFile{runtime, file}, text}, Lines: lines}
}

// A file differs from the version of today when it names other lines, or a range that does not allow that version. What
// allows it, and what Audit cannot compare, is not in the list. The rule is the same for each runtime.
func TestOnlyWhatDiffersStandsBesideTheVersion(t *testing.T) {
	const pdm, matrix = "metadata.targets.requires_python", "${{ matrix.v }}"
	declared := func(source, file, kind, text string, lines ...string) model.RuntimeDeclaration {
		return model.RuntimeDeclaration{Project: "app", Source: source, File: file, Kind: kind, Declaration: text, Normalized: lines}
	}
	in := func(d model.RuntimeDeclaration, field string) model.RuntimeDeclaration { d.Field = field; return d }
	limited := func(d model.RuntimeDeclaration) model.RuntimeDeclaration {
		d.Limits = []string{"matrix_include_unsupported"}
		return d
	}
	for name, tc := range map[string]struct {
		ecosystem, runtime, current string
		declared                    []model.RuntimeDeclaration
		want                        string
	}{
		"Node, a range that allows it":         {"npm", "node", "18.19.0", []model.RuntimeDeclaration{declared("engines", "package.json", "floor", ">=18", "18")}, ""},
		"Node, a range that does not":          {"npm", "node", "18.19.0", []model.RuntimeDeclaration{declared("engines", "package.json", "floor", ">=20", "20")}, ">=20 in package.json"},
		"Node, an end before it":               {"npm", "node", "22.12.0", []model.RuntimeDeclaration{declared("engines", "package.json", "missing_minimum", "<22")}, "<22 in package.json"},
		"Node, another release of its line":    {"npm", "node", "18.19.0", []model.RuntimeDeclaration{declared("engines", "package.json", "floor", ">=18.20.0", "18")}, ">=18.20.0 in package.json"},
		"Node, a line and a later release":     {"npm", "node", "18", []model.RuntimeDeclaration{declared("engines", "package.json", "floor", ">=18.20.0", "18")}, ""},
		"Node, a line and a part of it":        {"npm", "node", "18", []model.RuntimeDeclaration{declared("engines", "package.json", "range", ">=18.12.0 <18.19.0", "18")}, ""},
		"Node, a line and an end in it":        {"npm", "node", "18", []model.RuntimeDeclaration{declared("engines", "package.json", "range", ">=16 <18.5", "16")}, ""},
		"Node, a line and its later part":      {"npm", "node", "18", []model.RuntimeDeclaration{declared("engines", "package.json", "range", "^16.20.0 || >=18.12.0", "16")}, ""},
		"Node, a line and the one before":      {"npm", "node", "18", []model.RuntimeDeclaration{declared("engines", "package.json", "range", "16.x", "16")}, "16.x in package.json"},
		"Node, a range that nobody can read":   {"npm", "node", "18.19.0", []model.RuntimeDeclaration{declared("engines", "package.json", "unsupported_syntax", ">=what")}, ""},
		"Node, two numbers and a later one":    {"npm", "node", "20.11", []model.RuntimeDeclaration{declared("engines", "package.json", "floor", ">=20.19.0", "20")}, ">=20.19.0 in package.json"},
		"Node, two numbers and a part of them": {"npm", "node", "20.11", []model.RuntimeDeclaration{declared("engines", "package.json", "floor", ">=20.11.5", "20")}, ""},
		"Node, no single version":              {"npm", "node", "18.19.0", []model.RuntimeDeclaration{declared("nvmrc", ".nvmrc", "floating", "lts/jod"), declared("setup_node", "ci.yml", "unsupported_syntax", "")}, ""},
		"Node, a matrix with its line":         {"npm", "node", "20.1.0", []model.RuntimeDeclaration{declared("setup_node", "ci.yml", "line", matrix, "18", "20")}, ""},
		"Node, a matrix without its line":      {"npm", "node", "16.1.0", []model.RuntimeDeclaration{declared("setup_node", "ci.yml", "line", matrix, "18", "20")}, "18, 20 in ci.yml"},
		"Node, a matrix that can have another": {"npm", "node", "16.1.0", []model.RuntimeDeclaration{limited(declared("setup_node", "ci.yml", "line", matrix, "18", "20"))}, ""},
		"Node, measured": {"npm", "node", "18.19.0", []model.RuntimeDeclaration{declared("runtime_evidence", "", "exact", "20.1.0", "20"), declared("nvmrc", ".nvmrc", "exact", "18.19.0", "18")},
			"20.1.0 in "},
		"PHP, a range that allows it":         {"php", "php", "8.1.2", []model.RuntimeDeclaration{declared("composer_require", "composer.json", "range", "^8.1", "8.1")}, ""},
		"PHP, a range that does not":          {"php", "php", "8.1.2", []model.RuntimeDeclaration{declared("composer_require", "composer.json", "range", "^8.2", "8.2")}, "^8.2 in composer.json"},
		"PHP, a range that is not understood": {"php", "php", "8.1.2", []model.RuntimeDeclaration{declared("composer_require", "composer.json", "range", "^8.2@dev", "8.2")}, ""},
		"PHP, a line":                         {"php", "php", "8.3", []model.RuntimeDeclaration{declared("composer_require", "composer.json", "range", "~8.3.4", "8.3"), declared("setup_php", "ci.yml", "line", "8.2", "8.2")}, "8.2 in ci.yml"},
		"Python, ranges that allow it": {"python", "python", "3.9.18", []model.RuntimeDeclaration{declared("requires_python", "pyproject.toml", "floor", ">=3.9", "3.9"),
			in(declared("lock_requires_python", "poetry.lock", "range", "^3.9", "3.9"), "metadata.python-versions"), in(declared("lock_requires_python", "pdm.lock", "floor", ">=3.9", "3.9"), pdm)}, ""},
		"Python, ranges that do not": {"python", "python", "3.9.18", []model.RuntimeDeclaration{declared("requires_python", "pyproject.toml", "floor", ">=3.10", "3.10"),
			in(declared("lock_requires_python", "poetry.lock", "range", "^3.10", "3.10"), "metadata.python-versions")}, "^3.10 in poetry.lock; >=3.10 in pyproject.toml"},
		"Python, a line after which it starts": {"python", "python", "3.9", []model.RuntimeDeclaration{declared("requires_python", "pyproject.toml", "floor", ">3.9", "3.9")}, ""},
		"Python, a line that it leaves out":    {"python", "python", "3.9", []model.RuntimeDeclaration{declared("requires_python", "pyproject.toml", "range", "!=3.9.*,>=3.8", "3.8")}, "!=3.9.*,>=3.8 in pyproject.toml"},
	} {
		t.Run(name, func(t *testing.T) {
			rows := slices.Clone(tc.declared)
			for i := range rows {
				rows[i].Runtime = tc.runtime
			}
			found := FoundIn(model.Findings{Scope: "all", Runtimes: &model.Runtimes{Declarations: rows}}, model.Project{Dir: "app"})
			base := facts.RuntimeBaseline{Runtime: tc.runtime, Current: tc.current, StatedBy: &facts.StatedBy{RuntimeStatement: facts.RuntimeStatement{File: "Dockerfile", Text: "image", Place: "image"}}}
			s := supportIn(t, &base, func(s *Source) { s.Ranges, s.Named = ofEcosystem(Source{}, tc.ecosystem).Ranges, found.Named })
			var got []string
			for _, o := range s.StatedBy.Others {
				got = append(got, o.Text+" in "+o.File)
			}
			if strings.Join(got, "; ") != tc.want {
				t.Errorf("it differs from %q, want %q", got, tc.want)
			}
		})
	}
}

// A lower bound says which versions the project allows and not which one it uses. The record says so, and names the files
// that say too little, as it does when no version is known.
func TestSupportSaysThatTheVersionIsALowerBound(t *testing.T) {
	tooLittle := []remediationplan.InFile{{File: ".version", Text: "latest"}}
	for _, runtime := range []string{"node", "php", "python"} {
		for basis, lowest := range map[string]bool{"floor": true, "exact": false, "line": false, "": false} {
			base := facts.RuntimeBaseline{Runtime: runtime, Current: "8.1.0", CurrentBasis: basis}
			got := supportIn(t, &base, func(s *Source) { s.NoLine = []RuntimeText{{RuntimeFile{runtime, ".version"}, "latest"}} })
			if got.LowerBound != lowest || lowest != slices.Equal(got.NotUsable, tooLittle) || !lowest && got.NotUsable != nil {
				t.Errorf("%s, %q: lower bound %v, not usable %v", runtime, basis, got.LowerBound, got.NotUsable)
			}
		}
		if got := supportIn(t, &facts.RuntimeBaseline{Runtime: runtime, CurrentBasis: "floor"}, nil); got.LowerBound {
			t.Errorf("%s: a lower bound without a version", runtime)
		}
	}
}

// When no version is known, the record names the version files that name different lines, whatever the runtime is. A range
// and a file of another kind are not among them.
func TestSupportNamesTheVersionFilesThatDiffer(t *testing.T) {
	pin := func(runtime, file, text, line string) RuntimeNamed {
		n := namesLine(runtime, file, text, line)
		n.Pin = true
		return n
	}
	between := pin("python", "uv.lock", ">=3.9", "3.9")
	between.Range = ">=3.9"
	for name, tc := range map[string]struct {
		runtime, current string
		named            []RuntimeNamed
		want             []remediationplan.InFile
	}{
		"Python": {"python", "", []RuntimeNamed{pin("python", ".python-version", "3.11.4", "3.11"), pin("python", ".python-version", "3.11.4", "3.11"), between, pin("python", "Pipfile.lock", "3.12", "3.12"),
			namesLine("python", "Dockerfile", "python:3.13", "3.13")}, []remediationplan.InFile{{File: ".python-version", Text: "3.11.4"}, {File: "Pipfile.lock", Text: "3.12"}}},
		"Node":               {"node", "", []RuntimeNamed{pin("node", ".node-version", "20", "20"), pin("node", ".nvmrc", "18", "18")}, []remediationplan.InFile{{File: ".node-version", Text: "20"}, {File: ".nvmrc", Text: "18"}}},
		"one line":           {"node", "", []RuntimeNamed{pin("node", ".node-version", "18.1.0", "18"), pin("node", ".nvmrc", "18", "18")}, nil},
		"another runtime":    {"php", "", []RuntimeNamed{pin("node", ".node-version", "20", "20"), pin("node", ".nvmrc", "18", "18")}, nil},
		"a version is known": {"node", "20", []RuntimeNamed{pin("node", ".node-version", "20", "20"), pin("node", ".nvmrc", "18", "18")}, nil},
	} {
		base := facts.RuntimeBaseline{Runtime: tc.runtime, Current: tc.current}
		same(t, name, supportIn(t, &base, func(s *Source) { s.Named = tc.named }).VersionFiles, tc.want)
	}
}

// What a file says for certain is read from the declarations: the places in their order, and no text that can be anything.
func TestFoundNamesWhatIsCertain(t *testing.T) {
	declared := func(runtime, source, file, kind, text string, lines ...string) model.RuntimeDeclaration {
		return model.RuntimeDeclaration{Project: "app", Runtime: runtime, Source: source, File: file, Declaration: text, Kind: kind, Normalized: lines}
	}
	got := FoundIn(model.Findings{Scope: "all", Runtimes: &model.Runtimes{Declarations: []model.RuntimeDeclaration{
		declared("python", "requires_python", "pyproject.toml", "floor", ">=3.9", "3.9"),
		declared("python", "detector_interpreter", "", "exact", "3.14.0", "3.14"), // what ran Audit
		declared("python", "python_version_file", ".python\u200b-version", "line", "3.11", "3.11"),
		declared("python", "python_version_file", ".python-version", "floating", "3"),
	}}}, model.Project{Dir: "app"}).Named
	pin := namesLine("python", ".python-version", "3.11", "3.11")
	pin.Pin = true
	floor := namesLine("python", "pyproject.toml", ">=3.9", "3.9")
	floor.Range = ">=3.9"
	same(t, "what is certain", got, []RuntimeNamed{pin, floor})
}

// Without a version of today, the record names the files that were read and say no version line. A name that
// Audit could not read is not among them: it can be one.
func TestSupportNamesWhatIsNotUsable(t *testing.T) {
	declared := func(project, runtime, file, text, kind string, lines ...string) model.RuntimeDeclaration {
		return model.RuntimeDeclaration{Project: project, Runtime: runtime, File: file, Declaration: text, Kind: kind, Normalized: lines}
	}
	named := model.RuntimeDeclaration{Project: "app", Runtime: "php", File: "Dockerfile", Declaration: "base", ResolvesTo: "php:8-apache", Kind: "floating"}
	f := model.Findings{Scope: "all", Runtimes: &model.Runtimes{Declarations: []model.RuntimeDeclaration{
		declared("app", "php", "ci.yml", "8.1", "line", "8.1"), declared("app", "php", "ci.yml", "8.2", "line", "8.2"), named, named,
		declared("app", "php", "composer.json", "<9", "missing_minimum"), declared("app", "php", "a.yml", "${V}", "unresolved"),
		declared("app", "php", "b.yml", "8~1", "unsupported_syntax"), declared("app", "php", "", "latest", "floating"),
		declared("app", "node", "package.json", "latest", "floating"), declared("other", "php", "other/Dockerfile", "php:8", "floating"),
		declared("app", "php", "c/\u200b/c", "latest", "floating")}}}
	found := FoundIn(f, model.Project{Dir: "app"})
	give := func(s *Source) { s.RuntimeFiles, s.NoLine = found.RuntimeFiles, found.NoLine }
	same(t, "nothing states it", supportIn(t, &facts.RuntimeBaseline{Runtime: "php", Recommended: "8.3.x"}, give).NotUsable,
		[]remediationplan.InFile{{File: "Dockerfile", Text: "php:8-apache"}, {File: "composer.json", Text: "<9"}})
	same(t, "another runtime", supportIn(t, &facts.RuntimeBaseline{Runtime: "node"}, give).NotUsable, []remediationplan.InFile{{File: "package.json", Text: "latest"}})
	same(t, "a version is known", supportIn(t, &facts.RuntimeBaseline{Runtime: "php", Current: "8.3"}, give).NotUsable, []remediationplan.InFile(nil))
	same(t, "no such file", supportIn(t, &facts.RuntimeBaseline{Runtime: "python"}, give).NotUsable, []remediationplan.InFile(nil))
}
