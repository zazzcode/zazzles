package comparison

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/zazzcode/zazzles/agent/internal/intake"
)

const bundleFileLimit = 256 << 20

const (
	runManifestName  = "raw/run.json"
	findingsName     = "findings.json"
	runManifestLimit = 16 << 20
	findingsLimit    = 64 << 20
)

type snapshot struct {
	dir      string
	digests  map[string]string
	manifest runManifest
	findings string
}

type snapshotLimits struct {
	files int
	bytes int64
}

type snapshotCopier struct {
	s      *snapshot
	root   *os.Root
	limits snapshotLimits
	copied int64
}

func captureBundle(input, destination string) (snapshot, error) {
	return captureBoundedBundle(input, destination, snapshotLimits{files: 4096, bytes: 1 << 30})
}

func captureBoundedBundle(input, destination string, limits snapshotLimits) (snapshot, error) {
	s := snapshot{dir: destination, digests: map[string]string{}, findings: findingsName}
	if input == "" {
		return s, errors.New("bundle path is required")
	}
	input = filepath.Clean(input)
	if filepath.Base(input) == "raw" {
		if info, err := os.Lstat(filepath.Join(input, "run.json")); err == nil && info.Mode().IsRegular() {
			input = filepath.Dir(input)
		}
	}
	root, err := os.OpenRoot(input)
	if err != nil {
		return s, err
	}
	defer root.Close()
	copier := snapshotCopier{s: &s, root: root, limits: limits}
	err = copier.copy(runManifestName, runManifestLimit)
	if errors.Is(err, fs.ErrNotExist) {
		if err := copier.copy(findingsName, findingsLimit); err != nil {
			return s, err
		}
		err := copier.optional(companionName, bundleFileLimit)
		return s, err
	}
	if err != nil {
		return s, err
	}
	data, err := readFile(filepath.Join(destination, runManifestName), runManifestLimit)
	if err != nil {
		return s, err
	}
	if err := uniqueJSON(json.NewDecoder(bytes.NewReader(data)), 0); err != nil {
		return s, err
	}
	if err := json.Unmarshal(data, &s.manifest); err != nil {
		return s, err
	}
	err = copier.manifestEvidence()
	return s, err
}

func (c *snapshotCopier) optional(name string, limit int64) error {
	err := c.copy(name, limit)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func (c *snapshotCopier) copy(name string, limit int64) error {
	if name == "." || !safePath(name) {
		return fmt.Errorf("invalid referenced evidence path %q", name)
	}
	if c.s.digests[name] != "" {
		return nil
	}
	local := filepath.FromSlash(name)
	for parent := filepath.Dir(local); parent != "."; parent = filepath.Dir(parent) {
		info, err := c.root.Lstat(parent)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("%s is not a bundle directory", parent)
		}
	}
	info, err := c.root.Lstat(local)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return fmt.Errorf("%s is not a bounded regular file", name)
	}
	if len(c.s.digests) >= c.limits.files {
		return fmt.Errorf("%s exceeds aggregate snapshot file count limit", name)
	}
	remaining := c.limits.bytes - c.copied
	if info.Size() > remaining {
		return fmt.Errorf("%s exceeds aggregate snapshot byte limit", name)
	}
	written, err := c.copyRegular(local, name, info, min(limit, remaining))
	if err != nil {
		if errors.Is(err, errSnapshotFileGrew) && remaining <= limit {
			return fmt.Errorf("%s exceeds aggregate snapshot byte limit", name)
		}
		return err
	}
	c.copied += written
	return nil
}

var errSnapshotFileGrew = errors.New("file exceeds snapshot byte limit")

func (c *snapshotCopier) copyRegular(local, name string, info fs.FileInfo, limit int64) (int64, error) {
	f, err := c.root.Open(local)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	actual, err := f.Stat()
	if err != nil {
		return 0, err
	}
	if !os.SameFile(info, actual) {
		return 0, fmt.Errorf("%s changed identity while opening", name)
	}
	dst := filepath.Join(c.s.dir, local)
	if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
		return 0, err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0400)
	if err != nil {
		return 0, err
	}
	digest := sha256.New()
	written, copyErr := io.Copy(io.MultiWriter(out, digest), io.LimitReader(f, limit))
	if copyErr == nil && written == limit {
		var extra [1]byte
		n, err := f.Read(extra[:])
		switch {
		case n != 0:
			copyErr = fmt.Errorf("%s: %w", name, errSnapshotFileGrew)
		case err != nil && !errors.Is(err, io.EOF):
			copyErr = err
		}
	}
	if err := errors.Join(copyErr, out.Close()); err != nil {
		return 0, err
	}
	c.s.digests[name] = hex.EncodeToString(digest.Sum(nil))
	return written, nil
}

