package plansteps

import (
	"cmp"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/publisher"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// wayWords has every word of Audit for what would go on with a copy that stays open: the classes of a
// row's route, and the actions of a next step.
var wayWords = map[string]string{
	digest.ClassBump:     remediationplan.WayUpgrade,
	digest.ClassMajor:    remediationplan.WayUpgrade,
	digest.ClassParent:   remediationplan.WayUpgrade,
	"parent-upgrade":     remediationplan.WayUpgrade,
	"owner-upgrade":      remediationplan.WayUpgrade,
	stepEditsFile:        remediationplan.WayUpgrade,
	digest.ClassRefresh:  remediationplan.WayRefresh,
	"refresh":            remediationplan.WayRefresh,
	digest.ClassOverride: remediationplan.WayOverride,
	"owner-override":     remediationplan.WayOverride,
	digest.ClassReplace:  remediationplan.WayReplace,
	stepBlocked:          remediationplan.WayBlocked,
	digest.ClassNone:     remediationplan.WayNone,
}

const (
	stepBlocked   = "upgrade-blocked"
	stepEditsFile = "manifest-edit"
	releaseTooNew = "release_too_new"
)

// sourceNames has the names of the advisory sources, as the recommendations of a run show them.
var sourceNames = map[string]string{"osv": "OSV", "nvd": "NVD", exploitedSource: "CISA KEV", "epss": "FIRST EPSS"}

// RunOf is what the record tells about the run. assessedAt is the time at which the evidence for the
// recommendations was assessed, "" when the run had none. The recommendations change nothing here: what
// they say of a source is taken from the findings too, and only for the projects that have them.
func RunOf(f model.Findings, assessedAt string) remediationplan.Run {
	run := remediationplan.Run{AssessedAt: known(model.CleanTextUnbounded(assessedAt)), AuditVersion: model.CleanTextUnbounded(f.AuditVersion), Scope: f.Scope,
		Sources: []remediationplan.AdvisorySource{}, Limits: []string{}}
	for _, limit := range f.Limits {
		run.Limits = append(run.Limits, model.CleanTextUnbounded(limit))
	}
	for _, source := range slices.Compact(slices.Sorted(slices.Values(f.Run.EffectiveAdvisoryOptions().Sources))) {
		run.Sources = append(run.Sources, remediationplan.AdvisorySource{Name: model.CleanTextUnbounded(cmp.Or(sourceNames[source], source)), Statuses: savedStates(f, source)})
	}
	return run
}

// savedStates are the states that were saved for the advisories of the run, each once and sorted. A word
// about the whole run, such as advisory_details, does not say that a source answered, so where no state
// is saved the list is empty.
func savedStates(f model.Findings, source string) []string {
	states := []string{}
	for _, p := range f.Projects {
		for _, l := range p.Libraries {
			for _, a := range l.Advisories {
				if a.Enrichment == nil {
					continue
				}
				saved := a.Enrichment.Status
				state := map[string]string{"osv": saved.OSV, "nvd": saved.NVD, exploitedSource: saved.KEV, "epss": saved.EPSS}[source]
				if state != "" && !slices.Contains(states, state) {
					states = append(states, state)
				}
			}
		}
	}
	slices.Sort(states)
	for i, state := range states {
		if states[i] = model.CleanTextUnbounded(state); state == "failed" || state == "not_found" || state == "skipped" {
			states[i] = "unavailable (" + state + ")"
		}
	}
	return states
}

// WithBeside gives a record what is shown beside its plans. The sources are those of its projects.
func WithBeside(r remediationplan.Record, run remediationplan.Run, sources []Source) remediationplan.Record {
	r.Run, r.Projects = &run, slices.Clone(r.Projects)
	for i, p := range r.Projects {
		at := slices.IndexFunc(sources, func(s Source) bool { return s.Dir == p.Dir && s.Ecosystem == p.Ecosystem })
		if at < 0 {
			continue
		}
		b := shown{Source: sources[at], plan: p}
		if p = p.WithBeside(b.values()); p.Beside != nil {
			p.Open = append(p.Open, b.open...)
		}
		r.Projects[i] = p
	}
	return r
}

// shown collects what is shown beside the plan of one project.
type shown struct {
	Source
	plan remediationplan.Project
	// open says which of the values are not complete.
	open []remediationplan.Open
}

func (b *shown) values() remediationplan.Beside {
	return remediationplan.Beside{Severity: b.severity(), StaysOpen: b.staysOpen(), Exploited: b.exploited(), Limits: b.limits(),
		JudgedOn: b.judgedOn(), Support: b.support(), ReleaseAge: b.releaseAge(), Targets: b.targets(), Fit: b.fit(), Pins: b.pins(),
		PinsOpen: b.pinsOpen(), PinNeeds: b.pinNeeds(), Set: b.set(), AskedBy: b.askedBy(), Undecided: b.undecided(), Following: b.following(), Checks: b.checks()}
}

// following tells how packages that no step names can move too, when the project has steps.
func (b *shown) following() string {
	if len(b.plan.Steps) == 0 {
		return ""
	}
	return b.Source.Following
}

// evaluated says whether Audit looked for repairs in the project.
func (b *shown) evaluated() bool {
	return b.Audited && b.Candidates != nil && b.Candidates.Status != statusUnsupported
}

// severity counts what is open today and at each end. Where rows are the plan, an end lacks what the
// rows clear. Else it has what the plan leaves.
func (b *shown) severity() []remediationplan.SeverityRow {
	rows := []remediationplan.SeverityRow{}
	if b.Affected == 0 {
		return rows
	}
	today := remediationplan.SeverityRow{At: remediationplan.AtToday}
	if b.CopiesComputed {
		for _, c := range b.Copies {
			if key, affected := installed(c); affected {
				*today.Of(b.severityIn(key))++
			}
		}
	} else {
		for _, p := range b.Packages {
			*today.Of(p.Severity)++
		}
	}
	rows = append(rows, today)
	for _, end := range b.plan.Ends {
		row := today
		if !b.CopiesComputed {
			row = remediationplan.SeverityRow{}
			for _, c := range b.openPackages() {
				*row.Of(b.severityIn(keyOf(c.Record, c.Name, c.Version)))++
			}
		}
		for _, r := range b.Records {
			for _, severity := range remediationplan.Severities {
				if r.Order != nil {
					*row.Of(severity) -= cleared(r).ByBand[severity]
				}
			}
		}
		row.At = end.Place
		rows = append(rows, row)
	}
	return rows
}

func (b *shown) remaining() []facts.RecommendationCopy {
	if b.planSet() != nil {
		return b.leftBySet()
	}
	if b.Candidates == nil || b.Candidates.Plan == nil {
		return nil
	}
	return b.Candidates.Plan.Remaining
}

// openPackages are the packages that the plan leaves open, each once as clearedPackages counts them. Of several
// copies it is the first one for which Audit names a step, or the first one. An entry without its finding could be
// of any package, so it counts for itself.
func (b *shown) openPackages() []facts.RecommendationCopy {
	var out []facts.RecommendationCopy
	for _, c := range b.remaining() {
		found := b.finding(keyOf(c.Record, c.Name, c.Version))
		at := slices.IndexFunc(out, func(o facts.RecommendationCopy) bool {
			return found != nil && b.finding(keyOf(o.Record, o.Name, o.Version)) == found
		})
		if at < 0 {
			out = append(out, c)
		} else if len(out[at].NextSteps) == 0 && len(c.NextSteps) > 0 {
			out[at] = c
		}
	}
	return out
}

func (b *shown) staysOpen() []remediationplan.StaysOpen {
	out := []remediationplan.StaysOpen{}
	if len(b.plan.Ends) == 0 {
		return out
	}
	if !b.CopiesComputed {
		for _, c := range b.openPackages() {
			out = append(out, b.left(c))
		}
		return out
	}
	for _, r := range b.Records {
		for _, c := range r.Residual {
			e := b.entry(c.ID, c.Packages, c.PackagesMore, c.Copies, c.WorstBand, c.Route, c.Reason)
			if c.PackagesMore > 0 { // The row does not say which advisories the packages have that it left out.
				b.incomplete(fmt.Sprintf("%s%s: %d packages more", inRows, c.ID, c.PackagesMore))
			}
			out = append(out, e)
		}
		if g := r.Group; g != nil {
			var reasons []string
			for reason := range g.ByReason {
				reasons = append(reasons, reason)
			}
			slices.Sort(reasons)
			e := b.entry(r.ID, g.Packages, g.PackagesMore, r.Affected.Copies, g.WorstBand, g.Route, reasons...)
			if r.Advisories != nil {
				e.AdvisoriesMore = max(0, len(r.Advisories.IDs)+r.Advisories.More-len(e.Advisories))
			}
			out = append(out, e)
		}
	}
	return out
}

// incomplete says once that an entry of what stays open can lack packages or advisories, and where to look.
func (b *shown) incomplete(look string) {
	entry := remediationplan.Open{About: "beside.stays_open", Reason: remediationplan.ReasonListCut, Look: look}
	if !slices.Contains(b.open, entry) {
		b.open = append(b.open, entry)
	}
}

// noFinding says that the advisories of a package that stays open are not known.
func (b *shown) noFinding(name, version string) {
	b.incomplete(inFindings + "project " + b.Dir + ": no single finding for " + model.CleanTextUnbounded(name+" "+version))
}

// entry is one line of what the rows leave open.
func (b *shown) entry(source string, packages []digest.PackageCount, more, count int, severity string, route digest.Route, reasons ...string) remediationplan.StaysOpen {
	e := remediationplan.StaysOpen{Source: source, Packages: []remediationplan.PackageCount{}, PackagesMore: more, Count: count, Severity: severity,
		Advisories: []remediationplan.Advisory{}, OpenAt: b.ends()}
	for _, p := range packages {
		e.Packages = append(e.Packages, remediationplan.PackageCount{Name: model.CleanTextUnbounded(p.Name), Version: model.CleanTextUnbounded(p.Version), Count: p.Copies})
		if f := b.findingOf(p); f != nil {
			e.Advisories = withAdvisories(e.Advisories, f)
		} else {
			b.noFinding(p.Name, p.Version)
		}
	}
	var texts []string
	for _, reason := range reasons {
		texts = append(texts, model.ReasonText(reason))
	}
	e.Reason = remediationplan.Note{Code: model.CleanTextUnbounded(strings.Join(reasons, ", ")), Text: model.CleanTextUnbounded(strings.Join(texts, ", "))}
	if len(reasons) == 1 && len(packages) == 1 && more == 0 {
		if step := b.blockedStep(packages, reasons[0]); step != nil {
			e.Reason, e.Release = note(step.Reason), b.releaseOf(step, packages[0].Name, b.findingOf(packages[0]))
		}
	}
	word := route.Class
	if word == digest.ClassNone && route.Target != "" {
		word = stepBlocked // A route without a class names a release only where Audit could not install it.
	}
	e.Way = wayOf(word, route.Package, route.Target)
	e.NoFix = b.noFix(packages, more, e.Reason.Code)
	return e
}

// blockedStep is the next step that names no way on for a package, the first one of each of its copies. A row
// keeps only its code and its release. It is nil when the copies do not all have the same.
func (b *shown) blockedStep(packages []digest.PackageCount, code string) *facts.RecommendationStep {
	var found *facts.RecommendationStep
	for _, c := range b.remaining() {
		if !slices.ContainsFunc(packages, func(p digest.PackageCount) bool { return p.Name == c.Name && p.Version == c.Version }) {
			continue
		}
		if len(c.NextSteps) == 0 {
			return nil
		}
		step := c.NextSteps[0]
		if of, _, _ := strings.Cut(step.Reason, ":"); of != code || stepWords[step.Action] != namesNoStep ||
			found != nil && (found.Reason != step.Reason || found.Target != step.Target) {
			return nil
		}
		found = &step
	}
	return found
}

// releaseOf says what the best release would change for a package that stays open: how many of its advisories
// it removes, and which ones name it. It is nil when a step names no release, or when the advisories are not
// known. A blocked release without a list of advisories is one that has none. name is the package that stays
// open, as its copy has it.
func (b *shown) releaseOf(step *facts.RecommendationStep, name string, f *FoundPackage) *remediationplan.ReleaseEffect {
	if step == nil || f == nil || stepWords[step.Action] != namesNoStep || step.Package != name {
		return nil
	}
	release := cmp.Or(step.Release, &facts.StepRelease{Version: step.Target})
	if release.Version == "" {
		return nil
	}
	out := &remediationplan.ReleaseEffect{Version: model.CleanTextUnbounded(release.Version), Of: len(f.Advisories), NamedBy: []remediationplan.NamedAdvisory{}}
	own := 0
	for _, a := range release.NamedBy {
		n := remediationplan.NamedAdvisory{Advisory: remediationplan.Advisory{ID: model.CleanTextUnbounded(a.ID)}, Severity: digest.NormalBand(a.Severity), Undecided: a.Undecided}
		if i := slices.IndexFunc(f.Advisories, func(o FoundAdvisory) bool { return o.ID == n.Advisory.ID }); i >= 0 {
			own, n.Today, n.Advisory = own+1, true, f.Advisories[i].Advisory
		}
		out.NamedBy = append(out.NamedBy, n)
	}
	out.Removes = out.Of - own
	return out
}

// undecided are the planned releases for which an advisory leaves open whether it names them. It says the same
// of the version of today, so the search for a release does not count it.
func (b *shown) undecided() []remediationplan.UndecidedRelease {
	var out []remediationplan.UndecidedRelease
	for _, u := range b.Undecided {
		line, named := publisher.Match(b.Ecosystem, u.Package, u.Entries)
		for _, s := range b.plan.Steps {
			for _, m := range s.Moves {
				if !named || m.Name != u.Package || m.To == "" || !b.sameVersion(m.From, u.Version) || line.State(m.To) != publisher.Undecided {
					continue
				}
				entry := remediationplan.UndecidedRelease{Package: model.CleanTextUnbounded(m.Name), Version: model.CleanTextUnbounded(m.To),
					Severity: digest.NormalBand(u.Severity), Advisory: remediationplan.Advisory{ID: model.CleanTextUnbounded(u.ID), URL: known(model.AdvisoryURL(u.URL))}}
				if !slices.ContainsFunc(out, func(o remediationplan.UndecidedRelease) bool {
					return o.Package == entry.Package && o.Version == entry.Version && o.Advisory.ID == entry.Advisory.ID
				}) {
					out = append(out, entry)
				}
			}
		}
	}
	return out
}

// left is one package that the plan leaves open, with the first step that Audit names for it.
func (b *shown) left(c facts.RecommendationCopy) remediationplan.StaysOpen {
	key := keyOf(c.Record, c.Name, c.Version)
	e := remediationplan.StaysOpen{Source: c.Location, Count: 1, Severity: b.severityIn(key), OpenAt: b.ends(),
		Packages:   []remediationplan.PackageCount{{Name: model.CleanTextUnbounded(c.Name), Version: model.CleanTextUnbounded(c.Version), Count: 1}},
		Advisories: []remediationplan.Advisory{}}
	if f := b.finding(key); f != nil {
		e.Advisories = withAdvisories(e.Advisories, f)
	} else {
		b.noFinding(c.Name, c.Version)
	}
	reason, word, step := c.Reason, digest.ClassNone, facts.RecommendationStep{}
	if len(c.NextSteps) > 0 {
		step = c.NextSteps[0]
		if word = step.Action; stepWords[word] == namesNoStep {
			reason = cmp.Or(step.Reason, reason)
		}
	} else {
		reason = cmp.Or(c.Hold, reason)
	}
	e.Reason = note(reason)
	if b.planSet() != nil {
		e.Reason.Text = setReason(reason, b.changeOf(*b.finding(key)))
	}
	e.Way, e.Release = wayOf(word, step.Package, step.Target), b.releaseOf(&step, c.Name, b.finding(key))
	e.NoFix = b.noFix([]digest.PackageCount{{Name: c.Name, Version: c.Version}}, 0, e.Reason.Code)
	return e
}

// note splits a reason of Audit into its code and what it names, such as conflicting_dependency:<package>.
func note(reason string) remediationplan.Note {
	code, detail, _ := strings.Cut(reason, ":")
	text := model.ReasonText(code)
	switch {
	case detail == "":
	case slices.Contains([]string{model.ReasonNotPlanned, model.ReasonNotInstalledOn, model.ReasonNotAssessedFor}, code):
		text += " " + detail + "."
	default:
		text += ": " + detail
	}
	return remediationplan.Note{Code: model.CleanTextUnbounded(code), Text: model.CleanTextUnbounded(text)}
}

// wayOf puts a word of Audit into those of the record. A word that nobody placed gives no action, and
// the check of the record then refuses the values.
func wayOf(word, name, target string) remediationplan.Way {
	name, target = model.CleanTextUnbounded(name), model.CleanTextUnbounded(target)
	what := name
	if target != "" {
		what += " to " + target
	}
	w := remediationplan.Way{Action: wayWords[word], Package: known(name), Target: known(target)}
	switch w.Action {
	case remediationplan.WayUpgrade:
		w.Text = "Upgrade " + what + "."
	case remediationplan.WayRefresh:
		w.Text = "Refresh " + what + ", inside the range that is declared today."
	case remediationplan.WayOverride:
		w.Text = "Force " + what + "."
	case remediationplan.WayReplace:
		w.Text = "Replace " + what + "."
	case remediationplan.WayBlocked:
		w.Text = "The upgrade of " + what + " is blocked."
	case remediationplan.WayNone:
		w.Text = "Audit names no step for it."
	}
	return w
}

func (b *shown) ends() []string {
	places := []string{}
	for _, e := range b.plan.Ends {
		places = append(places, e.Place)
	}
	return places
}

// withAdvisories adds the advisories of a finding that the list does not have.
func withAdvisories(list []remediationplan.Advisory, p *FoundPackage) []remediationplan.Advisory {
	for _, a := range p.Advisories {
		if !slices.ContainsFunc(list, func(o remediationplan.Advisory) bool { return o.ID == a.ID }) {
			list = append(list, a.Advisory)
		}
	}
	return list
}

func (b *shown) exploited() remediationplan.Exploited {
	out := remediationplan.Exploited{List: remediationplan.ListNotRead, Entries: []remediationplan.ExploitedEntry{}}
	if b.ExploitedRead {
		out.List = remediationplan.ListRead
	}
	open, whole := b.openFindings()
	for _, p := range b.Packages {
		state := b.stateOf(p, open, whole)
		for _, a := range p.Advisories {
			if !a.Exploited {
				continue
			}
			e := remediationplan.ExploitedEntry{ID: a.ID, URL: a.URL, Package: model.CleanTextUnbounded(p.Name), Version: model.CleanTextUnbounded(p.Version), At: []remediationplan.StateAt{}}
			for _, place := range b.ends() {
				e.At = append(e.At, remediationplan.StateAt{Place: place, State: state})
			}
			out.Entries = append(out.Entries, e)
		}
	}
	return out
}

// openFindings gives the findings of what stays open. whole is false when a list left packages out, or
// when nobody knows which finding a package that stays open has.
func (b *shown) openFindings() (open []*FoundPackage, whole bool) {
	whole = true
	add := func(f *FoundPackage) {
		if open = append(open, f); f == nil {
			whole = false
		}
	}
	look := func(packages []digest.PackageCount, more int) {
		whole = whole && more == 0
		for _, p := range packages {
			add(b.findingOf(p))
		}
	}
	if !b.CopiesComputed {
		for _, c := range b.remaining() {
			add(b.finding(keyOf(c.Record, c.Name, c.Version)))
		}
		return open, whole
	}
	for _, r := range b.Records {
		for _, c := range r.Residual {
			look(c.Packages, c.PackagesMore)
		}
		if r.Group != nil {
			look(r.Group.Packages, r.Group.PackagesMore)
		}
	}
	return open, whole
}

// stateOf says whether an installed version is still open when the plan is merged. It is cleared only
// when it is counted today, no copy of it is in doubt, and all that stays open is known. Else nobody knows.
func (b *shown) stateOf(p FoundPackage, open []*FoundPackage, whole bool) string {
	is := func(key facts.RecordKey) bool { return key.Name == p.Name && key.Version == p.Version }
	counted := !b.CopiesComputed || slices.ContainsFunc(b.Copies, func(c facts.Copy) bool {
		key, affected := installed(c)
		return affected && is(key)
	})
	switch {
	case slices.ContainsFunc(open, func(f *FoundPackage) bool { return f != nil && is(facts.RecordKey{Name: f.Name, Version: f.Version}) }):
		return remediationplan.ExploitedOpen
	case counted && whole && !b.doubted(p):
		return remediationplan.ExploitedCleared
	}
	return remediationplan.ExploitedNotKnown
}

func (b *shown) limits() *remediationplan.PlannerLimits {
	if !b.evaluated() {
		return nil
	}
	out := remediationplan.PlannerLimits{State: remediationplan.LimitsPartial, Reasons: []remediationplan.Note{}}
	if b.Candidates.Status == "computed" {
		out.State = remediationplan.LimitsComplete
	}
	for _, reason := range b.Candidates.Reasons {
		out.Reasons = append(out.Reasons, note(reason))
	}
	return &out
}

// baseline is the runtime that Audit looked at for the project, or nil.
func (b *shown) baseline() *facts.RuntimeBaseline {
	if b.Candidates == nil || b.Candidates.Runtime == nil || b.Candidates.Runtime.Runtime == "" {
		return nil
	}
	return b.Candidates.Runtime
}

func (b *shown) judgedOn() *remediationplan.JudgedOn {
	base := b.baseline()
	if base == nil {
		return nil
	}
	evaluated := base.Evaluated
	if b.planSet() != nil {
		evaluated = b.PinSet.Python
	}
	line := lineLike(evaluated, lineForm(base))
	out := remediationplan.JudgedOn{Name: model.CleanTextUnbounded(base.Runtime), Line: known(model.CleanTextUnbounded(line)), IsToday: remediationplan.IsTodayNo}
	switch {
	case evaluated == "" || base.Current == "" || onlyLowest(base): // the lowest allowed version is no version of today
		out.IsToday = remediationplan.IsTodayNotKnown
	case lineLike(base.Current, lineForm(base)) == line:
		out.IsToday = remediationplan.IsTodayYes
	}
	return &out
}

func (b *shown) support() []remediationplan.Support {
	base := b.baseline()
	if base == nil {
		return []remediationplan.Support{}
	}
	s := remediationplan.Support{Name: model.CleanTextUnbounded(base.Runtime), Today: supportLine(lineLike(base.Current, lineForm(base)), base.CurrentStatus, base.CurrentEOL),
		DeclaredIn: []string{}, ScheduleURL: known(model.AdvisoryURL(base.Schedule)), ScheduleRead: known(model.CleanTextUnbounded(base.ScheduleRetrieved))}
	if i := slices.IndexFunc(b.plan.Runtimes, func(r remediationplan.Runtime) bool { return r.Name == base.Runtime }); i >= 0 {
		s.Runtime = &b.plan.Runtimes[i].ID
	}
	// The status of the target is not saved. A line that the rule for the end of life gave is supported.
	suggested := remediationplan.StatusUnknown
	if base.RecommendedReason != "" {
		suggested = remediationplan.StatusSupported
	}
	s.Suggested = supportLine(base.Recommended, suggested, base.RecommendedEOL)
	for _, f := range b.RuntimeFiles {
		if f.Runtime == base.Runtime {
			s.DeclaredIn = append(s.DeclaredIn, f.File)
		}
	}
	if UpgradeWaits(BesideSet(b.PinSet, base, b.RuntimeDue)) {
		s.UpgradeMonths = b.UpgradeMonths
	}
	s.StatedBy, s.LowerBound = b.statedBy(base), onlyLowest(base)
	if s.Today == nil {
		s.VersionFiles = b.disagreeing(base.Runtime)
	}
	for _, named := range b.NoLine {
		if (s.Today == nil || s.LowerBound) && named.Runtime == base.Runtime && named.Text != "" {
			s.NotUsable = append(s.NotUsable, remediationplan.InFile{File: named.File, Text: named.Text})
		}
	}
	return []remediationplan.Support{s}
}

// onlyLowest says that a baseline has no version of today, and only the lowest one that the project allows.
func onlyLowest(base *facts.RuntimeBaseline) bool {
	return base.Current != "" && base.CurrentBasis == "floor"
}

// BesideSet is the baseline of a project as its plan has it. A set of versions for the pins gives the order that the
// upgrade of the runtime lacked, so that limit is gone. due says why the upgrade then stands beside the set, "" when it is not due.
func BesideSet(set *model.PinSet, base *facts.RuntimeBaseline, due string) *facts.RuntimeBaseline {
	if base == nil || set == nil || set.Status != model.PinSetFound {
		return base
	}
	beside := *base
	beside.Upgrade = cmp.Or(base.Upgrade, due)
	beside.Limits = slices.DeleteFunc(slices.Clone(base.Limits), func(l string) bool { return l == model.LimitUpgradeWithoutOrder })
	return &beside
}

// UpgradeWaits says that the plan has no upgrade of a runtime only because its support does not end within the limit of
// months yet.
func UpgradeWaits(base *facts.RuntimeBaseline) bool {
	return base != nil && base.Current != "" && base.CurrentStatus == remediationplan.StatusEnding && base.CurrentEOL != "" && base.Upgrade == "" &&
		!slices.ContainsFunc(base.Limits, func(l string) bool {
			return l == model.LimitUpgradeWithoutOrder || l == freshness.LimitNoLongerSupport || l == freshness.LimitNoMaintainedLine
		})
}

// statedFile is the file that states the version of today. It is empty for a measured release. It is false when the run
// does not say what states the version, or names no file of the project.
func statedFile(base *facts.RuntimeBaseline) (string, bool) {
	if base.StatedBy == nil || base.Current == "" {
		return "", false
	}
	if file := model.CleanTextUnbounded(base.StatedBy.File); base.StatedBy.File == "" || remediationplan.InProject(file) {
		return file, true
	}
	return "", false
}

// statedBy says what states the version of today, and what names another one. It is nil when the run does not say it. A
// file whose name does not print as a path is not named.
func (b *shown) statedBy(base *facts.RuntimeBaseline) *remediationplan.StatedBy {
	file, named := statedFile(base)
	if !named {
		return nil
	}
	text := model.CleanTextUnbounded(base.StatedBy.Text)
	out := &remediationplan.StatedBy{File: file, Others: []remediationplan.InFile{}}
	if base.Current != freshness.LineKey(base.Runtime, base.Current) {
		out.Version = model.CleanTextUnbounded(base.Current)
	}
	var seen []remediationplan.InFile
	for _, other := range b.Named {
		one := remediationplan.InFile{File: other.File, Text: other.Text}
		if other.Runtime != base.Runtime || other.Text == text || slices.Contains(seen, one) || !b.differs(other, base) {
			continue
		}
		seen = append(seen, one)
		if len(out.Others) < remediationplan.MaxOthers && (one.File == "" || remediationplan.InProject(one.File)) {
			out.Others = append(out.Others, one)
		} else {
			out.OthersMore++
		}
	}
	return out
}

// differs says whether a file leaves no room for the version of today: it names other lines, or a range that does not
// allow it. A range that Audit cannot compare proves nothing. A version of today that lacks its last number counts with
// its first and its newest release. A whole line that is the lowest one of the range has a release that the range allows.
func (b *shown) differs(named RuntimeNamed, base *facts.RuntimeBaseline) bool {
	line, first := freshness.LineKey(base.Runtime, base.Current), base.Current
	for strings.Count(first, ".") < 2 {
		first += ".0"
	}
	if onLine := slices.Contains(named.Lines, line); named.Range == "" || onLine && base.Current == line {
		return !onLine
	}
	for _, release := range []string{first, facts.NewestOfLine(base.Current)} {
		if b.Ranges == nil {
			return false
		}
		if allowed, understood := b.Ranges(release, named.Range); allowed || !understood {
			return false
		}
	}
	return true
}

// disagreeing gives the version files of a runtime when they name different lines, and nothing when they do not.
func (b *shown) disagreeing(runtime string) []remediationplan.InFile {
	var files []remediationplan.InFile
	lines := map[string]bool{}
	for _, named := range b.Named {
		one := remediationplan.InFile{File: named.File, Text: named.Text}
		if named.Runtime == runtime && named.Pin && named.Range == "" && remediationplan.InProject(one.File) && !slices.Contains(files, one) {
			files, lines[named.Lines[0]] = append(files, one), true
		}
	}
	if len(lines) < 2 {
		return nil
	}
	return files
}

// lineForm is a line of the runtime that shows how many numbers name one: the target, or today's own line
// when there is no target.
func lineForm(base *facts.RuntimeBaseline) string {
	if own := freshness.LineKey(base.Runtime, base.Current); base.Recommended == "" && own != "" {
		return own + ".x"
	}
	return base.Recommended
}

// supportLine gives nil when no line is known.
func supportLine(line, status, end string) *remediationplan.SupportLine {
	if line == "" {
		return nil
	}
	return &remediationplan.SupportLine{Line: model.CleanTextUnbounded(line), Status: cmp.Or(status, remediationplan.StatusUnknown), End: known(end)}
}

func (b *shown) releaseAge() remediationplan.ReleaseAge {
	out := remediationplan.ReleaseAge{State: remediationplan.AgeNotKnown, PassedOver: []remediationplan.PackageRelease{}}
	if !b.evaluated() {
		return out
	}
	out.State = remediationplan.AgeNotApplied
	if age := b.Candidates.ReleaseAge; age != nil {
		out.State, out.Minutes, out.Source, out.NewUnchecked = remediationplan.AgeApplied, &age.Minutes, known(model.CleanTextUnbounded(age.Source)), age.NewUnchecked
	} else if b.PinSet.Searched() {
		return b.ageOfSet(out)
	}
	if b.Candidates.Recommendations == nil {
		return out
	}
	for _, r := range *b.Candidates.Recommendations {
		for _, trial := range r.Evaluated {
			passed := remediationplan.PackageRelease{Package: model.CleanTextUnbounded(r.Controller.Name), Version: model.CleanTextUnbounded(trial.Target)}
			if trial.Target != "" && slices.Contains(trial.Held, releaseTooNew) && !slices.Contains(out.PassedOver, passed) {
				out.PassedOver = append(out.PassedOver, passed)
			}
		}
	}
	return out
}

// targets lists the releases that the steps write, each once for a step.
func (b *shown) targets() []remediationplan.TargetRelease {
	out := []remediationplan.TargetRelease{}
	for _, s := range b.plan.Steps {
		var seen []remediationplan.PackageRelease
		for _, e := range s.Edits {
			// The name in a manifest can be an alias of the package.
			name, _ := facts.SelectorRange(e.Value, e.Before)
			release := remediationplan.PackageRelease{Package: cmp.Or(name, e.Value), Version: e.Target}
			if e.Target == "" || slices.Contains(seen, release) {
				continue
			}
			seen = append(seen, release)
			out = append(out, remediationplan.TargetRelease{Place: s.Place, Step: s.ID, Package: model.CleanTextUnbounded(release.Package),
				Version: model.CleanTextUnbounded(release.Version), Published: b.published(s, e.Target), URL: b.releasePage(release)})
		}
	}
	return out
}

// published is when the release of a step was published, where the row of the step says it.
func (b *shown) published(s remediationplan.Step, version string) *string {
	i := slices.IndexFunc(b.Records, func(r digest.Record) bool { return r.ID == s.Source })
	if i < 0 || b.Records[i].Target == nil || b.Records[i].Target.Version != version {
		return nil
	}
	return known(model.CleanTextUnbounded(b.Records[i].Target.Published))
}

// releasePage is the address of a release in the public registry. A private package can share a name
// with a public one, so there is none unless every installed copy of the package is known to come from
// the public registry.
func (b *shown) releasePage(r remediationplan.PackageRelease) *string {
	public := false
	for _, c := range b.Copies {
		if c.Name != r.Package {
			continue
		}
		if public = c.Public; !public {
			break
		}
	}
	if !public || b.ReleasePage == "" {
		return nil
	}
	parts := strings.Split(r.Package, "/") // A scope or a vendor stands before a slash.
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return known(strings.NewReplacer("{name}", strings.Join(parts, "/"), "{version}", url.PathEscape(r.Version)).Replace(b.ReleasePage))
}

// fit lists what the planner says of versions that a library did not ask for: a peer that an installed
// copy does not satisfy, and a package that keeps an upgrade out.
func (b *shown) fit() []remediationplan.Note {
	out := []remediationplan.Note{}
	add := func(code, text string) {
		if n := (remediationplan.Note{Code: code, Text: model.CleanTextUnbounded(text)}); !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	if b.Candidates == nil || b.Candidates.Plan == nil {
		return out
	}
	for _, a := range b.Candidates.Plan.Actions {
		for _, peer := range a.UnmetPeers {
			add("unmet_peers", peer)
		}
	}
	for _, c := range b.remaining() {
		for _, s := range c.NextSteps {
			if detail, conflict := strings.CutPrefix(s.Reason, "conflicting_dependency:"); conflict && s.Action == stepBlocked {
				add("conflicting_dependency", s.Package+" "+s.Target+": "+detail)
			}
		}
	}
	return out
}

// checks says what Audit checked for the project. It is read from what the run saved, so that a check
// is named only where it was made. The sentences are true for every ecosystem.
func (b *shown) checks() remediationplan.Checks {
	const (
		runs         = "That the project installs, builds, runs or passes its tests"
		moveTogether = "What must move together."
	)
	if !b.Audited {
		return remediationplan.Checks{Done: []string{}, NotDone: []string{"The packages of this project."}}
	}
	done, notDone := []string{"The installed versions were compared with the advisories."}, []string{}
	if b.FailedInPart {
		notDone = append(notDone, "That every installed version was compared: a part of this project's audit failed.")
	}
	for _, text := range b.NotCompared {
		notDone = append(notDone, strings.ToUpper(text[:1])+text[1:]+".")
	}
	if len(notDone) > 0 {
		done[0] = "Installed versions were compared with the advisories."
	}
	switch {
	case b.Affected == 0:
		return remediationplan.Checks{Done: done, NotDone: append(notDone, runs+".")}
	case !b.evaluated():
		return remediationplan.Checks{Done: done, NotDone: append(notDone, "Which releases clear them.", runs+".")}
	}
	judged, pins := b.judgedTogether(), len(b.Candidates.Groups) > 0
	switch {
	case b.planSet() != nil:
		return b.checksOfSet(done, notDone, runs)
	case judged:
		done = append(done, "The steps of Audit's consolidated plan were judged together, on the saved dependency data.")
	case b.PinSet != nil && b.PinSet.Status == model.PinSetNone:
		done = append(done, "Audit looked for releases that clear them, and for one set of versions that fits together.")
	case b.PinSet != nil:
		done, notDone = append(done, "Audit looked for releases that clear them."), append(notDone, "Whether one set of versions fits together.")
	case pins || len(b.Candidates.Reasons) == 0:
		done = append(done, "Audit looked for releases that clear them.")
	default: // The reasons say what was missing, and no release was found: nobody knows how far it looked.
		notDone = append(notDone, "A whole search for releases that clear them.")
	}
	if b.CopiesComputed && slices.ContainsFunc(b.remaining(), func(c facts.RecommendationCopy) bool { return len(c.NextSteps) > 0 }) {
		done = append(done, "A step for a copy that the consolidated plan leaves open was judged after that plan.")
	}
	planned := len(b.plan.Steps) > 0
	if pins && !judged && b.movesKnown() {
		done, notDone = append(done, moveTogether), append(notDone, "In which order they can move.")
	} else if pins && !judged && (b.PinSet == nil || b.PinSet.Status != model.PinSetNone) {
		notDone = append(notDone, moveTogether)
	}
	if judged && !planned {
		notDone = append(notDone, "In which order the steps can be merged.")
	}
	if !judged && !planned && !pins {
		return remediationplan.Checks{Done: done, NotDone: append(notDone, runs+".")}
	}
	if notDone = append(notDone, runs+" with the new versions."); judged || planned {
		notDone = append(notDone, "What a part of the plan clears when it stands alone.", "Who publishes the build of a runtime.")
	}
	return remediationplan.Checks{Done: done, NotDone: notDone}
}

// checksOfSet says what was checked for a set of versions.
func (b *shown) checksOfSet(done, notDone []string, runs string) remediationplan.Checks {
	compared := "The new versions were compared with what each package of the set asks for."
	if set := b.set(); len(set.NotChecked) > 0 {
		if slices.ContainsFunc(set.NotChecked, func(u remediationplan.SetUnproven) bool { return !u.NeedsRead || u.NeedsCanDiffer }) {
			compared = "The new versions were compared with what the packages of the set ask for, as far as Audit could read it."
		}
		notDone = append(notDone, "Whether the package manager accepts the whole set: the plan names the parts that can stop it.")
	}
	done = append(done, compared)
	if !slices.ContainsFunc(b.PinSet.Changes, func(c model.PinChange) bool { return !c.Clear }) {
		done = append(done, "Each new version of a listed package was compared with the advisories.")
	} else {
		notDone = append(notDone, "That each new version of a listed package has no advisory: the plan names those that were not compared.")
	}
	if len(b.plan.Runtimes) > 0 && !b.setOnTarget() {
		notDone = append(notDone, "Whether the set also holds after the change of the runtime.")
	}
	return remediationplan.Checks{Done: done, NotDone: append(notDone, runs+" with the new versions.")}
}

// judgedTogether says whether the consolidated plan moves a package. A plan that only raises the
// runtime has nothing to judge together.
func (b *shown) judgedTogether() bool {
	return b.Candidates.Plan != nil && slices.ContainsFunc(b.Candidates.Plan.Actions, func(a facts.PlanAction) bool { return planWords[a.Action] != raisesRuntime })
}

// known gives nil for a text that was not saved.
func known(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}
