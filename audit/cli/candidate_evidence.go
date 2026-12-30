package cli

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/enrich"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/publisher"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// candidateInputsPath holds the gzip-compressed inputs; legacyCandidateInputsPath is where
// builds before Audit 13.02 wrote them uncompressed.
const (
	candidateInputsPath       = "raw/remediation-inputs.json.gz"
	legacyCandidateInputsPath = "raw/remediation-inputs.json"
	candidateInputLimit       = freshness.CandidateEvidenceBytes
)

type candidateEvidence struct {
	evaluator  int
	assessedAt time.Time
	// floor is Audit's own minimum release age, applied whatever the package manager enforces.
	floor    time.Duration
	ctx      context.Context
	inspect  bool
	live     *freshness.CandidateClient
	snapshot freshness.CandidateSnapshot
	// runtimes holds each project's runtime baseline, built once per assessment; lifecycle is
	// the bundle's runtime lifecycle object, derived once for every baseline.
	runtimes map[int]*facts.RuntimeBaseline
	// nextLines are the runtime lines above the target of each baseline that a step can need.
	nextLines    map[int][]string
	phpPlatforms map[int]map[string]string
	lifecycle    *derivedLifecycle
	// trace collects the evaluation ledger into raw/evaluation-trace.jsonl.gz.
	trace bool
	// reevaluate answers a package the saved inputs lack as metadata_limit and records that
	// answer, instead of metadata_missing.
	reevaluate bool
	// projection is the run-wide projection allowance on the run's clock; projectionTime is the
	// time spent in projection fetches and prefetches, in nanoseconds.
	projection     *facts.ProjectionAllowance
	clock          func() time.Time
	projectionTime atomic.Int64
	// publishers is the saved check with the publishers, nil without one.
	publishers *publisher.Saved
}

func newCandidateEvidence(options enrichmentFlags, env Env, rc *runContext, publishers *publisher.Saved) *candidateEvidence {
	if !options.remediationFacts {
		return nil
	}
	now := rc.fetchTime(env)
	live := freshness.NewCandidateClient(now, options.offline, env.packageTransport)
	live.UseRegistry(rc.packageRegistry(env, options.offline))
	live.SetClock(env.Now)
	// Rule: the package-level advisory lookup is an OSV query, so it runs only when OSV is a selected source.
	if slices.Contains(options.selected, enrich.OSV) {
		live.CheckAdvisories(env.advisoryTransport)
	}
	return &candidateEvidence{
		assessedAt: now, floor: options.minReleaseAge, evaluator: recommendationEvaluator, ctx: env.Context, inspect: options.inspectArtifacts, live: live,
		trace: options.evaluationTrace, clock: env.Now, publishers: publishers,
		projection: facts.NewProjectionAllowanceOf(projectionLookupAllowance, facts.ProjectionTimeAllowance, env.Now),
	}
}

// projectionLookupAllowance is the run-wide projection lookup allowance; tests lower it.
var projectionLookupAllowance = facts.ProjectionLookupAllowance

// prefetch warms the registry client with the packuments of the candidatePackages, before
// demand-driven evaluation reads them one at a time.
func (s *candidateEvidence) prefetch(copies facts.ProjectCopies, graph facts.Graph) {
	if s == nil || s.live == nil {
		return
	}
	s.live.Prefetch(s.ctx, candidatePackages(copies, graph))
}

// candidatePackages names the public npm packages whose releases an evaluation of the project reads:
// that of every affected copy and each package on its paths, and those that hold a range the lock
// leaves out. No release is looked up for a copy no declared root reaches (facts.Unreached).
func candidatePackages(copies facts.ProjectCopies, graph facts.Graph) []string {
	nodes := graph.RangeParents()
	for _, copy := range copies.Copies {
		if copy.Status != "affected" || facts.Unreached(graph.Nodes[copy.Location], copies.Ecosystem) {
			continue
		}
		nodes = append(nodes, facts.Node{Name: copy.Name, Public: copy.Public})
		for _, route := range copy.Paths {
			for _, location := range route.Locations {
				nodes = append(nodes, graph.Nodes[location])
			}
		}
	}
	return npmPackages(copies.Ecosystem, nodes)
}

