package osvscanner

import (
	"cmp"
	"errors"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// NPMPackage is one row of OSV-Scanner's output for a Node lockfile scanned with --all-packages.
// A git dependency is a GIT row named by its repository URL and carrying its commit.
type NPMPackage struct {
	Name, Version, Ecosystem string
	Commit                   string
	Advisories               []model.Advisory // empty for a row without vulnerabilities
}

// ReadNPM reads OSV-Scanner JSON for one Node lockfile: every row, for the cross-check against
// the lockfile, and the advisories of each vulnerable row. Only a vulnerable row becomes a
// record, so only a vulnerable row must be a valid npm package with a semantic version, or a git
// dependency with its commit.
func ReadNPM(raw []byte) ([]NPMPackage, error) {
	found, ok := results(raw)
	if !ok {
		return nil, errors.New("invalid OSV-Scanner JSON: expected results for one Node lockfile")
	}
	rows := []NPMPackage{}
	records := map[string][]model.Advisory{}
	for _, result := range found {
		if result.Source.Type != "lockfile" || result.Packages == nil {
			return nil, errors.New("invalid OSV-Scanner lockfile result")
		}
		for _, f := range result.Packages {
			p := f.Package
			row := NPMPackage{Name: p.Name, Version: p.Version, Ecosystem: p.Ecosystem, Commit: p.Commit}
			if len(f.Vulnerabilities) > 0 {
				switch {
				case p.Ecosystem == "npm" && yarnlock.ValidName(p.Name) && model.IsVersion(p.Version):
				case p.Ecosystem == "GIT" && yarnlock.ValidCommit(p.Commit):
				default:
					return nil, errors.New("invalid OSV-Scanner npm package record")
				}
				advisories, err := npmAdvisories(f)
				if err != nil {
					return nil, err
				}
				row.Advisories = advisories
			}
			rows = append(rows, row)
			records[p.Name] = append(records[p.Name], row.Advisories...)
		}
	}
	for _, row := range rows {
		model.JoinToolRanges(row.Advisories, records[row.Name])
	}
	return rows, nil
}

// interval is one affected interval of SEMVER events: from introduced ("0" is unbounded) to
// fixed, or through last_affected, or open.
type interval struct {
	introduced, fixed, last string
}

type npmAdvisory struct {
	model.Advisory
	intervals []interval
	unwritten bool // an event that cannot be written as an npm range
	partial   bool // a record says more than its npm range
	// covering lists the records whose own range holds the installed version.
	covering []coveringRecord
}

type coveringRecord struct{ id, title string }

// nameCovering names the record that covers the installed version when the primary ID belongs to
// another record: its GitHub page and its title. The IDs, and so the primary ID, stay.
func (a *npmAdvisory) nameCovering() {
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

// npmAdvisories gives one advisory per OSV group: vulnerabilities that share an ID or alias are
// one advisory whose ranges are joined.
func npmAdvisories(f finding) ([]model.Advisory, error) {
	var merged []npmAdvisory
	for _, v := range f.Vulnerabilities {
		a, err := advisory(f, v)
		if err != nil {
			return nil, err
		}
		a.Title = model.CleanText(v.Summary)
		next := npmAdvisory{Advisory: a, unwritten: true, partial: true}
		if f.Package.Ecosystem == "npm" {
			// A git dependency is matched by commit; its version has no npm range.
			next.intervals, next.unwritten = semverIntervals(v, f.Package.Name)
			next.partial = !rangesDescribe(v, f.Package.Name, next.intervals)
			if !next.unwritten && slices.ContainsFunc(next.intervals, func(i interval) bool { return i.contains(f.Package.Version) }) {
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
			a.Affected = npmRange(a.intervals)
			a.Patched = patched(a.intervals, f.Package.Version)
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

// semverIntervals reads the SEMVER events of the record for this package, in version order as
// OSV evaluates them. Any other range type, a limit event, a version that is not semantic or
// events that do not pair cannot be written.
func semverIntervals(v vulnerability, name string) ([]interval, bool) {
	var out []interval
	for _, a := range v.Affected {
		if a.Package.Ecosystem != "npm" || a.Package.Name != name {
			continue
		}
		for _, r := range a.Ranges {
			if r.Type != "SEMVER" || len(r.Events) == 0 {
				return nil, true
			}
			var open *interval
			for _, e := range sortedEvents(r.Events) {
				switch {
				case e.Introduced != "" && e.Fixed == "" && e.LastAffected == "" && e.Limit == "" && open == nil:
					if e.Introduced != "0" && !model.IsVersion(e.Introduced) {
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
					if !model.IsVersion(end) || open.introduced != "0" && model.CompareVersions(open.introduced, end) > 0 {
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
func rangesDescribe(v vulnerability, name string, intervals []interval) bool {
	named := false
	for _, a := range v.Affected {
		if a.Package.Ecosystem != "npm" || a.Package.Name != name {
			continue
		}
		named = true
		if len(a.Ranges) == 0 || slices.ContainsFunc(a.Versions, func(version string) bool {
			return !model.IsVersion(version) || !slices.ContainsFunc(intervals, func(i interval) bool { return i.contains(version) })
		}) {
			return false
		}
	}
	return named
}

func (i interval) contains(version string) bool {
	return (i.introduced == "0" || model.CompareVersions(version, i.introduced) >= 0) &&
		(i.fixed == "" || model.CompareVersions(version, i.fixed) < 0) &&
		(i.last == "" || model.CompareVersions(version, i.last) <= 0)
}

// sortedEvents orders SEMVER events by version, an introduced "0" first. OSV does not require
// a record to list them in order; events at one version keep their written order.
func sortedEvents(events []event) []event {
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
		return model.CompareVersions(x, y)
	})
	return out
}

// npmRange writes intervals as an npm range, ">=introduced <fixed" joined with " || ".
func npmRange(intervals []interval) string {
	intervals = slices.Clone(intervals)
	start := func(i interval) string {
		if i.introduced == "0" {
			return "0.0.0"
		}
		return i.introduced
	}
	slices.SortFunc(intervals, func(a, b interval) int {
		return cmp.Or(model.CompareVersions(start(a), start(b)), model.CompareVersions(a.fixed, b.fixed), model.CompareVersions(a.last, b.last))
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
func patched(intervals []interval, version string) string {
	target := ""
	for _, i := range intervals {
		if i.introduced != "0" && model.CompareVersions(version, i.introduced) < 0 {
			continue
		}
		switch {
		case i.fixed != "":
			if model.CompareVersions(version, i.fixed) >= 0 {
				continue
			}
			if target == "" || model.CompareVersions(i.fixed, target) > 0 {
				target = i.fixed
			}
		case i.last != "" && model.CompareVersions(version, i.last) > 0:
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
