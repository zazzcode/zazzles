package report

import (
	"html/template"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// patchView is an advisory block's "Version to patch": one line per source that states a range
// or fixed version, warnings that are never collapsed, and one confirmation line per affected
// copy, or the records' capped lists when the placement disagrees with them.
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
// states none, and NVD's fixed release per CVE.
func patchSources(occurrences []occurrence) ([]template.HTML, fixedVersions) {
	v := fixedVersions{database: map[string][]string{}, tool: map[string][]string{}}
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
	for _, o := range occurrences {
		a, name := o.advisory, o.library.Name
		if len(v.database[name]) > 0 || len(ranges[name]) > 0 || v.tool[name] != nil || a.Affected == "" && a.Patched == "" {
			continue
		}
		fixed := slices.Clone(a.FixVersions)
		for _, m := range patchedVersion.FindAllStringSubmatch(a.Patched, -1) {
			fixed = append(fixed, m[1])
		}
		v.tool[name] = append([]string{}, fixed...)
		var m markup
		m.text("Audit tool (").code(name).text(")")
		if a.Affected != "" {
			m.text(": affected ").code(model.CleanText(a.Affected))
		}
		if a.Patched != "" {
			m.text("; patched ").code(model.CleanText(a.Patched))
		}
		lines = append(lines, m.html())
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

func codes(m *markup, values []string) {
	for i, value := range values {
		if i > 0 {
			m.text(", ")
		}
		m.code(value)
	}
}

// disagreement is the warning when NVD names a fixed version the advisory database does not.
func disagreement(v fixedVersions) []template.HTML {
	var database []string
	for _, fixed := range v.database {
		database = append(database, fixed...)
	}
	if len(database) == 0 {
		return nil
	}
	var out []template.HTML
	for _, fixed := range v.nvd {
		if !slices.ContainsFunc(database, func(d string) bool { return model.CompareVersions(d, fixed) == 0 }) {
			var m markup
			m.text("Sources disagree: NVD fixes in ").code(fixed).text(", the advisory database in ")
			slices.SortFunc(database, model.CompareVersions)
			codes(&m, slices.Compact(database))
			m.text(".")
			out = append(out, m.html())
		}
	}
	return out
}

// applicableFixed is the stated fixed version for an installed version: the lowest fixed
// version above it, which is the fix of the line it is in.
func applicableFixed(fixed []string, installed string) string {
	best := ""
	for _, f := range fixed {
		if model.CompareVersions(f, installed) > 0 && (best == "" || model.CompareVersions(f, best) < 0) {
			best = f
		}
	}
	return best
}

// confirmations words one line per affected copy of the advisory, from the in-memory
// placement: the version the plan installs at the copy's location and whether it is at or above
// the stated fixed version of the copy's line. A version below it is a warning.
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
			fixed := applicableFixed(v.forPackage(c.Name), c.Version)
			switch {
			case fixed == "":
				m.text("; no fixed version stated")
			case model.CompareVersions(c.Target, fixed) >= 0:
				m.text(", at or above the fixed version ").code(fixed)
			default:
				m.text(", below the fixed version ").code(fixed)
				warnings = append(warnings, m.html())
				continue
			}
		}
		lines = append(lines, m.html())
	}
	return lines, warnings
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
		m.code(r.ID).text(": ")
		refList(&m, "clears", r.Clears)
		if r.Leaves != nil && r.Leaves.Copies > 0 {
			m.text("; leaves ")
			codes(&m, r.Leaves.Refs)
			if r.Leaves.More > 0 {
				m.text(" and " + strconv.Itoa(r.Leaves.More) + " more")
			}
		}
		m.text("; ").code("audit query dep " + r.ID)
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
