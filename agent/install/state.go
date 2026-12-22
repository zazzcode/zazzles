package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"reflect"
	"slices"
)

const (
	schemaVersion = 1
	stateDir      = ".zazzles/install-state"
	blobDir       = stateDir + "/blobs"
	manifestPath  = stateDir + "/manifest.json"
	pendingPath   = stateDir + "/pending.json"
	maxMetadata   = 2 << 20
	maxBundleFile = 256 << 20
)

var errOtherInstallation = errors.New("the committed framework files come from another installation; run install from a trusted Zazzles checkout first")

type manifest struct {
	Version  int      `json:"version"`
	Current  *release `json:"current"`
	Previous *release `json:"previous"`
}

type transaction struct {
	Before manifest `json:"before"`
	After  manifest `json:"after"`
	Keep   []string `json:"preserve,omitempty"`
	// Adopted holds the committed files that the record names. When set, it
	// owns the shared files in place of Before.
	Adopted map[string]fingerprint `json:"adopted,omitempty"`
}

func (m manifest) validate() error {
	if m.Version != schemaVersion || m.Current == nil && m.Previous != nil {
		return fmt.Errorf("invalid installer state version or release history")
	}
	return errors.Join(m.Current.validate(), m.Previous.validate())
}

func (tx transaction) validate() error {
	if err := errors.Join(tx.Before.validate(), tx.After.validate()); err != nil {
		return err
	}
	for name, file := range tx.Adopted {
		if mode, _, err := managedFile(name); err != nil || !shared(name) || file.Mode != mode || !knownDigest(file.Digest) {
			return fmt.Errorf("cannot adopt path %q", name)
		}
	}
	if len(tx.Keep) > 0 && tx.After.Current != nil {
		return fmt.Errorf("invalid preserved paths in transaction")
	}
	for _, name := range tx.Keep {
		if !slices.Contains(tx.paths(), name) {
			return fmt.Errorf("cannot preserve unmanaged path %s", name)
		}
	}
	return nil
}

func (t target) loadManifest() (manifest, error) {
	var m manifest
	err := t.loadJSON(manifestPath, 0o600, &m)
	if errors.Is(err, fs.ErrNotExist) {
		return manifest{Version: schemaVersion}, nil
	}
	if err != nil {
		return m, err
	}
	return m, m.validate()
}

func (t target) pending() (*transaction, error) {
	var tx transaction
	err := t.loadJSON(pendingPath, 0o600, &tx)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &tx, tx.validate()
}

func (t target) loadJSON(name string, mode fs.FileMode, value any) error {
	body, err := t.read(name, mode, maxMetadata)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return fmt.Errorf("decode %s: %w", name, err)
	}
	// The installer always writes canonical JSON. Refuse duplicate fields and
	// variants that would let an ambiguous ownership record pass validation.
	canonical, err := encodeState(value)
	if err != nil {
		return err
	}
	if !bytes.Equal(body, canonical) {
		return fmt.Errorf("%s is not a canonical installer record", name)
	}
	return nil
}

func encodeState(value any) ([]byte, error) {
	body, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(body, '\n'), nil
}

func (t target) saveJSON(name string, value any) error {
	body, err := encodeState(value)
	if err != nil {
		return err
	}
	if len(body) > maxMetadata {
		return fmt.Errorf("%s exceeds the supported size", name)
	}
	current, err := t.fingerprint(name)
	if err != nil {
		return err
	}
	if current != nil && (name == pendingPath || current.Mode != 0o600) {
		return fmt.Errorf("unexpected installer record at %s", name)
	}
	return t.replace(name, current, body, 0o600)
}

func ownedFile(release *release, name string) *fingerprint {
	if release == nil {
		return nil
	}
	value, ok := release.Files[name]
	if !ok {
		return nil
	}
	return &value
}

// owned returns the file that the installer may replace or remove at name.
func (tx transaction) owned(name string) *fingerprint {
	if tx.Adopted == nil || !shared(name) {
		return ownedFile(tx.Before.Current, name)
	}
	file, ok := tx.Adopted[name]
	if !ok {
		return nil
	}
	return &file
}

