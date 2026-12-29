package plansteps

import (
	"cmp"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// Found is what findings.json says of a project beside its plan.
type Found struct {
	// Packages are the installed versions that have an advisory.
	Packages []FoundPackage `json:"packages"`
	// ExploitedRead says that the list of known-exploited advisories answered for every advisory.
	ExploitedRead bool `json:"exploited_read"`
	// RuntimeFiles are the files of the repository that name a runtime.
	RuntimeFiles []RuntimeFile `json:"runtime_files"`
}

// FoundPackage is an installed version with its advisories, and the worst severity of them.
type FoundPackage struct {
	Name       string          `json:"name"`
	Version    string          `json:"version"`
	Severity   string          `json:"severity"`
	Advisories []FoundAdvisory `json:"advisories"`
}

// FoundAdvisory is an advisory. Exploited says that the list of known-exploited advisories has it.
type FoundAdvisory struct {
	remediationplan.Advisory
	Exploited bool `json:"exploited"`
}

// RuntimeFile is a file that names a runtime.
type RuntimeFile struct {
	Runtime string `json:"runtime"`
	File    string `json:"file"`
}

const releaseTooNew = "release_too_new"

// wayWords has every word of Audit for what would go on with a copy that stays open: the classes of a
// row's route, and the actions of a next step.
var wayWords = map[string]string{
	digest.ClassBump:     remediationplan.WayUpgrade,
	digest.ClassMajor:    remediationplan.WayUpgrade,
	digest.ClassParent:   remediationplan.WayUpgrade,
	"parent-upgrade":     remediationplan.WayUpgrade,
	"owner-upgrade":      remediationplan.WayUpgrade,
	"manifest-edit":      remediationplan.WayUpgrade,
	digest.ClassRefresh:  remediationplan.WayRefresh,
	"refresh":            remediationplan.WayRefresh,
	digest.ClassOverride: remediationplan.WayOverride,
	"owner-override":     remediationplan.WayOverride,
	digest.ClassReplace:  remediationplan.WayReplace,
	stepBlocked:          remediationplan.WayBlocked,
	digest.ClassNone:     remediationplan.WayNone,
}

const stepBlocked = "upgrade-blocked"

// RunOf is what the record tells about the run. assessedAt is the time at which the evidence for the
// recommendations was assessed, "" when the run had none.
func RunOf(f model.Findings, candidates []facts.ProjectCandidates, assessedAt string) remediationplan.Run {
	run := remediationplan.Run{AssessedAt: known(assessedAt), AuditVersion: model.CleanText(f.AuditVersion), Scope: f.Scope,
		Sources: []remediationplan.AdvisorySource{}, Limits: []string{}}
	for _, limit := range f.Limits {
		run.Limits = append(run.Limits, model.CleanText(limit))
	}
	add := func(name, statuses string) {
		name = model.CleanText(name)
		at := slices.IndexFunc(run.Sources, func(s remediationplan.AdvisorySource) bool { return s.Name == name })
		if at < 0 {
			run.Sources, at = append(run.Sources, remediationplan.AdvisorySource{Name: name, Statuses: []string{}}), len(run.Sources)
		}
		run.Sources[at].Statuses = union(run.Sources[at].Statuses, strings.Split(model.CleanText(statuses), ", "))
	}
	for _, c := range candidates {
		for _, s := range c.AdvisorySources {
			add(s.Name, s.Status)
		}
	}
	if len(run.Sources) > 0 {
		return run
	}
	status := "not fetched"
	if model.EnrichedDetails(f.AdvisoryDetails) {
		status = "fetched"
		if f.AdvisoryDetails == "cached" {
			status = "cached"
		}
	}
	for _, name := range f.Run.EffectiveAdvisoryOptions().Sources {
		add(name, status)
	}
	return run
}

// FoundIn reads what the findings say of one of their projects.
func FoundIn(f model.Findings, p model.Project) Found {
	out := Found{Packages: []FoundPackage{}, RuntimeFiles: []RuntimeFile{}}
	asked, answered := 0, 0
	for _, l := range p.Libraries {
		if len(l.Advisories) == 0 {
			continue
		}
		found := FoundPackage{Name: l.Name, Version: l.Version, Severity: remediationplan.SeverityUnknown}
		for _, a := range l.Advisories {
			found.Severity = worse(found.Severity, severityOf(a))
			listed := false
			if asked++; a.Enrichment != nil {
				listed = slices.ContainsFunc(a.Enrichment.KEV, func(k model.KEVEntry) bool { return k.Listed })
				if slices.Contains([]string{"fetched", "cached", "not_applicable"}, a.Enrichment.Status.KEV) {
					answered++
				}
			}
			found.Advisories = append(found.Advisories, FoundAdvisory{remediationplan.Advisory{
				ID: model.CleanText(a.ShownID()), URL: known(model.AdvisoryURL(a.URL))}, listed})
		}
		out.Packages = append(out.Packages, found)
	}
	out.ExploitedRead = asked > 0 && answered == asked
	if f.Runtimes != nil {
		for _, d := range f.Runtimes.Declarations {
			file := RuntimeFile{Runtime: d.Runtime, File: model.CleanText(d.File)}
			if d.Project == p.Dir && d.File != "" && !slices.Contains(out.RuntimeFiles, file) {
				out.RuntimeFiles = append(out.RuntimeFiles, file)
			}
		}
	}
	return out
}

// severityOf gives the severity by which Audit orders an advisory, in the words of the record.
func severityOf(a model.Advisory) string {
	switch band := cmp.Or(model.AdvisoryBand(a), a.Severity); band {
	case remediationplan.SeverityCritical, remediationplan.SeverityHigh, remediationplan.SeverityModerate, remediationplan.SeverityLow:
		return band
	case "medium":
		return remediationplan.SeverityModerate
	case "info", "none":
		return remediationplan.SeverityLow
	}
	return remediationplan.SeverityUnknown
}

func worse(a, b string) string {
	if slices.Index(remediationplan.Severities, b) < slices.Index(remediationplan.Severities, a) {
		return b
	}
	return a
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
		Checks: b.checks()}
}

