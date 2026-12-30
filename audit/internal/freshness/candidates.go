package freshness

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

const (
	// CandidateLookups is how many packages one run looks up for its recommendations.
	CandidateLookups       = 2000
	candidateSchema        = "zazzles.audit.candidate-inputs/v1"
	CandidateEvidenceBytes = 256 << 20
)

// CandidateSnapshot contains only evidence accessed during a candidate evaluation.
type CandidateSnapshot struct {
	Schema     string                      `json:"schema"`
	Packages   map[string]CandidatePackage `json:"packages"`
	Artifacts  map[string]CandidateArchive `json:"artifacts"`
	Registries map[string]CandidatePackage `json:"registries,omitempty"`
	// ProjectionStops records each package a projection could not look up because the run-wide
	// projection allowance was spent ("projection_lookups") or its wall time had passed
	// ("projection_time"), keyed by npm package name or registry key, so replay stops there too.
	ProjectionStops map[string]string `json:"projection_stops,omitempty"`
	// PublisherStatus holds what Packagist said about each locked public Composer package.
	PublisherStatus map[string]PublisherStatus `json:"publisher_status,omitempty"`
	// TargetRequirements holds what recommended PyPI releases require, by TargetKey. It is nil when
	// no recommended release was considered, as in bundles of older builds.
	TargetRequirements map[string]TargetRequirements `json:"target_requirements,omitzero"`
	// PythonSet holds what the search for one set of Python versions read. It is nil when no project
	// was searched, as in bundles of older builds.
	PythonSet *PythonSetInputs `json:"python_set_inputs,omitempty"`
}

// Projection stop reasons saved in CandidateSnapshot.ProjectionStops.
const (
	ProjectionLookupsStop = "projection_lookups"
	ProjectionTimeStop    = "projection_time"
)

// CandidatePackage lists evidenced releases; incomplete documents cannot establish exhaustion.
type CandidatePackage struct {
	Fetched  time.Time                   `json:"fetched,omitzero"`
	Complete bool                        `json:"complete"`
	Releases map[string]CandidateRelease `json:"releases"`
	Reason   string                      `json:"reason,omitempty"`
	// Advisories lists every non-withdrawn OSV advisory published for the package, not only
	// those found on installed copies. AdvisoriesChecked distinguishes an evidenced empty
	// list from an absent one; AdvisoryReason says why the list is absent.
	Advisories        []CandidateAdvisory `json:"advisories,omitempty"`
	AdvisoriesChecked bool                `json:"advisories_checked,omitempty"`
	AdvisoryReason    string              `json:"advisory_reason,omitempty"`
	// PublishTimesRead marks a record read by a build that captures release publish times. A
	// cached record without it predates the release-age rule and is fetched again.
	PublishTimesRead bool `json:"publish_times_read,omitempty"`
	// WheelsRead marks a PyPI record read by a build that captures wheel tags.
	WheelsRead bool `json:"wheels_read,omitempty"`
	// Repository is the package's source repository, validated and normalized
	// (model.RepositoryURL): the packument's repository for npm, project_urls for PyPI and
	// source.url for Packagist. Empty when absent or not a plain https URL.
	Repository string `json:"repository,omitempty"`
}

