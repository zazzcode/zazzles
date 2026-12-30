// Package model defines normalized audit findings and shared evidence rules.
package model

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"strings"
)

// Schema identifies the findings format.
const Schema = "zazzles.audit/v1"

// Findings describes a completed audit bundle, including gaps in coverage.
type Findings struct {
	Schema              string       `json:"schema"`
	GeneratedAt         string       `json:"generated_at"`
	AuditVersion        string       `json:"audit_version"`
	Target              string       `json:"target"`
	TargetRevision      string       `json:"target_revision,omitempty"`
	Scope               string       `json:"scope"`
	FailOn              string       `json:"fail_on,omitempty"`
	DiscoveryIncomplete bool         `json:"discovery_incomplete,omitempty"`
	Layout              string       `json:"layout"`
	Ecosystems          []string     `json:"ecosystems"`
	Projects            []Project    `json:"projects"`
	Limits              []string     `json:"limits"`
	AdvisoryDetails     string       `json:"advisory_details,omitempty"`
	Run                 *RunRecord   `json:"run,omitempty"`
	Totals              *Totals      `json:"totals,omitempty"`
	Remediation         *Remediation `json:"remediation,omitempty"`
	Platform            *Platform    `json:"platform,omitempty"`
	// Runtimes is the runtime lifecycle view of every recognized project; absent from bundles
	// written before lifecycle capture.
	Runtimes *Runtimes `json:"runtimes,omitempty"`
	// PublisherAdvisories is the check with the packages' own publishers; nil when not asked for.
	PublisherAdvisories *PublisherAdvisories `json:"publisher_advisories,omitempty"`

	CopyDetailsUnavailable bool               `json:"-"`
	CandidateReport        *CandidateOverview `json:"-"`
	// RuntimeContext is the lifecycle assessment's replay marker and candidate time from run.json,
	// for the report; nil without run.json.
	RuntimeContext *RuntimeContext `json:"-"`
	// AuditRun is what the report says of the run and of these findings; nil when the run has no ID.
	AuditRun *AuditRunView `json:"-"`
	// PlanPage is the page of the remediation plan beside the report; nil when none stands there.
	PlanPage *PlanPageView `json:"-"`
}

// AuditRunView names the run that collected the data, when it was made and the state of the checkout, in
// the words of the plan's page. DataSHA256 is the hash of the findings.
type AuditRunView struct{ ID, Made, State, DataSHA256 string }

// PlanPageView is the page of the remediation plan that stands beside the report. File is its name in the
// folder, and Steps are the projects that have steps there.
type PlanPageView struct {
	File  string
	Steps []PlanPageProject
}

// PlanPageProject is a project of the plan page. Pins says that its steps already move the pins that have
// to move with each other.
type PlanPageProject struct {
	Dir, Ecosystem string
	Pins           bool
}

// Has reports whether the page has the steps of a project. Without a page it has none.
func (p *PlanPageView) Has(dir, ecosystem string) bool { return p.project(dir, ecosystem) != nil }

// MovesPins reports whether the steps on the page move the project's pins together.
func (p *PlanPageView) MovesPins(dir, ecosystem string) bool {
	steps := p.project(dir, ecosystem)
	return steps != nil && steps.Pins
}

func (p *PlanPageView) project(dir, ecosystem string) *PlanPageProject {
	if p != nil {
		for i, s := range p.Steps {
			if s.Dir == dir && s.Ecosystem == ecosystem {
				return &p.Steps[i]
			}
		}
	}
	return nil
}

// Project describes coverage and findings for one ecosystem at a directory.
type Project struct {
	Dir         string       `json:"dir"`
	Name        string       `json:"name"`
	Language    string       `json:"language"`
	Ecosystem   string       `json:"ecosystem"`
	Workspaces  []string     `json:"workspaces"`
	Tool        Tool         `json:"tool"`
	Status      string       `json:"status"`
	Reason      string       `json:"reason,omitempty"`
	Lockfile    *File        `json:"lockfile,omitempty"`
	Inputs      []Input      `json:"inputs"`
	Counts      Counts       `json:"counts"`
	Libraries   []Library    `json:"libraries"`
	Maintenance *Maintenance `json:"maintenance,omitempty"`
	// ReleaseAgePolicy is an npm, pnpm or Yarn project's captured release-age policy; nil when the
	// declaration was not captured.
	ReleaseAgePolicy *ReleaseAgePolicy `json:"release_age_policy,omitempty"`
	// Support says until when the direct dependencies get security fixes; nil when the bundle did
	// not record it, which does not mean that they are supported.
	Support *ProjectSupport `json:"support,omitempty"`
	// RequiresMoves says which other pins exclude what a recommended Python release requires. Empty
	// also when it was not collected, which does not mean that nothing has to move.
	RequiresMoves []TargetNeeds `json:"requires_moves,omitempty"`
	// PinSet is one set of versions for the pins of a Python project's requirements files; nil when
	// Audit did not search for one.
	PinSet *PinSet `json:"pin_set,omitempty"`

	ScopeRule    string         `json:"scope_rule,omitempty"`
	Markers      *PythonMarkers `json:"python_markers,omitempty"`
	PythonInputs []PythonInput  `json:"python_inputs,omitempty"`
}

