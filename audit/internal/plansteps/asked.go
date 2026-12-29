package plansteps

import (
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// refusing gives the ranges of libraries that are known to keep out one of the releases in to. A step is a
// forced one when they keep out a release that the version goes to.
func (p *planner) refusing(name string, c copyMove, to []string) []facts.Edge {
	var out []facts.Edge
	for _, e := range c.asked {
		if slices.ContainsFunc(to, func(version string) bool { return p.excludes(name, e, version) }) {
			out = append(out, e)
		}
	}
	return out
}

// askedBy names the libraries that ask for another version than a step forces. The steps are made once
// more, because a step of the plan does not keep the ranges that made it a forced one.
func (b *shown) askedBy() []remediationplan.AskedBy {
	forced := func(s remediationplan.Step) bool { return s.Forced == remediationplan.ForcedYes }
	if !b.CopiesComputed || !slices.ContainsFunc(b.plan.Steps, forced) {
		return nil
	}
	p := newPlanner(b.Source)
	p.fromRows()
	var out []remediationplan.AskedBy
	for _, s := range b.plan.Steps {
		at := slices.IndexFunc(p.steps, func(m made) bool { return m.ID == s.ID })
		if !forced(s) || at < 0 {
			continue
		}
		for _, e := range p.steps[at].asked {
			if b.isMember(e.From) {
				continue
			}
			_, wants := facts.SelectorRange(e.Name, e.Range)
			entry := remediationplan.AskedBy{Place: s.Place, Step: s.ID, Library: model.CleanTextUnbounded(b.packageAt(e.From)), Range: model.CleanTextUnbounded(wants)}
			if !slices.Contains(out, entry) {
				out = append(out, entry)
			}
		}
	}
	return out
}

// isMember says whether a location is known to be a member of the workspace. What a member asks for is a
// declaration of the project and not of a library. The saved copies name the members that reach them.
func (b *shown) isMember(location string) bool {
	dir, marked := strings.CutPrefix(location, pnpm.ImporterPrefix)
	return marked || slices.ContainsFunc(b.Copies, func(c facts.Copy) bool {
		return slices.ContainsFunc(c.Members, func(m facts.MemberReach) bool { return m.Dir == dir })
	})
}

// packageAt names the package at a location: the saved copy there, else what the location says.
func (b *shown) packageAt(location string) string {
	if i := slices.IndexFunc(b.Copies, func(c facts.Copy) bool { return c.Location == location && c.Name != "" }); i >= 0 {
		return b.Copies[i].Name
	}
	return facts.PackageAt(location)
}
