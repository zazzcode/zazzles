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
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/python"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

const (
	// contextPath is the saved capture of audit run --comparison-context.
	contextPath = "raw/comparison-context.json"
	// contextLimit bounds the saved capture; declarationLimit the operator's declaration.
	contextLimit     = schema.ContextLimit
	declarationLimit = 1 << 20
	// captureFileLimit bounds one input file hashed at capture.
	captureFileLimit = 256 << 20
)

// readDeclaration reads a strict comparison-context declaration: it must validate against
// the published schema and decode without unknown fields or repeated keys. A declared feed
// fixture file is hashed here; its digest must equal the declared one, and the returned
// declaration no longer names the file.
func readDeclaration(name string) (*compare.Context, string, error) {
	c, err := decodeDeclaration(name)
	if err != nil || c.EvidenceOrigin.FeedFixtureFile == "" {
		return c, "", err
	}
	file := c.EvidenceOrigin.FeedFixtureFile
	if !filepath.IsAbs(file) {
		file = filepath.Join(filepath.Dir(name), file)
	}
	observed, err := hashFixture(file)
	if err != nil {
		return nil, "", err
	}
	if observed != c.EvidenceOrigin.FeedFixtureSHA {
		return nil, "", errors.New("--comparison-context feed fixture file does not match feed_fixture_sha256")
	}
	c.EvidenceOrigin.FeedFixtureFile = ""
	return c, observed, nil
}

