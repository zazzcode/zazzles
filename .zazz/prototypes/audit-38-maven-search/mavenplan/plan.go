// Package mavenplan finds the changes of a Maven project's files that clear its affected packages.
// It predicts nothing: every candidate is applied to the files in memory, the project is resolved
// again, and what moved is read off. The accepted changes are applied one after the other, so each
// candidate is tried on top of all that were accepted before it.
//
// A plan has two parts, and each is applied as a whole to the project as it is. The first part
// stays inside the major line of every value that it changes: a person can make its steps today.
// The second part may cross a major line, which can need changes of the code, and begins with the
// steps that do. Neither part takes anything from the other: the result holds both in full and
// says what the second does with each step of the first.
//
// Observing and deciding are apart. Every answer that the search asks for is kept in a Record, and
// Replay decides again from the Record alone.
package mavenplan

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"example.test/resolver/maven"
	"example.test/resolver/mavenproject"
)

// ReleaseFacts answers about the releases of a package (groupId:artifactId).
type ReleaseFacts interface {
	// Releases returns the versions of a package in any order. A package that is not held has none.
	Releases(ctx context.Context, name string) ([]string, error)
	// Published returns when a version was released. known is false when nothing says it.
	Published(ctx context.Context, name, version string) (at time.Time, known bool, err error)
}

// AdvisoryFacts answers which advisories hold for a version of a package.
type AdvisoryFacts interface {
	// Affecting returns the IDs of the advisories. known is false when it could not be found out;
	// that and an error are never read as "none".
	Affecting(ctx context.Context, name, version string) (ids []string, known bool, err error)
}

// AdvisoryBatch is what AdvisoryFacts can also have: a hint which versions will be asked about, so
// that it can read many at once. The hint changes no answer and is not recorded.
type AdvisoryBatch interface {
	Prepare(ctx context.Context, versions map[string][]string) // by package name
}

// Facts are the two sources of what the files do not say.
type Facts struct {
	Releases   ReleaseFacts
	Advisories AdvisoryFacts
}

// Policy holds what the caller decides about targets. The other rules are fixed: see
// planner.unfit.
type Policy struct {
	Now        time.Time     `json:"now"` // the time of the assessment, from which an age is counted
	MinimumAge time.Duration `json:"minimum_age_ns"`
	// Forced says that the forced routes are tried after the plan that fits, as a second part of
	// the result. Without it they are listed with the copies that they would clear.
	Forced bool `json:"forced,omitempty"`
	// Aims are the copies that the plan is for: those that the scanner marks, in the scope that
	// was asked for. Nil means every copy that the facts call affected. Harm is judged for every
	// copy of the project, whatever the aims are.
	Aims []Copy `json:"aims,omitempty"`
	// Target is the rule for the target of a value among the releases that clear and fit. The empty
	// text is the rule of the plan: the release that leaves the fewest advisories, then the fewest
	// misfits, then the lowest. TargetLowest is the lowest release that clears what the newest clears.
	Target string `json:"target,omitempty"`
}

// TargetLowest is the other value of Policy.Target.
const TargetLowest = "lowest"

// Budget bounds a search. One trial of it is kept for the resolution of each part as a whole.
// Those, and the first look at the project, also run when the time is over.
type Budget struct {
	Trials int           `json:"trials"`
	Time   time.Duration `json:"time_ns"`
	// Documents bounds the documents of the registry that a search reads; 0 is no bound.
	Documents int `json:"documents,omitempty"`
}

// ErrIncomplete says that the project as it is could not be read whole: Maven Central does not
// hold one of its packages, or a declaration could not be read. Such a project gets no plan, and
// nobody is asked about its packages: a name that Maven Central does not hold is no public name.
var ErrIncomplete = errors.New("the inventory of the project is incomplete")

// Spent is what a plan cost.
type Spent struct {
	Trials    int    `json:"trials"`    // resolutions of the project after a change
	Documents int    `json:"documents"` // registry documents, each counted once
	Stopped   string `json:"stopped,omitempty"`
	// StoppedIn names the step of the search in which it stopped: the plan is the best one that
	// was reached before.
	StoppedIn string        `json:"stopped_in,omitempty"`
	Time      time.Duration `json:"-"` // not part of the encoded plan, which is equal for equal inputs
}

// The values of Spent.Stopped.
const (
	StoppedByTrials    = "trials"
	StoppedByTime      = "time"
	StoppedByDocuments = "documents"
)

// Copy is one package in one module.
type Copy struct {
	Module  string `json:"module"` // the path of the module in the project
	Package string `json:"package"`
}

