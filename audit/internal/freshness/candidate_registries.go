package freshness

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

const (
	PyPI = "pypi.org"
	// PyPIFiles is PyPI's own file server. Audit reads wheel metadata files and small source archives from it.
	PyPIFiles = "files.pythonhosted.org"
	Packagist = "repo.packagist.org"
)

// pypiSimple starts the path of a package's index.
const pypiSimple = "/simple/"

// CandidateEcosystem reports whether the client reads the registry of a graph node's ecosystem. Ask
// it before an empty RegistryCandidateKey is read as "an npm package". It is an explicit list,
// because each registry needs its own reader here.
func CandidateEcosystem(ecosystem string) bool {
	return model.NPMPackages(ecosystem) || ecosystem == "python" || ecosystem == "composer"
}

// RegistryCandidateKey returns the evidence key of a PyPI or Packagist package. It is empty for an
// npm package, which is kept by its name, and for an ecosystem without a reader.
func RegistryCandidateKey(ecosystem, name string) string {
	switch {
	case ecosystem == "python" && name != "" && model.PythonPackage(name) == name:
		return "python/" + PyPI + "/" + name
	case ecosystem == "composer" && model.IsComposerPackage(name):
		return "composer/" + Packagist + "/" + name
	default:
		return ""
	}
}

// CandidateKey is the key of a package in the candidate inputs: the name of an npm package, else its
// RegistryCandidateKey. It is empty for a package that the client does not read.
func CandidateKey(ecosystem, name string) string {
	if model.NPMPackages(ecosystem) {
		return name
	}
	return RegistryCandidateKey(ecosystem, name)
}

// Package returns the saved answer about a package, without a request.
func (s CandidateSnapshot) Package(ecosystem, name string) (CandidatePackage, bool) {
	packages := s.Registries
	if model.NPMPackages(ecosystem) {
		packages = s.Packages
	}
	pkg, ok := packages[CandidateKey(ecosystem, name)]
	return pkg, ok
}

func splitRegistryKey(key string) (ecosystem, name string) {
	parts := strings.SplitN(key, "/", 3)
	if len(parts) == 3 && RegistryCandidateKey(parts[0], parts[2]) == key {
		return parts[0], parts[2]
	}
	return "", ""
}

// RegistryPackage shares the npm client budgets and uses canonical source keys.
func (c *CandidateClient) RegistryPackage(ctx context.Context, ecosystem, name string, eligible bool) CandidatePackage {
	key := RegistryCandidateKey(ecosystem, name)
	if !eligible || key == "" {
		return CandidatePackage{Reason: "registry_ineligible"}
	}
	if found, ok := c.used.Registries[key]; ok {
		return found
	}
	result := c.attachAdvisories(ctx, c.registryPackageEvidence(ctx, key, ecosystem, name), ecosystem, name)
	if c.used.Registries == nil {
		c.used.Registries = make(map[string]CandidatePackage)
	}
	c.used.Registries[key] = result
	return result
}

func (c *CandidateClient) registryPackageEvidence(ctx context.Context, key, ecosystem, name string) CandidatePackage {
	if c.limits.lookups == 0 {
		return CandidatePackage{Reason: "metadata_limit"}
	}
	c.limits.lookups--
	if ecosystem == "python" {
		// A PyPI record needs one document per release, so an offline client does not
		// assemble it from the cache.
		if c.offline {
			return CandidatePackage{Reason: "metadata_missing"}
		}
		return c.readPyPI(ctx, name)
	}
	result, reason := c.document(ctx, "https://"+Packagist+"/p2/"+name+".json")
	if reason == offlineMiss {
		return CandidatePackage{Reason: "metadata_missing"}
	}
	if reason != "" {
		return CandidatePackage{Reason: reason}
	}
	if c.publisher == nil {
		c.publisher = map[string]PublisherStatus{}
	}
	c.publisher[name] = packagistStatus(result.body, name)
	return readPackagist(result.body, name, result.fetched)
}

type pypiFile struct {
	Filename       string            `json:"filename"`
	Yanked         *bool             `json:"yanked"`
	RequiresPython json.RawMessage   `json:"requires_python"`
	Digests        map[string]string `json:"digests"`
	URL            string            `json:"url"`
	Uploaded       string            `json:"upload_time_iso_8601"`
	Size           int64             `json:"size"`
	// Metadata is false, or holds the SHA-256 of the metadata file beside a wheel.
	Metadata json.RawMessage `json:"core-metadata"`
}

