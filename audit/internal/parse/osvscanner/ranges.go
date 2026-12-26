package osvscanner

import (
	"cmp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// interval is one affected interval of a record's events: from introduced ("0" is unbounded) to
// fixed, or through last_affected, or open.
type interval struct {
	introduced, fixed, last string
}

// dialect is how OSV writes the records of one ecosystem.
type dialect struct {
	ecosystem string // OSV's name
	rangeType string // the type of the ranges that hold versions
	// otherRanges is set when a range of another type, such as GIT, is passed over. Without it, such
	// a range means that the record cannot be written.
	otherRanges bool
	versions    *model.VersionScheme
}

type rangedAdvisory struct {
	model.Advisory
	intervals []interval
	unwritten bool // an event that cannot be written as a range text
	partial   bool // a record says more than its range text
	// covering lists the records whose own range holds the installed version.
	covering []coveringRecord
}

type coveringRecord struct{ id, title string }

// nameCovering names the record that covers the installed version when the primary ID belongs to
// another record: its GitHub page and its title. The IDs, and so the primary ID, stay.
func (a *rangedAdvisory) nameCovering() {
	primary := a.ID()
	var named *coveringRecord
	for i, r := range a.covering {
		if r.id == primary {
			return
		}
		if strings.HasPrefix(r.id, "GHSA-") && (named == nil || r.id < named.id) {
			named = &a.covering[i]
		}
	}
	if named != nil {
		a.URL, a.Title = model.GitHubAdvisoryURL+named.id, cmp.Or(named.title, a.Title)
	}
}

// advisories gives one advisory per OSV group: vulnerabilities that share an ID or alias are
// one advisory whose ranges are joined.
func (d dialect) advisories(f finding) ([]model.Advisory, error) {
	var merged []rangedAdvisory
	for _, v := range f.Vulnerabilities {
		a, err := advisory(f, v)
		if err != nil {
			return nil, err
		}
		a.Title = model.CleanText(v.Summary)
		next := rangedAdvisory{Advisory: a, unwritten: true, partial: true}
		if f.Package.Ecosystem == d.ecosystem {
			// A git dependency is matched by commit; its version has no range.
			next.intervals, next.unwritten = d.intervals(v, f.Package.Name)
			next.partial = !d.rangesDescribe(v, f.Package.Name, next.intervals)
			if !next.unwritten && slices.ContainsFunc(next.intervals, func(i interval) bool { return d.contains(i, f.Package.Version) }) {
				next.covering = []coveringRecord{{id: v.ID, title: a.Title}}
			}
		}
		for i := 0; i < len(merged); {
			if !slices.ContainsFunc(merged[i].IDs, func(id string) bool { return slices.Contains(next.IDs, id) }) {
				i++
				continue
			}
			prior := merged[i]
			merged = slices.Delete(merged, i, i+1)
			next.IDs = model.PythonAdvisoryIDs(append(prior.IDs, next.IDs...)...)
			next.intervals = append(prior.intervals, next.intervals...)
			next.covering = append(prior.covering, next.covering...)
			next.unwritten = prior.unwritten || next.unwritten
			next.partial = prior.partial || next.partial
			// The more severe known severity wins; unknown yields to any known one.
			priorWins := prior.Severity != "unknown" && model.SeverityRank(prior.Severity) > model.SeverityRank(next.Severity)
			if priorWins || next.Severity == "unknown" {
				next.Severity, next.CVSS = prior.Severity, prior.CVSS
			}
			next.Title = cmp.Or(prior.Title, next.Title)
			i = 0
		}
		merged = append(merged, next)
	}
	out := make([]model.Advisory, 0, len(merged))
	for _, a := range merged {
		if !a.unwritten && len(a.intervals) > 0 {
			a.Affected = d.rangeText(a.intervals)
			a.Patched = d.patched(a.intervals, f.Package.Version)
			if !a.partial {
				a.ToolRanges = []model.ToolRange{{Expression: a.Affected}}
			}
		}
		a.nameCovering()
		out = append(out, a.Advisory)
	}
	slices.SortFunc(out, func(a, b model.Advisory) int { return slices.Compare(a.IDs, b.IDs) })
	return out, nil
}

// intervals reads the events of the record for this package, in version order as OSV evaluates
// them. A limit event, a version that is not one of the ecosystem or events that do not pair cannot
// be written.
func (d dialect) intervals(v vulnerability, name string) ([]interval, bool) {
	var out []interval
	for _, a := range v.Affected {
		if a.Package.Ecosystem != d.ecosystem || a.Package.Name != name {
			continue
		}
		for _, r := range a.Ranges {
			if r.Type != d.rangeType && d.otherRanges {
				continue
			}
			if r.Type != d.rangeType || len(r.Events) == 0 {
				return nil, true
			}
			var open *interval
			for _, e := range d.sortedEvents(r.Events) {
				switch {
				case e.Introduced != "" && e.Fixed == "" && e.LastAffected == "" && e.Limit == "" && open == nil:
					if e.Introduced != "0" && !d.versions.Valid(e.Introduced) {
						return nil, true
					}
					open = &interval{introduced: e.Introduced}
				case e.Fixed != "" && e.Introduced == "" && e.LastAffected == "" && e.Limit == "" && open != nil:
					open.fixed = e.Fixed
				case e.LastAffected != "" && e.Introduced == "" && e.Fixed == "" && e.Limit == "" && open != nil:
					open.last = e.LastAffected
				default:
					return nil, true
				}
				if open.fixed != "" || open.last != "" {
					end := cmp.Or(open.fixed, open.last)
					if !d.versions.Valid(end) || open.introduced != "0" && d.versions.Compare(open.introduced, end) > 0 {
						return nil, true
					}
					out = append(out, *open)
					open = nil
				}
			}
			if open != nil {
				out = append(out, *open)
			}
		}
	}
	return out, false
}

// rangesDescribe reports whether the record names the package, every entry for it has a range and
// the intervals hold every version that an entry lists.
func (d dialect) rangesDescribe(v vulnerability, name string, intervals []interval) bool {
	named := false
	for _, a := range v.Affected {
		if a.Package.Ecosystem != d.ecosystem || a.Package.Name != name {
			continue
		}
		named = true
		if len(a.Ranges) == 0 || slices.ContainsFunc(a.Versions, func(version string) bool {
			return !d.versions.Valid(version) || !slices.ContainsFunc(intervals, func(i interval) bool { return d.contains(i, version) })
		}) {
			return false
		}
	}
	return named
}

func (d dialect) contains(i interval, version string) bool {
	return (i.introduced == "0" || d.versions.Compare(version, i.introduced) >= 0) &&
		(i.fixed == "" || d.versions.Compare(version, i.fixed) < 0) &&
		(i.last == "" || d.versions.Compare(version, i.last) <= 0)
}

// sortedEvents orders events by version, an introduced "0" first. OSV does not require
// a record to list them in order; events at one version keep their written order.
func (d dialect) sortedEvents(events []event) []event {
	at := func(e event) string {
		if e.Introduced == "0" {
			return ""
		}
		return cmp.Or(e.Introduced, e.Fixed, e.LastAffected, e.Limit)
	}
	out := slices.Clone(events)
	slices.SortStableFunc(out, func(a, b event) int {
		x, y := at(a), at(b)
		switch {
		case x == y:
			return 0
		case x == "":
			return -1
		case y == "":
			return 1
		}
		return d.versions.Compare(x, y)
	})
	return out
}

// rangeText writes intervals as npm writes a range, ">=introduced <fixed" joined with " || ".
func (d dialect) rangeText(intervals []interval) string {
	intervals = slices.Clone(intervals)
	start := func(i interval) string {
		if i.introduced == "0" {
			return "0.0.0"
		}
		return i.introduced
	}
	slices.SortFunc(intervals, func(a, b interval) int {
		return cmp.Or(d.versions.Compare(start(a), start(b)), d.versions.Compare(a.fixed, b.fixed), d.versions.Compare(a.last, b.last))
	})
	var parts []string
	for _, i := range intervals {
		var terms []string
		if i.introduced != "0" {
			terms = append(terms, ">="+i.introduced)
		}
		switch {
		case i.fixed != "":
			terms = append(terms, "<"+i.fixed)
		case i.last != "":
			terms = append(terms, "<="+i.last)
		}
		if len(terms) == 0 {
			terms = append(terms, ">=0.0.0")
		}
		parts = append(parts, strings.Join(terms, " "))
	}
	return strings.Join(slices.Compact(parts), " || ")
}

// patched is ">=fixed" for the intervals that contain the locked version, the highest when
// several do, and empty when one of them has no fixed event. It is the lower bound D-6 defines,
// not the set of safe versions: a later interval may still be affected, so a fix is chosen
// against affected, never against patched alone.
func (d dialect) patched(intervals []interval, version string) string {
	target := ""
	for _, i := range intervals {
		if i.introduced != "0" && d.versions.Compare(version, i.introduced) < 0 {
			continue
		}
		switch {
		case i.fixed != "":
			if d.versions.Compare(version, i.fixed) >= 0 {
				continue
			}
			if target == "" || d.versions.Compare(i.fixed, target) > 0 {
				target = i.fixed
			}
		case i.last != "" && d.versions.Compare(version, i.last) > 0:
			continue
		default:
			return ""
		}
	}
	if target == "" {
		return ""
	}
	return ">=" + target
}
