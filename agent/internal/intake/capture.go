package intake

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	audit "github.com/zazzcode/zazzles/audit/cli"
)

const (
	manifestPath  = "raw/run.json"
	findingsPath  = "findings.json"
	companionPath = "remediation.json"
	manifestLimit = 16 << 20
	findingsLimit = 64 << 20
	largeLimit    = 256 << 20
	snapshotLimit = 512 << 20
)

type evidence struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Scope  string `json:"scope"`
}

type manifest struct {
	Schema      string          `json:"schema"`
	Revision    string          `json:"target_revision"`
	Scope       string          `json:"scope"`
	Mode        string          `json:"mode"`
	Incomplete  bool            `json:"discovery_incomplete"`
	Selection   json.RawMessage `json:"selection"`
	Advisory    *evidence       `json:"advisory_evidence"`
	Remediation *evidence       `json:"remediation"`
	Context     *evidence       `json:"comparison_context"`
	Projects    []projectRun    `json:"projects"`
	Limits      []string        `json:"limits"`
	Run         struct {
		Build *recordedAuditBuild `json:"build"`
	} `json:"run"`
	Evaluator   *int `json:"candidate_evaluation_version"`
	Reevaluated *struct {
		Evaluator int `json:"candidate_evaluation_version"`
	} `json:"reevaluated_from"`
}

type findings struct {
	Schema      string            `json:"schema"`
	Revision    string            `json:"target_revision"`
	Scope       string            `json:"scope"`
	GeneratedAt time.Time         `json:"generated_at"`
	Incomplete  bool              `json:"discovery_incomplete"`
	Remediation *evidence         `json:"remediation"`
	Projects    []json.RawMessage `json:"projects"`
	Limits      []string          `json:"limits"`
	Runtimes    json.RawMessage   `json:"runtimes"`
}

type projectRun struct {
	Project            projectReport  `json:"project"`
	Outcome            string         `json:"outcome"`
	Reason             string         `json:"outcome_reason"`
	Lock               *evidence      `json:"lock_evidence"`
	Composer           *evidence      `json:"composer_manifest"`
	Inventory          *evidence      `json:"inventory"`
	Sources            []pythonSource `json:"sources"` // of the pass over the inventory
	Passes             []detector     `json:"passes"`
	PythonDeclarations *evidence      `json:"python_declarations"`
	Python             []pythonRun    `json:"python"`
}

type detector struct {
	Scope  string   `json:"scope"`
	Exit   *int     `json:"exit"`
	Reason string   `json:"reason"`
	Input  evidence `json:"input"`
}

type projectReport struct {
	Dir          string            `json:"dir"`
	Ecosystem    string            `json:"ecosystem"`
	Workspaces   []string          `json:"workspaces"`
	Status       string            `json:"status"`
	Reason       string            `json:"reason"`
	Lockfile     *evidence         `json:"lockfile"`
	Inputs       []evidence        `json:"inputs"`
	Maintenance  json.RawMessage   `json:"maintenance"`
	ReleaseAge   json.RawMessage   `json:"release_age_policy"`
	Libraries    []json.RawMessage `json:"libraries"`
	PythonInputs []pythonReport    `json:"python_inputs"`
	Markers      *pythonMarkers    `json:"python_markers"`
	ScopeRule    string            `json:"scope_rule"`
	Tool         struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	} `json:"tool"`
}

func (p projectReport) id() string { return p.Ecosystem + ":" + p.Dir }

type capture struct {
	assessedAt time.Time
	bundle     Bundle
	manifest   manifest
	findings   findings
	projects   map[string]*projectRun
	reports    map[string]*projectReport
	copies     map[string]*projectCopies
	candidates map[string]json.RawMessage

	assessments map[string]candidateAssessment
	evaluator   int
	// lifecycle holds the findings.runtimes summary rows by project ID.
	lifecycle map[string][]json.RawMessage
	// outdated and newer hold the saved candidate evaluator when only a reevaluated replay
	// verified the detector evidence, older or newer than this build's; the saved companion is
	// then not recommendation evidence.
	outdated, newer int
	// noRegistryCopy holds the projects whose one-pass detector exited 128, extracting nothing,
	// and whose saved lockfile or inventory has no registry copy; only they may pass with that exit.
	noRegistryCopy map[string]bool
}

