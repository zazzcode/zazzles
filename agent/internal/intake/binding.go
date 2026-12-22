package intake

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"slices"
	"time"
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
		AssessedAt   time.Time         `json:"assessed_at"`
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
	return newSnapshot(repository).bind(req, baselineRevision)
}

func (s *committedSnapshot) bind(req Request, baselineRevision string) error {
	expected, err := s.requestedProjects(req)
	if err != nil {
		return err
	}
	return s.bindCaptures(req, baselineRevision, expected)
}

// requestedProjects returns the request's projects by ID when they are the committed inventory
// of its revision and tree.
func (s *committedSnapshot) requestedProjects(req Request) (map[string]Project, error) {
	tree, projects, err := s.inventory(req.Revision)
	if err != nil {
		return nil, err
	}
	expected, err := expectedProjects(req.Projects)
	if err != nil {
		return nil, err
	}
	if tree != req.Tree || len(projects) != len(expected) {
		return nil, fmt.Errorf("requested tree or project inventory differs from the committed revision")
	}
	for _, p := range projects {
		want := expected[p.ID]
		if p.ID != want.ID || p.ExpectedLockSHA256 != want.ExpectedLockSHA256 || !sameSet(p.Members, want.Members) {
			return nil, fmt.Errorf("requested inventory for %s differs from the committed revision", p.ID)
		}
	}
	return expected, nil
}

