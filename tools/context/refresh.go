package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json/v2"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type manifest struct {
	Workspace workspace
	Format    string
	Files     corpus
	Seal      string
}

func groups() map[string]bool {
	names := map[string]bool{"project": true}
	for _, name := range roots {
		names[name] = true
	}
	return names
}

func privateDir(path string) error {
	if err := os.Mkdir(path, 0700); err != nil && !os.IsExist(err) {
		return errSearch
	}
	info, err := os.Lstat(path)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 || !canonical(path) {
		return errSearch
	}
	return nil
}

func searchDocs(ws workspace, cmd command, cache string, r request) (report, error) {
	start := time.Now()
	base := filepath.Join(cache, "zazzles-qmd")
	home := filepath.Join(base, ws.Key)
	if !filepath.IsAbs(cache) || strings.HasPrefix(base+string(os.PathSeparator), filepath.Dir(ws.Root)+string(os.PathSeparator)) ||
		privateDir(base) != nil || privateDir(home) != nil {
		return report{}, errSearch
	}
	lock, err := lockIndex(home)
	if err != nil {
		return report{}, errSearch
	}
	defer lock.Close()
	current, err := inspect(ws.Root, cmd)
	if err != nil || current != ws {
		return report{}, errScope
	}
	a := adapter{filepath.Join(home, "data"), "zazz-" + ws.Key, lock}
	// Probe before touching a generation. Missing tools must not churn the cache.
	probe := a
	probe.dir = home
	if probe.verifyVersion() != nil {
		return report{}, errSearch
	}
	docs, err := scanDocs(ws.Root, cmd)
	if err != nil {
		return report{}, err
	}
	out := report{Index: a.index, Branch: ws.Branch, Head: ws.Head, Scanned: len(docs)}
	next, err := a.refresh(ws, docs, &out)
	if err != nil {
		return report{}, err
	}
	out.RefreshMS = time.Since(start).Milliseconds()
	if err := a.search(r, docs, &out); err != nil {
		return report{}, err
	}
	seal, size, err := a.seal()
	if err != nil || seal != next.Seal {
		return report{}, errSearch
	}
	again, err := scanDocs(ws.Root, cmd)
	if err != nil || !maps.Equal(docs, again) {
		return report{}, errSearch
	}
	current, err = inspect(ws.Root, cmd)
	if err != nil || current != ws {
		return report{}, errScope
	}
	data, err := json.Marshal(next)
	if err != nil || publish(filepath.Join(home, "manifest.json"), data) != nil {
		return report{}, errSearch
	}
	out.DiskBytes = size + int64(len(data))
	out.ElapsedMS = time.Since(start).Milliseconds()
	return out, nil
}

func publish(name string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(name), ".pending-")
	if err != nil {
		return errSearch
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if tmp.Close() != nil || err != nil {
		return errSearch
	}
	return os.Rename(tmp.Name(), name)
}

// A missing manifest is the invalid marker. Never trust partial state after a
// killed writer. Retire only the data directory owned by this key.
func (a adapter) previous(ws workspace, version string) (manifest, error) {
	name := filepath.Join(filepath.Dir(a.dir), "manifest.json")
	var old manifest
	info, err := os.Lstat(name)
	if err == nil {
		if !info.Mode().IsRegular() {
			return old, errScope
		}
		raw, err := os.ReadFile(name)
		if err != nil {
			return old, errSearch
		}
		decoded := json.Unmarshal(raw, &old) == nil
		if decoded && (old.Workspace.Key != ws.Key || old.Workspace.Root != ws.Root) {
			return old, errScope
		}
		seal, _, err := a.seal()
		if decoded && err == nil && old.Format == version && old.Seal == seal {
			return old, nil
		}
		if os.Remove(name) != nil {
			return old, errSearch
		}
	} else if !os.IsNotExist(err) {
		return old, errSearch
	}
	if _, err := os.Lstat(a.dir); err == nil {
		if !canonical(a.dir) || os.Rename(a.dir, a.dir+".invalid-"+fmt.Sprint(time.Now().UnixNano())) != nil {
			return old, errSearch
		}
	}
	if privateDir(a.dir) != nil {
		return old, errSearch
	}
	return manifest{}, nil
}

