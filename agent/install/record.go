package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"slices"
)

const (
	recordPath    = ".zazzles/bundle.json"
	recordVersion = 1
)

// sharedRecord is the committed list of the managed files that belong in Git.
// A clone has no ownership state, so the installer recognizes the files from
// it. It leaves out the executables, which differ between platforms.
type sharedRecord struct {
	Version int               `json:"version"`
	ID      string            `json:"files_sha256"`
	Files   map[string]string `json:"files"`
}

// shared reports whether a managed file belongs in Git.
func shared(name string) bool {
	return !slices.Contains(executables(), name)
}

func newRecord(files map[string]fingerprint) sharedRecord {
	r := sharedRecord{Version: recordVersion, Files: map[string]string{}}
	for name, file := range files {
		if shared(name) && name != recordPath {
			r.Files[name] = file.Digest
		}
	}
	r.ID = r.filesID()
	return r
}

func (r sharedRecord) filesID() string {
	encoded, err := json.Marshal(r.Files)
	if err != nil {
		panic(err)
	}
	return digest(encoded)
}

// validate treats the record as untrusted. It can name only paths that the
// installer itself writes and that belong in Git.
func (r sharedRecord) validate() error {
	if r.Version != recordVersion || r.ID != r.filesID() {
		return fmt.Errorf("unknown version or wrong list digest")
	}
	files := make(map[string]fingerprint, len(r.Files))
	for name, hash := range r.Files {
		if !shared(name) || name == recordPath {
			return fmt.Errorf("path %q does not belong in the record", name)
		}
		files[name] = fingerprint{Digest: hash, Mode: 0o644}
	}
	return validateFiles(files)
}

// adopted returns the committed files that Git put here instead of this
// machine's installation. It returns nil when there is no such record.
func (t target) adopted(m manifest) (map[string]fingerprint, error) {
	file, err := t.fingerprint(recordPath)
	if err != nil {
		return nil, err
	}
	if file == nil || equalFile(file, ownedFile(m.Current, recordPath)) {
		return nil, nil
	}
	if file.Mode != 0o644 {
		return nil, modeConflict(recordPath, file.Mode, 0o644)
	}
	var record sharedRecord
	if err := t.loadJSON(recordPath, 0o644, &record); err != nil {
		return nil, fmt.Errorf("invalid framework record, restore it from Git: %w", err)
	}
	if err := record.validate(); err != nil {
		return nil, fmt.Errorf("invalid framework record, restore it from Git: %s: %w", recordPath, err)
	}
	files := map[string]fingerprint{recordPath: *file}
	for name, hash := range record.Files {
		// The target can leave some of the files out of Git.
		if _, err := t.root.Lstat(name); !errors.Is(err, fs.ErrNotExist) {
			files[name] = fingerprint{Digest: hash, Mode: 0o644}
		}
	}
	return files, nil
}