// CandidateRelease keeps nil fields distinct from evidenced empty maps or lists.
type CandidateRelease struct {
	Requirements *[]string `json:"requirements,omitempty"`
	Artifact     string    `json:"artifact,omitempty"`
	// Wheels lists the Python and ABI tags of a PyPI release's wheels, such as cp311-cp311 or
	// cp39-abi3. It is py3-none alone when one wheel serves every Python 3, and empty without a wheel.
	Wheels               []string          `json:"wheels,omitempty"`
	Ineligible           string            `json:"ineligible,omitempty"`
	EligibilityUnknown   string            `json:"eligibility_unknown,omitempty"`
	DependencyReason     string            `json:"dependency_reason,omitempty"`
	Dependencies         map[string]string `json:"dependencies"`
	OptionalDependencies map[string]string `json:"optional_dependencies"`
	PeerDependencies     map[string]string `json:"peer_dependencies"`
	OptionalPeers        []string          `json:"optional_peers,omitempty"`
	// Conflicts, Provides and Replaces carry a Packagist release's conflict constraints and
	// the virtual and replaced package names it declares.
	Conflicts     map[string]string `json:"conflicts,omitempty"`
	Provides      []string          `json:"provides,omitempty"`
	Replaces      []string          `json:"replaces,omitempty"`
	Engines       map[string]string `json:"engines"`
	Overrides     map[string]string `json:"overrides"`
	Bundled       []string          `json:"bundled"`
	Deprecated    *bool             `json:"deprecated"`
	OmittedFields []string          `json:"omitted_fields,omitempty"`
	Tarball       string            `json:"tarball,omitempty"`
	Integrity     string            `json:"integrity,omitempty"`
	// Published is the registry's publish time for the release, normalized to UTC RFC 3339.
	// It is empty when the registry document carried no valid time.
	Published string `json:"published,omitempty"`
}

// Omitted reports whether a self-identifying full release manifest omitted the field.
// A nil field without this evidence remains unknown.
func (r CandidateRelease) Omitted(field string) bool {
	return slices.Contains(r.OmittedFields, field)
}

type candidateLimits struct {
	lookups, archives, entries     int
	metadata, compressed, unpacked int64
	manifest                       int64
	// advisories is the remaining byte budget for OSV advisory pages.
	advisories int64
}

// CandidateClient gathers deterministic evidence in the caller's stable work order.
// It is intended for one audit step and is not concurrent.
type CandidateClient struct {
	now     time.Time
	offline bool
	client  *http.Client
	used    CandidateSnapshot
	limits  candidateLimits
	// withAdvisories is set by CheckAdvisories.
	withAdvisories bool
	osvClient      *http.Client
	// registry fetches registry documents; UseRegistry shares the step's client and cache.
	registry *Registry
	// clock measures capture, the time spent inside registry and advisory fetches.
	clock   func() time.Time
	capture time.Duration
	// publisher holds the abandonment of each Packagist document the evaluation read, so
	// ReadPublisherStatus does not request it again.
	publisher map[string]PublisherStatus
	// targets and targetTime are what ReadTargetRequirements used of its two limits.
	targets    int
	targetTime time.Duration
	// pypiReleases holds each document of one PyPI release that the run read, by TargetKey.
	pypiReleases map[string]pypiDocument
	// setLookups and setTime are what the search for a set of Python versions used of its two limits.
	setLookups int
	setTime    time.Duration
}

// offlineMiss marks a document an offline client could not read from the shared cache.
const offlineMiss = "offline"

// NewCandidateClient prepares an empty evidence set. Registry documents are reused through the
// registry client and its shared cache, never through a prior bundle.
func NewCandidateClient(now time.Time, offline bool, transport http.RoundTripper) *CandidateClient {
	return &CandidateClient{
		now: now.UTC(), offline: offline, client: registryClient(transport),
		registry: NewRegistry(transport, nil, now, offline, 0), clock: time.Now,
		used: CandidateSnapshot{Schema: candidateSchema, Packages: map[string]CandidatePackage{}, Artifacts: map[string]CandidateArchive{}},
		limits: candidateLimits{lookups: CandidateLookups, archives: 50, entries: 20_000, metadata: 1 << 30,
			compressed: 128 << 20, unpacked: 512 << 20, manifest: 1 << 20, advisories: advisoryTotalBytes},
	}
}

// UseRegistry makes the client read registry documents through the step's shared registry
// client, so freshness and candidate capture request each document at most once.
func (c *CandidateClient) UseRegistry(r *Registry) {
	if r != nil {
		c.registry = r
	}
}

// SetClock sets the clock that measures capture time.
func (c *CandidateClient) SetClock(clock func() time.Time) {
	if clock != nil {
		c.clock = clock
	}
}

