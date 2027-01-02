package plansteps

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/lifecycle"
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
	// NoLine are those of them that name no version line. It is left out when there is none.
	NoLine []RuntimeText `json:"no_line,omitempty"`
	// Named are the files that name version lines or a range of a runtime, in the order in which Audit asks them. It is
	// left out when there is none.
	Named []RuntimeNamed `json:"named,omitempty"`
	// FailedInPart says that the project failed, so that its findings can be those of a part. It is left
	// out for every other project.
	FailedInPart bool `json:"failed_in_part,omitempty"`
	// NotCompared has what the limits of the run say that Audit did not check in the project.
	NotCompared []string `json:"not_compared,omitempty"`
	// RequiresMoves says what the recommended releases of pinned packages need of the other pins. It is
	// left out when nobody asked.
	RequiresMoves []model.TargetNeeds `json:"requires_moves,omitempty"`
	// PinSet is one set of versions for the pins. It is left out when Audit did not search for one.
	PinSet *model.PinSet `json:"pin_set,omitempty"`
	// SetMinAge is the minimum age of a release in minutes that the search for PinSet used, 0 for none. It is
	// the one that the run saved, and is left out without PinSet.
	SetMinAge *int `json:"set_min_age,omitempty"`
	// RuntimeDue says why the runtime needs an upgrade that Audit saved without an order. With a set it has
	// one. It is a reason of facts.RuntimeBaseline.Upgrade, and is left out without such an upgrade.
	RuntimeDue string `json:"runtime_due,omitempty"`
	// UpgradeMonths is how many months before the end of support Audit adds the upgrade of the runtime. It is left out
	// where UpgradeWaits does not hold.
	UpgradeMonths int `json:"upgrade_months,omitempty"`
	// Undecided are the advisories whose text does not settle whether they name an installed version.
	Undecided []model.PublisherUndecided `json:"undecided,omitempty"`
}

// FoundPackage is an installed version with its advisories, and the worst severity of them.
type FoundPackage struct {
	Name       string          `json:"name"`
	Version    string          `json:"version"`
	Severity   string          `json:"severity"`
	Advisories []FoundAdvisory `json:"advisories"`
	// Fix is left out when no release of the package fixes an advisory, not even one that is too young.
	Fix *FoundFix `json:"fix,omitempty"`
}

