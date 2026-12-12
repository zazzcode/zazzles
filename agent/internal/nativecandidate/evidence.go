package nativecandidate

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// SnapshotBundle captures the published inputs for a private, disposable
// comparison. Callers must use a fresh directory and remove it after replay.
func SnapshotBundle(src, dest string) error {
	if err := os.Mkdir(dest, 0700); err != nil {
		return err
	}
	root, err := os.OpenRoot(src)
	if err != nil {
		return err
	}
	defer root.Close()
	if _, err := root.Lstat("raw/run.json"); !errors.Is(err, os.ErrNotExist) {
		return copyBundle(src, dest)
	}
	// Audit also reads legacy findings-only bundles. Preserve exactly the
	// evidence names the public reader consumes, without inventing a manifest.
	data, err := readAt(root, "findings.json", 64<<20)
	if err != nil {
		return err
	}
	if err := writePrivate(dest, "findings.json", data); err != nil {
		return err
	}
	var findings struct{ Remediation struct{ Path string } }
	if json.Unmarshal(data, &findings) != nil {
		return errors.New("invalid legacy Audit findings")
	}
	if findings.Remediation.Path == "remediation.json" {
		data, err := readAt(root, "remediation.json", 64<<20)
		if err != nil {
			return err
		}
		return writePrivate(dest, "remediation.json", data)
	}
	return nil
}

// copyBundle retains only published artifacts and raw files named by the
// digest-checked run manifest. Do not copy unrelated files from the directory.
func copyBundle(src, dest string) error {
	root, err := os.OpenRoot(src)
	if err != nil {
		return err
	}
	defer root.Close()
	run, err := readAt(root, "raw/run.json", 4<<20)
	if err != nil {
		return err
	}
	var manifest map[string]any
	if json.Unmarshal(run, &manifest) != nil {
		return errors.New("invalid saved manifest")
	}
	paths := map[string]string{"findings.json": ""}
	var refs func(any)
	refs = func(node any) {
		switch v := node.(type) {
		case map[string]any:
			p, _ := v["path"].(string)
			h, _ := v["sha256"].(string)
			if hasDigest(h, "") && validPath(p) && (strings.HasPrefix(p, "raw/") || slices.Contains([]string{"remediation.json", "findings.json", "digest.md", "dependencies.jsonl"}, p)) {
				paths[p] = h
			}
			for _, n := range v {
				refs(n)
			}
		case []any:
			for _, n := range v {
				refs(n)
			}
		}
	}
	refs(manifest)
	if len(paths) > 8192 {
		return errors.New("too many retained files")
	}
	if err := os.MkdirAll(filepath.Join(dest, "raw"), 0700); err != nil {
		return err
	}
	if err := writePrivate(dest, "raw/run.json", run); err != nil {
		return err
	}
	remaining := int64(256 << 20)
	for name, want := range paths {
		data, err := readAt(root, name, min(remaining, int64(64<<20)))
		if err != nil || (want != "" && digest(data) != want) {
			return errors.New("invalid retained evidence file")
		}
		remaining -= int64(len(data))
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dest, name)), 0700); err != nil {
			return err
		}
		if err := writePrivate(dest, name, data); err != nil {
			return err
		}
	}
	return nil
}

func objectiveScope(obj []byte, req Request) error {
	var o struct {
		Kind     string `json:"kind"`
		Scope    string `json:"scope"`
		Projects []struct {
			Dir       string   `json:"dir"`
			Ecosystem string   `json:"ecosystem"`
			Members   []string `json:"members"`
		} `json:"projects"`
	}
	if json.Unmarshal(obj, &o) != nil || o.Kind != "bounded" || o.Scope != "all" || len(o.Projects) != 1 {
		return errors.New("objective does not select one complete project scope")
	}
	p := o.Projects[0]
	if p.Dir != req.Project || p.Ecosystem != req.Ecosystem || !slices.Equal(slices.Sorted(slices.Values(p.Members)), slices.Sorted(slices.Values(req.Members))) {
		return errors.New("requested scope differs from approved objective")
	}
	return nil
}

// Resolve the operator's executable before invocation. A file belonging to
// the target, retained evidence or result cannot act as the trusted Audit CLI.
func (c AuditClient) trusted(roots ...string) (AuditClient, error) {
	if !filepath.IsAbs(c.Binary) {
		return AuditClient{}, errors.New("absolute Audit executable required")
	}
	p, err := filepath.EvalSymlinks(c.Binary)
	if err != nil {
		return AuditClient{}, err
	}
	info, err := os.Stat(p)
	if err != nil || !info.Mode().IsRegular() || info.Mode()&0111 == 0 {
		return AuditClient{}, errors.New("invalid Audit executable")
	}
	for _, root := range roots {
		if inside(root, p) || inside(root, c.Binary) {
			return AuditClient{}, errors.New("untrusted Audit executable location")
		}
	}
	return AuditClient{Binary: p}, nil
}

// VerifyBinary resolves an operator-selected Audit executable outside evidence
// roots and checks the expected digest before or after a replay.
func (c AuditClient) VerifyBinary(expected string, evidenceRoots ...string) (AuditClient, error) {
	resolved, err := c.trusted(evidenceRoots...)
	if err != nil {
		return AuditClient{}, err
	}
	info, err := os.Stat(resolved.Binary)
	if err != nil || info.Mode().Perm()&0022 != 0 {
		return AuditClient{}, errors.New("Audit executable must not be writable by group or others")
	}
	actual, err := resolved.binaryDigest()
	if err != nil || actual != expected {
		return AuditClient{}, errors.New("Audit executable digest mismatch")
	}
	return resolved, nil
}

