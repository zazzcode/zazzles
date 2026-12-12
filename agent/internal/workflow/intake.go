package workflow

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/zazzcode/zazzles/agent/internal/nativecandidate"
)

type AuditIntakeRequest struct {
	Tree     string         `json:"tree"`
	Revision string         `json:"revision"`
	Projects []AuditProject `json:"projects"`
	Bundles  []AuditBundle  `json:"bundles"`
}

type AuditProject struct {
	ID         string   `json:"id"`
	Dir        string   `json:"dir"`
	Ecosystem  string   `json:"ecosystem"`
	Members    []string `json:"members"`
	LockSHA256 string   `json:"expected_lock_sha256"`
}

type AuditBundle struct {
	Scope     string `json:"scope"`
	Directory string `json:"directory"`
	Manifest  string `json:"manifest_sha256"`
	Findings  string `json:"findings_sha256"`
}

type auditFile struct {
	Path   string `json:"path"`
	Digest string `json:"sha256"`
	Scope  string `json:"scope"`
}

type auditProject struct {
	Maintenance *auditMaintenance `json:"maintenance"`
	Libraries   []auditLibrary    `json:"libraries"`
	Dir         string            `json:"dir"`
	Ecosystem   string            `json:"ecosystem"`
	Members     []string          `json:"workspaces"`
	Status      string            `json:"status"`
	Reason      string            `json:"reason"`
	Tool        struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	} `json:"tool"`
	Lock auditFile `json:"lockfile"`
}

type auditPass struct {
	Scope  string    `json:"scope"`
	Exit   *int      `json:"exit"`
	Reason string    `json:"reason"`
	Input  auditFile `json:"input"`
}

type auditProjectRun struct {
	Project auditProject `json:"project"`
	Status  string       `json:"outcome"`
	Lock    auditFile    `json:"lock_evidence"`
	Passes  []auditPass  `json:"passes"`
}

// DigestRevision makes the workflow tree identity a domain-separated Git
// revision rather than an unrelated user-supplied string.
func DigestRevision(revision string) string {
	return hash([]byte("zazzles.git.commit/v1\n" + revision))
}

func InspectIntake(ctx context.Context, tool AuditTool, request AuditIntakeRequest) (Inventory, error) {
	revision, err := hex.DecodeString(request.Revision)
	if err != nil || len(revision) != 20 && len(revision) != 32 || request.Tree != DigestRevision(request.Revision) ||
		len(request.Projects) == 0 || !filepath.IsAbs(tool.Path) {
		return Inventory{}, errors.New("intake requires an exact revision, tree, project inventory and trusted Audit")
	}
	ids, projects := map[string]bool{}, map[string]bool{}
	for _, project := range request.Projects {
		k := scopeKey(project.Dir, project.Ecosystem)
		if !label(project.ID) || !safePath(project.Dir) || !label(project.Ecosystem) ||
			ids[project.ID] || projects[k] || !isDigest(project.LockSHA256) || len(project.Members) == 0 || !unique(project.Members) {
			return Inventory{}, errors.New("invalid or duplicate expected Audit project")
		}
		for _, member := range project.Members {
			if !safePath(member) {
				return Inventory{}, errors.New("unsafe Audit project member")
			}
		}
		ids[project.ID], projects[k] = true, true
	}
	bundles := map[string]AuditBundle{}
	var evidenceRoots []string
	for _, bundle := range request.Bundles {
		if bundle.Scope != "all" && bundle.Scope != "production" || bundles[bundle.Scope].Scope != "" ||
			!filepath.IsAbs(bundle.Directory) || !isDigest(bundle.Manifest) || !isDigest(bundle.Findings) {
			return Inventory{}, errors.New("unknown or duplicate Audit scope or invalid bundle pin")
		}
		bundles[bundle.Scope] = bundle
		evidenceRoots = append(evidenceRoots, bundle.Directory)
	}
	client, err := (nativecandidate.AuditClient{Binary: tool.Path}).VerifyBinary(tool.Digest, evidenceRoots...)
	if err != nil {
		return Inventory{}, err
	}
	result := Inventory{Tree: request.Tree}
	captures := map[AuditBundle]map[string]Scope{}
	for _, scope := range []string{"all", "production"} {
		bundle := bundles[scope]
		bundle.Scope = ""
		evidence, read := captures[bundle]
		if !read && bundle.Directory != "" {
			evidence = readBundleScopes(ctx, client, request, bundle)
			captures[bundle] = evidence
		}
		for _, p := range request.Projects {
			entry, ok := evidence[scopeKey(p.ID, scope)]
			if !ok {
				entry = missingScope(p.ID, scope, bundle.Manifest)
			}
			result.Scopes = append(result.Scopes, entry)
		}
	}
	if err := ctx.Err(); err != nil {
		return Inventory{}, err
	}
	if _, err := client.VerifyBinary(tool.Digest, evidenceRoots...); err != nil {
		return Inventory{}, errors.New("Audit executable changed during intake")
	}
	return result, nil
}