// CaptureTime is the time spent inside registry and advisory fetches, prefetch included.
func (c *CandidateClient) CaptureTime() time.Duration { return c.capture }

// Prefetch warms the registry client with the packuments of the named public npm packages,
// a few at a time. It only warms: the packages are not added to the evidence set, the lookup
// limit is not charged, and an evaluation reads exactly what it would read without it.
func (c *CandidateClient) Prefetch(ctx context.Context, names []string) {
	if c.offline {
		return
	}
	var addresses []string
	seen := map[string]bool{}
	for _, name := range names {
		if seen[name] || !model.IsNPMPackageName(name) || len(addresses) >= c.limits.lookups {
			continue
		}
		if _, used := c.used.Packages[name]; used {
			continue
		}
		seen[name] = true
		addresses = append(addresses, npmAddress(name))
	}
	if len(addresses) == 0 {
		return
	}
	start := c.clock()
	c.registry.warm(ctx, addresses)
	c.capture += c.clock().Sub(start)
}

// Package returns evidence only for a package whose specific source was proven public.
func (c *CandidateClient) Package(ctx context.Context, name string, eligible bool) CandidatePackage {
	if !eligible || !model.IsNPMPackageName(name) {
		return CandidatePackage{Reason: "registry_ineligible"}
	}
	if record, ok := c.used.Packages[name]; ok {
		return record
	}
	record := c.attachAdvisories(ctx, c.packageEvidence(ctx, name), "npm", name)
	c.used.Packages[name] = record
	return record
}

func (c *CandidateClient) packageEvidence(ctx context.Context, name string) CandidatePackage {
	if c.limits.lookups == 0 {
		return CandidatePackage{Reason: "metadata_limit"}
	}
	c.limits.lookups--
	result, reason := c.document(ctx, npmAddress(name))
	if reason == offlineMiss {
		return CandidatePackage{Reason: "metadata_missing"}
	}
	if reason != "" {
		return CandidatePackage{Reason: reason}
	}
	if result.candidate == nil {
		return CandidatePackage{Reason: "metadata_unavailable"}
	}
	return *result.candidate
}

// document reads one registry document through the shared registry client within the
// per-object limit and the step's remaining metadata budget. It is charged on the stored size,
// whether fetched or read from the cache, as a bounded read of the response would have been.
func (c *CandidateClient) document(ctx context.Context, address string) (registryResult, string) {
	if c.limits.metadata < 1 {
		return registryResult{}, "metadata_limit"
	}
	start := c.clock()
	defer func() { c.capture += c.clock().Sub(start) }()
	return c.charge(c.registry.get(ctx, address))
}

// charge takes one read document from the metadata budget and gives the reason when it cannot
// be used.
func (c *CandidateClient) charge(result registryResult) (registryResult, string) {
	remaining := &c.limits.metadata
	limit := min(responseLimit, *remaining)
	if limit < 1 {
		return registryResult{}, "metadata_limit"
	}
	switch {
	case result.offline:
		return registryResult{}, offlineMiss
	case result.failed && result.timeout:
		return registryResult{}, "metadata_timeout"
	case result.status != http.StatusOK:
		return registryResult{}, "metadata_unavailable"
	}
	readLimit := min(limit+1, *remaining)
	read := min(result.size, readLimit)
	*remaining -= read
	if read > limit || readLimit == limit && read == limit {
		return registryResult{}, "metadata_limit"
	}
	if result.failed {
		return registryResult{}, "metadata_unavailable"
	}
	return result, ""
}

