package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/maveninv"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/report"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

const (
	digestName       = "digest.md"
	dependenciesName = "dependencies.jsonl"
	digestUnbalanced = depdigest.LimitUnbalanced
	digestOverCap    = depdigest.LimitOverCap
)

// digestFile records digest.md in run.json, with over_cap when it still exceeds its cap.
type digestFile struct {
	Path    string `json:"path"`
	SHA256  string `json:"sha256"`
	OverCap bool   `json:"over_cap,omitempty"`
}

// digestSummary is what finish prints about the digest: the verdict line when it was written,
// or one notice when it was not. plan has the lines about the remediation plan, and planMissing is
// set when its record could not be made or its page could not be drawn.
type digestSummary struct {
	verdict, notice string
	plan            []string
	planMissing     bool
}

// digestOutput is a built digest ready to publish.
type digestOutput struct {
	markdown, records []byte
	overCap           bool
	summary           digestSummary
	unbalanced        bool
	// limit is the run.json limit code recorded when the digest is not written.
	limit string
	// result is the build the files were rendered from, which the report renders too.
	result depdigest.Result
}

// view is what report.html and summary.md read from a digest built in this run: its records
// and the placement's copy states, which are the same build's. nil when the digest was not
// written.
func (d digestOutput) view() *report.Digest {
	if d.unbalanced {
		return nil
	}
	return &report.Digest{Header: d.result.Header, Records: d.result.Records, Copies: d.result.Copies}
}

func withoutDigestLimit(limits []string) []string {
	return slices.DeleteFunc(slices.Clone(limits), isDigestLimit)
}

// isDigestLimit reports whether a limit of run.json says why the digest was not written.
func isDigestLimit(limit string) bool { return limit == digestUnbalanced || limit == digestOverCap }

// digestInput gathers the builder's input from the published findings, the companion and the
// saved raw evidence.
func (b bundle) digestInput(f model.Findings, companion []byte) depdigest.Input {
	in := depdigest.Input{Findings: f, Selection: b.Manifest.Selection, Projects: make([]depdigest.ProjectInput, len(f.Projects)), RuntimeLines: map[string][]string{}}
	// An unbound runtime is checked against every line released at the assessment time.
	schedule, assessed := b.runtimeSnapshot(), b.runtimeAssessedTime()
	for _, runtime := range []string{"node", "php", "python"} {
		in.RuntimeLines[runtime] = schedule.Lines(runtime, assessed)
	}
	if companion != nil {
		var c copyCompanion
		if json.Unmarshal(companion, &c) == nil {
			in.Copies, in.Candidates, in.Evaluator = c.Projects, c.Candidates, c.CandidateEvaluationVersion
		}
	}
	for i, p := range f.Projects {
		in.Projects[i].Policy = versionPolicy(p.Ecosystem)
		if i < len(b.Manifest.Projects) {
			in.Projects[i].Graph, in.Projects[i].Locked = b.lockGraph(i, p)
			in.Projects[i].Usage = b.usageResult(i)
			in.Projects[i].YarnLock, in.Projects[i].YarnLine = b.yarnLine(i, p)
			in.Projects[i].Inventory, in.Projects[i].State = b.inventorySource(i, p)
		}
	}
	in.AssessedAt = b.runtimeAssessedTime()
	in.Notes = func(candidates []facts.ProjectCandidates) []depdigest.Note { return b.digestNotes(f, candidates) }
	in.RuntimeDue = b.runtimeDue
	in.Support = b.recordSupport(f)
	if b.candidates != nil {
		in.Packages = candidateFacts(b.candidates.snapshot)
		in.Trial = b.trialReplay(f, in.Candidates)
		in.Archives = len(b.candidates.snapshot.Artifacts)
	}
	return in
}

// digestInputWithoutTrials is the builder input for rendering stored records: everything but
// the trial replay, which only alternatives need.
func (b bundle) digestInputWithoutTrials(f model.Findings, companion []byte) depdigest.Input {
	full, saved := b, b.candidates
	b.candidates = nil
	in := b.digestInput(f, companion)
	// The notes read the saved package records, which are here without a trial.
	in.Notes = func(candidates []facts.ProjectCandidates) []depdigest.Note { return full.digestNotes(f, candidates) }
	in.RuntimeDue = full.runtimeDue
	if saved != nil {
		in.Packages = candidateFacts(saved.snapshot)
		in.Archives = len(saved.snapshot.Artifacts)
	}
	return in
}

