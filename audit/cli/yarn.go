package cli

import (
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

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/parse/osvscanner"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"github.com/zazzcode/zazzles/audit/internal/parse/yarn"
	"github.com/zazzcode/zazzles/audit/internal/run"
	"github.com/zazzcode/zazzles/internal/yarnlock"
	"gopkg.in/yaml.v3"
)

const (
	yarnDeclarationName = "yarn-declarations.json"
	yarnPass            = run.OSVScanner + "-all.json"
	// yarnConfigLimit names an osv-scanner.toml beside yarn.lock; the cross-check failure
	// reason says it may be the cause when it is present.
	yarnConfigLimit    = "osv-scanner.toml beside yarn.lock can suppress advisories"
	yarnConfigExcludes = "; osv-scanner.toml may exclude them"
	// yarnProtocolLimit: Berry's lookup name@npm:range is not tried when defaultProtocol changes (D-8).
	yarnProtocolLimit = ".yarnrc.yml changes defaultProtocol; ranges without a protocol are not resolved"
	// yarnProtocolUnknownLimit: a .yarnrc.yml that cannot be read; the lookup is not tried either.
	yarnProtocolUnknownLimit = ".yarnrc.yml could not be read; defaultProtocol is not known"
	yarnMemberLimit          = "resolutions in a workspace member are not applied by Yarn"
	// The release-age limits of D-9: a Berry project without npmMinimalAgeGate, a gate Yarn
	// refuses or a file that cannot be read, a per-scope gate, a gate outside the repository and
	// a file outside it that cannot be read.
	yarnReleaseAgeDefaultLimit        = "Yarn's default release age is not applied; the Yarn version is not known from yarn.lock"
	yarnReleaseAgeInvalidLimit        = ".yarnrc.yml npmMinimalAgeGate could not be read; the release age is not known"
	yarnReleaseAgeScopeLimit          = ".yarnrc.yml sets a release age per scope; the longest is applied to every package"
	yarnReleaseAgeOutsideLimit        = "npmMinimalAgeGate is set in a .yarnrc.yml outside the repository; it is not read"
	yarnReleaseAgeOutsideUnknownLimit = "a .yarnrc.yml outside the repository could not be read; a release-age gate there is not known"
	// yarnPinUnknownLimit: a yarn@ pin whose major version cannot be read (D-8).
	yarnPinUnknownLimit = "packageManager pins Yarn without an exact version; the Yarn line is not known"
)

// runYarn audits one Yarn project: the lockfile and the declarations are saved, the reader
// checks the lockfile before OSV-Scanner runs, and the one pass is saved with scope all,
// whatever --scope is, because scope is computed from the manifests (D-6, D-7).
func (b *bundle) runYarn(i int, target string, env Env, stderr io.Writer, timeout time.Duration) {
	p := &b.Manifest.Projects[i]
	if env.Context.Err() != nil {
		p.Project.Status, p.Project.Reason = "failed", "canceled"
		return
	}
	input, ok := b.prepareYarn(i, target)
	if !ok {
		return
	}
	dir := filepath.Join(target, p.Project.Dir)
	tool := run.CheckYarnTool(env.Context, target, dir, timeout)
	if !tool.Supports() {
		toolDiagnostic(stderr, tool.Diagnostic)
		p.Project.Status, p.Project.Reason = "failed", tool.Reason
		return
	}
	p.Project.Tool.Version = tool.Version
	if !tool.Tested {
		b.projectLimit(*p, run.OSVScanner+" "+tool.Version+" is untested")
	}
	result := run.AuditYarn(env.Context, tool, input)
	toolDiagnostic(stderr, result.Stderr)
	b.addPass(i, "all", result)
	current, err := run.ReadRegular(filepath.Join(dir, run.YarnLock))
	switch {
	case result.Reason == "canceled":
		p.Project.Status, p.Project.Reason = "failed", "canceled"
	case err != nil || string(current) != string(input.Lock):
		p.Project.Status, p.Project.Reason = "failed", "lockfile changed during audit"
	}
}

