package nativecandidate

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type solveCapture struct {
	Schema   string `json:"schema"`
	Kind     string `json:"kind"`
	Observed struct {
		Scope    string `json:"scope"`
		Stable   bool   `json:"inputs_stable"`
		FeedSHA  string `json:"feed_fixture_sha256"`
		AuditSHA string `json:"audit_build_sha256"`
		Projects []struct {
			Inputs []struct {
				Path   string `json:"path"`
				Role   string `json:"role"`
				State  string `json:"state"`
				SHA256 string `json:"sha256"`
			} `json:"inputs"`
		} `json:"projects"`
	} `json:"observed"`
}

// readSolveCapture reads only Audit’s public capture fields. The gate
// independently validates the full bundle and binds these bytes to its side ID.
func readSolveCapture(bundle string, side solveSide, plan solvePlan) (map[string]string, error) {
	root, err := os.OpenRoot(bundle)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	raw, err := readAt(root, "raw/comparison-context.json", 4<<20)
	if err != nil {
		return nil, err
	}
	var capture solveCapture
	if err := json.Unmarshal(raw, &capture); err != nil {
		return nil, err
	}
	observed := capture.Observed
	if capture.Schema != "zazzles.audit.comparison-context/v1" || capture.Kind != "capture" ||
		!observed.Stable || observed.Scope != "all" || observed.FeedSHA != plan.FeedSHA || observed.AuditSHA != plan.AuditSHA {
		return nil, errors.New("capture does not match the approved Audit build, scope and feed")
	}
	hashes := make(map[string]string)
	roles := make(map[string]string)
	for _, project := range observed.Projects {
		for _, in := range project.Inputs {
			switch in.State {
			case "absent":
				if side.Inputs[in.Path] != "" {
					return nil, errors.New("claimed input was absent during capture")
				}
			case "present":
				if side.Inputs[in.Path] != in.SHA256 || !hasDigest(in.SHA256, "") ||
					(roles[in.Path] != "" && roles[in.Path] != in.Role) {
					return nil, errors.New("claim differs from captured input")
				}
				hashes[in.Path], roles[in.Path] = in.SHA256, in.Role
			default:
				return nil, errors.New("unsupported capture input")
			}
		}
	}
	if !maps.Equal(hashes, side.Inputs) {
		return nil, errors.New("capture omits claimed inputs")
	}
	return roles, nil
}

func readSolveMembers(bundle string) (map[string][]string, error) {
	root, err := os.OpenRoot(bundle)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	raw, err := readAt(root, "findings.json", 64<<20)
	if err != nil {
		return nil, err
	}
	var findings struct {
		Projects []struct {
			Dir        string   `json:"dir"`
			Ecosystem  string   `json:"ecosystem"`
			Workspaces []string `json:"workspaces"`
		} `json:"projects"`
	}
	if json.Unmarshal(raw, &findings) != nil || len(findings.Projects) == 0 {
		return nil, errors.New("baseline project coverage is missing")
	}
	members := make(map[string][]string, len(findings.Projects))
	for _, project := range findings.Projects {
		key := project.Ecosystem + ":" + project.Dir
		owned := slices.Clone(project.Workspaces)
		if len(owned) == 0 {
			owned = []string{"."}
		}
		slices.Sort(owned)
		if _, ok := members[key]; ok {
			return nil, errors.New("duplicate baseline project")
		}
		members[key] = owned
	}
	return members, nil
}

func verifySolveWrites(allowed []string, before, after map[string]string, baselineRoles, candidateRoles map[string]string) error {
	if len(before) != len(after) || !maps.Equal(baselineRoles, candidateRoles) {
		return errors.New("trial changed input inventory or ownership")
	}
	lockChanged := false
	for path, hash := range before {
		if hash == after[path] {
			continue
		}
		role := baselineRoles[path]
		if after[path] == "" || !slices.Contains(allowed, path) ||
			(!solveLockRole(role) && role != "root_manifest" && role != "member_manifest") {
			return errors.New("unapproved trial write")
		}
		lockChanged = lockChanged || solveLockRole(role)
	}
	if !lockChanged {
		return errors.New("trial has no resolved lockfile or pin change")
	}
	return nil
}

func solveLockRole(role string) bool {
	return role == "lock" || role == "pins"
}

