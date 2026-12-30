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
// that count. Without one, only the count of the whole plan can carry it. A refusal is about the whole plan, and each
// step that it concerns names the same two packages.
func DoubtsOf(steps []Step) (out []Doubt) {
	var refusals, unconfirmed []string
	for _, s := range steps {
		for _, o := range s.Open {
			if pair := quoted(o.Look); o.Reason == ReasonCanBeRefused && !slices.Contains(refusals, pair) {
				refusals = append(refusals, pair)
			}
		}
		if s.Clears.Value == nil && slices.ContainsFunc(s.Open, func(o Open) bool { return o.Reason == ReasonClearsUnconfirmed }) {
			name := s.Name
			if i := slices.IndexFunc(s.Moves, func(m Move) bool { return m.Name == s.Name && m.To != "" }); i >= 0 {
				name += " " + s.Moves[i].To
			}
			unconfirmed = append(unconfirmed, quoted(name))
		}
	}
	if len(refusals) > 0 {
		out = append(out, Doubt{Said: "The package manager can refuse the plan: " + strings.Join(refusals, "; ") + ".", Beside: "but the package manager can refuse the plan"})
	}
	if n := len(unconfirmed); n > 0 {
		steps := counted(n, "step")
		out = append(out, Doubt{Said: "For " + steps + " it is not confirmed that no affected version stays: " + strings.Join(unconfirmed, "; ") + ".", Beside: steps + " not confirmed"})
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
