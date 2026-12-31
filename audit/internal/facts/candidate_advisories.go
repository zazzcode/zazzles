package facts

import (
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func candidateOSV(project model.Project) map[string][]model.OSVAffected {
	result := make(map[string][]model.OSVAffected)
	for _, library := range project.Libraries {
		for _, advisory := range library.Advisories {
			for _, entry := range osvEntries(project.Ecosystem, advisory) {
				// Python OSV records often carry a commit range beside the version range; drop it
				// there so the version range decides, and keep it beside only a version list.
				if project.Ecosystem == "python" {
					entry.affected.Ranges = besideVersionRange(entry.affected)
				}
				// Entries are compared with a release's published ones, which name no record.
				entry.affected.Record = ""
				result[entry.name] = append(result[entry.name], entry.affected)
			}
		}
	}
	return result
}

// osvEntry is an OSV affected entry with its package named as the ecosystem's records name it.
type osvEntry struct {
	name     string
	affected model.OSVAffected
}

// osvEntries lists the OSV affected entries of an advisory's enrichment in a project's
// ecosystem.
func osvEntries(ecosystem string, advisory model.Advisory) []osvEntry {
	if advisory.Enrichment == nil || advisory.Enrichment.OSV == nil {
		return nil
	}
	feed := model.OSVEcosystem(model.ProjectEcosystem(ecosystem))
	if feed == "" {
		return nil
	}
	var out []osvEntry
	for _, affected := range advisory.Enrichment.OSV.Affected {
		name := osvPackage(ecosystem, affected.Package)
		if strings.EqualFold(affected.Ecosystem, feed) && name != "" {
			out = append(out, osvEntry{name, affected})
		}
	}
	return out
}

// osvPackage normalizes a package name as the project ecosystem's records name it.
func osvPackage(ecosystem, name string) string {
	switch ecosystem {
	case "python":
		return model.PythonPackage(name)
	case "php":
		return strings.ToLower(name)
	}
	return name
}

// OSVAffectedFor returns the OSV affected entries of an advisory's enrichment that name the
// package in the project's ecosystem, matched as candidate classification matches them.
func OSVAffectedFor(ecosystem, name string, advisory model.Advisory) []model.OSVAffected {
	var out []model.OSVAffected
	for _, entry := range osvEntries(ecosystem, advisory) {
		if entry.name == osvPackage(ecosystem, name) {
			out = append(out, entry.affected)
		}
	}
	return out
}

// loadAdvisories makes a package's published advisories visible to classification, so every
// release Audit names is checked against every advisory for the package and not only those
// found on installed copies. It loads the release snapshot of one locked copy of the name.
func (s *candidateSearch) loadAdvisories(name string) {
	if s.policy == nil || s.source == nil || name == "" || s.advisoriesLoaded[name] {
		return
	}
	for _, location := range s.graph.byName[name] {
		node := s.graph.nodes[location]
		node.Location = location
		if node.Public {
			s.snapshot(node)
			break
		}
	}
	if s.advisoriesLoaded == nil {
		s.advisoriesLoaded = make(map[string]bool)
	}
	s.advisoriesLoaded[name] = true
}

// mergeAdvisories adds a package's published advisories to the entries classifyOSV consults.
// An entry the installed copies' advisories already carry is not added twice. GIT ranges
// describe commits, so they are dropped when the entry has a SEMVER or ECOSYSTEM range or
// explicit versions; an entry with neither stays unknown. For Python they are dropped only
// beside a version range (see besideVersionRange). A version that an advisory leaves undecided counts as
// one it names, except when no release ends the doubt that the installed copies have today.
func (s *candidateSearch) mergeAdvisories(name string, snapshot ReleaseSnapshot) {
	if s.policy == nil || len(snapshot.Advisories) == 0 || s.advisoriesLoaded[name] {
		return
	}
	if s.advisoriesLoaded == nil {
		s.advisoriesLoaded = make(map[string]bool)
	}
	s.advisoriesLoaded[name] = true
	if s.osv == nil {
		s.osv = make(map[string][]model.OSVAffected)
	}
	for _, advisory := range snapshot.Advisories {
		undecided := advisory.Undecided
		if s.doubtStays(name, advisory, snapshot) {
			undecided = nil
		}
		for i, entry := range slices.Concat(advisory.Affected, undecided) {
			if s.keepTagRanges {
				entry.Ranges = besideVersionRange(entry)
			} else {
				entry.Ranges = decidableRanges(entry)
			}
			if s.publishedEntries == nil {
				s.publishedEntries = make(map[string][]publishedEntry)
			}
			s.publishedEntries[name] = append(s.publishedEntries[name], publishedEntry{advisory.ID, entry, i >= len(advisory.Affected), advisory.Severity})
			if !slices.ContainsFunc(s.osv[name], func(have model.OSVAffected) bool { return reflect.DeepEqual(have, entry) }) {
				s.osv[name] = append(s.osv[name], entry)
			}
		}
	}
}

// publishedEntry is a published OSV entry with the ID of the advisory that carries it.
type publishedEntry struct {
	id        string
	entry     model.OSVAffected
	undecided bool // the advisory does not settle whether it names these versions
	severity  string
}

// doubtStays says whether an advisory leaves every installed copy of a package undecided and every newer
// release too. To stay then gains nothing against it, so it is no reason to refuse a release.
func (s *candidateSearch) doubtStays(name string, advisory PackageAdvisory, snapshot ReleaseSnapshot) bool {
	named := func(entries []model.OSVAffected, version string) bool {
		affected, _ := s.classifyEntries(entries, version)
		return affected
	}
	if len(advisory.Undecided) == 0 || len(s.graph.byName[name]) == 0 {
		return false
	}
	lowest := ""
	for _, location := range s.graph.byName[name] {
		version := s.graph.nodes[location].Version
		if !s.validVersion(version) || !named(advisory.Undecided, version) {
			return false
		}
		if lowest == "" || s.policy.Compare(version, lowest) < 0 {
			lowest = version
		}
	}
	for version := range snapshot.Releases {
		if s.newer(lowest, version) && s.policy.Stable(version) && !named(advisory.Undecided, version) && !named(advisory.Affected, version) {
			return false
		}
	}
	return true
}

// decidableRanges drops an entry's GIT ranges when it has a SEMVER or ECOSYSTEM range or
// explicit versions; an entry with neither keeps its ranges, which stay undecidable.
func decidableRanges(entry model.OSVAffected) []model.OSVRange {
	var ranges []model.OSVRange
	for _, scope := range entry.Ranges {
		if versionRange(scope.Type) {
			ranges = append(ranges, scope)
		}
	}
	if len(ranges) > 0 || len(entry.Versions) > 0 {
		return ranges
	}
	return entry.Ranges
}

// besideVersionRange drops an entry's commit ranges only when a SEMVER or ECOSYSTEM range sits
// beside them. An entry with commit ranges and only an explicit version list keeps them, so it
// stays undecided: a list taken from repository tags can miss a published release.
func besideVersionRange(entry model.OSVAffected) []model.OSVRange {
	if !slices.ContainsFunc(entry.Ranges, func(r model.OSVRange) bool { return versionRange(r.Type) }) {
		return entry.Ranges
	}
	return decidableRanges(entry)
}

// PythonAffected is PublishedAffected for a Python package. As in the evaluation of candidates, a
// commit range beside a version range does not count. A listed version that the policy cannot read, such as
// 0.9-eevee, is none that pip takes, so it is not the version that is asked for.
func PythonAffected(policy VersionPolicy, advisories []PackageAdvisory, version string) (affected, known bool) {
	decided := make([]PackageAdvisory, len(advisories))
	for i, a := range advisories {
		decided[i] = PackageAdvisory{ID: a.ID, Affected: slices.Clone(a.Affected)}
		for j, entry := range a.Affected {
			decided[i].Affected[j].Ranges = besideVersionRange(entry)
			decided[i].Affected[j].Versions = slices.DeleteFunc(slices.Clone(entry.Versions), func(v string) bool { return !policy.Valid(v) })
		}
	}
	return PublishedAffected(policy, decided, version)
}

func versionRange(kind string) bool { return kind == "SEMVER" || kind == "ECOSYSTEM" }

// Range states ClassifyOSVRanges reports.
const (
	RangeValid             = "valid"
	RangeInvalidInterval   = "invalid_interval"
	RangeUnsupportedSyntax = "unsupported_syntax"
)

// OSVRangeClass is one range of an OSV affected entry with its state, and for a valid range
// whether it holds the version.
type OSVRangeClass struct {
	Range    model.OSVRange
	State    string
	Affected bool
}

// ClassifyOSVRanges classifies an entry's ranges with decidableRanges (candidate classification
// keeps Python commit ranges beside only a version list, which stay undecided there),
// under the same version policy and bound normalization. It separates the two outcomes that
// leave an interval undecidable, unordered or structurally invalid events and a bound the
// policy cannot parse, and decides nothing that classification uses.
func ClassifyOSVRanges(policy VersionPolicy, entry model.OSVAffected, version string) []OSVRangeClass {
	s := &candidateSearch{policy: &policy}
	var out []OSVRangeClass
	for _, scope := range decidableRanges(entry) {
		class := OSVRangeClass{Range: scope, State: RangeUnsupportedSyntax}
		if policy.Compare != nil && versionRange(scope.Type) {
			class.State = s.intervalState(scope.Events)
		}
		if class.State == RangeValid && policy.Valid(version) {
			class.Affected, _ = s.osvInterval(version, scope.Events)
		}
		out = append(out, class)
	}
	return out
}

// intervalState walks events as osvInterval does and names why they cannot be evaluated.
func (s *candidateSearch) intervalState(events []model.OSVRangeEvent) string {
	if len(events) == 0 {
		return RangeInvalidInterval
	}
	start := ""
	for _, event := range events {
		event = s.osvEvent(event)
		if event.Introduced != "" {
			switch {
			case start != "" || event.Fixed != "" || event.LastAffected != "" || event.Limit != "":
				return RangeInvalidInterval
			case event.Introduced != "0" && !s.validVersion(event.Introduced):
				return RangeUnsupportedSyntax
			}
			start = event.Introduced
			continue
		}
		end, closed := "", 0
		for _, v := range []string{event.Fixed, event.LastAffected, event.Limit} {
			if v != "" {
				end = v
				closed++
			}
		}
		switch {
		case start == "" || closed != 1:
			return RangeInvalidInterval
		case !s.validVersion(end):
			return RangeUnsupportedSyntax
		case start != "0" && s.policy.Compare(start, end) > 0:
			return RangeInvalidInterval
		}
		start = ""
	}
	return RangeValid
}

func (s *candidateSearch) classifyOSV(name, version string) (affected, known bool) {
	return s.classifyEntries(s.osv[name], version)
}

// classifyEntries reports whether OSV affected entries name a version, and whether every
// entry could be decided for it.
func (s *candidateSearch) classifyEntries(entries []model.OSVAffected, version string) (affected, known bool) {
	known = true
	for _, entry := range entries {
		if len(entry.Ranges) == 0 && len(entry.Versions) == 0 {
			known = false
		}
		for _, exact := range entry.Versions {
			if !s.validVersion(exact) {
				// A stable candidate never equals a listed pre-release.
				if _, pre := s.preRelease(exact); !pre || !s.policy.Stable(version) {
					known = false
				}
				continue
			}
			if s.policy.Compare(exact, version) == 0 {
				return true, true
			}
		}
		for _, scope := range entry.Ranges {
			if !versionRange(scope.Type) {
				known = false
				continue
			}
			hit, complete := s.osvInterval(version, scope.Events)
			if hit {
				return true, true
			}
			known = known && complete
		}
	}
	return false, known
}

func (s *candidateSearch) osvInterval(version string, events []model.OSVRangeEvent) (bool, bool) {
	if len(events) == 0 {
		return false, false
	}
	start := ""
	for _, event := range events {
		event = s.osvEvent(event)
		if event.Introduced != "" {
			if start != "" || event.Fixed != "" || event.LastAffected != "" || event.Limit != "" ||
				event.Introduced != "0" && !s.validVersion(event.Introduced) {
				return false, false
			}
			start = event.Introduced
			continue
		}
		end, closed := "", 0
		for _, v := range []string{event.Fixed, event.LastAffected, event.Limit} {
			if v != "" {
				end = v
				closed++
			}
		}
		if start == "" || closed != 1 || !s.validVersion(end) ||
			start != "0" && s.policy.Compare(start, end) > 0 {
			return false, false
		}
		order := s.policy.Compare(version, end)
		if (start == "0" || s.policy.Compare(version, start) >= 0) && (order < 0 || order == 0 && event.LastAffected != "") {
			return true, true
		}
		start = ""
	}
	return start == "0" || start != "" && s.policy.Compare(version, start) >= 0, true
}

// osvEvent normalizes an advisory bound that the version policy cannot parse but whose order
// against the stable releases the evaluator proposes is exact. An npm bound written with fewer
// than three numeric parts, such as `introduced: "13.0"`, is ordered as `13.0.0`. A pre-release
// bound in an ecosystem whose policy admits only stable releases, such as Composer's
// `6.0.0-BETA1`, orders every stable release exactly as its base release does, so
// `introduced: "6.0.0-BETA1"` becomes `6.0.0` and `last_affected: "6.4.0-RC1"` becomes
// `fixed: "6.4.0"`. Any other unparseable bound keeps the interval incomplete.
func (s *candidateSearch) osvEvent(event model.OSVRangeEvent) model.OSVRangeEvent {
	bound := func(v string) (string, bool) {
		if v == "" || v == "0" || s.validVersion(v) {
			return v, false
		}
		if s.policy.NPM {
			return completeSemver(v), false
		}
		if base, ok := s.preRelease(v); ok {
			return base, true
		}
		return v, false
	}
	event.Introduced, _ = bound(event.Introduced)
	event.Fixed, _ = bound(event.Fixed)
	event.Limit, _ = bound(event.Limit)
	if last, pre := bound(event.LastAffected); pre {
		event.LastAffected, event.Fixed = "", last
	} else {
		event.LastAffected = last
	}
	return event
}

func completeSemver(v string) string {
	parts := strings.Split(v, ".")
	if len(parts) > 2 || slices.ContainsFunc(parts, func(part string) bool {
		return part == "" || strings.Trim(part, "0123456789") != "" || len(part) > 1 && part[0] == '0'
	}) {
		return v
	}
	for len(parts) < 3 {
		parts = append(parts, "0")
	}
	return strings.Join(parts, ".")
}

var preReleaseVersion = regexp.MustCompile(`^(?i)(v?[0-9]+(?:\.[0-9]+){0,3})[-_.]?(?:alpha|a|beta|b|rc|dev)(?:[-_.]?[0-9]+)*$`)

// preRelease returns the base release of a pre-release version in an ecosystem whose policy
// admits only stable releases. Every pre-release orders below its base release.
func (s *candidateSearch) preRelease(v string) (string, bool) {
	if s.policy == nil || s.policy.NPM {
		return "", false
	}
	match := preReleaseVersion.FindStringSubmatch(v)
	if match == nil || !s.validVersion(match[1]) {
		return "", false
	}
	return match[1], true
}

func candidateExactFixes(project model.Project) map[string]map[string][]string {
	if project.Ecosystem != "python" {
		return nil
	}
	result := make(map[string]map[string][]string)
	for _, library := range project.Libraries {
		for _, advisory := range library.Advisories {
			if advisory.PythonFix != nil && advisory.PythonFix.Incomplete || len(advisory.FixVersions) == 0 {
				continue
			}
			if result[library.Name] == nil {
				result[library.Name] = make(map[string][]string)
			}
			id := originalAdvisoryID(advisory.IDs)
			result[library.Name][id] = append(result[library.Name][id], advisory.FixVersions...)
		}
	}
	return result
}

// candidateAdvisoryOSV keeps each Python advisory's own OSV entries for its package, with
// commit ranges dropped as for published advisories. A pip-audit record lists fixed versions
// without an interval, so a later release clears it only through the same advisory's captured
// interval; an advisory without one stays undecided. Entries from the records of aliases count
// only when their ranges hold the installed version, as the audit tool reports.
func candidateAdvisoryOSV(project model.Project, policy *VersionPolicy) map[string]map[string][]model.OSVAffected {
	if project.Ecosystem != "python" {
		return nil
	}
	result := make(map[string]map[string][]model.OSVAffected)
	for _, library := range project.Libraries {
		for _, advisory := range library.Advisories {
			entries := OSVAffectedFor(project.Ecosystem, library.Name, advisory)
			if len(entries) == 0 || policy != nil && !OSVRangesHold(*policy, entries, library.Version) &&
				slices.ContainsFunc(entries, func(entry model.OSVAffected) bool { return entry.Record != "" }) {
				continue
			}
			for i := range entries {
				entries[i].Ranges = besideVersionRange(entries[i])
				entries[i].Record = ""
			}
			if result[library.Name] == nil {
				result[library.Name] = make(map[string][]model.OSVAffected)
			}
			id := originalAdvisoryID(advisory.IDs)
			result[library.Name][id] = append(result[library.Name][id], entries...)
		}
	}
	return result
}

// proposedAdvisories checks captured evidence for an exact release even when
// its installed controller or intermediate is outside the affected copy set.
func (s *candidateSearch) proposedAdvisories(node Node, version string) (string, string) {
	s.loadAdvisories(node.Name)
	if s.packages[node.Name] != nil {
		return s.classifyVersion(Copy{Name: node.Name}, version)
	}
	affected, known := s.classifyOSV(node.Name, version)
	switch {
	case affected:
		return rejected, "affected_release"
	case !known:
		return unknown, "advisory_range_unknown"
	default:
		return clears, ""
	}
}
