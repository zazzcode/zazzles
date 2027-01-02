package remediationplan

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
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
	Set        *VersionSet     `json:"set,omitempty"`
	AskedBy    []AskedBy       `json:"asked_by,omitempty"`
	// Undecided are the planned releases for which an advisory leaves open whether it names them. The counts
	// take them for fixed.
	Undecided []UndecidedRelease `json:"undecided,omitempty"`
	// Following tells the reader how packages that no step names can move too.
	Following string `json:"following,omitempty"`
	Checks    Checks `json:"checks"`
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
	Release        *ReleaseEffect `json:"release,omitempty"`
	OpenAt         []string       `json:"open_at"`
}

// ReleaseEffect is what a release would change for a package that stays open: how many of its advisories of
// today it removes, and which advisories name the release.
type ReleaseEffect struct {
	Version string          `json:"version"`
	Removes int             `json:"removes"`
	Of      int             `json:"of"`
	NamedBy []NamedAdvisory `json:"named_by"`
}

// NamedAdvisory is an advisory that names a release. Today says that it names the version of today too, and
// Undecided that its text does not settle whether it names the release.
type NamedAdvisory struct {
	Advisory  Advisory `json:"advisory"`
	Severity  string   `json:"severity"`
	Today     bool     `json:"today"`
	Undecided bool     `json:"undecided"`
}