func missingScope(project, scope, manifest string) Scope {
	entry := Scope{Project: project, Scope: scope, Status: "missing", Reason: "expected Audit bundle or project absent"}
	if manifest != "" {
		entry.Status, entry.Reason = "failed", "Audit bundle, revision, scope, or project could not be qualified"
	}
	data, _ := json.Marshal(entry)
	entry.Evidence = hash(append(data, manifest...))
	return entry
}

func readBundleScopes(ctx context.Context, client nativecandidate.AuditClient, req AuditIntakeRequest, bundle AuditBundle) map[string]Scope {
	root, err := os.OpenRoot(bundle.Directory)
	if err != nil {
		return nil
	}
	defer root.Close()
	raw := auditBytes(root, auditFile{Path: "raw/run.json", Digest: bundle.Manifest})
	var manifest struct {
		Schema   string            `json:"schema"`
		Revision string            `json:"target_revision"`
		Scope    string            `json:"scope"`
		Findings auditFile         `json:"advisory_evidence"`
		Projects []auditProjectRun `json:"projects"`
	}
	if parseExternal(raw, &manifest) != nil || manifest.Schema != "zazzles.audit.run/v1" ||
		manifest.Revision != req.Revision || manifest.Scope != "all" && manifest.Scope != "prod" ||
		manifest.Findings.Path != "" && (manifest.Findings.Path != "findings.json" || manifest.Findings.Digest != bundle.Findings) {
		return nil
	}
	validation, err := client.ValidateBundle(ctx, bundle.Directory)
	if err != nil || !validatedReport(validation) {
		return nil
	}
	original, ok := decodeFindings(auditBytes(root, auditFile{Path: "findings.json", Digest: bundle.Findings}), manifest.Scope, req.Revision)
	if !ok {
		return nil
	}
	replayed, ok := replayFindings(ctx, client, bundle.Directory, manifest.Scope, req.Revision)
	if !ok {
		return nil
	}
	for _, p := range original {
		key := scopeKey(p.Dir, p.Ecosystem)
		if _, found := replayed[key]; !found {
			return nil
		}
	}
	expected := map[string]AuditProject{}
	for _, p := range req.Projects {
		expected[scopeKey(p.Dir, p.Ecosystem)] = p
	}
	runs := map[string]auditProjectRun{}
	for _, run := range manifest.Projects {
		key := scopeKey(run.Project.Dir, run.Project.Ecosystem)
		if expected[key].ID == "" || runs[key].Project.Ecosystem != "" {
			return nil
		}
		runs[key] = run
	}
	result := map[string]Scope{}
	matched := map[string]bool{}
	for _, p := range original {
		key := scopeKey(p.Dir, p.Ecosystem)
		project := expected[key]
		if project.ID == "" || matched[project.ID] {
			return nil
		}
		matched[project.ID] = true
		for _, scope := range []string{"all", "production"} {
			if !observesScope(manifest.Scope, scope) {
				continue
			}
			bundle.Scope = scope
			receipt := auditScope(root, project, p, runs[key], bundle, manifest.Scope)
			replay := replayed[key]
			if receipt.Status == "audited" && (replay.Status != "audited" || replay.Lock.Digest != receipt.Lock ||
				replay.Tool != p.Tool || !sameMembers(replay.Members, p.Members)) {
				receipt.Status, receipt.Reason, receipt.Strategies, receipt.Associations = "failed", "native replay did not confirm this project's coverage", nil, nil
			}
			result[scopeKey(project.ID, scope)] = receipt
		}
	}
	if auditBytes(root, auditFile{Path: "raw/run.json", Digest: bundle.Manifest}) == nil {
		return nil
	}
	return result
}

func decodeFindings(data []byte, scope, revision string) ([]auditProject, bool) {
	var findings struct {
		Schema     string         `json:"schema"`
		Scope      string         `json:"scope"`
		Revision   string         `json:"target_revision"`
		Incomplete bool           `json:"discovery_incomplete"`
		Projects   []auditProject `json:"projects"`
	}
	if parseExternal(data, &findings) != nil || findings.Schema != "zazzles.audit/v1" ||
		findings.Scope != scope || findings.Revision != revision || findings.Incomplete {
		return nil, false
	}
	return findings.Projects, true
}

