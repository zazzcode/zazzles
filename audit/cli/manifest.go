package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/lifecycle"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/maven"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"github.com/zazzcode/zazzles/audit/internal/report"
	"github.com/zazzcode/zazzles/audit/internal/run"
	"github.com/zazzcode/zazzles/audit/internal/support"
	"github.com/zazzcode/zazzles/audit/internal/sysenv"
	"github.com/zazzcode/zazzles/internal/projectsettings"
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
	EvaluationTrace *model.File `json:"evaluation_trace,omitempty"`
	// RuntimeSchedules holds, inline, the schedule snapshot the runtime baselines were
	// evaluated on; written only when a baseline was evaluated.
	RuntimeSchedules *runtimeSchedules `json:"runtime_schedules,omitempty"`
	// RuntimeUpgrade is the setting for the upgrade of a runtime near its end of life. A replay reads it
	// here and never from the target.
	RuntimeUpgrade *runtimeUpgrade `json:"runtime_upgrade,omitempty"`
	// SupportDates holds, inline, the support date snapshot of the run and its assessment time;
	// absent in a bundle of an earlier build, which then has no support fields.
	SupportDates *supportDates `json:"support_dates,omitempty"`
	// RuntimeLifecycle holds, inline, the runtime declarations of every recognized project and
	// the instant and schedule they were assessed at; absent without a recognized project.
	RuntimeLifecycle *lifecycle.Raw `json:"runtime_lifecycle,omitempty"`
	// LifecycleReplayedBy names the command that re-derived a saved runtime lifecycle object:
	// ingest_raw or enrich. Fresh runs and external ingests omit it.
	LifecycleReplayedBy string      `json:"lifecycle_replayed_by,omitempty"`
	PlatformEvidence    *model.File `json:"platform_evidence,omitempty"`
	// PublisherAdvisories is what audit run --publisher-advisories asked and got.
	PublisherAdvisories *model.File `json:"publisher_advisories,omitempty"`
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

// runtimeUpgrade says how many months before the end of life of a runtime's line the plan has its upgrade.
type runtimeUpgrade struct {
	MonthsBeforeEOL int `json:"months_before_eol"`
}

// upgradeMonths is the saved setting, or the default for a run of an earlier build that is evaluated again.
func (b bundle) upgradeMonths() int {
	if saved := b.Manifest.RuntimeUpgrade; saved != nil {
		return saved.MonthsBeforeEOL
	}
	return projectsettings.DefaultUpgradeMonths
}

type projectRun struct {
	Project            model.Project `json:"project"`
	Outcome            string        `json:"outcome"`
	OutcomeReason      string        `json:"outcome_reason,omitempty"`
	Lock               *model.Input  `json:"lock_evidence,omitempty"`
	Composer           *model.Input  `json:"composer_manifest,omitempty"`
	PythonDeclarations *model.Input  `json:"python_declarations,omitempty"`
	CopyDeclarations   *model.Input  `json:"copy_declarations,omitempty"`
	// YarnDeclarations is a Yarn project's raw/projects/<n>/yarn-declarations.json: its members'
	// declarations, root resolutions and registry setting, read by replay instead of the target.
	YarnDeclarations *model.Input `json:"yarn_declarations,omitempty"`
	// Inventory is raw/projects/<n>/inventory.json, which Audit wrote for a project whose ecosystem
	// has no lockfile. Replay reads it instead of the target.
	Inventory *model.Input `json:"inventory,omitempty"`
	// Sources holds the osv-scanner.toml that the pass over the inventory used, in the form of a
	// Python input's sources. It is absent when the pass used none.
	Sources []pythonSource `json:"sources,omitempty"`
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
	// CandidateEvaluationVersion is absent when only the lifecycle algorithm was re-evaluated.
	CandidateEvaluationVersion int `json:"candidate_evaluation_version,omitempty"`
	// LifecycleAlgorithm is the saved lifecycle algorithm derived again, when it differed.
	LifecycleAlgorithm string `json:"lifecycle_algorithm,omitempty"`
	RunSHA256          string `json:"run_sha256"`
}

