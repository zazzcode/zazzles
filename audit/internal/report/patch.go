package report

import (
	"fmt"
	"html/template"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/evidence"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
)

// patchView is an advisory block's "Affected and fixed versions": one line per source that states a range
// or fixed version, and warnings that are never collapsed.
type patchView struct {
	Sources  []template.HTML
	Warnings []template.HTML
	Copies   capped[template.HTML]
	Fallback []template.HTML
}

// fixedVersions are the fixed versions each source states, by package for the advisory
// database and the audit tool.
type fixedVersions struct {
	database map[string][]string
	tool     map[string][]string
	nvd      []string
	// ranges are the affected ranges each package's sources state.
	ranges map[string][]affectedRange
}

// affectedRange is one stated affected range: an advisory database segment, or the audit
// tool's range expression.
type affectedRange struct {
	text                            string
	introduced, fixed, lastAffected string
	tool                            string
}

// toolRangeMatcher reads the range that an audit tool writes, or is nil for an ecosystem without a
// reader. npm's reader also reads those of pip-audit and Composer. The list is here and not in the
// ecosystem table, because the reader is in a package that imports model.
func toolRangeMatcher(ecosystem string) model.RangeMatcher {
	switch {
	case model.NPMPackages(ecosystem) || ecosystem == "python" || ecosystem == "php":
		return npm.MatchRange
	case model.VersionsOf(ecosystem) == model.MavenVersions:
		return model.MavenMatchRange
	}
	return nil
}

// contains reports whether a version is inside the range, and whether that could be decided.
func (r affectedRange) contains(ecosystem, version string) (inside, known bool) {
	if r.tool != "" {
		if match := toolRangeMatcher(ecosystem); match != nil {
			return match(version, r.tool)
		}
		return false, false
	}
	versions := model.VersionsOf(ecosystem)
	if versions == nil {
		return false, false
	}
	if r.introduced != "" && r.introduced != "0" && versions.Compare(version, r.introduced) < 0 {
		return false, true
	}
	switch {
	case r.fixed != "":
		return versions.Compare(version, r.fixed) < 0, true
	case r.lastAffected != "":
		return versions.Compare(version, r.lastAffected) <= 0, true
	}
	return true, true
}

// segments splits an OSV range into one affected range per introduced version.
func segments(r model.OSVRange) []affectedRange {
	var out []affectedRange
	var current *affectedRange
	flush := func() {
		if current != nil {
			out = append(out, *current)
			current = nil
		}
	}
	for _, e := range r.Events {
		switch {
		case e.Introduced != "":
			flush()
			current = &affectedRange{introduced: e.Introduced}
		case e.Fixed != "" || e.LastAffected != "":
			if current == nil {
				current = &affectedRange{}
			}
			current.fixed, current.lastAffected = e.Fixed, e.LastAffected
			flush()
		}
	}
	flush()
	for i := range out {
		text := ""
		if out[i].introduced != "" && out[i].introduced != "0" {
			text = ">=" + out[i].introduced
		}
		switch {
		case out[i].fixed != "":
			text = strings.TrimSpace(text + " <" + out[i].fixed)
		case out[i].lastAffected != "":
			text = strings.TrimSpace(text + " <=" + out[i].lastAffected)
		}
		out[i].text = text
	}
	return out
}

// endsBefore finds the release before which a range ends: 5.14.2 in <5.14.2, and none in <=5.14.2.
var endsBefore = regexp.MustCompile(`<\s*v?([0-9][0-9A-Za-z.+\-]*)`)

// namesFixed reports whether a source names a release with the fix: as such, or as the end of a range. The
// end of one range that is the start of the next is no fix.
func (v fixedVersions) namesFixed(ecosystem, name string) bool {
	if len(v.forPackage(name)) > 0 {
		return true
	}
	for _, r := range v.ranges[name] {
		for _, end := range endsBefore.FindAllStringSubmatch(r.tool, -1) {
			if !slices.ContainsFunc(v.ranges[name], func(r affectedRange) bool {
				inside, known := r.contains(ecosystem, end[1])
				return known && inside
			}) {
				return true
			}
		}
	}
	return false
}

