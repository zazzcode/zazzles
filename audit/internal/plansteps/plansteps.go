// Package plansteps makes the steps of a remediation plan from what Audit saves for a project:
// its rows, or the actions of its consolidated plan when it has no rows. It reads saved data only,
// so a stored bundle and a fresh run give the same steps. Where each step stands is decided by
// remediationplan.Build.
package plansteps

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// Source is what is saved for one project, with the typed facts of its ecosystem.
type Source struct {
	Dir, Ecosystem string
	// Manifest and Lockfile are paths from the root of the audited target.
	Manifest, Lockfile string
	// Audited is false for a project that was excluded or that Audit cannot audit.
	Audited bool
	// CopiesComputed says whether the installed copies are known. Then the rows are the plan.
	CopiesComputed bool
	// Affected counts affected copies, and packages where the copies are not known.
	Affected int
	// Limit says why no rows were written.
	Limit string
	// Records are the rows, members and residual groups of this project, in the order of the file.
	Records    []digest.Record
	Candidates *facts.ProjectCandidates
	// Copies are the installed copies, where they are known.
	Copies []facts.Copy
	Found

	// Typed facts of the ecosystem. The caller reads them; nothing here is looked up by Ecosystem.
	VersionsStateLines bool
	Versions           *model.VersionScheme // nil when a change cannot be measured
	Ranges             model.RangeMatcher   // nil when no range can be read
	Peers              PeersOf              // nil when the run saved no releases
	ReleasePage        string               // the address of a release's page, "" when the registry has none
	Following          string               // how packages that no step names can move too, "" when nobody has to say it
	// SameVersion says that two spellings name one version, by the rule that counts the affected packages.
	// Without it only equal text is one version.
	SameVersion func(a, b string) bool
}

const (
	sizeUnknown       = "unknown"
	statusUnsupported = "unsupported"

	inRows      = "dependencies.jsonl, "
	inPlan      = "remediation.json, "
	inFindings  = "findings.json, "
	lookAfter   = "the difference after the step"
	aboutEdits  = "edits"
	aboutMoves  = "moves"
	aboutClears = "clears"
	aboutForced = "forced"
	aboutNeed   = "runtime"
)

// Project gives the steps, or the reason why there are none, also when its own balance fails.
func Project(s Source) remediationplan.ProjectInput {
	p := newPlanner(s)
	out := remediationplan.ProjectInput{Dir: s.Dir, Ecosystem: s.Ecosystem, Source: remediationplan.SourceNone,
		VersionsStateLines: s.VersionsStateLines, Affected: p.count(s.Affected, remediationplan.BasisEvaluated)}
	if out.NoPlan = notEvaluated(s); out.NoPlan != nil {
		return out
	}
	var cleared remediationplan.Count
	var unbalanced string
	source := remediationplan.SourcePlanActions
	if s.CopiesComputed {
		source = remediationplan.SourceRows
	}
	set := s.planSet()
	if set != nil {
		source = remediationplan.SourcePlanner
	}
	switch unbalanced = p.unknownWord(); {
	case unbalanced != "":
	case set != nil:
		cleared = p.fromSet(set)
	case s.CopiesComputed:
		cleared, unbalanced = p.fromRows()
	default:
		cleared, unbalanced = p.fromActions()
	}
	p.link()
	out.Runtimes = p.runtimes
	switch {
	case unbalanced != "":
		out.Source = source
		out.NoPlan = &remediationplan.Open{About: remediationplan.CheckBalance, Reason: remediationplan.NoPlanNotPlaced, Look: unbalanced}
	case len(p.steps) == 0 && (len(p.runtimes) == 0 || s.Affected > 0 && len(s.Candidates.Plan.Remaining) == 0):
		// An upgrade of the runtime alone is a plan only when it names what stays open.
		out.NoPlan = noStep(s)
	default:
		out.Source = source
		out.Plan = remediationplan.PlanInput{Steps: p.finished(), Cleared: cleared}
	}
	return out
}

