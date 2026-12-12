package workflow

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"
)

const (
	genesis     = "run.json"
	maxEvents   = 100_000
	maxDocument = 4 << 20
)

func Initialize(dir string, input Input) (string, error) {
	state, err := newState(input)
	if err != nil {
		return "", err
	}
	if err := os.Mkdir(dir, 0700); err != nil && !errors.Is(err, fs.ErrExist) {
		return "", err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	if err := publish(root, genesis, input); err != nil {
		if !errors.Is(err, fs.ErrExist) {
			return "", err
		}
		if _, err := load(root, state.Pin); err != nil {
			return "", err
		}
	}
	return state.Pin, nil
}

func Load(dir, pin string) (*State, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return load(root, pin)
}

func load(root *os.Root, pin string) (*State, error) {
	input, err := readDocument[Input](root.FS(), genesis)
	if err != nil {
		return nil, err
	}
	state, err := newState(input)
	if err != nil {
		return nil, err
	}
	if state.Pin != pin {
		return nil, errors.New("run genesis differs from the trusted pin")
	}
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		name := entry.Name()
		if name == genesis || strings.HasPrefix(name, ".pending-") {
			continue
		}
		if !entry.Type().IsRegular() {
			return nil, errors.New("unexpected nonregular run entry")
		}
		names = append(names, name)
	}
	slices.Sort(names)
	if len(names) > maxEvents {
		return nil, errors.New("event count exceeds workflow limit")
	}
	for index, name := range names {
		n := index + 1
		if name != eventName(n) {
			return nil, errors.New("run journal has missing or unexpected entry")
		}
		event, err := readDocument[Event](root.FS(), name)
		if err != nil {
			return nil, err
		}
		if event.Sequence != n {
			return nil, errors.New("journal entry sequence mismatch")
		}
		if err := state.record(event); err != nil {
			return nil, fmt.Errorf("event %d: %w", n, err)
		}
		if state.Sequence != n {
			return nil, errors.New("duplicate persisted event")
		}
	}
	return state, nil
}

func eventName(n int) string { return fmt.Sprintf("%08d.json", n) }

func Append(dir, pin string, event Event) (*State, error) {
	if event.Action == "dispatch" {
		return nil, errors.New("native dispatch must use the managed native-apply command")
	}
	return appendEvent(dir, pin, event, false)
}

func appendEvent(dir, pin string, event Event, requireFresh bool) (*State, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	if event.Action == "resolve" || event.Action == "applied" {
		unlock, err := lockNative(root, event.Finding)
		if err != nil {
			return nil, err
		}
		defer unlock()
	}
	state, err := load(root, pin)
	if err != nil {
		return nil, err
	}
	sequence := state.Sequence
	if err := state.record(event); err != nil {
		return nil, err
	}
	if sequence == state.Sequence {
		if requireFresh {
			return nil, errors.New("execution claim already recorded; reconcile the effect before retrying")
		}
		return state, nil
	}
	if state.Sequence > maxEvents {
		return nil, errors.New("event count exceeds workflow limit")
	}
	if err := publish(root, eventName(state.Sequence), event); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return nil, errors.New("event sequence advanced; reload and reconcile")
		}
		return nil, err
	}
	return state, nil
}

func readDocument[T any](root fs.FS, name string) (T, error) {
	data, err := readDocumentBytes(root, name, maxDocument)
	if err != nil {
		var zero T
		return zero, err
	}
	return Decode[T](data)
}

func readDocumentBytes(root fs.FS, name string, limit int) ([]byte, error) {
	switch dir := root.(type) {
	case interface {
		Lstat(string) (fs.FileInfo, error)
	}:
		info, err := dir.Lstat(name)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, errors.New("workflow records must be regular files")
		}
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > int64(limit) {
		return nil, errors.New("workflow document exceeds limit or is not regular")
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(limit)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, errors.New("workflow document exceeds limit")
	}
	return data, nil
}

// Publish stages the complete immutable file and uses a hard link as an
// atomic create-if-absent operation. The run resides on one local filesystem.
func publish(root *os.Root, name string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if len(data) > maxDocument {
		return errors.New("workflow document exceeds limit")
	}
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return err
	}
	temp := ".pending-" + hex.EncodeToString(random[:])
	f, err := root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer root.Remove(temp)
	_, writeErr := f.Write(data)
	syncErr := f.Sync()
	closeErr := f.Close()
	if err := errors.Join(writeErr, syncErr, closeErr); err != nil {
		return err
	}
	if err := root.Link(temp, name); err != nil {
		return err
	}
	dir, err := root.Open(".")
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}