type passRun struct {
	Scope  string       `json:"scope"`
	Exit   int          `json:"exit"`
	Reason string       `json:"reason,omitempty"`
	Input  model.Input  `json:"input"`
	Stderr *model.Input `json:"stderr,omitempty"`
}

type bundle struct {
	reportView           projectsettings.View
	Manifest             manifest
	Raw                  map[string][]byte
	candidates           *candidateEvidence
	platformReplay       bool
	legacyNPMGraphLimits bool
	// run measures the publishing command; nil measures nothing.
	run *runContext
	// runningBuild is the running Audit build when supplied by the command, for replay mismatch diagnosis.
	runningBuild *model.RunBuild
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
	// yarnReleaseAge is the release age prepareYarn read from .yarnrc.yml, by project index, so
	// captureCopyDeclarations saves the policy whose limits the findings state without reading
	// the settings again. It is not saved.
	yarnReleaseAge map[int]*copyDeclarations
	// maven holds what discovery read of each Maven project, by directory, and mavenRegistry the
	// one registry client of the run, which reads each document once. Neither is saved.
	maven         map[string]run.MavenInput
	mavenRegistry *maven.HTTPRegistry
	// minReleaseAge is the minimum release age of the run that is under way.
	minReleaseAge time.Duration
	// releaseTimesFailed is set when Maven Central did not answer for the time of a release.
	releaseTimesFailed bool
	// suppliedInventories are the files of --java-inventory by project directory. They are not saved.
	suppliedInventories map[string]string
	// vars is the environment a run or ingest reads declarations with; it is not saved.
	vars sysenv.Vars
	// lifecycleSchedule is the snapshot the runtime lifecycle object is read against;
	// lifecycleFrom is a saved lifecycle algorithm --reevaluate derived again.
	lifecycleSchedule *freshness.Snapshot
	lifecycleFrom     string
	// schedule is the saved runtime schedule snapshot, or the legacy one a pre-19 bundle is
	// re-evaluated on; nil for a fresh assessment (runtimeSnapshot).
	schedule *freshness.Snapshot
	// support is the snapshot of Manifest.SupportDates; nil without one.
	support *support.Snapshot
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
		if p.Status == "" && p.Ecosystem == "python" && run.PythonTool(p.Tool.Name) {
			entry.Python = planPython(d.Python[p.Dir], p, options.scope)
		}
		m.Projects = append(m.Projects, entry)
	}
	m.Limits = append(m.Limits, constraintLimits(target, m.Projects)...)
	slices.Sort(m.Ecosystems)
	m.Ecosystems = slices.Compact(m.Ecosystems)
	return bundle{Manifest: m, Raw: map[string][]byte{}, memberLocks: d.MemberLocks, maven: d.Maven}
}

