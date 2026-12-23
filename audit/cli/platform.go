package cli

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/platform"
)

const platformEvidencePath = "raw/platform.json"
const platformEvidenceLimit = 4 << 20
const phpEvidenceLimit = 32 << 10

var platformEnvironment = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,39}$`)

func bindPHPRuntimes(fs *flag.FlagSet, paths *[]string) {
	fs.Func("php-runtime-evidence", "captured PHP project runtime evidence JSON (repeatable)", func(value string) error {
		if value == "" || len(*paths) == 100 {
			return errors.New("invalid PHP runtime evidence file")
		}
		*paths = append(*paths, value)
		return nil
	})
}

func readPHPRuntimes(paths []string, projects []model.Project) ([]model.PHPRuntimeEvidence, error) {
	var evidence []model.PHPRuntimeEvidence
	seen := make(map[[2]string]bool)
	for _, source := range paths {
		data, err := readEvidenceRecord(source, "PHP runtime evidence")
		if err != nil {
			return nil, err
		}
		var input model.PHPRuntimeEvidence
		var record runtimeObservationRecord
		if decodePlatform(data, &record) == nil && record.Schema == runtimeObservationSchema && record.Runtime == "php" && record.Version != "" {
			// The record of --runtime-evidence states the same PHP release.
			input = model.PHPRuntimeEvidence{Project: record.Project, Environment: record.Environment, PHP: record.Version}
		} else if decodePlatform(data, &input) != nil {
			return nil, errors.New("invalid PHP runtime evidence values or project")
		}
		if input.SHA256 != "" ||
			!platformEnvironment.MatchString(input.Environment) ||
			(input.PHP == "" && input.ExtMongoDB == "") ||
			(input.PHP != "" && !model.IsVersion(input.PHP)) ||
			(input.ExtMongoDB != "" && !model.IsVersion(input.ExtMongoDB)) ||
			!slices.ContainsFunc(projects, func(p model.Project) bool { return p.Ecosystem == "php" && p.Dir == input.Project }) {
			return nil, errors.New("invalid PHP runtime evidence values or project")
		}
		key := [2]string{input.Project, input.Environment}
		if seen[key] {
			return nil, errors.New("duplicate PHP runtime evidence for project and environment")
		}
		seen[key] = true
		input.SHA256 = digest(data)
		evidence = append(evidence, input)
	}
	slices.SortFunc(evidence, func(a, b model.PHPRuntimeEvidence) int {
		return cmp.Or(cmp.Compare(a.Project, b.Project), cmp.Compare(a.Environment, b.Environment))
	})
	return evidence, nil
}

// readEvidenceRecord reads one runtime evidence record: a regular file of at most 32 KiB in a
// canonical directory. Errors name the record kind.
func readEvidenceRecord(source, kind string) ([]byte, error) {
	abs, err := filepath.Abs(source)
	if err != nil {
		return nil, errors.New("invalid " + kind + " file")
	}
	parent, err := canonicalOutput(filepath.Dir(abs))
	if err != nil {
		return nil, errors.New("could not validate " + kind + " path")
	}
	data, err := boundedRawFile(parent, filepath.Base(abs), phpEvidenceLimit)
	if err != nil {
		return nil, errors.New("could not read " + kind)
	}
	return data, nil
}

// platformWalk is what the platform walk found: the images, its limits and the runtime sites
// lifecycle discovery reads, outside model.Platform.
type platformWalk struct {
	images []model.PlatformImage
	limits []string
	sites  platform.RuntimeSites
}

func (b *bundle) assessPlatform(f *model.Findings, target string, runtimes []model.PHPRuntimeEvidence, now time.Time) platformWalk {
	images, connections, evidenceLimits, sites := platform.DiscoverRuntimes(target)
	walk := platformWalk{images: images, limits: slices.Clone(evidenceLimits), sites: sites}
	// A Yarn project's drivers are read with the declarations saved for it (D-7).
	yarnDeclarations := map[string][]byte{}
	for i, p := range f.Projects {
		if data := b.yarnDeclarationBytes(i); data != nil {
			yarnDeclarations[p.Dir] = data
		}
	}
	drivers, driverLimits := platform.Inventory(target, f.Projects, yarnDeclarations)
	limits := append(evidenceLimits, driverLimits...)
	if len(images)+len(connections)+len(drivers)+len(runtimes)+len(limits) == 0 {
		return walk
	}
	slices.Sort(limits)
	f.Platform = &model.Platform{
		Images: append([]model.PlatformImage{}, images...), Drivers: append([]model.PlatformDriver{}, drivers...),
		Connections: connections, PHPRuntimes: runtimes, Limits: slices.Compact(limits),
	}
	refreshPlatform(f, now)
	return walk
}

func refreshPlatform(f *model.Findings, now time.Time) {
	p := f.Platform
	if p == nil {
		return
	}
	p.AsOf, p.TableSHA256 = now.UTC().Format(time.DateOnly), platform.CompatibilityDataSHA256()
	platform.RefreshImageLifecycle(p.ImageOS, now)
	for i := range p.Drivers {
		driver := &p.Drivers[i]
		driver.ReleaseAgeDays, driver.OldLockedRelease = nil, false
		published, err := time.Parse(time.RFC3339, driver.Published)
		if err != nil {
			published, err = time.Parse(time.DateOnly, driver.Published)
		}
		if err == nil && !published.After(now) {
			days := int(now.Sub(published) / (24 * time.Hour))
			driver.ReleaseAgeDays, driver.OldLockedRelease = &days, days >= 365
		}
	}
	evaluatePlatformCompatibility(f, now)
}

func evaluatePlatformCompatibility(f *model.Findings, now time.Time) {
	p := f.Platform
	var candidates []model.CandidateGroupSummary
	if f.CandidateReport != nil {
		candidates = f.CandidateReport.Groups
	}
	services, checks := platform.Evaluate(p.Images, p.Drivers, p.Connections, p.PHPRuntimes, f.Projects, now.UTC(), candidates...)
	p.Services = append([]model.PlatformService{}, services...)
	p.Compatibility = append([]model.PlatformCompatibility{}, checks...)
}

func decodePlatform(data []byte, dst any) error {
	reader := json.NewDecoder(bytes.NewReader(data))
	reader.DisallowUnknownFields()
	if reader.Decode(dst) != nil || reader.Decode(new(any)) != io.EOF {
		return errors.New("invalid platform evidence")
	}
	return nil
}

func (b *bundle) recordPlatform(f *model.Findings) error {
	delete(b.Raw, platformEvidencePath)
	b.Manifest.PlatformEvidence = nil
	if f.Platform == nil {
		return nil
	}
	data, err := json.Marshal(f.Platform)
	if err != nil {
		return err
	}
	if len(data) > platformEvidenceLimit && f.Platform.ImageOS != nil {
		f.Platform.ImageOS = nil
		f.Platform.Limits = append(f.Platform.Limits, "image_os_evidence_limit")
		slices.Sort(f.Platform.Limits)
		f.Platform.Limits = slices.Compact(f.Platform.Limits)
		data, err = json.Marshal(f.Platform)
		if err != nil {
			return err
		}
	}
	if len(data) > platformEvidenceLimit {
		f.Platform = &model.Platform{
			AsOf: f.Platform.AsOf, TableSHA256: f.Platform.TableSHA256,
			Images: []model.PlatformImage{}, Drivers: []model.PlatformDriver{}, Services: []model.PlatformService{},
			Compatibility: []model.PlatformCompatibility{}, Limits: []string{"platform_evidence_limit"},
		}
		data, err = json.Marshal(f.Platform)
		if err != nil {
			return err
		}
	}
	b.Raw[platformEvidencePath] = data
	b.Manifest.PlatformEvidence = &model.File{Path: platformEvidencePath, SHA256: digest(data)}
	return nil
}

func (b bundle) restorePlatform(f model.Findings) (model.Findings, error) {
	ref := b.Manifest.PlatformEvidence
	if ref == nil {
		if f.Platform != nil {
			return model.Findings{}, errors.New("findings contain unbound platform evidence")
		}
		return f, nil
	}
	var snapshot model.Platform
	if decodePlatform(b.Raw[ref.Path], &snapshot) != nil ||
		f.Platform != nil && !reflect.DeepEqual(f.Platform, &snapshot) {
		return model.Findings{}, errors.New("saved platform evidence differs from the findings")
	}
	f.Platform = &snapshot
	return f, nil
}
