package cli

import (
	"cmp"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/lifecycle"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// maxOtherStatements bounds the declarations that are listed beside the one that states the version.
const maxOtherStatements = 10

// runtimeBinding is a project's runtime version, where it comes from and its kind: exact, line, floor or
// unbound.
type runtimeBinding struct{ current, source, basis string }

func (r runtimeBinding) release() string {
	return facts.RuntimeBaseline{Current: r.current, CurrentBasis: r.basis}.CurrentRelease()
}

// statedRuntime asks the saved declarations of a project which one states its runtime version. declared
// is the project's own pin or floor as the package manager reads it. It keeps its value and its words:
// Composer takes a platform value of 8.1 for the release 8.1.0, and a saved declaration of a floor keeps
// only its line. A bundle without saved declarations has nothing else.
//
// floor is what is left of a declared pin when its place states nothing: another version file names another
// line, or was not read. Composer's own platform value stays: Composer obeys it, whatever a version file says.
// Only a measured release comes before it. named are the lines that the files of the project name, which an
// upgrade must not go below.
//
// Version files that name different lines state nothing. But when the support of the newest line that a file names
// has to be replaced, so has each other one, and the upgrade does not depend on which file is right. The oldest line
// then counts, as of several measured releases the lowest: a step that is possible there is never one too early.
func (b bundle) statedRuntime(index int, runtime string, declared, floor runtimeBinding) (bound runtimeBinding, by *facts.StatedBy, named []string) {
	raw := b.Manifest.RuntimeLifecycle
	if raw == nil {
		return declared, nil, nil
	}
	pinned := declared.basis == "exact" || declared.basis == "line"
	if !pinned {
		floor = declared
	}
	s := lifecycle.Stated(raw.Declarations, raw.Limits, b.Manifest.Projects[index].Project.Dir, runtime, floor.current)
	if pinned && s.Place != lifecycle.PlacePin && s.Place != lifecycle.PlaceMeasured {
		if declared.source == "platform" {
			return declared, nil, s.Lines
		}
		declared = floor
	}
	switch {
	case s.Place == "" && s.Oldest != nil && s.Closed == "" && b.replaced(runtime, s.Lines):
		oldest := *s.Oldest
		return runtimeBinding{model.CleanText(oldest.Version), oldest.Declaration.File, oldest.Kind}, statedBy(oldest), s.Lines
	case s.Place == "" && s.Oldest != nil:
		return runtimeBinding{basis: "unbound"}, nil, s.Lines
	case s.Place == "":
		return declared, nil, s.Lines
	case s.Place == lifecycle.PlaceFloor, pinned && s.Place == lifecycle.PlacePin && s.Version == declared.current:
		if s.Declaration.File == "" {
			return declared, nil, s.Lines
		}
		return declared, statedBy(s), s.Lines
	}
	source := cmp.Or(s.Declaration.File, "measured:"+strings.TrimPrefix(s.Declaration.Environment, "observed:"))
	return runtimeBinding{model.CleanText(s.Version), source, s.Kind}, statedBy(s), s.Lines
}

// replaced reports whether the plan has to replace the newest of these lines: its support has ended, or ends within the limit.
func (b bundle) replaced(runtime string, lines []string) bool {
	line := lines[len(lines)-1]
	return b.runtimeSnapshot().Target(runtime, line, b.assessedTime(), freshness.TargetRule{Months: b.upgradeMonths()}).Due != ""
}

// statedBy is the record of a statement and of the declarations beside it.
func statedBy(s lifecycle.Statement) *facts.StatedBy {
	record := func(place string, d model.RuntimeDeclaration) facts.RuntimeStatement {
		return facts.RuntimeStatement{File: d.File, Text: d.Text(), Place: place}
	}
	out := &facts.StatedBy{RuntimeStatement: record(s.Place, s.Declaration), Others: []facts.RuntimeStatement{}}
	for i, other := range s.Others {
		if i == maxOtherStatements {
			out.OthersMore = len(s.Others) - i
			break
		}
		out.Others = append(out.Others, record(other.Place, other.Declaration))
	}
	return out
}
