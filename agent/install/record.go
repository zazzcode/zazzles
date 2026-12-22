package main

import (
	"fmt"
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
	return r
}

// validate treats the record as untrusted. It can name only paths that the
// installer itself writes and that belong in Git.
func (r sharedRecord) validate() error {
	if r.Version != recordVersion {
		return fmt.Errorf("unknown version %d", r.Version)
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

// adopted returns the shared files that the installer owns when Git put
// another bundle here than this machine's installation. A file belongs to it
// with the bytes of the record or those that this machine installed. It
// returns nil when there is no such record.
func (t target) adopted(m manifest) (map[string]fingerprint, error) {
	file, err := t.fingerprint(recordPath)
	if err != nil {
		return nil, err
	}
	if file == nil || equalFile(file, ownedFile(m.Current, recordPath)) {
		return nil, nil
	}
	if file.Mode != 0o644 {
		return nil, fmt.Errorf("%w; %s", modeConflict(recordPath, file.Mode, 0o644), cloneAdvice)
	}
	var record sharedRecord
	if err := t.loadJSON(recordPath, 0o644, &record); err != nil {
		return nil, fmt.Errorf("invalid framework record, restore or delete it: %w", err)
	}
	if err := record.validate(); err != nil {
		return nil, fmt.Errorf("invalid framework record, restore or delete it: %s: %w", recordPath, err)
	}
	files := map[string]fingerprint{recordPath: *file}
	for name, hash := range record.Files {
		files[name] = fingerprint{Digest: hash, Mode: 0o644}
	}
	if m.Current == nil {
		return files, nil
	}
	for name, file := range m.Current.Files {
		if !shared(name) {
			continue
		}
		_, listed := files[name]
		if !listed || t.require(name, &file) == nil {
			files[name] = file
		}
	}
	return files, nil
}
