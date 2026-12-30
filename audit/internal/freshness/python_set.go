package freshness

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// PythonSetInputs is what the search for one set of Python versions read. A replay searches in it again.
type PythonSetInputs struct {
	// Releases are by TargetKey.
	Releases map[string]model.PythonRelease `json:"releases"`
	Indexes  map[string]PythonIndex         `json:"indexes"`
}

// PythonIndex lists the releases of a package that are not withdrawn, or says why they are unknown.
type PythonIndex struct {
	Fetched  time.Time                      `json:"fetched,omitzero"`
	Releases map[string]model.PythonRelease `json:"releases,omitzero"` // Empty when no release can be taken.
	Reason   string                         `json:"reason,omitempty"`
	// Advisories are all that OSV has for the package, as in CandidatePackage. They are read only
	// for a package of the files.
	Advisories        []CandidateAdvisory `json:"advisories,omitempty"`
	AdvisoriesChecked bool                `json:"advisories_checked,omitempty"`
	AdvisoryReason    string              `json:"advisory_reason,omitempty"`
}

// Rule: a run spends at most pythonSetTime on the requests of the search. What lies beyond is unknown,
// and saved as unknown, so that a replay on another machine gives the same answer.
var pythonSetTime = 2 * time.Minute

var pythonSetReasons = []string{model.PinNoWheel, model.PinTime, model.PinDigest,
	model.NeedsNotStated, model.NeedsUnreadable, "release_identity_unverified",
	"metadata_limit", "metadata_missing", "metadata_unavailable", "metadata_timeout"}

// StartPythonSet marks that the run searches for a set, also when nothing has to be read for it.
func (c *CandidateClient) StartPythonSet() {
	if c.used.PythonSet == nil {
		c.used.PythonSet = &PythonSetInputs{Releases: map[string]model.PythonRelease{}, Indexes: map[string]PythonIndex{}}
	}
}

// withinSet runs one request of the search within its time, and gives the reason when it cannot.
func (c *CandidateClient) withinSet(ctx context.Context, request func(context.Context) string) string {
	if c.setTime >= pythonSetTime {
		return model.PinTime
	}
	start := time.Now()
	bounded, stop := context.WithTimeout(ctx, pythonSetTime-c.setTime)
	defer stop()
	reason := request(bounded)
	c.setTime += time.Since(start)
	switch {
	case reason == offlineMiss:
		return "metadata_missing"
	case reason != "" && bounded.Err() != nil && ctx.Err() == nil:
		return model.PinTime
	}
	return reason
}

// ReadPythonRelease reads what one public PyPI release needs and which Python versions it is for.
func (c *CandidateClient) ReadPythonRelease(ctx context.Context, name, version string) {
	c.StartPythonSet()
	key := TargetKey(name, version)
	if _, read := c.used.PythonSet.Releases[key]; !read {
		c.used.PythonSet.Releases[key] = c.pythonRelease(ctx, name, version)
	}
}

func (c *CandidateClient) pythonRelease(ctx context.Context, name, version string) model.PythonRelease {
	document, held := c.pypiReleases[TargetKey(name, version)]
	if !held {
		if reason := c.withinSet(ctx, func(bounded context.Context) (reason string) {
			document, reason = c.pypiRelease(bounded, name, version)
			return reason
		}); reason != "" {
			return model.PythonRelease{Reason: reason}
		}
	}
	stated := document.stated(name, version)
	if stated.Reason != "" && stated.Reason != model.NeedsNotStated {
		return model.PythonRelease{Reason: stated.Reason}
	}
	release := pythonFiles(document.details.URLs)
	release.Fetched, release.Needs, release.Reason = document.fetched, stated.Requirements, ""
	if python := document.details.Info.RequiresPython; python != nil {
		release.Python = strings.TrimSpace(*python)
	}
	if release.Python != "" && !safeRegistrySpec(release.Python) {
		return model.PythonRelease{Reason: model.NeedsUnreadable}
	}
	if release.Needs == nil {
		release.Needs, release.Reason = c.wheelNeeds(ctx, document.details.URLs, name, version)
	}
	if release.Reason == model.PinNoWheel {
		if release.Needs, release.Source = c.sourceNeeds(ctx, document.details.URLs, name, version); release.Needs != nil {
			release.Reason = ""
		}
	}
	return release
}

// pythonFiles reads the files of one release: the tags of its wheels, when it was published and
// whether all of it is withdrawn.
func pythonFiles(files []pypiFile) model.PythonRelease {
	release := model.PythonRelease{Wheels: model.PythonWheelTags(wheelNames(files)),
		Withdrawn: len(files) > 0 && !slices.ContainsFunc(files, func(f pypiFile) bool { return f.Yanked == nil || !*f.Yanked })}
	for _, file := range files {
		if at := publishedAt(file.Uploaded); at != "" && (release.Published == "" || at < release.Published) {
			release.Published = at
		}
	}
	return release
}