// fixedReleases says how many advisories of a library name a fixed release, from the statements that each
// advisory shows.
func fixedReleases(ecosystem string, l model.Library) string {
	named := 0
	for _, a := range l.Advisories {
		if _, v := patchSources([]occurrence{{ecosystem: ecosystem, library: l, advisory: a}}); v.namesFixed(ecosystem, l.Name) {
			named++
		}
	}
	all := len(l.Advisories)
	switch {
	case named == 0:
		return "No advisory names a fixed release"
	case all == 1:
		return "1 of 1 advisory names a fixed release"
	case named == 1:
		return fmt.Sprintf("1 of %d advisories names a fixed release", all)
	}
	return fmt.Sprintf("%d of %d advisories name a fixed release", named, all)
}

func (v fixedVersions) forPackage(name string) []string {
	out := slices.Clone(v.database[name])
	if len(out) == 0 {
		out = append(out, v.tool[name]...)
	}
	return append(out, v.nvd...)
}

var patchedVersion = regexp.MustCompile(`>=\s*v?([0-9][0-9A-Za-z.+\-]*)`)

// rangeText words an OSV range as comparator sets, one per introduced version.
func rangeText(r model.OSVRange) []string {
	var out []string
	current := ""
	for _, e := range r.Events {
		switch {
		case e.Introduced != "":
			if current != "" {
				out = append(out, current)
			}
			current = ""
			if e.Introduced != "0" {
				current = ">=" + e.Introduced
			}
		case e.Fixed != "":
			out = append(out, strings.TrimSpace(current+" <"+e.Fixed))
			current = ""
		case e.LastAffected != "":
			out = append(out, strings.TrimSpace(current+" <="+e.LastAffected))
			current = ""
		}
	}
	if current != "" {
		out = append(out, current)
	}
	return out
}

// patchSources collects each source's statement over every occurrence of the advisory: the
// advisory database's ranges per package, the audit tool's range where the advisory database
// states none or no fixed version, and NVD's fixed release per CVE.
func patchSources(occurrences []occurrence) ([]template.HTML, fixedVersions) {
	v := fixedVersions{database: map[string][]string{}, tool: map[string][]string{}, ranges: map[string][]affectedRange{}}
	var lines []template.HTML
	ranges := map[string][]string{}
	var packages []string
	nvd := map[string]string{}
	var cves []string
	for _, o := range occurrences {
		e := o.advisory.Enrichment
		if e != nil && e.OSV != nil {
			for _, affected := range e.OSV.Affected {
				if !slices.Contains(packages, affected.Package) {
					packages = append(packages, affected.Package)
				}
				for _, r := range affected.Ranges {
					for _, seg := range segments(r) {
						if !slices.ContainsFunc(v.ranges[affected.Package], func(x affectedRange) bool { return x.text == seg.text }) {
							v.ranges[affected.Package] = append(v.ranges[affected.Package], seg)
						}
					}
					for _, text := range rangeText(r) {
						if !slices.Contains(ranges[affected.Package], text) {
							ranges[affected.Package] = append(ranges[affected.Package], text)
						}
					}
					for _, ev := range r.Events {
						if ev.Fixed != "" && !slices.Contains(v.database[affected.Package], ev.Fixed) {
							v.database[affected.Package] = append(v.database[affected.Package], ev.Fixed)
						}
					}
				}
			}
		}
		if e != nil {
			for _, n := range e.NVD {
				if n.FixedRelease != nil && n.FixedRelease.Version != "" {
					if _, ok := nvd[n.CVE]; !ok {
						cves = append(cves, n.CVE)
					}
					nvd[n.CVE] = n.FixedRelease.Version
				}
			}
		}
	}
	for _, name := range packages {
		var m markup
		m.text("Advisory database")
		if len(packages) > 1 {
			m.text(" (").code(name).text(")")
		}
		m.text(": affected ")
		codes(&m, ranges[name])
		if fixed := v.database[name]; len(fixed) > 0 {
			m.text("; first fixed ")
			codes(&m, fixed)
		}
		lines = append(lines, m.html())
	}
	// The audit tool's statement, where the advisory database states none or names no fixed version
	// that the tool names, is one line per package. When a package's locked versions carry different statements for the advisory, as
	// one npm, pnpm or Yarn lock's versions can (OSV-Scanner's patched range is per locked version),
	// each statement gets its line naming the versions it is for.
	statements := map[string][]*toolStatement{}
	var toolPackages []string
	for _, o := range occurrences {
		a, name := o.advisory, o.library.Name
		names := a.Patched != "" || len(a.FixVersions) > 0
		if len(v.database[name]) > 0 || len(ranges[name]) > 0 && !names || a.Affected == "" && !names {
			continue
		}
		if _, seen := statements[name]; !seen {
			toolPackages = append(toolPackages, name)
		}
		i := slices.IndexFunc(statements[name], func(s *toolStatement) bool {
			return s.publisher == (a.Source == model.SourcePublisher) && s.affected == a.Affected && s.patched == a.Patched && slices.Equal(s.fixVersions, a.FixVersions)
		})
		if i < 0 {
			statements[name] = append(statements[name], &toolStatement{affected: a.Affected, patched: a.Patched, fixVersions: a.FixVersions,
				publisher: a.Source == model.SourcePublisher})
			i = len(statements[name]) - 1
		}
		if s := statements[name][i]; !slices.Contains(s.versions, o.library.Version) {
			s.versions = append(s.versions, o.library.Version)
		}
	}
	for _, name := range toolPackages {
		each := len(statements[name]) > 1
		v.tool[name] = []string{}
		for _, s := range statements[name] {
			for _, fixed := range s.fixed() {
				if !slices.Contains(v.tool[name], fixed) {
					v.tool[name] = append(v.tool[name], fixed)
				}
			}
			if s.affected != "" && !slices.ContainsFunc(v.ranges[name], func(r affectedRange) bool { return r.tool == s.affected }) {
				v.ranges[name] = append(v.ranges[name], affectedRange{text: model.CleanTextUnbounded(s.affected), tool: s.affected})
			}
			var m markup
			if s.publisher {
				m.text("Publisher (")
			} else {
				m.text("Audit tool (")
			}
			if each {
				versions := make([]string, len(s.versions))
				for i, version := range s.versions {
					versions[i] = name + " " + version
				}
				codes(&m, versions)
			} else {
				m.code(name)
			}
			m.text(")")
			// A range without its end says something else, so neither text is cut.
			if s.affected != "" {
				m.text(": affected ").code(model.CleanTextUnbounded(s.affected))
			}
			if s.patched != "" {
				m.text("; patched ").code(model.CleanTextUnbounded(s.patched))
			}
			if len(s.fixVersions) > 0 {
				m.text("; fixed in ")
				codes(&m, s.fixVersions)
			}
			lines = append(lines, m.html())
		}
	}
	for _, cve := range cves {
		var m markup
		m.text("NVD ").code(cve).text(": fixed release ").code(nvd[cve])
		lines = append(lines, m.html())
		if !slices.Contains(v.nvd, nvd[cve]) {
			v.nvd = append(v.nvd, nvd[cve])
		}
	}
	return lines, v
}

