package remediationplan

import (
	"fmt"
	"slices"
	"strings"
)

// Doubt is what the counts at an end of a plan take for fixed although it is not certain. Said has whole
// sentences, with names in backquotes, and Beside is the short form that stands beside a count. The page of the
// plan and the report of Audit use these same words. Both are empty without a doubt.
func (p Project) Doubt(place string) (said, beside string) {
	if p.Beside == nil {
		return "", ""
	}
	var releases []string
	advisories := map[string][]string{}
	for _, u := range p.Beside.Undecided {
		if !slices.ContainsFunc(p.Steps, func(s Step) bool { return (s.Place == PlaceCommon || s.Place == place) && s.MovesTo(u) }) {
			continue
		}
		release := u.Package + " " + u.Version
		if !slices.Contains(releases, release) {
			releases = append(releases, release)
		}
		advisories[release] = append(advisories[release], quoted(u.Advisory.ID))
	}
	n := len(releases)
	if n == 0 {
		return "", ""
	}
	for i, release := range releases {
		releases[i] = quoted(release) + " (" + strings.Join(advisories[release], ", ") + ")"
	}
	versions := "versions"
	if n == 1 {
		versions = "version"
	}
	return fmt.Sprintf("For %d planned %s Audit could not decide about an advisory: %s.", n, versions, strings.Join(releases, "; ")),
		fmt.Sprintf("%d planned %s not decided", n, versions)
}

// MovesTo reports whether a step installs a release that an advisory does not settle.
func (s Step) MovesTo(u UndecidedRelease) bool {
	return slices.ContainsFunc(s.Moves, func(m Move) bool { return m.Name == u.Package && m.To == u.Version })
}

func quoted(name string) string { return "`" + strings.ReplaceAll(name, "`", "") + "`" }