// get fetches one artifact directly within its per-object limit and the step's remaining budget.
func (c *CandidateClient) get(ctx context.Context, address, accept string, perObject int64, remaining *int64, category string) ([]byte, string) {
	limit := min(perObject, *remaining)
	if limit < 1 {
		return nil, category + "_limit"
	}
	start := c.clock()
	defer func() { c.capture += c.clock().Sub(start) }()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, category + "_unavailable"
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "zazzles-audit")
	if category == "artifact" {
		req.Header.Set("Accept-Encoding", "identity")
	}
	c.registry.store.Request(cachedir.Registry)
	response, err := c.client.Do(req)
	if err != nil {
		return nil, category + "_unavailable"
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, category + "_unavailable"
	}
	if response.ContentLength > limit {
		return nil, category + "_limit"
	}
	// If there is room in the step budget, reserve one byte to distinguish a full object from truncation.
	readLimit := min(limit+1, *remaining)
	body, err := io.ReadAll(io.LimitReader(response.Body, readLimit))
	*remaining -= int64(len(body))
	if int64(len(body)) > limit || readLimit == limit && int64(len(body)) == limit {
		return nil, category + "_limit"
	}
	if err != nil {
		return nil, category + "_unavailable"
	}
	return body, ""
}

// Snapshot returns the normalized evidence used by the current step.
func (c *CandidateClient) Snapshot() CandidateSnapshot { return c.used }

// DecodeCandidateSnapshot validates candidate evidence written by this build before replay.
func DecodeCandidateSnapshot(data []byte) (CandidateSnapshot, error) {
	return decodeCandidateSnapshot(data, false)
}

// DecodeLegacyCandidateSnapshot validates candidate evidence an earlier build wrote, with
// explicit nulls and omitted_fields lists.
func DecodeLegacyCandidateSnapshot(data []byte) (CandidateSnapshot, error) {
	return decodeCandidateSnapshot(data, true)
}

func decodeCandidateSnapshot(data []byte, legacy bool) (CandidateSnapshot, error) {
	var snapshot CandidateSnapshot
	invalid := errors.New("invalid candidate evidence")
	if len(data) > CandidateEvidenceBytes || json.Unmarshal(data, &snapshot) != nil ||
		snapshot.Schema != candidateSchema || snapshot.Packages == nil || snapshot.Artifacts == nil {
		return CandidateSnapshot{}, invalid
	}
	encode := EncodeCandidateSnapshot
	if legacy {
		encode = encodeLegacyCandidateSnapshot
	}
	canonical, err := encode(snapshot)
	if err != nil || !bytes.Equal(canonical, data) {
		return CandidateSnapshot{}, invalid
	}
	for name, pkg := range snapshot.Packages {
		if !model.IsNPMPackageName(name) || !validCandidateAdvisories(pkg) || pkg.Complete && (pkg.Releases == nil || pkg.Reason != "") ||
			pkg.Releases != nil && pkg.Fetched.IsZero() ||
			!slices.Contains([]string{"", "metadata_limit", "metadata_missing", "metadata_expired", "metadata_unavailable", "metadata_incomplete", "metadata_timeout"}, pkg.Reason) {
			return CandidateSnapshot{}, invalid
		}
		for version, release := range pkg.Releases {
			if !validCandidateRelease(name, version, release) || !legacy && len(release.OmittedFields) != 0 {
				return CandidateSnapshot{}, invalid
			}
		}
	}
	for key, pkg := range snapshot.Registries {
		ecosystem, _ := splitRegistryKey(key)
		if ecosystem == "" || !validCandidateAdvisories(pkg) || pkg.Complete && (pkg.Releases == nil || pkg.Reason != "") ||
			pkg.Releases != nil && pkg.Fetched.IsZero() ||
			!slices.Contains([]string{"", "metadata_limit", "metadata_missing", "metadata_expired", "metadata_unavailable", "metadata_incomplete", "metadata_timeout"}, pkg.Reason) {
			return CandidateSnapshot{}, invalid
		}
		for version, release := range pkg.Releases {
			if !validRegistryRelease(ecosystem, version, release) {
				return CandidateSnapshot{}, invalid
			}
		}
	}
	for key, reason := range snapshot.ProjectionStops {
		ecosystem, _ := splitRegistryKey(key)
		if !model.IsNPMPackageName(key) && ecosystem == "" || reason != ProjectionLookupsStop && reason != ProjectionTimeStop {
			return CandidateSnapshot{}, invalid
		}
	}
	for name, status := range snapshot.PublisherStatus {
		if !model.IsComposerPackage(name) || status.Reason != "" && (status.Abandoned || status.Replacement != "") ||
			!status.Abandoned && status.Replacement != "" || status.Replacement != model.CleanText(status.Replacement) ||
			!slices.Contains(publisherStatusReasons, status.Reason) {
			return CandidateSnapshot{}, invalid
		}
	}
	for key, target := range snapshot.TargetRequirements {
		if !validTargetRequirements(key, target) {
			return CandidateSnapshot{}, invalid
		}
	}
	if !validPythonSet(snapshot.PythonSet) {
		return CandidateSnapshot{}, invalid
	}
	for key, archive := range snapshot.Artifacts {
		at := strings.LastIndex(key, "@")
		if at <= 0 {
			return CandidateSnapshot{}, invalid
		}
		name, version := key[:at], key[at+1:]
		release, ok := snapshot.Packages[name].Releases[version]
		if !ok || !validCandidateArchive(name, version, release, archive) {
			return CandidateSnapshot{}, invalid
		}
	}
	return snapshot, nil
}