// ingestYarn reads a supplied OSV-Scanner output for a Yarn project (--osv-yarn), with the
// lockfile and declarations taken from the target as a run takes them.
func (b *bundle) ingestYarn(i int, target, file string, versions map[string]string) error {
	p := &b.Manifest.Projects[i]
	if p.Project.Status != "" {
		return nil
	}
	p.Project.Tool.Version = versions[run.OSVScanner]
	if p.Project.Tool.Version == "" {
		p.Project.Tool.Version = "unknown"
		b.projectLimit(*p, "historical audit tool version is unknown")
	}
	if _, ok := b.prepareYarn(i, target); !ok && p.Project.Status != "" {
		return nil
	}
	if file == "" {
		p.Project.Status, p.Project.Reason = "failed", "no OSV-Scanner evidence was supplied for this project"
		return nil
	}
	data, err := run.ReadRegular(file)
	if err != nil {
		return fmt.Errorf("read OSV-Scanner evidence: %w", err)
	}
	b.addPass(i, "all", run.Result{Stdout: data, Exit: externalExit})
	return nil
}

// prepareYarn saves the lockfile and the declarations. It reports false when OSV-Scanner must
// not run: the project failed, or the reader rejects the lockfile, which normalize then reports
// from the saved bytes.
func (b *bundle) prepareYarn(i int, target string) (run.YarnInput, bool) {
	p := &b.Manifest.Projects[i]
	input := run.PrepareYarn(filepath.Join(target, p.Project.Dir))
	if input.Status != "" {
		p.Project.Status, p.Project.Reason = input.Status, input.Reason
		return input, false
	}
	b.addLock(i, run.YarnLock, input.Lock)
	if input.Config != nil {
		b.projectLimit(*p, yarnConfigLimit)
	}
	// The release age is read once, here, for every project whose lockfile is saved: its limits
	// are stated now, with the others the saved files give, and captureCopyDeclarations saves the
	// same reading after the run.
	var ageLimits []string
	if root, err := os.OpenRoot(target); err == nil {
		age := new(copyDeclarations)
		ageLimits = age.readYarnReleaseAge(root, target, p.Project, input.Lock)
		root.Close()
		if b.yarnReleaseAge == nil {
			b.yarnReleaseAge = map[int]*copyDeclarations{}
		}
		b.yarnReleaseAge[i] = age
	}
	declarations, limits, err := captureYarnDeclarations(target, p.Project)
	if err != nil {
		p.Project.Status, p.Project.Reason = "failed", err.Error()
		return input, false
	}
	limits = append(limits, ageLimits...)
	for _, limit := range limits {
		b.projectLimit(*p, limit)
	}
	encoded, err := declarations.Encode()
	if err != nil {
		p.Project.Status, p.Project.Reason = "failed", "yarn declarations could not be saved: "+err.Error()
		return input, false
	}
	p.YarnDeclarations = b.addRaw(i, yarnDeclarationName, "declarations", encoded)
	return input, input.Scannable()
}

// captureYarnDeclarations reads each member's package.json, the root resolutions and the
// settings the lookups need (D-8, D-9), and returns the limits they give. A range is kept as
// written only when it is a selector the copy graph admits; any other range, which may hold a
// URL, a path or a git reference, is saved as a digest.
func captureYarnDeclarations(target string, p model.Project) (yarnlock.Declarations, []string, error) {
	var d yarnlock.Declarations
	root, err := os.OpenRoot(target)
	if err != nil {
		return d, nil, errors.New("target could not be opened")
	}
	defer root.Close()
	var limits []string
	memberResolutions, unnamed := false, 0
	for _, member := range p.Workspaces {
		data, err := readBoundDeclaration(root, path.Join(p.Dir, member, "package.json"))
		if err != nil {
			return d, nil, fmt.Errorf("package.json of workspace member %s could not be read", member)
		}
		m, err := yarnlock.ReadMember(member, data, keepYarnRange)
		if err != nil {
			return d, nil, fmt.Errorf("workspace member %s: %v", member, err)
		}
		d.Members = append(d.Members, m)
		unnamed += m.Unnamed
		resolutions, incomplete, present := yarnResolutions(data)
		switch {
		case member != ".":
			memberResolutions = memberResolutions || present
		default:
			d.Resolutions, d.ResolutionsIncomplete = resolutions, incomplete
		}
	}
	if memberResolutions {
		limits = append(limits, yarnMemberLimit)
	}
	if unnamed > 0 {
		limits = append(limits, fmt.Sprintf("%d package.json dependency names are not package names; they are not read", unnamed))
	}
	dir := filepath.Join(target, p.Dir)
	changed, known := yarnDefaultProtocol(dir)
	d.DefaultProtocolChanged = changed || !known
	if !known {
		limits = append(limits, yarnProtocolUnknownLimit)
	}
	d.RegistryPublic = freshness.PublicRegistryFor(dir, p.Ecosystem)
	return d, limits, nil
}

