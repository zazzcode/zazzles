package comparison

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

const bundleFileLimit = 256 << 20

type snapshot struct {
	dir      string
	digests  map[string]string
	manifest runManifest
}

type fileRef struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type runManifest struct {
	Remediation *fileRef `json:"remediation"`
	Context     *fileRef `json:"comparison_context"`
	Projects    []struct {
		Project project `json:"project"`
		Passes  []struct {
			Scope  string `json:"scope"`
			Reason string `json:"reason"`
			Exit   *int   `json:"exit"`
		} `json:"passes"`
	} `json:"projects"`
}

func captureBundle(input, destination string) (snapshot, error) {
	s := snapshot{dir: destination, digests: map[string]string{}}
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
	copyFile := func(name string) error {
		limit := int64(bundleFileLimit)
		if name == "raw/run.json" {
			limit = 16 << 20
		}
		if name == "findings.json" {
			limit = 64 << 20
		}
		local := filepath.FromSlash(name)
		info, err := root.Lstat(local)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() > limit {
			return fmt.Errorf("%s is not a bounded regular file", name)
		}
		f, err := root.Open(local)
		if err != nil {
			return err
		}
		defer f.Close()
		actual, err := f.Stat()
		if err != nil {
			return err
		}
		if !os.SameFile(info, actual) {
			return fmt.Errorf("%s changed identity while opening", name)
		}
		dst := filepath.Join(destination, local)
		if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
			return err
		}
		out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0400)
		if err != nil {
			return err
		}
		digest := sha256.New()
		written, copyErr := io.Copy(io.MultiWriter(out, digest), io.LimitReader(f, limit+1))
		closeErr := out.Close()
		if err := errors.Join(copyErr, closeErr); err != nil {
			return err
		}
		if written > limit {
			return fmt.Errorf("%s exceeds snapshot byte limit", name)
		}
		s.digests[name] = hex.EncodeToString(digest.Sum(nil))
		return nil
	}
	for _, name := range []string{"findings.json", "remediation.json", "dependencies.jsonl", "digest.md"} {
		if err := copyFile(name); err != nil && (name == "findings.json" || !errors.Is(err, fs.ErrNotExist)) {
			return s, err
		}
	}
	if info, err := root.Lstat("raw"); errors.Is(err, fs.ErrNotExist) {
		return s, nil
	} else if err != nil {
		return s, err
	} else if !info.IsDir() {
		return s, errors.New("raw evidence is not a bundle directory")
	}
	if err := fs.WalkDir(root.FS(), "raw", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		return copyFile(name)
	}); err != nil {
		return s, err
	}
	if s.digests["raw/run.json"] != "" {
		data, err := readFile(filepath.Join(destination, "raw", "run.json"), 16<<20)
		if err != nil {
			return s, err
		}
		if err := json.Unmarshal(data, &s.manifest); err != nil {
			return s, err
		}
	}
	return s, nil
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
		if !all || !production {
			holds = append(holds, label+"_scope_pair_unproven:"+k)
		}
	}
	return holds
}

func confirmContext(s snapshot, expected Context) error {
	body, err := s.reference(s.manifest.Context, 4<<20)
	if err != nil {
		return fmt.Errorf("frozen comparison context: %w", err)
	}
	var capture struct {
		Declared struct {
			Origin struct {
				Class   string `json:"class"`
				Fixture string `json:"feed_fixture"`
				SHA256  string `json:"feed_fixture_sha256"`
			} `json:"evidence_origin"`
		} `json:"declared"`
		Observed struct {
			SHA256 string `json:"feed_fixture_sha256"`
		} `json:"observed"`
	}
	if err := json.Unmarshal(body, &capture); err != nil {
		return err
	}
	origin := capture.Declared.Origin
	if origin.Class != "frozen_fixture" || origin.Fixture != expected.FeedFixture ||
		origin.SHA256 != expected.FeedFixtureSHA256 || capture.Observed.SHA256 != expected.FeedFixtureSHA256 {
		return errors.New("frozen comparison context differs from the operator pin")
	}
	return nil
}
