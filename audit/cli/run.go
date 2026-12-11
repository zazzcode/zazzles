package cli

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"github.com/zazzcode/zazzles/audit/internal/run"
)

func runCommand(args []string, env Env, stdout, stderr io.Writer) int {
	fs := flags("run", stderr)
	var options commonFlags
	options.bind(fs, ".")
	var detail enrichmentFlags
	detail.bind(fs)
	var packageFreshness freshnessFlags
	packageFreshness.bind(fs)
	var members []string
	fs.Func("member", "target-relative workspace member (repeatable)", func(dir string) error {
		members = append(members, dir)
		return nil
	})
	noInput := fs.Bool("no-input", false, "never prompt to generate a lockfile")
	timeout := fs.Duration("timeout", defaultTimeout, "timeout per package-manager command")
	usageScan := fs.String("usage-scan", "auto", "auto scans npm and pnpm project files for references to declared dependencies; off skips it")
	contextFile := fs.String("comparison-context", "", "opt-in comparison context declaration to capture with the bundle")
	frozenInput := fs.Bool("frozen-input", false, "audit npm locks using the pinned local snapshot in the comparison context")
	frozenExport := fs.String("export-frozen-input", "", "export a reconciled snapshot for offline npm matching")
	frozenCatalog := fs.String("frozen-catalog", "", "independently captured npm advisory catalog for snapshot export")
	frozenCatalogSHA := fs.String("frozen-catalog-sha256", "", "approved SHA-256 of the npm advisory catalog")
	var phpSources, imageReports []string
	bindPHPRuntimes(fs, &phpSources)
	bindImageReports(fs, &imageReports)
	if fs.Parse(args) != nil {
		return exitUsage
	}
	if err := options.validate(fs); err != nil {
		return usage(stderr, err.Error())
	}
	if err := packageFreshness.validate(); err != nil {
		return usage(stderr, err.Error())
	}
	if !detail.validate(stderr) {
		return exitUsage
	}
	if *timeout <= 0 {
		return usage(stderr, "--timeout must be positive")
	}
	if err := usageScanMode(*usageScan); err != nil {
		return usage(stderr, err.Error())
	}
	if *frozenInput || *frozenExport != "" {
		if *contextFile == "" || options.scope != "all" || len(options.selected) != 0 || len(members) != 0 {
			return usage(stderr, "frozen input requires --comparison-context and the complete target scope")
		}
	}
	if *frozenInput {
		if *frozenExport != "" || *frozenCatalog != "" || *frozenCatalogSHA != "" || len(imageReports) != 0 ||
			len(phpSources) != 0 || packageFreshness.enabled || detail.remediationFacts || detail.inspectArtifacts ||
			detail.cacheDir != "" || explicitlySet(fs, "sources") || explicitlySet(fs, "usage-scan") && *usageScan != "off" {
			return usage(stderr, "--frozen-input uses only local lockfiles and its pinned snapshot")
		}
		return runFrozenInput(options, *contextFile, env, stdout, stderr)
	}
	if (*frozenExport != "") != (*frozenCatalog != "" && *frozenCatalogSHA != "") ||
		*frozenExport == "" && (*frozenCatalog != "" || *frozenCatalogSHA != "") {
		return usage(stderr, "--export-frozen-input requires --frozen-catalog and --frozen-catalog-sha256")
	}
	var declared *compare.Context
	var fixture string
	if *contextFile != "" {
		read, observed, readErr := readDeclaration(*contextFile)
		if readErr != nil {
			return usage(stderr, readErr.Error())
		}
		declared, fixture = read, observed
	}
	rc := newRunContext(env)
	target, err := absDir(options.target)
	if err != nil {
		return usage(stderr, err.Error())
	}
	if root, member := run.MemberTarget(target); root != "" {
		return usage(stderr, fmt.Sprintf("%q uses the workspace lockfile at %q. Run Audit with --target %q --member %q", target, root, root, member))
	}
	out, err := destination(options.out, target, "", options.replace)
	if err != nil {
		return usage(stderr, err.Error())
	}
	var export *frozenExportPlan
	if *frozenExport != "" {
		export, err = prepareFrozenExport(*frozenExport, *frozenCatalog, *frozenCatalogSHA, target, out)
		if err != nil {
			return frozenProfileFailure(stderr, err)
		}
	}
	if err := rc.openCache(detail, target, out, env); err != nil {
		return usage(stderr, err.Error())
	}
	discoverStart := rc.now()
	d := run.Detect(target, out)
	phpRuntimes, err := readPHPRuntimes(phpSources, d.Projects)
	if err != nil {
		return usage(stderr, err.Error())
	}
	b := newBundle(target, options, d, env.Now(), "run")
	if err := b.selectWorkspaceMembers(target, members); err != nil {
		return usage(stderr, err.Error())
	}
	if *usageScan == "auto" {
		b.enableUsageScan(target, out)
	}
	var preInputs map[string][]compare.ObservedInput
	if declared != nil {
		inputs, err := hashInputs(target, b.Manifest.Projects)
		if err != nil {
			return operational(stderr, err)
		}
		preInputs = inputs
	}
	rc.add("discover", rc.now().Sub(discoverStart))
	nativeStart := rc.now()
	_, ci := os.LookupEnv("CI")
	canPrompt := !ci && !*noInput && env.IsTerminal != nil && env.IsTerminal()
	var stdin *bufio.Reader
	if canPrompt {
		stdin = bufio.NewReader(env.Stdin)
	}
	for i := range b.Manifest.Projects {
		b.runProject(i, target, env, stdin, stderr, *timeout)
	}
	b.recordOrigin("run", options, detail, packageFreshness, *timeout, noInput, &canPrompt, env)
	f := b.normalize()
	b.recordOutcomes(f)
	b.captureCopyDeclarations(target, detail.remediationFacts)
	b.captureRecommendationInputs(target, detail, env)
	rc.add("native_audit", rc.now().Sub(nativeStart))
	f.Remediation = &model.Remediation{}
	b.candidates = newCandidateEvidence(detail, env, rc)
	enrichFindings(&f, detail, env, rc, stderr)
	if packageFreshness.enabled {
		b.checkMaintenance(&f, target, detail, packageFreshness, env, rc)
	}
	now := env.Now()
	assessPlatform(&f, target, phpRuntimes, now)
	collectImageReports(&f, imageReports, now)
	if declared != nil {
		postInputs, err := hashInputs(target, b.Manifest.Projects)
		if err != nil {
			return operational(stderr, err)
		}
		if err := b.recordCapture(declared, fixture, preInputs, postInputs, f, env.executable, export != nil); err != nil {
			return operational(stderr, err)
		}
	}
	if err := b.publish(out, f, options.replace, rc); err != nil {
		return operational(stderr, err)
	}
	if export != nil {
		if err := export.write(out, target, b); err != nil {
			return frozenProfileFailure(stderr, err)
		}
	}
	return finishRun(f, out, rc, stdout, stderr)
}