// notEvaluated gives the reasons that are asked before the steps are made: with one of them the
// saved data has no whole plan, whatever else it has.
func notEvaluated(s Source) *remediationplan.Open {
	project := "project " + s.Dir
	switch {
	case !s.Audited:
		return noPlan(remediationplan.NoPlanProjectNotAudited, inFindings+"the status of "+project)
	case s.Affected == 0 && (s.Candidates == nil || s.Candidates.Plan == nil):
		return noPlan(remediationplan.NoPlanNothingAffected, inFindings+project)
	case s.Candidates == nil:
		return noPlan(remediationplan.NoPlanRecommendationsNotComputed, inPlan+"the candidates of "+project+removalRows(s))
	case s.Candidates.Status == statusUnsupported:
		return noPlan(remediationplan.NoPlanEvaluationUnsupported, inFindings+"candidates of "+project+reasonsOf(s)+removalRows(s))
	case s.CopiesComputed && s.Limit != "":
		return noPlan(remediationplan.NoPlanDigestUnbalanced, "raw/run.json, limits: "+s.Limit)
	}
	return nil
}

// noStep gives the reason of an evaluated project without a step.
func noStep(s Source) *remediationplan.Open {
	project := "project " + s.Dir
	switch {
	case len(s.Candidates.Groups) > 0:
		return noPlan(remediationplan.NoPlanPinsWithoutOrder, inPlan+"the groups of "+project)
	case s.PinSet != nil: // A search for a set says that a pin has a fix, also where the evaluation confirmed none.
		return noPlan(remediationplan.NoPlanPinsWithoutOrder, inFindings+"pin_set of "+project)
	case len(s.Candidates.Reasons) == 0:
		return noPlan(remediationplan.NoPlanNoStepFound, inPlan+"the plan of "+project)
	}
	return noPlan(remediationplan.NoPlanEvidenceIncomplete, inPlan+"the reasons of "+project+reasonsOf(s))
}

func noPlan(reason, look string) *remediationplan.Open {
	return &remediationplan.Open{About: remediationplan.AboutPlan, Reason: reason, Look: look}
}

func reasonsOf(s Source) string {
	if len(s.Candidates.Reasons) == 0 {
		return ""
	}
	return ": " + strings.Join(s.Candidates.Reasons, ", ")
}

// removalRows names the rows that a run has without an evaluation: a removal comes from the usage scan.
func removalRows(s Source) string {
	var ids []string
	for _, r := range s.Records {
		if isRemoval(r) {
			ids = append(ids, r.ID)
		}
	}
	if len(ids) == 0 {
		return ""
	}
	return "; " + inRows + strings.Join(ids, ", ")
}

// planner collects the steps of one project.
type planner struct {
	Source
	of       string // what the project counts
	actions  []action
	next     []nextStep
	runtimes []remediationplan.Runtime
	steps    []made
	// removed are the overrides that a step removes already.
	removed []remediationplan.Edit
	// raises says that the plan was judged on another runtime than the project has today, or on one line
	// while today's is not known.
	raises bool
}

// made is a step with what the adapter must know to link it with others.
type made struct {
	remediationplan.Step
	// later says that Audit judged the step after the plan, with the actions of the plan in place.
	later bool
	// replaces says that the plan moves the copy of a later step out of its line already.
	replaces bool
	// recommendations are those of the plan actions that the step holds.
	recommendations []string
	// about are those of them that are about the declaration whose copy the step moves.
	about []string
	// asked are the ranges of libraries that keep out the release that their own copy goes to. A forced step can
	// have none.
	asked []facts.Edge
}

func (p *planner) count(n int, basis string) remediationplan.Count {
	return remediationplan.Count{Value: &n, Of: p.of, Basis: basis}
}

func (p *planner) openCount(look string) remediationplan.Count {
	return remediationplan.Count{Of: p.of, Basis: remediationplan.BasisNotKnown,
		Open: &remediationplan.Open{About: aboutClears, Reason: remediationplan.ReasonCountNotWorkedOut, Look: look}}
}

// newStep has what every step of Audit has: it is known by the version that a lockfile must hold.
func (p *planner) newStep(id, source, kind, name string) made {
	return made{Step: remediationplan.Step{ID: id, Source: source, Kind: kind, Name: name, Forced: remediationplan.ForcedNo,
		Line:           remediationplan.LineNoValue,
		InstalledAfter: remediationplan.InstalledAfter{Form: remediationplan.InstalledLockfile, File: p.Lockfile},
		Runtime:        remediationplan.StepRuntime{State: remediationplan.RuntimeMet}}}
}

// say adds an open entry once.
func (s *made) say(about, reason, look string) {
	entry := remediationplan.Open{About: about, Reason: reason, Look: look}
	if !slices.Contains(s.Open, entry) {
		s.Open = append(s.Open, entry)
	}
}

// move adds a package that the step moves.
func (s *made) move(name, from, to, line string) {
	s.Moves = append(s.Moves, remediationplan.Move{Name: name, From: from, To: to, Line: line})
}

