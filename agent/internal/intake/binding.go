package intake

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path"
	"slices"
	"strings"
)

const (
	comparisonContextPath   = "raw/comparison-context.json"
	comparisonContextSchema = "zazzles.audit.comparison-context/v1"
	comparisonContextLimit  = 4 << 20
)

type comparisonCapture struct {
	Schema   string `json:"schema"`
	Kind     string `json:"kind"`
	Declared struct {
		Schema           string   `json:"schema"`
		Kind             string   `json:"kind"`
		Lineage          string   `json:"lineage"`
		BaselineRevision string   `json:"baseline_revision"`
		ProjectRoots     []string `json:"project_roots"`
	} `json:"declared"`
	Observed struct {
		Scope        string            `json:"scope"`
		InputsStable bool              `json:"inputs_stable"`
		Discovery    string            `json:"discovery"`
		Projects     []observedProject `json:"projects"`
	} `json:"observed"`
}

type observedProject struct {
	Dir         string          `json:"dir"`
	Ecosystem   string          `json:"ecosystem"`
	Tool        string          `json:"tool"`
	ToolVersion string          `json:"tool_version"`
	Inputs      []observedInput `json:"inputs"`
	Passes      []struct {
		Scope          string `json:"scope"`
		Exit           *int   `json:"exit"`
		Reason         string `json:"reason"`
		ResponseSHA256 string `json:"response_sha256"`
	} `json:"passes"`
}

type observedInput struct {
	Path   string  `json:"path"`
	Role   string  `json:"role"`
	State  string  `json:"state"`
	Size   *int64  `json:"size"`
	SHA256 *string `json:"sha256"`
}

type committedInput struct {
	role   string
	state  string
	size   int64
	sha256 string
}

type gitTreeObject struct {
	mode string
	kind string
	id   string
}

// Bind checks the saved Audit capture against the exact committed resolver inputs at the
// request revision. Inspect separately validates the captured Audit data and detector coverage.
func Bind(repository string, req Request, baselineRevision string) error {
	if !gitHex(baselineRevision) {
		return fmt.Errorf("comparison capture binding requires a full baseline revision")
	}
	tree, projects, err := Inventory(repository, req.Revision)
	if err != nil {
		return err
	}
	expected, err := expectedProjects(req.Projects)
	if err != nil {
		return err
	}
	if tree != req.Tree || len(projects) != len(expected) {
		return fmt.Errorf("requested tree or project inventory differs from the committed revision")
	}
	for _, p := range projects {
		want := expected[p.ID]
		if p.ID != want.ID || p.ExpectedLockSHA256 != want.ExpectedLockSHA256 || !sameSet(p.Members, want.Members) {
			return fmt.Errorf("requested inventory for %s differs from the committed revision", p.ID)
		}
	}
	objects, err := committedObjects(repository, tree)
	if err != nil {
		return err
	}
	inputs := make(map[string]map[string]committedInput, len(projects))
	for _, p := range projects {
		inputs[p.ID], err = committedInputs(repository, p, objects)
		if err != nil {
			return fmt.Errorf("%s: %w", p.ID, err)
		}
	}
	seen := map[string]bool{}
	captures := map[Bundle]string{}
	var all, production Bundle
	for _, b := range req.Bundles {
		if b.Scope != "all" && b.Scope != "production" {
			return fmt.Errorf("unsupported binding scope %q", b.Scope)
		}
		if seen[b.Scope] {
			return fmt.Errorf("duplicate %s binding scope", b.Scope)
		}
		seen[b.Scope] = true
		key := b
		key.Scope = ""
		scope, checked := captures[key]
		if !checked {
			m, err := validateCaptureBinding(b, req.Revision, baselineRevision, expected, inputs)
			if err != nil {
				return fmt.Errorf("%s binding: %w", b.Scope, err)
			}
			scope = m.Scope
			captures[key] = scope
		}
		if scope != "all" && !(b.Scope == "production" && scope == "prod") {
			return fmt.Errorf("comparison capture scope %q does not cover required scope %q", scope, b.Scope)
		}
		if b.Scope == "all" {
			all = b
		} else if scope == "all" {
			production = b
		}
	}
	if !seen["all"] || !seen["production"] {
		return fmt.Errorf("comparison capture binding requires all and production bundle scopes")
	}
	if production.Scope != "" && (all.ManifestSHA256 != production.ManifestSHA256 || all.FindingsSHA256 != production.FindingsSHA256) {
		return fmt.Errorf("combined production capture differs from the pinned all-scope capture")
	}
	return nil
}

