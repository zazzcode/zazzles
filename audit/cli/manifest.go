package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"github.com/zazzcode/zazzles/audit/internal/report"
	"github.com/zazzcode/zazzles/audit/internal/run"
)

const manifestSchema = "zazzles.audit.run/v1"

type manifest struct {
	Selection                  *depdigest.Selection `json:"selection,omitempty"`
	Schema                     string               `json:"schema"`
	AuditVersion               string               `json:"audit_version"`
	GeneratedAt                string               `json:"generated_at"`
	Target                     string               `json:"target"`
	TargetRevision             string               `json:"target_revision,omitempty"`
	Mode                       string               `json:"mode"`
	AdvisoryDetails            string               `json:"advisory_details,omitempty"`
	AdvisoryEvidence           *model.File          `json:"advisory_evidence,omitempty"`
	PackageFreshness           bool                 `json:"package_freshness,omitempty"`
	Scope                      string               `json:"scope"`
	FailOn                     string               `json:"fail_on,omitempty"`
	DiscoveryIncomplete        bool                 `json:"discovery_incomplete,omitempty"`
	Layout                     string               `json:"layout"`
	Ecosystems                 []string             `json:"ecosystems"`
	EcosystemFilter            []string             `json:"ecosystem_filter"`
	Run                        *model.RunRecord     `json:"run,omitempty"`
	Remediation                *model.Remediation   `json:"remediation,omitempty"`
	CandidateAssessedAt        string               `json:"candidate_assessed_at,omitempty"`
	CandidateEvaluationVersion *int                 `json:"candidate_evaluation_version,omitempty"`
	// ReevaluatedFrom names the evaluator and run.json of the saved bundle an
	// `ingest --raw --reevaluate` evaluated again.
	ReevaluatedFrom *reevaluation `json:"reevaluated_from,omitempty"`
	CandidateInputs *model.File   `json:"candidate_inputs,omitempty"`
	// EvaluationTrace is the candidate ledger written with --evaluation-trace; replay neither
	// reads nor reproduces it.
	EvaluationTrace  *model.File `json:"evaluation_trace,omitempty"`
	PlatformEvidence *model.File `json:"platform_evidence,omitempty"`
	// ComparisonContext is the sanitized capture audit run --comparison-context saves.
	ComparisonContext *model.File `json:"comparison_context,omitempty"`
	// Digest and Dependencies are digest.md and dependencies.jsonl; both are absent when the
	// digest was not written, and limits then holds digest_unbalanced.
	Digest       *digestFile `json:"digest,omitempty"`
	Dependencies *model.File `json:"dependencies,omitempty"`
	Limits       []string    `json:"limits"`
	// ExcludedLocks is written only when discovery excludes a workspace member lockfile, so
	// every other run.json keeps its bytes.
	ExcludedLocks []excludedLock `json:"excluded_locks,omitempty"`
	Projects      []projectRun   `json:"projects"`
	// Timings and Cache describe the run that wrote the manifest, not its evidence.
	Timings *model.RunTimings `json:"timings,omitempty"`
	Cache   *model.RunCache   `json:"cache,omitempty"`
}

type projectRun struct {
	Project            model.Project `json:"project"`
	Outcome            string        `json:"outcome"`
	OutcomeReason      string        `json:"outcome_reason,omitempty"`
	Lock               *model.Input  `json:"lock_evidence,omitempty"`
	Composer           *model.Input  `json:"composer_manifest,omitempty"`
	PythonDeclarations *model.Input  `json:"python_declarations,omitempty"`
	CopyDeclarations   *model.Input  `json:"copy_declarations,omitempty"`
	// ManifestDrift lists the manifest declarations the saved lock has no root or importer
	// entry for; written only when there is one.
	ManifestDrift []manifestDrift `json:"manifest_drift,omitempty"`
	// UsageEvidence is the captured usage scan, raw/projects/<n>/usage.json.
	UsageEvidence *model.Input `json:"usage_evidence,omitempty"`
	Passes        []passRun    `json:"passes"`
	Python        []pythonRun  `json:"python,omitempty"`
	Consent       string       `json:"lockfile_consent,omitempty"`
	Action        string       `json:"lockfile_action,omitempty"`
}

