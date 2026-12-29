package planpage

import (
	"cmp"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// pageView is everything that the template prints. Every sentence, number and order is decided here
// and not in the template.
type pageView struct {
	Title    string
	About    []string // the line below the title
	Nav      []navItem
	Agent    string
	Several  bool // more than one project, so a table lists them
	Projects []projectView
	Source   sourceView
}

// ref is a link inside the page, or to an outside address. Without an address it is text.
type ref struct{ Text, URL string }

// navItem leads to a section, or to a project when it has the folder of one.
type navItem struct {
	ref
	Dir, Ecosystem string
}

// line is one statement: a text, the names that belong to it, its links, and where to look for what
// is not known. The template folds long lists of names.
type line struct {
	Text  string
	Names names
	Links []ref
	Look  string
}

type tag struct{ Text, Class string }

type projectView struct {
	ID, Dir, Ecosystem string
	In                 string // the project, for the names of the regions, when there are several
	Unit               string // what every number of the part counts
	Form               string // which form the plan has
	Affected, Cleared  string // for the table of projects
	InTable            string
	NoPlan             *noPlanView
	Decide             decideView
	Picture            *pictureView
	Rows               []rowView
	Warnings           []warning
	Stays              *staysView
	Checked            *checksView
	References         referencesView
}

// noPlanView is a project without an ordered plan. Empty says that nothing is counted as affected, or
// that nobody counted, so its reason is all that there is to say.
type noPlanView struct {
	Empty  bool
	Reason []line
	Today  string
	Some   line // that the table of pins is not the whole list
	Pins   []plan.Pin
}

type decideView struct {
	Letters   string // what Option A and Option B are, when they are no two stacks
	Sentence  string
	Columns   []column
	Question  *questionView
	JudgedOn  []line
	Recommend recommendView
	Word      []matter
	Major     []matter
}

// column is one place to stop, or one option.
type column struct {
	Class, Title         string
	Number, Rest         string // empty when the count of this part was not worked out
	NotWorkedOut         []line
	Derived              string
	Steps, Leaves, Costs []line
	Risks                []line
}

// questionView is what the two options of a fork decide differently.
type questionView struct {
	Values []valueView
	Own    []line
}

type valueView struct {
	Value, File          string
	Today                string
	OptionA, OptionB     string
	ForcedNotDeclaration bool
}

type recommendView struct {
	Sentence string
	Numbers  []string
	Rule     string
}

// matter is one thing that asks for the owner's word, or one part of a major upgrade.
type matter struct {
	Title     string
	Lines     []line
	Sentences []string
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
// pull requests as groups.
type project struct {
	*words
	plan.Project
	in      string
	noun    noun
	steps   map[stepKey]plan.Step
	groups  []*group
	raising map[string]int // how many projects have a planned raise of a runtime, by its name
}

type stepKey struct{ place, id string }

// view makes the page of a record that passed its check.
func view(r plan.Record) (pageView, error) {
	w := &words{}
	v := pageView{Title: r.Identity.Target, About: aboutRun(r), Agent: agentIsBehind, Several: len(r.Projects) > 1, Source: w.source(r)}
	raising := map[string]int{}
	for _, p := range r.Projects {
		for _, rt := range p.Runtimes {
			if _, counted := raising[rt.Name]; !counted {
				raising[rt.Name] = len(slices.DeleteFunc(slices.Clone(r.Projects), func(o plan.Project) bool { return !raises(o, rt.Name) }))
			}
		}
	}
	for i, p := range r.Projects {
		in := project{words: w, Project: p, noun: say(w, "unit of a count", countWords, p.Affected.Of), steps: map[stepKey]plan.Step{}, raising: raising}
		if v.Several {
			in.in = fmt.Sprintf(", project %s (%s)", p.Dir, p.Ecosystem)
		}
		for _, s := range p.Steps {
			in.steps[stepKey{s.Place, s.ID}] = s
		}
		in.groups = in.group()
		v.Projects = append(v.Projects, in.view(fmt.Sprintf("p%d", i+1)))
	}
	v.Nav = navigation(v)
	return v, w.err
}

func (p *project) view(id string) projectView {
	v := projectView{ID: id, Dir: p.Dir, Ecosystem: p.Ecosystem, In: p.in, Unit: p.noun.many, Form: say(p.words, "shape", formWords, p.Shape),
		Affected: p.counted(p.Affected), Checked: p.checks(), References: p.references(), Warnings: p.warnings()}
	if p.NoPlan != nil {
		v.InTable, v.Cleared = "no plan: see below", "no plan"
		v.NoPlan = p.noPlan()
		if !p.audited() {
			v.Affected = "not known: Audit did not audit this project"
		}
		return v
	}
	v.InTable = v.Form
	var cleared []string
	for _, end := range p.Ends {
		text := p.counted(end.Cleared) + p.withForced(p.columnSteps(end.Place))
		if len(p.Ends) > 1 {
			text = p.stopName(end.Place) + ": " + text
		}
		cleared = append(cleared, text)
	}
	v.Cleared = strings.Join(cleared, "; ")
	v.Decide, v.Picture, v.Rows, v.Stays = p.decide(), p.picture(), p.rows(), p.stays()
	return v
}

// navigation leads to the sections, or to the projects when there are several.
func navigation(v pageView) []navItem {
	var out []navItem
	add := func(text, target string) { out = append(out, navItem{ref: ref{text, target}}) }
	for _, p := range v.Projects {
		switch {
		case v.Several || p.NoPlan != nil && p.NoPlan.Empty:
			out = append(out, navItem{ref{"Project", "#" + p.ID}, p.Dir, p.Ecosystem})
			continue
		}
		add("1 What you must decide", "#"+p.ID+"-decide")
		if p.Picture != nil {
			add("2 The picture of the plan", "#"+p.ID+"-picture")
			add("3 Each pull request", "#"+p.ID+"-requests")
		}
		if len(p.Warnings) > 0 {
			add("4 Warnings that need your eye", "#"+p.ID+"-warnings")
		}
		if p.Stays != nil {
			add("5 What stays open", "#"+p.ID+"-open")
		}
	}
	add("6 Where it came from", "#source")
	add("7 References", "#references")
	return out
}

func aboutRun(r plan.Record) []string {
	about := []string{"Revision " + orNotKnown(r.Identity.Revision)}
	if r.Run == nil {
		return append(about, "Evidence assessed, scope: not in this record")
	}
	assessed := "evidence assessed: not known"
	if r.Run.AssessedAt != nil {
		assessed = "evidence assessed " + moment(*r.Run.AssessedAt)
	}
	return append(about, assessed, "scope "+r.Run.Scope)
}

func (p *project) noPlan() *noPlanView {
	nothing := p.Affected.Value != nil && *p.Affected.Value == 0
	v := &noPlanView{Empty: (nothing || !p.audited()) && (p.Beside == nil || len(p.Beside.Pins) == 0)}
	reason := line{Text: say(p.words, "reason for no plan", noPlanWords, p.NoPlan.Reason)}
	if p.NoPlan.Reason == plan.NoPlanNotPlaced {
		reason.Text += " " + say(p.words, "failed check", checkWords, p.NoPlan.About)
	}
	reason.Look = p.NoPlan.Look
	v.Reason = []line{reason}
	switch {
	case v.Empty:
	case p.Affected.Value == nil:
		v.Today = "Not known: " + affectedOpen + "."
	default:
		v.Today = p.counted(p.Affected) + " today"
		if row := p.severityAt(plan.AtToday); row != nil {
			v.Today += ": " + severities(*row)
		}
		v.Today += "."
	}
	if p.Beside != nil && len(p.Beside.Pins) > 0 {
		v.Pins = p.Beside.Pins
		if p.Affected.Value != nil {
			v.Today += " This counts every " + p.noun.one + " that Audit found, listed below or not."
		}
		v.Some = line{Text: pinsAreSome, Look: "findings.json"}
	}
	return v
}

// audited says whether anybody looked for affected packages. Without that a saved count of 0 is no zero.
func (p *project) audited() bool {
	return p.NoPlan == nil || p.NoPlan.Reason != plan.NoPlanProjectNotAudited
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
	return line{Text: say(p.words, "reason", openWords, o.Reason), Look: o.Look}
}

// counted gives a count with its unit, or why there is none.
func (p *project) counted(c plan.Count) string {
	if c.Value == nil {
		return "not worked out"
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

// twoStops says whether one stack has two places to stop.
func (p *project) twoStops() bool {
	switch p.Shape {
	case plan.ShapeMigrationOnTop:
		return true
	case plan.ShapeMigrationAlone:
		return p.end(plan.PlaceOptionA) != nil
	}
	return false
}

// stopName names a place at which the owner can stop.
func (p *project) stopName(place string) string {
	switch {
	case p.Shape == plan.ShapeFork && place == plan.PlaceOptionA:
		return "Option A"
	case p.Shape == plan.ShapeFork && place == plan.PlaceOptionB:
		return "Option B"
	case p.twoStops() && place == plan.PlaceOptionB:
		return "the second place to stop"
	case p.twoStops():
		return "the first place to stop"
	}
	return "everything"
}

// severities lists the numbers of a row that are not 0, the worst first.
func severities(r plan.SeverityRow) string {
	var out []string
	for _, word := range plan.Severities {
		switch n := *r.Of(word); {
		case n == 0:
		case word == plan.SeverityUnknown:
			out = append(out, fmt.Sprintf("%d of unknown severity", n))
		default:
			out = append(out, fmt.Sprintf("%d %s", n, word))
		}
	}
	return listed(out)
}

// listed joins texts as a person does: a, b and c.
func listed(items []string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	last := len(items) - 1
	return strings.Join(items[:last], ", ") + " and " + items[last]
}

func orNotKnown(text *string) string {
	if text == nil || *text == "" {
		return "not known"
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

func (w *words) source(r plan.Record) sourceView {
	build := cmp.Or(code(r.Identity.Build.AuditVersion), "not known")
	if r.Identity.Build.VCSRevision != "" {
		build += ", revision " + code(r.Identity.Build.VCSRevision)
	}
	if modified := r.Identity.Build.VCSModified; modified != nil && *modified {
		build += ", with changes that are not in that revision"
	}
	evaluator := "not known"
	if r.Identity.Evaluator != nil {
		evaluator = code(fmt.Sprint(*r.Identity.Evaluator))
	}
	v := sourceView{Settings: []sourceRow{
		{"Stage of this page", []line{{Text: "Stage 1: from Audit's data alone."}}},
		{"The plan's record", []line{{Text: code("remediation-plan.json") + ", written by Audit " + build + "."}}},
		{"The plan's evaluator", []line{{Text: "Version " + evaluator + "."}}},
	}}
	if r.Run == nil {
		v.Settings = append(v.Settings, sourceRow{"The run: Audit's version, advisory sources, limits", []line{{Text: notInRecord}}})
		return v
	}
	v.Settings = append(v.Settings, sourceRow{"The run", []line{{Text: "Made by Audit " + cmp.Or(code(r.Run.AuditVersion), "of a version that is not known") + "."}}})
	sources := sourceRow{What: "Advisory sources, with the states that Audit saved"}
	for _, s := range r.Run.Sources {
		sources.Lines = append(sources.Lines, line{Text: s.Name + ": " + cmp.Or(strings.Join(s.Statuses, ", "), "no state is saved")})
	}
	if len(sources.Lines) == 0 {
		sources.Lines = []line{{Text: "None is saved."}}
	}
	limits := sourceRow{What: "Limits of the run"}
	for _, limit := range r.Run.Limits {
		limits.Lines = append(limits.Lines, line{Text: limit})
	}
	if len(limits.Lines) == 0 {
		limits.Lines = []line{{Text: "None is saved."}}
	}
	v.Settings = append(v.Settings, sources, limits)
	return v
}

func (p *project) checks() *checksView {
	if missing := p.besideMissing(); missing != nil {
		return &checksView{Missing: missing}
	}
	return &checksView{Done: p.Beside.Checks.Done, NotDone: p.Beside.Checks.NotDone}
}