// evaluated says whether Audit looked for repairs in the project.
func (b *shown) evaluated() bool {
	return b.Audited && b.Candidates != nil && b.Candidates.Status != statusUnsupported
}

func (b *shown) found(name, version string) *FoundPackage {
	i := slices.IndexFunc(b.Packages, func(p FoundPackage) bool { return p.Name == name && p.Version == version })
	if i < 0 {
		return nil
	}
	return &b.Packages[i]
}

func (b *shown) severityIn(name, version string) string {
	if p := b.found(name, version); p != nil {
		return p.Severity
	}
	return remediationplan.SeverityUnknown
}

// installed gives the package of an affected copy, and false for a copy that is not affected.
func installed(c facts.Copy) (facts.RecordKey, bool) {
	if c.Record != nil {
		return *c.Record, c.Status == "affected"
	}
	return facts.RecordKey{Name: c.Name, Version: c.Version}, c.Status == "affected"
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
				*today.Of(b.severityIn(key.Name, key.Version))++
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
			for _, c := range b.remaining() {
				*row.Of(b.severityIn(c.Name, c.Version))++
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
	if b.Candidates == nil || b.Candidates.Plan == nil {
		return nil
	}
	return b.Candidates.Plan.Remaining
}

func (b *shown) staysOpen() []remediationplan.StaysOpen {
	out := []remediationplan.StaysOpen{}
	if len(b.plan.Ends) == 0 {
		return out
	}
	if !b.CopiesComputed {
		for _, c := range b.remaining() {
			out = append(out, b.left(c))
		}
		return out
	}
	for _, r := range b.Records {
		for _, c := range r.Residual {
			e := b.entry(c.ID, c.Packages, c.PackagesMore, c.Copies, c.WorstBand, c.Route, c.Reason)
			if c.PackagesMore > 0 { // The row does not say which advisories the packages have that it left out.
				b.open = append(b.open, remediationplan.Open{About: "beside.stays_open", Reason: remediationplan.ReasonListCut,
					Look: fmt.Sprintf("%s%s: %d packages more", inRows, c.ID, c.PackagesMore)})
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

// entry is one line of what the rows leave open.
func (b *shown) entry(source string, packages []digest.PackageCount, more, count int, severity string, route digest.Route, reasons ...string) remediationplan.StaysOpen {
	e := remediationplan.StaysOpen{Source: source, Packages: []remediationplan.PackageCount{}, PackagesMore: more, Count: count, Severity: severity,
		Advisories: []remediationplan.Advisory{}, OpenAt: b.ends()}
	for _, p := range packages {
		e.Packages = append(e.Packages, remediationplan.PackageCount{Name: model.CleanText(p.Name), Version: model.CleanText(p.Version), Count: p.Copies})
		e.Advisories = b.advisories(e.Advisories, p.Name, p.Version)
	}
	var texts []string
	for _, reason := range reasons {
		texts = append(texts, model.ReasonText(reason))
	}
	e.Reason = remediationplan.Note{Code: model.CleanText(strings.Join(reasons, ", ")), Text: model.CleanText(strings.Join(texts, ", "))}
	word := route.Class
	if word == digest.ClassNone && route.Target != "" {
		word = stepBlocked // A route without a class names a release only where Audit could not install it.
	}
	e.Way = wayOf(word, route.Package, route.Target)
	return e
}

// left is one package that the plan leaves open, with the first step that Audit names for it.
func (b *shown) left(c facts.RecommendationCopy) remediationplan.StaysOpen {
	e := remediationplan.StaysOpen{Source: c.Location, Count: 1, Severity: b.severityIn(c.Name, c.Version), OpenAt: b.ends(),
		Packages:   []remediationplan.PackageCount{{Name: model.CleanText(c.Name), Version: model.CleanText(c.Version), Count: 1}},
		Advisories: b.advisories([]remediationplan.Advisory{}, c.Name, c.Version)}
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
	e.Way = wayOf(word, step.Package, step.Target)
	return e
}

// note splits a reason of Audit into its code and what it names, such as conflicting_dependency:<package>.
func note(reason string) remediationplan.Note {
	code, detail, _ := strings.Cut(reason, ":")
	text := model.ReasonText(code)
	if detail != "" {
		text += ": " + detail
	}
	return remediationplan.Note{Code: model.CleanText(code), Text: model.CleanText(text)}
}

// wayOf puts a word of Audit into those of the record. A word that nobody placed gives no action, and
// the check of the record then refuses the values.
func wayOf(word, name, target string) remediationplan.Way {
	name, target = model.CleanText(name), model.CleanText(target)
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

// advisories adds those of an installed version that the list does not have.
func (b *shown) advisories(list []remediationplan.Advisory, name, version string) []remediationplan.Advisory {
	p := b.found(name, version)
	if p == nil {
		return list
	}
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
	for _, p := range b.Packages {
		state := b.stateOf(p)
		for _, a := range p.Advisories {
			if !a.Exploited {
				continue
			}
			e := remediationplan.ExploitedEntry{ID: a.ID, URL: a.URL, Package: model.CleanText(p.Name), Version: model.CleanText(p.Version), At: []remediationplan.StateAt{}}
			for _, place := range b.ends() {
				e.At = append(e.At, remediationplan.StateAt{Place: place, State: state})
			}
			out.Entries = append(out.Entries, e)
		}
	}
	return out
}

// stateOf says whether an installed version is still open when the plan is merged. It is not known for
// one that no affected copy has, and for one that can be among the packages that a list left out.
func (b *shown) stateOf(p FoundPackage) string {
	counted := !b.CopiesComputed || slices.ContainsFunc(b.Copies, func(c facts.Copy) bool {
		key, affected := installed(c)
		return affected && key.Name == p.Name && key.Version == p.Version
	})
	state := remediationplan.ExploitedCleared
	if !counted {
		state = remediationplan.ExploitedNotKnown
	}
	look := func(packages []digest.PackageCount, more int) {
		switch {
		case slices.ContainsFunc(packages, func(o digest.PackageCount) bool { return o.Name == p.Name && o.Version == p.Version }):
			state = remediationplan.ExploitedOpen
		case more > 0 && state == remediationplan.ExploitedCleared:
			state = remediationplan.ExploitedNotKnown
		}
	}
	if !b.CopiesComputed {
		for _, c := range b.remaining() {
			look([]digest.PackageCount{{Name: c.Name, Version: c.Version}}, 0)
		}
		return state
	}
	for _, r := range b.Records {
		for _, c := range r.Residual {
			look(c.Packages, c.PackagesMore)
		}
		if r.Group != nil {
			look(r.Group.Packages, r.Group.PackagesMore)
		}
	}
	return state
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
	line := lineLike(base.Evaluated, base.Recommended)
	out := remediationplan.JudgedOn{Name: model.CleanText(base.Runtime), Line: known(model.CleanText(line)), IsToday: remediationplan.IsTodayNo}
	switch {
	case base.Evaluated == "" || base.Current == "":
		out.IsToday = remediationplan.IsTodayNotKnown
	case lineLike(base.Current, base.Recommended) == line:
		out.IsToday = remediationplan.IsTodayYes
	}
	return &out
}

func (b *shown) support() []remediationplan.Support {
	base := b.baseline()
	if base == nil {
		return []remediationplan.Support{}
	}
	s := remediationplan.Support{Name: model.CleanText(base.Runtime), Today: supportLine(lineLike(base.Current, base.Recommended), base.CurrentStatus, base.CurrentEOL),
		DeclaredIn: []string{}, ScheduleURL: known(model.AdvisoryURL(base.Schedule)), ScheduleRead: known(model.CleanText(base.ScheduleRetrieved))}
	if i := slices.IndexFunc(b.plan.Runtimes, func(r remediationplan.Runtime) bool { return r.Name == base.Runtime }); i >= 0 {
		s.Runtime = &b.plan.Runtimes[i].ID
	}
	// The status of these two lines is not saved. The fallback is chosen because it has twelve months of
	// support, so it is supported, and so is a line whose support does not end before that of the fallback.
	suggested := remediationplan.StatusUnknown
	if f := base.Fallback; f != nil {
		s.Fallback = supportLine(f.Line, remediationplan.StatusSupported, f.End)
		if f.End != "" && base.RecommendedEOL >= f.End {
			suggested = remediationplan.StatusSupported
		}
	}
	s.Suggested = supportLine(base.Recommended, suggested, base.RecommendedEOL)
	for _, f := range b.RuntimeFiles {
		if f.Runtime == base.Runtime {
			s.DeclaredIn = append(s.DeclaredIn, f.File)
		}
	}
	return []remediationplan.Support{s}
}

// supportLine gives nil when no line is known.
func supportLine(line, status, end string) *remediationplan.SupportLine {
	if line == "" {
		return nil
	}
	return &remediationplan.SupportLine{Line: model.CleanText(line), Status: cmp.Or(status, remediationplan.StatusUnknown), End: known(end)}
}

func (b *shown) releaseAge() remediationplan.ReleaseAge {
	out := remediationplan.ReleaseAge{State: remediationplan.AgeNotKnown, PassedOver: []remediationplan.PackageRelease{}}
	if !b.evaluated() {
		return out
	}
	out.State = remediationplan.AgeNotApplied
	if age := b.Candidates.ReleaseAge; age != nil {
		out.State, out.Minutes, out.Source, out.NewUnchecked = remediationplan.AgeApplied, &age.Minutes, known(model.CleanText(age.Source)), age.NewUnchecked
	}
	if b.Candidates.Recommendations == nil {
		return out
	}
	for _, r := range *b.Candidates.Recommendations {
		for _, trial := range r.Evaluated {
			passed := remediationplan.PackageRelease{Package: model.CleanText(r.Controller.Name), Version: model.CleanText(trial.Target)}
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
			out = append(out, remediationplan.TargetRelease{Place: s.Place, Step: s.ID, Package: model.CleanText(release.Package),
				Version: model.CleanText(release.Version), Published: b.published(s, e.Target), URL: b.releasePage(release)})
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
	return known(model.CleanText(b.Records[i].Target.Published))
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
		if n := (remediationplan.Note{Code: code, Text: model.CleanText(text)}); !slices.Contains(out, n) {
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

func (b *shown) pins() []remediationplan.Pin {
	out := []remediationplan.Pin{}
	if b.plan.NoPlan == nil || b.plan.NoPlan.Reason != remediationplan.NoPlanPinsWithoutOrder {
		return out
	}
	for _, g := range b.Candidates.Groups {
		pin := remediationplan.Pin{Package: model.CleanText(g.Package), Today: model.CleanText(g.Current), Fixed: model.CleanText(g.Target)}
		if !slices.Contains(out, pin) {
			out = append(out, pin)
		}
	}
	return out
}

// checks says what Audit checked for the project. The sentences are true for every ecosystem.
func (b *shown) checks() remediationplan.Checks {
	const never = "That the project installs, builds, runs or passes its tests with the new versions."
	switch {
	case !b.Audited:
		return remediationplan.Checks{Done: []string{}, NotDone: []string{"The packages of this project."}}
	case !b.evaluated():
		return remediationplan.Checks{Done: []string{"The installed versions were compared with the advisories."},
			NotDone: []string{"Which releases clear them."}}
	case len(b.plan.Steps) == 0:
		return remediationplan.Checks{Done: []string{"The installed versions were compared with the advisories.", "Audit looked for releases that clear them."},
			NotDone: []string{"What must move together.", never}}
	}
	done := []string{"The installed versions were compared with the advisories.", "The steps of Audit's consolidated plan were judged together, on the saved dependency data."}
	if b.CopiesComputed {
		done = append(done, "A step for a copy that the consolidated plan leaves open was judged after that plan.")
	}
	return remediationplan.Checks{Done: done, NotDone: []string{never, "What a part of the plan clears when it stands alone.", "Who publishes the build of a runtime."}}
}

// known gives nil for a text that was not saved.
func known(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}