// Claim is what a plan says and what it does not say. It stands at the head of every plan.
const Claim = "A step fits when, after it, every library still gets each package at the version that its own POM asks for, or at a higher one inside the same major line. " +
	"Where the project did not keep to that before the plan, a step does not make it worse. " +
	"That is read from POMs and from nothing else: the plan does not say that the project compiles or runs. " +
	"It does not see packages of different groups that are released together, and it does not see an API that moved to another name. " +
	"A step that crosses a major line can need changes of the code."

// Result is the plan of one project, in two parts.
type Result struct {
	Claim string `json:"claim"`
	// Inside is the first part. No step of it leaves the major line of a value that it changes, a
	// companion included. Its steps are made in their order, and a person can stop after any of
	// them: each was tried on top of those before it and needs none after it.
	Inside Part `json:"inside_line"`
	// Across is the second part: the plan that may cross a major line. It is a whole plan for the
	// project as it is, not for the project with the first part, and begins with the raises that
	// cross a line. It is nil when the first part leaves no aim, when the search ended before it
	// was whole, and when the search across the line gave the steps of the first part again.
	Across *Part `json:"across_line,omitempty"`
	// Counts are the aims by the part that clears them.
	Counts Counts `json:"counts"`
	// NotAimed counts the copies that the facts call affected and that are no aims.
	NotAimed int       `json:"not_aimed,omitempty"`
	Unknown  []Copy    `json:"unknown"` // the copies of the project whose advisories are not known
	Tried    []Attempt `json:"tried"`   // every candidate that was tried, in order
	Spent    Spent     `json:"spent"`
	Asked    *Record   `json:"asked"`
}

// Part is one plan: steps that are applied in their order to the project as it is, from the rows
// alone.
type Part struct {
	Changes []Change `json:"changes"` // in the order in which they were accepted; each one fits
	// Forced are, only with Policy.Forced, the changes that clear and are no step: each names what
	// it adds. They are applied after Changes and are counted apart.
	Forced []Change   `json:"forced,omitempty"`
	Open   []OpenCopy `json:"open"` // the aims that the part does not clear
	// Misfits counts the edges that do not fit in the first look and with the part.
	Misfits FitCount `json:"misfits"`
	// Look is the look of the record that is the project with the part: every module, resolved
	// with all of its changes.
	Look int `json:"look"`
}

// Counts are the aims of a plan by the part that clears them. Inside, OnlyAcross and Left add up
// to Aims.
type Counts struct {
	Aims       int `json:"aims"`
	Inside     int `json:"inside_line"`      // cleared by the first part
	OnlyAcross int `json:"only_across_line"` // cleared by the second part and not by the first
	// OnlyInside are those of Inside that the second part leaves open: a step that fits the
	// project as it is and does not fit it after a step across a line.
	OnlyInside int `json:"only_inside_line,omitempty"`
	Left       int `json:"left"` // cleared by neither part
}

// FitCount is the number of edges that do not fit before the plan and after it.
type FitCount struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// ForcedRoute is a change that would clear a copy and is no step: it adds a misfit, or it needs
// more companions than a step may have. Of the candidates of a copy it is the one that adds the
// fewest misfits, and of the releases of its value that add as many, the lowest that was tried.
type ForcedRoute struct {
	Changes []Setting `json:"changes"` // the candidate first, then its companions
	Misfits []Misfit  `json:"misfits"` // what it adds
	Clears  []Copy    `json:"clears"`  // the aims that it cleared when it was tried
	Look    int       `json:"look"`    // the look of the record in which it was tried
	// Looked says how far the search for the value went on this side of the major line. A release
	// that was not tried can fit.
	Looked Looked `json:"looked"`
}

// Looked says which releases of a value a search tried on one side of the major line. Those that
// are neither ruled out nor tried were not looked at.
type Looked struct {
	Releases int `json:"releases"` // those that may follow the version in use by their text
	// RuledOut are those that the facts alone refuse: an advisory affects the release, or it is
	// too new, or it is older than the version in use. They need no trial.
	RuledOut int    `json:"ruled_out"`
	Tried    int    `json:"tried"` // those that were resolved
	Lowest   string `json:"lowest,omitempty"`
	Newest   string `json:"newest,omitempty"`
}

// The two actions of a Change.
const (
	Raise = "raise" // a value that the project writes gets a higher text
	Pin   = "pin"   // the project gets a value that takes a version over
)