type pypiResponse struct {
	Info struct {
		Name           string            `json:"name"`
		Version        string            `json:"version"`
		RequiresDist   json.RawMessage   `json:"requires_dist"`
		RequiresPython *string           `json:"requires_python"`
		ProjectURLs    map[string]string `json:"project_urls"`
	} `json:"info"`
	Releases map[string][]pypiFile `json:"releases"`
	URLs     []pypiFile            `json:"urls"`
}

var safeArtifactName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._+-]{0,199}$`)
var sha256Digest = regexp.MustCompile(`^[a-f0-9]{64}$`)

func (c *CandidateClient) readPyPI(ctx context.Context, name string) CandidatePackage {
	address := "https://" + PyPI + "/pypi/" + url.PathEscape(name)
	document, reason := c.document(ctx, address+"/json")
	if reason != "" {
		return CandidatePackage{Reason: reason}
	}
	body, fetched := document.body, document.fetched
	var data pypiResponse
	if json.Unmarshal(body, &data) != nil || model.PythonPackage(data.Info.Name) != name || data.Releases == nil {
		return CandidatePackage{Reason: "metadata_unavailable"}
	}
	record := CandidatePackage{Fetched: fetched, Complete: true, WheelsRead: true, Releases: map[string]CandidateRelease{}}
	for _, key := range []string{"Source", "Source Code", "Repository", "Code", "source", "repository"} {
		if repository := model.RepositoryURL(data.Info.ProjectURLs[key]); repository != "" {
			record.Repository = repository
			break
		}
	}
	versions := slices.SortedFunc(maps.Keys(data.Releases), func(a, b string) int {
		if order, ok := model.ComparePythonVersions(a, b); ok && order != 0 {
			return order
		}
		return strings.Compare(a, b)
	})
	for _, version := range versions {
		if !model.IsPythonVersion(version) {
			record.Complete, record.Reason = false, "metadata_incomplete"
			continue
		}
		if !model.StablePythonVersion(version) {
			continue
		}
		files := data.Releases[version]
		release := pypiArtifact(files)
		release.Wheels = model.PythonWheelTags(wheelNames(files))
		if release.Ineligible == "" && release.EligibilityUnknown == "" && release.Artifact != "" && release.DependencyReason == "" {
			switch {
			case c.limits.lookups == 0:
				release.DependencyReason = "metadata_limit"
			default:
				c.limits.lookups--
				document, reason := c.pypiRelease(ctx, name, version)
				if reason != "" {
					release.DependencyReason = reason
				} else {
					// The record is as old as the oldest document it was built from.
					if document.fetched.Before(record.Fetched) {
						record.Fetched = document.fetched
					}
					readPyPIRelease(document.details, name, version, &release)
				}
			}
		}
		record.Releases[version] = release
	}
	return record
}

// pypiAddressKeys are the project links that can hold the source repository, best first.
var pypiAddressKeys = []string{"source", "source code", "sourcecode", "repository", "code", "github", "homepage", "home"}

// PyPIAddresses returns the links of a PyPI project that can hold its source repository, best
// first. Without them reason is offline, no_repository, or failed with a cause. The document is
// the one candidate capture reads; with the shared cache on it is requested once.
func (r *Registry) PyPIAddresses(ctx context.Context, name string) (addresses []string, reason, cause string) {
	result := r.get(ctx, "https://"+PyPI+"/pypi/"+url.PathEscape(name)+"/json")
	switch {
	case result.offline:
		return nil, "offline", ""
	case result.status == http.StatusNotFound:
		return nil, "no_repository", ""
	case result.failed || result.tooLarge:
		return nil, "failed", "request failed"
	case result.status != http.StatusOK:
		return nil, "failed", fmt.Sprintf("HTTP %d", result.status)
	}
	var data struct {
		Info struct {
			Name        string            `json:"name"`
			HomePage    string            `json:"home_page"`
			ProjectURLs map[string]string `json:"project_urls"`
		} `json:"info"`
	}
	if json.Unmarshal(result.body, &data) != nil || model.PythonPackage(data.Info.Name) != name {
		return nil, "failed", "unrecognized response"
	}
	labels := slices.Sorted(maps.Keys(data.Info.ProjectURLs))
	for _, key := range pypiAddressKeys {
		for _, label := range labels {
			if strings.EqualFold(strings.TrimSpace(label), key) {
				addresses = append(addresses, data.Info.ProjectURLs[label])
			}
		}
	}
	return append(addresses, data.Info.HomePage), "", ""
}

func pypiArtifact(files []pypiFile) CandidateRelease {
	release := CandidateRelease{Engines: map[string]string{}}
	if len(files) == 0 {
		release.Ineligible = "artifact_unavailable"
		return release
	}
	var picked []pypiFile
	for _, file := range files {
		if file.Yanked == nil {
			release.EligibilityUnknown = "artifact_status_unknown"
			return release
		}
		if !*file.Yanked {
			picked = append(picked, file)
		}
	}
	if len(picked) == 0 {
		release.Ineligible = "release_yanked"
		return release
	}
	var python *string
	var artifacts []string
	for _, file := range picked {
		if !safeArtifactName.MatchString(file.Filename) || path.Base(file.Filename) != file.Filename ||
			!sha256Digest.MatchString(file.Digests["sha256"]) {
			release.EligibilityUnknown = "artifact_identity_unknown"
			return release
		}
		// An sdist or a Python 3 universal wheel supplies a portable artifact.
		if !strings.HasSuffix(file.Filename, ".tar.gz") && !strings.HasSuffix(file.Filename, "-py3-none-any.whl") &&
			!strings.HasSuffix(file.Filename, "-py2.py3-none-any.whl") {
			continue
		}
		var requirement string
		if file.RequiresPython == nil || json.Unmarshal(file.RequiresPython, &requirement) != nil ||
			requirement != "" && !safeRegistrySpec(requirement) {
			release.EligibilityUnknown = "artifact_runtime_unknown"
			return release
		}
		if python != nil && *python != requirement {
			release.EligibilityUnknown = "artifact_runtime_ambiguous"
			return release
		}
		python = &requirement
		artifacts = append(artifacts, file.Filename+":sha256:"+file.Digests["sha256"])
	}
	if python == nil {
		release.EligibilityUnknown = "artifact_target_unknown"
		return release
	}
	if *python != "" {
		release.Engines["python_full_version"] = *python
	}
	slices.Sort(artifacts)
	release.Artifact = artifacts[0]
	if len(picked) != 1 {
		release.DependencyReason = "artifact_dependencies_ambiguous"
	}
	return release
}

// wheelNames lists the file names of a release that are not withdrawn.
func wheelNames(files []pypiFile) []string {
	var names []string
	for _, file := range files {
		if file.Yanked != nil && !*file.Yanked && safeArtifactName.MatchString(file.Filename) {
			names = append(names, file.Filename)
		}
	}
	return names
}

func readPyPIRelease(details pypiResponse, name, version string, release *CandidateRelease) {
	if release.DependencyReason != "" {
		return
	}
	if model.PythonPackage(details.Info.Name) != name ||
		details.Info.Version != version || len(details.URLs) != 1 || pypiArtifact(details.URLs).Artifact != release.Artifact {
		release.DependencyReason = "release_identity_unverified"
		return
	}
	if details.Info.RequiresPython != nil && *details.Info.RequiresPython != release.Engines["python_full_version"] {
		release.EligibilityUnknown = "artifact_runtime_ambiguous"
		return
	}
	var requirements []string
	if details.Info.RequiresDist == nil || json.Unmarshal(details.Info.RequiresDist, &requirements) != nil {
		release.DependencyReason = "release_dependencies_unknown"
		return
	}
	normalized := []string{}
	for _, requirement := range requirements {
		if _, ok := model.ParsePythonRequirement(requirement); !ok {
			release.Requirements = nil
			release.DependencyReason = "dependency_selector_unknown"
			return
		}
		normalized = append(normalized, strings.TrimSpace(requirement))
	}
	slices.Sort(normalized)
	release.Requirements = new(slices.Compact(normalized))
}

func readPackagist(body []byte, name string, now time.Time) CandidatePackage {
	var data struct {
		Minified string                                  `json:"minified"`
		Packages map[string][]map[string]json.RawMessage `json:"packages"`
	}
	if json.Unmarshal(body, &data) != nil || len(data.Packages) != 1 || data.Packages[name] == nil ||
		data.Minified != "" && data.Minified != "composer/2.0" {
		return CandidatePackage{Reason: "metadata_unavailable"}
	}
	record := CandidatePackage{Fetched: now, Complete: true, Releases: map[string]CandidateRelease{}}
	previous := make(map[string]json.RawMessage)
	for _, delta := range data.Packages[name] {
		fields := delta
		if data.Minified != "" {
			fields = maps.Clone(previous)
			for key, value := range delta {
				if string(value) == `"__unset"` {
					delete(fields, key)
				} else {
					fields[key] = value
				}
			}
			previous = fields
		}
		var actual, version string
		if json.Unmarshal(fields["name"], &actual) != nil || actual != name || json.Unmarshal(fields["version"], &version) != nil {
			record.Complete, record.Reason = false, "metadata_incomplete"
			continue
		}
		if !model.IsComposerStable(version) {
			continue
		}
		if _, duplicate := record.Releases[version]; duplicate {
			record.Complete, record.Reason = false, "metadata_incomplete"
			record.Releases[version] = CandidateRelease{EligibilityUnknown: "release_identity_unverified"}
			continue
		}
		release := CandidateRelease{Dependencies: map[string]string{}, Engines: map[string]string{}}
		if raw, ok := fields["require"]; ok {
			var constraints map[string]string
			if json.Unmarshal(raw, &constraints) != nil || constraints == nil {
				release.Dependencies, release.DependencyReason = nil, "release_dependencies_unknown"
			}
			for key, value := range constraints {
				switch {
				case !safeRegistrySpec(value):
					release.DependencyReason = "dependency_selector_unknown"
				case model.IsComposerPackage(key):
					release.Dependencies[key] = value
				case composerPlatform.MatchString(key):
					release.Engines[key] = value
				default:
					release.DependencyReason = "platform_selector_unknown"
				}
			}
		}
		for _, field := range []string{"conflict", "provide", "replace"} {
			raw, ok := fields[field]
			if !ok || string(raw) == "[]" || string(raw) == "{}" {
				continue
			}
			if !composerRelations(field, raw, &release) {
				release.Conflicts, release.Provides, release.Replaces = nil, nil, nil
				release.DependencyReason = "virtual_or_conflicting_dependency"
				break
			}
		}
		release.Deprecated = candidateDeprecated(fields["abandoned"])
		var source struct {
			URL string `json:"url"`
		}
		if json.Unmarshal(fields["source"], &source) == nil {
			if repository := model.RepositoryURL(source.URL); repository != "" && record.Repository == "" {
				record.Repository = repository
			}
		}
		record.Releases[version] = release
	}
	return record
}

// composerRelations records a release's conflict constraints on packages, and the package
// names it provides or replaces. A platform conflict or any entry outside that shape keeps the
// release's dependencies unknown.
func composerRelations(field string, raw json.RawMessage, release *CandidateRelease) bool {
	var entries map[string]string
	if json.Unmarshal(raw, &entries) != nil || entries == nil {
		return false
	}
	for name, value := range entries {
		if !model.IsComposerPackage(name) || !safeRegistrySpec(value) {
			return false
		}
		switch field {
		case "conflict":
			if release.Conflicts == nil {
				release.Conflicts = map[string]string{}
			}
			release.Conflicts[name] = value
		case "provide":
			release.Provides = append(release.Provides, name)
		case "replace":
			release.Replaces = append(release.Replaces, name)
		}
	}
	slices.Sort(release.Provides)
	slices.Sort(release.Replaces)
	return true
}

var composerPlatform = regexp.MustCompile(`^(php(?:-[a-z0-9-]+)?|(?:ext|lib|composer)-[a-z0-9_.-]+|composer)$`)
var registrySpec = regexp.MustCompile(`^[a-zA-Z0-9._+*~^<>=|!, -]+$`)

func safeRegistrySpec(value string) bool { return len(value) <= 256 && registrySpec.MatchString(value) }

// needEvidence says what a release's own requirement of the runtime is worth beside a reason.
type needEvidence int

const (
	// needNotRead is the answer for a reason without an entry below.
	needNotRead needEvidence = iota
	// needWhenStated: a requirement that is there was read, and one that is missing can have been left out.
	needWhenStated
	// needRead: the requirement was read, also when there is none.
	needRead
)

var (
	ineligibleReasons  = []string{"artifact_unavailable", "release_yanked"}
	eligibilityReasons = []string{"artifact_status_unknown", "artifact_identity_unknown", "artifact_runtime_ambiguous",
		"artifact_runtime_unknown", "artifact_target_unknown", "release_identity_unverified"}
	// dependencyReasons holds every reason why the dependencies of a release are not known.
	dependencyReasons = map[string]needEvidence{
		"": needRead,
		// The requirement is read from the files of the release, before its dependencies.
		"artifact_dependencies_ambiguous": needRead,
		"metadata_limit":                  needRead,
		"metadata_unavailable":            needRead,
		"metadata_timeout":                needRead,
		"release_identity_unverified":     needNotRead,
		// The requirement stands among the dependencies.
		"release_dependencies_unknown":      needWhenStated,
		"dependency_selector_unknown":       needWhenStated,
		"platform_selector_unknown":         needWhenStated,
		"virtual_or_conflicting_dependency": needWhenStated,
	}
	// runtimeSelectors are the names under which the registries with reasons keep that requirement.
	runtimeSelectors = []string{"php", "python_full_version"}
)

// RuntimeNeed returns what a release needs of the runtime: empty when it asks for nothing, nil when its need
// was not read. A registry's answer that Audit could not use has an empty list too.
func (r CandidateRelease) RuntimeNeed() map[string]string {
	if r.Ineligible != "" || r.EligibilityUnknown != "" {
		return nil
	}
	stated := slices.ContainsFunc(runtimeSelectors, func(name string) bool { return r.Engines[name] != "" })
	if evidence := dependencyReasons[r.DependencyReason]; evidence == needNotRead || evidence == needWhenStated && !stated {
		return nil
	}
	if r.Engines == nil && r.Omitted("engines") {
		return map[string]string{}
	}
	return r.Engines
}

func validRegistryRelease(ecosystem, version string, release CandidateRelease) bool {
	_, known := dependencyReasons[release.DependencyReason]
	if release.Integrity != "" || release.Tarball != "" || len(release.OmittedFields) != 0 || !known ||
		release.Ineligible != "" && !slices.Contains(ineligibleReasons, release.Ineligible) ||
		release.EligibilityUnknown != "" && !slices.Contains(eligibilityReasons, release.EligibilityUnknown) {
		return false
	}
	if ecosystem == "python" {
		if !model.StablePythonVersion(version) {
			return false
		}
		if release.Artifact != "" {
			file, hash, ok := strings.Cut(release.Artifact, ":sha256:")
			if !ok || !safeArtifactName.MatchString(file) || !sha256Digest.MatchString(hash) {
				return false
			}
		}
		if slices.ContainsFunc(release.Wheels, func(tag string) bool { return !model.PythonWheelTag(tag) }) {
			return false
		}
		if release.Requirements != nil {
			for _, requirement := range *release.Requirements {
				if _, ok := model.ParsePythonRequirement(requirement); !ok {
					return false
				}
			}
		}
	} else if !model.IsComposerStable(version) || release.Artifact != "" || release.Wheels != nil || release.Requirements != nil {
		return false
	}
	for key, value := range release.Engines {
		if !safeRegistrySpec(value) || ecosystem == "python" && key != "python_full_version" ||
			ecosystem == "composer" && !composerPlatform.MatchString(key) {
			return false
		}
	}
	for name, selector := range release.Dependencies {
		if ecosystem != "composer" || !model.IsComposerPackage(name) || !safeRegistrySpec(selector) {
			return false
		}
	}
	for name, selector := range release.Conflicts {
		if ecosystem != "composer" || !model.IsComposerPackage(name) || !safeRegistrySpec(selector) {
			return false
		}
	}
	for _, names := range [][]string{release.Provides, release.Replaces} {
		for i, name := range names {
			if ecosystem != "composer" || !model.IsComposerPackage(name) || i > 0 && names[i-1] >= name {
				return false
			}
		}
	}
	return release.Bundled == nil && release.OptionalDependencies == nil && release.Overrides == nil && release.PeerDependencies == nil
}

func timeoutError(err error) bool {
	var network net.Error
	return errors.As(err, &network) && network.Timeout()
}

// EligibleAt checks replay evidence against the original assessment time and
// cache policy. Live lookups are stamped at assessment time.
func (s CandidateSnapshot) EligibleAt(assessedAt time.Time, maxAge time.Duration, offline bool) bool {
	eligible := func(fetched time.Time) bool {
		if fetched.IsZero() {
			return true
		}
		age := assessedAt.Sub(fetched)
		return age >= 0 && (age == 0 && !offline || maxAge > 0 && age < maxAge)
	}
	for _, packages := range []map[string]CandidatePackage{s.Packages, s.Registries} {
		for _, p := range packages {
			if !eligible(p.Fetched) {
				return false
			}
		}
	}
	for _, artifact := range s.Artifacts {
		if !eligible(artifact.Fetched) {
			return false
		}
	}
	for _, target := range s.TargetRequirements {
		if !eligible(target.Fetched) {
			return false
		}
	}
	if set := s.PythonSet; set != nil {
		for _, release := range set.Releases {
			if !eligible(release.Fetched) {
				return false
			}
		}
		for _, index := range set.Indexes {
			if !eligible(index.Fetched) {
				return false
			}
		}
	}
	return !assessedAt.IsZero() && maxAge >= 0
}