// FoundFix is the release of the package itself that Audit names, "" when it names none.
type FoundFix struct {
	Target string `json:"target,omitempty"`
	// TooYoung says that a release which fixes more is younger than the minimum age.
	TooYoung bool `json:"too_young,omitempty"`
	// Open are the advisories that Target does not fix.
	Open []remediationplan.Advisory `json:"open,omitempty"`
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

// RuntimeText is the text by which a file names a runtime.
type RuntimeText struct {
	RuntimeFile
	Text string `json:"text"`
}

// RuntimeNamed is what a file says for certain about the version of a runtime. File is left out for a measured release.
type RuntimeNamed struct {
	RuntimeText
	// Lines are the version lines that it names. For a range it is the lowest one that the range allows.
	Lines []string `json:"lines,omitempty"`
	// Range is the text by which a range is compared.
	Range string `json:"range,omitempty"`
	// Pin says that the file is there to say which version the project uses.
	Pin bool `json:"pin,omitempty"`
}

// noLineKinds are the kinds of a declaration that Audit read and that leave the version line open. The text
// of every other kind without a line was not read, so it can name one.
var noLineKinds = []string{"floating", "missing_minimum"}

// FoundIn reads what the findings say of one of their projects.
func FoundIn(f model.Findings, p model.Project) Found {
	out := Found{Packages: []FoundPackage{}, RuntimeFiles: []RuntimeFile{}}
	asked, read := 0, 0
	selected := slices.Contains(f.Run.EffectiveAdvisoryOptions().Sources, exploitedSource)
	for _, l := range p.Libraries {
		if len(l.Advisories) == 0 {
			continue
		}
		found := FoundPackage{Name: l.Name, Version: l.Version, Severity: remediationplan.SeverityUnknown}
		for _, a := range l.Advisories {
			found.Severity = worse(found.Severity, severityOf(a))
			if asked++; listAnswered(a, selected) {
				read++
			}
			listed := a.Enrichment != nil && slices.ContainsFunc(a.Enrichment.KEV, func(k model.KEVEntry) bool { return k.Listed })
			found.Advisories = append(found.Advisories, FoundAdvisory{remediationplan.Advisory{
				ID: model.CleanTextUnbounded(a.ShownID()), URL: known(model.AdvisoryURL(a.URL))}, listed})
		}
		found.Fix = fixIn(l)
		out.Packages = append(out.Packages, found)
	}
	if f.PublisherAdvisories != nil {
		for _, u := range f.PublisherAdvisories.Undecided {
			if u.Project == p.Dir && u.Ecosystem == p.Ecosystem {
				out.Undecided = append(out.Undecided, u)
			}
		}
	}
	out.RequiresMoves, out.PinSet = p.RequiresMoves, p.PinSet
	if age, err := time.ParseDuration(f.Run.EffectiveAdvisoryOptions().MinReleaseAge); p.PinSet != nil && err == nil {
		out.SetMinAge = new(int(age / time.Minute))
	}
	out.ExploitedRead = asked > 0 && read == asked
	out.FailedInPart = p.Status == "failed" && len(out.Packages) > 0
	for _, limit := range f.Limits {
		if own, ok := strings.CutPrefix(limit, p.Dir+" ("+p.Ecosystem+"): "); ok {
			if _, text, ok := model.NotChecked(own, f.Scope); ok && !slices.Contains(out.NotCompared, text) {
				out.NotCompared = append(out.NotCompared, text)
			}
		}
	}
	if f.Runtimes != nil {
		for _, d := range f.Runtimes.Declarations {
			file := RuntimeFile{Runtime: d.Runtime, File: model.CleanTextUnbounded(d.File)}
			if d.Project == p.Dir && d.File != "" && !slices.Contains(out.RuntimeFiles, file) {
				out.RuntimeFiles = append(out.RuntimeFiles, file)
			}
			text := RuntimeText{file, model.CleanTextUnbounded(d.Text())}
			if d.Project == p.Dir && remediationplan.InProject(file.File) && len(d.Normalized) == 0 && slices.Contains(noLineKinds, d.Kind) &&
				!slices.Contains(out.NoLine, text) {
				out.NoLine = append(out.NoLine, text)
			}
		}
		for _, n := range lifecycle.NamedIn(f.Runtimes.Declarations, p.Dir) {
			d := n.Declaration
			text := d.Text()
			if n.Range == "" && len(n.Lines) > 1 { // the text of a matrix is only its name
				text = strings.Join(n.Lines, ", ")
			}
			out.Named = append(out.Named, RuntimeNamed{RuntimeText{RuntimeFile{d.Runtime, model.CleanTextUnbounded(d.File)}, model.CleanTextUnbounded(text)},
				n.Lines, n.Range, n.Place == lifecycle.PlacePin})
		}
	}
	return out
}

// fixIn reads the fix of a finding. A release of another package is no fix of a pinned package: the pin
// stays as it is.
func fixIn(l model.Library) *FoundFix {
	fix := FoundFix{TooYoung: len(l.Fix.TooNew) > 0}
	if l.Fix.Package == "" || l.Fix.Package == l.Name {
		fix.Target = l.Fix.Target
	}
	if fix.Target == "" && !fix.TooYoung {
		return nil
	}
	if fix.Target != "" {
		for _, id := range l.Fix.Unresolved {
			open := remediationplan.Advisory{ID: model.CleanTextUnbounded(id)}
			if i := slices.IndexFunc(l.Advisories, func(a model.Advisory) bool { return a.ShownID() == id || slices.Contains(a.IDs, id) }); i >= 0 {
				open = remediationplan.Advisory{ID: model.CleanTextUnbounded(l.Advisories[i].ShownID()), URL: known(model.AdvisoryURL(l.Advisories[i].URL))}
			}
			if !slices.ContainsFunc(fix.Open, func(o remediationplan.Advisory) bool { return o.ID == open.ID }) {
				fix.Open = append(fix.Open, open)
			}
		}
	}
	return &fix
}

// exploitedSource is the word by which a run selects the list of known-exploited advisories.
const exploitedSource = "kev"

// listAnswered says whether the list of known-exploited advisories is known to have answered for an
// advisory. The word of a state proves nothing: "cached" is also the word for a saved "not found". The
// proof is what only a source that was read can give. The list is asked by CVE, and each CVE that is
// named for the advisory needs an entry with the version of the catalog. Without a CVE there was nothing
// to ask, and the proof is the advisory's own record, which names none. selected says that the run asks
// the list.
func listAnswered(a model.Advisory, selected bool) bool {
	e := a.Enrichment
	if e == nil {
		return false
	}
	named := slices.Concat(a.IDs, e.Aliases)
	if e.OSV != nil {
		named = append(named, e.OSV.ID)
	}
	named = slices.DeleteFunc(named, func(id string) bool { return !strings.HasPrefix(strings.ToUpper(id), "CVE-") })
	if len(named) == 0 {
		return selected && e.Status.KEV == "not_applicable" && answered(e.Status.OSV) && e.OSV != nil
	}
	return answered(e.Status.KEV) && !slices.ContainsFunc(named, func(id string) bool {
		return !slices.ContainsFunc(e.KEV, func(k model.KEVEntry) bool { return k.CVE == id && k.CatalogVersion != "" })
	})
}

// answered says whether a state is one that a source which was read can have.
func answered(state string) bool { return state == "fetched" || state == "cached" }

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

// samePackage says whether two keys name one installed version, by the rule that counts the affected packages.
func (s Source) samePackage(a, b facts.RecordKey) bool {
	return a.Name == b.Name && s.sameVersion(a.Version, b.Version)
}

func (b *shown) finding(key facts.RecordKey) *FoundPackage {
	i := slices.IndexFunc(b.Packages, func(p FoundPackage) bool {
		return b.samePackage(key, facts.RecordKey{Name: p.Name, Version: p.Version})
	})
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

// doubted says whether a copy that can be an installed version of a finding was not judged: neither
// affected nor clear. Such a copy can lack the key of the finding, so it is also known by the name that
// the finding's other copies have. One without a version can be any version of its package.
func (b *shown) doubted(p FoundPackage) bool {
	names := []facts.RecordKey{{Name: p.Name, Version: p.Version}}
	for _, c := range b.Copies {
		if c.Record != nil && *c.Record == names[0] {
			names = append(names, facts.RecordKey{Name: c.Name, Version: c.Version})
		}
	}
	return slices.ContainsFunc(b.Copies, func(c facts.Copy) bool {
		return c.Status != "affected" && c.Status != "clear" && slices.ContainsFunc(names, func(n facts.RecordKey) bool {
			return c.Name == n.Name && (c.Version == n.Version || c.Version == "")
		})
	})
}
