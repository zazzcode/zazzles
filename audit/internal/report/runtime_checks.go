package report

import (
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

type runtimeCheck struct {
	Anchor, Project, Name, Current, Source, End, Target, Recommended, Record, Evidence string
}

type runtimeBadge struct{ Scope, Status string }

func runtimeStatus(status string) string {
	switch status {
	case "supported":
		return "Supported"
	case "ending":
		return "Support ending"
	case "eol":
		return "End of life"
	}
	return "Verification required"
}

func setting(v *bool) string {
	if v == nil {
		return "Unrecorded"
	}
	if *v {
		return "Enabled"
	}
	return "Disabled"
}

// Keep the plan baseline separate from measured environments. A declaration
// cannot establish that a production runtime is supported.
func (p *resultsPage) runtimeChecks(f model.Findings, d *Digest, x resultIndex) {
	baselines := map[projectKey]model.CandidateRuntimeSummary{}
	if f.CandidateReport != nil {
		for _, b := range f.CandidateReport.Runtimes {
			baselines[projectKey{b.Project, b.Ecosystem}] = b
		}
	}
	if d != nil && !d.Mismatch {
		for _, r := range d.Records {
			if r.Runtime == nil || r.Order == nil {
				continue
			}
			k := projectKey{r.Project.Dir, r.Project.Ecosystem}
			link, ok := x.steps[recordKey{k, r.ID}]
			if !ok {
				continue
			}
			move := r.Runtime
			c := runtimeCheck{Evidence: shortAnchor("d-", k.dir+"\x00"+r.ID), Anchor: link.Anchor, Project: link.Label, Record: r.ID, Name: move.Name, Current: move.Current, Target: move.Recommended}
			if b, ok := baselines[k]; ok && b.Runtime == move.Name {
				c.Source, c.End = b.CurrentSource, b.CurrentEOL
				if b.Evaluated != "" {
					c.Target = b.Evaluated
				}
				delete(baselines, k)
			}
			p.addCheck(c, move.CurrentStatus)
		}
	}
	// A saved candidate plan can exist without supported installation evidence.
	for _, pr := range p.Projects {
		if b, ok := baselines[projectKey{pr.Dir, pr.Ecosystem}]; ok {
			p.addCheck(runtimeCheck{Anchor: shortAnchor("baseline-", pr.Dir+"\x00"+pr.Ecosystem), Project: pr.Label, Name: b.Runtime, Current: b.Current, Source: b.CurrentSource, End: b.CurrentEOL, Target: b.Evaluated, Recommended: b.Recommended, Record: "Runtime baseline", Evidence: "maintenance"}, b.CurrentStatus)
		}
	}
	observed := map[projectKey]bool{}
	if f.Runtimes != nil {
		for _, row := range f.Runtimes.Summary {
			label := row.Project + " · " + row.Runtime + " " + row.Environment + " " + row.Governing
			p.Badges = append(p.Badges, runtimeBadge{label, row.Status})
			if row.Environment == "observed:production" {
				observed[projectKey{row.Project, row.Ecosystem}] = true
				if row.Status == "eol" {
					p.Guidance = append(p.Guidance, label+" — upgrade the measured runtime before dependent changes.")
				}
			}
			if row.Governing == "floor" && (row.Status == "eol" || row.Status == "ending") {
				p.Guidance = append(p.Guidance, label+" — update the declared floor separately if measured versions already meet the target.")
			}
		}
	}
	if len(p.Badges) == 0 {
		return
	}
	if len(observed) == 0 {
		p.Badges = append(p.Badges, runtimeBadge{"Deployed version", "unknown"})
		return
	}
	for _, pr := range p.Projects {
		if !observed[projectKey{pr.Dir, pr.Ecosystem}] && model.RuntimeOfEcosystem(pr.Ecosystem) != "" {
			p.Badges = append(p.Badges, runtimeBadge{pr.Label + " · deployed version", "unknown"})
		}
	}
}

func (p *resultsPage) addCheck(c runtimeCheck, status string) {
	switch c.Name {
	case "php":
		c.Name = "PHP"
		if c.Source == "require" {
			c.Source = "composer.json · require.php"
		}
	case "python":
		c.Name = "Python"
	case "node":
		c.Name = "Node.js"
		if c.Source == "engines" {
			c.Source = "package.json · engines.node"
		}
	}
	if strings.HasPrefix(c.Source, "ancestor-") {
		c.Source = "Inherited · " + c.Source
	}
	p.Checks = append(p.Checks, c)
	badge := runtimeBadge{"Declared " + c.Name + " " + c.Current, status}
	if c.Current == "" {
		badge = runtimeBadge{c.Name + " version", "unknown"}
	}
	if !slices.Contains(p.Badges, badge) {
		p.Badges = append(p.Badges, badge)
	}
	target := c.Name + " " + c.Target
	if c.Target != "" && !slices.Contains(p.Targets, target) {
		p.Targets = append(p.Targets, target)
	}
}
