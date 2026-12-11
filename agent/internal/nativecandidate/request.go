package nativecandidate

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Request handles are slash-separated paths relative to the request directory.
// Tools and repository addresses are selected by the operator, never by a
// project-provided command or locator.
type Request struct {
	Schema          string   `json:"schema"`
	InputRoot       string   `json:"input_root"`
	Baseline        string   `json:"baseline_bundle"`
	Objective       string   `json:"objective"`
	ObjectiveSHA256 string   `json:"objective_sha256"`
	BeforeID        string   `json:"before_id"`
	Parent          string   `json:"parent"`
	Lineage         string   `json:"lineage"`
	Project         string   `json:"project"`
	Members         []string `json:"members"`
	Ecosystem       string   `json:"ecosystem"`
	Inputs          []Input  `json:"inputs"`
	AllowedPaths    []string `json:"allowed_paths"`
	Targets         []Target `json:"targets"`
	Recipes         []string `json:"recipes"`
	Tool            Pin      `json:"tool"`
	Runtime         string   `json:"runtime"`
	Platform        string   `json:"platform"`
	Groups          []string `json:"groups"`
	AssessmentTime  string   `json:"assessment_time"`
	PolicyID        string   `json:"policy_id"`
	Profile         string   `json:"isolation_profile"`
	Image           string   `json:"image"`
	Collateral      []string `json:"allowed_collateral"`
	Budget          Budget   `json:"budget"`
}
type Input struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	SHA256 string `json:"sha256"`
}
type Target struct {
	Row  string `json:"row"`
	Name string `json:"name"`
	Band string `json:"band"`
}
type Pin struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	SHA256  string `json:"sha256"`
}
type Budget struct {
	Attempts       int `json:"attempts"`
	CommandSeconds int `json:"command_seconds"`
	TotalSeconds   int `json:"total_seconds"`
	CPUs           int `json:"cpus"`
	MemoryMiB      int `json:"memory_mib"`
	Processes      int `json:"processes"`
	ScratchMiB     int `json:"scratch_mib"`
	LogBytes       int `json:"log_bytes"`
}

func DefaultBudget() Budget { return Budget{3, 120, 600, 2, 1024, 128, 512, 1 << 20} }

const documentLimit = 1 << 20

