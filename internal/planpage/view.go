package planpage

import (
	"cmp"
	"fmt"
	"net/url"
	"slices"
	"time"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// pageView is everything that the template prints. Every sentence, number and order is decided here
// and not in the template.
type pageView struct {
	Title    string
	About    []string // the line below the title
	Run      []string // the audit run, below that line. Empty for a run without an ID
	Work     *topView // nil on the page of a plan
	Earlier  []earlierView
	Parts    *partsView // what the repository has, when that is more than one part
	List     listView
	Projects []projectView
	Source   sourceView
	Notes    []string // what the counts and words of the page mean
}

type partsView struct {
	words2
	Links []ref
}

// ref is a link inside the page, or to an outside address. Without an address it is text.
type ref struct{ Text, URL string }

// line is one statement: a text, the names that belong to it, its links, and where to look for what
// is not known. The template folds long lists of names.
type line struct {
	Text  string
	Names names
	Links []ref
	Look  string
	// With a choice between two options, the class of the option with which alone the line stands, or of that without which.
	When, Not string
	option    string // the place that the line is about, "" for all
}

// projectView is one part of the repository: its opening and its path, and below them the details.
type projectView struct {
	ID, Name, Today string
	In              string // the part, for the names of the regions, when there are several
	Counts          string // what every number of the part counts
	Exploited       []alarm
	NoPlan          *noPlanView
	Opening         openingView
	Stack           *stackView // nil when nothing is stacked
	Path            pathView
	Stays           *staysView
	JudgedOn        []line
	Both            *bothView
	Rows            []rowView
	Warnings        []warning
	Checked         *checksView
	References      referencesView
	AfterWork       bool
	Following       string // how packages that no step names can move too
}

// noPlanView is a project without an ordered plan. Empty says that nothing is counted as affected, or
// that nobody counted, so its reason is all that there is to say.
type noPlanView struct {
	Empty  bool
	Reason []line
	Fixed  string
	Pins   []plan.Pin
	Tried  []triedFix // the fixes that the search for a set of versions tried, which are in no other table
	Open   []openPin  // the packages without a release that is known to fix all of them
	Some   words2     // that the tables of pins are not the whole list
	Needs  []line     // what must move together, when Audit asked for it
	Order  string     // that this is no order
}

// openPin is a pinned package without a complete fix, and what is known about it.
type openPin struct {
	Package, Today string
	HasFix         bool // that Audit names a release for all of its advisories
	Known          line
}

// triedFix is a release with a fix for which no set of versions was found, and what is in its way.
type triedFix struct {
	Package, Today, Release, Why string
	Advisories                   []ref
	AdvisoriesTitle              string
}

type sourceView struct {
	Settings []sourceRow
}

type sourceRow struct {
	What  string
	Lines []line
}

type checksView struct {
	Missing       *line
	Done, NotDone []string
}

// project is what the parts of the page read of one project: the record, its words and its planned
// pull requests as the steps of the path.
type project struct {
	*words
	plan.Project
	in      string
	noun    noun
	steps   map[stepKey]plan.Step
	counts  map[stepsLike]int
	groups  []*group
	names   map[string]string // the name of each planned pull request, by its ID
	short   map[string]string // the same without how many there are
	labels  map[string]string // the place on the page where its label stands
	raising map[string]raised // the projects with a planned raise of a runtime, by its name
	looked  string            // when Audit looked, "" when it is not saved
	id      string            // its place on the page
	// entries has what the record of the work says of each planned pull request, by its ID, and requests has those that
	// were begun. Both are nil before the work.
	entries, requests map[string]plan.Request
	// Units are those of the project alone, with the one that another project has for both. spots says where the record has each
	// one, and line has the projects whose pull requests stand on each other. See shared.go.
	spots  map[string]spot
	line   []*project
	saved  []plan.Unit // those that the record has in this project
	called string      // the project inside a sentence
}

type stepKey struct{ place, id string }

// stepsLike are the steps of a place, forced versions apart.
type stepsLike struct {
	place  string
	forced bool
}

// view makes the page of a record that passed its check. Without the work it is the page of a plan.
func view(r plan.Record, work *plan.Work) (pageView, error) {
	w := &words{}
	v := pageView{Title: r.Identity.Target, About: aboutRun(r), Work: top(r, work), Source: w.source(r, work)}
	if run := r.Identity.AuditRun; run != nil {
		v.Run = []string{fmt.Sprintf(auditRun, code(run.ID)), fmt.Sprintf(runMade, moment(run.GeneratedAt)), w.checkout(run.Worktree)}
	}
	raising := raisedIn(r)
	shares := map[bool]bool{} // by whether an option has them
	var all []*project
	for i, p := range r.Projects {
		in := &project{words: w, Project: p, noun: say(w, setUnit, countWords, p.Affected.Of), steps: map[stepKey]plan.Step{}, counts: map[stepsLike]int{}, raising: raising,
			id: fmt.Sprintf("p%d", i+1), entries: writtenOf(work, p)}
		if r.Run != nil && r.Run.AssessedAt != nil {
			in.looked = *r.Run.AssessedAt
		}
		if len(r.Projects) > 1 {
			in.in = fmt.Sprintf(", %s (%s)", p.Dir, p.Ecosystem)
		}
		for _, s := range p.Steps {
			in.steps[stepKey{s.Place, s.ID}] = s
			in.counts[stepsLike{s.Place, isForced(s)}]++
		}
		all = append(all, in)
	}
	join(r, all)
	for _, in := range all {
		in.requests, in.groups = begun(in.entries), in.group()
		in.name(in.id)
	}
	for _, in := range all {
		in.nameShared()
	}
	for _, in := range all { // A pull request can stand on one of any project, so all have their names now.
		v.Projects = append(v.Projects, in.view(in.id))
		v.List.add(in)
		if in.hasShares() {
			shares[in.Shape == plan.ShapeFork] = true
		}
	}
	if i := slices.IndexFunc(v.Projects, func(p projectView) bool { return p.Stack != nil }); i >= 0 {
		v.Projects[i].Stack.Explained = true
		// A project whose plan is a set of versions has no lockfile, and one pull request with updates.
		v.Projects[i].Stack.Lockfile = slices.ContainsFunc(r.Projects, func(p plan.Project) bool { return p.Beside == nil || p.Beside.Set == nil })
	}
	v.Parts, v.Notes = parts(r), notes(r, shares[false], shares[true])
	return v, w.err
}

// shapes are the forms of a plan that the page can draw.
var shapes = []string{plan.ShapeOneStack, plan.ShapeMigrationAlone, plan.ShapeMigrationOnTop, plan.ShapeFork}

func (p *project) view(id string) projectView {
	v := projectView{ID: id, Name: directory(p.Dir), Today: fmt.Sprintf(partHeading, p.Ecosystem, p.today()), In: p.in, Counts: fmt.Sprintf(numbersCount, p.noun.many),
		Exploited: p.alarms(), Checked: p.checks(), References: p.references(), Warnings: p.warnings()}
	if p.NoPlan != nil {
		v.NoPlan = p.noPlan()
		return v
	}
	if !slices.Contains(shapes, p.Shape) {
		p.missing(setShape, p.Shape)
	}
	v.Opening, v.Stack, v.Path, v.Stays, v.JudgedOn, v.Both, v.Rows = p.opening(), p.stack(), p.path(), p.stays(), p.judgedOn(), p.writtenByBoth(), p.rows()
	v.AfterWork = p.requests != nil
	if p.Beside != nil {
		v.Following = withCode(p.Beside.Following)
	}
	return v
}

// today says how many are affected today, and how badly.
func (p *project) today() string {
	switch {
	case p.NoPlan != nil && !p.audited():
		return notAudited
	case p.Affected.Value == nil:
		return affectedOpen
	}
	count := p.noun.count(*p.Affected.Value)
	if row := p.severityAt(plan.AtToday); row != nil && row.Total() > 0 {
		return fmt.Sprintf(todaySeverities, count, p.severities(*row))
	}
	return fmt.Sprintf(todayCount, count)
}

// directory names a part of the repository by its directory.
func directory(dir string) string {
	if dir == "." {
		return rootDirectory
	}
	return fmt.Sprintf(directoryOf, code(dir))
}

// projectAt names a project by its folder, where to look for it in a file.
func projectAt(dir string) string {
	if dir == "." {
		return projectAtTop
	}
	return fmt.Sprintf(projectIn, dir)
}

// partNames names each part by its directory. Two parts can stand in one directory, and then their labels tell them
// apart. directories counts without them.
func partNames(r plan.Record) (names []string, directories int) {
	at := map[string]bool{}
	for _, p := range r.Projects {
		at[p.Dir] = true
	}
	for _, p := range r.Projects {
		name := directory(p.Dir)
		if len(at) < len(r.Projects) {
			name = fmt.Sprintf(withKind, name, p.Ecosystem)
		}
		names = append(names, name)
	}
	return names, len(at)
}

// parts says what the repository has, when that is more than one part.
func parts(r plan.Record) *partsView {
	n := len(r.Projects)
	if n < 2 {
		return nil
	}
	name := code(r.Identity.Target)
	names, directories := partNames(r)
	v := &partsView{words2: words2{fmt.Sprintf(isMonorepo, name), fmt.Sprintf(partsByDirectory, n)}}
	if directories == 1 {
		v.words2 = words2{fmt.Sprintf(partsInOne, name, n), eachPart}
	} else if directories < n {
		v.Text = fmt.Sprintf(partsMixed, n)
	}
	for i, text := range names {
		v.Links = append(v.Links, ref{text, fmt.Sprintf("#p%d", i+1)})
	}
	return v
}

// notes explains the counts and the words that this page has.
func notes(r plan.Record, plans, options bool) []string {
	var copies, packages []string
	var planned, forced, major bool
	names, _ := partNames(r)
	for i, p := range r.Projects {
		if p.Affected.Of == plan.OfAffectedCopies {
			copies = append(copies, names[i])
		} else {
			packages = append(packages, names[i])
		}
		planned = planned || p.NoPlan == nil
		forced = forced || slices.ContainsFunc(p.Steps, func(s plan.Step) bool { return s.Forced == plan.ForcedYes })
		major = major || slices.ContainsFunc(p.Steps, func(s plan.Step) bool { return s.Line == plan.LineLeaves })
	}
	var out []string
	unit := func(parts []string, text string) {
		switch {
		case len(parts) == 0:
		case len(parts) == len(r.Projects):
			out = append(out, fmt.Sprintf(countsAre, text))
		default:
			out = append(out, fmt.Sprintf(countsOf, listed(parts), text))
		}
	}
	unit(copies, countsCopies)
	unit(packages, countsPackages)
	if planned {
		out = append(out, countsAssume)
		if slices.ContainsFunc(r.Projects, plan.Project.CanBeRefused) {
			out = append(out, setAssumed)
		}
	}
	switch {
	case plans && options:
		out = append(out, shareWithBoth)
	case options:
		out = append(out, shareWithOption)
	case plans:
		out = append(out, shareWithPlan)
	}
	if forced {
		out = append(out, whatForcedMeans)
	}
	if major {
		out = append(out, whatMajorMeans)
	}
	return out
}

func aboutRun(r plan.Record) []string {
	about := []string{fmt.Sprintf(revisionOf, orNotKnown(r.Identity.Revision))}
	if r.Run == nil {
		return append(about, runNotSaved)
	}
	assessed := assessedNotKnown
	if r.Run.AssessedAt != nil {
		assessed = fmt.Sprintf(assessedAt, moment(*r.Run.AssessedAt))
	}
	return append(about, assessed, fmt.Sprintf(scopeOf, r.Run.Scope))
}

// RunText says when an audit run was made and what state its checkout had, for another page that names the run. It
// refuses a state that has no words.
func RunText(r plan.AuditRun) (made, state string, err error) {
	w := &words{}
	made, state = fmt.Sprintf(runMade, moment(r.GeneratedAt)), w.checkout(r.Worktree)
	return made, state, w.err
}

func (w *words) checkout(state string) string { return say(w, setCheckout, checkoutWords, state) }

func (p *project) noPlan() *noPlanView {
	nothing := p.Affected.Value != nil && *p.Affected.Value == 0
	v := &noPlanView{Empty: (nothing || !p.audited()) && (p.Beside == nil || len(p.Beside.Pins)+len(p.Beside.PinsOpen)+len(p.Beside.PinNeeds) == 0)}
	reason := line{Text: say(p.words, setNoPlan, noPlanWords, p.NoPlan.Reason)}
	if p.NoPlan.Reason == plan.NoPlanNotPlaced {
		reason.Text = sentences(reason.Text, say(p.words, setCheck, checkWords, p.NoPlan.About))
	}
	reason.Look = p.NoPlan.Look
	if p.Beside != nil {
		v.Pins, v.Open, v.Needs = p.Beside.Pins, p.openPins(), p.needsOfPins()
	}
	if len(v.Needs) > 0 {
		v.Order = needsNoOrder
		if p.NoPlan.Reason == plan.NoPlanPinsWithoutOrder {
			reason.Text = pinsNoOrder // The longer reason says that this is not known.
		}
	}
	v.Reason = []line{reason}
	p.withoutSet(v)
	n := len(v.Tried) + len(v.Pins)
	named := n + len(v.Open)
	if p.set() != nil { // Its search says that a fix exists, also where the evaluation did not confirm it.
		for _, o := range v.Open {
			if o.HasFix {
				n++
			}
		}
	}
	switch {
	case n == 0:
		v.Fixed = pinsNone
	// A pin is a package, so it can be set against a count of packages only, and the two tables together
	// cannot name more of them than there are.
	case p.Affected.Of == plan.OfPackages && p.comparable(named):
		v.Fixed = fmt.Sprintf(pinsOfAll, n, p.noun.count(*p.Affected.Value))
		if rest := *p.Affected.Value - named; rest == 1 {
			v.Some = words2{pinsLeft.of(rest, rest), pinsLeftDetail}
		} else if rest > 1 {
			v.Some = words2{pinsLeft.of(rest, rest), pinsLeftDetails}
		}
	default:
		v.Fixed = fmt.Sprintf(pinsCount, pinNoun.count(n))
		if len(v.Open) == 0 { // The second table names every other affected package.
			v.Some = words2{pinsNotAll, pinsAreSome}
		}
	}
	return v
}

// openPins says of each package without a complete fix what is known about it.
func (p *project) openPins() []openPin {
	var out []openPin
	for _, o := range p.Beside.PinsOpen {
		row := openPin{Package: o.Package, Today: o.Today}
		release := ""
		if o.Release != nil { // the reasons that name it always have it
			release = code(o.Package + " " + *o.Release)
		}
		switch o.Reason.Code {
		case plan.PinFixTooYoung:
			row.Known.Text = pinTooYoung
		case plan.PinNoFixFound:
			row.Known.Text = pinNoFix
		case plan.PinFixIncomplete:
			row.Known.Text = fmt.Sprintf(pinIncomplete, release)
			for _, a := range o.Advisories {
				row.Known.Links = append(row.Known.Links, linked(code(a.ID), a.URL))
			}
		default: // The check of the record knows no fifth reason.
			row.HasFix, row.Known.Text = true, fmt.Sprintf(pinNotConfirmed, release)
		}
		out = append(out, row)
	}
	return out
}

// needsOfPins says what must move together: first the pins that do not fit a release, then the releases
// that fit all the others, then those of which it is not known, together for each reason. A release with a
// known move stands there too when its answer is not whole.
func (p *project) needsOfPins() []line {
	var moves, open []line
	free := line{Text: needsNone, Names: names{Of: releaseNoun}}
	for _, n := range p.Beside.PinNeeds {
		release := code(n.Package + " " + n.Release)
		for _, m := range n.Moves {
			wants := code(m.Package + " " + m.Range)
			text := ""
			switch {
			case m.Today == nil:
				text = fmt.Sprintf(needsNoVersion, release, wants)
			case m.Open != nil:
				text = fmt.Sprintf(needsUndecided, release, wants, cmp.Or(m.Open.Text, m.Open.Code))
			default:
				text = fmt.Sprintf(needsMove, release, wants, code(*m.Today))
			}
			moves = append(moves, line{Text: text})
		}
		for _, why := range n.Open {
			text := fmt.Sprintf(needsNotKnown, cmp.Or(why.Text, why.Code))
			i := slices.IndexFunc(open, func(l line) bool { return l.Text == text })
			if i < 0 {
				i, open = len(open), append(open, line{Text: text, Names: names{Of: releaseNoun}})
			}
			open[i].Names.Items = append(open[i].Names.Items, release)
		}
		if len(n.Moves)+len(n.Open) == 0 {
			free.Names.Items = append(free.Names.Items, release)
		}
	}
	if len(free.Names.Items) > 0 {
		moves = append(moves, free)
	}
	return append(moves, open...)
}

// audited says of a project without a plan whether anybody looked for affected packages. Without that a saved count
// of 0 is no zero.
func (p *project) audited() bool {
	return p.NoPlan.Reason != plan.NoPlanProjectNotAudited
}

// besideMissing is what the page prints where a value beside the plan would stand, and nil when the
// record has them.
func (p *project) besideMissing() *line {
	if p.Beside != nil {
		return nil
	}
	i := slices.IndexFunc(p.Open, func(o plan.Open) bool { return o.Reason == plan.ReasonBesideNotBalanced })
	if i < 0 {
		return &line{Text: notInRecord}
	}
	open := p.open(p.Open[i])
	return &open
}

// open prints an open value: why it is not known, and where to look.
func (p *project) open(o plan.Open) line {
	return line{Text: p.reason(o.Reason), Look: o.Look}
}

func (p *project) reason(word string) string { return say(p.words, setReason, openWords, word) }

// counted gives a count with its unit, or why there is none.
func (p *project) counted(c plan.Count) string {
	if c.Value == nil {
		return notWorkedOut
	}
	return p.noun.count(*c.Value)
}

func (p *project) severityAt(place string) *plan.SeverityRow {
	if p.Beside == nil {
		return nil
	}
	i := slices.IndexFunc(p.Beside.Severity, func(r plan.SeverityRow) bool { return r.At == place })
	if i < 0 {
		return nil
	}
	return &p.Beside.Severity[i]
}

func (p *project) end(place string) *plan.End {
	i := slices.IndexFunc(p.Ends, func(e plan.End) bool { return e.Place == place })
	if i < 0 {
		return nil
	}
	return &p.Ends[i]
}

// part gives the counts of a place that has a step. Such a place always has them.
func (p *project) part(place string) plan.Part {
	return p.Parts[slices.IndexFunc(p.Parts, func(part plan.Part) bool { return part.Place == place })]
}

// stopName names a place at which the owner can stop: an option, a phase or the plan.
func (p *project) stopName(place string) string {
	switch {
	case p.Shape == plan.ShapeFork:
		return map[string]string{plan.PlaceOptionA: optionA, plan.PlaceOptionB: optionB}[place]
	case p.phases() && place == plan.PlaceOptionB:
		return phaseTwo
	case p.phases():
		return phaseOne
	case place == plan.PlaceOptionA:
		return firstRequest
	}
	return thePlan
}

func (p *project) severity(word string) string { return say(p.words, setSeverity, severityWords, word) }

// severities lists the numbers of a row that are not 0, the worst first.
func (p *project) severities(r plan.SeverityRow) string {
	var out []string
	for _, word := range plan.Severities {
		switch n := *r.Of(word); {
		case n == 0:
		case word == plan.SeverityUnknown:
			out = append(out, fmt.Sprintf(ofUnknown, n))
		default:
			out = append(out, fmt.Sprintf(ofSeverity, n, lowerFirst(p.severity(word))))
		}
	}
	return listed(out)
}

func orNotKnown(text *string) string {
	if text == nil || *text == "" {
		return notKnownInText
	}
	return code(*text)
}

// moment prints a saved time to the minute. A text in another form is printed as it is.
func moment(saved string) string {
	at, err := time.Parse(time.RFC3339, saved)
	if err != nil {
		return saved
	}
	return at.UTC().Format("2006-01-02 15:04 UTC")
}

// linked gives a text its address when that is a plain https address, and else only the text.
func linked(text string, address *string) ref {
	if address == nil {
		return ref{Text: text}
	}
	at, err := url.Parse(*address)
	if err != nil || at.Scheme != "https" || at.Hostname() == "" || at.User != nil {
		return ref{Text: text}
	}
	return ref{Text: text, URL: at.String()}
}

func (w *words) source(r plan.Record, work *plan.Work) sourceView {
	build := cmp.Or(code(r.Identity.Build.AuditVersion), notKnownInText)
	if r.Identity.Build.VCSRevision != "" {
		build = fmt.Sprintf(buildRevision, build, code(r.Identity.Build.VCSRevision))
	}
	if modified := r.Identity.Build.VCSModified; modified != nil && *modified {
		build = fmt.Sprintf(buildModified, build)
	}
	evaluator := notKnownInText
	if r.Identity.Evaluator != nil {
		evaluator = code(fmt.Sprint(*r.Identity.Evaluator))
	}
	v := sourceView{Settings: []sourceRow{
		{sourceMade, []line{{Text: sourceMadeText}}},
		{sourceRecord, []line{{Text: fmt.Sprintf(sourceRecordText, code(recordFile), build)}}},
		{sourceRules, []line{{Text: fmt.Sprintf(sourceRulesText, evaluator)}}},
	}}
	if run := r.Identity.AuditRun; run != nil {
		v.Settings = append(v.Settings, sourceRow{sourceData, []line{{Text: code(run.DataSHA256)}}})
	}
	if work != nil {
		v.Settings[0].Lines[0].Text = sourceMadeAfter
		v.Settings = slices.Insert(v.Settings, 2, sourceRow{sourceRequests, []line{{Text: fmt.Sprintf(sourceRequestsRead, moment(work.ReadAt))}}})
	}
	if r.Run == nil {
		v.Settings = append(v.Settings, sourceRow{sourceNoRun, []line{{Text: notInRecord}}})
		return v
	}
	run := sourceRunOpen
	if r.Run.AuditVersion != "" {
		run = fmt.Sprintf(sourceRunText, code(r.Run.AuditVersion))
	}
	v.Settings = append(v.Settings, sourceRow{sourceRun, []line{{Text: run}}})
	sources := sourceRow{What: sourceLists}
	for _, s := range r.Run.Sources {
		sources.Lines = append(sources.Lines, line{Text: fmt.Sprintf(sourceList, s.Name, cmp.Or(inRow(s.Statuses), sourceListsOpen))})
	}
	if len(sources.Lines) == 0 {
		sources.Lines = []line{{Text: sourceNone}}
	}
	limits := sourceRow{What: sourceLimits}
	for _, limit := range r.Run.Limits {
		limits.Lines = append(limits.Lines, line{Text: limit})
	}
	if len(limits.Lines) == 0 {
		limits.Lines = []line{{Text: sourceNone}}
	}
	v.Settings = append(v.Settings, sources, limits)
	return v
}

// recordFile is the file that the page is drawn from.
const recordFile = "remediation-plan.json"

func (p *project) checks() *checksView {
	if missing := p.besideMissing(); missing != nil {
		return &checksView{Missing: missing}
	}
	return &checksView{Done: p.Beside.Checks.Done, NotDone: p.Beside.Checks.NotDone}
}
