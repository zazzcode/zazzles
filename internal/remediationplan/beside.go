package remediationplan

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
)

// AtToday is the row of Severity before any pull request. Every other row stands at the place of an end.
const AtToday = "today"

// The severities, the worst first.
const (
	SeverityCritical = "critical"
	SeverityHigh     = "high"
	SeverityModerate = "moderate"
	SeverityLow      = "low"
	SeverityUnknown  = "unknown"
)

// Severities are the words for a severity, the worst first.
var Severities = []string{SeverityCritical, SeverityHigh, SeverityModerate, SeverityLow, SeverityUnknown}

// What would go on with an entry that stays open.
const (
	WayUpgrade  = "upgrade"
	WayRefresh  = "refresh"
	WayOverride = "override"
	WayReplace  = "replace"
	WayBlocked  = "blocked"
	WayNone     = "none"
)

// Whether the list of known-exploited advisories was read, and what becomes of an entry at an end.
const (
	ListRead          = "read"
	ListNotRead       = "not_read"
	ExploitedCleared  = "cleared"
	ExploitedOpen     = "open"
	ExploitedNotKnown = "not_known"
)

// Whether the planner reached a limit.
const (
	LimitsComplete = "complete"
	LimitsPartial  = "partial"
)

// Whether the plan was judged on the runtime that the project states today.
const (
	IsTodayYes      = "yes"
	IsTodayNo       = "no"
	IsTodayNotKnown = "not_known"
)

// Whether a minimum age of a release was applied.
const (
	AgeApplied    = "applied"
	AgeNotApplied = "not_applied"
	AgeNotKnown   = "not_known"
)

// Why a pinned package has no release that fixes all of it. The first that fits is taken.
const (
	PinFixTooYoung     = "fix_too_young"
	PinNoFixFound      = "no_fix_found"
	PinFixIncomplete   = "fix_incomplete"
	PinFixNotConfirmed = "fix_not_confirmed"
)