func (tx transaction) changed() bool {
	return tx.Adopted != nil || !reflect.DeepEqual(tx.Before, tx.After)
}

func (tx transaction) paths() []string {
	files := maps.Clone(tx.Adopted)
	if files == nil {
		files = make(map[string]fingerprint)
	}
	if tx.Before.Current != nil {
		maps.Copy(files, tx.Before.Current.Files)
	}
	if tx.After.Current != nil {
		maps.Copy(files, tx.After.Current.Files)
	}
	return slices.Sorted(maps.Keys(files))
}

func (tx transaction) say(w io.Writer, prefix string) {
	if tx.Adopted != nil {
		fmt.Fprintf(w, "%sadopt %d committed files listed in %s\n", prefix, len(tx.Adopted), recordPath)
	}
	for _, name := range tx.paths() {
		before, after := tx.owned(name), ownedFile(tx.After.Current, name)
		switch {
		case slices.Contains(tx.Keep, name):
			fmt.Fprintf(w, "%spreserve %s\n", prefix, name)
		case equalFile(before, after):
		case before == nil:
			fmt.Fprintf(w, "%sadd %s\n", prefix, name)
		case after == nil:
			fmt.Fprintf(w, "%sremove %s\n", prefix, name)
		default:
			fmt.Fprintf(w, "%supdate %s\n", prefix, name)
		}
	}
}

func (t target) prepare(action string, m manifest, b bundle) (transaction, error) {
	adopted, err := t.adopted(m)
	if err != nil {
		return transaction{}, err
	}
	tx := transaction{Before: m, After: m, Adopted: adopted}
	switch action {
	case "install":
		if m.Current == nil || m.Current.ID != b.release.ID {
			tx.After.Current, tx.After.Previous = b.release, m.Current
		}
	case "rollback":
		if m.Previous == nil {
			return tx, fmt.Errorf("no previous managed bundle to restore")
		}
		if adopted != nil {
			return tx, errOtherInstallation
		}
		tx.After.Current, tx.After.Previous = m.Previous, m.Current
	case "remove":
		tx.After.Current, tx.After.Previous = nil, nil
	}
	if action != "remove" {
		if err := errors.Join(t.verifyArchive(m.Current), t.verifyArchive(m.Previous)); err != nil {
			return tx, err
		}
	}
	conflicts := t.conflicts(tx)
	if action == "remove" {
		tx.Keep = slices.Sorted(maps.Keys(conflicts))
		return tx, nil
	}
	if len(conflicts) == 0 {
		return tx, nil
	}
	advice := "Keep your edits elsewhere and restore these files"
	if m.Current == nil && adopted == nil {
		advice = "The framework may be committed here without " + recordPath
	}
	return tx, fmt.Errorf("%d managed paths conflict and none was replaced. %s; see docs/agent/installing.md in Zazzles.\n%w",
		len(conflicts), advice, joinConflicts(conflicts))
}

// conflicts checks every path before the first write, so that one refusal
// names all of them.
func (t target) conflicts(tx transaction) map[string]error {
	found := make(map[string]error)
	for _, name := range tx.paths() {
		if err := t.require(name, tx.owned(name)); err != nil {
			found[name] = err
		}
	}
	return found
}

func joinConflicts(conflicts map[string]error) error {
	var all []error
	for _, name := range slices.Sorted(maps.Keys(conflicts)) {
		all = append(all, conflicts[name])
	}
	return errors.Join(all...)
}

func (t target) stageBlobs(b bundle) error {
	for _, hash := range slices.Sorted(maps.Keys(b.blobs)) {
		contents := b.blobs[hash]
		if len(contents) > maxBundleFile {
			return fmt.Errorf("bundle file %s exceeds the supported size", hash)
		}
		name := blobDir + "/" + hash
		expected := fingerprint{Digest: hash, Mode: 0o600}
		file, err := t.fingerprint(name)
		if err != nil {
			return err
		}
		if file == nil {
			if err := t.replace(name, nil, contents, 0o600); err != nil {
				return err
			}
		} else if *file != expected {
			return fmt.Errorf("altered rollback archive at %s", name)
		}
	}
	return nil
}