// excludedLock is a workspace member lockfile discovery did not audit. Size and SHA256 are
// absent when the file could not be read; DeclaredNotLocked names the member's own
// declarations that lock has no root entry for.
type excludedLock struct {
	Owner             string   `json:"owner"`
	Member            string   `json:"member"`
	Path              string   `json:"path"`
	Size              *int64   `json:"size,omitempty"`
	SHA256            string   `json:"sha256,omitempty"`
	DeclaredNotLocked []string `json:"declared_not_locked,omitempty"`
}

// manifestDrift is one manifest declaration absent from the lock: the project-relative
// manifest, the name and the declared range, absent when the spec is not a plain range.
type manifestDrift struct {
	Manifest string `json:"manifest"`
	Name     string `json:"name"`
	Range    string `json:"range,omitempty"`
}

type reevaluation struct {
	CandidateEvaluationVersion int    `json:"candidate_evaluation_version"`
	RunSHA256                  string `json:"run_sha256"`
}

type passRun struct {
	Scope  string       `json:"scope"`
	Exit   int          `json:"exit"`
	Reason string       `json:"reason,omitempty"`
	Input  model.Input  `json:"input"`
	Stderr *model.Input `json:"stderr,omitempty"`
}

type bundle struct {
	Manifest             manifest
	Raw                  map[string][]byte
	candidates           *candidateEvidence
	platformReplay       bool
	legacyNPMGraphLimits bool
	// run measures the publishing command; nil measures nothing.
	run *runContext
	// reevaluate runs the current evaluator on saved inputs of another evaluator.
	reevaluate bool
	// oldLayout marks a bundle written before Audit 13.02, whose findings, companion and
	// uncompressed inputs are duplicated under raw/.
	oldLayout bool
	// findingsEvidence and companionEvidence are the saved top-level files a replay checks.
	findingsEvidence, companionEvidence []byte
	// savedRunSHA256 is the digest of the run.json the bundle was read from.
	savedRunSHA256 string
	// usageTarget is the checkout publish scans for usage (run --usage-scan=auto); empty on
	// replay and ingest, which keep or have no scan. usageExclude holds the output directory
	// when it lies inside the target.
	usageTarget  string
	usageExclude []string
	// memberLocks are the member lockfiles discovery excluded, captured by captureLockDrift.
	memberLocks []run.MemberLock
}

func newBundle(target string, options commonFlags, d run.Discovery, now time.Time, mode string) bundle {
	m := manifest{Schema: manifestSchema, AuditVersion: version, GeneratedAt: now.UTC().Format(time.RFC3339Nano),
		Target: filepath.Base(target), TargetRevision: targetRevision(target), Mode: mode, Scope: options.scope,
		FailOn: options.failOn, DiscoveryIncomplete: d.Partial, Ecosystems: []string{}, EcosystemFilter: append([]string{}, options.selected...),
		Projects: []projectRun{}, Limits: d.Limits}
	m.Layout = layout(d.Projects)
	for _, p := range d.Projects {
		m.Ecosystems = append(m.Ecosystems, p.Ecosystem)
		if len(options.selected) > 0 && !slices.Contains(options.selected, p.Ecosystem) {
			p.Status, p.Reason = "excluded", "excluded by --ecosystems"
		}
		entry := projectRun{Project: p, Passes: []passRun{}}
		if p.Status == "" && run.PythonTool(p.Tool.Name) {
			entry.Python = planPython(d.Python[p.Dir], p, options.scope)
		}
		m.Projects = append(m.Projects, entry)
	}
	slices.Sort(m.Ecosystems)
	m.Ecosystems = slices.Compact(m.Ecosystems)
	return bundle{Manifest: m, Raw: map[string][]byte{}, memberLocks: d.MemberLocks}
}

