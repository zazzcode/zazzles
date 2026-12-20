package report

import (
	"bytes"
	"cmp"
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/evidence"
	"github.com/zazzcode/zazzles/internal/reportview"
)

// The comparison evidence page renders the document audit compare --format evidence prints,
// or a tracking lookup: every value shown is a field of the built struct, formatted and never
// recomputed. Only the order of the tracking tables and the list caps are the page's own.

//go:embed comparison_evidence.html
var comparisonSource string

// ComparisonHTMLLimit is the largest comparison evidence page, the report's 1.2 MB cap.
var ComparisonHTMLLimit = 1_200_000

// ErrComparisonHTMLLimit is a page that cannot fit its cap even with every list remainder
// dropped; nothing is printed.
var ErrComparisonHTMLLimit = errors.New("comparison_evidence_limit")

var comparisonPage = template.Must(template.New("comparison").Funcs(template.FuncMap{
	"styles":        reportview.Styles,
	"quantity":      quantity,
	"pluralize":     pluralize,
	"join":          strings.Join,
	"countText":     countText,
	"optional":      optional,
	"countEntries":  countEntries,
	"yesNo":         yesNo,
	"strength":      optional,
	"notBound":      func(reasons []string) bool { return slices.Contains(reasons, bindingNotBound) },
	"categories":    categoryList,
	"unitText":      unitText,
	"floorText":     floorText,
	"versionsText":  versionsText,
	"roleTitle":     roleTitle,
	"advisoryText":  unitAdvisoryText,
	"libraryAdvice": libraryAdvisoryText,
	"feedText":      feedText,
}).Parse(comparisonSource + reportview.Header))

// bindingNotBound is the tracking reason the status cell shows beside a clear on a pair that is
// not bound.
const bindingNotBound = "binding_not_bound"

// trackOrder is the tracking tables' status order: actionable entries first, which differs
// from the rule order on purpose.
var trackOrder = []string{"open", "partially_remediated", "new", "unverified", "remediated"}

// rows is one list of the page: the first listCap rows shown, the remainder collapsed, or, when
// the page would pass its cap, the remainder dropped and counted with its retrieval command.
type rows[T any] struct {
	Shown, Rest []T
	Omitted     int
	Retrieve    string
}

func newRows[T any](items []T, drop bool, retrieve string) rows[T] {
	r := rows[T]{Shown: items, Retrieve: retrieve}
	if len(items) <= listCap {
		return r
	}
	r.Shown = items[:listCap]
	if drop {
		r.Omitted = len(items) - listCap
	} else {
		r.Rest = items[listCap:]
	}
	return r
}

// pageView is the page of a comparison evidence document or of a tracking lookup.
type pageView struct {
	Title     string
	Kind      string
	Algorithm string
	Complete  *bool
	Limits    []string
	Retrieve  string
	Query     *evidence.TrackingQuery
	Coverage  string
	Sections  []sectionView
	Lookups   []lookupView
}

// sectionView is one comparison: the first block, the tracking tables and the detail blocks.
type sectionView struct {
	evidence.ComparisonView
	Title              string
	Exposure           *evidence.Scopes
	ExcludedLocks      rows[evidence.ExcludedLock]
	OpenQualifications rows[string]
	Unresolved         rows[transition]
	Advisories         rows[evidence.AdvisoryTrack]
	Libraries          rows[evidence.LibraryTrack]
	SideList           []sideView
	Deltas             rows[evidence.ProjectDelta]
	UnitRows           rows[evidence.UnitResult]
	Groups             rows[evidence.InconclusiveGroup]
	SameLock           rows[evidence.SameLockRow]
	Differ             rows[evidence.SourcesDiffer]
	NeedRows           rows[evidence.Need]
}

// sideView is one compared bundle with its capped locks and receipts.
type sideView struct {
	Label string
	evidence.SideView
	LockRows    rows[evidence.LockView]
	ReceiptRows rows[evidence.Receipt]
}

// transition is one baseline advisory on a unit that is still remaining or inconclusive.
type transition struct {
	Project, Unit, Advisory, Outcome, RowID string
}

// lookupView is one comparison of a tracking lookup.
type lookupView struct {
	evidence.TrackingComparison
	Title      string
	Matches    rows[evidence.AdvisoryMatch]
	Libraries  rows[evidence.LibraryTrack]
	UnitRows   rows[evidence.UnitResult]
	NewRows    rows[evidence.TrackedRows]
	Unresolved rows[transition]
}