func (t target) verifyArchive(b *release) error {
	if b == nil {
		return nil
	}
	for _, name := range slices.Sorted(maps.Keys(b.Files)) {
		want := fingerprint{Digest: b.Files[name].Digest, Mode: 0o600}
		if err := t.require(blobDir+"/"+want.Digest, &want); err != nil {
			return fmt.Errorf("cannot verify archived %s: %w", name, err)
		}
	}
	return nil
}

type fileChange struct {
	path   string
	before *fingerprint
	after  *fingerprint
}

func (t target) changes(tx transaction, recovering bool) ([]fileChange, error) {
	var changes []fileChange
	for _, name := range tx.paths() {
		if slices.Contains(tx.Keep, name) {
			continue
		}
		before, after := tx.owned(name), ownedFile(tx.After.Current, name)
		found, err := t.fingerprint(name)
		if err != nil {
			return nil, err
		}
		if recovering && equalFile(found, after) {
			continue
		}
		if !equalFile(found, before) {
			return nil, fmt.Errorf("%s changed during installation; preserve the edit and restore the expected file before retrying", name)
		}
		if !equalFile(before, after) {
			changes = append(changes, fileChange{name, before, after})
		}
	}
	return changes, nil
}

func (t target) begin(tx transaction, b bundle) error {
	check, err := t.loadManifest()
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(check, tx.Before) {
		return fmt.Errorf("installation changed concurrently; retry the operation")
	}
	if _, err := t.changes(tx, false); err != nil {
		return err
	}
	if err := t.stageBlobs(b); err != nil {
		return err
	}
	if err := t.verifyArchive(tx.After.Current); err != nil {
		return err
	}
	return t.saveJSON(pendingPath, tx)
}

func (t target) complete(tx transaction) error {
	check, err := t.loadManifest()
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(check, tx.Before) && !reflect.DeepEqual(check, tx.After) {
		return fmt.Errorf("pending installer transaction conflicts with current ownership")
	}
	changes, err := t.changes(tx, true)
	if err != nil {
		return err
	}
	if err := t.verifyArchive(tx.After.Current); err != nil {
		return err
	}
	for _, change := range changes {
		if err := t.apply(change); err != nil {
			return err
		}
	}
	if err := t.saveJSON(manifestPath, tx.After); err != nil {
		return err
	}
	record, err := encodeState(tx)
	if err != nil {
		return err
	}
	if err := t.remove(pendingPath, &fingerprint{Digest: digest(record), Mode: 0o600}); err != nil {
		return err
	}
	t.pruneArchives(tx)
	return nil
}

func (t target) apply(change fileChange) error {
	if change.after == nil {
		return t.remove(change.path, change.before)
	}
	body, err := t.read(blobDir+"/"+change.after.Digest, 0o600, maxBundleFile)
	if err != nil {
		return err
	}
	if digest(body) != change.after.Digest {
		return fmt.Errorf("archived contents changed for %s", change.path)
	}
	return t.replace(change.path, change.before, body, change.after.Mode)
}

func archiveDigests(m manifest) map[string]bool {
	digests := make(map[string]bool)
	for _, release := range []*release{m.Current, m.Previous} {
		if release != nil {
			for _, file := range release.Files {
				digests[file.Digest] = true
			}
		}
	}
	return digests
}

func (t target) pruneArchives(tx transaction) {
	keep := archiveDigests(tx.After)
	for _, hash := range slices.Sorted(maps.Keys(archiveDigests(tx.Before))) {
		if !keep[hash] {
			// Archive cleanup is best-effort. Leave any unexpected bytes alone.
			_ = t.remove(blobDir+"/"+hash, &fingerprint{Digest: hash, Mode: 0o600})
		}
	}
}