// size measures a change that has no saved size.
func (p *planner) size(from, to string) string {
	if p.Versions == nil {
		return sizeUnknown
	}
	return p.Versions.Change(from, to)
}

// line says what a change of this size does to the line of the version that it replaces.
func (p *planner) line(size, from string) string {
	switch {
	case !p.VersionsStateLines || size == "" || size == sizeUnknown:
		return remediationplan.LineNotStated
	case facts.LeavesLine(size, from):
		return remediationplan.LineLeaves
	}
	return remediationplan.LineInside
}

// lineRank orders the lines of one step's versions. The highest is the one that the step has.
var lineRank = []string{remediationplan.LineNoValue, remediationplan.LineInside, remediationplan.LineNotStated, remediationplan.LineLeaves}

func higherLine(a, b string) string {
	if slices.Index(lineRank, b) > slices.Index(lineRank, a) {
		return b
	}
	return a
}

// leavesOption says whether a line keeps a step out of an Option A that is read off the plan.
func (p *planner) leavesOption(line string) bool {
	return p.VersionsStateLines && slices.Index(lineRank, line) >= slices.Index(lineRank, remediationplan.LineNotStated)
}

// need is what is saved about the runtime of one version that a step installs.
type need struct{ state, reason string }

var needRank = []string{remediationplan.RuntimeMet, remediationplan.RuntimeNotVerified, remediationplan.RuntimeNeeded}

// waits adds what is known about the runtime of a release that the step installs. The step waits
// when one of its releases does. Requires is the text that was read, of the release that decides the
// state where it has one.
func (p *planner) waits(s *made, n need, requires, release string) {
	decides := slices.Index(needRank, n.state) > slices.Index(needRank, s.Runtime.State)
	if decides {
		s.Runtime.State = n.state
	}
	if s.Runtime.Requires == "" || decides && requires != "" {
		s.Runtime.Requires = requires
	}
	registry := "release " + release + " in its registry"
	switch {
	case n.state == remediationplan.RuntimeNeeded:
		s.Runtime.Runtime = p.runtimeName()
		if requires == "" {
			s.say(aboutNeed+".requires", remediationplan.ReasonRuntimeRequirementNotSaved, registry)
		}
	case n.reason == remediationplan.ReasonRuntimeNotStated:
		s.say(aboutNeed, n.reason, p.runtimeSource())
	case n.reason == remediationplan.ReasonRuntimeAboveTarget:
		s.say(aboutNeed, n.reason, registry+"; "+p.runtimeSource())
	case n.reason == remediationplan.ReasonListCut:
		s.say(aboutNeed, n.reason, inRows+s.Source)
	case n.reason != "":
		s.say(aboutNeed, n.reason, registry)
	}
}

// finished gives the steps with an entry for each value that the saved data does not have.
//
// A step that Audit judged after the plan is credited with every step of the plan in place. Where one
// of those leaves its line, or nobody knows whether it does, a derived Option A lacks it, and the
// credit was not judged there.
func (p *planner) finished() []remediationplan.Step {
	leaves := slices.ContainsFunc(p.steps, func(s made) bool { return !s.later && p.leavesOption(s.Line) || s.replaces })
	var out []remediationplan.Step
	for _, s := range p.steps {
		if s.later && leaves {
			s.say(aboutClears, remediationplan.ReasonJudgedWithWholePlan, inPlan+"the remaining entry of "+s.Name)
		}
		p.explain(&s)
		out = append(out, s.Step)
	}
	return out
}

// explain says why a value is missing where nothing said it before.
func (p *planner) explain(s *made) {
	row := s.look()
	unless := func(about, reason, look string) {
		if !slices.ContainsFunc(s.Open, func(o remediationplan.Open) bool { return o.About == about }) {
			s.say(about, reason, look)
		}
	}
	if s.Line == remediationplan.LineNotStated && p.VersionsStateLines {
		s.say("line", remediationplan.ReasonLineNotStated, "the version texts in "+row)
	}
	for _, e := range s.Edits {
		if e.File == "" {
			s.say("edits.file", remediationplan.ReasonValueNotRead, row)
		}
		if e.Before == "" {
			s.say("edits.before", remediationplan.ReasonValueNotRead, row)
		}
		if e.Removes {
			continue // It writes neither a text nor a release.
		}
		if e.After == "" {
			s.say("edits.after", remediationplan.ReasonPackageManagerDecides, lookAfter)
		}
		if e.Target == "" {
			unless("edits.target", remediationplan.ReasonPackageManagerDecides, lookAfter)
		}
	}
	for _, m := range s.Moves {
		if m.Line == remediationplan.LineNotStated && p.VersionsStateLines {
			s.say("moves.line", remediationplan.ReasonLineNotStated, fmt.Sprintf("the versions %q and %q of %s", m.From, m.To, m.Name))
		}
	}
	// Which other packages move is never saved.
	s.say(aboutMoves, remediationplan.ReasonPackageManagerDecides, lookAfter)
	if s.InstalledAfter.File == "" {
		s.say("installed_after.file", remediationplan.ReasonValueNotRead, inFindings+"project "+p.Dir)
	}
	s.say("installed_after.digest", remediationplan.ReasonPackageManagerDecides, lookAfter)
}

