package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/enrich"
	"github.com/zazzcode/zazzles/audit/internal/lifecycle"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/publisher"
	"github.com/zazzcode/zazzles/audit/internal/run"
	"github.com/zazzcode/zazzles/audit/internal/schema"
	"github.com/zazzcode/zazzles/internal/projectsettings"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

const externalExit = -2

var provenanceVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(?:[-+][a-zA-Z0-9.-]+)?$`)

// suppliedPass is one saved audit file. ecosystem is set where one tool serves two ecosystems:
// OSV-Scanner reads Python lockfiles (--osv-python) and yarn.lock (--osv-yarn).
type suppliedPass struct{ tool, scope, value, ecosystem string }

func ingestCommand(args []string, env Env, stdout, stderr io.Writer) int {
	fs := flags("ingest", stderr)
	var options commonFlags
	options.bind(fs, "")
	var detail enrichmentFlags
	detail.bind(fs)
	detail.bindPublisher(fs)
	var packageFreshness freshnessFlags
	packageFreshness.bind(fs)
	raw := fs.String("raw", "", "previous bundle directory, or its raw/ directory")
	reevaluate := fs.Bool("reevaluate", false, "with --raw, evaluate the saved candidate inputs again with this build's evaluator")
	var inputs []suppliedPass
	for _, tool := range []string{"npm", "pnpm", run.PipAudit, run.Composer} {
		flagTool, ecosystem := tool, ""
		if tool == run.PipAudit {
			flagTool, ecosystem = "pip", "python"
		}
		for _, pass := range []string{"all", "prod"} {
			fs.Func(flagTool+"-"+pass, "saved JSON as [dir[::input]=]file", func(value string) error {
				inputs = append(inputs, suppliedPass{tool, pass, value, ecosystem})
				return nil
			})
		}
	}
	fs.Func("osv-python", "saved JSON as [dir[::input]=]file", func(value string) error {
		inputs = append(inputs, suppliedPass{run.OSVScanner, "all", value, "python"})
		return nil
	})
	fs.Func("osv-yarn", "saved OSV-Scanner JSON for a yarn.lock as [dir=]file", func(value string) error {
		inputs = append(inputs, suppliedPass{run.OSVScanner, "all", value, model.EcosystemYarn})
		return nil
	})
	versions := map[string]string{}
	fs.Func("tool-version", "historical tool=version", func(value string) error {
		tool, version, ok := strings.Cut(value, "=")
		if !ok || (run.LockName(tool) == "" && !run.PythonTool(tool)) || !provenanceVersion.MatchString(version) || versions[tool] != "" {
			return errors.New("expected a supported, unique tool=version")
		}
		versions[tool] = version
		return nil
	})
	if fs.Parse(args) != nil {
		return exitUsage
	}
	if err := options.validate(fs); err != nil {
		return usage(stderr, err.Error())
	}
	if explicitlySet(fs, "raw") {
		return ingestRaw(fs, *raw, *reevaluate, options, env, stdout, stderr)
	}
	if *reevaluate {
		return usage(stderr, "--reevaluate requires --raw")
	}
	if err := packageFreshness.validate(); err != nil {
		return usage(stderr, err.Error())
	}
	if !detail.validate(stderr) {
		return exitUsage
	}
	return ingestExternal(inputs, versions, options, detail, packageFreshness, env, stdout, stderr)
}

func ingestRaw(fs *flag.FlagSet, raw string, reevaluate bool, options commonFlags, env Env, stdout, stderr io.Writer) int {
	disallowed := false
	fs.Visit(func(f *flag.Flag) {
		disallowed = disallowed || f.Name != "out" && f.Name != "replace" && f.Name != "raw" && f.Name != "reevaluate"
	})
	if disallowed || raw == "" {
		return usage(stderr, "--raw only accepts --out, --replace and --reevaluate; the encoding follows the saved run")
	}
	// A raw replay consults no source, so it records timings and no cache use.
	rc := newRunContext(env)
	source, err := canonicalOutput(raw)
	if err != nil {
		return operational(stderr, err)
	}
	// The bundle directory or its raw/ child: run.json is always read from raw/.
	if info, err := os.Lstat(filepath.Join(source, "raw", "run.json")); err == nil && info.Mode().IsRegular() {
		source = filepath.Join(source, "raw")
	}
	out, err := destination(options.out, "", source, options.replace)
	if err != nil {
		return usage(stderr, err.Error())
	}
	data, err := boundedRawFile(source, "run.json", schema.RunLimit)
	if err != nil {
		return operational(stderr, err)
	}
	m, err := readManifest(data)
	if err != nil {
		return operational(stderr, err)
	}
	b, err := readBundleManifest(source, m, data, reevaluate)
	if err != nil {
		return operational(stderr, err)
	}
	b.runningBuild = &rc.build
	olderLifecycle := b.Manifest.RuntimeLifecycle != nil && b.Manifest.RuntimeLifecycle.Algorithm != lifecycle.Algorithm
	if reevaluate && b.Manifest.CandidateEvaluationVersion == nil && !olderLifecycle {
		return operational(stderr, errors.New("--reevaluate needs a saved candidate assessment or an older lifecycle algorithm"))
	}
	f, err := b.replay()
	if err != nil {
		return operational(stderr, err)
	}
	if reevaluate {
		from := &reevaluation{LifecycleAlgorithm: b.lifecycleFrom, RunSHA256: b.savedRunSHA256}
		if v := b.Manifest.CandidateEvaluationVersion; v != nil {
			from.CandidateEvaluationVersion = *v
		}
		b.Manifest.ReevaluatedFrom = from
	}
	if b.Manifest.RuntimeLifecycle != nil {
		b.Manifest.LifecycleReplayedBy = lifecycleReplayIngest
	}
	f.GeneratedAt = env.Now().UTC().Format(time.RFC3339Nano)
	b.Manifest.GeneratedAt = f.GeneratedAt
	b.platformReplay = true
	if err := b.publish(out, f, options.replace, rc); err != nil {
		return operational(stderr, err)
	}
	return finishRun(f, out, rc, stdout, stderr)
}

func ingestExternal(inputs []suppliedPass, versions map[string]string, options commonFlags, detail enrichmentFlags, packageFreshness freshnessFlags, env Env, stdout, stderr io.Writer) int {
	target, err := absDir(options.target)
	if err != nil || len(inputs) == 0 {
		return usage(stderr, "external ingest requires --target and at least one saved audit file")
	}
	rc := newRunContext(env)
	out, err := destination(options.out, target, "", options.replace)
	if err != nil {
		return usage(stderr, err.Error())
	}
	if err := rc.openCache(detail, target, out, env); err != nil {
		return usage(stderr, err.Error())
	}
	discoverStart := rc.now()
	settings, err := projectsettings.Load(target)
	if err != nil {
		return operational(stderr, err)
	}
	rc.planFiles = savedPlanFiles(target, settings.Plans.AuditFolder, env.vars)
	d := run.Detect(target, out)
	// The single clock read of this assessment: generated_at, the candidate fetch time and the
	// runtime lifecycle's assessed_at.
	now := rc.assessmentTime(env)
	b := newBundle(target, options, d, now, "external")
	b.vars = env.vars
	b.reportView = settings.Reports.DefaultView
	b.Manifest.RuntimeUpgrade = &runtimeUpgrade{settings.Runtime.UpgradeMonths}
	rc.add("discover", rc.now().Sub(discoverStart))
	b.Manifest.Limits = append(b.Manifest.Limits, "external audit evidence provenance is supplied by the caller; target revision is checkout metadata")
	paths, err := matchInputs(b, inputs, out)
	if err != nil {
		return usage(stderr, err.Error())
	}

	nativeStart := rc.now()
	for i := range b.Manifest.Projects {
		if err := b.ingestProject(i, target, paths[i], versions); err != nil {
			return operational(stderr, err)
		}
	}
	b.recordOrigin("ingest", options, detail, packageFreshness, 0, nil, nil, env)
	f := b.normalize()
	b.recordOutcomes(f)
	b.captureCopyDeclarations(target, detail.remediationFacts)
	b.captureLockDrift(target)
	b.captureRecommendationInputs(target, detail, env)
	b.captureSupportDates(target, env, now)
	rc.add("native_audit", rc.now().Sub(nativeStart))
	if err := b.capturePublisherAdvisories(&f, target, detail, packageFreshness, env, rc, stderr); err != nil {
		return operational(stderr, err)
	}
	f.Remediation = &model.Remediation{}
	b.candidates = newCandidateEvidence(detail, env, rc, b.publisherAnswers())
	enrichFindings(&f, b.publisherAnswers(), b.readPackageAdvisories(f, detail, env, rc), detail, env, rc, stderr)
	walk := b.assessPlatform(&f, target, nil, now)
	collectImageReports(&f, nil, now)
	if err := b.captureRuntimes(f, target, walk, nil, now, "external"); err != nil {
		return operational(stderr, err)
	}
	if packageFreshness.enabled {
		b.checkMaintenance(&f, target, detail, packageFreshness, env, rc, now)
	}
	b.nameRun(f, target, out, env, rc)
	if err := b.publish(out, f, options.replace, rc); err != nil {
		return operational(stderr, err)
	}
	return finishRun(f, out, rc, stdout, stderr)
}

func matchInputs(b bundle, inputs []suppliedPass, out string) (map[int]map[string]string, error) {
	result := map[int]map[string]string{}
	for _, input := range inputs {
		selector, file, ok := strings.Cut(input.value, "=")
		if !ok {
			selector, file = ".", input.value
		}
		dir, source, explicit := strings.Cut(selector, "::")
		yarnInput := input.ecosystem == model.EcosystemYarn
		python := input.ecosystem == "python"
		if !safeRelative(dir) || file == "" || explicit && (!python || !safeRelative(source) || source == ".") ||
			!python && !yarnInput && !slices.Contains(scopes(b.Manifest.Scope), input.scope) ||
			input.tool == run.PipAudit && b.Manifest.Scope == "prod" && input.scope == "all" {
			return nil, errors.New("invalid project, file or pass in supplied evidence")
		}
		i := slices.IndexFunc(b.Manifest.Projects, func(p projectRun) bool {
			return p.Project.Dir == dir && p.Project.Tool.Name == input.tool &&
				(input.ecosystem == "" || p.Project.Ecosystem == input.ecosystem)
		})
		if i < 0 || b.Manifest.Projects[i].Project.Status == "excluded" {
			return nil, errors.New("evidence refers to an unknown, excluded or mismatched project")
		}
		key := input.scope
		if python {
			var matches []string
			for _, entry := range b.Manifest.Projects[i].Python {
				if (!explicit || entry.Source == source) && (input.scope != "prod" || entry.Scope == "prod") {
					matches = append(matches, entry.Source)
				}
			}
			if len(matches) != 1 {
				return nil, errors.New("Python evidence must match exactly one input; use project::input")
			}
			key = matches[0]
		}
		if result[i] == nil {
			result[i] = map[string]string{}
		}
		if result[i][key] != "" {
			return nil, errors.New("duplicate evidence for a project input")
		}
		file, err := suppliedFile(file, out)
		if err != nil {
			return nil, err
		}
		result[i][key] = file
	}
	return result, nil
}

// suppliedFile returns the path of a file that the caller supplies, which must be outside the output.
func suppliedFile(file, out string) (string, error) {
	abs, err := filepath.Abs(file)
	if err != nil {
		return "", err
	}
	parent, err := canonicalOutput(filepath.Dir(abs))
	if err != nil {
		return "", errors.New("invalid supplied evidence directory")
	}
	file = filepath.Join(parent, filepath.Base(abs))
	if within(out, file) {
		return "", errors.New("output overlaps supplied evidence")
	}
	return file, nil
}

func (b *bundle) ingestProject(index int, target string, inputs, versions map[string]string) error {
	p := &b.Manifest.Projects[index]
	if p.Project.Ecosystem == model.EcosystemYarn {
		if p.Project.Status == "" {
			return b.ingestYarn(index, target, inputs["all"], versions)
		}
		return nil
	}
	if row := model.EcosystemOf(p.Project.Ecosystem); row.Inventory {
		if p.Project.Status == "" {
			p.Project.Status, p.Project.Reason = "failed", "a "+row.Display+" project is audited by audit run; no evidence can be supplied for it"
		}
		return nil
	}
	if run.PythonTool(p.Project.Tool.Name) {
		switch {
		case p.Project.Status != "":
		case p.Project.Ecosystem == "python":
			b.ingestPython(index, target, inputs, versions)
		default:
			p.Project.Status, p.Project.Reason = "failed", errUnsupportedEvidence.Error()
		}
		return nil
	}
	if p.Project.Status != "" {
		if p.Project.Status == "excluded" || len(inputs) == 0 {
			return nil
		}
	}
	p.Project.Tool.Version = versions[p.Project.Tool.Name]
	if p.Project.Tool.Version == "" {
		p.Project.Tool.Version = "unknown"
		b.projectLimit(*p, "historical audit tool version is unknown")
	}
	lock := run.LockName(p.Project.Tool.Name)
	if p.Project.Tool.Name == run.Composer {
		if p.Project.Status != "" {
			return nil
		}
		snapshot, err := run.SnapshotComposer(target, p.Project.Dir)
		if err != nil {
			p.Project.Status, p.Project.Reason = "failed", err.Error()
			return nil
		}
		b.saveComposerInput(index, snapshot)
	} else if p.Project.Lockfile != nil {
		data, err := run.ReadRegular(filepath.Join(target, p.Project.Lockfile.Path))
		if err != nil {
			return err
		}
		b.addLock(index, lock, data)
	}
	for _, scope := range scopes(b.Manifest.Scope) {
		if file := inputs[scope]; file != "" {
			// Resolve platform aliases in ancestor paths while rejecting a symlink at the file.
			data, err := run.ReadRegular(file)
			if err != nil {
				return fmt.Errorf("read %s evidence: %w", scope, err)
			}
			b.addPass(index, scope, run.Result{Stdout: data, Exit: externalExit})
		}
	}
	return nil
}

// readBundle reads a bundle through its raw/ directory: run.json and tool evidence under raw/,
// and the top-level findings.json and remediation.json in the directory above it.
func readBundle(source string) (bundle, error) {
	data, err := boundedRawFile(source, "run.json", schema.RunLimit)
	if err != nil {
		return bundle{}, err
	}
	m, err := readManifest(data)
	if err != nil {
		return bundle{}, err
	}
	return readBundleManifest(source, m, data, false)
}

func readBundleManifest(source string, m manifest, data []byte, reevaluate bool) (bundle, error) {
	root := filepath.Dir(source)
	// The digest limit describes the digest a publish wrote, not the audit's evidence.
	m.Limits = withoutDigestLimit(m.Limits)
	b := bundle{Manifest: m, Raw: map[string][]byte{}, reevaluate: reevaluate, savedRunSHA256: digest(data)}
	old, err := bundleLayout(source, m)
	if err != nil {
		return bundle{}, err
	}
	b.oldLayout = old
	if err := b.validateManifest(); err != nil {
		return bundle{}, err
	}
	load := func(path, sha256 string, limit int64) ([]byte, error) {
		dir, item := source, strings.TrimPrefix(path, "raw/")
		if !strings.HasPrefix(path, "raw/") {
			dir, item = root, path
			if _, err := os.Lstat(filepath.Join(root, item)); errors.Is(err, os.ErrNotExist) {
				return nil, fmt.Errorf("bundle file %s is missing; a raw/ folder alone replays tool evidence only", path)
			}
		}
		var data []byte
		var err error
		if limit == 0 {
			data, err = rawFile(dir, item)
		} else {
			data, err = boundedRawFile(dir, item, limit)
		}
		if err != nil {
			return nil, err
		}
		if digest(data) != sha256 {
			return nil, errors.New("raw audit evidence digest mismatch")
		}
		return data, nil
	}
	readEvidence := func(path, sha256 string, limit int64) error {
		data, err := load(path, sha256, limit)
		if err == nil {
			b.Raw[path] = data
		}
		return err
	}
	read := func(path, sha256 string) error { return readEvidence(path, sha256, 0) }
	for _, p := range b.Manifest.Projects {
		for _, entry := range p.Python {
			for _, input := range pythonRaw(entry) {
				if err := read(input.Path, input.SHA256); err != nil {
					return bundle{}, err
				}
			}
		}
		for _, input := range []*model.Input{p.Lock, p.Composer} {
			if input != nil {
				if err := read(input.Path, input.SHA256); err != nil {
					return bundle{}, err
				}
			}
		}
		if input := p.PythonDeclarations; input != nil {
			if err := readEvidence(input.Path, input.SHA256, copyFileLimit); err != nil {
				return bundle{}, err
			}
			if _, valid := loadPythonDeclarations(b.Raw[input.Path]); !valid {
				return bundle{}, errors.New("invalid saved Python declarations")
			}
		}
		if input := p.YarnDeclarations; input != nil {
			if err := readEvidence(input.Path, input.SHA256, copyFileLimit); err != nil {
				return bundle{}, err
			}
			if _, err := yarnlock.ReadDeclarations(b.Raw[input.Path]); err != nil {
				return bundle{}, errors.New("invalid saved Yarn declarations")
			}
		}
		if input := p.Inventory; input != nil {
			if err := readEvidence(input.Path, input.SHA256, schema.InventoryLimit); err != nil {
				return bundle{}, fmt.Errorf("%s: %w", input.Path, err)
			}
			if err := checkInventory(p, b.Raw[input.Path]); err != nil {
				return bundle{}, fmt.Errorf("%s: %w", input.Path, err)
			}
		}
		for _, source := range p.Sources {
			if err := read(source.Raw.Path, source.Raw.SHA256); err != nil {
				return bundle{}, fmt.Errorf("%s: %w", source.Raw.Path, err)
			}
		}
		if input := p.CopyDeclarations; input != nil {
			if err := readEvidence(input.Path, input.SHA256, copyFileLimit); err != nil {
				return bundle{}, err
			}
			if _, valid := loadCopyDeclarations(b.Raw[input.Path]); !valid {
				return bundle{}, errors.New("invalid saved dependency declarations")
			}
		}
		if err := readUsageEvidence(p, readEvidence, b.Raw); err != nil {
			return bundle{}, err
		}
		for _, pass := range p.Passes {
			if err := read(pass.Input.Path, pass.Input.SHA256); err != nil {
				return bundle{}, err
			}
			if pass.Stderr != nil {
				if err := read(pass.Stderr.Path, pass.Stderr.SHA256); err != nil {
					return bundle{}, err
				}
			}
		}
	}
	if e := b.Manifest.AdvisoryEvidence; e != nil {
		if b.findingsEvidence, err = load(e.Path, e.SHA256, 0); err != nil {
			return bundle{}, err
		}
	}
	if r := b.Manifest.Remediation; r != nil && r.Path != "" {
		// The 64 MiB companion limit applies to the bytes read of an old bundle; a new bundle's
		// limit applied to its compact bytes, so an indented companion may be larger.
		path, limit := companionName, int64(copyByteLimit)
		if b.oldLayout {
			path = rawCompanion
		} else if b.Manifest.Run.PrettyOutput() {
			limit = prettyCompanionLimit
		}
		if b.companionEvidence, err = load(path, r.SHA256, limit); err != nil {
			return bundle{}, err
		}
	}
	// The evaluator reads the publishers' answers, so they come before its inputs.
	if input := b.Manifest.PublisherAdvisories; input != nil {
		if err := readEvidence(input.Path, input.SHA256, publisherAdvisoriesLimit); err != nil {
			return bundle{}, err
		}
		if _, err := publisher.Load(b.Raw[input.Path]); err != nil {
			return bundle{}, err
		}
	}
	if input := b.Manifest.CandidateInputs; input != nil {
		if err := readEvidence(input.Path, input.SHA256, candidateInputLimit); err != nil {
			return bundle{}, err
		}
		if err := b.restoreCandidateInputs(); err != nil {
			return bundle{}, err
		}
	}
	if err := b.loadRuntimeSchedules(b.companionEvidence); err != nil {
		return bundle{}, err
	}
	if err := b.restoreSupportDates(); err != nil {
		return bundle{}, err
	}
	if input := b.Manifest.PlatformEvidence; input != nil {
		if err := readEvidence(input.Path, input.SHA256, platformEvidenceLimit); err != nil {
			return bundle{}, err
		}
	}
	if input := b.Manifest.ComparisonContext; input != nil {
		if err := readEvidence(input.Path, input.SHA256, contextLimit); err != nil {
			return bundle{}, err
		}
		if _, err := readCapture(b.Raw[input.Path]); err != nil {
			return bundle{}, fmt.Errorf("%s: %v", input.Path, err)
		}
	}

	return b, nil
}

// bundleLayout reports whether a bundle uses the layout of builds before Audit 13.02, which
// duplicated findings.json, remediation.json and uncompressed inputs under raw/. A bundle that
// shows both layouts is invalid.
func bundleLayout(source string, m manifest) (old bool, err error) {
	present := func(name string) bool {
		info, err := os.Lstat(filepath.Join(source, name))
		return err == nil && info.Mode().IsRegular()
	}
	old = m.AdvisoryEvidence != nil && m.AdvisoryEvidence.Path == enrichmentEvidencePath ||
		m.CandidateInputs != nil && m.CandidateInputs.Path == legacyCandidateInputsPath ||
		m.Remediation != nil && m.Remediation.Path != "" && present(companionName)
	current := m.AdvisoryEvidence != nil && m.AdvisoryEvidence.Path == advisoryEvidencePath ||
		m.CandidateInputs != nil && m.CandidateInputs.Path == candidateInputsPath ||
		m.EvaluationTrace != nil || m.ReevaluatedFrom != nil || m.Run.PrettyOutput()
	if current && (old || present(companionName) || present("enrichment.json") || present("remediation-inputs.json")) {
		return false, errors.New("bundle mixes the earlier raw/ copies with the single-copy layout")
	}
	return old, nil
}

var sha256Pattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

func (b bundle) validateManifest() error {
	m := b.Manifest
	invalid := errors.New("invalid run manifest metadata or evidence declaration")
	if m.AuditVersion == "" || !safeRelative(m.Target) || m.Target == "." || filepath.Base(m.Target) != m.Target || m.Projects == nil ||
		m.Ecosystems == nil || m.Limits == nil || m.EcosystemFilter == nil ||
		m.Mode != "run" && m.Mode != "external" || m.Scope != "all" && m.Scope != "prod" && m.Scope != "dev" ||
		m.FailOn != "" && model.SeverityRank(m.FailOn) == 6 || model.HasFilePath(m.AuditVersion) ||
		slices.ContainsFunc(m.Limits, model.HasFilePath) || slices.ContainsFunc(m.Ecosystems, model.HasFilePath) ||
		slices.ContainsFunc(m.EcosystemFilter, model.HasFilePath) ||
		m.TargetRevision != "" && !gitSHA.MatchString(m.TargetRevision) ||
		!slices.Contains([]string{"empty", "workspace", "monorepo", "single"}, m.Layout) {
		return invalid
	}
	if m.AdvisoryDetails != "" && m.AdvisoryDetails != enrich.DetailsOffline && !enrich.HasDetails(m.AdvisoryDetails) ||
		!m.Timings.Valid() || !m.Cache.Valid() {
		return invalid
	}
	if enrich.HasDetails(m.AdvisoryDetails) || m.PackageFreshness {
		if m.AdvisoryEvidence == nil || m.AdvisoryEvidence.Path != advisoryEvidencePath && m.AdvisoryEvidence.Path != enrichmentEvidencePath ||
			!sha256Pattern.MatchString(m.AdvisoryEvidence.SHA256) {
			return invalid
		}
	} else if m.AdvisoryEvidence != nil {
		return invalid
	}

	if _, err := time.Parse(time.RFC3339Nano, m.GeneratedAt); err != nil {
		return invalid
	}
	if !m.Run.ValidFor(m.AuditVersion, m.Scope, m.FailOn, m.AdvisoryDetails) || !b.validRunOrigin() {
		return invalid
	}
	if r := m.Remediation; r != nil {
		if r.Projects == nil || len(r.Projects) != len(m.Projects) ||
			r.Path == "" && (r.Schema != "" || r.SHA256 != "") ||
			r.Path != "" && (r.Path != companionName || r.Schema != model.RemediationSchema ||
				!sha256Pattern.MatchString(r.SHA256)) {
			return invalid
		}
	}
	enabled, _ := m.Run.CandidateOptions()
	if m.CandidateEvaluationVersion != nil {
		if _, err := time.Parse(time.RFC3339Nano, m.CandidateAssessedAt); err != nil || !enabled || *m.CandidateEvaluationVersion < 1 {
			return invalid
		}
		// Only --reevaluate accepts another evaluator's saved assessment.
		if v := *m.CandidateEvaluationVersion; v != recommendationEvaluator && !b.reevaluate {
			return fmt.Errorf("saved candidate evaluator %d differs from this build's %d; use ingest --raw --reevaluate to evaluate its saved inputs again",
				v, recommendationEvaluator)
		}
	} else if m.CandidateAssessedAt != "" {
		return invalid
	}
	if u := m.RuntimeUpgrade; u != nil && (u.MonthsBeforeEOL < projectsettings.MinUpgradeMonths || u.MonthsBeforeEOL > projectsettings.MaxUpgradeMonths) ||
		u == nil && m.CandidateEvaluationVersion != nil && *m.CandidateEvaluationVersion == recommendationEvaluator {
		return invalid
	}
	if enabled != (m.CandidateInputs != nil) {
		return invalid
	}
	if input := m.CandidateInputs; input != nil &&
		(m.Remediation == nil || input.Path != candidateInputsPath && input.Path != legacyCandidateInputsPath ||
			!sha256Pattern.MatchString(input.SHA256)) {
		return invalid
	}
	if trace := m.EvaluationTrace; trace != nil &&
		(m.CandidateInputs == nil || trace.Path != evaluationTracePath || !sha256Pattern.MatchString(trace.SHA256)) {
		return invalid
	}
	if from := m.ReevaluatedFrom; from != nil && (from.CandidateEvaluationVersion < 0 || !sha256Pattern.MatchString(from.RunSHA256) ||
		from.CandidateEvaluationVersion == 0 && from.LifecycleAlgorithm == "" || model.HasFilePath(from.LifecycleAlgorithm)) {
		return invalid
	}
	if m.LifecycleReplayedBy != "" && (m.RuntimeLifecycle == nil ||
		m.LifecycleReplayedBy != lifecycleReplayIngest && m.LifecycleReplayedBy != lifecycleReplayEnrich) {
		return invalid
	}
	if input := m.PlatformEvidence; input != nil &&
		(input.Path != platformEvidencePath || !sha256Pattern.MatchString(input.SHA256)) {
		return invalid
	}
	// The snapshot's 1 MiB bound applies to its canonical bytes, which restoring it measures.
	if input := m.RuntimeSchedules; input != nil && (!sha256Pattern.MatchString(input.SHA256) || len(input.Snapshot) == 0) {
		return invalid
	}
	if input := m.PublisherAdvisories; input != nil &&
		(input.Path != publisherAdvisoriesPath || !sha256Pattern.MatchString(input.SHA256)) {
		return invalid
	}
	if input := m.ComparisonContext; input != nil &&
		(input.Path != contextPath || !sha256Pattern.MatchString(input.SHA256)) {
		return invalid
	}
	for i, entry := range m.Projects {
		if !validDeclaration(i, entry, m) {
			if problem := inventoryProblem(i, entry, m); problem != "" {
				return fmt.Errorf("invalid run manifest: %s: %s", evidencePath(i, inventoryName), problem)
			}
			return invalid
		}
		if input := entry.PythonDeclarations; input != nil &&
			(entry.Project.Ecosystem != "python" || len(entry.Python) == 0 ||
				!validEvidence(i, *input, pythonDeclarationName, "declarations")) {
			return invalid
		}
		if entry.YarnDeclarations != nil && entry.Project.Ecosystem != model.EcosystemYarn {
			return invalid
		}
		if input := entry.CopyDeclarations; input != nil &&
			(m.Remediation == nil || entry.Lock == nil || !model.NodeEcosystem(entry.Project.Ecosystem) ||
				!validEvidence(i, *input, copySource, copyRole)) || !validUsageEvidence(i, entry, m) {
			return invalid
		}
	}
	return nil
}

func validDeclaration(i int, entry projectRun, m manifest) bool {
	p := entry.Project
	if !safeRelative(p.Dir) || p.Name == "" || p.Language == "" ||
		len(p.Workspaces) == 0 || p.Workspaces[0] != "." || p.Inputs == nil || p.Libraries == nil ||
		len(p.Libraries) != 0 || p.Counts != (model.Counts{}) || len(p.Inputs) != len(entry.Passes) || entry.Passes == nil ||
		!slices.Contains([]string{"audited", "failed", "unsupported", "no_lockfile", "excluded"}, entry.Outcome) ||
		!slices.Contains([]string{"", "failed", "unsupported", "no_lockfile", "excluded"}, p.Status) ||
		p.Status != "" && p.Reason == "" || entry.Outcome != "audited" && entry.OutcomeReason == "" {
		return false
	}
	for _, value := range []string{p.Name, p.Language, p.Ecosystem, p.Tool.Name, p.Tool.Version, p.Tool.Pinned, p.Reason, entry.OutcomeReason, entry.Action, entry.Consent} {
		if model.HasFilePath(value) {
			return false
		}
	}
	if p.Tool.Version != "" && p.Tool.Version != "unknown" && !provenanceVersion.MatchString(p.Tool.Version) {
		return false
	}
	composerTool := p.Tool.Name == run.Composer
	if composerTool {
		if p.Ecosystem != "php" || (entry.Composer == nil) != (entry.Lock == nil) ||
			entry.Composer == nil && (p.Status == "" || len(entry.Passes) > 0) ||
			entry.Composer != nil && !validEvidence(i, *entry.Composer, "composer.json", "manifest") ||
			entry.Action != "" || entry.Consent != "" {
			return false
		}
	} else if entry.Composer != nil {
		return false
	}
	if entry.Inventory != nil || len(entry.Sources) != 0 || model.EcosystemOf(p.Ecosystem).Inventory {
		return inventoryProblem(i, entry, m) == ""
	}
	// The ecosystem is checked before the tool: a Yarn project uses OSV-Scanner too (D-3).
	yarnProject := p.Ecosystem == model.EcosystemYarn
	if run.PythonTool(p.Tool.Name) && !yarnProject {
		return p.Ecosystem == "python" && validPythonRuns(i, entry, m)
	}
	if yarnProject && !validYarnRun(i, entry) {
		return false
	}
	// A Node project's lockfile name comes from its ecosystem, Composer's from its tool (D-3).
	lockName := run.LockName(p.Tool.Name)
	if model.NodeEcosystem(p.Ecosystem) && p.Tool.Name != "" {
		lockName = model.NodeLockName(p.Ecosystem)
	}
	// One pass with scope all, whatever --scope is, for a Yarn project (D-6, D-7).
	passScopes := scopes(m.Scope)
	if yarnProject {
		passScopes = []string{"all"}
	}
	if p.Tool.Name != "" && (lockName == "" || !composerTool && !yarnProject && p.Tool.Name != p.Ecosystem) || len(entry.Python) != 0 {
		return false
	}
	if p.Lockfile != nil && (lockName == "" || p.Lockfile.Path != filepath.ToSlash(filepath.Join(p.Dir, lockName))) {
		return false
	}
	for _, member := range p.Workspaces {
		if !safeRelative(member) {
			return false
		}
	}
	if entry.Lock == nil && p.Lockfile != nil && p.Lockfile.SHA256 != "" {
		return false
	}
	if entry.Lock != nil {
		if lockName == "" || p.Lockfile == nil || p.Lockfile.Path != filepath.ToSlash(filepath.Join(p.Dir, lockName)) ||
			p.Lockfile.SHA256 != entry.Lock.SHA256 || !validEvidence(i, *entry.Lock, lockName, "lockfile") {
			return false
		}
	}
	seen := map[string]bool{}
	for n, pass := range entry.Passes {
		if lockName == "" || model.HasFilePath(pass.Reason) || seen[pass.Scope] || !slices.Contains(passScopes, pass.Scope) ||
			pass.Exit == externalExit && m.Mode != "external" ||
			p.Inputs[n] != pass.Input || !validEvidence(i, pass.Input, p.Tool.Name+"-"+pass.Scope+".json", pass.Scope) {
			return false
		}
		if composerTool && m.Mode == "run" {
			if pass.Stderr == nil || !validEvidence(i, *pass.Stderr, run.Composer+"-"+pass.Scope+".stderr", "stderr") {
				return false
			}
		} else if pass.Stderr != nil || composerTool && pass.Exit != externalExit {
			return false
		}
		seen[pass.Scope] = true
	}
	return true
}

func validEvidence(i int, input model.Input, name, role string) bool {
	return input.Path == evidencePath(i, name) && input.Scope == role && sha256Pattern.MatchString(input.SHA256)
}