// captureLockDrift records, from the target and only when present, each excluded member lock
// with its size, digest and the member declarations it lacks, and each audited npm or pnpm
// project's manifest declarations its saved lock lacks. Files are read through the bounded,
// root-confined readers; only names and plain ranges are kept.
func (b *bundle) captureLockDrift(target string) {
	root, err := os.OpenRoot(target)
	if err != nil {
		return
	}
	defer root.Close()
	for _, lock := range b.memberLocks {
		entry := excludedLock{Owner: lock.Owner, Member: lock.Member, Path: lock.Path}
		if data, err := readBoundFile(root, lock.Path, copyByteLimit); err == nil {
			size := int64(len(data))
			entry.Size, entry.SHA256 = &size, digest(data)
			if declared, err := readBoundDeclaration(root, path.Join(lock.Member, "package.json")); err == nil {
				for _, d := range lockDrift(memberLockEcosystem(lock.Path), declared, data, ".") {
					entry.DeclaredNotLocked = append(entry.DeclaredNotLocked, d.Name)
				}
			}
		}
		b.Manifest.ExcludedLocks = append(b.Manifest.ExcludedLocks, entry)
	}
	for i := range b.Manifest.Projects {
		pr := &b.Manifest.Projects[i]
		if pr.Lock == nil || !nodeCopies(pr.Project.Ecosystem) {
			continue
		}
		for _, member := range pr.Project.Workspaces {
			declared, err := readBoundDeclaration(root, path.Join(pr.Project.Dir, member, "package.json"))
			if err == nil {
				pr.ManifestDrift = append(pr.ManifestDrift, lockDrift(pr.Project.Ecosystem, declared, b.Raw[pr.Lock.Path], member)...)
			}
		}
	}
}

// memberLockEcosystem names the package manager whose lock a member keeps, "" for one Audit
// does not read.
func memberLockEcosystem(lockPath string) string {
	switch path.Base(lockPath) {
	case "package-lock.json":
		return "npm"
	case "pnpm-lock.yaml":
		return "pnpm"
	}
	return ""
}

// lockDrift lists the declarations of one manifest (dependencies, devDependencies and
// optionalDependencies) that the lock's entry for that importer lacks, by name. A lock with no
// entry for the importer, or one Audit cannot read, reports nothing.
func lockDrift(ecosystem string, declared, lock []byte, member string) []manifestDrift {
	var manifest struct {
		Dependencies map[string]json.RawMessage `json:"dependencies"`
		Development  map[string]json.RawMessage `json:"devDependencies"`
		Optional     map[string]json.RawMessage `json:"optionalDependencies"`
	}
	locked, ok := lockedNames(ecosystem, lock, member)
	if !ok || json.Unmarshal(declared, &manifest) != nil {
		return nil
	}
	specs := map[string]string{}
	for _, group := range []map[string]json.RawMessage{manifest.Development, manifest.Optional, manifest.Dependencies} {
		for name, raw := range group {
			var spec string
			_ = json.Unmarshal(raw, &spec)
			specs[name] = spec
		}
	}
	var out []manifestDrift
	for _, name := range slices.Sorted(maps.Keys(specs)) {
		if locked[name] || !model.IsNPMPackageName(name) {
			continue
		}
		out = append(out, manifestDrift{Manifest: path.Join(member, "package.json"), Name: name, Range: plainRange(specs[name])})
	}
	return out
}

// plainRange keeps a declared spec that is a plain range or tag; a path, URL, alias or
// repository spec, which can name a local path or carry credentials, is dropped.
func plainRange(spec string) string {
	if len(spec) > 256 || strings.ContainsAny(spec, "/\\@") || model.CleanText(spec) != spec || model.HasFilePath(spec) {
		return ""
	}
	return spec
}