func replayFindings(ctx context.Context, audit nativecandidate.AuditClient, source, scope, revision string) (map[string]auditProject, bool) {
	scratch, err := os.MkdirTemp("", "zazzles-workflow-replay-")
	if err != nil {
		return nil, false
	}
	defer os.RemoveAll(scratch)
	out := filepath.Join(scratch, "replayed")
	if err := audit.ReplayBundle(ctx, source, out); err != nil {
		return nil, false
	}
	file, err := os.Open(filepath.Join(out, "findings.json"))
	if err != nil {
		return nil, false
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, auditDocumentLimit+1))
	if err != nil || len(data) > auditDocumentLimit {
		return nil, false
	}
	projects, ok := decodeFindings(data, scope, revision)
	if !ok {
		return nil, false
	}
	result := map[string]auditProject{}
	for _, p := range projects {
		k := scopeKey(p.Dir, p.Ecosystem)
		if _, duplicate := result[k]; duplicate {
			return nil, false
		}
		result[k] = p
	}
	return result, true
}

func validatedReport(data []byte) bool {
	checked := map[string]bool{}
	for len(data) > 0 {
		line, rest, ok := bytes.Cut(data, []byte{'\n'})
		data = rest
		var row struct {
			File   string `json:"file"`
			Mode   string `json:"mode"`
			Result string `json:"result"`
		}
		if !ok || parseExternal(line, &row) != nil {
			return false
		}
		if row.File != "raw/run.json" && row.File != "findings.json" {
			continue
		}
		if checked[row.File] || row.Mode != "current" || row.Result != "valid" {
			return false
		}
		checked[row.File] = true
	}
	return checked["raw/run.json"] && checked["findings.json"]
}

func observesScope(bundleScope, scope string) bool {
	return bundleScope == auditScopeName(scope) || bundleScope == "all" && scope == "production"
}

func auditScopeName(scope string) string {
	if scope == "production" {
		return "prod"
	}
	return scope
}

func auditScope(root *os.Root, want AuditProject, project auditProject, run auditProjectRun, bundle AuditBundle, reportScope string) Scope {
	entry := missingScope(want.ID, bundle.Scope, bundle.Manifest)
	if project.Status != "audited" {
		switch project.Status {
		case "failed", "unsupported", "excluded":
			entry.Status = project.Status
		}
		entry.Reason = "detector did not complete this project"
		return entry
	}
	if !slices.Contains([]string{"npm", "pnpm", "composer"}, project.Ecosystem) {
		entry.Status, entry.Reason = "unsupported", "native pass shape not qualified for this ecosystem"
		return entry
	}
	if run.Status != "audited" || project.Tool.Name != project.Ecosystem || project.Tool != run.Project.Tool ||
		!label(project.Tool.Version) || !sameMembers(project.Members, want.Members) ||
		!sameMembers(run.Project.Members, want.Members) || project.Lock.Digest != run.Lock.Digest || want.LockSHA256 != run.Lock.Digest ||
		run.Lock.Scope != "lockfile" || auditBytes(root, run.Lock) == nil {
		entry.Reason = "project scope, runtime, member or lock evidence is incomplete"
		return entry
	}
	expected := auditScopeName(bundle.Scope)
	var selected *auditPass
	for _, pass := range run.Passes {
		if pass.Scope != expected {
			continue
		}
		if selected != nil {
			entry.Reason = "duplicate native scope receipt"
			return entry
		}
		selected = &pass
	}
	if selected == nil || selected.Exit == nil || *selected.Exit < 0 || *selected.Exit > 1 ||
		selected.Reason != "" || selected.Input.Scope != expected || auditBytes(root, selected.Input) == nil {
		entry.Reason = "native scope receipt is absent, failed or invalid"
		return entry
	}
	entry.Status, entry.Reason, entry.Lock = "audited", "", run.Lock.Digest
	data, _ := json.Marshal([]string{bundle.Manifest, bundle.Findings, want.ID, bundle.Scope, project.Tool.Version, selected.Input.Digest, entry.Lock})
	entry.Evidence = hash(data)
	keys, ok := scopeAssociations(project, bundle.Scope, reportScope)
	if !ok {
		entry.Status, entry.Reason = "failed", "Audit finding identity or production scope is incomplete"
		return entry
	}
	entry.Associations = keys
	if bundle.Scope == "all" {
		entry.Strategies = strategySignals(entry, project)
	}
	return entry
}

func sameMembers(a, b []string) bool {
	if len(a) != len(b) || !unique(a) {
		return false
	}
	for _, member := range a {
		if !slices.Contains(b, member) {
			return false
		}
	}
	return true
}

const auditDocumentLimit = 64 << 20

func auditBytes(root *os.Root, ref auditFile) []byte {
	if !safePath(ref.Path) || !isDigest(ref.Digest) {
		return nil
	}
	info, err := root.Lstat(ref.Path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > auditDocumentLimit {
		return nil
	}
	file, err := root.Open(ref.Path)
	if err != nil {
		return nil
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, auditDocumentLimit+1))
	if err != nil || len(data) > auditDocumentLimit || hash(data) != ref.Digest {
		return nil
	}
	return data
}