// PythonMarkers identifies the interpreter context that selected active requirements.
type PythonMarkers struct {
	Version  string `json:"version"`
	Platform string `json:"platform"`
	Machine  string `json:"machine"`
}

// Tool identifies the package manager that provided the evidence.
type Tool struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Pinned  string `json:"pinned,omitempty"`
}

// File identifies the target-relative lockfile.
type File struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// Input identifies a pass's raw evidence, relative to the output folder.
type Input struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Scope  string `json:"scope"`
}

// PythonInput describes the coverage and evidence for one requirements file or lockfile.
type PythonInput struct {
	Source   string `json:"source"`
	Scope    string `json:"scope"`
	Status   string `json:"status"`
	Reason   string `json:"reason,omitempty"`
	Snapshot *Input `json:"snapshot,omitempty"`
	Output   *Input `json:"output,omitempty"`
	// NotAudited lists the requirement lines Audit could not check.
	NotAudited []UnauditedLine `json:"not_audited,omitempty"`
}

// Counts holds distinct advisories by severity and the number of library records.
type Counts struct {
	Critical  int `json:"critical"`
	High      int `json:"high"`
	Moderate  int `json:"moderate"`
	Low       int `json:"low"`
	Info      int `json:"info"`
	Unknown   int `json:"unknown"`
	Libraries int `json:"libraries"`
}

// Advisories returns the total distinct advisory count across all severity bands.
func (c Counts) Advisories() int {
	return c.Critical + c.High + c.Moderate + c.Low + c.Info + c.Unknown
}

// Library represents one installed package version.
type Library struct {
	Name           string     `json:"name"`
	Version        string     `json:"version"`
	Scope          string     `json:"scope"`
	Direct         bool       `json:"direct"`
	Paths          []Path     `json:"paths"`
	PathCount      int        `json:"path_count"`
	Advisories     []Advisory `json:"advisories"`
	Fix            Fix        `json:"fix"`
	Rank           int        `json:"rank,omitempty"`
	Abandoned      *Abandoned `json:"abandoned,omitempty"`
	ToolFix        *Fix       `json:"tool_fix,omitempty"`
	AffectedCopies *int       `json:"affected_copies,omitempty"`

	DirectnessUnknown bool `json:"directness_unknown,omitempty"`
	// ObservedDev preserves tool evidence until the scope passes are reconciled.
	ObservedDev   []bool `json:"-"`
	EvidenceName  string `json:"-"`
	PythonVersion bool   `json:"-"`
	// PlanTarget is display-only: the project's consolidated plan target for this package when
	// it differs from Fix.Target, the lowest release that fixes this record alone.
	PlanTarget string `json:"-"`
}

// FromAudit reports whether the audit tool gave the record. One that only Packagist's abandonment
// adds does not show that a failed project was audited in part.
func (l Library) FromAudit() bool {
	return len(l.Advisories) > 0 || l.Abandoned == nil || !l.Abandoned.NotInLock
}

// HasAuditResult reports whether a project was audited, at least in part, so its counts say something.
func (p Project) HasAuditResult() bool {
	return p.Status == "audited" || slices.ContainsFunc(p.Libraries, Library.FromAudit)
}

// Abandoned is the publisher status that composer.lock or Packagist gives.
type Abandoned struct {
	Replacement string `json:"replacement,omitempty"`
	// Packagist is the current status there, one of the constants below. Empty when it was not
	// asked. Then, and when it is unknown, the mark comes from composer.lock alone.
	Packagist string `json:"packagist,omitempty"`
	// NotInLock is set when only Packagist marks the package, not composer.lock.
	NotInLock bool `json:"not_in_lock,omitempty"`
}