// hashFixture digests a regular, non-symlinked fixture file within the capture file limit.
func hashFixture(name string) (string, error) {
	info, err := os.Lstat(name)
	if err != nil || !info.Mode().IsRegular() {
		return "", errors.New("--comparison-context feed fixture file is not a regular file")
	}
	if info.Size() > captureFileLimit {
		return "", fmt.Errorf("--comparison-context feed fixture file exceeds its %d-byte limit", captureFileLimit)
	}
	f, err := os.Open(name)
	if err != nil {
		return "", errors.New("--comparison-context feed fixture file cannot be opened")
	}
	defer f.Close()
	h := sha256.New()
	if n, err := io.Copy(h, io.LimitReader(f, captureFileLimit+1)); err != nil || n > captureFileLimit {
		return "", errors.New("--comparison-context feed fixture file cannot be read")
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func decodeDeclaration(name string) (*compare.Context, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, errors.New("--comparison-context cannot be opened")
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("--comparison-context is not a regular file")
	}
	data, err := io.ReadAll(io.LimitReader(f, declarationLimit+1))
	if err != nil || len(data) > declarationLimit {
		return nil, fmt.Errorf("--comparison-context exceeds its %d-byte limit", declarationLimit)
	}
	var probe struct {
		Kind string `json:"kind"`
	}
	if json.Unmarshal(data, &probe) != nil || probe.Kind != "declaration" {
		return nil, errors.New("--comparison-context must be a zazzles.audit.comparison-context/v1 declaration")
	}
	if err := schema.Validate(schema.ComparisonContext, data, schema.Current); err != nil {
		return nil, fmt.Errorf("--comparison-context is invalid: %v", err)
	}
	var c compare.Context
	if err := strictDecode(data, &c); err != nil {
		return nil, fmt.Errorf("--comparison-context is invalid: %v", err)
	}
	if c.Lineage == "" || c.BaselineRevision == "" || len(c.ProjectRoots) == 0 || c.Resolver.Executable == "" {
		return nil, errors.New("--comparison-context needs lineage, baseline_revision, project_roots and resolver.executable")
	}
	for _, root := range c.ProjectRoots {
		if root != "." && (path.IsAbs(root) || path.Clean(root) != root || strings.HasPrefix(root, "..")) {
			return nil, fmt.Errorf("--comparison-context project root %q is not a safe relative path", root)
		}
	}
	return &c, nil
}

func strictDecode(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if dec.More() {
		return errors.New("trailing data")
	}
	return nil
}

// readCapture decodes a saved capture after checking it against the published schema.
func readCapture(data []byte) (*compare.Capture, error) {
	if err := schema.Validate(schema.ComparisonContext, data, schema.Current); err != nil {
		return nil, err
	}
	var c compare.Capture
	if err := strictDecode(data, &c); err != nil {
		return nil, err
	}
	if c.Kind != "capture" {
		return nil, errors.New("the saved comparison context is not a capture")
	}
	return &c, nil
}

// captureRole is one input file a project's resolution can depend on.
type captureRole struct{ rel, role string }

// captureRoles lists the regular inputs of a project: root and member manifests, the
// authoritative lock or pins, workspace configuration, source and registry policy, and
// runtime pins. Only digests are kept; a credential file is never read into the bundle.
func captureRoles(p projectRun) []captureRole {
	dir := p.Project.Dir
	at := func(name string) string { return path.Join(dir, name) }
	var roles []captureRole
	switch p.Project.Ecosystem {
	case "npm", "pnpm":
		roles = append(roles, captureRole{at("package.json"), "root_manifest"}, captureRole{at(".npmrc"), "registry_policy"},
			captureRole{at(".nvmrc"), "runtime_pin"}, captureRole{at(".node-version"), "runtime_pin"})
		if p.Project.Ecosystem == "npm" {
			roles = append(roles, captureRole{at("package-lock.json"), "lock"}, captureRole{at("npm-shrinkwrap.json"), "lock"})
		} else {
			roles = append(roles, captureRole{at("pnpm-lock.yaml"), "lock"}, captureRole{at("pnpm-workspace.yaml"), "workspace_config"},
				captureRole{at(".pnpmfile.cjs"), "resolver_hook"})
		}
		for _, member := range p.Project.Workspaces {
			if member != "." {
				roles = append(roles, captureRole{path.Join(dir, member, "package.json"), "member_manifest"})
			}
		}
	case "php":
		roles = append(roles, captureRole{at("composer.json"), "root_manifest"}, captureRole{at("composer.lock"), "lock"})
	case "python":
		roles = append(roles, captureRole{at("pyproject.toml"), "root_manifest"}, captureRole{at(".python-version"), "runtime_pin"},
			captureRole{at("uv.lock"), "lock"}, captureRole{at("poetry.lock"), "lock"}, captureRole{at("Pipfile.lock"), "lock"})
		for _, entry := range p.Python {
			roles = append(roles, captureRole{entry.Source, "pins"})
		}
	}
	slices.SortFunc(roles, func(a, b captureRole) int { return strings.Compare(a.rel+"|"+a.role, b.rel+"|"+b.role) })
	return slices.CompactFunc(roles, func(a, b captureRole) bool { return a == b })
}

// hashInputs records path, role, state, size and SHA-256 of every input, read through the
// target root so that no path or link leads outside it.
func hashInputs(target string, projects []projectRun) map[string][]compare.ObservedInput {
	out := map[string][]compare.ObservedInput{}
	root, err := os.OpenRoot(target)
	if err != nil {
		return out
	}
	defer root.Close()
	for _, p := range projects {
		key := compare.ProjectKey(p.Project.Dir, p.Project.Ecosystem)
		inputs := []compare.ObservedInput{}
		for _, r := range captureRoles(p) {
			in := compare.ObservedInput{Path: r.rel, Role: r.role, State: "absent"}
			info, err := root.Lstat(filepath.FromSlash(r.rel))
			switch {
			case err != nil:
			case !info.Mode().IsRegular() || info.Size() > captureFileLimit:
				in.State = "unsupported"
			default:
				if f, err := root.Open(filepath.FromSlash(r.rel)); err == nil {
					h := sha256.New()
					n, copyErr := io.Copy(h, io.LimitReader(f, captureFileLimit))
					f.Close()
					if copyErr == nil {
						in.State, in.Size, in.SHA256 = "present", n, hex.EncodeToString(h.Sum(nil))
					} else {
						in.State = "unsupported"
					}
				} else {
					in.State = "unsupported"
				}
			}
			inputs = append(inputs, in)
		}
		out[key] = inputs
	}
	return out
}

// recordCapture saves the sanitized capture and binds it in run.json.
func (b *bundle) recordCapture(declared *compare.Context, fixture string, pre, post map[string][]compare.ObservedInput, f model.Findings) error {
	m := &b.Manifest
	observed := compare.Observed{AuditVersion: m.AuditVersion, Evaluator: recommendationEvaluator, AssessedAt: m.GeneratedAt,
		Scope: m.Scope, FailOn: m.FailOn, EcosystemFilter: append([]string{}, m.EcosystemFilter...), Discovery: "complete",
		InputsStable: true, Projects: []compare.ObservedProject{}, SourceLimitations: append([]string{}, f.Limits...),
		FeedFixtureSHA256: fixture}
	if m.DiscoveryIncomplete {
		observed.Discovery = "partial"
	}
	if f.Run != nil {
		observed.MinReleaseAge = f.Run.EffectiveAdvisoryOptions().MinReleaseAge
	}
	for _, pr := range m.Projects {
		key := compare.ProjectKey(pr.Project.Dir, pr.Project.Ecosystem)
		before, after := pre[key], post[key]
		if !slices.Equal(before, after) {
			observed.InputsStable = false
		}
		op := compare.ObservedProject{Dir: pr.Project.Dir, Ecosystem: pr.Project.Ecosystem, Tool: pr.Project.Tool.Name,
			ToolVersion: pr.Project.Tool.Version, Passes: []compare.ObservedPass{}, Inputs: before}
		if op.Inputs == nil {
			op.Inputs = []compare.ObservedInput{}
		}
		for _, pass := range pr.Passes {
			op.Passes = append(op.Passes, compare.ObservedPass{Scope: pass.Scope, Exit: pass.Exit, Reason: pass.Reason, ResponseSHA256: pass.Input.SHA256})
		}
		for _, entry := range pr.Python {
			if entry.Pass != nil {
				op.Passes = append(op.Passes, compare.ObservedPass{Scope: entry.Scope + ":" + entry.Source, Exit: entry.Pass.Exit,
					Reason: entry.Pass.Reason, ResponseSHA256: entry.Pass.Input.SHA256})
			}
			if entry.Snapshot != nil {
				graph := python.CopyGraph(entry.Source, b.Raw[entry.Snapshot.Path], nil, nil, false, pr.Project.Markers, entry.Scope)
				for _, location := range sortedNodes(graph.Nodes) {
					node := graph.Nodes[location]
					op.Pins = append(op.Pins, compare.ObservedPin{Name: node.Name, Version: node.Version, Scope: node.Scope})
				}
			}
		}
		observed.Projects = append(observed.Projects, op)
	}
	capture := compare.Capture{Schema: compare.ContextSchema, Kind: "capture", Declared: *declared, Observed: observed}
	data, err := compare.Canonical(capture)
	if err != nil {
		return err
	}
	if err := schema.Validate(schema.ComparisonContext, data, schema.Current); err != nil {
		return fmt.Errorf("comparison capture: %v", err)
	}
	b.Raw[contextPath] = data
	m.ComparisonContext = &model.File{Path: contextPath, SHA256: digest(data)}
	return nil
}

func sortedNodes[V any](nodes map[string]V) []string {
	names := make([]string, 0, len(nodes))
	for name := range nodes {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}