func (c AuditClient) binaryDigest() (string, error) {
	f, err := os.Open(c.Binary)
	if err != nil {
		return "", err
	}
	defer f.Close()
	const limit = 256 << 20
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, limit+1))
	if err != nil || n > limit {
		return "", errors.New("Audit executable exceeds digest limit")
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func outputPath(p string) (string, error) {
	p, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	parent := filepath.Dir(p)
	real, err := filepath.EvalSymlinks(parent)
	if err != nil {
		return "", err
	}
	// macOS publishes its system temporary directory via /var or /tmp.
	// Canonicalize only those OS-owned aliases, never a user-selected link.
	clean := parent
	if alias := trustedSystemAlias(parent); alias != "" {
		prefix, err := filepath.EvalSymlinks(alias)
		if err != nil {
			return "", err
		}
		rel, err := filepath.Rel(alias, parent)
		if err != nil {
			return "", err
		}
		clean = filepath.Join(prefix, rel)
	}
	if real != clean {
		return "", errors.New("linked output directory")
	}
	return filepath.Join(real, filepath.Base(p)), nil
}

func trustedSystemAlias(path string) string {
	for _, base := range []string{"/tmp", "/var"} {
		if inside(base, path) {
			actual, err := filepath.EvalSymlinks(base)
			if err == nil && actual == filepath.Join("/private", base) {
				return base
			}
		}
	}
	return ""
}

func checkBaselineCapture(dir string, req Request) error {
	if err := checkCapture(dir, req); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	data, err := readAt(root, "raw/run.json", 4<<20)
	var run struct {
		Parent string `json:"target_revision"`
	}
	if err != nil || json.Unmarshal(data, &run) != nil || run.Parent != req.Parent {
		return errors.New("baseline parent does not match request")
	}
	return nil
}

func (c AuditClient) checkBaselineTargets(ctx context.Context, pair AuditPair, req Request, ref ComparisonRef) error {
	if ref.BeforeID != req.BeforeID || ref.AfterID != req.BeforeID || (ref.Result != "open" && ref.Result != "inconclusive") {
		return errors.New("unbound or inapplicable baseline objective")
	}
	if ref.Result == "inconclusive" && len(ref.Rows) == 0 {
		return nil
	}
	for _, target := range req.Targets {
		if !slices.Contains(ref.Rows, target.Row) {
			return errors.New("target outside bounded objective")
		}
		row, err := c.Row(ctx, pair, target.Row)
		if err != nil || row.Kind != "advisory" || row.Subject != target.Name ||
			row.Project.Dir != req.Project || row.Project.Ecosystem != req.Ecosystem || row.Advisory.Before.Band != target.Band {
			return errors.New("target identity differs from the baseline advisory row")
		}
	}
	return nil
}

func inspectProposal(ctx context.Context, client AuditClient, dir string, packets *[]candidatePacket) (Result, error) {
	dir, err := outputPath(dir)
	if err != nil {
		return Result{}, err
	}
	req, res, err := readResult(dir)
	if err != nil {
		return Result{}, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Result{}, err
	}
	defer root.Close()
	_, trialErr := root.Lstat(trialManifestPath)
	if (res.TrialsSHA256 != "") != (trialErr == nil) || (trialErr != nil && !errors.Is(trialErr, os.ErrNotExist)) {
		return Result{}, errors.New("result and retained trial evidence disagree")
	}
	if res.TrialsSHA256 == "" {
		if err := verifyHeldResult(req, res); err != nil {
			return Result{}, err
		}
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(req.Budget.TotalSeconds)*time.Second)
	defer cancel()
	// Older held results predate private command manifests. They remain
	// inspectable after the same baseline and objective replay.
	if _, statErr := root.Lstat("evidence/attempts.json"); statErr == nil {
		data, err := readAt(root, "evidence/attempts.json", documentLimit)
		want, encodeErr := json.Marshal(preparedAttempts(req))
		if err != nil || encodeErr != nil || !bytes.Equal(data, want) || (res.AttemptsSHA256 != "" && digest(data) != res.AttemptsSHA256) {
			return Result{}, errors.New("private attempt manifest differs from identified recipes")
		}
	} else if res.AttemptsSHA256 != "" || !errors.Is(statErr, os.ErrNotExist) {
		return Result{}, statErr
	}
	obj, err := readAt(root, "evidence/objective.json", documentLimit)
	if err != nil || digest(obj) != req.ObjectiveSHA256 || objectiveScope(obj, req) != nil {
		return Result{}, errors.New("retained objective changed")
	}
	base, err := checkedHandle(dir, "evidence/before")
	if err != nil {
		return Result{}, err
	}
	client, err = client.trusted(dir)
	if err != nil {
		return Result{}, err
	}
	hash, err := client.binaryDigest()
	if err != nil || hash != res.AuditSHA256 {
		return Result{}, errors.New("trusted Audit executable changed")
	}
	if err := checkBaselineCapture(base, req); err != nil {
		return Result{}, err
	}
	pair := AuditPair{base, base, filepath.Join(dir, "evidence/objective.json")}
	if res.Comparison == nil || client.Verify(ctx, pair, *res.Comparison) != nil {
		return Result{}, errors.New("retained baseline differs from deciding comparison")
	}
	if err := client.checkBaselineTargets(ctx, pair, req, *res.Comparison); err != nil {
		return Result{}, err
	}
	if res.TrialsSHA256 != "" {
		return inspectTrialResult(ctx, client, root, dir, req, res, packets)
	}
	return res, nil
}