// Values of Abandoned.Packagist.
const (
	PackagistAbandoned    = "abandoned"
	PackagistNotAbandoned = "not_abandoned"
	PackagistUnknown      = "unknown"
)

// Status says in words who marks the package.
func (a Abandoned) Status() string {
	switch {
	case a.NotInLock:
		return "Abandoned on Packagist. composer.lock does not say so"
	case a.Packagist == PackagistAbandoned:
		return "Abandoned"
	case a.Packagist == PackagistNotAbandoned:
		return "Abandoned in composer.lock. No longer abandoned on Packagist"
	case a.Packagist == PackagistUnknown:
		return "Abandoned in composer.lock. The current status on Packagist is unknown"
	default:
		return "Abandoned in composer.lock. Packagist was not read"
	}
}

// Path traces an affected dependency from a workspace member.
type Path struct {
	Workspace string   `json:"workspace"`
	Chain     []string `json:"chain"`
}

// Advisory contains fields supplied by a tool for a vulnerability.
type Advisory struct {
	IDs         []string    `json:"ids"`
	Severity    string      `json:"severity"`
	CVSS        *CVSS       `json:"cvss,omitempty"`
	CWE         []string    `json:"cwe,omitempty"`
	Title       string      `json:"title,omitempty"`
	URL         string      `json:"url,omitempty"`
	Affected    string      `json:"affected,omitempty"`
	Patched     string      `json:"patched,omitempty"`
	Source      string      `json:"source"`
	ObservedDev []bool      `json:"-"`
	Enrichment  *Enrichment `json:"enrichment,omitempty"`
	Ordering    *Ordering   `json:"ordering,omitempty"`

	FixVersions []string           `json:"fix_versions,omitempty"`
	PythonFix   *PythonFixEvidence `json:"-"`
	// Publisher is set on an advisory whose source is the publisher.
	Publisher *PublisherStatement `json:"publisher,omitempty"`
	// ToolRanges holds every range the audit tool gives for the advisory. It is empty when the tool
	// gives none, when a part of them cannot be read, and in saved findings without raw evidence.
	ToolRanges []ToolRange `json:"-"`
}

// ID is the advisory's primary identifier: the first GHSA ID in IDs, else the first CVE, else
// the first entry. It is derived, never stored, and written to findings.json as `id`.
func (a Advisory) ID() string { return PrimaryAdvisoryID(a.IDs) }

// GitHubAdvisoryURL starts the page of an advisory in the GitHub Advisory Database.
const GitHubAdvisoryURL = "https://github.com/advisories/"

// ShownID is the identifier a reader sees. It is ID, unless the advisory's link names another of
// its IDs: the record whose own range holds the installed version. Results are matched by ID only.
func (a Advisory) ShownID() string {
	if id, ok := strings.CutPrefix(a.URL, GitHubAdvisoryURL); ok && slices.Contains(a.IDs, id) {
		return id
	}
	return a.ID()
}

// PrimaryAdvisoryID picks the first GHSA ID, else the first CVE, else the first entry.
func PrimaryAdvisoryID(ids []string) string {
	for _, prefix := range []string{"GHSA-", "CVE-"} {
		for _, id := range ids {
			if strings.HasPrefix(id, prefix) {
				return id
			}
		}
	}
	if len(ids) != 0 {
		return ids[0]
	}
	return ""
}

// advisoryFields is Advisory without its methods, so encoding does not recurse.
type advisoryFields Advisory

type advisoryJSON struct {
	ID string `json:"id,omitempty"`
	advisoryFields
	PublisherOnly *bool `json:"publisher_only,omitempty"`
}

// MarshalJSON writes the derived primary `id` before the advisory's fields and `publisher_only` after them.
func (a Advisory) MarshalJSON() ([]byte, error) {
	return json.Marshal(advisoryJSON{ID: a.ID(), advisoryFields: advisoryFields(a), PublisherOnly: a.PublisherOnly()})
}

// UnmarshalJSON accepts a saved `id` and `publisher_only` only when they follow from the other
// fields, and rejects unknown fields as the findings reader does.
func (a *Advisory) UnmarshalJSON(data []byte) error {
	var saved advisoryJSON
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&saved); err != nil {
		return err
	}
	if saved.ID != "" && saved.ID != PrimaryAdvisoryID(saved.IDs) {
		return errors.New("advisory id is not the primary ID of its ids")
	}
	*a = Advisory(saved.advisoryFields)
	if only := a.PublisherOnly(); (only == nil) != (saved.PublisherOnly == nil) || only != nil && *only != *saved.PublisherOnly {
		return errors.New("publisher_only does not follow from the advisory's enrichment")
	}
	return nil
}