// ComparisonHTML renders the comparison evidence page of a built document. retrieve is the
// command that prints the full document, which an overflow note names.
func ComparisonHTML(e evidence.ComparisonEvidence, retrieve string) ([]byte, error) {
	return fitPage(func(drop bool) pageView {
		complete := e.Complete
		p := pageView{Title: "Comparison evidence", Kind: e.Kind, Algorithm: e.Algorithm, Complete: &complete, Limits: e.Limits, Retrieve: retrieve}
		for _, v := range e.Comparisons {
			p.Sections = append(p.Sections, section(v, drop, retrieve))
		}
		return p
	})
}

// LookupHTML renders a tracking lookup as a page. retrieve is the command that prints the
// lookup as JSON.
func LookupHTML(l evidence.TrackingLookup, retrieve string) ([]byte, error) {
	return fitPage(func(drop bool) pageView {
		query := l.Query
		p := pageView{Title: "Remediation tracking", Kind: l.Kind, Algorithm: l.Algorithm, Retrieve: retrieve, Query: &query, Coverage: l.AliasCoverage}
		for _, c := range l.Comparisons {
			matches := slices.Clone(c.Advisories)
			slices.SortStableFunc(matches, func(a, b evidence.AdvisoryMatch) int { return compareTracks(a.AdvisoryTrack, b.AdvisoryTrack) })
			p.Lookups = append(p.Lookups, lookupView{TrackingComparison: c, Title: roleTitle(c.Role),
				Matches: newRows(matches, drop, retrieve), Libraries: newRows(sortedLibraries(c.Libraries), drop, retrieve),
				UnitRows: newRows(c.Units, drop, retrieve), NewRows: newRows(c.Rows, drop, retrieve),
				Unresolved: newRows(unresolved(c.Units), drop, retrieve)})
		}
		return p
	})
}

// fitPage renders a page with collapsed remainders, then with dropped remainders when it passes
// its cap, and fails when even that does not fit.
func fitPage(build func(drop bool) pageView) ([]byte, error) {
	for _, drop := range []bool{false, true} {
		var buf bytes.Buffer
		if err := comparisonPage.Execute(&buf, build(drop)); err != nil {
			return nil, err
		}
		if buf.Len() <= ComparisonHTMLLimit {
			return buf.Bytes(), nil
		}
	}
	return nil, fmt.Errorf("%w: the page passes its %d-byte cap with every list remainder dropped", ErrComparisonHTMLLimit, ComparisonHTMLLimit)
}

func section(v evidence.ComparisonView, drop bool, retrieve string) sectionView {
	s := sectionView{ComparisonView: v, Title: roleTitle(v.Role), Exposure: v.Sides.After.Scopes,
		ExcludedLocks:      newRows(v.Sides.After.ExcludedLocks, drop, retrieve),
		OpenQualifications: newRows(v.Sides.After.OpenQualifications, drop, retrieve),
		Unresolved:         newRows(unresolved(v.Units), drop, retrieve),
		Advisories:         newRows(sortedTracks(v.Tracking.Advisories), drop, retrieve),
		Libraries:          newRows(sortedLibraries(v.Tracking.Libraries), drop, retrieve),
		Deltas:             newRows(v.GraphDelta, drop, retrieve),
		UnitRows:           newRows(v.Units, drop, retrieve),
		Groups:             newRows(v.Inconclusive, drop, retrieve),
		SameLock:           newRows(v.SourceDisagreement.Rows, drop, retrieve),
		Differ:             newRows(v.SourceDisagreement.SourcesDiffer, drop, retrieve),
		NeedRows:           newRows(v.Needs, drop, retrieve)}
	for _, side := range []struct {
		label string
		view  evidence.SideView
	}{{"Before", v.Sides.Before}, {"After", v.Sides.After}} {
		s.SideList = append(s.SideList, sideView{Label: side.label, SideView: side.view,
			LockRows: newRows(side.view.Locks, drop, retrieve), ReceiptRows: newRows(side.view.Receipts, drop, retrieve)})
	}
	return s
}

// unresolved lists each unit's baseline advisories that are remaining or inconclusive, in unit
// order.
func unresolved(units []evidence.UnitResult) []transition {
	var out []transition
	for _, u := range units {
		for _, a := range u.Advisories {
			if !a.SuccessorOnly && (a.Outcome == "remaining" || a.Outcome == "inconclusive") {
				out = append(out, transition{Project: u.Project, Unit: unitText(u.BeforeUnit), Advisory: a.ID, Outcome: a.Outcome, RowID: a.RowID})
			}
		}
	}
	return out
}

