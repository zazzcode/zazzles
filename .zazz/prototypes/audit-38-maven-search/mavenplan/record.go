package mavenplan

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"example.test/resolver/maven"
)

// Record holds every answer that a search asked for. It holds no text of a pom.xml beside the
// values that could be changed.
type Record struct {
	Policy    Policy                          `json:"policy"`
	Budget    Budget                          `json:"budget"`
	Looks     []*Look                         `json:"looks"` // the first is the project without a change
	Releases  map[string]*ReleaseList         `json:"releases"`
	Versions  map[string]map[string]*Observed `json:"versions"` // by package and version
	Documents int                             `json:"documents"`
	Stopped   string                          `json:"stopped,omitempty"` // why the search ended early
}

func newRecord(policy Policy, budget Budget) *Record {
	policy.Now = policy.Now.UTC().Round(0)
	return &Record{Policy: policy, Budget: budget, Releases: map[string]*ReleaseList{}, Versions: map[string]map[string]*Observed{}}
}

// Look is the project as it was resolved with more changes than in an earlier look: a candidate
// and its companions. So a record grows with the trials and not with their square.
type Look struct {
	On      int       `json:"on"`                // the earlier look, by its place; 0 for the first
	Changes []Setting `json:"changes,omitempty"` // absent in the first look and in one of the whole
	Whole   bool      `json:"whole,omitempty"`   // every module was resolved, not only those that a change reaches
	Failed  string    `json:"failed,omitempty"`
	Detail  string    `json:"detail,omitempty"`
	Moved   []Move    `json:"moved"` // what differs from the earlier look; in the first, every package
	Gaps    []string  `json:"gaps"`  // what the first look could read and this one could not; in the first, all
	// Misfits are the edges of the look that do not fit, of every module. A replay reads them.
	Misfits []Misfit `json:"misfits"`
	// Lost are the declarations of the look that have no version after management, by module.
	Lost []Lost `json:"lost,omitempty"`
	// Values holds every copy whose values were asked for in this look, in the order of the asking.
	Values []Sources `json:"values,omitempty"`
}

// Lost is a declaration of a module without a version. Its value has an empty text.
type Lost struct {
	Module string `json:"module"`
	Value  Value  `json:"value"`
}

// Setting is a value with its new text.
type Setting struct {
	Value Value  `json:"value"`
	To    string `json:"to"`
	// Companion says why the change completes a candidate; it is empty for the candidate itself.
	Companion string `json:"companion,omitempty"`
}

// Move is a copy whose version or scope differs. A list is empty when the copy is not there. Two
// versions of one package in one module are possible, for two of its artifacts.
type Move struct {
	Copy
	From      []string `json:"from"`
	To        []string `json:"to"`
	FromScope string   `json:"from_scope,omitempty"`
	ToScope   string   `json:"to_scope,omitempty"`
}

// Value is one version text that a file of the project writes, or could write: a maven.Value.
type Value struct {
	Manifest string `json:"manifest"`
	Section  string `json:"section"`
	Name     string `json:"name"`
	// Type and Classifier name the file of an entry, as maven.Value does: absent for the plain JAR.
	Type       string `json:"type,omitempty"`
	Classifier string `json:"classifier,omitempty"`
	Profile    string `json:"profile,omitempty"`
	Text       string `json:"text,omitempty"`
	Line       int    `json:"line,omitempty"`
	Artifact   string `json:"artifact"`
	// Readers are the packages whose version text reads the value: see maven.Value.Readers. A
	// release is a candidate when every one of them has it.
	Readers []string `json:"readers,omitempty"`
	Own     bool     `json:"own"`
	// InUse is the version that the text, or the property to be added, stands for now. It is empty
	// when that is not one version or was not found.
	InUse string `json:"in_use,omitempty"`
	// Keep is what a managed version that would be added also states: see maven.Value.Keep.
	Keep *Kept `json:"keep,omitempty"`
}

// Kept is the scope and the exclusions that the management of a file sets for a package. A managed
// version that is added to the file takes the place of the entries that set them, so the new entry
// states them too, and only the version changes.
type Kept struct {
	Scope      string   `json:"scope,omitempty"`
	Exclusions []string `json:"exclusions,omitempty"`
}

// adds says that the value is one that the project does not write yet: a pin.
func (v Value) adds() bool { return v.Text == "" && v.Section != maven.SectionDependencies }

// key names the place of a value. Modules can see one place with another Artifact or Own.
func (v Value) key() string {
	return strings.Join([]string{v.Manifest, v.Section, v.Profile, v.Name, v.Type, v.Classifier}, "\x00")
}

// Sources says where the version of a copy can be changed.
type Sources struct {
	Copy
	Raise  *Value  `json:"raise,omitempty"`
	Pins   []Value `json:"pins,omitempty"`
	Reason string  `json:"reason,omitempty"` // why there is no Raise
}

