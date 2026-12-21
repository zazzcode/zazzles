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
	// The two outputs a later slice of Audit 06 adds for Yarn, stated until then.
	yarnRuntimeLimit = "runtime lifecycle is not evaluated for Yarn projects yet"
	yarnDriversLimit = "database drivers are not inventoried for Yarn projects yet"
	yarnMemberLimit  = "resolutions in a workspace member are not applied by Yarn"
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
	declarations, memberResolutions, err := captureYarnDeclarations(target, p.Project)
	if err != nil {
		p.Project.Status, p.Project.Reason = "failed", err.Error()
		return input, false
	}
	if memberResolutions {
		b.projectLimit(*p, yarnMemberLimit)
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
// settings the lookups need (D-8, D-9). A range is kept as written only when it is a selector
// the copy graph admits; any other range, which may hold a URL, a path or a git reference, is
// saved as a digest.
func captureYarnDeclarations(target string, p model.Project) (yarnlock.Declarations, bool, error) {
	var d yarnlock.Declarations
	root, err := os.OpenRoot(target)
	if err != nil {
		return d, false, errors.New("target could not be opened")
	}
	defer root.Close()
	memberResolutions := false
	for _, member := range p.Workspaces {
		data, err := readBoundDeclaration(root, path.Join(p.Dir, member, "package.json"))
		if err != nil {
			return d, false, fmt.Errorf("package.json of workspace member %s could not be read", member)
		}
		m, err := yarnlock.ReadMember(member, data, keepYarnRange)
		if err != nil {
			return d, false, fmt.Errorf("workspace member %s: %v", member, err)
		}
		d.Members = append(d.Members, m)
		resolutions, incomplete, present := yarnResolutions(data)
		switch {
		case member != ".":
			memberResolutions = memberResolutions || present
		default:
			d.Resolutions, d.ResolutionsIncomplete = resolutions, incomplete
		}
	}
	d.DefaultProtocolChanged = defaultProtocolChanged(root, path.Join(p.Dir, ".yarnrc.yml"))
	d.RegistryPublic = freshness.PublicRegistryDefaults(filepath.Join(target, p.Dir))
	return d, memberResolutions, nil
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

// defaultProtocolChanged reports whether .yarnrc.yml sets a defaultProtocol other than npm:.
// A file that cannot be read is taken as changed, so no range is resolved through a protocol
// the project may not use.
func defaultProtocolChanged(root *os.Root, name string) bool {
	if _, err := root.Lstat(name); errors.Is(err, os.ErrNotExist) {
		return false
	}
	data, err := readBoundDeclaration(root, name)
	var settings map[string]any
	if err != nil || yaml.Unmarshal(data, &settings) != nil {
		return true
	}
	value, set := settings["defaultProtocol"]
	return set && value != "npm:"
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
			if _, gap := lock.Resolve(name, specs[name], d); gap == "" {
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
// format. The lockfile is what is audited, so the project is not failed for it (D-8).
func yarnPackageManager(pinned string, lock yarnlock.Lock) string {
	version, ok := strings.CutPrefix(pinned, "yarn@")
	major, err := strconv.Atoi(strings.SplitN(version, ".", 2)[0])
	if !ok || err != nil {
		return ""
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
	limits := []string{yarnRuntimeLimit, yarnDriversLimit}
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
	if drift := yarnDrift(lock, declarations); len(drift) > 0 {
		limits = append(limits, fmt.Sprintf("%d package.json declarations are not in yarn.lock", len(drift)))
	}
	if declarations.DefaultProtocolChanged && lock.Format == yarnlock.Berry {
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
	if errors.As(err, &missing) && slices.Contains(b.Manifest.Limits, p.Project.Dir+" ("+p.Project.Ecosystem+"): "+yarnConfigLimit) {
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

// validYarnRun checks a Yarn project's manifest entry: OSV-Scanner, the saved yarn.lock and
// declarations, and at most one pass with scope all.
func validYarnRun(i int, entry projectRun, m manifest) bool {
	p := entry.Project
	lock := path.Join(p.Dir, run.YarnLock)
	if p.Tool.Name != run.OSVScanner || p.ScopeRule != yarn.ScopeRule || len(entry.Python) != 0 || entry.PythonDeclarations != nil || entry.CopyDeclarations != nil ||
		entry.Action != "" || entry.Consent != "" || p.Markers != nil || len(p.PythonInputs) != 0 || len(entry.Passes) > 1 ||
		p.Lockfile != nil && p.Lockfile.Path != lock || entry.Lock == nil && p.Lockfile != nil && p.Lockfile.SHA256 != "" ||
		entry.Lock != nil && (p.Lockfile == nil || p.Lockfile.SHA256 != entry.Lock.SHA256 || !validEvidence(i, *entry.Lock, run.YarnLock, "lockfile")) ||
		entry.YarnDeclarations != nil && (entry.Lock == nil || !validEvidence(i, *entry.YarnDeclarations, yarnDeclarationName, "declarations")) {
		return false
	}
	for _, member := range p.Workspaces {
		if !safeRelative(member) {
			return false
		}
	}
	for n, pass := range entry.Passes {
		if pass.Scope != "all" || model.HasFilePath(pass.Reason) || pass.Exit == externalExit && m.Mode != "external" ||
			pass.Stderr != nil || entry.YarnDeclarations == nil || p.Inputs[n] != pass.Input || !validEvidence(i, pass.Input, yarnPass, "all") {
			return false
		}
	}
	return true
}
