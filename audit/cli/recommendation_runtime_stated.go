package cli

import (
	"cmp"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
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

// compare orders versions with a bound line at its newest release, so that a line that ends is never
// moved to itself.
func (r runtimeBinding) compare(versions func(a, b string) int) func(a, b string) int {
	return func(a, b string) int {
		if b == r.current {
			b = r.release()
		}
		return versions(a, b)
	}
}

// statedRuntime asks the saved declarations of a project which one states its runtime version. declared
// is the project's own pin or floor as the package manager reads it. It keeps its value and its words:
// Composer takes a platform value of 8.1 for the release 8.1.0, and a saved declaration of a floor keeps
// only its line. A bundle without saved declarations has nothing else.
//
// floor is what is left of a declared pin when its place states nothing: another version file names another
// line, or was not read. Composer's own platform value stays: Composer obeys it, whatever a version file says.
func (b bundle) statedRuntime(index int, runtime string, declared, floor runtimeBinding) (runtimeBinding, *facts.StatedBy) {
	raw := b.Manifest.RuntimeLifecycle
	if raw == nil || b.legacyRuntimeTargets {
		return declared, nil
	}
	pinned := declared.basis == "exact" || declared.basis == "line"
	if !pinned {
		floor = declared
	}
	s := lifecycle.Stated(raw.Declarations, raw.Limits, b.Manifest.Projects[index].Project.Dir, runtime, floor.current)
	if pinned && s.Place != lifecycle.PlacePin {
		if declared.source == "platform" {
			return declared, nil
		}
		declared = floor
	}
	switch {
	case s.Place == "":
		return declared, nil
	case s.Place == lifecycle.PlaceFloor, pinned && s.Version == declared.current:
		if s.Declaration.File == "" {
			return declared, nil
		}
		return declared, statedBy(s)
	}
	source := cmp.Or(s.Declaration.File, "measured:"+strings.TrimPrefix(s.Declaration.Environment, "observed:"))
	return runtimeBinding{model.CleanText(s.Version), source, s.Kind}, statedBy(s)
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