// toolStatement is one statement of the audit tool, or of the package's publisher, of an advisory
// for a package, and the locked versions of the package it was made for.
type toolStatement struct {
	publisher         bool
	affected, patched string
	fixVersions       []string
	versions          []string
}

// fixed lists the statement's fixed versions: the record's, then each lower bound its patched
// range states.
func (s toolStatement) fixed() []string {
	out := slices.Clone(s.fixVersions)
	for _, m := range patchedVersion.FindAllStringSubmatch(s.patched, -1) {
		out = append(out, m[1])
	}
	return out
}

func codes(m *markup, values []string) {
	for i, value := range values {
		if i > 0 {
			m.text(", ")
		}
		m.code(value)
	}
}

// disagreements compares the fixed versions of an advisory apart for each version scheme, because
// projects of two ecosystems can share the advisory. The order of the projects does not matter.
func disagreements(occurrences []occurrence) []template.HTML {
	var out []template.HTML
	var done []*model.VersionScheme
	for _, row := range model.Ecosystems() {
		if row.Versions == nil || slices.Contains(done, row.Versions) {
			continue
		}
		done = append(done, row.Versions)
		_, fixed := patchSources(slices.DeleteFunc(slices.Clone(occurrences), func(o occurrence) bool {
			return model.VersionsOf(o.ecosystem) != row.Versions
		}))
		for _, warning := range disagreement(row.Versions, fixed) {
			if !slices.Contains(out, warning) {
				out = append(out, warning)
			}
		}
	}
	return out
}

// disagreement is the warning when NVD names a fixed version the advisory database does not.
func disagreement(versions *model.VersionScheme, v fixedVersions) []template.HTML {
	var database []string
	for _, fixed := range v.database {
		database = append(database, fixed...)
	}
	disagreeing, stated := evidence.DisagreeingFixes(versions, database, v.nvd)
	var out []template.HTML
	for _, fixed := range disagreeing {
		var m markup
		m.text("Sources disagree: NVD fixes in ").code(fixed).text(", the advisory database in ")
		codes(&m, stated)
		m.text(".")
		out = append(out, m.html())
	}
	return out
}