// look names the saved entry that the step was made from.
func (s *made) look() string {
	if strings.HasPrefix(s.Source, planActions) {
		return inPlan + s.Source
	}
	if strings.HasPrefix(s.Source, setChanges) {
		return inFindings + s.Source
	}
	return inRows + s.Source
}

// following gives the declared steps that a change comes with: when every recommendation that asks
// for the change has one, the change needs all of them. When one has none, it holds without them.
func following(recommendations []string, declared map[string][]string) []string {
	var needs []string
	for _, id := range recommendations {
		if len(declared[id]) == 0 {
			return nil
		}
		needs = union(needs, declared[id])
	}
	return needs
}

func (p *planner) runtimeName() string {
	if c := p.Candidates; c.Runtime != nil && c.Runtime.Runtime != "" {
		return c.Runtime.Runtime
	}
	if i := slices.IndexFunc(p.actions, func(a action) bool { return a.becomes() == raisesRuntime }); i >= 0 {
		return p.actions[i].Package
	}
	return ""
}

// runtimeSource names the entry that says which runtime the project has.
func (p *planner) runtimeSource() string {
	if len(p.runtimes) > 0 && p.runtimes[0].Source != runtimeOnly && !strings.HasPrefix(p.runtimes[0].Source, planActions) {
		return inRows + p.runtimes[0].Source
	}
	return inPlan + "the runtime of project " + p.Dir
}

// raise adds the change of the runtime, which is no step.
func (p *planner) raise(source, target string) {
	name := p.runtimeName()
	base := cmp.Or(p.Candidates.Runtime, &facts.RuntimeBaseline{})
	r := remediationplan.Runtime{ID: name, Name: name, Change: remediationplan.ChangeRaise, Line: lineLike(base.Current, target),
		LineStatus: remediationplan.StatusUnknown, TargetLine: target, PublisherStatus: remediationplan.StatusUnknown, Source: source}
	r.StatedFile, _ = statedFile(base)
	// A run of an older build does not say why it has the upgrade, and its plan stays as it was.
	if upgrade := cmp.Or(base.Upgrade, p.RuntimeDue); upgrade != "" {
		r.Upgrade, r.LineEOL, r.TargetEOL = upgrade, base.CurrentEOL, base.RecommendedEOL
		if newest := base.Newest; newest != nil {
			r.Newest = &remediationplan.RuntimeLine{Line: newest.Line, End: newest.End}
		}
	}
	switch base.CurrentStatus {
	case remediationplan.StatusSupported, remediationplan.StatusEnding, remediationplan.StatusEOL:
		r.LineStatus = base.CurrentStatus
	}
	p.runtimes = append(p.runtimes, r)
	added := &p.runtimes[len(p.runtimes)-1]
	if added.Line == "" {
		added.Open = append(added.Open, remediationplan.Open{About: "line", Reason: remediationplan.ReasonRuntimeNotStated, Look: p.runtimeSource()})
	}
	added.Open = append(added.Open, remediationplan.Open{About: "publisher", Reason: remediationplan.ReasonPublisherNotRead,
		Look: "the images and setup steps of project " + p.Dir})
}

// lineLike writes the line of a runtime's version in the form of the suggested line, such as 22.x
// beside 26.x. The suggested line says how many numbers name a line of this runtime.
func lineLike(version, line string) string {
	numbers, isLine := strings.CutSuffix(line, ".x")
	parts, n := strings.Split(version, "."), strings.Count(numbers, ".")+1
	if !isLine || len(parts) <= n {
		return version
	}
	return strings.Join(parts[:n], ".") + ".x"
}