// retainSolveInputs verifies exact retained bytes. Only lock and pin contents
// are copied to the ledger; other capture files may carry private local policy.
func retainSolveInputs(ctx context.Context, tree, dest string, inputs, roles map[string]string) ([]Receipt, error) {
	root, err := os.OpenRoot(tree)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	receipts := []Receipt{}
	remaining := int64(128 << 20)
	found := 0
	err = fs.WalkDir(root.FS(), ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		want, ok := inputs[name]
		if !ok {
			return errors.New("tree contains an unobserved input")
		}
		data, err := readAt(root, name, min(remaining, maxFileBytes))
		if err != nil || digest(data) != want {
			return errors.New("input tree bytes differ from approval")
		}
		found++
		remaining -= int64(len(data))
		if !solveLockRole(roles[name]) {
			return nil
		}
		local := "locks/" + name
		if err := os.MkdirAll(filepath.Join(dest, filepath.Dir(local)), 0700); err != nil {
			return err
		}
		if err := writePrivate(dest, local, data); err != nil {
			return err
		}
		receipts = append(receipts, Receipt{local, want})
		return nil
	})
	if err == nil && (found != len(inputs) || len(receipts) == 0) {
		err = errors.New("retained tree is incomplete or has no authoritative lock or pins")
	}
	return receipts, err
}

func copySolveBundle(rootPath, handle, scratch string, limitCtx context.Context) (string, error) {
	if err := limitCtx.Err(); err != nil {
		return "", err
	}
	dir, err := checkedHandle(rootPath, handle)
	if err != nil {
		return "", err
	}
	if err := copyBundle(dir, scratch); err != nil {
		return "", err
	}
	return scratch, limitCtx.Err()
}

type solveGateReceipt struct {
	ComparisonID string   `json:"comparison_id"`
	Objective    string   `json:"objective,omitempty"`
	Outcome      string   `json:"outcome"`
	Rows         Receipt  `json:"rows"`
	Diagnostic   *Receipt `json:"diagnostic,omitempty"`
	Reasons      []string `json:"reasons,omitempty"`
}

func retainSolveGate(dir, name string, gate gateEvidence) (*solveGateReceipt, error) {
	rows := name + ".jsonl"
	if err := writePrivate(dir, rows, gate.Raw); err != nil {
		return nil, err
	}
	result := solveGateReceipt{
		ComparisonID: gate.ComparisonID, Objective: gate.ObjectiveResult,
		Outcome: "passed", Rows: Receipt{rows, digest(gate.Raw)}, Reasons: gate.Reasons,
	}
	if len(gate.Reasons) != 0 {
		diagnostic := name + "-hold.json"
		if err := writePrivate(dir, diagnostic, gate.Diagnostic); err != nil {
			return nil, err
		}
		result.Outcome = "held"
		result.Diagnostic = &Receipt{diagnostic, digest(gate.Diagnostic)}
	}
	return &result, nil
}

func retainSolveJSON(dir, name string, value any) (*Receipt, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	if err := writePrivate(dir, name, raw); err != nil {
		return nil, err
	}
	return &Receipt{name, digest(raw)}, nil
}

// publishSolveRecord makes one directory's evidence visible at a time. All
// files have already been synced by writePrivate before this rename.
func publishSolveRecord(out, scratch, name string) error {
	return os.Rename(scratch, filepath.Join(out, name))
}

func publishSolveResult(out string, result solveResult) error {
	temp, err := os.MkdirTemp(out, ".summary-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	if err := writeDocument(temp, "result.json", result); err != nil {
		return err
	}
	return os.Rename(filepath.Join(temp, "result.json"), filepath.Join(out, "result.json"))
}

func solveSideFromTree(rootPath string, side solveSide) (string, error) {
	tree, err := checkedHandle(rootPath, side.Tree)
	if err != nil {
		return "", err
	}
	info, err := os.Lstat(tree)
	if err != nil || !info.IsDir() {
		return "", errors.New("trial inputs need a directory")
	}
	return tree, nil
}

func relativeSolveRows(evidenceDir string, gate *solveGateReceipt) Receipt {
	return Receipt{
		Path:   strings.Join([]string{evidenceDir, gate.Rows.Path}, "/"),
		SHA256: gate.Rows.SHA256,
	}
}