// constraintLimits names each file that an audited input obeys with -c and that this run audits nowhere, in no
// project and through no include.
func constraintLimits(target string, projects []projectRun) (limits []string) {
	audited, obeyed := map[string]bool{}, make([][]string, len(projects))
	for i, p := range projects {
		for _, input := range p.Python {
			if run.PythonLock(input.Source) {
				continue
			}
			installs, obeys := run.RequirementNames(filepath.Join(target, p.Project.Dir), input.Source)
			for _, file := range append(installs, input.Source) {
				audited[path.Join(p.Project.Dir, file)] = true
			}
			obeyed[i] = append(obeyed[i], obeys...)
		}
	}
	for i, p := range projects {
		slices.Sort(obeyed[i])
		for _, file := range slices.Compact(obeyed[i]) {
			if !audited[path.Join(p.Project.Dir, file)] {
				limits = append(limits, p.Project.Dir+" ("+p.Project.Ecosystem+"): "+model.LimitConstraintsOnly+model.CleanTextUnbounded(file))
			}
		}
	}
	return limits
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

// errUnsupportedEvidence refuses the output of a tool that Audit does not read for the project.
var errUnsupportedEvidence = errors.New("unsupported tool evidence")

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
			// The path is chosen by ecosystem before tool name: a Yarn project's OSV-Scanner
			// evidence never reaches the Python reader (D-3), nor does that of any other ecosystem.
			switch {
			case computed.Ecosystem == model.EcosystemYarn:
				libraries, limits, err = b.yarnLibraries(*p)
			case model.EcosystemOf(computed.Ecosystem).Inventory:
				libraries, limits, err = b.inventoryLibraries(*p)
			case computed.Ecosystem == "python" && run.PythonTool(computed.Tool.Name):
				libraries, computed.PythonInputs, computed.Inputs, limits, err = b.pythonLibraries(*p)
			case run.PythonTool(computed.Tool.Name):
				err = errUnsupportedEvidence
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
	if saved := b.publisherAnswers(); saved != nil {
		b.addPublisherAdvisories(&f, *saved)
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
		limits = append(limits, model.ManagerAdvisoriesLimit(len(bootAdvisories)))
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
		err = errUnsupportedEvidence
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
	b.Manifest.RuntimeUpgrade = &runtimeUpgrade{b.upgradeMonths()}
	// Earlier layouts duplicated these files under raw/; a published bundle holds each once.
	for _, name := range []string{rawCompanion, legacyCandidateInputsPath, candidateInputsPath, enrichmentEvidencePath, evaluationTracePath} {
		delete(b.Raw, name)
	}
	b.Manifest.CandidateInputs, b.Manifest.EvaluationTrace, b.Manifest.RuntimeSchedules = nil, nil, nil
	b.Manifest.CandidateEvaluationVersion = nil
	b.Manifest.CandidateAssessedAt = ""
	if b.candidates != nil && b.candidates.evaluator == recommendationEvaluator {
		b.Manifest.CandidateEvaluationVersion = new(recommendationEvaluator)
		b.Manifest.CandidateAssessedAt = b.candidates.assessedAt.UTC().Format(time.RFC3339Nano)
	}
	var companion []byte
	var trace *evaluationTrace
	for i := range findings.Projects {
		findings.Projects[i].RequiresMoves, findings.Projects[i].PinSet = nil, nil
	}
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
		b.bindRuntimeSchedules()
		if trace != nil {
			data, err := trace.encode()
			if err != nil {
				return err
			}
			b.Raw[evaluationTracePath] = data
			b.Manifest.EvaluationTrace = &model.File{Path: evaluationTracePath, SHA256: digest(data)}
		}
	}
	if err := b.bindLifecycle(&findings); err != nil {
		return err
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
	if err := b.attachSupport(&findings, companion); err != nil {
		return err
	}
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
	if err := describeRun(&findings, encoded); err != nil {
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
		// The reports render the evidence built from the staged bundle.
		e, err := stageEvidence(stage, &b.Manifest, rc)
		if err != nil {
			return err
		}
		if err := rc.stagePlan(stage); err != nil {
			return err
		}
		if err := b.writeSBOM(stage, findings); err != nil {
			return err
		}
		findings.RuntimeContext = runtimeContext(b.Manifest)
		if err := renderAt(stage, "", findings, "", built.view(), e, b.reportView, &rc.digest, &b.Manifest); err != nil {
			return err
		}
		render = rc.now().Sub(renderStart)
		rc.add("render", render)
		rc.add("publish", rc.now().Sub(started)-derive-render-digestTime-usageTime)
		// The manifest is written again last so it carries the run's timings.
		b.Manifest.Timings, b.Manifest.Cache = rc.record()
		return writeRunManifest(stage, b.Manifest)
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
	// Their requests are candidate capture, which the evaluation time includes.
	attach := b.run.now()
	b.attachPublisherStatus(f)
	b.attachTargetNeeds(f)
	b.run.addEvaluation(b.run.now().Sub(attach))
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