// Edit is one change of one file, with all that making it needs: the row alone says where the
// text is and what is written. A reader applies the rows of a plan in their order.
type Edit struct {
	Manifest string `json:"manifest"`
	Section  string `json:"section"`
	Profile  string `json:"profile,omitempty"`
	Name     string `json:"name"`
	// Type and Classifier name the file of an entry of a dependency section: absent for the plain
	// JAR. They are part of what the entry is: an entry is found, and a pin is written, with them.
	Type       string `json:"type,omitempty"`
	Classifier string `json:"classifier,omitempty"`
	From       string `json:"from,omitempty"` // the text that the file writes; absent for a value that is added
	To         string `json:"to"`
	Line       int    `json:"line,omitempty"`
	// Scope and Exclusions are what the new managed entry of a pin states beside its version: those
	// of the entries whose place it takes. Whoever writes the entry writes them too.
	Scope      string   `json:"scope,omitempty"`
	Exclusions []string `json:"exclusions,omitempty"`
	// Companion says why a change is part of a step that was searched for another value:
	// lost_version, held_below or apart. It is empty for the change that was searched for.
	Companion string `json:"companion,omitempty"`
}

// The reasons of a companion.
const (
	CompanionLostVersion = "lost_version" // a declaration gets the version that the management gave it
	CompanionHeldBelow   = "held_below"   // a package is set to the version that a library asks for
	CompanionApart       = "apart"        // of two packages that go together, the one that stayed behind follows
)

// Change is one step of a plan: a change that was searched for, and the companions that complete
// it. The step was accepted as one, and is made as one.
type Change struct {
	Action string `json:"action"`
	Edit
	Companions []Edit `json:"companions,omitempty"`
	Artifact   string `json:"artifact"` // the package whose release To is
	InUse      string `json:"in_use"`   // the version of Artifact before the plan
	Size       string `json:"size"`     // of the step from InUse to To: major, minor, patch or unknown
	Breaking   bool   `json:"breaking"` // it leaves the major version, or the size is unknown

	// Crosses names every value that the step writes to another major line, a companion included,
	// with the package and its versions. A step of the first part has none. Moves.Breaking names
	// the packages that the step moves to another major line without writing their version.
	Crosses []Crossing `json:"crosses_major_line,omitempty"`

	Clears []Cleared `json:"clears"`
	Moves  Moves     `json:"moves"`
	Look   int       `json:"look"` // the look of the Record in which the step was accepted
	// Misfits are what a forced change adds. A step adds none.
	Misfits []Misfit `json:"misfits,omitempty"`
	// Second says, for a step of the first part of a plan with two parts, what the second part
	// does with it.
	Second *Standing `json:"in_second_part,omitempty"`
	// AddsAdvisories names the aims that stay open after the step and have advisories that they did
	// not have at the start of the plan: the step moved them to another affected version.
	AddsAdvisories []Worse `json:"adds_advisories,omitempty"`
	// Alternatives are other targets of the value that the search tried.
	Alternatives *Alternatives `json:"alternatives,omitempty"`
}

// Crossing is a value that a step writes to another major line.
type Crossing struct {
	Name    string `json:"name"`    // of the value, as its row names it
	Package string `json:"package"` // the package whose release is written
	From    string `json:"from"`    // its version before the step
	To      string `json:"to"`
}

// Standing says what the second part of a plan does with a step of the first. The second part is
// applied to the project as it is. A project that has the first part gets to it so: the steps that
// are not needed are taken back, then the rows of the second part are made, and a row whose text
// is there already changes nothing.
type Standing struct {
	Fate string `json:"fate"`
	// Step is the step of the second part that writes the value, counted from 1.
	Step int `json:"step,omitempty"`
	// To is the text that the second part writes, with StandsWithOtherText.
	To string `json:"to,omitempty"`
	// Left are the copies that the step clears and that the second part leaves open.
	Left []Copy `json:"left,omitempty"`
}

// The values of Standing.Fate.
const (
	StandsSame          = "same"       // a step of the second part writes the same text
	StandsWithOtherText = "other_text" // a step of the second part writes another text to the value
	StandsNotNeeded     = "not_needed" // no step of the second part writes the value
)

// Worse is an open aim with the advisories that it did not have at the start of the plan.
type Worse struct {
	Copy
	Advisories []string `json:"advisories"`
}