func (a adapter) refresh(ws workspace, docs corpus, out *report) (manifest, error) {
	next := manifest{Workspace: ws, Format: "1/qmd-" + qmdVersion, Files: docs.fingerprints()}
	old, err := a.previous(ws, next.Format)
	if err != nil {
		return next, err
	}
	if old.Seal != "" && maps.Equal(old.Files, next.Files) {
		next.Seal = old.Seal
		return next, nil
	}
	if old.Seal != "" && os.Remove(filepath.Join(filepath.Dir(a.dir), "manifest.json")) != nil {
		return next, errSearch
	}
	if err := a.prepare(old.Files, docs, out); err != nil {
		return next, errSearch
	}
	if _, err := a.invoke("update"); err != nil {
		return next, errSearch
	}
	out.Updates = 1
	if a.verifyMembers(docs) != nil {
		return next, errSearch
	}
	next.Seal, _, err = a.seal()
	return next, err
}

// Stage only validated bytes. Never point a CLI collection at a checkout.
func (a adapter) prepare(old, docs corpus, out *report) error {
	config := map[string]map[string]string{}
	for name := range groups() {
		path := filepath.Join(a.dir, name)
		if privateDir(path) != nil {
			return errSearch
		}
		config[name] = map[string]string{"path": path, "pattern": "*.md"}
	}
	dir := filepath.Join(a.dir, "config")
	if privateDir(dir) != nil {
		return errSearch
	}
	data, err := json.Marshal(map[string]any{"collections": config})
	if err != nil || publish(filepath.Join(dir, a.index+".yml"), data) != nil {
		return errSearch
	}
	changed := map[string]bool{}
	// Derive every deletion path from its source fingerprint, never from
	// unchecked manifest keys.
	for id, d := range old {
		if _, ok := docs[id]; ok {
			continue
		}
		if len(d.Digest) != 64 || strings.ContainsAny(d.Digest, "/\\") ||
			collection(d.Path) == "" || id != collection(d.Path)+"/"+digest([]byte(d.Path))+"-"+d.Digest+".md" {
			return errSearch
		}
		if os.Remove(filepath.Join(a.dir, id)) != nil {
			return errSearch
		}
		changed[d.Path] = true
	}
	for id, d := range docs {
		if _, ok := old[id]; ok {
			continue
		}
		if publish(filepath.Join(a.dir, id), []byte(d.Text)) != nil {
			return errSearch
		}
		changed[d.Path] = true
	}
	out.Changed = len(changed)
	return a.checkStage(docs)
}

func (a adapter) checkStage(docs corpus) error {
	count := 0
	for name := range groups() {
		entries, err := os.ReadDir(filepath.Join(a.dir, name))
		if err != nil {
			return errSearch
		}
		for _, entry := range entries {
			id := name + "/" + entry.Name()
			d, ok := docs[id]
			if !ok || !entry.Type().IsRegular() {
				return errSearch
			}
			body, err := os.ReadFile(filepath.Join(a.dir, id))
			if err != nil || !bytes.Equal(body, []byte(d.Text)) {
				return errSearch
			}
			count++
		}
	}
	if count != len(docs) {
		return errSearch
	}
	return nil
}

// Bind the verified membership to the exact config, staged files and SQLite
// database. Unchanged lookups can skip both update and all collection listings.
func (a adapter) seal() (string, int64, error) {
	hash := sha256.New()
	var size int64
	found := false
	err := filepath.WalkDir(a.dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return errSearch
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return errSearch
		}
		f, err := os.Open(path)
		if err != nil {
			return errSearch
		}
		defer f.Close()
		h := sha256.New()
		n, err := io.Copy(h, f)
		if err != nil {
			return errSearch
		}
		size += n
		if path == filepath.Join(a.dir, "qmd", a.index+".sqlite") && n > 0 {
			found = true
		}
		fmt.Fprintf(hash, "%s\x00%x", path, h.Sum(nil))
		return nil
	})
	if err != nil || !found {
		return "", 0, errSearch
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), size, nil
}
