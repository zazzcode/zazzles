package plansteps

import (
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
	by := func(file, text, place string, more int, others ...facts.RuntimeStatement) *facts.StatedBy {
		return &facts.StatedBy{RuntimeStatement: facts.RuntimeStatement{File: file, Text: text, Place: place}, Others: others, OthersMore: more}
	}
	ten := make([]facts.RuntimeStatement, remediationplan.MaxOthers)
	var tenSaid []remediationplan.InFile
	for i := range ten {
		ten[i] = facts.RuntimeStatement{File: "ci.yml", Text: "3.9", Place: "ci"}
		tenSaid = append(tenSaid, remediationplan.InFile{File: "ci.yml", Text: "3.9"})
	}
	for name, tc := range map[string]struct {
		base facts.RuntimeBaseline
		want *remediationplan.StatedBy
	}{
		"Node, an exact version and another line": {facts.RuntimeBaseline{Runtime: "node", Current: "18.5.0", Recommended: "24.x",
			StatedBy: by("web/dockerfile", "node:18.5.0", "image", 0, facts.RuntimeStatement{File: "ops/Dockerfile", Text: "node:20-slim", Place: "image"})},
			&remediationplan.StatedBy{Version: "18.5.0", File: "web/dockerfile", Others: []remediationplan.InFile{{File: "ops/Dockerfile", Text: "node:20-slim"}}}},
		"Node, a line":           {facts.RuntimeBaseline{Runtime: "node", Current: "24", Recommended: "26.x", StatedBy: by(".nvmrc", "24", "pin", 0)}, &remediationplan.StatedBy{File: ".nvmrc", Others: []remediationplan.InFile{}}},
		"PHP, a lower bound":     {facts.RuntimeBaseline{Runtime: "php", Current: "8.1.0", CurrentBasis: "floor", Recommended: "8.3.x", StatedBy: by("composer.json", ">=8.1", "floor", 0)}, &remediationplan.StatedBy{Version: "8.1.0", File: "composer.json", Others: []remediationplan.InFile{}}},
		"Python, without target": {facts.RuntimeBaseline{Runtime: "python", Current: "3.11", StatedBy: by("Dockerfile", "python:3.11-slim", "image", 0)}, &remediationplan.StatedBy{File: "Dockerfile", Others: []remediationplan.InFile{}}},
		"Python, a long list":    {facts.RuntimeBaseline{Runtime: "python", Current: "3.13.3", StatedBy: by("Dockerfile", "python:3.13.3", "image", 4, ten...)}, &remediationplan.StatedBy{Version: "3.13.3", File: "Dockerfile", Others: tenSaid, OthersMore: 4}},
		"Node, measured":         {facts.RuntimeBaseline{Runtime: "node", Current: "22.4.1", StatedBy: by("", "22.4.1", "measured", 0)}, &remediationplan.StatedBy{Version: "22.4.1", Others: []remediationplan.InFile{}}},
		"what does not print":    {facts.RuntimeBaseline{Runtime: "php", Current: "8.3", StatedBy: by("a\u202e/b", "8.3", "pin", 0, facts.RuntimeStatement{File: "c\x07", Text: "8\u200b.1"})}, &remediationplan.StatedBy{File: "a/b", Others: []remediationplan.InFile{{File: "c", Text: "8.1"}}}},
		"a name that is no path": {facts.RuntimeBaseline{Runtime: "php", Current: "8.3", StatedBy: by("a/\u200b/b", "8.3", "pin", 0)}, nil},
		"another name that is no path": {facts.RuntimeBaseline{Runtime: "php", Current: "8.3", StatedBy: by("b", "8.3", "pin", 0, facts.RuntimeStatement{File: "a/\u200b/b", Text: "8.1"}, facts.RuntimeStatement{File: "c", Text: "8.2"})},
			&remediationplan.StatedBy{File: "b", Others: []remediationplan.InFile{{File: "c", Text: "8.2"}}, OthersMore: 1}},
		"an older run": {facts.RuntimeBaseline{Runtime: "php", Current: "8.3.1"}, nil},
	} {
		t.Run(name, func(t *testing.T) { same(t, name, supportIn(t, &tc.base, nil).StatedBy, tc.want) })
	}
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