// inventorySource says where the packages of a project with a saved inventory come from, nil for
// another project, and what the run saved about a project that needs an inventory. Without raw/ the source has
// the digest of the inventory only.
func (b bundle) inventorySource(i int, p model.Project) (*depdigest.InventorySource, *depdigest.InventoryState) {
	saved := b.Manifest.Projects[i].Inventory
	if saved == nil {
		return nil, nil
	}
	source := &depdigest.InventorySource{SHA256: saved.SHA256}
	packages, err := inventory.Decode(b.Raw[saved.Path])
	if err != nil {
		return source, nil
	}
	state := depdigest.StateOf(p, &packages)
	source.Level, source.Incomplete, source.Provided = packages.Level, packages.Incomplete(), maveninv.Provided(packages)
	source.File, source.FileSHA256 = packages.SuppliedFile()
	if len(packages.Modules) > 0 {
		source.Manifest, source.Modules = packages.Modules[0].Manifest, len(packages.Modules)-1
	}
	source.Releases = map[string][]string{}
	for _, r := range packages.Releases {
		source.Releases[r.Name] = r.Versions
	}
	if policy := b.inventoryAgePolicy(packages); policy.Minutes > 0 {
		source.MinReleaseAge = policy.Minutes
		source.AgeState = func(name, version string) string {
			for _, r := range packages.Releases {
				if r.Name == name {
					return maveninv.AgeState(r, version, policy)
				}
			}
			return "unknown"
		}
	}
	for _, l := range packages.Limits {
		// A kind without words stands in no report, so nothing sends the reader to its names.
		if l.Kind != inventory.Supplied && len(l.Subjects) > 0 && model.InventoryLimit(l.Kind, l.Subjects) != "" {
			source.Path = saved.Path
		}
	}
	return source, &state
}

// lockGraph reads the saved lockfile graph of a Node project, and the resolved and integrity
// values of an npm lockfile.
func (b bundle) lockGraph(i int, p model.Project) (*facts.Graph, map[string]depdigest.LockEntry) {
	lock := b.Manifest.Projects[i].Lock
	if lock == nil || !model.NodeEcosystem(p.Ecosystem) {
		return nil, nil
	}
	data := b.Raw[lock.Path]
	graph := nodeLockGraph(p, data, b.yarnDeclarationBytes(i))
	if graph == nil {
		return nil, nil
	}
	var entries map[string]depdigest.LockEntry
	if p.Ecosystem == "npm" {
		var lockfile struct {
			Packages map[string]depdigest.LockEntry `json:"packages"`
		}
		if json.Unmarshal(data, &lockfile) == nil {
			entries = lockfile.Packages
		}
	}
	return graph, entries
}

// yarnLine reports whether a Yarn project's saved lockfile is in the bundle and, when it is,
// the Yarn line that installs the project, from the lockfile and the packageManager pin; 0 when
// the lockfile cannot be read or the line is not known.
func (b bundle) yarnLine(i int, p model.Project) (bool, int) {
	lock := b.Manifest.Projects[i].Lock
	if p.Ecosystem != model.EcosystemYarn || lock == nil {
		return false, 0
	}
	data, ok := b.Raw[lock.Path]
	if !ok {
		return false, 0
	}
	parsed, err := yarnlock.Read(data)
	if err != nil {
		return true, 0
	}
	return true, yarnlock.Line(parsed, p.Tool.Pinned)
}