func scopes(scope string) []string {
	if scope == "prod" {
		return []string{"prod"}
	}
	return []string{"all", "prod"}
}

func (b *bundle) runProject(i int, target string, env Env, stdin *bufio.Reader, stderr io.Writer, timeout time.Duration) {
	p := &b.Manifest.Projects[i]
	if p.Project.Status == "excluded" {
		return
	}
	if p.Project.Ecosystem == "php" {
		if p.Project.Status == "" {
			b.runComposer(i, target, env, stderr, timeout)
		}
		return
	}
	if p.Project.Ecosystem == "python" {
		if p.Project.Status == "" {
			b.runPython(i, target, env, stderr, timeout)
		}
		return
	}
	if env.Context.Err() != nil {
		p.Project.Status, p.Project.Reason = "failed", "canceled"
		return
	}
	missing := p.Project.Status == "no_lockfile"
	if p.Project.Status != "" && (!missing || stdin == nil) {
		return
	}
	name := p.Project.Tool.Name
	dir := filepath.Join(target, p.Project.Dir)
	tool := run.CheckTool(env.Context, name, target, dir, p.Project.Tool.Pinned, timeout)
	if !tool.Supports() {
		toolDiagnostic(stderr, tool.Diagnostic)
		if missing && tool.Reason != "canceled" {
			p.Project.Reason += "; " + tool.Reason
		} else {
			p.Project.Status, p.Project.Reason = "failed", tool.Reason
		}
		return
	}
	p.Project.Tool.Version = tool.Version
	if !tool.Tested {
		b.projectLimit(*p, name+" "+tool.Version+" is untested")
	}
	if expected, ok := strings.CutPrefix(p.Project.Tool.Pinned, "npm@"); ok &&
		strings.Split(expected, "+")[0] != tool.Version {
		b.projectLimit(*p, "npm ran a different version from packageManager")
	}
	lock := filepath.Join(dir, run.LockName(name))
	if missing && !generateLock(p, tool, dir, lock, env, stdin, stderr) {
		return
	}
	lockData, err := run.ReadRegular(lock)
	if err != nil {
		p.Project.Status, p.Project.Reason = "failed", "expected lockfile could not be read"
		return
	}
	if name == "pnpm" && missing {
		if _, err := pnpm.SelectLockDocuments(lockData); err != nil {
			p.Project.Status, p.Project.Reason = "failed", err.Error()
			return
		}
	}
	b.addLock(i, run.LockName(name), lockData)
	for _, pass := range scopes(b.Manifest.Scope) {
		if env.Context.Err() != nil {
			p.Project.Status, p.Project.Reason = "failed", "canceled"
			return
		}
		result := run.Audit(env.Context, tool, pass)
		toolDiagnostic(stderr, result.Stderr)
		b.addPass(i, pass, result)
		current, err := run.ReadRegular(lock)
		if err != nil || !bytes.Equal(lockData, current) {
			p.Project.Status, p.Project.Reason = "failed", "lockfile changed during audit"
			return
		}
		if result.Reason == "canceled" {
			p.Project.Status, p.Project.Reason = "failed", "canceled"
			return
		}
		if result.Reason != "" || !slices.Contains([]int{0, 1}, result.Exit) {
			return
		}
	}
}