// applicableFixed is the stated fixed version for an installed version: the lowest fixed
// version above it, which is the fix of the line it is in.
func applicableFixed(versions *model.VersionScheme, fixed []string, installed string) string {
	best := ""
	for _, f := range fixed {
		if versions.Compare(f, installed) > 0 && (best == "" || versions.Compare(f, best) < 0) {
			best = f
		}
	}
	return best
}

// confirmations words one line per affected copy of the advisory, from the in-memory
// placement: the version the plan installs at the copy's location and whether it is outside
// every stated affected range. A version inside one is a warning.
func confirmations(copies []digest.CopyState, v fixedVersions) (lines, warnings []template.HTML) {
	for _, c := range copies {
		var m markup
		m.code(c.Name + " " + c.Version).text(" at ").code(c.Location).text(": ")
		switch {
		case c.ClearedBy == "":
			m.text("left open (").code(c.Reason).text(")")
		case c.Target == "":
			m.text("cleared by ").code(c.ClearedBy).text("; version not predicted")
		default:
			m.text("plan installs ").code(c.Target)
			if warn := targetStatement(&m, c, v); warn {
				warnings = append(warnings, m.html())
				continue
			}
		}
		lines = append(lines, m.html())
	}
	return lines, warnings
}

// Rule: a target is called fixed only when it is outside every affected range the sources state
// for its package, naming the fixed version of the line it is on (the highest range fix at or
// below it). A target inside a range is a warning. Without any stated range the stated fixed
// version of the copy's line is compared. Nothing is said about a version that Audit cannot order.
func targetStatement(m *markup, c digest.CopyState, v fixedVersions) (warning bool) {
	versions := model.VersionsOf(c.Ecosystem)
	if versions == nil {
		return false
	}
	ranges := v.ranges[c.Name]
	decided := len(ranges) > 0
	for _, r := range ranges {
		inside, known := r.contains(c.Ecosystem, c.Target)
		if known && inside {
			m.text(", inside the affected range ").code(r.text)
			return true
		}
		decided = decided && known
	}
	if decided {
		m.text(", outside every affected range")
		line := ""
		for _, r := range ranges {
			for _, fixed := range append([]string{r.fixed}, v.tool[c.Name]...) {
				if fixed != "" && versions.Compare(fixed, c.Target) <= 0 && (line == "" || versions.Compare(fixed, line) > 0) {
					line = fixed
				}
			}
		}
		if line != "" {
			m.text("; at or above the fixed version ").code(line)
		}
		return false
	}
	fixed := applicableFixed(versions, v.forPackage(c.Name), c.Version)
	switch {
	case fixed == "":
		m.text("; no affected range or fixed version stated")
	case versions.Compare(c.Target, fixed) >= 0:
		m.text("; no affected range stated, at or above the fixed version ").code(fixed)
	default:
		m.text(", below the fixed version ").code(fixed)
		return true
	}
	return false
}

// recordFallback lists, for each record that names the advisory, its capped lists of cleared
// and left copies and the query that lists them whole.
func recordFallback(records []digest.Record, id string) []template.HTML {
	var out []template.HTML
	for _, r := range records {
		if r.Advisories == nil || !slices.Contains(r.Advisories.IDs, id) || r.Kind == digest.KindSet {
			continue
		}
		var m markup
		m.code(digest.CodeText(r.ID)).text(": ")
		refList(&m, "clears", r.Clears)
		if r.Leaves != nil && r.Leaves.Copies > 0 {
			m.text("; leaves ")
			codes(&m, r.Leaves.Refs)
			if r.Leaves.More > 0 {
				m.text(" and " + strconv.Itoa(r.Leaves.More) + " more")
			}
		}
		m.text("; ").code("audit query dep " + digest.CodeText(r.ID))
		replayHint(&m)
		out = append(out, m.html())
	}
	return out
}

func refList(m *markup, verb string, c *digest.Cleared) {
	if c == nil || len(c.Refs) == 0 {
		m.text(verb + " none")
		return
	}
	m.text(verb + " ")
	codes(m, c.Refs)
	if c.More > 0 {
		m.text(" and " + strconv.Itoa(c.More) + " more")
	}
}
