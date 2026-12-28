package mavenplan

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"example.test/resolver/maven"
	"example.test/resolver/mavenorder"
	"example.test/resolver/mavenversion"
)

// An edge fits when the library gets what it asks for: the version in its own POM, before the
// management of the project replaces it, or a higher one inside the same major line. The rule
// names no package, group or framework. It is Maven's own check for upper bounds, made relative:
// projects break it already, so a change is judged by the misfits that it adds.

// The kinds of a Misfit.
const (
	MisfitBelow  = "below"  // the package is at a lower version than the edge asks for
	MisfitAcross = "across" // it is at a higher version of another major line
	MisfitApart  = "apart"  // the library asks for a package of its own group at its own version, and gets another
)

// Misfit is an edge of a module whose package is at a version that does not fit what the edge
// asks for.
type Misfit struct {
	Module string `json:"module"`
	From   string `json:"from"` // the library that asks, as name@version; "" is the module itself
	To     string `json:"to"`   // the package that it asks for
	Kind   string `json:"kind"`
	Size   string `json:"size,omitempty"` // of below and of apart: patch, minor or major
	Asked  string `json:"asked"`
	Gets   string `json:"gets"`
}

// edge names the edge without its versions, so that the same edge is found in another look.
func (m Misfit) edge() string {
	from, _, _ := strings.Cut(m.From, "@")
	return m.Module + "\x00" + from + "\x00" + m.To
}

// rank orders misfits by how far the version that the edge gets is from the one that it asks for:
// a patch, a minor step, then another major line, which is 3. A misfit across is always the last.
// So a misfit of any kind that a step makes larger is one that the step adds.
func (m Misfit) rank() int {
	switch {
	case m.Kind != MisfitAcross && m.Size == "patch":
		return 1
	case m.Kind != MisfitAcross && m.Size == "minor":
		return 2
	}
	return 3
}

func (m Misfit) String() string {
	from := cmp.Or(m.From, "the module")
	return fmt.Sprintf("%s holds %s at %s where %s asks for %s (%s)", m.Module, m.To, m.Gets, from, m.Asked, strings.TrimSpace(m.Kind+" "+m.Size))
}

// misfitsOf returns the edges of a graph that do not fit. An edge that asks by a range, or by a
// text that is no version, is not judged: Maven itself refuses a version outside a range.
func misfitsOf(graph maven.Graph) []Misfit {
	var found []Misfit
	for _, e := range graph.Edges {
		to, gets, _ := strings.Cut(e.To, "@")
		if to == "" || !oneVersion(e.Asked) || !oneVersion(gets) {
			continue
		}
		m := Misfit{From: e.From, To: to, Asked: e.Asked, Gets: gets}
		from, fromVersion, _ := strings.Cut(e.From, "@")
		fromGroup, _, _ := strings.Cut(from, ":")
		toGroup, _, _ := strings.Cut(to, ":")
		order := mavenversion.Compare(gets, e.Asked)
		switch {
		case order == 0:
			continue
		case from != "" && fromGroup == toGroup && e.Asked == fromVersion:
			m.Kind = MisfitApart
			// How far apart: the two can differ by a patch, or stand in two major lines.
			if order < 0 {
				m.Size = mavenversion.Change(gets, e.Asked)
			} else {
				m.Size = mavenversion.Change(e.Asked, gets)
			}
		case order < 0:
			m.Kind, m.Size = MisfitBelow, mavenversion.Change(gets, e.Asked)
		case mavenversion.Change(e.Asked, gets) == "major" || mavenversion.Change(e.Asked, gets) == "unknown":
			m.Kind = MisfitAcross
		default:
			continue
		}
		if !slices.Contains(found, m) {
			found = append(found, m)
		}
	}
	return found
}

// oneVersion reports whether a text names one version: no range, none of Maven's words for "the
// newest", and no property that was left in it.
func oneVersion(text string) bool {
	asked, err := mavenorder.ParseConstraint(text)
	return err == nil && !asked.Hard() && mavenversion.Valid(text) && text != "LATEST" && text != "RELEASE" && !strings.Contains(text, "${")
}

// added returns the misfits of a look that the look before it did not have, or had smaller.
func added(before, after []Misfit) []Misfit {
	had := map[string]int{}
	for _, m := range before {
		had[m.edge()] = max(had[m.edge()], m.rank())
	}
	var more []Misfit
	for _, m := range after {
		if m.rank() > had[m.edge()] {
			more = append(more, m)
		}
	}
	return more
}

func sentences(misfits []Misfit) string {
	var texts []string
	for _, m := range misfits {
		texts = append(texts, m.String())
	}
	return strings.Join(texts, "; ")
}

func sortMisfits(misfits []Misfit) {
	slices.SortFunc(misfits, func(a, b Misfit) int {
		return cmp.Or(cmp.Compare(a.Module, b.Module), cmp.Compare(a.From, b.From), cmp.Compare(a.To, b.To), cmp.Compare(a.Asked, b.Asked), cmp.Compare(a.Gets, b.Gets))
	})
}
