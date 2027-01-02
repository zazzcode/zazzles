package digest

import (
	"cmp"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// Header holds what digest.md states beyond the records: identity, run conditions and the
// per-project totals the verdict sums. It is a pure function of the bundle.
type Header struct {
	GeneratedAt    string
	AuditVersion   string
	Revision       string
	Evaluator      string
	Scope          string
	TargetRevision string
	Sources        []string
	// SourceStates are the same sources as structured values: each source and the statuses its
	// lookups ended in, as the companion or the findings record them.
	SourceStates []SourceState
	Limits       []string
	// DiscoveryIncomplete is set when the search for projects did not reach every folder.
	DiscoveryIncomplete bool
	// companionUnread is set when findings.json records a remediation.json that was not read.
	companionUnread bool
	// imageFindings and imageIncomplete describe the imported image reports.
	imageFindings   int
	imageIncomplete bool
	Inspect         bool
	// Archives is the number of archives inspected for vendored contents.
	Archives int
	// Other units, never used for clears or leaves of copies.
	Records, Advisories, AdvisorySets, Occurrences int
	Projects                                       []ProjectHeader
	// notBuilt names the ecosystems whose installed copies Audit does not count yet, and onlyNotBuilt is
	// set when an option for such a part does nothing in the run.
	notBuilt     []string
	onlyNotBuilt bool
	// Support has each project's support dates, nil when the bundle did not record any.
	Support []model.SupportText
	// Needs has the pins that recommended Python releases need to move, nil when none was collected.
	Needs []model.NeedsText
	// Publisher is the check with the packages' own publishers.
	Publisher PublisherText
	Selection *Selection
	// Page is the page of the remediation plan that stands beside the digest; nil when none does. The digest
	// has no plan for a project whose steps are there.
	Page *model.PlanPageView
	// Notes are the warnings of Input.Notes.
	Notes []Note
}

// ProjectHeader is one audited project's state and totals.
type ProjectHeader struct {
	index                int
	Dir, Ecosystem, Tool string
	Manifest, Lockfile   string
	LockDigest           string
	// Source says where the packages come from when that is an inventory, "" for a project with a
	// lockfile and for one without packages.
	Source string
	// Way says how the reader gets the packages that Audit could not read, "" when nothing says that it
	// left any out for want of a repository or an inventory.
	Way string
	// state is what the run saved about a project that needs an inventory.
	state InventoryState
	// Provided is InventorySource.Provided, and limitNames its Path. Releases and AgeState are its own.
	Provided      map[string]string
	Releases      map[string][]string
	AgeState      func(name, version string) string
	limitNames    string
	State         int
	Reason        string
	Affected      int
	AffectedKnown bool
	ByScope       map[string]int
	Table         map[string]map[string]int
	Candidates    string
	Partial       []string
	Unknown       int
	Dropped       int
	Withheld      int
	Runtime       RuntimeClause
	// RuntimeStays is set when the runtime has a line for later and the plan has no upgrade to it.
	RuntimeStays bool
	// ReleaseAge is the release-age condition of an npm or pnpm project, "" for others.
	ReleaseAge string
	// Commands names the Yarn line a Yarn project's commands are confirmed for, or why it has
	// none; "" for other projects and for a Yarn project without its lockfile in the input.
	Commands string
	// YarnLine is the release line of Yarn in the lockfile, "not known", or "" where Commands is "".
	YarnLine       string
	CopiesComputed bool
	// Usage is the usage scan's run condition, "" when the project was not scanned.
	Usage          string
	Members        []MemberTotals
	MemberReason   string
	Selection      *ProjectSelection
	SelectedCopies []SelectedCopy
	outcome        projectOutcome
}

func newHeader(in Input) Header {
	f := in.Findings
	h := Header{GeneratedAt: f.GeneratedAt, AuditVersion: f.AuditVersion, Scope: f.Scope, TargetRevision: f.TargetRevision,
		Evaluator: "none", Limits: slices.Clone(f.Limits), Selection: in.Selection.clone(),
		DiscoveryIncomplete: f.DiscoveryIncomplete}
	if in.Evaluator != nil {
		h.Evaluator = strconv.Itoa(*in.Evaluator)
	}
	if f.Run != nil && f.Run.Build != nil && len(f.Run.Build.VCSRevision) >= 7 {
		h.Revision = f.Run.Build.VCSRevision[:7]
	}
	h.companionUnread = f.Remediation != nil && f.Remediation.Path != "" && in.Copies == nil && in.Candidates == nil
	h.imageFindings, h.imageIncomplete = imageOutcome(f)
	_, h.Inspect = f.Run.CandidateOptions()
	h.Archives = in.Archives
	h.Sources, h.SourceStates = sourceStatus(in)
	if t := f.Totals; t != nil {
		h.Records = t.Records
		h.AdvisorySets = t.Advisories.Total()
		h.Occurrences = t.Occurrences.Total()
	}
	primary := map[string]bool{}
	for _, p := range f.Projects {
		for _, l := range p.Libraries {
			for _, a := range l.Advisories {
				primary[a.ID()] = true
			}
		}
	}
	h.Advisories = len(primary)
	for _, i := range projectOrder(f.Projects) {
		p := f.Projects[i]
		ph := ProjectHeader{index: i, Dir: p.Dir, Ecosystem: p.Ecosystem, Tool: p.Tool.Name,
			Selection: h.Selection.For(p.Dir, p.Ecosystem), outcome: newProjectOutcome(in, p),
			ByScope: map[string]int{}, Table: map[string]map[string]int{}}
		if name := manifestName(p.Ecosystem); name != "" {
			ph.Manifest = path.Join(p.Dir, name)
		}
		if v := p.Tool.Version; v != "" && v != "unknown" {
			ph.Tool += " " + v
		}
		if model.NodeEcosystem(p.Ecosystem) {
			// Rule: the release-age condition comes from projects[].release_age_policy, in the
			// words the report and the summary use.
			ph.ReleaseAge = model.ReleaseAgeCondition(p.ReleaseAgePolicy, appliedReleaseAge(in.Candidates, p), digestCode)
			if newPackagesUnchecked(in.Candidates, p) {
				ph.ReleaseAge += " " + model.NewPackagesUnchecked
			}
		}
		if p.Ecosystem == model.EcosystemYarn && i < len(in.Projects) && in.Projects[i].YarnLock {
			ph.Commands, ph.YarnLine = yarnCommands(in.Projects[i].YarnLine), "not known"
			if line := in.Projects[i].YarnLine; line != 0 {
				ph.YarnLine = strconv.Itoa(line)
			}
		}
		if p.Lockfile != nil {
			ph.Lockfile = p.Lockfile.Path
			if len(p.Lockfile.SHA256) >= 8 {
				ph.LockDigest = "sha256:" + p.Lockfile.SHA256[:8]
			}
		}
		if i < len(in.Projects) && in.Projects[i].Inventory != nil {
			source := *in.Projects[i].Inventory
			ph.Source, ph.Provided, ph.limitNames = sourceText(p.Ecosystem, source, p.Status == "failed"), source.Provided, source.Path
			ph.Releases, ph.AgeState = source.Releases, source.AgeState
			if source.MinReleaseAge > 0 {
				ph.ReleaseAge = model.FloorCondition(source.MinReleaseAge, digestCode)
			}
		}
		if ph.state = StateOf(p, nil); i < len(in.Projects) && in.Projects[i].State != nil {
			ph.state = *in.Projects[i].State
		}
		ph.Way = wayOut([]ProjectHeader{ph})
		h.Projects = append(h.Projects, ph)
	}
	h.Support = model.SupportTexts(f.Projects, digestCode)
	h.Needs = model.NeedsTexts(f.Projects, digestCode)
	h.Publisher = NewPublisherText(f)
	h.notBuilt, h.onlyNotBuilt = model.InventoryEcosystems(f.Projects)
	if in.Notes != nil {
		h.Notes = in.Notes(in.Candidates)
	}
	return h
}

// manifestName is the default manifest of an ecosystem, or "" for one without.
func manifestName(ecosystem string) string {
	return model.EcosystemOf(model.ProjectEcosystem(ecosystem)).Manifest
}

// SourceState is one advisory source and the statuses its lookups ended in.
type SourceState struct {
	Name     string
	Statuses []string
}

// sourceStatus states each advisory source and its fetch status, as digest.md prints it and as
// structured values.
func sourceStatus(in Input) ([]string, []SourceState) {
	for _, c := range in.Candidates {
		if len(c.AdvisorySources) > 0 {
			var out []string
			var states []SourceState
			for _, s := range c.AdvisorySources {
				out = append(out, span(s.Name)+" "+span(s.Status))
				states = append(states, SourceState{Name: s.Name, Statuses: strings.Split(s.Status, ", ")})
			}
			return out, states
		}
	}
	options := in.Findings.Run.EffectiveAdvisoryOptions()
	status := "not fetched"
	switch {
	case in.Findings.AdvisoryDetails == "cached":
		status = "cached"
	case model.EnrichedDetails(in.Findings.AdvisoryDetails):
		status = "fetched"
	}
	var out []string
	var states []SourceState
	for _, s := range options.Sources {
		out = append(out, "`"+codeText(s)+"` "+status)
		states = append(states, SourceState{Name: s, Statuses: []string{status}})
	}
	return out, states
}

// codeWord admits a status word from a closed vocabulary, else "unknown".
func codeWord(s string) string {
	if reasonCode.MatchString(strings.ReplaceAll(s, " ", "_")) {
		return s
	}
	return "unknown"
}

// yarnCommands is the Commands run condition of a Yarn project on a line.
func yarnCommands(line int) string {
	switch {
	case slices.Contains(yarnlock.CommandLines, line):
		return "Yarn " + strconv.Itoa(line)
	case line == 0:
		return "none; the Yarn version is not known"
	}
	return "none; Yarn " + strconv.Itoa(line) + " is not confirmed"
}

// fillHeader records the project's totals and run conditions once its rows are placed.
func (b *projectBuilder) fillHeader(ph *ProjectHeader) {
	if ph.Selection == nil {
		ph.Members = b.memberTotals()
	}
	ph.CopiesComputed = true
	ph.Affected, ph.AffectedKnown = len(b.ordered), true
	for _, c := range b.ordered {
		ph.ByScope[c.scope]++
		if ph.Table[c.scope] == nil {
			ph.Table[c.scope] = map[string]int{}
		}
		ph.Table[c.scope][c.band]++
	}
	ph.Unknown, ph.Dropped, ph.Withheld = b.unknown, b.dropped, b.withheld
	ph.Usage = b.usageCondition()
	if b.copies != nil && b.copies.Status == "partial" {
		ph.Partial = slices.Clone(b.copies.Reasons)
	}
	status := remediationStatus(b.in.Findings, b.project)
	switch {
	case b.evaluated:
		ph.Candidates = "on"
	case status != nil && slices.Contains(status.Reasons, "candidate_companion_limit"):
		ph.Candidates = "limited: candidate_companion_limit"
	case b.cand != nil:
		ph.Candidates = "limited: legacy_evaluator"
	default:
		ph.Candidates = "off"
	}
	ph.Runtime, ph.RuntimeStays = runtimeCondition(b.in, b.project, b.cand)
}

// RuntimeClause is what the run conditions say of a project's runtime. State is what the project declares
// and its support today, without a full stop. Plan follows it in digest.md: the line that was evaluated and
// the one to move to. Without a State there is no clause.
type RuntimeClause struct {
	State, Plan string
	// Unbound is the runtime whose version the project does not declare, and Images are the images that
	// name one.
	Unbound, Images string
}

// unboundRuntimes names the runtimes that a sentence can name.
var unboundRuntimes = map[string]string{"python": "Python", "node": "Node.js", "php": "PHP"}

// text is the clause as digest.md writes it, after the text before it.
func (c RuntimeClause) text() string {
	if c.State == "" {
		return ""
	}
	return " Runtime: " + c.State + c.Plan
}

// fact is the clause without the plan.
func (c RuntimeClause) fact() string {
	label := unboundRuntimes[c.Unbound]
	switch {
	case c.State == "":
		return ""
	case label == "":
		return " Runtime: " + c.State + "."
	case c.Images == "":
		return " The project does not specify a " + label + " version."
	}
	return " The project does not specify a " + label + " version. Declared container images include " + c.Images + "."
}

// runtimeCondition is a project's runtime clause in its run conditions: the runtime baseline the
// digest describes (digestCandidates) when there is one, in the companion's terms, else the
// lifecycle condition. Every project gets it, whether or not its copies were computed. It names a target
// only where an upgrade is planned; stays says that there is a line for later and no upgrade.
func runtimeCondition(in Input, p model.Project, cand *facts.ProjectCandidates) (clause RuntimeClause, stays bool) {
	if cand == nil || cand.Runtime == nil {
		return RuntimeClause{State: lifecycleCondition(in.Findings.Runtimes, p), Plan: "."}, false
	}
	rt := cand.Runtime
	line := "`" + codeText(rt.Runtime) + "` "
	if rt.CurrentSource == "platform-disabled" {
		line += "Composer platform PHP is disabled"
	} else if rt.Current != "" {
		line += "`" + codeText(rt.Current) + "` (" + codeWord(rt.CurrentStatus) + ")"
		if by := rt.StatedBy; by != nil && by.File != "" {
			line += ", from `" + codeText(by.File) + "`"
		} else if by != nil {
			// Only a measured release has no file.
			line += ", from a measured release"
		}
	} else {
		line += "not bound by the project"
		clause.Unbound = rt.Runtime
	}
	// Rule: one declaration states the runtime; the images the project builds and runs on, already
	// recorded by the platform inventory, are named beside it so a planner sees the difference.
	if in.Findings.Platform != nil {
		if images := runtimeImages(rt.Runtime, p.Dir, in.Findings.Platform.Images); images != "" {
			line += "; images declare " + images
			clause.Images = images
		}
	}
	clause.State = line
	if rt.Evaluated != "" && rt.Evaluated != rt.Current {
		clause.Plan += "; evaluated on `" + codeText(rt.Evaluated) + "`"
	}
	if rt.Recommended != "" && !cand.UpgradesRuntime() && (in.RuntimeDue == nil || !in.RuntimeDue(p, rt)) {
		clause.Plan += ". " + model.NextRuntimeLine("`"+codeText(rt.Recommended)+"`", rt.RecommendedEOL, rt.Current, rt.CurrentStatus, rt.RecommendedReason, rt.Limits)
		return clause, true
	}
	if rt.Recommended != "" {
		clause.Plan += "; target `" + codeText(rt.Recommended) + "`"
		if rt.RecommendedReason != "" {
			clause.Plan += " (`" + codeText(rt.RecommendedReason) + "`)"
		}
	}
	clause.Plan += "."
	return clause, false
}

// lifecycleCondition states, for a project without a runtime baseline, the worst status of its
// findings.runtimes rows, in the terms findings.runtimes uses. A project whose rows hold no declaration gets no condition: the report's runtime
// section and summary.md state its unknown runtime.
func lifecycleCondition(r *model.Runtimes, p model.Project) string {
	if r == nil {
		return ""
	}
	var rows []model.RuntimeRow
	declared := false
	for _, row := range r.Summary {
		if row.Project == p.Dir && row.Ecosystem == p.Ecosystem {
			rows = append(rows, row)
			declared = declared || len(row.Declarations) > 0
		}
	}
	if !declared {
		return ""
	}
	worst := rows[0].Status
	for _, row := range rows {
		if model.RuntimeStatusRank(row.Status) > model.RuntimeStatusRank(worst) {
			worst = row.Status
		}
	}
	line := span(rows[0].Runtime) + " lifecycle " + span(worst) + " (worst of " + quantity(len(rows), "row") + ")"
	return line + javaCondition(rows) + "; no runtime baseline"
}

// javaCondition names the lines of a Java project, a level beside them that is not known, that their
// vendor was not read, and the pages that their status rests on. It is empty for rows without such
// pages.
func javaCondition(rows []model.RuntimeRow) string {
	var lines, pages []string
	open := false
	for _, row := range rows {
		open = open || row.OpenLevel()
		for _, l := range row.Lines {
			lines = append(lines, l.Line)
		}
		for _, page := range row.Sources {
			pages = append(pages, page.URL+" (read "+page.Retrieved+")")
		}
	}
	if len(pages) == 0 {
		return ""
	}
	slices.SortFunc(lines, func(a, b string) int { return cmp.Or(cmp.Compare(len(a), len(b)), cmp.Compare(a, b)) })
	line := ", vendor not read"
	for i, l := range slices.Compact(lines) {
		label := ", "
		if i == 0 {
			label = ", lines "
		}
		line += label + span(l)
	}
	if open {
		line += ", and a level that is not known (" + span("unresolved") + ")"
	}
	slices.Sort(pages)
	return line + ", status from " + strings.Join(slices.Compact(pages), ", ")
}

// maxRuntimeImages bounds the image references named in the runtime condition.
const maxRuntimeImages = 4

// runtimeImages lists the distinct `name:tag` references of the images of the project's runtime
// (the repository's last path element is the runtime's name) declared at or under the project's
// directory, as code spans, "" when there are none. An image without a tag names no version.
func runtimeImages(runtime, dir string, images []model.PlatformImage) string {
	seen := map[string]bool{}
	var refs []string
	for _, image := range images {
		if image.Tag == "" || path.Base(image.Repository) != runtime || dir != "." && !strings.HasPrefix(image.File, dir+"/") {
			continue
		}
		if ref := runtime + ":" + image.Tag; !seen[ref] {
			seen[ref] = true
			refs = append(refs, ref)
		}
	}
	slices.Sort(refs)
	more := len(refs) - maxRuntimeImages
	if more > 0 {
		refs = refs[:maxRuntimeImages]
	}
	out := strings.Join(spans(refs), ", ")
	if more > 0 {
		out += " and " + strconv.Itoa(more) + " more"
	}
	return out
}

// appliedReleaseAge is the minimum the companion records as applied to the project's candidates
// (candidates[].release_age), named when the policy itself was not captured.
func appliedReleaseAge(candidates []facts.ProjectCandidates, p model.Project) *model.ReleaseAgeValue {
	for _, c := range candidates {
		if c.Dir == p.Dir && c.Ecosystem == p.Ecosystem && c.ReleaseAge != nil {
			minutes := c.ReleaseAge.Minutes
			return &model.ReleaseAgeValue{Minutes: &minutes, Source: c.ReleaseAge.Source}
		}
	}
	return nil
}

// newPackagesUnchecked reports whether the companion records that the age of the project's new
// packages was not checked.
func newPackagesUnchecked(candidates []facts.ProjectCandidates, p model.Project) bool {
	return slices.ContainsFunc(candidates, func(c facts.ProjectCandidates) bool {
		return c.Dir == p.Dir && c.Ecosystem == p.Ecosystem && c.ReleaseAge != nil && c.ReleaseAge.NewUnchecked
	})
}

// digestCode writes a release-age source code as a code span.
func digestCode(code string) string { return "`" + codeText(code) + "`" }

func (h *Header) finish([]Record) {}

// notComputed lists the state-3 projects as "`dir` not computed (reason)".
func (h Header) notComputed() string {
	var clauses []string
	for _, p := range h.Projects {
		if p.State == stateNoCopies && p.Reason != "not_requested" {
			clauses = append(clauses, "`"+codeText(p.Dir)+"` not computed ("+p.noCopies()+")")
		}
	}
	return strings.Join(clauses, "; ")
}
