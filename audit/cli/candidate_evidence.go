package cli

import (
	"context"
	"errors"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

const candidateInputsPath = "raw/remediation-inputs.json"
const candidateInputLimit = 32 << 20

type candidateEvidence struct {
	ctx      context.Context
	inspect  bool
	live     *freshness.CandidateClient
	snapshot freshness.CandidateSnapshot
}

func newCandidateEvidence(out string, options enrichmentFlags, env Env) *candidateEvidence {
	if !options.remediationFacts {
		return nil
	}
	var cache freshness.CandidateSnapshot
	if data, err := boundedRawFile(out, freshness.CandidateCacheFile, candidateInputLimit); err == nil {
		cache, _ = freshness.DecodeCandidateSnapshot(data)
	}
	return &candidateEvidence{
		ctx: env.Context, inspect: options.inspectArtifacts,
		live: freshness.NewCandidateClient(env.Now(), options.maxAge, options.offline, env.packageTransport, cache),
	}
}

func (s *candidateEvidence) Releases(node facts.Node) facts.ReleaseSnapshot {
	if !node.Public {
		return facts.ReleaseSnapshot{Reason: "registry_ineligible"}
	}
	pkg, ok := s.snapshot.Packages[node.Name]
	if s.live != nil {
		pkg, ok = s.live.Package(s.ctx, node.Name, node.Public), true
	}
	if !ok {
		return facts.ReleaseSnapshot{Reason: "metadata_missing"}
	}
	result := facts.ReleaseSnapshot{Complete: pkg.Complete, Reason: pkg.Reason, Releases: make(map[string]facts.Release, len(pkg.Releases))}
	for version, release := range pkg.Releases {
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
			Dependencies:         knownSelectors(release, "dependencies", release.Dependencies),
			OptionalDependencies: knownSelectors(release, "optional_dependencies", release.OptionalDependencies),
			PeerDependencies:     knownSelectors(release, "peer_dependencies", release.PeerDependencies),
			Overrides:            knownSelectors(release, "overrides", release.Overrides),
			Engines:              knownSelectors(release, "engines", release.Engines),
			Bundled:              bundled, Deprecated: deprecated,
		}
	}
	return result
}

func knownSelectors(release freshness.CandidateRelease, field string, value map[string]string) map[string]string {
	if value == nil && release.Omitted(field) {
		return map[string]string{}
	}
	return value
}

func (s *candidateEvidence) Inspect(node facts.Node, version string) facts.ArchiveSnapshot {
	if !s.inspect || !node.Public {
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

func (s *candidateEvidence) encode() ([]byte, error) {
	if s.live != nil {
		s.snapshot = s.live.Snapshot()
	}
	return freshness.EncodeCandidateSnapshot(s.snapshot)
}

func (s *candidateEvidence) useLimitedSnapshot() {
	s.live = nil
	s.snapshot.Artifacts = map[string]freshness.CandidateArchive{}
	for name := range s.snapshot.Packages {
		s.snapshot.Packages[name] = freshness.CandidatePackage{Reason: "metadata_limit"}
	}
}

func (b *bundle) restoreCandidateInputs() error {
	ref := b.Manifest.CandidateInputs
	if ref == nil {
		return nil
	}
	data := b.Raw[ref.Path]
	snapshot, err := freshness.DecodeCandidateSnapshot(data)
	if err != nil {
		return errors.New("invalid saved remediation candidate inputs")
	}
	_, inspect := b.Manifest.Run.CandidateOptions()
	b.candidates = &candidateEvidence{inspect: inspect, snapshot: snapshot}
	return nil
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
		byProject[identity{entry.Dir, entry.Ecosystem}] = entry.Reasons
		for _, a := range entry.Assessments {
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
				Target: group.Target, ChangeSize: group.ChangeSize, Declared: group.Declared,
				Covered: len(group.Covered), Uncovered: len(group.Uncovered),
			})
		}
	}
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