// CVSS carries an advisory's score and vector when supplied.
type CVSS struct {
	Score  float64 `json:"score,omitempty"`
	Vector string  `json:"vector,omitempty"`
}

// Fix describes the candidate target and advisories without an exact fix.
type Fix struct {
	Available  bool     `json:"available"`
	Package    string   `json:"package,omitempty"`
	Target     string   `json:"target,omitempty"`
	Change     string   `json:"change"`
	Source     string   `json:"source"`
	Unresolved []string `json:"unresolved"`
	// AboveLastAffected lists the advisories without a fixed release whose range ends below Target.
	AboveLastAffected []LastAffected `json:"above_last_affected,omitempty"`
	// AgeReason is ReleaseAgeUnknown when Audit could not tell whether Target has the minimum release age or,
	// without a target, whether a release that this depends on has it.
	AgeReason string `json:"age_reason,omitempty"`
	// TooNew has the releases that were left out because they are younger than the minimum release age. Each
	// clears an advisory that none before it clears.
	TooNew []TooNew `json:"too_new,omitempty"`
}

// LastAffected is an advisory with the last version its captured OSV range affects.
type LastAffected struct {
	ID      string `json:"id"`
	Version string `json:"last_affected"`
}

// SeverityRank gives higher values to more severe advisories. Unknown always gates.
func SeverityRank(severity string) int {
	switch severity {
	case "info":
		return 1
	case "low":
		return 2
	case "moderate":
		return 3
	case "high":
		return 4
	case "critical":
		return 5
	default:
		return 6
	}
}

// Count counts registry IDs once even if an advisory affects several versions.
func Count(libraries []Library) Counts {
	return countBy(libraries, func(a Advisory) string { return a.Severity }, false)
}

// CountByBand counts distinct advisory IDs by their display severity.
func CountByBand(libraries []Library) Counts {
	return countBy(libraries, AdvisoryBand, true)
}

func countBy(libraries []Library, severity func(Advisory) string, strongest bool) Counts {
	seen := make(map[string]string)
	for _, library := range libraries {
		for _, advisory := range library.Advisories {
			key := advisoryIdentity(advisory.IDs)
			band := severity(advisory)
			prior, ok := seen[key]
			if !ok || strongest && displayRank(band) > displayRank(prior) {
				seen[key] = band
			}
		}
	}
	var bands SeverityCounts
	for _, band := range seen {
		bands.add(band)
	}
	return Counts{
		Critical: bands.Critical, High: bands.High, Moderate: bands.Moderate,
		Low: bands.Low, Info: bands.Info, Unknown: bands.Unknown,
		Libraries: len(libraries),
	}
}

// advisoryIdentity is based on the tool's IDs and stays stable across enrichment.
func advisoryIdentity(ids []string) string {
	for _, id := range ids {
		if strings.HasPrefix(id, "npm-advisory:") {
			return id
		}
	}
	if len(ids) != 0 {
		return ids[0]
	}
	return ""
}

// SortLibraries orders records by package and version and advisories by first ID.
func SortLibraries(libraries []Library) {
	slices.SortFunc(libraries, func(a, b Library) int {
		if n := cmp.Compare(a.Name, b.Name); n != 0 {
			return n
		}
		if n := comparePythonLibrary(a, b); n != 0 {
			return n
		}
		return cmp.Compare(a.EvidenceName, b.EvidenceName)
	})
	for i := range libraries {
		list := libraries[i].Advisories
		slices.SortFunc(list, func(a, b Advisory) int {
			return slices.Compare(a.IDs, b.IDs)
		})
	}
}

// SetPaths keeps the five shortest distinct displayed paths and retains their full count.
func (l *Library) SetPaths(paths []Path) {
	if paths == nil {
		paths = []Path{}
	}
	compare := func(a, b Path) int {
		if n := cmp.Compare(len(a.Chain), len(b.Chain)); n != 0 {
			return n
		}
		if n := slices.Compare(a.Chain, b.Chain); n != 0 {
			return n
		}
		return cmp.Compare(a.Workspace, b.Workspace)
	}
	slices.SortFunc(paths, compare)
	paths = slices.CompactFunc(paths, func(a, b Path) bool { return compare(a, b) == 0 })
	l.PathCount = len(paths)
	l.Paths = paths[:min(5, len(paths))]
}