func readCandidatePackage(data []byte, name string, fetched time.Time) CandidatePackage {
	var input struct {
		Name       string                     `json:"name"`
		Versions   map[string]json.RawMessage `json:"versions"`
		Time       map[string]any             `json:"time"`
		Repository json.RawMessage            `json:"repository"`
	}
	if json.Unmarshal(data, &input) != nil || input.Name != name || input.Versions == nil {
		return CandidatePackage{Reason: "metadata_unavailable"}
	}
	record := CandidatePackage{Fetched: fetched, Complete: true, PublishTimesRead: true,
		Releases: make(map[string]CandidateRelease, len(input.Versions)), Repository: npmRepository(input.Repository)}
	for version, raw := range input.Versions {
		release, ok := readCandidateRelease(raw, name, version)
		if !ok {
			record.Complete, record.Reason = false, "metadata_incomplete"
			continue
		}
		if text, isText := input.Time[version].(string); isText {
			if published, err := time.Parse(time.RFC3339Nano, text); err == nil {
				release.Published = published.UTC().Format(time.RFC3339Nano)
			}
		}
		record.Releases[version] = release
	}
	return record
}

// npmRepository reads a packument's repository field, a string or an object with a url.
func npmRepository(raw json.RawMessage) string {
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return model.RepositoryURL(text)
	}
	var object struct {
		URL string `json:"url"`
	}
	if json.Unmarshal(raw, &object) == nil {
		return model.RepositoryURL(object.URL)
	}
	return ""
}

func readCandidateRelease(data json.RawMessage, name, version string) (CandidateRelease, bool) {
	var fields map[string]json.RawMessage
	if !model.IsVersion(version) || json.Unmarshal(data, &fields) != nil || fields == nil ||
		!optionalIdentity(fields, "name", name) || !optionalIdentity(fields, "version", version) {
		return CandidateRelease{}, false
	}
	release := CandidateRelease{
		Dependencies: candidateSelectors(fields["dependencies"]), OptionalDependencies: candidateSelectors(fields["optionalDependencies"]),
		PeerDependencies: candidateSelectors(fields["peerDependencies"]), Engines: candidateSelectors(fields["engines"]),
		Overrides: candidateSelectors(fields["overrides"]), Deprecated: candidateDeprecated(fields["deprecated"]),
	}
	release.Bundled = candidateBundled(fields, release.Dependencies, release.OptionalDependencies)
	release.OptionalPeers = candidateOptionalPeers(fields["peerDependenciesMeta"], release.PeerDependencies)
	var dist struct{ Tarball, Integrity string }
	if json.Unmarshal(fields["dist"], &dist) == nil && canonicalCandidateTarball(name, version, dist.Tarball) {
		release.Tarball, release.Integrity = dist.Tarball, canonicalIntegrity(dist.Integrity)
		if fields["name"] != nil && fields["version"] != nil {
			release.OmittedFields = omittedCandidateFields(fields)
		}
	}
	return release, true
}