// Alternatives are what the search found for a value on the other side of the major line. No
// trial is run for them.
type Alternatives struct {
	// WithinLine is, for a value that a step writes across the major line, the step of the first
	// part for the value or, when it has none, the release inside the line that cleared the most
	// when it was tried.
	WithinLine *Alternative `json:"within_line,omitempty"`
	// FullCoverage is, for a value that a step writes inside the line, the step of the second part
	// for the value or, when it has none, the release across the line that cleared the most when
	// it was tried.
	FullCoverage *Alternative `json:"full_coverage,omitempty"`
}

// Alternative is one other target of a value.
type Alternative struct {
	To      string `json:"to"`
	Clears  int    `json:"clears"`            // how many aims it cleared when it was tried
	Covered []Copy `json:"covered,omitempty"` // which, when it was accepted
	Refused string `json:"refused,omitempty"`
	Detail  string `json:"detail,omitempty"`
}

// Edits returns the changes of the step in the order in which they are made.
func (c Change) Edits() []Edit { return append([]Edit{c.Edit}, c.Companions...) }

// Edits returns every change of the part in the order in which it is made: the steps, then the
// forced changes.
func (r Part) Edits() []Edit {
	var edits []Edit
	for _, c := range slices.Concat(r.Changes, r.Forced) {
		edits = append(edits, c.Edits()...)
	}
	return edits
}

// ApplyEdits makes the changes in the files of a project, from the rows alone.
func ApplyEdits(files map[string][]byte, edits ...Edit) (map[string][]byte, error) {
	for _, e := range edits {
		var err error
		if files, err = maven.Apply(files, e.value().asMaven(), e.To); err != nil {
			return nil, err
		}
	}
	return files, nil
}

// value is the place that an edit names.
func (e Edit) value() Value {
	v := Value{Manifest: e.Manifest, Section: e.Section, Profile: e.Profile, Name: e.Name, Type: e.Type, Classifier: e.Classifier, Text: e.From, Line: e.Line}
	if e.Scope != "" || e.Exclusions != nil {
		v.Keep = &Kept{Scope: e.Scope, Exclusions: e.Exclusions}
	}
	return v
}

// editOf is the row of a setting.
func editOf(s Setting) Edit {
	v := s.Value
	e := Edit{Manifest: v.Manifest, Section: v.Section, Profile: v.Profile, Name: v.Name, Type: v.Type, Classifier: v.Classifier,
		From: v.Text, To: s.To, Line: v.Line, Companion: s.Companion}
	if v.Keep != nil {
		e.Scope, e.Exclusions = v.Keep.Scope, v.Keep.Exclusions
	}
	return e
}

// Cleared is an affected copy that a change clears. To is empty when the package is gone.
type Cleared struct {
	Copy
	From       []string `json:"from"`
	To         []string `json:"to"`
	Advisories []string `json:"advisories"`
}

// Moves says what a change does beside what it clears. The three counts are packages without a
// cleared copy, each once. The three lists name every copy.
type Moves struct {
	Moved    int    `json:"moved"`
	Added    int    `json:"added"`
	Removed  int    `json:"removed"`
	Breaking []Move `json:"breaking"` // across a major version, or the size of the step is unknown
	Down     []Move `json:"down"`
	Scopes   []Move `json:"scopes"` // the scope of a package that stays is another one
}

// Attempt is one candidate that was tried.
type Attempt struct {
	Manifest string `json:"manifest"`
	Section  string `json:"section"`
	Profile  string `json:"profile,omitempty"`
	Name     string `json:"name"`
	To       string `json:"to"`
	Look     int    `json:"look"`              // in the Record
	Clears   int    `json:"clears"`            // of the copies that the value was tried for
	Refused  string `json:"refused,omitempty"` // a reason, or empty
	Detail   string `json:"detail,omitempty"`
}

// OpenCopy is an affected copy that is left.
type OpenCopy struct {
	Copy
	Installed  []string `json:"installed"`
	Planned    []string `json:"planned"` // its version after the plan
	Advisories []string `json:"advisories"`
	// Release is the lowest eligible release above Planned that no advisory affects, or empty.
	Release string `json:"release,omitempty"`
	Reason  string `json:"reason"`
	Detail  string `json:"detail,omitempty"`
	// Forced is the copy's forced route, with the reasons fix_does_not_fit and
	// fix_needs_many_companions.
	Forced *ForcedRoute `json:"forced,omitempty"`
	// OtherPart is the step of the other part of the plan that clears the copy, counted from 1.
	OtherPart int `json:"cleared_by_step_of_other_part,omitempty"`
	// NewAdvisories are those of Advisories that the copy did not have at the start of the plan.
	NewAdvisories []string `json:"new_advisories,omitempty"`
	// Published is the time of the release that is too new, with the reason release_too_new.
	Published *time.Time `json:"published,omitempty"`
}