var (
	scopes          = []string{"all", "prod", "dev"}
	ways            = []string{WayUpgrade, WayRefresh, WayOverride, WayReplace, WayBlocked, WayNone}
	listStates      = []string{ListRead, ListNotRead}
	exploitedStates = []string{ExploitedCleared, ExploitedOpen, ExploitedNotKnown}
	limitStates     = []string{LimitsComplete, LimitsPartial}
	todayStates     = []string{IsTodayYes, IsTodayNo, IsTodayNotKnown}
	ageStates       = []string{AgeApplied, AgeNotApplied, AgeNotKnown}
	pinReasons      = []string{PinFixTooYoung, PinNoFixFound, PinFixIncomplete, PinFixNotConfirmed}

	// endForm is the form of the end of support: a day or a month.
	endForm = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}(-[0-9]{2})?$`)
)

// Run is what a reader of the plan is told about the run that it was made from. In Run and in
// Beside every key is always written, and null says that the saved data does not have the value. A key
// with omitempty is left out instead when there is nothing to say, as in a record from before it, and is
// never written as null or as an empty list.
type Run struct {
	AssessedAt   *string          `json:"assessed_at"`
	AuditVersion string           `json:"audit_version"`
	Scope        string           `json:"scope"`
	Sources      []AdvisorySource `json:"sources"`
	Limits       []string         `json:"limits"`
}

// AdvisorySource is a source of advisories with the states that were saved for it.
type AdvisorySource struct {
	Name     string   `json:"name"`
	Statuses []string `json:"statuses"`
}

// Beside is what a reader is shown beside the plan of a project. No rule of Build reads it. Its
// texts are the planner's own words.
type Beside struct {
	Severity   []SeverityRow   `json:"severity"`
	StaysOpen  []StaysOpen     `json:"stays_open"`
	Exploited  Exploited       `json:"exploited"`
	Limits     *PlannerLimits  `json:"limits"`
	JudgedOn   *JudgedOn       `json:"judged_on"`
	Support    []Support       `json:"support"`
	ReleaseAge ReleaseAge      `json:"release_age"`
	Targets    []TargetRelease `json:"targets"`
	Fit        []Note          `json:"fit"`
	Pins       []Pin           `json:"pins"`
	PinsOpen   []PinOpen       `json:"pins_open,omitempty"`
	PinNeeds   []PinNeeds      `json:"pin_needs,omitempty"`
	AskedBy    []AskedBy       `json:"asked_by,omitempty"`
	Checks     Checks          `json:"checks"`
}

// SeverityRow counts what is open at a place, each once by its worst severity today, in the unit of
// the project's Affected.
type SeverityRow struct {
	At       string `json:"at"`
	Critical int    `json:"critical"`
	High     int    `json:"high"`
	Moderate int    `json:"moderate"`
	Low      int    `json:"low"`
	Unknown  int    `json:"unknown"`
}

// Of points to the number of a severity, or to nothing for a word that is none.
func (r *SeverityRow) Of(severity string) *int {
	switch severity {
	case SeverityCritical:
		return &r.Critical
	case SeverityHigh:
		return &r.High
	case SeverityModerate:
		return &r.Moderate
	case SeverityLow:
		return &r.Low
	case SeverityUnknown:
		return &r.Unknown
	}
	return nil
}

// Total adds the numbers of a row.
func (r SeverityRow) Total() int { return r.Critical + r.High + r.Moderate + r.Low + r.Unknown }

// StaysOpen is what stays open for one reason, with what would go on. OpenAt has the places of the
// ends at which it is open. The two numbers say how much the saved lists left out. NoFix says that no
// release clears any of the packages, where Reason says something else.
type StaysOpen struct {
	Source         string         `json:"source"`
	Packages       []PackageCount `json:"packages"`
	PackagesMore   int            `json:"packages_more"`
	Count          int            `json:"count"`
	Severity       string         `json:"severity"`
	Advisories     []Advisory     `json:"advisories"`
	AdvisoriesMore int            `json:"advisories_more"`
	Reason         Note           `json:"reason"`
	NoFix          *Note          `json:"no_fix,omitempty"`
	Way            Way            `json:"way"`
	OpenAt         []string       `json:"open_at"`
}

// PackageCount is an installed version of a package, and how often it is counted.
type PackageCount struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Count   int    `json:"count"`
}

// Advisory is an advisory with the address that was saved for it.
type Advisory struct {
	ID  string  `json:"id"`
	URL *string `json:"url"`
}

// Note is a code of the planner with its text.
type Note struct {
	Code string `json:"code"`
	Text string `json:"text"`
}

// Way is what would go on with an entry that stays open.
type Way struct {
	Action  string  `json:"action"`
	Package *string `json:"package"`
	Target  *string `json:"target"`
	Text    string  `json:"text"`
}

// Exploited has the advisories of the project that are known to be exploited.
type Exploited struct {
	List    string           `json:"list"`
	Entries []ExploitedEntry `json:"entries"`
}

// ExploitedEntry is one such advisory on one installed version, with its state at each end.
type ExploitedEntry struct {
	ID      string    `json:"id"`
	URL     *string   `json:"url"`
	Package string    `json:"package"`
	Version string    `json:"version"`
	At      []StateAt `json:"at"`
}

// StateAt is what becomes of an entry at the place of an end.
type StateAt struct {
	Place string `json:"place"`
	State string `json:"state"`
}

// PlannerLimits says whether the planner reached a limit, and which.
type PlannerLimits struct {
	State   string `json:"state"`
	Reasons []Note `json:"reasons"`
}

// JudgedOn is the runtime on which the plan was worked out.
type JudgedOn struct {
	Name    string  `json:"name"`
	Line    *string `json:"line"`
	IsToday string  `json:"is_today"`
}

// Support is until when the lines of a runtime are supported. Runtime is the ID of its planned
// change, and nil when none is planned.
type Support struct {
	Runtime      *string      `json:"runtime"`
	Name         string       `json:"name"`
	Today        *SupportLine `json:"today"`
	Suggested    *SupportLine `json:"suggested"`
	Fallback     *SupportLine `json:"fallback"`
	DeclaredIn   []string     `json:"declared_in"`
	ScheduleURL  *string      `json:"schedule_url"`
	ScheduleRead *string      `json:"schedule_read"`
}

// SupportLine is a line of a runtime. End is a day or a month.
type SupportLine struct {
	Line   string  `json:"line"`
	Status string  `json:"status"`
	End    *string `json:"end"`
}

// ReleaseAge is the minimum age of a release, and the releases that were passed over as too young.
// NewUnchecked says that nobody checked the age of packages that an upgrade newly brings in.
type ReleaseAge struct {
	State        string           `json:"state"`
	Minutes      *int             `json:"minutes"`
	Source       *string          `json:"source"`
	PassedOver   []PackageRelease `json:"passed_over"`
	NewUnchecked bool             `json:"new_unchecked"`
}

// PackageRelease is a release of a package.
type PackageRelease struct {
	Package string `json:"package"`
	Version string `json:"version"`
}

// TargetRelease is a release that a step writes. Place and Step name the step.
type TargetRelease struct {
	Place     string  `json:"place"`
	Step      string  `json:"step"`
	Package   string  `json:"package"`
	Version   string  `json:"version"`
	Published *string `json:"published"`
	URL       *string `json:"url"`
}

// Pin is a pinned package and a release with a fix, for a project without an order of steps.
type Pin struct {
	Package string `json:"package"`
	Today   string `json:"today"`
	Fixed   string `json:"fixed"`
}

// PinOpen is an affected pinned package without a release that is known to fix all of it, for a project
// without an order of steps. Release is the best one that is named, and Advisories are those that it
// is not known to fix, or all of them without a release.
type PinOpen struct {
	Package    string     `json:"package"`
	Today      string     `json:"today"`
	Release    *string    `json:"release"`
	Advisories []Advisory `json:"advisories"`
	Reason     Note       `json:"reason"`
}

// PinNeeds is what a release for a pinned package needs of the other pins. Open says why the answer is
// not complete.
type PinNeeds struct {
	Package string    `json:"package"`
	Today   string    `json:"today"`
	Release string    `json:"release"`
	Moves   []PinMove `json:"moves"`
	Open    []Note    `json:"open"`
}

// PinMove is another pin that does not fit what the release asks for. Today is nil for a line without an
// exact version. Open says why nobody could decide whether the pin must move.
type PinMove struct {
	Package string  `json:"package"`
	Today   *string `json:"today"`
	Range   string  `json:"range"`
	Open    *Note   `json:"open,omitempty"`
}

// AskedBy is a library that asks for a package in a range that keeps out the version which a step forces.
// Place and Step name the step.
type AskedBy struct {
	Place   string `json:"place"`
	Step    string `json:"step"`
	Library string `json:"library"`
	Range   string `json:"range"`
}

// Checks are what the planner checked and what it did not.
type Checks struct {
	Done    []string `json:"done"`
	NotDone []string `json:"not_done"`
}

// UnmarshalJSON reads a saved run and refuses one that lacks a value.
func (r *Run) UnmarshalJSON(data []byte) error {
	type plain Run
	if err := readWhole(data, (*plain)(r)); err != nil {
		return fmt.Errorf("run: %w", err)
	}
	if problem := r.problem(); problem != "" {
		return fmt.Errorf("run: %s", problem)
	}
	return nil
}

// UnmarshalJSON reads what was saved beside a plan and refuses one that lacks a value.
func (b *Beside) UnmarshalJSON(data []byte) error {
	type plain Beside
	if err := readWhole(data, (*plain)(b)); err != nil {
		return fmt.Errorf("beside: %w", err)
	}
	if problem := b.problem(); problem != "" {
		return fmt.Errorf("beside: %s", problem)
	}
	return nil
}

// refuseNull refuses a saved record in which one of the two objects is written as null. Each is left out
// when it is not there, and Go reads both forms as the same nothing.
func refuseNull(data []byte) error {
	var saved struct {
		Run      json.RawMessage `json:"run"`
		Projects []struct {
			Beside json.RawMessage `json:"beside"`
		} `json:"projects"`
	}
	if err := json.Unmarshal(data, &saved); err != nil {
		return err
	}
	if string(saved.Run) == "null" {
		return errors.New("run has no value")
	}
	for i, p := range saved.Projects {
		if string(p.Beside) == "null" {
			return fmt.Errorf("projects/%d/beside has no value", i)
		}
	}
	return nil
}

// WithBeside gives the project what is shown beside its plan. When that does not fit the plan, the
// project keeps its plan, has nothing beside it, and says which sum or value failed.
func (p Project) WithBeside(b Beside) Project {
	problem := b.problem()
	if problem == "" {
		problem = p.balance(b)
	}
	if problem != "" {
		p.Beside = nil
		p.Open = append(list(p.Open), Open{About: "beside", Reason: ReasonBesideNotBalanced, Look: "project " + p.Dir + ", " + problem})
		return p
	}
	p.Beside = &b
	return p
}

func (r Run) problem() string {
	if at := missingList(r); at != "" {
		return at + " is no list"
	}
	return outside(word{"scope", r.Scope, scopes})
}

// number is a count that has a least value.
type number struct {
	what         string
	value, least int
}

// problem checks the form of the values, without the plan that they stand beside. It refuses what the
// published schema refuses.
func (b Beside) problem() string {
	if at := missingList(b); at != "" {
		return at + " is no list"
	}
	for _, n := range b.numbers() {
		if n.value < n.least {
			return fmt.Sprintf("%s is %d, below %d", n.what, n.value, n.least)
		}
	}
	for _, s := range b.Support {
		for _, line := range s.lines() {
			if line.End != nil && !endForm.MatchString(*line.End) {
				return fmt.Sprintf("the end of %s %s is %q", s.Name, line.Line, *line.End)
			}
		}
	}
	return outside(b.words()...)
}

// numbers are the counts of the values.
func (b Beside) numbers() []number {
	var out []number
	for _, r := range b.Severity {
		for _, severity := range Severities {
			out = append(out, number{"severity: " + severity + " at " + r.At, *r.Of(severity), 0})
		}
	}
	for _, e := range b.StaysOpen {
		of := func(field string, value, least int) number {
			return number{"stays_open: the " + field + " of " + e.Source, value, least}
		}
		out = append(out, of("count", e.Count, 1), of("packages_more", e.PackagesMore, 0), of("advisories_more", e.AdvisoriesMore, 0))
		for _, p := range e.Packages {
			out = append(out, of("count of "+p.Name+" "+p.Version, p.Count, 0))
		}
	}
	return out
}

// words are the values that stand in a closed set.
func (b Beside) words() []word {
	out := []word{{"exploited.list", b.Exploited.List, listStates}, {"release_age.state", b.ReleaseAge.State, ageStates}}
	for _, r := range b.Severity {
		out = append(out, word{"the place of a row of severity", r.At, append([]string{AtToday}, planPlaces...)})
	}
	for _, e := range b.StaysOpen {
		out = append(out, word{"the severity of " + e.Source, e.Severity, Severities}, word{"the way.action of " + e.Source, e.Way.Action, ways})
		for _, place := range e.OpenAt {
			out = append(out, word{"a place of " + e.Source, place, planPlaces})
		}
	}
	for _, e := range b.Exploited.Entries {
		for _, at := range e.At {
			out = append(out, word{"a place of " + e.ID, at.Place, planPlaces}, word{"the state of " + e.ID, at.State, exploitedStates})
		}
	}
	if b.Limits != nil {
		out = append(out, word{"limits.state", b.Limits.State, limitStates})
	}
	if b.JudgedOn != nil {
		out = append(out, word{"judged_on.is_today", b.JudgedOn.IsToday, todayStates})
	}
	for _, s := range b.Support {
		for _, line := range s.lines() {
			out = append(out, word{"the status of " + s.Name + " " + line.Line, line.Status, statuses})
		}
	}
	for _, t := range b.Targets {
		out = append(out, word{"the place of " + t.Package + " " + t.Version, t.Place, planPlaces})
	}
	return out
}

// lines are the lines that are known.
func (s Support) lines() []*SupportLine {
	return slices.DeleteFunc([]*SupportLine{s.Today, s.Suggested, s.Fallback}, func(l *SupportLine) bool { return l == nil })
}

// balance compares the values with the plan: the severities and what stays open have the counts of
// the plan, and what names a place, a step or a runtime names one of the project.
func (p Project) balance(b Beside) string {
	places := []string{}
	for _, e := range p.Ends {
		places = append(places, e.Place)
	}
	if problem := p.severityProblem(b.Severity, places); problem != "" {
		return problem
	}
	if problem := p.staysOpenProblem(b.StaysOpen); problem != "" {
		return problem
	}
	for _, e := range b.Exploited.Entries {
		var at []string
		for _, state := range e.At {
			at = append(at, state.Place)
		}
		if !slices.Equal(at, places) {
			return fmt.Sprintf("exploited: %s has a state at %q, and the plan ends at %q", e.ID, at, places)
		}
	}
	for _, t := range b.Targets {
		if !slices.ContainsFunc(p.Steps, func(s Step) bool { return s.Place == t.Place && s.ID == t.Step }) {
			return fmt.Sprintf("targets: the plan has no step %s at %s", t.Step, t.Place)
		}
	}
	for _, a := range b.AskedBy {
		if !slices.ContainsFunc(p.Steps, func(s Step) bool { return s.Place == a.Place && s.ID == a.Step && s.Forced == ForcedYes }) {
			return fmt.Sprintf("asked_by: the plan forces no version with step %s at %s", a.Step, a.Place)
		}
	}
	for _, s := range b.Support {
		if s.Runtime != nil && !slices.ContainsFunc(p.Runtimes, func(r Runtime) bool { return r.ID == *s.Runtime }) {
			return fmt.Sprintf("support: the project has no runtime %s", *s.Runtime)
		}
	}
	return p.pinsProblem(b)
}

// pinsProblem asks what holds for a project without an order: a package has a release that fixes all of it,
// or is open for one of the reasons, and not both.
func (p Project) pinsProblem(b Beside) string {
	if len(b.Pins)+len(b.PinsOpen)+len(b.PinNeeds) > 0 && p.NoPlan == nil {
		return "pins: the project has an order"
	}
	for i, o := range b.PinsOpen {
		if problem := outside(word{"pins_open: the reason of " + o.Package, o.Reason.Code, pinReasons}); problem != "" {
			return problem
		}
		if named := o.Release != nil; o.Reason.Code != PinFixTooYoung && named == (o.Reason.Code == PinNoFixFound) {
			return fmt.Sprintf("pins_open: the reason of %s is %q, and a release is named: %t", o.Package, o.Reason.Code, named)
		}
		if slices.ContainsFunc(b.Pins, func(pin Pin) bool { return pin.Package == o.Package && pin.Today == o.Today }) ||
			slices.ContainsFunc(b.PinsOpen[:i], func(other PinOpen) bool { return other.Package == o.Package && other.Today == o.Today }) {
			return fmt.Sprintf("pins_open: %s %s stands twice", o.Package, o.Today)
		}
	}
	return ""
}

// openAt is what an end leaves open, and false when one of its two counts is not known.
func (p Project) openAt(end End) (int, bool) {
	if p.Affected.Value == nil || end.Cleared.Value == nil {
		return 0, false
	}
	return *p.Affected.Value - *end.Cleared.Value, true
}

func (p Project) severityProblem(rows []SeverityRow, places []string) string {
	if p.Affected.Value == nil || *p.Affected.Value == 0 {
		if len(rows) > 0 {
			return "severity: it has rows, and no affected dependency is counted"
		}
		return ""
	}
	var at []string
	for _, r := range rows {
		at = append(at, r.At)
	}
	if want := append([]string{AtToday}, places...); !slices.Equal(at, want) {
		return fmt.Sprintf("severity: it has rows at %q, want %q", at, want)
	}
	for i, r := range rows {
		open, known := *p.Affected.Value, true
		if i > 0 {
			open, known = p.openAt(p.Ends[i-1])
		}
		if !known || r.Total() != open {
			return fmt.Sprintf("severity: the numbers at %s add up to %d, and the plan leaves %d open", r.At, r.Total(), open)
		}
	}
	return ""
}

func (p Project) staysOpenProblem(entries []StaysOpen) string {
	for _, e := range entries {
		seen := map[string]bool{}
		for _, place := range e.OpenAt {
			if seen[place] || !slices.ContainsFunc(p.Ends, func(end End) bool { return end.Place == place }) {
				return fmt.Sprintf("stays_open: %s is open at %q, which is no end or stands twice", e.Source, place)
			}
			seen[place] = true
		}
		if len(seen) == 0 {
			return fmt.Sprintf("stays_open: %s is open at 0 ends", e.Source)
		}
	}
	for _, end := range p.Ends {
		sum := 0
		for _, e := range entries {
			if slices.Contains(e.OpenAt, end.Place) {
				sum += e.Count
			}
		}
		if open, known := p.openAt(end); !known || sum != open {
			return fmt.Sprintf("stays_open: the entries at %s add up to %d, and the plan leaves %d open", end.Place, sum, open)
		}
	}
	return ""
}
