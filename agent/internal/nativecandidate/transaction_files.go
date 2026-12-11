//go:build darwin || linux

package nativecandidate

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
)

func syncDir(root *os.Root, name string) error {
	f, err := root.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}

var stageName = regexp.MustCompile(`^\.zazzles-native-\.prepare-[0-9]+$`)

func validStageName(name string) bool { return stageName.MatchString(name) }

func recoverReplacementStage(target *os.Root, staged string, count int) error {
	info, err := target.Lstat(staged)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil || !info.IsDir() || info.Mode().Perm() != 0700 {
		return errors.New("interrupted transaction has an unsafe staging directory")
	}
	directory, err := target.Open(staged)
	if err != nil {
		return err
	}
	defer directory.Close()
	entries, err := directory.ReadDir(2*count + 1)
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	names := make(map[string]bool, 2*count)
	for i := range count {
		names[fmt.Sprint(i)] = true
		names[fmt.Sprintf("restore-%d", i)] = true
	}
	for _, entry := range entries {
		if !names[entry.Name()] || !entry.Type().IsRegular() {
			return errors.New("interrupted transaction has unexpected staged files")
		}
	}
	for _, entry := range entries {
		if err := target.Remove(filepath.Join(staged, entry.Name())); err != nil {
			return err
		}
	}
	return target.Remove(staged)
}

func cleanReplacementStage(target *os.Root, staged string, count int) {
	_ = recoverReplacementStage(target, staged, count)
}

func stageReplacementFiles(target *os.Root, staged string, changes []Change, replacements map[string][]byte, modes []uint32) error {
	if err := target.Mkdir(staged, 0700); err != nil {
		return err
	}
	for i, change := range changes {
		slot := filepath.Join(staged, fmt.Sprint(i))
		if err := writeStageFile(target, slot, replacements[change.Path], modes[i]); err != nil {
			cleanReplacementStage(target, staged, i+1)
			return err
		}
		data, err := readAt(target, slot, maxFileBytes)
		if err != nil || digest(data) != change.After {
			cleanReplacementStage(target, staged, i+1)
			return errors.New("staged patch differs from approved postimage")
		}
	}
	return syncDir(target, staged)
}

func writeStageFile(target *os.Root, path string, data []byte, mode uint32) error {
	f, err := target.OpenFile(path, os.O_EXCL|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(data)
	return errors.Join(writeErr, f.Chmod(os.FileMode(mode)), f.Sync(), f.Close())
}

func installReplacement(target *os.Root, from, to string) error {
	if err := target.Rename(from, to); err != nil {
		return err
	}
	return syncDir(target, filepath.Dir(to))
}

func rollbackReplacements(target *os.Root, staged string, item Item, originals [][]byte, modes []uint32) error {
	if err := verifyTransactionImages(target, item, true, true); err != nil {
		return err
	}
	var failures []error
	for i, change := range item.Changes {
		data, err := readAt(target, change.Path, maxFileBytes)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		if digest(data) == change.Before {
			continue
		}
		if digest(data) != change.After {
			failures = append(failures, errors.New("rollback found a conflicting edit"))
			continue
		}
		slot := filepath.Join(staged, fmt.Sprintf("restore-%d", i))
		if err := writeStageFile(target, slot, originals[i], modes[i]); err != nil {
			failures = append(failures, err)
			continue
		}
		failures = append(failures, installReplacement(target, slot, change.Path))
	}
	return errors.Join(failures...)
}