func keepYarnRange(rng string) bool { return rng != "" && pnpm.CopySelector(rng) == rng }

// yarnResolutions reads a manifest's `resolutions`. A bare package name or `**/name` with a
// plain version or range, `npm:` allowed, is understood and saved without the protocol; any
// other key or value marks the resolutions incomplete (D-8).
func yarnResolutions(manifest []byte) (map[string]string, bool, bool) {
	var raw struct {
		Resolutions map[string]json.RawMessage `json:"resolutions"`
	}
	if json.Unmarshal(manifest, &raw) != nil || raw.Resolutions == nil {
		return nil, false, false
	}
	understood := map[string]string{}
	incomplete := false
	for _, key := range slices.Sorted(maps.Keys(raw.Resolutions)) {
		var value string
		_ = json.Unmarshal(raw.Resolutions[key], &value)
		name := strings.TrimPrefix(key, "**/")
		plain, _ := strings.CutPrefix(value, "npm:")
		if value == "" || !yarnlock.ValidName(name) || !keepYarnRange(value) || strings.ContainsAny(plain, "@:/") ||
			understood[name] != "" && understood[name] != plain {
			incomplete = true
			continue
		}
		understood[name] = plain
	}
	if len(understood) == 0 {
		understood = nil
	}
	return understood, incomplete, true
}

// yarnDefaultProtocol reports whether Yarn's defaultProtocol for a project is other than npm:,
// and whether that is known. Yarn reads it from YARN_DEFAULT_PROTOCOL, else from the nearest
// .yarnrc.yml that sets it: the project, its ancestors, then the home directory, the files the
// registry check reads. A .yarnrc.yml that cannot be read leaves it unknown.
func yarnDefaultProtocol(project string) (changed, known bool) {
	if value := os.Getenv("YARN_DEFAULT_PROTOCOL"); value != "" {
		return value != "npm:", true
	}
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return false, false
	}
	for _, file := range freshness.YarnSettingsFiles(home, project) {
		if filepath.Ext(file) != ".yml" {
			continue
		}
		stat, err := os.Lstat(file)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || !stat.Mode().IsRegular() || stat.Size() > copyFileLimit {
			return false, false
		}
		data, err := os.ReadFile(file)
		var settings map[string]any
		if err != nil || yaml.Unmarshal(data, &settings) != nil {
			return false, false
		}
		if value, set := settings["defaultProtocol"]; set {
			changed = value != "npm:"
		}
	}
	return changed, true
}

// yarnDrift lists, per member manifest, the declarations no lockfile key resolves (D-8). A
// range saved as a digest is listed without its range.
func yarnDrift(lock yarnlock.Lock, d yarnlock.Declarations) []manifestDrift {
	var out []manifestDrift
	for _, m := range d.Members {
		specs := map[string]string{}
		for _, group := range []map[string]string{m.Development, m.Optional, m.Dependencies} {
			maps.Copy(specs, group)
		}
		for _, name := range slices.Sorted(maps.Keys(specs)) {
			if !yarnlock.ValidName(name) {
				continue
			}
			if _, gap := lock.Resolve(m.Locator(), name, specs[name], d); gap == "" {
				continue
			}
			rng := specs[name]
			if strings.HasPrefix(rng, yarnlock.DigestPrefix) {
				rng = ""
			}
			out = append(out, manifestDrift{Manifest: path.Join(m.Dir, "package.json"), Name: name, Range: plainRange(rng)})
		}
	}
	return out
}

// yarnPackageManager states a packageManager pin whose Yarn line does not write the lockfile's
// format, or whose major version cannot be read; the pin's text is not repeated. The lockfile is
// what is audited, so the project is not failed for it (D-8).
func yarnPackageManager(pinned string, lock yarnlock.Lock) string {
	version, ok := strings.CutPrefix(pinned, "yarn@")
	if !ok {
		return ""
	}
	major, err := strconv.Atoi(strings.SplitN(version, ".", 2)[0])
	if err != nil || major < 1 {
		return yarnPinUnknownLimit
	}
	format := ""
	switch {
	case major == 1 && lock.Format == yarnlock.Berry:
		format = "Berry"
	case major >= 2 && lock.Format == yarnlock.V1:
		format = "v1"
	default:
		return ""
	}
	return fmt.Sprintf("packageManager names Yarn %d and yarn.lock is in the %s format", major, format)
}

