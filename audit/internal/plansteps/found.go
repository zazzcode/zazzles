package plansteps

import (
	"cmp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// Found is what findings.json says of a project beside its plan.
type Found struct {
	// Packages are the installed versions that have an advisory.
	Packages []FoundPackage `json:"packages"`
	// ExploitedRead says that the list of known-exploited advisories answered for every advisory, or
	// had nothing to answer for it.
	ExploitedRead bool `json:"exploited_read"`
	// RuntimeFiles are the files of the repository that name a runtime.
	RuntimeFiles []RuntimeFile `json:"runtime_files"`
}

// FoundPackage is an installed version with its advisories, and the worst severity of them.
type FoundPackage struct {
	Name       string          `json:"name"`
	Version    string          `json:"version"`
	Severity   string          `json:"severity"`
	Advisories []FoundAdvisory `json:"advisories"`
}

// FoundAdvisory is an advisory. Exploited says that the list of known-exploited advisories has it.
type FoundAdvisory struct {
	remediationplan.Advisory
	Exploited bool `json:"exploited"`
}

// RuntimeFile is a file that names a runtime.
type RuntimeFile struct {
	Runtime string `json:"runtime"`
	File    string `json:"file"`
}

// FoundIn reads what the findings say of one of their projects.
func FoundIn(f model.Findings, p model.Project) Found {
	out := Found{Packages: []FoundPackage{}, RuntimeFiles: []RuntimeFile{}}
	asked, answered := 0, 0
	selected := slices.Contains(f.Run.EffectiveAdvisoryOptions().Sources, exploitedSource)
	for _, l := range p.Libraries {
		if len(l.Advisories) == 0 {
			continue
		}
		found := FoundPackage{Name: l.Name, Version: l.Version, Severity: remediationplan.SeverityUnknown}
		for _, a := range l.Advisories {
			found.Severity = worse(found.Severity, severityOf(a))
			if asked++; listAnswered(a.Enrichment, selected) {
				answered++
			}
			listed := a.Enrichment != nil && slices.ContainsFunc(a.Enrichment.KEV, func(k model.KEVEntry) bool { return k.Listed })
			found.Advisories = append(found.Advisories, FoundAdvisory{remediationplan.Advisory{
				ID: model.CleanTextUnbounded(a.ShownID()), URL: known(model.AdvisoryURL(a.URL))}, listed})
		}
		out.Packages = append(out.Packages, found)
	}
	out.ExploitedRead = asked > 0 && answered == asked
	if f.Runtimes != nil {
		for _, d := range f.Runtimes.Declarations {
			file := RuntimeFile{Runtime: d.Runtime, File: model.CleanTextUnbounded(d.File)}
			if d.Project == p.Dir && d.File != "" && !slices.Contains(out.RuntimeFiles, file) {
				out.RuntimeFiles = append(out.RuntimeFiles, file)
			}
		}
	}
	return out
}

// exploitedSource is the word by which a run selects the list of known-exploited advisories.
const exploitedSource = "kev"

// listAnswered says whether the list of known-exploited advisories answered for an advisory. The list
// is asked by CVE, so it is not asked for an advisory without one. That is an answer only when the
// record that names the CVE of an advisory was read and names none. Nobody knows it when that record
// was not found, could not be read or was never asked for. selected says that the run asks the list.
func listAnswered(e *model.Enrichment, selected bool) bool {
	if e == nil {
		return false
	}
	switch e.Status.KEV {
	case "fetched", "cached":
		return true
	case "not_applicable":
		return selected && (e.Status.OSV == "fetched" || e.Status.OSV == "cached") && e.OSV != nil && !strings.HasPrefix(e.OSV.ID, "CVE-")
	}
	return false
}

// severityOf gives the severity by which Audit orders an advisory, in the words of the record. They are
// those of the rows, and the digest owns the mapping: what a row clears is taken from this count.
func severityOf(a model.Advisory) string {
	return digest.NormalBand(cmp.Or(model.AdvisoryBand(a), a.Severity))
}

func worse(a, b string) string {
	if slices.Index(remediationplan.Severities, b) < slices.Index(remediationplan.Severities, a) {
		return b
	}
	return a
}

// keyOf is the key by which findings.json names an installed version. A finding can name a package by
// an alias, and what a copy is called does not say so. Every join with a finding uses this key.
func keyOf(record *facts.RecordKey, name, version string) facts.RecordKey {
	if record != nil {
		return *record
	}
	return facts.RecordKey{Name: name, Version: version}
}

func (b *shown) finding(key facts.RecordKey) *FoundPackage {
	i := slices.IndexFunc(b.Packages, func(p FoundPackage) bool { return p.Name == key.Name && p.Version == key.Version })
	if i < 0 {
		return nil
	}
	return &b.Packages[i]
}

// findingOf gives the finding of a package that a row leaves open. A row has the name of the copies, so
// they say which finding it is. It gives nil when they name none, or more than one.
func (b *shown) findingOf(open digest.PackageCount) *FoundPackage {
	var keys []facts.RecordKey
	for _, c := range b.Copies {
		key, affected := installed(c)
		if affected && c.Name == open.Name && c.Version == open.Version && !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}
	if len(keys) != 1 {
		return nil
	}
	return b.finding(keys[0])
}

func (b *shown) severityIn(key facts.RecordKey) string {
	if p := b.finding(key); p != nil {
		return p.Severity
	}
	return remediationplan.SeverityUnknown
}

// installed gives the finding's key of an affected copy, and false for a copy that is not affected.
func installed(c facts.Copy) (facts.RecordKey, bool) {
	return keyOf(c.Record, c.Name, c.Version), c.Status == "affected"
}