func validateCaptureBinding(b Bundle, revision, baseline string, projects map[string]Project, inputs map[string]map[string]committedInput) (manifest, error) {
	var m manifest
	root, err := os.OpenRoot(bundleBase(b.Directory))
	if err != nil {
		return m, fmt.Errorf("open saved Audit bundle: %w", err)
	}
	defer root.Close()
	if !hexSize(b.ManifestSHA256, 64) {
		return m, fmt.Errorf("comparison capture binding requires a manifest SHA-256 pin")
	}
	raw, err := readPinned(root, manifestPath, b.ManifestSHA256, manifestLimit)
	if err != nil {
		return m, err
	}
	if json.Unmarshal(raw, &m) != nil || m.Schema != "zazzles.audit.run/v1" || m.Revision != revision || m.Mode != "run" {
		return m, fmt.Errorf("saved native Audit manifest does not match the committed revision or schema")
	}
	if m.Context == nil {
		return m, fmt.Errorf("comparison capture is missing from saved Audit manifest")
	}
	if m.Context.Path != comparisonContextPath || !hexSize(m.Context.SHA256, 64) {
		return m, fmt.Errorf("comparison capture has an invalid path or SHA-256 pin")
	}
	raw, err = readPinned(root, comparisonContextPath, m.Context.SHA256, comparisonContextLimit)
	if err != nil {
		return m, err
	}
	var c comparisonCapture
	if json.Unmarshal(raw, &c) != nil || c.Schema != comparisonContextSchema || c.Kind != "capture" ||
		c.Declared.Schema != comparisonContextSchema || c.Declared.Kind != "declaration" || c.Declared.Lineage == "" {
		return m, fmt.Errorf("saved comparison context is not a supported Audit capture")
	}
	if c.Declared.BaselineRevision != baseline {
		return m, fmt.Errorf("comparison capture baseline revision does not match the pinned baseline")
	}
	if !c.Observed.InputsStable {
		return m, fmt.Errorf("comparison capture inputs were not stable")
	}
	if m.Incomplete || m.Selection != nil || c.Observed.Discovery != "complete" || c.Observed.Scope != m.Scope {
		return m, fmt.Errorf("comparison capture did not observe complete project discovery and manifest scope")
	}
	roots := make([]string, 0, len(projects))
	for _, p := range projects {
		roots = append(roots, p.Dir)
	}
	if !sameSet(c.Declared.ProjectRoots, roots) {
		return m, fmt.Errorf("comparison capture declared project roots differ from the committed inventory")
	}
	return m, verifyCaptureProjects(m.Projects, c.Observed.Projects, projects, inputs)
}

func verifyCaptureProjects(runs []projectRun, observed []observedProject, projects map[string]Project, inputs map[string]map[string]committedInput) error {
	if len(runs) != len(projects) || len(observed) != len(projects) {
		return fmt.Errorf("comparison capture or manifest project count differs from the committed inventory")
	}
	byID := make(map[string]projectRun, len(runs))
	for _, run := range runs {
		id := run.Project.id()
		want, expected := projects[id]
		if _, seen := byID[id]; seen || !expected {
			return fmt.Errorf("unexpected or duplicate project %q in Audit manifest", id)
		}
		if !sameSet(run.Project.Workspaces, want.Members) || run.Lock == nil || run.Lock.SHA256 != want.ExpectedLockSHA256 {
			return fmt.Errorf("Audit manifest workspace or lock mismatch for project %s", id)
		}
		byID[id] = run
	}
	seen := map[string]bool{}
	for _, p := range observed {
		id := p.Ecosystem + ":" + p.Dir
		run, exists := byID[id]
		if !exists || seen[id] {
			return fmt.Errorf("unexpected or duplicate observed project %s", id)
		}
		seen[id] = true
		if err := verifyCapturePasses(p, run); err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
		if err := verifyCaptureInputs(p.Inputs, inputs[id]); err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
	}
	return nil
}