// yarnLibraries reads a Yarn project from its saved lockfile, declarations and OSV-Scanner
// pass. Records are kept when the cross-check fails, as for Python and PHP (D-12).
func (b bundle) yarnLibraries(p projectRun) ([]model.Library, []string, error) {
	var limits []string
	if p.Lock == nil || p.YarnDeclarations == nil {
		return nil, limits, errors.New("lockfile evidence missing")
	}
	lockData, declData := b.Raw[p.Lock.Path], b.Raw[p.YarnDeclarations.Path]
	lock, err := yarnlock.Read(lockData)
	if err != nil {
		return nil, limits, fmt.Errorf("yarn.lock could not be read: %v", err)
	}
	declarations, err := yarnlock.ReadDeclarations(declData)
	if err != nil {
		return nil, limits, err
	}
	members := make([]string, len(declarations.Members))
	for i, m := range declarations.Members {
		members[i] = m.Dir
	}
	if !slices.Equal(members, slices.Sorted(slices.Values(p.Project.Workspaces))) {
		return nil, limits, errors.New("yarn declarations do not match the project's workspaces")
	}
	if drift := yarnDrift(lock, declarations); len(drift) > 0 {
		limits = append(limits, fmt.Sprintf("%d package.json declarations are not in yarn.lock", len(drift)))
	}
	if declarations.DefaultProtocolChanged && lock.Format == yarnlock.Berry && !b.hasProjectLimit(p, yarnProtocolUnknownLimit) {
		limits = append(limits, yarnProtocolLimit)
	}
	if limit := yarnPackageManager(p.Project.Tool.Pinned, lock); limit != "" {
		limits = append(limits, limit)
	}
	if len(p.Passes) != 1 {
		return nil, limits, errors.New("OSV-Scanner evidence missing")
	}
	pass := p.Passes[0]
	raw := b.Raw[pass.Input.Path]
	switch {
	case pass.Reason != "":
		return nil, limits, errors.New(pass.Reason)
	case pass.Exit == 128:
		// OSV-Scanner extracted nothing: clean only when the reader finds no registry copy.
		inventory, err := yarn.Inventory(lockData, declData, "all")
		if err != nil || len(inventory) > 0 {
			return nil, limits, errors.New("OSV-Scanner exited 128: no packages were extracted")
		}
		return []model.Library{}, limits, nil
	case pass.Exit != 0 && pass.Exit != 1 && pass.Exit != externalExit:
		return nil, limits, fmt.Errorf("%s exited with code %d", run.OSVScanner, pass.Exit)
	}
	libraries, found, err := yarn.Libraries(raw, lockData, declData, b.Manifest.Scope)
	limits = append(limits, found...)
	for i := range libraries {
		libraries[i].Fix = model.NodeFix(libraries[i], npm.MatchRange)
	}
	var missing yarn.NotExamined
	if errors.As(err, &missing) && b.hasProjectLimit(p, yarnConfigLimit) {
		err = errors.New(err.Error() + yarnConfigExcludes)
	}
	if err == nil {
		rows, _ := osvscanner.ReadNPM(raw)
		vulnerable := slices.ContainsFunc(rows, func(r osvscanner.NPMPackage) bool { return len(r.Advisories) > 0 })
		if pass.Exit == 1 && !vulnerable || pass.Exit == 0 && vulnerable {
			err = errors.New("tool exit code disagrees with its JSON findings")
		}
	}
	return libraries, limits, err
}

// hasProjectLimit reports whether the run stated a limit for the project.
func (b bundle) hasProjectLimit(p projectRun, limit string) bool {
	return slices.Contains(b.Manifest.Limits, p.Project.Dir+" ("+p.Project.Ecosystem+"): "+limit)
}

// validYarnRun checks what only a Yarn project's manifest entry has: OSV-Scanner as its tool,
// the Yarn scope rule, no input of another ecosystem, and the declarations every pass is read
// with. The lockfile, workspaces, passes and copy declarations are checked with npm's and
// pnpm's in validDeclaration and validateManifest, keyed by ecosystem (D-3).
func validYarnRun(i int, entry projectRun) bool {
	p := entry.Project
	return p.Tool.Name == run.OSVScanner && p.ScopeRule == yarn.ScopeRule && len(entry.Python) == 0 && entry.PythonDeclarations == nil &&
		entry.Action == "" && entry.Consent == "" && p.Markers == nil && len(p.PythonInputs) == 0 &&
		(entry.YarnDeclarations == nil || entry.Lock != nil && validEvidence(i, *entry.YarnDeclarations, yarnDeclarationName, "declarations")) &&
		(len(entry.Passes) == 0 || entry.YarnDeclarations != nil)
}