// ReleaseList is the answer about the releases of a package.
type ReleaseList struct {
	Versions []string `json:"versions"`
	Problem  string   `json:"problem,omitempty"`
}

// Observed is what was asked about one version. An answer is nil when it was not asked for.
type Observed struct {
	Advisories *AdvisoryAnswer `json:"advisories,omitempty"`
	Published  *TimeAnswer     `json:"published,omitempty"`
}

// AdvisoryAnswer lists the advisories that hold for a version.
type AdvisoryAnswer struct {
	IDs     []string `json:"ids"`
	Known   bool     `json:"known"`
	Problem string   `json:"problem,omitempty"`
}

// TimeAnswer is the time of a release. A nil time is not known.
type TimeAnswer struct {
	At      *time.Time `json:"at"`
	Problem string     `json:"problem,omitempty"`
}

// errSpent ends a search whose budget is used up. What was accepted before stays.
var errSpent = errors.New("the budget is spent")

// observer answers from the record. What the record does not hold it asks live, and records it.
// Without live, that is a replay: a missing answer is where the first run stopped.
type observer struct {
	record *Record
	live   *live
	seen   []seen // one for each look of the record
	// wholes is the number of trials that are kept for the resolution of each part as a whole.
	wholes int
}

// seen is a look with all that it builds on.
type seen struct {
	changes []Setting
	copies  map[Copy]held
	sources map[Copy]Sources
}

// observe starts an observer and follows the looks that the record has.
func observe(record *Record, live *live) (*observer, error) {
	o := &observer{record: record, live: live, wholes: 1}
	for i, l := range record.Looks {
		if l == nil || l.On < 0 || l.On > max(0, i-1) || (i > 0) != (len(l.Changes) > 0 || l.Whole) {
			return nil, fmt.Errorf("%w: look %d is not valid", ErrNotRecorded, i)
		}
		o.follow(l)
	}
	return o, nil
}

// follow adds what a look shows to the look that it builds on.
func (o *observer) follow(l *Look) {
	var next seen
	if len(o.seen) > 0 {
		next = seen{changes: o.seen[l.On].changes, copies: o.seen[l.On].copies}
	}
	next.changes = with(next.changes, l.Changes...)
	next.copies = after(next.copies, l.Moved)
	next.sources = map[Copy]Sources{}
	for _, s := range l.Values {
		next.sources[s.Copy] = s
	}
	o.seen = append(o.seen, next)
}

// missing is the error for an answer that a replay does not find.
func (o *observer) missing(what string) error {
	if o.record.Stopped != "" {
		return errSpent
	}
	return fmt.Errorf("%w: %s", ErrNotRecorded, what)
}

// ended returns why ctx ended, if it did. The end of the time is recorded.
func (o *observer) ended(ctx context.Context) error {
	if ctx.Err() == nil {
		return nil
	}
	cause := context.Cause(ctx)
	if errors.Is(cause, errSpent) {
		o.record.Stopped = StoppedByTime
	}
	return cause
}

// look returns the place in the record of the project with more changes than in an earlier look,
// or with the same ones when there are none. The same changes are resolved once, and once more
// when the whole is asked for.
func (o *observer) look(ctx context.Context, on int, more []Setting, whole bool) (int, error) {
	var changes []Setting
	var earlier map[Copy]held
	if len(o.seen) > 0 {
		changes, earlier = o.seen[on].changes, o.seen[on].copies
	}
	changes = with(changes, more...)
	for i, s := range o.seen {
		if o.record.Looks[i].Whole == whole && sameSettings(s.changes, changes) {
			return i, nil
		}
	}
	if o.live == nil {
		return 0, o.missing("a look at the project")
	}
	if err := o.ended(ctx); err != nil {
		return 0, err
	}
	if len(more) > 0 && o.used() >= o.record.Budget.Trials-o.wholes {
		o.record.Stopped = StoppedByTrials
		return 0, errSpent
	}
	if bound := o.record.Budget.Documents; len(more) > 0 && bound > 0 && o.live.registry.count() >= bound {
		o.record.Stopped = StoppedByDocuments
		return 0, errSpent
	}
	found := &Look{On: on, Changes: slices.Clone(more), Whole: whole, Moved: []Move{}, Gaps: []string{}}
	seen, err := o.live.look(ctx, changes, whole)
	if err := o.ended(ctx); err != nil {
		return 0, err // What was cut short says nothing.
	}
	if err != nil {
		found.Failed, found.Detail = failure(err)
	} else {
		found.Moved, found.Gaps, found.Misfits, found.Lost = differences(earlier, seen.copies), seen.gaps, seen.misfits, seen.lost
	}
	o.record.Looks = append(o.record.Looks, found)
	o.record.Documents = o.live.registry.count()
	o.follow(found)
	return len(o.seen) - 1, nil
}