// candidateFacts reduces the saved candidate inputs to what target facts and pointers read, with
// the keys of the inputs (freshness.CandidateKey).
func candidateFacts(snapshot freshness.CandidateSnapshot) map[string]depdigest.PackageFacts {
	out := map[string]depdigest.PackageFacts{}
	for _, saved := range []map[string]freshness.CandidatePackage{snapshot.Packages, snapshot.Registries} {
		for key, pkg := range saved {
			pf := depdigest.PackageFacts{Repository: pkg.Repository, Releases: map[string]depdigest.ReleaseFacts{}}
			for version, release := range pkg.Releases {
				// A field the registry omitted is known-empty, as the evaluator reads it and as the saved
				// inputs write it, so a live run and its replay agree on a release that is not deprecated.
				deprecated := release.Deprecated
				if deprecated == nil && release.Omitted("deprecated") {
					no := false
					deprecated = &no
				}
				pf.Releases[version] = depdigest.ReleaseFacts{Engines: release.RuntimeNeed(), Deprecated: deprecated, Published: release.Published}
			}
			out[key] = pf
		}
	}
	return out
}

// savedRuntimes gives each project the baseline on which its saved plan was evaluated. The plan can have
// asked for another line than the rule, so a reader of a saved plan never makes the baseline again.
func savedRuntimes(f model.Findings, candidates []facts.ProjectCandidates) map[int]*facts.RuntimeBaseline {
	out := map[int]*facts.RuntimeBaseline{}
	for i, p := range f.Projects {
		at := slices.IndexFunc(candidates, func(c facts.ProjectCandidates) bool { return c.Dir == p.Dir && c.Ecosystem == p.Ecosystem })
		if at >= 0 && candidates[at].Runtime != nil {
			out[i] = candidates[at].Runtime
		}
	}
	return out
}

// trialReplays counts the trial replays prepared; tests read it.
var trialReplays atomic.Int64

// trialReplay replays a controller trial over the saved candidate inputs, as a raw replay
// would evaluate them, and returns the covered locations.
func (b bundle) trialReplay(f model.Findings, candidates []facts.ProjectCandidates) func(int, string, string) ([]string, bool) {
	trialReplays.Add(1)
	type prepared struct {
		graph  facts.Graph
		copies facts.ProjectCopies
		ok     bool
	}
	cache := map[int]prepared{}
	replay := &candidateEvidence{evaluator: b.candidates.evaluator, assessedAt: b.candidates.assessedAt, floor: b.candidates.floor,
		inspect: b.candidates.inspect, snapshot: b.candidates.snapshot, runtimes: savedRuntimes(f, candidates), reevaluate: b.candidates.reevaluate,
		publishers: b.candidates.publishers}
	saved := b
	saved.candidates = replay
	return func(i int, controller, target string) ([]string, bool) {
		if i >= len(f.Projects) || replay.evaluator != recommendationEvaluator {
			return nil, false
		}
		p := f.Projects[i]
		entry, seen := cache[i]
		if !seen {
			assessment, graph := saved.assessProjectCopies(i, p, f.Scope)
			if graph != nil {
				graphV2 := saved.recommendationNodeGraph(i, p, *graph)
				updated := facts.Assess(graphV2, p, f.Scope, saved.nodeExact(i, p, f.Scope, graphV2), npm.MatchRange)
				if !assessment.Complete {
					updated.Reasons = slices.Compact(slices.Sorted(slices.Values(append(updated.Reasons, assessment.Reasons...))))
					updated.Complete, updated.Status = false, "partial"
				}
				entry = prepared{graph: graphV2, copies: updated, ok: true}
			}
			cache[i] = entry
		}
		if !entry.ok {
			return nil, false
		}
		trial, ok := facts.ExplainControllerTrial(entry.graph, p, entry.copies, f.Scope, replay, versionPolicy(p.Ecosystem), controller, target,
			recordedProjection(candidates, p, controller, target))
		if !ok {
			return nil, false
		}
		var covered []string
		for _, c := range trial.Covered {
			covered = append(covered, c.Location)
		}
		return covered, true
	}
}

// buildDigest builds both files from the bundle. When a copy cannot be placed it returns no
// files and a notice instead.
// buildRecords is the digest builder; tests replace it to reach the unbalanced path.
var buildRecords = depdigest.Build

func (b bundle) buildDigest(f model.Findings, companion []byte, out string) digestOutput {
	result := buildRecords(b.digestInput(f, companion))
	return renderDigest(result, out)
}

