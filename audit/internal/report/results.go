package report

import (
	"fmt"
	"html/template"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Results join recorded identities only. In particular neither a recommendation's
// remaining list nor a dependency's individual reach is final plan credit.
type resultsPage struct {
	PackagePlan                            *packagePlan
	BySource                               map[string]*change
	Projects                               []*projectResult
	Changes                                []*change
	Instances, Decisions                   []*installation
	Phases                                 []phase
	Rows, Covered, Refactors, PackageCount int
	Planned, Partial                       bool
	// LeftOut names the projects that the counts of instances say nothing about. The refactor and
	// package figures can include them.
	LeftOut template.HTML
	// OnPage is set when the plan page has the steps of a project. OpenOnPage are the packages that such a
	// plan leaves open, where no counted copies stand for them, and LeavesOpen says how much it is.
	OnPage, HasPage bool
	OpenOnPage      []*proposal
	LeavesOpen      string
	When            string        // the condition of the plan, under which it leaves no more open
	Doubt           template.HTML // what it counts as fixed although it is not certain
	Counts          map[string]map[string]int
	// The embedded state is that of the projects without steps on the page, for Phase 0. Status is that of
	// the others.
	runtimeState
	Status       runtimeState
	Deprecations []deprecation
}

type projectResult struct {
	Index                                                int
	Label, Dir, Ecosystem, Manifest, First, Prerequisite string
	Affected, Covered, Left                              int
	Planned, YarnScope                                   bool
	// OnPage is set when the plan page has the project's steps. The report then lists none.
	OnPage bool
}

type deprecation struct{ Project, Controller, Version, Scope, Anchor string }

type phase struct {
	Proposals        []*proposal
	Number           int
	Title            string
	Covered, Flagged int
	Changes          []*change
}

type stepLink struct{ Anchor, Label string }

type change struct {
	digest.Record
	Anchor, Source, Label, Title, Scopes string
	Phase                                int
	Instances, Remaining                 []*installation
	Packages                             []libraryRef
	Flags, Attributions, Related         []string
	Requires                             []stepLink
	Publisher                            []*advisoryBlock
	Refactor                             bool
}

type installation struct {
	digest.CopyState
	Project, Package, Decision, ReasonLabel, Why, Next, Shared string
	Links                                                      []stepLink
	Advice                                                     []*advisoryBlock
	Options                                                    []string
	OnPage                                                     bool
}

type projectKey struct{ dir, eco string }

type recordKey struct {
	projectKey
	id string
}

type libKey struct {
	projectKey
	name, version, scope string
}

type resultIndex struct {
	first     map[string]*installation
	projects  map[projectKey]*projectResult
	libraries map[libKey]string
	advice    map[string]*advisoryBlock
	steps     map[recordKey]stepLink
	changes   map[recordKey]*change
	options   map[recordKey][]model.CandidateLocationSummary
}

func newResults(f model.Findings, d *Digest, blocks []advisoryBlock) resultsPage {
	p := resultsPage{BySource: map[string]*change{}, Counts: map[string]map[string]int{"prod": {}, "dev": {}, "all": {}},
		Phases: []phase{{Number: 1, Title: "Lockfile refresh"}, {Number: 2, Title: "Dependency upgrades"}, {Number: 3, Title: "Grouped overrides"}}}
	p.HasPage = f.PlanPage != nil
	x := resultIndex{first: map[string]*installation{}, projects: map[projectKey]*projectResult{}, libraries: map[libKey]string{}, advice: map[string]*advisoryBlock{}, steps: map[recordKey]stepLink{}, changes: map[recordKey]*change{}, options: map[recordKey][]model.CandidateLocationSummary{}}
	for i := range blocks {
		x.advice[blocks[i].ID] = &blocks[i]
	}
	for i, proj := range f.Projects {
		k := projectKey{proj.Dir, proj.Ecosystem}
		pr := &projectResult{Index: i, Label: projectLabel(proj.Dir), Dir: k.dir, Ecosystem: k.eco, YarnScope: yarnScope(proj), OnPage: f.PlanPage.Has(k.dir, k.eco)}
		p.OnPage = p.OnPage || pr.OnPage
		x.projects[k] = pr
		p.Projects = append(p.Projects, pr)
		for _, l := range proj.Libraries {
			if len(l.Advisories) == 0 {
				continue
			}
			p.PackageCount++
			anchor := libraryAnchor(i, l)
			x.libraries[libKey{k, l.Name, l.Version, l.Scope}] = anchor
			x.libraries[libKey{k, l.Name, l.Version, ""}] = anchor
		}
	}
	if c := f.CandidateReport; c != nil {
		for _, r := range c.Recommendations {
			if r.InstalledDeprecated {
				notice := deprecation{Project: r.Project, Controller: r.Controller, Scope: r.Scope}
				if d != nil && !d.Mismatch {
					for _, row := range d.Records {
						if row.Project.Dir == r.Project && row.Project.Ecosystem == r.Ecosystem && row.Name == r.Controller && row.Order != nil {
							notice.Version = row.Installed
							if !f.PlanPage.Has(r.Project, r.Ecosystem) {
								notice.Anchor = shortAnchor("d-", r.Project+"\x00"+row.ID)
							}
							break
						}
					}
				}
				if notice.Version == "" {
					for _, a := range r.Actions {
						if a.Location == r.Location && a.Package == r.Controller {
							notice.Version = a.Current
							break
						}
					}
				}
				p.Deprecations = append(p.Deprecations, notice)
			}
			for _, loc := range r.Remaining {
				key := recordKey{projectKey{r.Project, r.Ecosystem}, loc.Location}
				x.options[key] = append(x.options[key], loc)
			}
		}
		for _, r := range c.Projects {
			p.Partial = p.Partial || r.Candidates == "partial"
		}
	}
	if d != nil && !d.Mismatch {
		p.indexSteps(d, x)
		for _, c := range d.Copies {
			p.addInstallation(c, x)
		}
		p.finishChanges(x)
	}
	if d != nil {
		p.leaveOut(d.Header.Projects)
	}
	if f.CandidateReport != nil && !f.CopyDetailsUnavailable && (d == nil || !d.Mismatch) {
		p.packageRecommendations(f, x)
	}
	p.openOnPage(f, x)
	p.runtimeState, p.Status = p.runtimeChecks(f, d, x, false), p.runtimeChecks(f, d, x, true)
	return p
}

// leaveOut names the projects without counted copies. Rule: with no counted copy beside them the
// page has no plan figures, because their zeros would seem to speak for those projects.
func (p *resultsPage) leaveOut(headers []digest.ProjectHeader) {
	var out []digest.ProjectHeader
	for _, h := range headers {
		if h.LeftOut() {
			out = append(out, h)
		}
	}
	if len(out) == 0 {
		return
	}
	if len(p.Instances) > 0 {
		p.LeftOut = inline(digest.ProjectNames(out))
		return
	}
	p.Planned = false
	for _, pr := range p.Projects {
		pr.Planned = false
	}
}

func (p *resultsPage) indexSteps(d *Digest, x resultIndex) {
	for _, h := range d.Header.Projects {
		if pr := x.projects[projectKey{h.Dir, h.Ecosystem}]; pr != nil {
			pr.Manifest = h.Manifest
			pr.Planned = h.Candidates == "on" && h.CopiesComputed && !h.LeftOut()
			p.Planned = p.Planned || pr.Planned && !pr.OnPage
		}
	}
	for _, r := range d.Records {
		if r.Order == nil || r.Action == nil {
			continue
		}
		k := projectKey{r.Project.Dir, r.Project.Ecosystem}
		pr := x.projects[k]
		if pr != nil && pr.OnPage {
			continue
		}
		p.Rows++
		if pr == nil {
			continue
		}
		key := recordKey{k, r.ID}
		dest := fmt.Sprintf("act-%d-%d", pr.Index, *r.Order)
		label := fmt.Sprintf("%s step %d", pr.Label, *r.Order)
		source := shortAnchor("d-", k.dir+"\x00"+r.ID)
		x.steps[key] = stepLink{source, label}
		if r.Kind == digest.KindRuntime {
			pr.Prerequisite = dest
			x.steps[key] = stepLink{dest, label}
			continue
		}
		if r.Clears == nil || r.Clears.Copies <= 0 {
			continue
		}
		pr.Planned = true
		p.Planned = true
		if pr.First == "" {
			pr.First = dest
		}
		ch := &change{Record: r, Anchor: dest, Source: source, Title: r.Name, Label: label, Phase: 2, Refactor: r.CodeChange != nil && r.CodeChange.Hint == "likely"}
		switch r.Action.Class {
		case digest.ClassRefresh:
			ch.Phase = 1
		case digest.ClassOverride:
			ch.Phase = 3
		}
		if ch.Title == "" {
			ch.Title = p.Phases[ch.Phase-1].Title
		}
		p.Covered += r.Clears.Copies
		pr.Covered += r.Clears.Copies
		x.steps[key] = stepLink{dest, label}
		x.changes[key] = ch
		p.BySource[source] = ch
		p.Changes = append(p.Changes, ch)
	}
	for _, r := range d.Records {
		if r.Clears == nil || r.Clears.Via == "" || r.Order == nil {
			continue
		}
		k := projectKey{r.Project.Dir, r.Project.Ecosystem}
		if ch := x.changes[recordKey{k, r.Clears.Via}]; ch != nil {
			ch.Attributions = append(ch.Attributions, fmt.Sprintf("#%d %s", *r.Order, r.Name))
		}
	}
}

func (p *resultsPage) addInstallation(c digest.CopyState, x resultIndex) {
	k := projectKey{c.Dir, c.Ecosystem}
	pr := x.projects[k]
	if pr == nil {
		return
	}
	pr.Affected++
	for _, scope := range []string{c.Scope, "all"} {
		if p.Counts[scope] == nil {
			p.Counts[scope] = map[string]int{}
		}
		p.Counts[scope][c.Band]++
		p.Counts[scope]["count"]++
	}
	lib := x.libraries[libKey{k, c.Name, c.Version, c.Scope}]
	if lib == "" {
		lib = x.libraries[libKey{k, c.Name, c.Version, ""}]
	}
	item := &installation{CopyState: c, Project: pr.Label, Package: lib, OnPage: pr.OnPage}
	p.Instances = append(p.Instances, item)

	for _, id := range c.Advisories {
		if a := x.advice[id]; a != nil && !slices.Contains(item.Advice, a) {
			item.Advice = append(item.Advice, a)
			a.Instances = append(a.Instances, item)
			if pr.OnPage {
				continue
			}
			a.Judged++
			if c.ClearedBy != "" {
				a.Covered++
			} else if pr.Planned {
				a.Remaining++
			}
		}
	}
	// A repeated package may have hundreds of identical advisory lists. Keep
	// one full roster and a native link with the per-advisory bands at each sibling.
	if first := x.first[lib]; lib != "" && first != nil && slices.Equal(first.Advisories, item.Advisories) {
		item.Shared = first.ID
	} else {
		x.first[lib] = item
	}
	slices.SortStableFunc(item.Advice, func(a, b *advisoryBlock) int { return displaySeverityRank(b.Band) - displaySeverityRank(a.Band) })
	opts := x.options[recordKey{k, c.Location}]
	if ch := x.changes[recordKey{k, c.ClearedBy}]; ch != nil {
		ch.Instances = append(ch.Instances, item)
		item.Links = append(item.Links, stepLink{ch.Anchor, ch.Label})
		ch.Scopes = addScope(ch.Scopes, c.Scope)
		if lib != "" {
			ref := libraryRef{lib, c.Name + " " + c.Version}
			if !slices.Contains(ch.Packages, ref) {
				ch.Packages = append(ch.Packages, ref)
			}
		}
		ch.includeAdvisories(item)
		for _, o := range opts {
			if o.Package == c.Name && o.Version == c.Version && slices.Contains(o.RefactorTargets, c.Target) {
				ch.Refactor = true
				ch.Flags = append(ch.Flags, c.Name+" "+c.Version+" → "+c.Target+" · "+c.Location)
				break
			}
		}
	} else if pr.Planned && !pr.OnPage && c.ClearedBy == "" {
		pr.Left++
		item.ReasonLabel, item.Why, item.Next = decisionText(c.Reason)
		p.decide(item, x)
	}
	for _, id := range c.Subjects {
		key := recordKey{k, id}
		if ch := x.changes[key]; ch != nil {
			ch.includeAdvisories(item)
			if item.Decision != "" {
				ch.Remaining = append(ch.Remaining, item)
			}
		}
		if link, ok := x.steps[key]; ok && !slices.Contains(item.Links, link) {
			item.Links = append(item.Links, link)
		}
	}
}

// decide lists an installed copy that stays affected, with the options that were saved for it.
func (p *resultsPage) decide(item *installation, x resultIndex) {
	item.Decision = "decision-" + item.ID
	for _, o := range x.options[recordKey{projectKey{item.Dir, item.Ecosystem}, item.Location}] {
		for _, step := range o.NextSteps {
			if !slices.Contains(item.Options, step) {
				item.Options = append(item.Options, step)
			}
		}
	}
	p.Decisions = append(p.Decisions, item)
}

// Related IDs describe all affected subjects, independent of incremental clears.
func (ch *change) includeAdvisories(item *installation) {
	for _, a := range item.Advice {
		if !slices.Contains(ch.Related, a.ID) {
			ch.Related = append(ch.Related, a.ID)
		}
		if a.Publisher.lists(item.Package) && !slices.Contains(ch.Publisher, a) {
			ch.Publisher = append(ch.Publisher, a)
		}
	}
}

func (p resultsPage) ChangeCount() int {
	n := len(p.Changes)
	if p.PackagePlan != nil {
		n += len(p.PackagePlan.Actions)
	}
	return n
}

func (p resultsPage) DecisionCount() int {
	n := len(p.Decisions)
	for _, r := range p.Reviews() {
		n += max(1, r.Count)
	}
	return n
}

// Reviews are the packages without counted copies that need a decision.
func (p resultsPage) Reviews() []*proposal {
	if p.PackagePlan == nil {
		return p.OpenOnPage
	}
	return append(slices.Clone(p.PackagePlan.Reviews), p.OpenOnPage...)
}

// Lists reports whether the report has recommendations of its own, for a project whose steps are not on
// the plan page.
func (p resultsPage) Lists() bool { return p.Planned || p.PackagePlan != nil }

// PlanTitle names what the report lists itself. It is no plan beside the page of one.
func (p resultsPage) PlanTitle() string {
	switch {
	case p.OnPage:
		return "Recommendations for the other projects"
	case p.HasPage:
		return "Package recommendations"
	}
	return "Proposed remediation plan"
}

// Others reports whether a project has no steps on the plan page.
func (p resultsPage) Others() bool {
	return slices.ContainsFunc(p.Projects, func(pr *projectResult) bool { return !pr.OnPage })
}

// Ordered reports whether what the report lists has an order. Beside a page, single assessments have none.
func (p resultsPage) Ordered() bool {
	return !p.HasPage || p.Planned || p.PackagePlan != nil && p.PackagePlan.Coordinated
}

func addScope(scopes, scope string) string {
	if scopes == "" {
		return scope
	}
	if slices.Contains(strings.Fields(scopes), scope) {
		return scopes
	}
	return scopes + " " + scope
}

func (p *resultsPage) finishChanges(x resultIndex) {
	for _, ch := range p.Changes {
		group := &p.Phases[ch.Phase-1]
		group.Changes = append(group.Changes, ch)
		group.Covered += ch.Clears.Copies
		if ch.Refactor {
			p.Refactors++
			group.Flagged++
		}
		for _, id := range ch.Action.Requires {
			if link, ok := x.steps[recordKey{projectKey{ch.Project.Dir, ch.Project.Ecosystem}, id}]; ok {
				ch.Requires = append(ch.Requires, link)
			}
		}
	}
}

func decisionText(code string) (string, string, string) {
	switch code {
	case "no_clearing_release", "no_clearing_release_deprecated":
		return "Replacement needed", "No eligible release cleared this instance.", "Can the dependency be removed, or which replacement preserves the behavior its callers need?"
	case "higher_step_available":
		return "Further parent upgrade", "The selected change leaves this installation affected.", "Should the parent move to a higher major version, or can a targeted override be justified and tested? Compare the recorded options below."
	case "requires_resolution":
		return "Resolution unverified", "The package manager’s resulting resolution is unknown.", "Does the resolved lockfile select an unaffected version? Verify it before accepting this change."
	}
	return "Review needed", "The recorded plan does not establish coverage.", "Review the saved constraint and missing evidence."
}

// projectLabel names a project directory for readers: the target root is Root.
func projectLabel(dir string) string {
	switch dir {
	case ".":
		return "Root"
	case "frontend":
		return "Frontend"
	}
	return dir
}