// lockedNames is the set of names a lock's importer entry declares, false when the lock has no
// such entry: npm's packages[""] or packages[member], pnpm's importers[member].
func lockedNames(ecosystem string, lock []byte, member string) (map[string]bool, bool) {
	names := map[string]bool{}
	add := func(groups ...map[string]any) {
		for _, group := range groups {
			for name := range group {
				names[name] = true
			}
		}
	}
	switch ecosystem {
	case "npm":
		type entry struct {
			Dependencies map[string]any `json:"dependencies"`
			Development  map[string]any `json:"devDependencies"`
			Optional     map[string]any `json:"optionalDependencies"`
			Peer         map[string]any `json:"peerDependencies"`
		}
		var parsed struct {
			Packages map[string]*entry `json:"packages"`
		}
		key := member
		if member == "." {
			key = ""
		}
		if json.Unmarshal(lock, &parsed) != nil || parsed.Packages[key] == nil {
			return nil, false
		}
		e := parsed.Packages[key]
		add(e.Dependencies, e.Development, e.Optional, e.Peer)
	case "pnpm":
		type importer struct {
			Dependencies map[string]any `yaml:"dependencies"`
			Development  map[string]any `yaml:"devDependencies"`
			Optional     map[string]any `yaml:"optionalDependencies"`
			Specifiers   map[string]any `yaml:"specifiers"`
		}
		var parsed struct {
			importer  `yaml:",inline"`
			Importers map[string]*importer `yaml:"importers"`
		}
		docs, err := pnpm.SelectLockDocuments(lock)
		if err != nil || docs.Project == nil || docs.Project.Decode(&parsed) != nil {
			return nil, false
		}
		i := parsed.Importers[member]
		if parsed.Importers == nil && member == "." {
			i = &parsed.importer
		}
		if i == nil {
			return nil, false
		}
		add(i.Dependencies, i.Development, i.Optional, i.Specifiers)
	default:
		return nil, false
	}
	return names, true
}