func renderDigest(result depdigest.Result, out string) digestOutput {
	if result.Unbalanced != "" {
		limit := result.Limit
		if limit == "" {
			limit = digestUnbalanced
		}
		return digestOutput{unbalanced: true, limit: limit, summary: digestSummary{notice: "digest: not written (" + limit + "): " + result.Unbalanced}}
	}
	records, err := depdigest.Encode(result.Records)
	if err != nil {
		return digestOutput{unbalanced: true, limit: digestUnbalanced, summary: digestSummary{notice: "digest: not written: " + err.Error()}}
	}
	markdown, overCap := depdigest.Render(result.Header, result.Records)
	return digestOutput{markdown: markdown, records: records, overCap: overCap, result: result,
		summary: digestSummary{verdict: verdictFor(result, out)}}
}

// writeDigest writes both files into the stage directory.
func (d digestOutput) write(stage string) error {
	if d.unbalanced {
		return nil
	}
	if err := os.WriteFile(filepath.Join(stage, digestName), d.markdown, 0644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(stage, dependenciesName), d.records, 0644)
}

// drawDigestBeside writes digest.md again when the plan has a page. The page is drawn after the digest, and only
// then is it known which projects have their steps there. The manifest gets the hash of the new file, and
// summary.md reads the same header.
func drawDigestBeside(page *model.PlanPageView, stage string, d *report.Digest, m *manifest) error {
	if page == nil || d == nil || m == nil {
		return nil
	}
	d.Header.Page = page
	markdown, overCap := depdigest.Render(d.Header, d.Records)
	m.Digest = &digestFile{Path: digestName, SHA256: digest(markdown), OverCap: overCap}
	return os.WriteFile(filepath.Join(stage, digestName), markdown, 0644)
}

// record sets run.json's digest references, or the digest_unbalanced limit.
func (d digestOutput) record(m *manifest) {
	m.Digest, m.Dependencies = nil, nil
	if d.result.Header.Selection != nil {
		m.Selection = d.result.Header.Selection
	}
	m.Limits = withoutDigestLimit(m.Limits)
	if d.unbalanced {
		limit := d.limit
		if limit == "" {
			limit = digestUnbalanced
		}
		m.Limits = append(m.Limits, limit)
		return
	}
	m.Digest = &digestFile{Path: digestName, SHA256: digest(d.markdown), OverCap: d.overCap}
	m.Dependencies = &model.File{Path: dependenciesName, SHA256: digest(d.records)}
}

// verdictFor is the console line for a written digest.
func verdictFor(result depdigest.Result, out string) string {
	return result.ConsoleLine(filepath.Join(out, digestName))
}

// storedRecords reads the bundle's dependencies.jsonl when run.json records it and its digest
// matches.
func storedRecords(out string, m manifest) ([]depdigest.Record, []byte, error) {
	if m.Dependencies == nil || m.Dependencies.Path != dependenciesName {
		return nil, nil, errors.New("no recorded dependencies.jsonl")
	}
	data, err := boundedRawFile(out, dependenciesName, depdigest.FileLimit)
	if err != nil || digest(data) != m.Dependencies.SHA256 {
		return nil, nil, errors.New("dependencies.jsonl is missing or does not match its recorded digest")
	}
	records, err := depdigest.Decode(data)
	return records, data, err
}

// recordDigest keeps the digest's console line for finish.
func (rc *runContext) recordDigest(d digestOutput) {
	if rc == nil {
		return
	}
	rc.digest = d.summary
}

// recordedProjection reports whether the companion records the release's trial for the
// controller as projected, so the replayed trial is the one the evaluator recorded.
func recordedProjection(candidates []facts.ProjectCandidates, p model.Project, controller, target string) bool {
	for _, entry := range candidates {
		if entry.Dir != p.Dir || entry.Ecosystem != p.Ecosystem || entry.Recommendations == nil {
			continue
		}
		for _, rec := range *entry.Recommendations {
			if rec.Controller.To != controller {
				continue
			}
			for _, trial := range rec.Evaluated {
				if trial.Target == target {
					return trial.Projected
				}
			}
		}
	}
	return false
}