// with returns the changes and more. A value that was changed before gets the new text in its
// place, from the text that the file writes.
func with(changes []Setting, more ...Setting) []Setting {
	changes = slices.Clone(changes)
	for _, change := range more {
		i := slices.IndexFunc(changes, func(c Setting) bool { return c.Value.key() == change.Value.key() })
		if i < 0 {
			changes = append(changes, change)
		} else {
			changes[i].To = change.To
		}
	}
	return changes
}

// used counts the trials of the record.
func (o *observer) used() int { return max(0, len(o.record.Looks)-1) }

func sameSettings(a, b []Setting) bool {
	return slices.EqualFunc(a, b, func(a, b Setting) bool { return a.To == b.To && a.Value.key() == b.Value.key() })
}

// sources returns where the versions of copies of a look can be changed. What was asked about a
// look before is not asked again.
func (o *observer) sources(ctx context.Context, look int, copies []Copy) (map[Copy]Sources, error) {
	known := o.seen[look].sources
	missing := slices.DeleteFunc(slices.Clone(copies), func(c Copy) bool { _, ok := known[c]; return ok })
	if len(missing) == 0 {
		return known, nil
	}
	if o.live == nil {
		return nil, o.missing("the values of a look")
	}
	if err := o.ended(ctx); err != nil {
		return nil, err
	}
	values := o.live.sources(ctx, o.seen[look].changes, missing)
	if err := o.ended(ctx); err != nil {
		return nil, err
	}
	l := o.record.Looks[look]
	l.Values = append(l.Values, values...)
	for _, s := range values {
		known[s.Copy] = s
	}
	return known, nil
}

func (o *observer) releases(ctx context.Context, name string) (*ReleaseList, error) {
	if list := o.record.Releases[name]; list != nil {
		return list, nil
	}
	if o.live == nil {
		return nil, o.missing("the releases of " + name)
	}
	versions, err := o.live.facts.Releases.Releases(ctx, name)
	if err := o.ended(ctx); err != nil {
		return nil, err
	}
	list := &ReleaseList{Versions: slices.Clone(versions), Problem: problem(err)}
	o.record.Releases[name] = list
	return list, nil
}

// prepare tells the live facts which advisories will be asked for and are not recorded.
func (o *observer) prepare(ctx context.Context, versions map[string][]string) {
	if o.live == nil {
		return
	}
	batch, ok := o.live.facts.Advisories.(AdvisoryBatch)
	if !ok {
		return
	}
	open := map[string][]string{}
	for name, list := range versions {
		for _, version := range list {
			if o.observed(name, version).Advisories == nil {
				open[name] = append(open[name], version)
			}
		}
	}
	if len(open) > 0 {
		batch.Prepare(ctx, open)
	}
}

func (o *observer) affecting(ctx context.Context, name, version string) (*AdvisoryAnswer, error) {
	observed := o.observed(name, version)
	if observed.Advisories != nil {
		return observed.Advisories, nil
	}
	if o.live == nil {
		return nil, o.missing("the advisories of " + name + "@" + version)
	}
	ids, known, err := o.live.facts.Advisories.Affecting(ctx, name, version)
	if err := o.ended(ctx); err != nil {
		return nil, err
	}
	answer := &AdvisoryAnswer{IDs: []string{}, Known: known && err == nil, Problem: problem(err)}
	if answer.Known {
		answer.IDs = append(answer.IDs, ids...)
		slices.Sort(answer.IDs)
		answer.IDs = slices.Compact(answer.IDs)
	}
	o.keep(name, version).Advisories = answer
	return answer, nil
}

func (o *observer) published(ctx context.Context, name, version string) (*TimeAnswer, error) {
	observed := o.observed(name, version)
	if observed.Published != nil {
		return observed.Published, nil
	}
	if o.live == nil {
		return nil, o.missing("the time of " + name + "@" + version)
	}
	at, known, err := o.live.facts.Releases.Published(ctx, name, version)
	if err := o.ended(ctx); err != nil {
		return nil, err
	}
	answer := &TimeAnswer{Problem: problem(err)}
	if known && err == nil {
		at = at.UTC()
		answer.At = &at
	}
	o.keep(name, version).Published = answer
	return answer, nil
}

// observed returns what is recorded about a version, without adding anything.
func (o *observer) observed(name, version string) Observed {
	if found := o.record.Versions[name][version]; found != nil {
		return *found
	}
	return Observed{}
}

func (o *observer) keep(name, version string) *Observed {
	if o.record.Versions[name] == nil {
		o.record.Versions[name] = map[string]*Observed{}
	}
	if o.record.Versions[name][version] == nil {
		o.record.Versions[name][version] = &Observed{}
	}
	return o.record.Versions[name][version]
}

func problem(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