func verifyCapturePasses(p observedProject, run projectRun) error {
	if p.Tool != run.Project.Tool.Name || p.ToolVersion != run.Project.Tool.Version || len(p.Passes) != len(run.Passes) {
		return fmt.Errorf("observed detector or pass count differs from the manifest")
	}
	for i, pass := range run.Passes {
		observed := p.Passes[i]
		if observed.Scope != pass.Scope || observed.Exit == nil || pass.Exit == nil || *observed.Exit != *pass.Exit ||
			observed.Reason != pass.Reason || observed.ResponseSHA256 != pass.Input.SHA256 || !hexSize(observed.ResponseSHA256, 64) {
			return fmt.Errorf("observed %s detector pass differs from the manifest", observed.Scope)
		}
	}
	return nil
}

func verifyCaptureInputs(inputs []observedInput, expected map[string]committedInput) error {
	seen := map[string]bool{}
	for _, in := range inputs {
		want, exists := expected[in.Path]
		if !exists || in.Role != want.role || seen[in.Path] {
			return fmt.Errorf("unexpected or duplicate captured input %q with role %q", in.Path, in.Role)
		}
		seen[in.Path] = true
		if in.State != want.state || in.Size == nil || *in.Size != want.size || in.SHA256 == nil || *in.SHA256 != want.sha256 {
			return fmt.Errorf("captured input %q state, size or SHA-256 differs from the committed blob", in.Path)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(expected)) {
		if !seen[name] {
			return fmt.Errorf("comparison capture omitted committed input role for %q", name)
		}
	}
	return nil
}

func committedObjects(repository, tree string) (map[string]gitTreeObject, error) {
	data, err := gitRead(repository, manifestLimit, "ls-tree", "-r", "-t", "-z", "--full-tree", tree)
	if err != nil {
		return nil, err
	}
	objects := map[string]gitTreeObject{}
	for row := range bytes.SplitSeq(bytes.TrimSuffix(data, []byte{0}), []byte{0}) {
		if len(row) == 0 {
			continue
		}
		meta, filename, ok := bytes.Cut(row, []byte{'\t'})
		fields := strings.Fields(string(meta))
		if !ok || len(fields) != 3 || !gitHex(fields[2]) {
			return nil, fmt.Errorf("Git returned a malformed committed tree entry")
		}
		objects[string(filename)] = gitTreeObject{mode: fields[0], kind: fields[1], id: fields[2]}
	}
	return objects, nil
}

func committedInputs(repository string, p Project, objects map[string]gitTreeObject) (map[string]committedInput, error) {
	// Match the input roles of Dependency Audit's public comparison capture.
	roles := map[string]string{
		"package.json": "root_manifest", ".npmrc": "registry_policy",
		".nvmrc": "runtime_pin", ".node-version": "runtime_pin",
	}
	lock := npmLock
	if p.Ecosystem == "pnpm" {
		lock = pnpmLock
		roles["pnpm-workspace.yaml"], roles[".pnpmfile.cjs"] = "workspace_config", "resolver_hook"
	} else {
		roles["npm-shrinkwrap.json"] = "lock"
	}
	roles[lock] = "lock"
	for _, member := range p.Members {
		if member != "." {
			roles[path.Join(member, "package.json")] = "member_manifest"
		}
	}
	out := make(map[string]committedInput, len(roles))
	manifests := make(map[string][]byte, len(p.Members))
	var locked []byte
	for _, name := range slices.Sorted(maps.Keys(roles)) {
		file, role := path.Join(p.Dir, name), roles[name]
		in := committedInput{role: role, state: "absent"}
		if object, exists := objects[file]; exists {
			if object.kind != "blob" || (object.mode != "100644" && object.mode != "100755") {
				return nil, fmt.Errorf("committed Audit input %q is not a regular blob", file)
			}
			raw, err := gitRead(repository, largeLimit, "cat-file", "blob", object.id)
			if err != nil {
				return nil, fmt.Errorf("read committed Audit input %q: %w", file, err)
			}
			in.state, in.size, in.sha256 = "present", int64(len(raw)), digest(raw)
			if role == "root_manifest" || role == "member_manifest" {
				manifests[path.Dir(name)] = raw
			}
			if name == lock {
				locked = raw
			}
		} else if role == "root_manifest" || role == "member_manifest" || name == lock {
			return nil, fmt.Errorf("required committed Audit input %q is absent", file)
		}
		out[file] = in
	}
	if err := verifyLockedSelectors(p.Ecosystem, locked, manifests); err != nil {
		return nil, err
	}
	return out, nil
}