// publishedAt writes a time with whole seconds, so that two of them compare as text.
func publishedAt(value string) string {
	at, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return ""
	}
	return at.UTC().Format(time.RFC3339)
}

// wheelNeeds reads the requirements from the metadata file that PyPI serves beside a wheel. No wheel
// is downloaded. The file counts only with the SHA-256 that PyPI states for it.
func (c *CandidateClient) wheelNeeds(ctx context.Context, files []pypiFile, name, version string) (*[]string, string) {
	wheel, digest := "", ""
	for _, file := range files {
		if !strings.HasSuffix(file.Filename, ".whl") || file.Yanked == nil || *file.Yanked {
			continue
		}
		var stated struct {
			SHA256 string `json:"sha256"`
		}
		_ = json.Unmarshal(file.Metadata, &stated) // PyPI states false for a wheel without the file.
		if wheel == "" || digest == "" && stated.SHA256 != "" {
			wheel, digest = file.URL, stated.SHA256
		}
	}
	switch {
	case wheel == "":
		return nil, model.PinNoWheel
	case !sha256Digest.MatchString(digest) || !onFileServer(wheel, ".whl"):
		return nil, model.NeedsNotStated
	}
	return c.statedNeeds(ctx, name, version, releaseFile{digest: digest, reasons: []string{model.NeedsUnreadable, "release_identity_unverified"},
		fetch: func(bounded context.Context) ([]byte, string) {
			document, reason := c.document(bounded, wheel+".metadata")
			return document.body, reason
		},
		read: func(_ context.Context, body []byte) (*[]string, string) { return metadataNeeds(body, name, version) }})
}

// onFileServer accepts a file of one kind on PyPI's own file server and nothing else.
func onFileServer(address, kind string) bool {
	u, err := url.Parse(address)
	return err == nil && u.Scheme == "https" && u.Host == PyPIFiles && u.User == nil && u.RawQuery == "" && u.Fragment == "" &&
		strings.HasPrefix(u.Path, "/packages/") && strings.HasSuffix(u.Path, kind)
}

// metadataNeeds reads the header of a wheel's metadata file.
func metadataNeeds(body []byte, name, version string) (*[]string, string) {
	var found, release string
	needs := []string{}
	lines := bufio.NewScanner(bytes.NewReader(body))
	lines.Buffer(nil, len(body)+1)
	for lines.Scan() && lines.Text() != "" {
		field, value, _ := strings.Cut(lines.Text(), ":")
		value = strings.TrimSpace(value)
		switch field {
		case "Name":
			found = value
		case "Version":
			release = value
		case "Requires-Dist":
			if _, ok := model.ParsePythonRequirement(value); !ok {
				return nil, model.NeedsUnreadable
			}
			needs = append(needs, value)
		}
	}
	if same, known := model.ComparePythonVersions(release, version); !known || same != 0 || model.PythonPackage(found) != name {
		return nil, "release_identity_unverified"
	}
	slices.Sort(needs)
	return new(slices.Compact(needs)), ""
}

// ReadPythonIndex reads which releases a public PyPI package has, and with advisories also what OSV
// has for it.
func (c *CandidateClient) ReadPythonIndex(ctx context.Context, name string, advisories bool) {
	c.StartPythonSet()
	index, read := c.used.PythonSet.Indexes[name]
	if !read {
		index = c.pythonIndex(ctx, name)
	}
	if advisories && index.Releases != nil && !index.AdvisoriesChecked && index.AdvisoryReason == "" {
		known := c.used.Registries[RegistryCandidateKey("python", name)]
		if !known.AdvisoriesChecked && known.AdvisoryReason == "" {
			known = CandidatePackage{Releases: map[string]CandidateRelease{}}
			if limit := c.withinSet(ctx, func(bounded context.Context) string {
				known = c.attachAdvisories(bounded, known, "python", name)
				return known.AdvisoryReason
			}); limit == model.PinTime {
				known.AdvisoryReason = "advisories_limit"
			}
		}
		index.Advisories, index.AdvisoriesChecked, index.AdvisoryReason = known.Advisories, known.AdvisoriesChecked, known.AdvisoryReason
	}
	c.used.PythonSet.Indexes[name] = index
}

func (c *CandidateClient) pythonIndex(ctx context.Context, name string) PythonIndex {
	var index PythonIndex
	// Reading a large index takes time too.
	if reason := c.withinSet(ctx, func(bounded context.Context) string {
		document, reason := c.document(bounded, "https://"+PyPI+pypiSimple+url.PathEscape(name)+"/")
		if reason == "" {
			index = readPythonIndex(document.body, name)
			index.Fetched, reason = document.fetched, index.Reason
		}
		return reason
	}); reason != "" {
		return PythonIndex{Reason: reason}
	}
	return index
}