// UndecidedRelease is a planned release and an advisory that does not settle whether it names it.
type UndecidedRelease struct {
	Package  string   `json:"package"`
	Version  string   `json:"version"`
	Advisory Advisory `json:"advisory"`
	Severity string   `json:"severity"`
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
// change, and nil when none is planned. StatedBy is left out when nothing states the version of today, and for
// a saved run that does not say what does.
type Support struct {
	Runtime      *string      `json:"runtime"`
	Name         string       `json:"name"`
	Today        *SupportLine `json:"today"`
	Suggested    *SupportLine `json:"suggested"`
	Fallback     *SupportLine `json:"fallback"`
	DeclaredIn   []string     `json:"declared_in"`
	ScheduleURL  *string      `json:"schedule_url"`
	ScheduleRead *string      `json:"schedule_read"`
	// LowerBound says that Today is only the lowest version that the project allows. Which one runs is then not known.
	LowerBound bool      `json:"lower_bound,omitempty"`
	StatedBy   *StatedBy `json:"stated_by,omitempty"`
	// VersionFiles are the files that are there to say the version and name different lines. It is left out when the line
	// of today is known.
	VersionFiles []InFile `json:"version_files,omitempty"`
	// NotUsable are the files that name the runtime without a version line. It is left out when it is known which version
	// the project uses.
	NotUsable []InFile `json:"not_usable,omitempty"`
	// UpgradeMonths says that the plan has no upgrade yet, and that Audit adds it this many months before the end of
	// today's line. It is left out in every other case.
	UpgradeMonths int `json:"upgrade_months,omitempty"`
}

// StatedBy is what states the runtime version of today. Version is left out when it says no more than the
// line of today. File is left out for a release that was measured. Others name another line, or a range that does not
// allow the version of today.
type StatedBy struct {
	Version    string   `json:"version,omitempty"`
	File       string   `json:"file,omitempty"`
	Others     []InFile `json:"others"`
	OthersMore int      `json:"others_more,omitempty"`
}

// InFile is what a file names as the version of a runtime. Text is the declared text, or the lines of a matrix. File is left out for a release that was measured.
type InFile struct {
	File string `json:"file,omitempty"`
	Text string `json:"text"`
}

// MaxOthers bounds StatedBy.Others.
const MaxOthers = 10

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

// VersionSet is what Audit's search for one set of versions gave for the pins of a project. A set that was
// found is the plan of the project: each of its moves is a step, and the steps hold together only.
type VersionSet struct {
	// Runtime and Line name the runtime for which the search was made. Line is left out when it is not known.
	Runtime string `json:"runtime"`
	Line    string `json:"line,omitempty"`
	// Reason says why there is no set, or why that is not known, and At where. A set has neither. None says
	// that a complete search found that no set exists.
	None       bool          `json:"none"`
	Reason     *Note         `json:"reason,omitempty"`
	At         *SetPart      `json:"at,omitempty"`
	Moves      []SetMove     `json:"moves"`
	LeftOut    []SetLeftOut  `json:"left_out"`
	NotChecked []SetUnproven `json:"not_checked"`
	// Apart are the packages because of which files are not installed together. It is left out when the files
	// belong together.
	Apart []SetApart `json:"apart,omitempty"`
}

// SetApart is a package with different versions in several files.
type SetApart struct {
	Package string   `json:"package"`
	Files   []string `json:"files"`
}

// SetPart is a package, a release of one, or a line of a file.
type SetPart struct {
	Package string `json:"package,omitempty"`
	Version string `json:"version,omitempty"`
	File    string `json:"file,omitempty"`
	Line    int    `json:"line,omitempty"`
}

// SetMove says more of a step of the set. Large says that the first number of the version changes, and
// Hashes has the files with hashes of today's version. Because says why the package moves, or why it does
// not get the release that Audit names as its fix. Open says why it is not known whether the new release has
// an advisory, and is left out when it was compared and has none.
type SetMove struct {
	Step    string     `json:"step"`
	Fixes   bool       `json:"fixes"`
	Large   bool       `json:"large"`
	Hashes  []string   `json:"hashes"`
	Open    *Note      `json:"open,omitempty"`
	Because []SetCause `json:"because"`
}

// SetLeftOut is a release with a fix that is not in the set. Open says why nobody knows whether it fits,
// and is left out when the search was complete and found that it does not. Later says that only the runtime
// of today keeps it out, and that it allows the one to which the plan goes. Advisories are those of today. Files
// are those that keep the version of today, when files are not installed together. The set can have the release in
// others. Without a Release only others have a reason to change the version.
type SetLeftOut struct {
	Package    string     `json:"package"`
	Today      string     `json:"today"`
	Release    string     `json:"release"`
	Files      []string   `json:"files,omitempty"`
	Advisories []Advisory `json:"advisories"`
	Later      bool       `json:"later"`
	Open       *Note      `json:"open,omitempty"`
	Because    []SetCause `json:"because"`
}

// SetCause is what stands in the way of a version: By asks for Needs in the range, or By cannot be taken
// for the problem. Runtime says that the range is one of the runtime. Condition is one that nobody could
// decide.
type SetCause struct {
	By        SetPart `json:"by"`
	Needs     string  `json:"needs,omitempty"`
	Runtime   bool    `json:"runtime"`
	Range     string  `json:"range,omitempty"`
	Condition string  `json:"condition,omitempty"`
	Problem   *Note   `json:"problem,omitempty"`
}

// SetUnproven is a part for which the package manager can refuse the set, with the reason. With NeedsRead the
// search knew what the part needs and used it. What is open is whether the package manager can build it. Without
// it, nobody knows what the part needs. NeedsCanDiffer says that the needs come from the sources of the part, and
// that its build can find others.
type SetUnproven struct {
	Part           SetPart `json:"part"`
	Reason         Note    `json:"reason"`
	NeedsRead      bool    `json:"needs_read"`
	NeedsCanDiffer bool    `json:"needs_can_differ,omitempty"`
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
// project keeps its plan, has nothing beside it, and says which sum or value failed. When the numbers do
// not add up, nobody knows what the plan clears either, so it keeps no count of that.
func (p Project) WithBeside(b Beside) Project {
	problem := b.problem()
	if problem == "" {
		problem = p.balance(b)
	}
	if problem != "" {
		p.Beside = nil
		p.Open = append(list(p.Open), Open{About: "beside", Reason: ReasonBesideNotBalanced, Look: "project " + p.Dir + ", " + problem})
		if sums := cmp.Or(b.numbersProblem(), p.sumsProblem(b)); sums != "" && p.NoPlan == nil {
			return p.withoutCounts("project " + p.Dir + ", " + sums)
		}
		return p
	}
	p.Beside = &b
	return p
}

// withoutCounts is the project with the same steps, and without a count of what they clear.
func (p Project) withoutCounts(look string) Project {
	in, open := p.input(), Count{Of: p.Affected.Of, Basis: BasisNotKnown, Open: &Open{About: "clears", Reason: ReasonCountNotWorkedOut, Look: look}}
	for _, plan := range []*PlanInput{&in.Plan, in.OptionA} {
		if plan != nil {
			plan.Cleared = open
			for i := range plan.Steps {
				plan.Steps[i].Clears = open
			}
		}
	}
	return buildProject(in)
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
	if problem := b.numbersProblem(); problem != "" {
		return problem
	}
	for _, s := range b.Support {
		for _, line := range s.lines() {
			if line.End != nil && !endForm.MatchString(*line.End) {
				return fmt.Sprintf("the end of %s %s is %q", s.Name, line.Line, *line.End)
			}
		}
		if problem := s.statedProblem(); problem != "" {
			return problem
		}
	}
	return outside(b.words()...)
}

func (b Beside) numbersProblem() string {
	for _, n := range b.numbers() {
		if n.value < n.least {
			return fmt.Sprintf("%s is %d, below %d", n.what, n.value, n.least)
		}
	}
	return ""
}

// numbers are the counts of the values.
func (b Beside) numbers() []number {
	var out []number
	for _, r := range b.Severity {
		for _, severity := range Severities {
			out = append(out, number{"severity: " + severity + " at " + r.At, *r.Of(severity), 0})
		}
	}
	for _, s := range b.Support {
		out = append(out, number{"upgrade_months of " + s.Name, s.UpgradeMonths, 0})
		if s.StatedBy != nil {
			out = append(out, number{"stated_by.others_more of " + s.Name, s.StatedBy.OthersMore, 0})
		}
	}
	for _, e := range b.StaysOpen {
		of := func(field string, value, least int) number {
			return number{"stays_open: the " + field + " of " + e.Source, value, least}
		}
		out = append(out, of("count", e.Count, 1), of("packages_more", e.PackagesMore, 0), of("advisories_more", e.AdvisoriesMore, 0))
		if r := e.Release; r != nil {
			out = append(out, of("release.removes", r.Removes, 0), of("release.of", r.Of, 0))
		}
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
		if e.Release != nil {
			for _, a := range e.Release.NamedBy {
				out = append(out, word{"the severity of the advisory " + a.Advisory.ID, a.Severity, Severities})
			}
		}
		for _, place := range e.OpenAt {
			out = append(out, word{"a place of " + e.Source, place, planPlaces})
		}
	}
	for _, u := range b.Undecided {
		out = append(out, word{"the severity of the advisory " + u.Advisory.ID, u.Severity, Severities})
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

// statedProblem asks what holds for the files that name the version of a runtime.
func (s Support) statedProblem() string {
	files := slices.Concat(s.VersionFiles, s.NotUsable)
	if by := s.StatedBy; by != nil {
		if s.Today == nil {
			return s.Name + " has stated_by and no line of today"
		}
		if n := len(by.Others); n > MaxOthers {
			return fmt.Sprintf("stated_by of %s has %d others, above %d", s.Name, n, MaxOthers)
		}
		for _, named := range append([]InFile{{File: by.File}}, by.Others...) {
			if named.File != "" { // a measured release has no file
				files = append(files, named)
			}
		}
	}
	switch {
	case s.LowerBound && s.Today == nil:
		return s.Name + " has lower_bound and no line of today"
	case len(s.NotUsable) > 0 && s.Today != nil && !s.LowerBound:
		return s.Name + " has not_usable and a line of today"
	case len(s.VersionFiles) > 0 && s.Today != nil:
		return s.Name + " has version_files and a line of today"
	case len(s.VersionFiles) == 1:
		return s.Name + " has one version file, which cannot differ from itself"
	}
	for _, named := range files {
		if !InProject(named.File) {
			return fmt.Sprintf("%s names the file %q", s.Name, named.File)
		}
	}
	return ""
}

// InProject says whether a path names a file of the audited folder, and no place outside it.
func InProject(file string) bool {
	return file != "." && fs.ValidPath(file) && !strings.ContainsAny(file, `\:`)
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
	if problem := p.sumsProblem(b); problem != "" {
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
	for _, u := range b.Undecided {
		if !slices.ContainsFunc(p.Steps, func(s Step) bool {
			return slices.ContainsFunc(s.Moves, func(m Move) bool { return m.Name == u.Package && m.To == u.Version })
		}) {
			return fmt.Sprintf("undecided: no step moves %s to %s", u.Package, u.Version)
		}
	}
	for _, s := range b.Support {
		if s.Runtime != nil && !slices.ContainsFunc(p.Runtimes, func(r Runtime) bool { return r.ID == *s.Runtime }) {
			return fmt.Sprintf("support: the project has no runtime %s", *s.Runtime)
		}
	}
	if problem := p.setProblem(b.Set); problem != "" {
		return problem
	}
	return p.pinsProblem(b)
}

// setProblem asks what holds for a set of versions: one that was found is the plan, with one move for each
// step, and without one the project has no order and the reason is named.
func (p Project) setProblem(set *VersionSet) string {
	if set == nil {
		return ""
	}
	found := set.Reason == nil
	switch {
	case found != (p.NoPlan == nil):
		return fmt.Sprintf("set: one was found: %t, and the project has an order: %t", found, p.NoPlan == nil)
	case found && set.None:
		return "set: none exists, and no reason is named"
	case found && set.Line == "":
		return "set: it does not name the runtime that it is for"
	}
	var steps, moves []string
	for _, s := range p.Steps {
		steps = append(steps, s.ID)
	}
	for _, m := range set.Moves {
		moves = append(moves, m.Step)
	}
	if slices.Sort(steps); !slices.Equal(steps, slices.Sorted(slices.Values(moves))) {
		return fmt.Sprintf("set: it moves %q, and the plan has the steps %q", moves, steps)
	}
	return ""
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

// sumsProblem compares the severities and what stays open with the counts of the plan.
func (p Project) sumsProblem(b Beside) string {
	return cmp.Or(p.severityProblem(b.Severity), p.staysOpenProblem(b.StaysOpen))
}

func (p Project) severityProblem(rows []SeverityRow) string {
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
	want := []string{AtToday}
	for _, e := range p.Ends {
		want = append(want, e.Place)
	}
	if !slices.Equal(at, want) {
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
		if r := e.Release; r != nil && r.Removes > r.Of {
			return fmt.Sprintf("stays_open: the release of %s removes %d of %d advisories", e.Source, r.Removes, r.Of)
		}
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