// broughtPackages names the public npm packages that an affected copy depends on. An evaluation reads
// the releases of most of them, to see what a newer release of the copy would install.
func broughtPackages(copies facts.ProjectCopies, graph facts.Graph) []string {
	affected := map[string]bool{}
	for _, copy := range copies.Copies {
		affected[copy.Location] = copy.Status == "affected"
	}
	var nodes []facts.Node
	for _, edge := range graph.Edges {
		if affected[edge.From] {
			nodes = append(nodes, graph.Nodes[edge.To])
		}
	}
	return npmPackages(copies.Ecosystem, nodes)
}

// npmPackages names the public packages among the nodes that the npm registry serves, each once.
func npmPackages(ecosystem string, nodes []facts.Node) []string {
	var names []string
	for _, node := range nodes {
		if node.Public && freshness.CandidateEcosystem(ecosystem) && freshness.RegistryCandidateKey(ecosystem, node.Name) == "" {
			names = append(names, node.Name)
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// captureTime is the time the live client spent inside registry and advisory fetches.
func (s *candidateEvidence) captureTime() time.Duration {
	if s == nil || s.live == nil {
		return 0
	}
	return s.live.CaptureTime()
}

// fetchedAt writes when a list was read, "" when that was not saved.
func fetchedAt(at time.Time) string {
	if at.IsZero() {
		return ""
	}
	return at.UTC().Format(time.RFC3339)
}

func (s *candidateEvidence) Releases(node facts.Node) facts.ReleaseSnapshot {
	if !node.Public || !freshness.CandidateEcosystem(node.Ecosystem) {
		return facts.ReleaseSnapshot{Reason: "registry_ineligible"}
	}
	key := freshness.RegistryCandidateKey(node.Ecosystem, node.Name)
	pkg, ok := s.snapshot.Packages[node.Name]
	if key != "" {
		pkg, ok = s.snapshot.Registries[key]
		if s.live != nil {
			pkg, ok = s.live.RegistryPackage(s.ctx, node.Ecosystem, node.Name, node.Public), true
		}
	} else if s.live != nil {
		pkg, ok = s.live.Package(s.ctx, node.Name, node.Public), true
	}
	if !ok && s.reevaluate {
		pkg, ok = s.limited(key, node.Name), true
	}
	if !ok {
		return facts.ReleaseSnapshot{Reason: "metadata_missing"}
	}
	result := facts.ReleaseSnapshot{
		Complete: pkg.Complete, Reason: pkg.Reason, Releases: make(map[string]facts.Release, len(pkg.Releases)),
		AdvisoriesComplete: pkg.AdvisoriesChecked, Fetched: fetchedAt(pkg.Fetched),
	}
	for _, advisory := range pkg.Advisories {
		result.Advisories = append(result.Advisories, facts.PackageAdvisory{ID: advisory.ID, Affected: advisory.Affected})
	}
	if s.publishers != nil {
		_, stated, _ := s.publishers.Of(model.ProjectEcosystem(node.Ecosystem), node.Name)
		for _, a := range stated {
			if a.Blocked(node.Name) != nil {
				result.Advisories = append(result.Advisories, facts.PackageAdvisory{ID: a.ID, Severity: publisherSeverity(a.Advisory),
					Affected:  a.Blocked(node.Name, publisher.Affected),
					Undecided: a.Blocked(node.Name, publisher.Undecided)})
			}
		}
	}
	for version, release := range pkg.Releases {
		if key != "" {
			result.Releases[version] = foreignRelease(node, release)
			continue
		}
		bundled := release.Bundled
		if bundled == nil && release.Omitted("bundled") {
			bundled = []string{}
		}
		deprecated := release.Deprecated
		if deprecated == nil && release.Omitted("deprecated") {
			no := false
			deprecated = &no
		}
		result.Releases[version] = facts.Release{
			Source: "npm-registry", Artifact: release.Integrity,
			Dependencies:         knownSelectors(release, "dependencies", release.Dependencies),
			OptionalDependencies: knownSelectors(release, "optional_dependencies", release.OptionalDependencies),
			PeerDependencies:     knownSelectors(release, "peer_dependencies", release.PeerDependencies),
			OptionalPeers:        release.OptionalPeers,
			// npm and pnpm apply overrides only from the project's root manifest, so the
			// overrides a dependency release publishes never change how it installs.
			Overrides: map[string]string{},
			Engines:   knownSelectors(release, "engines", release.Engines),
			Bundled:   bundled, Deprecated: deprecated, Published: release.Published,
		}
	}
	return result
}

// ProjectionReleases answers a projection's lookup of a package outside the lock. A live run
// charges a lookup that needs a fetch to the projection allowance, not the capture's, and saves
// each stop with the inputs; replay reads the saved stop, so it stops at the same package.
func (s *candidateEvidence) ProjectionReleases(node facts.Node) facts.ReleaseSnapshot {
	if !node.Public || !freshness.CandidateEcosystem(node.Ecosystem) {
		return facts.ReleaseSnapshot{Reason: "registry_ineligible"}
	}
	key := freshness.RegistryCandidateKey(node.Ecosystem, node.Name)
	stop := key
	if stop == "" {
		stop = node.Name
	}
	if s.live == nil {
		if reason, ok := s.snapshot.ProjectionStops[stop]; ok {
			return facts.ReleaseSnapshot{Reason: reason}
		}
		return s.Releases(node)
	}
	if reason, ok := s.live.ProjectionStop(stop); ok {
		return facts.ReleaseSnapshot{Reason: reason}
	}
	if !s.live.Has(node.Ecosystem, node.Name) {
		if reason := s.projection.Take(); reason != "" {
			s.live.RecordProjectionStop(stop, reason)
			return facts.ReleaseSnapshot{Reason: reason}
		}
		start := s.now()
		s.live.ProjectionPackage(s.ctx, node.Ecosystem, node.Name)
		s.projectionTime.Add(int64(s.now().Sub(start)))
	}
	return s.Releases(node)
}

// PrefetchProjection warms the shared cache with a projected package's npm packument and the
// first page of its OSV advisories. The evaluator reads both again in its deterministic order,
// which does all the accounting. Nothing is fetched once the projection allowance or its wall
// time is spent, or for a package whose lookup already stopped.
func (s *candidateEvidence) PrefetchProjection(node facts.Node) {
	if s.live == nil || !node.Public || !freshness.CandidateEcosystem(node.Ecosystem) || s.projection.Spent() {
		return
	}
	stop := freshness.RegistryCandidateKey(node.Ecosystem, node.Name)
	if stop == "" {
		stop = node.Name
	}
	if _, stopped := s.live.ProjectionStop(stop); stopped {
		return
	}
	start := s.now()
	ecosystem := node.Ecosystem
	if freshness.RegistryCandidateKey(node.Ecosystem, node.Name) == "" {
		s.live.WarmPackage(s.ctx, node.Name)
		ecosystem = "npm"
	}
	s.live.WarmAdvisories(s.ctx, ecosystem, node.Name)
	s.projectionTime.Add(int64(s.now().Sub(start)))
}

func (s *candidateEvidence) now() time.Time {
	if s.clock == nil {
		return time.Time{}
	}
	return s.clock()
}

// projectionDuration is the time spent in projection fetches and prefetches.
func (s *candidateEvidence) projectionDuration() time.Duration {
	if s == nil {
		return 0
	}
	return time.Duration(s.projectionTime.Load())
}

func knownSelectors(release freshness.CandidateRelease, field string, value map[string]string) map[string]string {
	if value == nil && release.Omitted(field) {
		return map[string]string{}
	}
	return value
}

// savedNeed is what a release that the evaluation has looked up needs of the runtime, as RuntimeNeed
// says; held is false for another release. It makes no request and adds nothing to the inputs.
func (s *candidateEvidence) savedNeed(ecosystem, name, version string) (need map[string]string, held bool) {
	snapshot := s.snapshot
	if s.live != nil {
		snapshot = s.live.Snapshot()
	}
	pkg, _ := snapshot.Package(ecosystem, name)
	release, held := pkg.Releases[version]
	return release.RuntimeNeed(), held
}

func (s *candidateEvidence) Inspect(node facts.Node, version string) facts.ArchiveSnapshot {
	if !s.inspect || !node.Public || !freshness.CandidateEcosystem(node.Ecosystem) || freshness.RegistryCandidateKey(node.Ecosystem, node.Name) != "" {
		return facts.ArchiveSnapshot{Reason: "bundle_unverified"}
	}
	archive, ok := s.snapshot.Artifacts[node.Name+"@"+version]
	if s.live != nil {
		archive, ok = s.live.Inspect(s.ctx, node.Name, version, node.Public), true
	}
	if !ok {
		return facts.ArchiveSnapshot{Reason: "bundle_unverified"}
	}
	result := facts.ArchiveSnapshot{
		Complete: archive.Complete, Reason: archive.Reason, Integrity: archive.Integrity, RootVerified: archive.RootVerified,
	}
	for _, pkg := range archive.Packages {
		result.Packages = append(result.Packages, facts.ArchivePackage{
			Path: pkg.Path, Name: pkg.Name, Version: pkg.Version, Terminal: pkg.Terminal,
		})
	}
	return result
}

// limited records a metadata_limit answer for a package the saved inputs lack, so the
// re-evaluated bundle replays to the same result.
func (s *candidateEvidence) limited(key, name string) freshness.CandidatePackage {
	pkg := freshness.CandidatePackage{Reason: "metadata_limit"}
	if key != "" {
		if s.snapshot.Registries == nil {
			s.snapshot.Registries = map[string]freshness.CandidatePackage{}
		}
		s.snapshot.Registries[key] = pkg
	} else {
		s.snapshot.Packages[name] = pkg
	}
	return pkg
}

// encode returns the gzip-compressed inputs. The 256 MiB evidence limit applies to the
// decompressed bytes.
func (s *candidateEvidence) encode() ([]byte, error) {
	if s.live != nil {
		s.snapshot = s.live.Snapshot()
	}
	plain, err := freshness.EncodeCandidateSnapshot(s.snapshot)
	if err != nil {
		return nil, err
	}
	return gzipBytes(plain)
}

// gzipBytes compresses deterministically: no file name, no modification time, default level.
func gzipBytes(plain []byte) ([]byte, error) {
	var out bytes.Buffer
	writer, err := gzip.NewWriterLevel(&out, gzip.DefaultCompression)
	if err != nil {
		return nil, err
	}
	if _, err := writer.Write(plain); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// gunzipBytes decompresses one gzip member within limit bytes, refusing a stream past the
// limit before buffering it (schema.Gunzip).
func gunzipBytes(data []byte, limit int64) ([]byte, error) {
	return schema.Gunzip(data, limit, true)
}

func (s *candidateEvidence) useLimitedSnapshot() {
	s.live = nil
	s.snapshot.Artifacts = map[string]freshness.CandidateArchive{}
	for name := range s.snapshot.Registries {
		s.snapshot.Registries[name] = freshness.CandidatePackage{Reason: "metadata_limit"}
	}
	for name := range s.snapshot.Packages {
		s.snapshot.Packages[name] = freshness.CandidatePackage{Reason: "metadata_limit"}
	}
}

func decodeCandidateInputs(path string, data []byte) (freshness.CandidateSnapshot, error) {
	var snapshot freshness.CandidateSnapshot
	var err error
	if path == legacyCandidateInputsPath {
		snapshot, err = freshness.DecodeLegacyCandidateSnapshot(data)
	} else {
		var plain []byte
		if plain, err = gunzipBytes(data, candidateInputLimit); err == nil {
			snapshot, err = freshness.DecodeCandidateSnapshot(plain)
		}
	}
	if err != nil {
		return freshness.CandidateSnapshot{}, errors.New("invalid saved remediation candidate inputs")
	}
	return snapshot, nil
}

func (b *bundle) restoreCandidateInputs() error {
	ref := b.Manifest.CandidateInputs
	if ref == nil {
		return nil
	}
	snapshot, err := decodeCandidateInputs(ref.Path, b.Raw[ref.Path])
	if err != nil {
		return err
	}
	_, inspect := b.Manifest.Run.CandidateOptions()
	b.candidates = &candidateEvidence{inspect: inspect, snapshot: snapshot, reevaluate: b.reevaluate, publishers: b.publisherAnswers()}
	if v := b.Manifest.CandidateEvaluationVersion; v != nil {
		if *v != recommendationEvaluator && !b.reevaluate {
			return errors.New("saved candidate evaluator " + strconv.Itoa(*v) + " differs from this build's " +
				strconv.Itoa(recommendationEvaluator) + "; use --reevaluate to evaluate its saved inputs again")
		}
		when, err := time.Parse(time.RFC3339Nano, b.Manifest.CandidateAssessedAt)
		options := b.Manifest.Run.EffectiveAdvisoryOptions()
		maxAge, ageErr := time.ParseDuration(options.MaxAge)
		if err != nil || ageErr != nil || !snapshot.EligibleAt(when, maxAge, options.Offline) {
			return errors.New("saved release evidence is ineligible at the captured candidate assessment time")
		}
		b.candidates.evaluator, b.candidates.assessedAt = *v, when
		if b.reevaluate {
			b.candidates.evaluator = recommendationEvaluator
		}
		if options.MinReleaseAge != "" {
			b.candidates.floor, _ = time.ParseDuration(options.MinReleaseAge)
		}
	} else if b.reevaluate {
		return errors.New("--reevaluate needs a saved candidate assessment time, which bundles of the first candidate evaluator lack")
	} else if len(snapshot.Registries) != 0 {
		return errors.New("legacy candidate evaluator cannot use non-npm registry inputs")
	}
	return nil
}

// planTargets marks each library whose project plan moves it to a release other than the
// record's lowest fix, so the library table and the plan never disagree silently.
func planTargets(f *model.Findings, candidates []facts.ProjectCandidates) {
	for _, entry := range candidates {
		if entry.Plan == nil {
			continue
		}
		targets := map[string][]string{}
		for _, action := range entry.Plan.Actions {
			if action.Target != "" && action.Action != "runtime-upgrade" && !slices.Contains(targets[action.Package], action.Target) {
				targets[action.Package] = append(targets[action.Package], action.Target)
			}
		}
		for i := range f.Projects {
			project := &f.Projects[i]
			if project.Dir != entry.Dir || project.Ecosystem != entry.Ecosystem {
				continue
			}
			for j := range project.Libraries {
				library := &project.Libraries[j]
				if found := targets[library.Name]; len(found) != 0 && !(len(found) == 1 && found[0] == library.Fix.Target) {
					slices.Sort(found)
					library.PlanTarget = strings.Join(found, ", ")
				}
			}
		}
	}
}

func displayCandidates(f *model.Findings, candidates []facts.ProjectCandidates) {
	f.CandidateReport = nil
	if f.Remediation == nil {
		return
	}
	overview := &model.CandidateOverview{UnknownReasons: map[string]int{}, NoCandidateReasons: map[string]int{}}
	type identity struct{ dir, ecosystem string }
	byProject := make(map[identity][]string)
	for _, entry := range candidates {
		projectCandidateView(overview, entry)
		byProject[identity{entry.Dir, entry.Ecosystem}] = entry.Reasons
		for _, a := range entry.Assessments {
			if a.Status == "unknown" || a.Status == "none-available" {
				var reasons []string
				for _, result := range a.Results {
					if result.Status == "unknown" && result.Reason != "" && !slices.Contains(reasons, result.Reason) {
						reasons = append(reasons, result.Reason)
					}
				}
				overview.Unresolved = append(overview.Unresolved, model.CandidateAssessmentSummary{
					ResultReasons: reasons,
					Project:       entry.Dir, Ecosystem: entry.Ecosystem, Package: a.Record.Name, Version: a.Record.Version,
					Location: a.Location, Reason: a.Reason, Status: a.Status,
				})
			}
			switch a.Status {
			case "none-available":
				overview.NoneAvailable++
				if a.Reason != "" {
					overview.NoCandidateReasons[a.Reason]++
				}
			case "unknown":
				overview.Unknown++
				if a.Reason != "" {
					overview.UnknownReasons[a.Reason]++
				}
			}
		}
		for _, group := range entry.Groups {
			overview.Groups = append(overview.Groups, model.CandidateGroupSummary{
				Project: entry.Dir, Ecosystem: entry.Ecosystem, Action: group.Action, Package: group.Package, Current: group.Current,
				Target: group.Target, ChangeSize: group.ChangeSize, Declared: group.Declared, Scope: group.Scope, Location: group.Location,
				Covered: len(group.Covered), Uncovered: len(group.Uncovered),
			})
		}
	}
	planTargets(f, candidates)
	for _, p := range f.Remediation.Projects {
		if p.Candidates == "" {
			continue
		}
		if reasons, ok := byProject[identity{p.Dir, p.Ecosystem}]; ok {
			p.Reasons = reasons
		}
		overview.Projects = append(overview.Projects, p)
	}
	if len(overview.Projects) == 0 {
		return
	}
	f.CandidateReport = overview
}

// foreignRelease reads a saved release of PyPI or Packagist. A release of another ecosystem states
// nothing.
func foreignRelease(node facts.Node, release freshness.CandidateRelease) facts.Release {
	out := facts.Release{
		Source: freshness.Packagist, Artifact: release.Artifact, Dependencies: release.Dependencies,
		Engines: release.Engines, Deprecated: release.Deprecated,
		Conflicts: release.Conflicts, Provides: release.Provides, Replaces: release.Replaces,
		Ineligible: release.Ineligible, EligibilityUnknown: release.EligibilityUnknown, DependencyReason: release.DependencyReason,
		OptionalDependencies: map[string]string{}, PeerDependencies: map[string]string{}, Overrides: map[string]string{}, Bundled: []string{},
	}
	switch node.Ecosystem {
	case "composer":
		return out
	case "python":
		out.Source = freshness.PyPI
	default:
		return facts.Release{}
	}
	if release.Requirements == nil {
		return out
	}
	out.Dependencies = make(map[string]string)
	for _, raw := range *release.Requirements {
		req, valid := model.ParsePythonRequirement(raw)
		active, known := model.PythonMarker(req.Marker, node.Environment)
		if !valid || !known || active && req.Extras {
			out.Dependencies = nil
			out.DependencyReason = "marker_or_extra_unbound"
			return out
		}
		if !active {
			continue
		}
		if existing := out.Dependencies[req.Name]; existing != "" && existing != "*" {
			if req.Specifier != "*" {
				out.Dependencies[req.Name] = existing + "," + req.Specifier
			}
		} else {
			out.Dependencies[req.Name] = req.Specifier
		}
	}
	return out
}