func statusRank(status string) int {
	if i := slices.Index(trackOrder, status); i >= 0 {
		return i
	}
	return len(trackOrder)
}

// worstBand is an entry's worse band of the two sides, ranked as the report ranks severity.
func worstBand(a evidence.AdvisoryTrack) int {
	rank := 0
	for _, band := range []*string{a.BandBefore, a.BandAfter} {
		if band != nil {
			rank = max(rank, displaySeverityRank(*band))
		}
	}
	return rank
}

func compareTracks(a, b evidence.AdvisoryTrack) int {
	return cmp.Or(cmp.Compare(statusRank(a.Status), statusRank(b.Status)), cmp.Compare(worstBand(b), worstBand(a)),
		cmp.Compare(a.Key, b.Key), cmp.Compare(a.Project, b.Project))
}

// sortedTracks orders advisory entries by status, then worst band, then key.
func sortedTracks(list []evidence.AdvisoryTrack) []evidence.AdvisoryTrack {
	out := slices.Clone(list)
	slices.SortStableFunc(out, compareTracks)
	return out
}

// sortedLibraries orders library entries by status, then project and package.
func sortedLibraries(list []evidence.LibraryTrack) []evidence.LibraryTrack {
	out := slices.Clone(list)
	slices.SortStableFunc(out, func(a, b evidence.LibraryTrack) int {
		return cmp.Or(cmp.Compare(statusRank(a.Status), statusRank(b.Status)), cmp.Compare(a.Project, b.Project),
			cmp.Compare(a.Ecosystem, b.Ecosystem), cmp.Compare(a.Package, b.Package))
	})
	return out
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// namedCategory is one graph delta category in name order.
type namedCategory struct {
	Name string
	evidence.Category
}

func categoryList(categories map[string]evidence.Category) []namedCategory {
	var out []namedCategory
	for _, name := range slices.Sorted(maps.Keys(categories)) {
		out = append(out, namedCategory{name, categories[name]})
	}
	return out
}

// unitText names a unit as name@version, with its location and scope.
func unitText(u evidence.UnitRef) string {
	text := u.Name + "@" + u.Version
	if u.Location != nil {
		text += " at " + *u.Location
	}
	return text + " (" + u.Scope + ")"
}

func unitAdvisoryText(a evidence.UnitAdvisory) string {
	text := a.ID + ": " + a.Outcome
	if a.Basis != nil {
		text += " on " + *a.Basis
	}
	if a.SuccessorOnly {
		text += ", on the successor only"
	}
	if len(a.Aliases) > 0 {
		text += " (" + strings.Join(a.Aliases, ", ") + ")"
	}
	return text
}

func libraryAdvisoryText(a evidence.LibraryAdvisory) string {
	return a.Key + ": " + a.Status + ", strength " + optional(a.Strength)
}

// floorText is a unit's runtime floor beside the declared and observed runtimes, or why it has
// none.
func floorText(u evidence.UnitResult) string {
	f := u.RuntimeFloor
	if f == nil {
		return optional(u.RuntimeFloorReason)
	}
	var engines []string
	for _, name := range slices.Sorted(maps.Keys(f.CandidateEngines)) {
		engines = append(engines, name+" "+f.CandidateEngines[name])
	}
	text := f.Controller + " to " + f.CandidateTarget + " needs " + strings.Join(engines, ", ")
	if f.DeclaredRuntime != nil {
		text += "; declared " + f.DeclaredRuntime.Runtime + " " + f.DeclaredRuntime.Value + " (" + f.DeclaredRuntime.Source + ")"
	}
	return text + "; observed " + optional(f.ObservedRuntime) + "; compatibility " + f.Compatibility
}

func versionsText(versions []string) string {
	if len(versions) == 0 {
		return "none"
	}
	return strings.Join(versions, ", ")
}

// roleTitle names a comparison role on the page.
func roleTitle(role string) string {
	switch role {
	case evidence.RoleParentStep:
		return "Parent step: before to parent"
	case evidence.RoleImmediate:
		return "Immediate step: parent to after"
	case evidence.RoleFullStack:
		return "Full stack: before to after"
	}
	return "Before to after"
}