func omittedCandidateFields(fields map[string]json.RawMessage) []string {
	var omitted []string
	for _, field := range []struct{ saved, registry string }{
		{"bundled", "bundleDependencies"}, {"dependencies", "dependencies"}, {"deprecated", "deprecated"},
		{"engines", "engines"}, {"optional_dependencies", "optionalDependencies"}, {"overrides", "overrides"},
		{"peer_dependencies", "peerDependencies"},
	} {
		if _, present := fields[field.registry]; !present && (field.saved != "bundled" || fields["bundledDependencies"] == nil) {
			omitted = append(omitted, field.saved)
		}
	}
	return omitted
}

func optionalIdentity(fields map[string]json.RawMessage, key, want string) bool {
	raw, present := fields[key]
	if !present {
		return true
	}
	var value string
	return json.Unmarshal(raw, &value) == nil && value == want
}

func canonicalCandidateTarball(name, version, value string) bool {
	if !model.IsNPMPackageName(name) || !model.IsVersion(version) {
		return false
	}
	base := name[strings.LastIndex(name, "/")+1:]
	return value == registry+name+"/-/"+base+"-"+version+".tgz"
}

var candidateSelector = regexp.MustCompile(`^[a-zA-Z0-9@/._+*^~<>=| :-]+$`)

func candidateSelectors(raw json.RawMessage) map[string]string {
	var values map[string]string
	if json.Unmarshal(raw, &values) != nil {
		return nil
	}
	for key, value := range values {
		if !model.IsNPMPackageName(key) || !validCandidateSelector(value) {
			return nil
		}
	}
	return values
}

func validCandidateSelector(value string) bool {
	if len(value) > 256 || !candidateSelector.MatchString(value) {
		return false
	}
	// Registry aliases may contain a scoped package path. Other URL and path declarations
	// are unavailable for static registry evaluation and may contain secrets.
	if alias, ok := strings.CutPrefix(value, "npm:"); ok {
		at := strings.LastIndex(alias, "@")
		return at > 0 && model.IsNPMPackageName(alias[:at]) && !strings.ContainsAny(alias[at+1:], "/:@") &&
			candidateSelector.MatchString(alias[at+1:])
	}
	return !strings.ContainsAny(value, "/:@")
}

func candidateDeprecated(raw json.RawMessage) *bool {
	var value any
	if json.Unmarshal(raw, &value) != nil {
		return nil
	}
	switch v := value.(type) {
	case string:
		marked := strings.TrimSpace(v) != ""
		return &marked
	case bool:
		return &v
	default:
		return nil
	}
}

func candidateBundled(fields map[string]json.RawMessage, dependencies, optional map[string]string) []string {
	read := func(raw json.RawMessage) []string {
		var names []string
		if json.Unmarshal(raw, &names) == nil && names != nil {
			for _, name := range names {
				if !model.IsNPMPackageName(name) {
					return nil
				}
			}
		} else {
			switch string(raw) {
			case "false":
				return []string{}
			case "true":
				if dependencies == nil || optional == nil {
					return nil
				}
				names = []string{}
				for name := range dependencies {
					names = append(names, name)
				}
				for name := range optional {
					names = append(names, name)
				}
			default:
				return nil
			}
		}
		slices.Sort(names)
		return slices.Compact(names)
	}
	first, okFirst := fields["bundleDependencies"]
	second, okSecond := fields["bundledDependencies"]
	if !okFirst {
		return read(second)
	}
	names := read(first)
	if okSecond {
		alternative := read(second)
		if names == nil || alternative == nil || !slices.Equal(names, alternative) {
			return nil
		}
	}
	return names
}