func generateLock(p *projectRun, tool run.CheckedTool, dir, lock string, env Env, stdin *bufio.Reader, stderr io.Writer) bool {
	if !tool.CanGenerate() {
		p.Project.Reason += "; automatic generation is unavailable for this project configuration"
		return false
	}
	command := strings.TrimPrefix(strings.SplitN(run.LockfileHint(p.Project.Tool.Name), ";", 2)[0], "in a trusted checkout run ")
	fmt.Fprintf(stderr, "Project: %q\nExpected lockfile: %s\nCommand: %s\n", dir, filepath.Base(lock), command)
	fmt.Fprintln(stderr, "Generation resolves versions available today and may use configured registries and local caches.")
	if p.Project.Tool.Name == "pnpm" {
		fmt.Fprintln(stderr, "pnpm may also update package.json.")
	}
	fmt.Fprint(stderr, "Generate the lockfile now? [y/N] ")
	answers := make(chan string, 1)
	go func() {
		line, err := stdin.ReadString('\n')
		if err != nil {
			answers <- ""
			return
		}
		answers <- strings.ToLower(strings.TrimSpace(line))
	}()
	select {
	case <-env.Context.Done():
		p.Project.Status, p.Project.Reason = "failed", "canceled"
		return false
	case answer := <-answers:
		if answer != "y" && answer != "yes" {
			p.Consent = "declined"
			return false
		}
	}
	p.Consent, p.Action = "approved", command
	result := run.Generate(env.Context, tool)
	toolDiagnostic(stderr, result.Stderr)
	stat, err := os.Lstat(lock)
	if result.Exit != 0 || err != nil || !stat.Mode().IsRegular() {
		p.Project.Status, p.Project.Reason = "failed", "lockfile generation failed; inspect the checkout for changes"
		if result.Reason == "canceled" {
			p.Project.Reason = "canceled"
		} else if result.Reason != "" {
			p.Project.Reason = result.Reason + "; inspect the checkout for changes"
		}
		fmt.Fprintln(stderr, "Inspect the checkout for changes after the incomplete lockfile operation.")
		return false
	}
	p.Project.Status, p.Project.Reason = "", ""
	return true
}

func (b *bundle) projectLimit(p projectRun, limit string) {
	b.Manifest.Limits = append(b.Manifest.Limits, p.Project.Dir+" ("+p.Project.Ecosystem+"): "+limit)
}
