package remediationplan

import (
	"fmt"
	"slices"
	"strings"
)

// Doubt is one kind of thing that the counts of a plan take for fixed although it is not certain. Said is a whole
// sentence, with names in backquotes, and Beside is the short form that stands beside a count. The page of the
// plan and the report of Audit use these same words.
type Doubt struct{ Said, Beside string }

// Doubts lists what is not certain at an end of a plan.
func (p Project) Doubts(place string) []Doubt {
	steps := slices.DeleteFunc(slices.Clone(p.Steps), func(s Step) bool { return s.Place != PlaceCommon && s.Place != place })
	out := DoubtsOf(steps)
	if p.Beside == nil {
		return out
	}
	var releases []string
	advisories := map[string][]string{}
	for _, u := range p.Beside.Undecided {
		if !slices.ContainsFunc(steps, func(s Step) bool { return s.MovesTo(u) }) {
			continue
		}
		release := quoted(u.Package + " " + u.Version)
		if !slices.Contains(releases, release) {
			releases = append(releases, release)
		}
		advisories[release] = append(advisories[release], quoted(u.Advisory.ID))
	}
	if n := len(releases); n > 0 {
		for i, release := range releases {
			releases[i] = release + " (" + strings.Join(advisories[release], ", ") + ")"
		}
		versions := counted(n, "planned version")
		out = append(out, Doubt{"For " + versions + " Audit could not decide about an advisory: " + strings.Join(releases, "; ") + ".", versions + " not decided"})
	}
	return out
}

// DoubtsOf lists what the steps say themselves of their fixes. A step with a count of its own has the doubt beside
// that count. Without one, only the count of the whole plan can carry it.
func DoubtsOf(steps []Step) (out []Doubt) {
	having := func(reason string) (names []string) {
		for _, s := range steps {
			if slices.ContainsFunc(s.Open, func(o Open) bool { return o.Reason == reason }) && (s.Clears.Value == nil || reason == ReasonReleasesRefuse) {
				name := s.Name
				if i := slices.IndexFunc(s.Moves, func(m Move) bool { return m.Name == s.Name && m.To != "" }); i >= 0 {
					name += " " + s.Moves[i].To
				}
				names = append(names, quoted(name))
			}
		}
		return names
	}
	if all := having(ReasonReleasesRefuse); len(all) > 0 {
		refuse := counted(len(all), "planned version") + " refuse one another"
		if len(all) == 1 {
			refuse = "1 planned version refuses another one"
		}
		out = append(out, Doubt{Said: refuse + ", so the package manager does not take them together: " + strings.Join(all, "; ") + ".", Beside: refuse})
	}
	if all := having(ReasonClearsUnconfirmed); len(all) > 0 {
		steps := counted(len(all), "step")
		out = append(out, Doubt{Said: "For " + steps + " it is not confirmed that no affected version stays: " + strings.Join(all, "; ") + ".", Beside: steps + " not confirmed"})
	}
	return out
}

// MovesTo reports whether a step installs a release that an advisory does not settle.
func (s Step) MovesTo(u UndecidedRelease) bool {
	return slices.ContainsFunc(s.Moves, func(m Move) bool { return m.Name == u.Package && m.To == u.Version })
}

func counted(n int, one string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %ss", n, one)
}

func quoted(name string) string { return "`" + strings.ReplaceAll(name, "`", "") + "`" }
