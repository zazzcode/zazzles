package report

import (
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// occurrence is one library an advisory affects.
type occurrence struct {
	project   int
	ecosystem string
	library   model.Library
	advisory  model.Advisory
}

// libraryRef links an advisory block to a library row.
type libraryRef struct{ Anchor, Label string }

// advisoryBlock is one advisory's detail, rendered once under its primary ID with the items of
// "Report: advisory content" in order.
type advisoryBlock struct {
	Instances          []*installation
	Covered, Remaining int
	// Judged counts the instances of the projects that the report plans itself.
	Judged     int
	ID, Anchor string
	// Shown is the ID a reader sees (Advisory.ShownID); ID finds the advisory in the other files.
	Shown       string
	Aliases     []string
	Title, Band string
	Score       string
	Exploited   bool
	EPSS        string
	Description string
	CWEs        []string
	Functions   []string
	Patch       patchView
	Libraries   []libraryRef
	Links       []adviceLink
	Sources     string
	Publisher   *publisherMark
}

// libraryAnchor is a library row's element ID: project, name, version and scope.
func libraryAnchor(project int, l model.Library) string {
	return anchor(fmt.Sprintf("lib-%d-", project), l.Name+"@"+l.Version+"@"+l.Scope)
}

// advisoryAnchor is an advisory block's element ID.
func advisoryAnchor(id string) string { return anchor("adv-", id) }

// advisoryBlocks builds one block per primary advisory ID, in first-seen order over the
// projects' libraries.
func advisoryBlocks(f model.Findings, d *Digest) []advisoryBlock {
	var order []string
	seen := map[string][]occurrence{}
	for i, p := range f.Projects {
		for _, l := range p.Libraries {
			for _, a := range l.Advisories {
				id := a.ID()
				if id == "" {
					continue
				}
				if _, ok := seen[id]; !ok {
					order = append(order, id)
				}
				seen[id] = append(seen[id], occurrence{project: i, ecosystem: p.Ecosystem, library: l, advisory: a})
			}
		}
	}
	blocks := make([]advisoryBlock, 0, len(order))
	for _, id := range order {
		blocks = append(blocks, newAdvisoryBlock(id, seen[id], d))
	}
	return blocks
}

func newAdvisoryBlock(id string, occurrences []occurrence, d *Digest) advisoryBlock {
	a := occurrences[0].advisory
	for _, o := range occurrences {
		if o.advisory.Enrichment != nil {
			a = o.advisory
			break
		}
	}
	b := advisoryBlock{ID: id, Shown: a.ShownID(), Anchor: advisoryAnchor(id), Title: model.CleanText(a.Title), Band: reportBand(a), Score: scoreText(a)}
	if b.Title == "" {
		b.Title = b.Shown
	}
	for _, alias := range append(slices.Clone(a.IDs), aliases(a)...) {
		if alias != b.Shown && !slices.Contains(b.Aliases, alias) {
			b.Aliases = append(b.Aliases, alias)
		}
	}
	cves := advisoryCVEs(a)
	if e := a.Enrichment; e != nil {
		b.Exploited = slices.ContainsFunc(e.KEV, func(k model.KEVEntry) bool { return k.Listed })
		top := -1.0
		for _, s := range e.EPSS {
			top = max(top, s.Score)
		}
		if top >= 0 {
			b.EPSS = percent(top)
		}
		b.Description = describe(b.Title, osvText(e), nvdText(e, cves))
		b.Functions = namedFunctions(e)
		b.Sources = sourceStatusLine(e.Status)
	}
	b.CWEs = weaknesses(a)
	sources, fixed := patchSources(occurrences)
	b.Patch.Sources = sources
	b.Patch.Warnings = disagreements(occurrences)
	if d != nil {
		if d.Mismatch {
			b.Patch.Fallback = recordFallback(d.Records, id)
		} else {
			var copies []digest.CopyState
			for _, c := range d.Copies {
				if slices.Contains(c.Advisories, id) {
					copies = append(copies, c)
				}
			}
			// Locations and clearing steps already live in the linked installation
			// records. Avoid repeating every path when there is no version to compare.
			if len(copies) > 1 && !slices.ContainsFunc(copies, func(c digest.CopyState) bool { return c.Target != "" || c.ClearedBy == "" }) {
				copies = nil
			}
			lines, warnings := confirmations(copies, fixed)
			b.Patch.Copies = capList(lines)
			b.Patch.Warnings = append(b.Patch.Warnings, warnings...)
		}
	}
	for _, o := range occurrences {
		ref := libraryRef{Anchor: libraryAnchor(o.project, o.library), Label: model.CleanText(o.library.Name) + " " + o.library.Version}
		if !slices.Contains(b.Libraries, ref) {
			b.Libraries = append(b.Libraries, ref)
		}
	}
	b.Links = advisoryLinks(a, cves)
	b.Publisher = markOf(occurrences)
	return b
}

func aliases(a model.Advisory) []string {
	if a.Enrichment == nil {
		return nil
	}
	return a.Enrichment.Aliases
}

// scoreText is the CVSS score with its source and version: the ordering score, else the
// tool's.
func scoreText(a model.Advisory) string {
	if o := a.Ordering; o != nil && o.Score != nil {
		return fmt.Sprintf("CVSS %g (%s)", *o.Score, statusLabel(o.Source))
	}
	if c := a.CVSS; c != nil && c.Score > 0 {
		version := "tool"
		if v, _, ok := strings.Cut(c.Vector, "/"); ok && strings.HasPrefix(v, "CVSS:") {
			version += " cvss " + strings.TrimPrefix(v, "CVSS:")
		}
		return fmt.Sprintf("CVSS %g (%s)", c.Score, version)
	}
	return ""
}

func osvText(e *model.Enrichment) string {
	if e.OSV != nil && e.OSV.Mechanism != nil {
		return e.OSV.Mechanism.Text
	}
	return ""
}

// nvdText is the NVD description of the first CVE in alias order that has one.
func nvdText(e *model.Enrichment, cves []string) string {
	for _, cve := range cves {
		for _, n := range e.NVD {
			if n.CVE == cve && n.Mechanism != nil && strings.TrimSpace(n.Mechanism.Text) != "" {
				return n.Mechanism.Text
			}
		}
	}
	return ""
}

// weaknesses lists the CWE IDs from the tool, the advisory database and NVD, in that order.
func weaknesses(a model.Advisory) []string {
	ids := slices.Clone(a.CWE)
	if e := a.Enrichment; e != nil {
		if e.OSV != nil {
			ids = append(ids, e.OSV.CWE...)
		}
		for _, n := range e.NVD {
			ids = append(ids, n.CWE...)
		}
	}
	var out []string
	for _, id := range ids {
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// answered lists the source states that count as an answer.
var answered = map[string]bool{"": true, "fetched": true, "cached": true, "not_found": true, "not_applicable": true}

// sourceStatusLine states which sources answered, only when one failed or was skipped.
func sourceStatusLine(s model.SourceStatus) string {
	if answered[s.OSV] && answered[s.NVD] && answered[s.KEV] && answered[s.EPSS] {
		return ""
	}
	return fmt.Sprintf("Sources: OSV %s · NVD %s · KEV %s · EPSS %s", statusLabel(s.OSV), statusLabel(s.NVD), statusLabel(s.KEV), statusLabel(s.EPSS))
}

// libraryAdvisory is a library row's line for one advisory: ID, band and title, linking to the
// advisory's block.
type libraryAdvisory struct {
	ID, Anchor, Band, Title string
	Publisher               *publisherMark
}

// The saved ordering scale spells the Moderate band "medium".
func reportBand(a model.Advisory) string {
	band := model.AdvisoryBand(a)
	if band == "medium" {
		return "moderate"
	}
	return band
}

func libraryAdvisories(l model.Library) []libraryAdvisory {
	var out []libraryAdvisory
	for _, a := range l.Advisories {
		out = append(out, libraryAdvisory{ID: a.ShownID(), Anchor: advisoryAnchor(a.ID()), Band: reportBand(a), Title: model.CleanText(a.Title), Publisher: newPublisherMark(a)})
	}
	return out
}

// pathView is a library's dependency paths: the shortest with the path count, and the full list
// cut at 20.
type pathView struct {
	Shortest string
	All      []string
	More     int
}

const pathListCap = 20

func libraryPaths(l model.Library) pathView {
	var v pathView
	shortest := -1
	for _, p := range l.Paths {
		text := p.Workspace + " · " + strings.Join(p.Chain, " > ")
		if shortest < 0 || len(p.Chain) < shortest {
			shortest, v.Shortest = len(p.Chain), text
		}
		if len(v.All) < pathListCap {
			v.All = append(v.All, text)
		}
	}
	count := max(l.PathCount, len(l.Paths))
	v.More = count - len(v.All)
	return v
}