// readPythonIndex keeps the releases with a file that is not withdrawn. Without a wheel they have no
// tags.
func readPythonIndex(body []byte, name string) PythonIndex {
	var data struct {
		Name     string   `json:"name"`
		Versions []string `json:"versions"`
		Files    []struct {
			Filename string          `json:"filename"`
			Python   *string         `json:"requires-python"`
			Uploaded string          `json:"upload-time"`
			Yanked   json.RawMessage `json:"yanked"`
		} `json:"files"`
	}
	if json.Unmarshal(body, &data) != nil || model.PythonPackage(data.Name) != name || data.Files == nil || data.Versions == nil {
		return PythonIndex{Reason: "metadata_unavailable"}
	}
	versions := map[string]string{}
	for _, version := range data.Versions {
		if model.IsPythonVersion(version) {
			versions[model.PythonVersionKey(version)] = version
		}
	}
	files, ranges := map[string][]pypiFile{}, map[string]string{}
	for _, file := range data.Files {
		version := fileVersion(file.Filename, name, versions)
		if version == "" || len(file.Yanked) > 0 && string(file.Yanked) != "false" {
			continue
		}
		files[version] = append(files[version], pypiFile{Filename: file.Filename, Yanked: new(false), Uploaded: file.Uploaded})
		if file.Python != nil && safeRegistrySpec(strings.TrimSpace(*file.Python)) {
			ranges[version] = strings.TrimSpace(*file.Python)
		}
	}
	index := PythonIndex{Releases: map[string]model.PythonRelease{}}
	for version, of := range files {
		release := pythonFiles(of)
		release.Python = ranges[version]
		index.Releases[version] = release
	}
	return index
}

// fileVersion gives the version of a file of the package. versions has the package's versions by
// model.PythonVersionKey. A wheel's name states its version. In another name the version stands after
// the package's name, and the longest one that the package has counts.
func fileVersion(file, name string, versions map[string]string) string {
	if parts := strings.Split(file, "-"); strings.HasSuffix(file, ".whl") && len(parts) >= 5 {
		return versions[model.PythonVersionKey(parts[1])]
	}
	for i := range len(file) {
		if file[i] != '-' || model.PythonPackage(file[:i]) != name {
			continue
		}
		rest := file[i+1:]
		for end := strings.LastIndexByte(rest, '.'); end > 0; end = strings.LastIndexByte(rest[:end], '.') {
			if version, found := versions[model.PythonVersionKey(rest[:end])]; found {
				return version
			}
		}
	}
	return ""
}

func validPythonSet(set *PythonSetInputs) bool {
	if set == nil {
		return true
	}
	if set.Releases == nil || set.Indexes == nil {
		return false
	}
	for key, release := range set.Releases {
		name, version, ok := strings.Cut(key, "@")
		if !ok || name == "" || model.PythonPackage(name) != name || !model.IsPythonVersion(version) || !validPythonRelease(release) ||
			(release.Needs == nil) != slices.Contains(pythonSetReasons, release.Reason) || release.Needs != nil && release.Fetched.IsZero() {
			return false
		}
	}
	for name, index := range set.Indexes {
		if name == "" || model.PythonPackage(name) != name || (index.Releases == nil) != slices.Contains(pythonSetReasons, index.Reason) ||
			!validCandidateAdvisories(index.asPackage()) ||
			index.Releases != nil && index.Fetched.IsZero() {
			return false
		}
		for version, release := range index.Releases {
			if !model.IsPythonVersion(version) || !validPythonRelease(release) || release.Needs != nil || release.Reason != "" {
				return false
			}
		}
	}
	return true
}

// asPackage gives the advisories in the form that the package records have.
func (i PythonIndex) asPackage() CandidatePackage {
	out := CandidatePackage{Advisories: i.Advisories, AdvisoriesChecked: i.AdvisoriesChecked, AdvisoryReason: i.AdvisoryReason}
	if i.Releases != nil {
		out.Releases = map[string]CandidateRelease{}
	}
	return out
}

func validPythonRelease(r model.PythonRelease) bool {
	return (r.Source == "" || r.Reason == model.PinNoWheel && slices.Contains(sourceReasons, r.Source)) &&
		validRequirements(r.Needs) && (r.Python == "" || safeRegistrySpec(r.Python)) && r.Published == publishedAt(r.Published) &&
		slices.IsSorted(r.Wheels) && !slices.ContainsFunc(r.Wheels, func(tag string) bool { return !model.PythonWheelTag(tag) })
}