func (s snapshot) reference(ref *fileRef, limit int64) ([]byte, error) {
	if ref != nil && ref.Path == "remediation.json" && s.digests["raw/remediation.json"] != "" {
		if s.digests[ref.Path] != "" {
			return nil, errors.New("ambiguous relationship companion")
		}
		ref = &fileRef{"raw/remediation.json", ref.SHA256}
	}
	if ref == nil || !safePath(ref.Path) || !validDigest(ref.SHA256) || s.digests[ref.Path] != ref.SHA256 {
		return nil, errors.New("unverified snapshot reference")
	}
	return readFile(filepath.Join(s.dir, filepath.FromSlash(ref.Path)), limit)
}

func (s snapshot) scopeHolds(label string, projects []project) []string {
	var holds []string
	for _, p := range projects {
		k := projectKey(p.Dir, p.Ecosystem)
		var all, production bool
		for _, row := range s.manifest.Projects {
			if row.Project.Dir != p.Dir || row.Project.Ecosystem != p.Ecosystem {
				continue
			}
			for _, pass := range row.Passes {
				if pass.Reason != "" || pass.Exit == nil || (*pass.Exit != 0 && *pass.Exit != 1) {
					continue
				}
				all = all || pass.Scope == "all"
				production = production || pass.Scope == "prod"
			}
		}
		if intake.OnePassScope(p.Ecosystem) == "all" {
			// The detector has no production mode: Audit saves one pass with scope all and
			// assigns each copy's scope from the manifests, so that pass proves both scopes.
			production = all
		}
		if !all || !production {
			holds = append(holds, label+"_scope_pair_unproven:"+k)
		}
	}
	return holds
}

func confirmContext(s snapshot, expected Context) error {
	if expected.FeedFixture == "" || !validDigest(expected.FeedFixtureSHA256) {
		return errors.New("context must pin a frozen feed fixture and SHA-256")
	}
	return checkFrozenEvidence(s, &expected)
}

// With no external pin, diagnose a malformed declaration without granting trust.
func checkFrozenEvidence(s snapshot, expected *Context) error {
	if expected == nil && s.manifest.Context == nil {
		return nil
	}
	body, err := s.reference(s.manifest.Context, 4<<20)
	if err != nil {
		return fmt.Errorf("frozen comparison context: %w", err)
	}
	var capture struct {
		Declared struct {
			Origin struct {
				Class    string          `json:"class"`
				Fixture  string          `json:"feed_fixture"`
				SHA256   string          `json:"feed_fixture_sha256"`
				Receipts []sourceReceipt `json:"receipts"`
			} `json:"evidence_origin"`
		} `json:"declared"`
		Observed struct {
			SHA256   string            `json:"feed_fixture_sha256"`
			Projects []observedProject `json:"projects"`
		} `json:"observed"`
	}
	if err := uniqueJSON(json.NewDecoder(bytes.NewReader(body)), 0); err != nil {
		return err
	}
	if err := json.Unmarshal(body, &capture); err != nil {
		return err
	}
	origin := capture.Declared.Origin
	if expected == nil && origin.Class != "frozen_fixture" {
		return nil
	}
	if origin.Class != "frozen_fixture" || origin.Fixture == "" || !validDigest(origin.SHA256) || capture.Observed.SHA256 != origin.SHA256 ||
		expected != nil && (origin.Fixture != expected.FeedFixture || origin.SHA256 != expected.FeedFixtureSHA256) {
		return errors.New("frozen comparison context differs from the operator pin")
	}
	return s.confirmFrozenReceipts(capture.Observed.Projects, origin.Receipts, origin.SHA256)
}

// ValidateBaselineContext verifies the frozen source declared and observed in the
// exact manifest admitted by intake, including Audit’s detector response receipts.
func ValidateBaselineContext(bundle, manifestSHA string, expected Context) error {
	if !validDigest(manifestSHA) {
		return errors.New("baseline context requires the admitted manifest SHA-256")
	}
	dir, err := os.MkdirTemp("", "zazzles-baseline-context-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	s, err := captureBundle(bundle, filepath.Join(dir, "baseline"))
	if err != nil {
		return err
	}
	if s.digests[runManifestName] != manifestSHA {
		return errors.New("baseline context manifest differs from admitted evidence")
	}
	if err := confirmContext(s, expected); err != nil {
		return err
	}
	data, err := runPublic(s.dir, s.dir, "")
	if err != nil {
		return err
	}
	p, err := parseStream(data, nil, nil, "", "", [2]snapshot{s, s})
	if err != nil {
		return err
	}
	for _, dim := range p.summary.Coverage {
		if dim.Dimension == "source" && dim.Status == "complete" {
			return nil
		}
	}
	return errors.New("baseline Audit source coverage does not prove the pinned frozen fixture")
}