var (
	label        = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._@+/-]{0,160}$`)
	npmName      = regexp.MustCompile(`^(@[a-z0-9][a-z0-9._-]*/)?[a-z0-9][a-z0-9._-]*$`)
	pythonName   = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9._-]*[A-Za-z0-9])?$`)
	composerName = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*/[a-z0-9][a-z0-9._-]*$`)
	parentID     = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)
	version      = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
)

func validPath(s string) bool {
	return len(s) <= 4096 && fs.ValidPath(s) && !strings.ContainsAny(s, "\\:\x00\r\n") && !slices.Contains(strings.Split(s, "/"), ".git")
}

func decodeDocument(r io.Reader, v any) error {
	data, err := io.ReadAll(io.LimitReader(r, documentLimit+1))
	if err != nil || len(data) > documentLimit || !utf8.Valid(data) {
		return errors.New("unreadable or oversized document")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := uniqueKeys(dec, 0); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return errors.New("trailing JSON")
	}
	dec = json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return errors.New("document fields do not match schema")
	}
	// Go accepts null for scalar fields and supplies zero for a missing field.
	// Compare JSON values after decoding so mandatory zeros, empty lists and
	// nested inventories must be present. Object key order has no significance.
	encoded, err := json.Marshal(v)
	if err != nil {
		return err
	}
	var supplied, decoded any
	if json.Unmarshal(data, &supplied) != nil || json.Unmarshal(encoded, &decoded) != nil || !reflect.DeepEqual(supplied, decoded) {
		return errors.New("omitted or noncanonical document field")
	}
	return nil
}

func uniqueKeys(dec *json.Decoder, depth int) error {
	if depth > 32 {
		return errors.New("document nesting limit")
	}
	t, err := dec.Token()
	if err != nil {
		return errors.New("invalid JSON")
	}
	d, ok := t.(json.Delim)
	if !ok {
		return nil
	}
	seen := make(map[string]bool)
	for dec.More() {
		if d == '{' {
			k, err := dec.Token()
			name, ok := k.(string)
			if err != nil || !ok || name != strings.ToLower(name) || seen[name] {
				return errors.New("duplicate or invalid JSON key")
			}
			seen[name] = true
		}
		if err := uniqueKeys(dec, depth+1); err != nil {
			return err
		}
	}
	_, err = dec.Token()
	return err
}

func DecodeRequest(r io.Reader) (Request, error) {
	var req Request
	if err := decodeDocument(r, &req); err != nil {
		return req, err
	}
	return req, req.validate()
}

func (r Request) validate() error {
	if r.Schema != "zazzles.native.request/v1" || !hasDigest(r.ObjectiveSHA256, "") || !hasDigest(r.BeforeID, "s-") ||
		!parentID.MatchString(r.Parent) || !hasDigest(r.PolicyID, "") || !hasDigest(r.Image, "sha256:") ||
		!hasDigest(r.Tool.SHA256, "") || !version.MatchString(r.Tool.Version) || r.Profile != "oci-offline/v1" {
		return errors.New("invalid request identity or isolation profile")
	}
	for _, p := range []string{r.InputRoot, r.Baseline, r.Objective} {
		if !validPath(p) || p == "." {
			return errors.New("invalid request handle")
		}
	}
	if !validPath(r.Project) || !label.MatchString(r.Lineage) || !label.MatchString(strings.ReplaceAll(r.Runtime, " ", "-")) || !label.MatchString(r.Platform) ||
		len(r.Members) == 0 || len(r.Groups) == 0 {
		return errors.New("missing scope or environment")
	}
	for _, m := range r.Members {
		if !validPath(m) {
			return errors.New("invalid member")
		}
	}
	for _, g := range r.Groups {
		if scope, source, qualified := strings.Cut(g, ":"); qualified && r.Ecosystem == "python" {
			if !label.MatchString(scope) || !validPath(source) || source == "." {
				return errors.New("invalid Python detector scope")
			}
			continue
		}
		if !label.MatchString(g) {
			return errors.New("invalid group")
		}
	}
	if _, err := time.Parse(time.RFC3339, r.AssessmentTime); err != nil {
		return errors.New("invalid assessment time")
	}
	if err := r.validateInputs(); err != nil {
		return err
	}
	if err := r.validateRecipes(); err != nil {
		return err
	}
	b := r.Budget
	if b.Attempts < 1 || b.Attempts > 3 || b.CommandSeconds < 1 || b.CommandSeconds > 120 || b.TotalSeconds < 1 || b.TotalSeconds > 600 ||
		b.CPUs < 1 || b.CPUs > 2 || b.MemoryMiB < 1 || b.MemoryMiB > 1024 || b.Processes < 1 || b.Processes > 128 ||
		b.ScratchMiB < 1 || b.ScratchMiB > 512 || b.LogBytes < 1 || b.LogBytes > 1<<20 {
		return errors.New("invalid attempt budget")
	}
	return nil
}

func (r Request) validateInputs() error {
	known := make(map[string]string, len(r.Inputs))
	if len(r.Inputs) == 0 || len(r.Inputs) > 2048 || len(r.AllowedPaths) == 0 {
		return errors.New("invalid input inventory size")
	}
	for _, in := range r.Inputs {
		if !validPath(in.Path) || in.Path == "." || known[in.Path] != "" || !hasDigest(in.SHA256, "") ||
			!inputKind(r.Ecosystem, path.Base(in.Path), in.Kind) {
			return errors.New("invalid input inventory")
		}
		known[in.Path] = in.Kind
	}
	for _, name := range r.AllowedPaths {
		if known[name] != "lock" && known[name] != "pins" {
			return errors.New("allowed writes require a lock or pins preimage")
		}
		if !writableInput(r.Ecosystem, path.Base(name)) {
			return errors.New("path is outside the writable recipe inputs")
		}
	}
	for _, name := range r.Collateral {
		if !label.MatchString(name) {
			return errors.New("invalid collateral selector")
		}
	}
	return nil
}

func inputKind(eco, base, kind string) bool {
	switch kind {
	case "lock":
		return writableInput(eco, base) && !strings.HasSuffix(base, ".txt")
	case "pins":
		return eco == "python" && strings.HasSuffix(base, ".txt") && !strings.HasPrefix(base, ".")
	case "producer":
		return eco == "python" && strings.HasSuffix(base, ".in") && !strings.HasPrefix(base, ".")
	case "manifest":
		switch eco {
		case "npm", "pnpm":
			return base == "package.json"
		case "python":
			return base == "pyproject.toml"
		case "php":
			return base == "composer.json"
		}
	case "runtime":
		switch eco {
		case "npm", "pnpm":
			return base == ".nvmrc" || base == ".node-version"
		case "python":
			return base == ".python-version"
		}
	case "policy":
		return ((eco == "npm" || eco == "pnpm") && base == ".npmrc") || (eco == "pnpm" && base == "pnpm-workspace.yaml") || (eco == "php" && base == "symfony.lock")
	}
	return false
}

func writableInput(eco, base string) bool {
	switch eco {
	case "npm":
		return base == "package-lock.json" || base == "npm-shrinkwrap.json"
	case "pnpm":
		return base == "pnpm-lock.yaml"
	case "php":
		return base == "composer.lock"
	case "python":
		return base == "uv.lock" || base == "poetry.lock" || strings.HasSuffix(base, ".txt")
	default:
		return false
	}
}

var recipes = map[string]struct{ ecosystem, tool string }{
	"npm.bulk": {"npm", "npm"}, "npm.target": {"npm", "npm"}, "pnpm.bulk": {"pnpm", "pnpm"}, "pnpm.target": {"pnpm", "pnpm"},
	"python.pins": {"python", "pip-audit"}, "python.compiled": {"python", "pip-compile"}, "python.uv": {"python", "uv"},
	"python.poetry": {"python", "poetry"}, "composer.target": {"php", "composer"},
}

func (r Request) validateRecipes() error {
	if len(r.Recipes) == 0 || len(r.Recipes) > 3 || len(r.Targets) == 0 || len(r.Targets) > 1000 {
		return errors.New("invalid recipe or target count")
	}
	for i, id := range r.Recipes {
		spec, ok := recipes[id]
		if !ok || spec.ecosystem != r.Ecosystem || spec.tool != r.Tool.Name || slices.Contains(r.Recipes[:i], id) {
			return errors.New("unsupported recipe request")
		}
	}
	pattern := npmName
	switch r.Ecosystem {
	case "python":
		pattern = pythonName
	case "php":
		pattern = composerName
	}
	seenRows := make(map[string]bool, len(r.Targets))
	for _, t := range r.Targets {
		if seenRows[t.Row] || !hasDigest(t.Row, "r-") || len(t.Name) > 214 || !pattern.MatchString(t.Name) ||
			!slices.Contains([]string{"critical", "high", "moderate", "low", "info", "unknown"}, t.Band) {
			return errors.New("invalid target")
		}
		seenRows[t.Row] = true
	}
	return nil
}