// bindCaptures checks the request's saved captures against the committed inputs of its projects.
func (s *committedSnapshot) bindCaptures(req Request, baselineRevision string, expected map[string]Project) error {
	if !gitHex(baselineRevision) {
		return fmt.Errorf("comparison capture binding requires a full baseline revision")
	}
	inputs := make(map[string]map[string]committedInput, len(expected))
	for _, id := range slices.Sorted(maps.Keys(expected)) {
		p := expected[id]
		var err error
		inputs[p.ID], err = s.committedInputs(p)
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
	c, err := readComparisonCapture(root, m)
	if err != nil {
		return m, err
	}
	if c.Declared.BaselineRevision != baseline {
		return m, fmt.Errorf("comparison capture declares baseline revision %q, not the expected %q", c.Declared.BaselineRevision, baseline)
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
		slices.Sort(roots)
		return m, fmt.Errorf("comparison capture declared project roots %q differ from the committed inventory's project directories %q; declare the inventory's directories and capture again",
			slices.Sorted(slices.Values(c.Declared.ProjectRoots)), roots)
	}
	return m, verifyCaptureProjects(m.Projects, c.Observed.Projects, projects, inputs)
}

// readComparisonCapture reads the comparison capture m pins in the bundle opened at root.
func readComparisonCapture(root *os.Root, m manifest) (comparisonCapture, error) {
	var c comparisonCapture
	if m.Context.Path != comparisonContextPath || !hexSize(m.Context.SHA256, 64) {
		return c, fmt.Errorf("comparison capture has an invalid path or SHA-256 pin")
	}
	raw, err := readPinned(root, comparisonContextPath, m.Context.SHA256, comparisonContextLimit)
	if err != nil {
		return c, err
	}
	if json.Unmarshal(raw, &c) != nil || c.Schema != comparisonContextSchema || c.Kind != "capture" ||
		c.Declared.Schema != comparisonContextSchema || c.Declared.Kind != "declaration" || c.Declared.Lineage == "" {
		return c, fmt.Errorf("saved comparison context is not a supported Audit capture")
	}
	return c, nil
}

// InspectRepository is InspectCommitted that also binds the request's comparison capture to the
// committed inventory, as Bind does before outcome, trials and init. A capture that does not bind
// holds the result, so a wrong declaration shows at intake and not after the next capture. A
// repository that cannot be read, or that does not hold the request's tree and inventory, is an
// error. The baseline is the one the capture declares: only the later commands know which one was
// pinned. A bundle saved without a comparison context is inspected as before.
func InspectRepository(repository string, request Request) (Result, error) {
	result, err := InspectCommitted(repository, request)
	if err != nil {
		return result, err
	}
	baseline, saved, err := declaredBaseline(request)
	if !saved {
		return result, nil
	}
	snapshot := newSnapshot(repository)
	expected, inventoryErr := snapshot.requestedProjects(request)
	if inventoryErr != nil {
		return result, inventoryErr
	}
	if err == nil {
		err = snapshot.bindCaptures(request, baseline, expected)
	}
	if errors.Is(err, errCommittedRead) {
		return result, err
	}
	if err != nil {
		result.Reasons = append(result.Reasons, "comparison binding: "+err.Error())
		slices.Sort(result.Reasons)
		result.Qualified, result.RecommendationsAvailable = false, false
	}
	return result, nil
}

// declaredBaseline returns the baseline revision the first readable bundle's comparison capture
// declares, and whether any bundle saved one. Inspect holds a bundle whose manifest cannot be read.
func declaredBaseline(request Request) (baseline string, saved bool, err error) {
	for _, b := range request.Bundles {
		root, err := os.OpenRoot(bundleBase(b.Directory))
		if err != nil {
			continue
		}
		defer root.Close()
		raw, err := readPinned(root, manifestPath, b.ManifestSHA256, manifestLimit)
		var m manifest
		if err != nil || json.Unmarshal(raw, &m) != nil || m.Context == nil {
			continue
		}
		c, err := readComparisonCapture(root, m)
		return c.Declared.BaselineRevision, true, err
	}
	return "", false, nil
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

// errCommittedRead marks a committed input that Git could not return: a repository failure, not a
// property of the capture or of the committed content.
var errCommittedRead = errors.New("read committed Audit input")

func (s *committedSnapshot) committedInputs(p Project) (map[string]committedInput, error) {
	// Match the input roles of Dependency Audit's public comparison capture.
	roles := map[string]string{
		"package.json": "root_manifest", ".npmrc": "registry_policy",
		".nvmrc": "runtime_pin", ".node-version": "runtime_pin",
	}
	lock := nodeManagers[p.Ecosystem].lock
	switch p.Ecosystem {
	case "pnpm":
		roles["pnpm-workspace.yaml"], roles[".pnpmfile.cjs"] = "workspace_config", "resolver_hook"
	case "yarn":
		// Yarn's settings name its registries and defaultProtocol (Audit 06 D-8, D-9).
		roles[".yarnrc.yml"], roles[".yarnrc"] = "registry_policy", "registry_policy"
	default:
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
	var locked, yarnSettings []byte
	for _, name := range slices.Sorted(maps.Keys(roles)) {
		file, role := path.Join(p.Dir, name), roles[name]
		in := committedInput{role: role, state: "absent"}
		if object, exists := s.objects[file]; exists {
			if object.kind != "blob" || (object.mode != "100644" && object.mode != "100755") {
				return nil, fmt.Errorf("committed Audit input %q is not a regular blob", file)
			}
			blob, err := s.blob(object.id, largeLimit)
			if err != nil {
				return nil, fmt.Errorf("%w %q: %w", errCommittedRead, file, err)
			}
			in.state, in.size, in.sha256 = "present", int64(len(blob.data)), blob.sha256
			if role == "root_manifest" || role == "member_manifest" {
				manifests[path.Dir(name)] = blob.data
			}
			if name == lock {
				locked = blob.data
			}
			if p.Ecosystem == "yarn" && name == ".yarnrc.yml" {
				yarnSettings = blob.data
			}
		} else if role == "root_manifest" || role == "member_manifest" || name == lock {
			return nil, fmt.Errorf("required committed Audit input %q is absent", file)
		}
		out[file] = in
	}
	if err := verifySelectors(p.Ecosystem, locked, manifests, yarnSettings); err != nil {
		return nil, err
	}
	return out, nil
}