func validCandidateRelease(name, version string, release CandidateRelease) bool {
	if !model.IsVersion(version) || release.Requirements != nil || release.Artifact != "" || release.Ineligible != "" ||
		release.EligibilityUnknown != "" || release.DependencyReason != "" ||
		release.Tarball != "" && !canonicalCandidateTarball(name, version, release.Tarball) ||
		release.Integrity != "" && (release.Tarball == "" || canonicalIntegrity(release.Integrity) != release.Integrity) {
		return false
	}
	for _, fields := range []map[string]string{release.Dependencies, release.OptionalDependencies, release.PeerDependencies, release.Engines, release.Overrides} {
		for key, value := range fields {
			if !model.IsNPMPackageName(key) || !validCandidateSelector(value) {
				return false
			}
		}
	}
	for i, bundled := range release.Bundled {
		if !model.IsNPMPackageName(bundled) || i > 0 && release.Bundled[i-1] >= bundled {
			return false
		}
	}
	for i, omitted := range release.OmittedFields {
		if release.Tarball == "" || i > 0 && release.OmittedFields[i-1] >= omitted {
			return false
		}
		var recorded bool
		switch omitted {
		case "bundled":
			recorded = release.Bundled != nil
		case "dependencies":
			recorded = release.Dependencies != nil
		case "deprecated":
			recorded = release.Deprecated != nil
		case "engines":
			recorded = release.Engines != nil
		case "optional_dependencies":
			recorded = release.OptionalDependencies != nil
		case "overrides":
			recorded = release.Overrides != nil
		case "peer_dependencies":
			recorded = release.PeerDependencies != nil
		default:
			return false
		}
		if recorded {
			return false
		}
	}
	return true
}

// candidateOptionalPeers lists the declared peers that peerDependenciesMeta marks optional.
func candidateOptionalPeers(data json.RawMessage, peers map[string]string) []string {
	var meta map[string]struct {
		Optional bool `json:"optional"`
	}
	if len(data) == 0 || json.Unmarshal(data, &meta) != nil {
		return nil
	}
	var optional []string
	for name, entry := range meta {
		if _, declared := peers[name]; declared && entry.Optional && model.IsNPMPackageName(name) {
			optional = append(optional, name)
		}
	}
	slices.Sort(optional)
	return optional
}

// Has reports whether the evidence set already holds a package, so reading it fetches nothing.
func (c *CandidateClient) Has(ecosystem, name string) bool {
	if key := RegistryCandidateKey(ecosystem, name); key != "" {
		_, ok := c.used.Registries[key]
		return ok
	}
	_, ok := c.used.Packages[name]
	return ok
}

// ProjectionPackage adds a package outside the lock to the evidence set for a projection. The
// caller has charged the lookup to the projection allowance, so the capture's lookup allowance
// is left as it was; the metadata byte allowance is shared.
func (c *CandidateClient) ProjectionPackage(ctx context.Context, ecosystem, name string) {
	if !CandidateEcosystem(ecosystem) {
		return
	}
	before := c.limits.lookups
	c.limits.lookups = max(c.limits.lookups, 1)
	if RegistryCandidateKey(ecosystem, name) != "" {
		c.RegistryPackage(ctx, ecosystem, name, true)
	} else {
		c.Package(ctx, name, true)
	}
	c.limits.lookups = before
}

// ProjectionStop returns the saved stop of a projection lookup, by npm name or registry key.
func (c *CandidateClient) ProjectionStop(key string) (string, bool) {
	reason, ok := c.used.ProjectionStops[key]
	return reason, ok
}

// RecordProjectionStop saves a projection stop with the evidence set.
func (c *CandidateClient) RecordProjectionStop(key, reason string) {
	if c.used.ProjectionStops == nil {
		c.used.ProjectionStops = map[string]string{}
	}
	c.used.ProjectionStops[key] = reason
}

// WarmPackage fetches a public npm packument into the shared registry client so a later read
// finds it in memory. It only warms: nothing is added to the evidence set and no allowance is
// charged. It is safe for concurrent use while no other method of the client runs.
func (c *CandidateClient) WarmPackage(ctx context.Context, name string) {
	if c.offline || !model.IsNPMPackageName(name) {
		return
	}
	if _, used := c.used.Packages[name]; used {
		return
	}
	c.registry.get(ctx, npmAddress(name))
}