// readBoundFile reads a regular file under root of at most limit bytes, refusing one that
// changes between its check and its open.
func readBoundFile(root *os.Root, name string, limit int64) ([]byte, error) {
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return nil, errors.New("file unavailable")
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if actual, err := f.Stat(); err != nil || !os.SameFile(info, actual) {
		return nil, errors.New("file changed")
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err == nil && int64(len(data)) > limit {
		return nil, errors.New("file exceeds limit")
	}
	return data, err
}

func layout(projects []model.Project) string {
	switch len(projects) {
	case 0:
		return "empty"
	case 1:
		if len(projects[0].Workspaces) > 1 {
			return "workspace"
		}
		return "single"
	default:
		return "monorepo"
	}
}

func (b *bundle) addLock(index int, name string, data []byte) {
	p := &b.Manifest.Projects[index]
	p.Lock = b.addRaw(index, name, "lockfile", data)
	p.Project.Lockfile = &model.File{Path: path.Join(p.Project.Dir, name), SHA256: p.Lock.SHA256}
}

func (b *bundle) addPass(index int, scope string, result run.Result) {
	p := &b.Manifest.Projects[index]
	input := b.addRaw(index, p.Project.Tool.Name+"-"+scope+".json", scope, result.Stdout)
	pass := passRun{Scope: scope, Exit: result.Exit, Reason: result.Reason, Input: *input}
	if p.Project.Tool.Name == run.Composer && b.Manifest.Mode == "run" {
		pass.Stderr = b.addRaw(index, run.Composer+"-"+scope+".stderr", "stderr", result.Stderr)
	}
	p.Passes = append(p.Passes, pass)
	p.Project.Inputs = append(p.Project.Inputs, *input)
}

func (b *bundle) addRaw(index int, name, role string, data []byte) *model.Input {
	path := evidencePath(index, name)
	b.Raw[path] = data
	return &model.Input{Path: path, SHA256: digest(data), Scope: role}
}

func evidencePath(index int, name string) string {
	return path.Join("raw", "projects", strconv.Itoa(index+1), name)
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (b *bundle) normalize() model.Findings {
	m := &b.Manifest
	f := model.Findings{Schema: model.Schema, AuditVersion: m.AuditVersion, GeneratedAt: m.GeneratedAt, Target: m.Target,
		TargetRevision: m.TargetRevision, AdvisoryDetails: m.AdvisoryDetails, Scope: m.Scope, FailOn: m.FailOn, DiscoveryIncomplete: m.DiscoveryIncomplete,
		Layout: m.Layout, Ecosystems: m.Ecosystems, Projects: []model.Project{}, Limits: append([]string{}, m.Limits...), Run: m.Run}
	for i := range m.Projects {
		p := &m.Projects[i]
		computed := p.Project
		if computed.Status == "" {
			var libraries []model.Library
			var limits []string
			var err error
			switch {
			case run.PythonTool(computed.Tool.Name):
				libraries, computed.PythonInputs, computed.Inputs, limits, err = b.pythonLibraries(*p)
			case computed.Tool.Name == run.Composer:
				libraries, limits, err = b.composerLibraries(*p)
			default:
				libraries, limits, err = b.libraries(*p)
			}
			for _, limit := range limits {
				f.Limits = append(f.Limits, computed.Dir+" ("+computed.Ecosystem+"): "+limit)
			}
			if err != nil {
				computed.Status, computed.Reason = "failed", err.Error()
			} else {
				computed.Status, computed.Reason = "audited", ""
			}
			if libraries != nil {
				computed.Libraries = libraries
				computed.Counts = model.Count(libraries)
			}
		}
		f.Projects = append(f.Projects, computed)
	}
	return f
}

func (b *bundle) recordOutcomes(f model.Findings) {
	for i, p := range f.Projects {
		b.Manifest.Projects[i].Outcome = p.Status
		b.Manifest.Projects[i].OutcomeReason = p.Reason
	}
}

func (b bundle) libraries(p projectRun) ([]model.Library, []string, error) {
	var all, prod []model.Library
	var limits []string
	var bootOnly map[string]bool
	if p.Project.Tool.Name == "pnpm" && p.Lock != nil {
		docs, err := pnpm.SelectLockDocuments(b.Raw[p.Lock.Path])
		if err != nil {
			return nil, nil, err
		}
		if docs.Boot != nil {
			limits = append(limits, "package-manager lockfile document present; its packages are not audited")
			bootOnly, err = docs.BootOnly()
			if err != nil {
				return nil, limits, err
			}
		}
	}
	bootAdvisories := map[string]bool{}
	for _, pass := range p.Passes {
		libraries, warnings, err := b.parsePass(p, pass)
		limits = append(limits, warnings...)
		if err != nil {
			return nil, limits, err
		}
		if len(bootOnly) > 0 {
			libraries = pnpm.OmitBootLibraries(libraries, bootOnly, bootAdvisories)
		}
		if pass.Scope == "all" {
			all = libraries
		} else {
			prod = libraries
		}
	}
	if len(bootAdvisories) > 0 {
		limits = append(limits, fmt.Sprintf("package manager's own packages: %d advisories, not attributed to the project", len(bootAdvisories)))
	}
	slices.Sort(limits)
	limits = slices.Compact(limits)
	libraries, err := model.ScopeLibraries(all, prod, b.Manifest.Scope)
	return libraries, limits, err
}

func (b bundle) parsePass(p projectRun, pass passRun) ([]model.Library, []string, error) {
	if pass.Reason != "" {
		return nil, nil, errors.New(pass.Reason)
	}
	if pass.Exit != 0 && pass.Exit != 1 && pass.Exit != externalExit {
		return nil, nil, fmt.Errorf("%s %s audit exited with code %d", p.Project.Tool.Name, pass.Scope, pass.Exit)
	}
	if p.Lock == nil {
		return nil, nil, errors.New("lockfile evidence missing")
	}
	var libraries []model.Library
	var limits []string
	var err error
	raw := b.Raw[pass.Input.Path]
	switch p.Project.Tool.Name {
	case "npm":
		read := npm.Read
		if b.legacyNPMGraphLimits {
			read = npm.ReadLegacyGraphLimits
		}
		libraries, limits, err = read(raw, b.Raw[p.Lock.Path], p.Project.Workspaces, pass.Scope == "prod")
	case "pnpm":
		libraries, limits, err = pnpm.Read(raw)
	default:
		err = errors.New("unsupported tool evidence")
	}
	if err != nil {
		return nil, limits, err
	}
	if pass.Exit == 1 && len(libraries) == 0 {
		return nil, limits, errors.New("tool exited 1 without valid findings")
	}
	return libraries, limits, nil
}

func (b bundle) publish(out string, findings model.Findings, replace bool, rc *runContext) error {
	return b.publishWith(out, findings, replace, rc, publishedNames())
}

func (b bundle) publishWith(out string, findings model.Findings, replace bool, rc *runContext, names []string) error {
	started := rc.now()
	var derive, render time.Duration
	b.run = rc
	b.Manifest.Run = findings.Run
	// Earlier layouts duplicated these files under raw/; a published bundle holds each once.
	for _, name := range []string{rawCompanion, legacyCandidateInputsPath, candidateInputsPath, enrichmentEvidencePath, evaluationTracePath} {
		delete(b.Raw, name)
	}
	b.Manifest.CandidateInputs, b.Manifest.EvaluationTrace = nil, nil
	b.Manifest.CandidateEvaluationVersion = nil
	b.Manifest.CandidateAssessedAt = ""
	if b.candidates != nil && b.candidates.evaluator == recommendationEvaluator {
		b.Manifest.CandidateEvaluationVersion = new(recommendationEvaluator)
		b.Manifest.CandidateAssessedAt = b.candidates.assessedAt.UTC().Format(time.RFC3339Nano)
	}
	var companion []byte
	var trace *evaluationTrace
	if findings.Remediation != nil {
		var err error
		companion, trace, err = b.measureCopies(&findings, &derive)
		if err != nil {
			return err
		}
		if b.candidates != nil {
			inputs, encodeErr := b.candidates.encode()
			if encodeErr != nil {
				b.candidates.useLimitedSnapshot()
				companion, trace, err = b.measureCopies(&findings, &derive)
				if err != nil {
					return err
				}
				inputs, encodeErr = b.candidates.encode()
			}
			if encodeErr != nil {
				return encodeErr
			}
			b.Raw[candidateInputsPath] = inputs
			b.Manifest.CandidateInputs = &model.File{Path: candidateInputsPath, SHA256: digest(inputs)}
		}
		if trace != nil {
			data, err := trace.encode()
			if err != nil {
				return err
			}
			b.Raw[evaluationTracePath] = data
			b.Manifest.EvaluationTrace = &model.File{Path: evaluationTracePath, SHA256: digest(data)}
		}
	}
	var usageTime time.Duration
	if b.usageTarget != "" {
		usageStart := rc.now()
		b.scanUsage(companion)
		usageTime = rc.now().Sub(usageStart)
		rc.add("usage_scan", usageTime)
	}
	b.Manifest.Remediation = findings.Remediation
	b.attachReleaseAgePolicies(&findings)
	computeTotals(&findings)
	if !b.platformReplay && findings.Platform != nil && findings.CandidateReport != nil && len(findings.CandidateReport.Groups) > 0 {
		if asOf, err := time.Parse(time.DateOnly, findings.Platform.AsOf); err == nil {
			evaluatePlatformCompatibility(&findings, asOf)
		}
	}
	if err := b.recordPlatform(&findings); err != nil {
		return err
	}
	encoded, err := report.EncodeFindings(findings)
	if err != nil {
		return err
	}
	b.recordAdvisories(findings, encoded)
	digestStart := rc.now()
	built := b.buildDigest(findings, companion, out)
	built.record(&b.Manifest)
	rc.recordDigest(built)
	digestTime := rc.now().Sub(digestStart)
	rc.add("digest", digestTime)
	return publish(out, names, replace, func(stage string) error {
		for p, data := range b.Raw {
			dest := filepath.Join(stage, p)
			if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
				return err
			}
			if err := os.WriteFile(dest, data, 0644); err != nil {
				return err
			}
		}
		if err := os.MkdirAll(filepath.Join(stage, "raw"), 0755); err != nil {
			return err
		}
		if companion != nil {
			if err := os.WriteFile(filepath.Join(stage, companionName), companion, 0644); err != nil {
				return err
			}
		}
		if err := built.write(stage); err != nil {
			return err
		}
		renderStart := rc.now()
		if err := writeArtifact(filepath.Join(stage, "findings.json"), func(w io.Writer) error {
			_, err := w.Write(encoded)
			return err
		}); err != nil {
			return err
		}
		if err := renderAt(stage, findings, "", built.view()); err != nil {
			return err
		}
		render = rc.now().Sub(renderStart)
		rc.add("render", render)
		rc.add("publish", rc.now().Sub(started)-derive-render-digestTime-usageTime)
		// The manifest is written last so it can carry the run's timings.
		b.Manifest.Timings, b.Manifest.Cache = rc.record()
		if err := writeArtifact(filepath.Join(stage, "raw", "run.json"), func(w io.Writer) error {
			e := json.NewEncoder(w)
			e.SetIndent("", "  ")
			return e.Encode(b.Manifest)
		}); err != nil {
			return err
		}
		return writeEvidence(stage, stage)
	})
}

// measureCopies derives the copy graph and candidates, splitting the time into the copy
// graph, candidate capture (time inside registry fetches) and the rest of evaluation.
func (b bundle) measureCopies(f *model.Findings, derive *time.Duration) ([]byte, *evaluationTrace, error) {
	start := b.run.now()
	evaluated := b.run.evaluationTime()
	captured := b.candidates.captureTime()
	projected := b.candidates.projectionDuration()
	companion, trace, err := b.deriveCopies(f)
	total := b.run.now().Sub(start)
	*derive += total
	evaluation := b.run.evaluationTime() - evaluated
	capture := b.candidates.captureTime() - captured
	projection := b.candidates.projectionDuration() - projected
	b.run.add("copy_graph", total-evaluation)
	if b.candidates != nil {
		if b.candidates.live != nil {
			// Projection fetches run inside the capture client; their time is the projection
			// phase, not candidate capture.
			b.run.add("candidate_capture", max(0, capture-projection))
			if projection > 0 {
				b.run.add("projection", projection)
			}
		}
		b.run.add("candidate_evaluation", evaluation-capture)
	}
	return companion, trace, err
}

func isManifest(data []byte) bool {
	_, err := readManifest(data)
	return err == nil
}

func readManifest(data []byte) (manifest, error) {
	var m manifest
	r := json.NewDecoder(bytes.NewReader(data))
	r.DisallowUnknownFields()
	if r.Decode(&m) != nil || r.Decode(new(any)) != io.EOF || m.Schema != manifestSchema {
		return m, errors.New("invalid or unsupported run manifest")
	}
	if m.CandidateEvaluationVersion == nil {
		var marker struct {
			Version json.RawMessage `json:"candidate_evaluation_version"`
		}
		if json.Unmarshal(data, &marker) != nil || marker.Version != nil {
			return m, errors.New("invalid candidate evaluator version")
		}
	}
	return m, nil
}