// The reasons of an OpenCopy and of a refused Attempt.
const (
	ReasonTrialLimit         = "trial_limit"
	ReasonNoClearRelease     = "no_clear_release"
	ReasonOtherQualifier     = "clear_release_has_other_qualifier" // or is a pre-release
	ReasonPublishedBefore    = "release_published_before_installed"
	ReasonTooNew             = "release_too_new"
	ReasonTimeUnknown        = "release_time_unknown"
	ReasonAdvisoriesUnknown  = "advisories_unknown"
	ReasonRegistryUnreadable = "registry_unreadable"
	ReasonNoValue            = "no_value_in_project_files"
	ReasonBringsAffected     = "brings_affected_package"
	ReasonBringsIneligible   = "brings_ineligible_release"
	ReasonIncomplete         = "trial_incomplete" // it could not read what was read before
	ReasonFailed             = "trial_failed"
	ReasonLowers             = "lowers_a_version"
	ReasonNotCleared         = "no_change_clears"
	ReasonNotConfirmed       = "plan_not_confirmed"        // the whole plan did not resolve as its steps did
	ReasonDoesNotFit         = "does_not_fit"              // of a candidate: its look adds a misfit
	ReasonLosesVersion       = "declaration_loses_version" // a declaration has no version any more, and no companion gives one
	ReasonFixDoesNotFit      = "fix_does_not_fit"          // of a copy: a change would clear it, and adds a misfit
	ReasonManyCompanions     = "needs_many_companions"     // of a candidate: more companions complete it than a step may have
	ReasonFixManyCompanions  = "fix_needs_many_companions" // of a copy: a change would clear it, with more companions than a step may have
	ReasonSourcesDisagree    = "sources_disagree"          // of an aim: the facts name no advisory for its version
)

// Plan searches for the changes of a project. files are all POM files of the target. The error says
// that the project cannot be resolved as it is, or that ctx ended.
func Plan(ctx context.Context, registry maven.Registry, files map[string][]byte, project mavenproject.Project, facts Facts, policy Policy, budget Budget) (Result, error) {
	start := time.Now()
	if project.Failure != "" {
		return Result{}, errors.New(project.Failure)
	}
	record := newRecord(policy, budget)
	live := newLive(registry, files, project, facts)
	search, stop := context.WithDeadlineCause(ctx, start.Add(budget.Time), errSpent)
	defer stop()
	ask, err := observe(record, live)
	if err != nil {
		return Result{}, err
	}
	result, err := run(ctx, search, ask)
	result.Spent.Time = time.Since(start)
	return result, err
}

// ErrNotRecorded says that a Record does not hold an answer that the decision needs.
var ErrNotRecorded = errors.New("the record does not hold the answer")

// Replay decides again from what a Plan asked. It resolves nothing and reads nothing.
func Replay(ctx context.Context, record *Record) (Result, error) {
	ask, err := observe(record, nil)
	if err != nil {
		return Result{}, err
	}
	return run(ctx, ctx, ask)
}

// Encode writes a result. The same inputs always give the same bytes.
func Encode(r Result) ([]byte, error) {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("the plan cannot be written: %w", err)
	}
	return append(data, '\n'), nil
}

// CentralFacts is ReleaseFacts over a registry.
type CentralFacts struct {
	Registry maven.Registry
	Dated    maven.Dated
}

// Releases implements ReleaseFacts.
func (c CentralFacts) Releases(ctx context.Context, name string) ([]string, error) {
	return maven.Releases(ctx, c.Registry, name)
}

// Published implements ReleaseFacts.
func (c CentralFacts) Published(ctx context.Context, name, version string) (time.Time, bool, error) {
	document := maven.ReleaseDocument(name, version)
	if document == "" {
		return time.Time{}, false, nil
	}
	return c.Dated.Modified(ctx, document)
}

// End returns the packages of every module as a look of a record saw them. With the look of a
// part, that is the project with every change of the part: a reader who makes the changes of the
// rows and resolves the project compares the result with it.
func End(record *Record, look int) (map[Copy][]string, error) {
	ask, err := observe(record, nil)
	if err != nil {
		return nil, err
	}
	if look < 0 || look >= len(ask.seen) {
		return nil, fmt.Errorf("%w: look %d", ErrNotRecorded, look)
	}
	end := map[Copy][]string{}
	for c, h := range ask.seen[look].copies {
		end[c] = slices.Clone(h.versions)
	}
	return end, nil
}