func bundleBase(directory string) string {
	dir := directory
	if filepath.Base(filepath.Clean(dir)) == "raw" {
		if info, err := os.Lstat(filepath.Join(dir, "run.json")); err == nil && info.Mode().IsRegular() {
			dir = filepath.Dir(filepath.Clean(dir))
		}
	}
	return dir
}

func loadCapture(b Bundle) (*capture, error) {
	if b.Directory == "" || !hexSize(b.ManifestSHA256, 64) || !hexSize(b.FindingsSHA256, 64) {
		return nil, fmt.Errorf("bundle directory and manifest/findings SHA-256 pins are required")
	}
	root, err := os.OpenRoot(bundleBase(b.Directory))
	if err != nil {
		return nil, fmt.Errorf("open bundle: %w", err)
	}
	defer root.Close()
	run, err := readPinned(root, manifestPath, b.ManifestSHA256, manifestLimit)
	if err != nil {
		return nil, err
	}
	report, err := readPinned(root, findingsPath, b.FindingsSHA256, findingsLimit)
	if err != nil {
		return nil, err
	}
	s := &capture{
		bundle: b, projects: map[string]*projectRun{}, reports: map[string]*projectReport{},
		copies: map[string]*projectCopies{}, candidates: map[string]json.RawMessage{},
	}
	if err := s.decode(run, report); err != nil {
		return nil, err
	}
	s.readEmptyLocks(root)
	private, err := os.MkdirTemp("", "zazzles-audit-intake-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(private)
	snapshot := filepath.Join(private, "saved")
	if err := copyEvidence(root, snapshot, run, report); err != nil {
		return nil, err
	}
	// Raw replay updates report timestamps but retains the original observations.
	if ref := s.manifest.Context; ref != nil && ref.Path == comparisonContextPath {
		var c comparisonCapture
		raw, err := os.ReadFile(filepath.Join(snapshot, comparisonContextPath))
		if err != nil || len(raw) > comparisonContextLimit || json.Unmarshal(raw, &c) != nil {
			return nil, fmt.Errorf("invalid comparison observation")
		}
		s.assessedAt = c.Observed.AssessedAt
	}
	var companion []byte
	if ref := s.manifest.Remediation; ref != nil && ref.Path != "" {
		companion, err = readRemediation(snapshot)
		if err != nil {
			return nil, fmt.Errorf("read validated remediation companion: %w", err)
		}
	}
	if err := s.replay(snapshot, filepath.Join(private, "replayed"), companion); err != nil {
		return nil, err
	}
	if companion != nil {
		if err := s.decodeCompanion(companion); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// finished reports whether a detector that ended with this status read its whole input.
func (s *capture) finished(id string, exit *int) bool {
	return exit != nil && (*exit == 0 || *exit == 1 || *exit == 128 && s.noRegistryCopy[id])
}

// readEmptyLocks marks the projects whose one-pass detector exited 128 and whose pinned, saved
// lockfile or inventory has no registry copy, as Audit records such a project audited (Audit 06
// D-6). Evidence that cannot be read marks nothing, so the pass stays refused.
func (s *capture) readEmptyLocks(root *os.Root) {
	s.noRegistryCopy = map[string]bool{}
	for id, p := range s.projects {
		if !slices.ContainsFunc(p.Passes, func(d detector) bool { return d.Exit != nil && *d.Exit == 128 }) {
			continue
		}
		if p.Inventory != nil {
			if inventory, err := readMavenInventory(root, *p.Inventory); err == nil && inventory.empty() {
				s.noRegistryCopy[id] = true
			}
			continue
		}
		if nodeManagers[p.Project.Ecosystem].onePass == "" || p.Lock == nil {
			continue
		}
		data, err := readPinned(root, p.Lock.Path, p.Lock.SHA256, largeLimit)
		if err != nil {
			continue
		}
		if versions, err := lockVersions(p.Project.Ecosystem, data); err == nil && len(versions) == 0 {
			s.noRegistryCopy[id] = true
		}
	}
}

func (s *capture) decode(run, report []byte) error {
	if err := json.Unmarshal(run, &s.manifest); err != nil || s.manifest.Schema != "zazzles.audit.run/v1" {
		return fmt.Errorf("invalid or unsupported Audit run manifest schema")
	}
	if err := json.Unmarshal(report, &s.findings); err != nil || s.findings.Schema != "zazzles.audit/v1" {
		return fmt.Errorf("invalid or unsupported Audit findings schema")
	}
	for i := range s.manifest.Projects {
		p := &s.manifest.Projects[i]
		id := p.Project.id()
		if s.projects[id] != nil {
			return fmt.Errorf("duplicate manifest project %q", id)
		}
		s.projects[id] = p
	}
	for _, raw := range s.findings.Projects {
		var p projectReport
		if err := json.Unmarshal(raw, &p); err != nil {
			return fmt.Errorf("decode findings project: %w", err)
		}
		if s.reports[p.id()] != nil {
			return fmt.Errorf("duplicate findings project %q", p.id())
		}
		s.reports[p.id()] = &p
	}
	rows, err := lifecycleRows(s.findings.Runtimes)
	if err != nil {
		return err
	}
	s.lifecycle = rows
	return nil
}

func (s *capture) replay(snapshot, output string, companion []byte) error {
	var stderr bytes.Buffer
	if code := audit.Run([]string{"query", "validate", "--bundle", snapshot}, audit.Env{}, io.Discard, &stderr); code != 0 {
		// Validation derives findings.runtimes again; name a difference as the replay check does.
		prefix := ""
		if strings.Contains(stderr.String(), `"reason":"runtime_lifecycle_mismatch"`) {
			prefix = "lifecycle_replay_mismatch: "
		}
		return fmt.Errorf("%sAudit query validate exited %d: %s", prefix, code, diagnostic(stderr.String()))
	}
	stderr.Reset()
	env := audit.Env{Now: func() time.Time { return s.findings.GeneratedAt }}
	args := []string{"ingest", "--raw", snapshot, "--out", output}
	code := audit.Run(args, env, io.Discard, &stderr)
	data, err := os.ReadFile(filepath.Join(output, findingsPath))
	if code != 0 && code != 1 && code != 3 || err != nil {
		failure := fmt.Errorf("Audit offline replay exited %d: %s", code, diagnostic(stderr.String()))
		if err != nil && (code == 0 || code == 1 || code == 3) {
			failure = fmt.Errorf("Audit offline replay exited %d without findings: %s", code, diagnostic(stderr.String()))
		}
		var ok bool
		if output, ok = s.reevaluated(snapshot, output+"-reevaluated", env); !ok {
			return failure
		}
		if data, err = os.ReadFile(filepath.Join(output, findingsPath)); err != nil {
			return failure
		}
	}
	var replayed findings
	if err := json.Unmarshal(data, &replayed); err != nil {
		return fmt.Errorf("decode replayed findings: %w", err)
	}
	if s.findings.Revision != replayed.Revision || s.findings.Scope != replayed.Scope || s.findings.Incomplete != replayed.Incomplete ||
		!sameProjects(s.findings.Projects, replayed.Projects) {
		return fmt.Errorf("findings projects, revision or scope differ from the independently replayed Audit evidence")
	}
	if !sameJSON(s.findings.Runtimes, replayed.Runtimes) {
		return fmt.Errorf("lifecycle_replay_mismatch: findings runtimes differ from the independently replayed Audit evidence")
	}
	if s.outdated != 0 || s.newer != 0 {
		savedProjects, err := detectorProjects(companion)
		if err != nil {
			return fmt.Errorf("saved remediation detector evidence: %w", err)
		}
		data, err := readRemediation(output)
		if err != nil {
			return fmt.Errorf("read replayed remediation companion: %w", err)
		}
		replayedProjects, err := detectorProjects(data)
		if err != nil {
			return fmt.Errorf("replayed remediation detector evidence: %w", err)
		}
		if !sameProjects(savedProjects, replayedProjects) {
			return fmt.Errorf("remediation projects differ from the independently replayed Audit evidence")
		}
	}
	return nil
}

func readRemediation(dir string) ([]byte, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	name := companionPath
	legacy := path.Join("raw", name)
	if _, err := root.Lstat(filepath.FromSlash(legacy)); err == nil {
		name = legacy
	}
	return readEvidence(root, name, largeLimit)
}

func detectorProjects(data []byte) ([]json.RawMessage, error) {
	var doc struct {
		Schema   string            `json:"schema"`
		Projects []json.RawMessage `json:"projects"`
	}
	if err := json.Unmarshal(data, &doc); err != nil || doc.Schema != "zazzles.audit.remediation/v1" || doc.Projects == nil {
		return nil, fmt.Errorf("missing or invalid remediation projects")
	}
	return doc.Projects, nil
}

// reevaluated replays a bundle from another candidate evaluator once more with --reevaluate into
// intake's private folder. It succeeds only when the replay names the saved evaluator as its
// origin and a different current one. It records whether the saved evaluator is older or newer
// than this build's. The caller verifies the findings and detector-derived companion projects.
func (s *capture) reevaluated(snapshot, output string, env audit.Env) (string, bool) {
	saved := s.manifest.Evaluator
	if saved == nil {
		return "", false
	}
	args := []string{"ingest", "--raw", snapshot, "--reevaluate", "--out", output}
	if code := audit.Run(args, env, io.Discard, io.Discard); code != 0 && code != 1 && code != 3 {
		return "", false
	}
	data, err := os.ReadFile(filepath.Join(output, manifestPath))
	if err != nil || len(data) > manifestLimit {
		return "", false
	}
	var m manifest
	if json.Unmarshal(data, &m) != nil || m.Reevaluated == nil || m.Reevaluated.Evaluator != *saved || m.Evaluator == nil || *m.Evaluator == *saved {
		return "", false
	}
	if *saved < *m.Evaluator {
		s.outdated = *saved
	} else {
		s.newer = *saved
	}
	return output, true
}

// sameJSON compares two JSON values in compact form; an absent value equals only another.
func sameJSON(saved, replayed json.RawMessage) bool {
	if len(saved) == 0 || len(replayed) == 0 {
		return len(saved) == len(replayed)
	}
	var a, b bytes.Buffer
	return json.Compact(&a, saved) == nil && json.Compact(&b, replayed) == nil && bytes.Equal(a.Bytes(), b.Bytes())
}

func sameProjects(saved, replayed []json.RawMessage) bool {
	if len(saved) != len(replayed) {
		return false
	}
	for i, left := range saved {
		if !sameJSON(left, replayed[i]) {
			return false
		}
	}
	return true
}

func diagnostic(out string) string {
	out = strings.TrimSpace(out)
	if len(out) <= 2048 {
		return out
	}
	// Query validation reports each file. Keep invalid rows even when they follow many valid ones.
	var invalid []string
	for line := range strings.SplitSeq(out, "\n") {
		if strings.Contains(line, `"result":"invalid"`) {
			invalid = append(invalid, line)
		}
	}
	if len(invalid) != 0 {
		out = strings.Join(invalid, "\n")
	}
	const limit = 2048
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func copyEvidence(root *os.Root, destination string, run, report []byte) error {
	var wire any
	if err := json.Unmarshal(run, &wire); err != nil {
		return err
	}
	refs := map[string]string{}
	if err := gatherRefs(wire, refs); err != nil {
		return err
	}
	// Older bundles place the content-addressed companion under raw/.
	if sum := refs[companionPath]; sum != "" {
		raw := path.Join("raw", companionPath)
		if _, err := root.Lstat(filepath.FromSlash(raw)); err == nil {
			delete(refs, companionPath)
			refs[raw] = sum
		}
	}
	if sum := refs[findingsPath]; sum != "" && sum != digest(report) {
		return fmt.Errorf("findings SHA-256 differs from the manifest reference")
	}
	if err := writeSnapshot(destination, manifestPath, run); err != nil {
		return err
	}
	if err := writeSnapshot(destination, findingsPath, report); err != nil {
		return err
	}
	delete(refs, findingsPath)
	size := len(run) + len(report)
	for _, name := range slices.Sorted(maps.Keys(refs)) {
		limit := findingsLimit
		if path.Base(name) == companionPath || strings.HasSuffix(name, ".gz") {
			limit = largeLimit
		}
		data, err := readPinned(root, name, refs[name], limit)
		if err != nil {
			return err
		}
		size += len(data)
		if size > snapshotLimit {
			return fmt.Errorf("Audit snapshot exceeds %d bytes", snapshotLimit)
		}
		if err := writeSnapshot(destination, name, data); err != nil {
			return err
		}
	}
	return nil
}

// gatherRefs collects every bundle file reference: a {path, sha256} pair whose path names a
// bundle file. A project's lockfile and the top-level excluded_locks carry target-relative pairs
// that are not bundle files, even when the target has its own raw/ directory, so they are skipped.
func gatherRefs(value any, refs map[string]string) error {
	if top, ok := value.(map[string]any); ok {
		trimmed := make(map[string]any, len(top))
		for key, child := range top {
			if key != "excluded_locks" {
				trimmed[key] = child
			}
		}
		value = trimmed
	}
	return gatherRefsIn(value, "", refs)
}

func gatherRefsIn(value any, member string, refs map[string]string) error {
	switch v := value.(type) {
	case map[string]any:
		name, hasPath := v["path"].(string)
		sum, hasSum := v["sha256"].(string)
		if hasPath && hasSum && (strings.HasPrefix(name, "raw/") || name == companionPath || name == findingsPath || name == "dependencies.jsonl" || name == "digest.md") {
			if !relativePath(name) || name == manifestPath || !hexSize(sum, 64) {
				return fmt.Errorf("unsafe or malformed Audit evidence reference %q", name)
			}
			if previous, exists := refs[name]; exists && previous != sum {
				return fmt.Errorf("conflicting Audit evidence references for %q", name)
			}
			refs[name] = sum
		}
		for key, child := range v {
			if member == "project" && key == "lockfile" {
				continue
			}
			if err := gatherRefsIn(child, key, refs); err != nil {
				return err
			}
		}
	case []any:
		for _, child := range v {
			if err := gatherRefsIn(child, member, refs); err != nil {
				return err
			}
		}
	}
	return nil
}

func readPinned(root *os.Root, name, expected string, limit int) ([]byte, error) {
	data, err := readEvidence(root, name, limit)
	if err != nil {
		return nil, err
	}
	if digest(data) != expected {
		return nil, fmt.Errorf("%s: SHA-256 pin mismatch", name)
	}
	return data, nil
}

func readEvidence(root *os.Root, name string, limit int) ([]byte, error) {
	for dir := path.Dir(name); dir != "."; dir = path.Dir(dir) {
		info, err := root.Lstat(filepath.FromSlash(dir))
		if err != nil || !info.IsDir() {
			return nil, fmt.Errorf("%s: parent is missing or is not a regular directory", name)
		}
	}
	name = filepath.FromSlash(name)
	info, err := root.Lstat(name)
	if err != nil {
		return nil, fmt.Errorf("%s: evidence file cannot be opened: %w", name, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: evidence is not a regular file", name)
	}
	if info.Size() > int64(limit) {
		return nil, fmt.Errorf("%s: evidence is %d bytes, over the %d-byte limit", name, info.Size(), limit)
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return nil, fmt.Errorf("%s: evidence changed while opening", name)
	}
	data, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if err != nil || len(data) > limit {
		return nil, fmt.Errorf("%s: unreadable or over its byte limit", name)
	}
	return data, nil
}

func writeSnapshot(destination, name string, data []byte) error {
	file := filepath.Join(destination, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		return err
	}
	return os.WriteFile(file, data, 0600)
}
