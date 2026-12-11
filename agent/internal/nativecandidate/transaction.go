//go:build darwin || linux

package nativecandidate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

type replacementJournal struct {
	ItemHash string   `json:"item_sha256"`
	Modes    []uint32 `json:"modes"`
	Stage    string   `json:"stage"`
}

// applyReplacementTransaction operates on an independently verified exact patch.
// The caller supplies the private transaction directory for the verified Git
// worktree and parent. A terminal receipt makes retries of that item idempotent.
func applyReplacementTransaction(ctx context.Context, target *os.Root, state, itemHash string, item Item, replacements map[string][]byte, verifyTree func(bool) error, afterWrite func(int) error) error {
	if !hasDigest(itemHash, "") || item.checkChanges() != nil || len(item.Changes) == 0 || len(item.Changes) != len(replacements) {
		return errors.New("invalid transaction identity or replacement inventory")
	}
	meta, err := os.OpenRoot(state)
	if err != nil {
		return err
	}
	defer meta.Close()
	lock, err := meta.OpenFile("lock", os.O_CREATE|os.O_EXCL|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if errors.Is(err, os.ErrExist) {
		lock, err = meta.OpenFile("lock", os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	}
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := acquireReplacementLock(ctx, lock); err != nil {
		return err
	}
	_, completed := meta.Lstat("complete")
	_, active := meta.Lstat("active")
	for _, statErr := range []error{completed, active} {
		if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
			return statErr
		}
	}
	if verifyTree != nil {
		if err := verifyTree(active == nil || completed == nil); err != nil {
			return err
		}
	}
	if completed == nil {
		return checkCompletedReplacement(target, meta, itemHash, item)
	}

	originals, journal, err := prepareReplacementJournal(target, meta, state, itemHash, item, replacements)
	if err != nil {
		return err
	}
	staged, modes := journal.Stage, journal.Modes
	if err := recoverReplacementStage(target, staged, len(item.Changes)); err != nil {
		return err
	}
	if err := stageReplacementFiles(target, staged, item.Changes, replacements, modes); err != nil {
		return err
	}
	defer cleanReplacementStage(target, staged, len(item.Changes))
	abort := func(cause error) error {
		if err := rollbackReplacements(target, staged, item, originals, modes); err != nil {
			return errors.Join(cause, err)
		}
		if err := verifyTransactionImages(target, item, true, false); err != nil {
			return errors.Join(cause, err)
		}
		if err := meta.RemoveAll("active"); err != nil {
			return errors.Join(cause, err)
		}
		return errors.Join(cause, syncDir(meta, "."))
	}
	for i, change := range item.Changes {
		if err := ctx.Err(); err != nil {
			return abort(err)
		}
		previous, err := readAt(target, change.Path, maxFileBytes)
		if err != nil {
			return abort(err)
		}
		switch digest(previous) {
		case change.After:
			// Already installed by an interrupted instance of this item.
			continue
		case change.Before:
		default:
			return abort(errors.New("preimage changed during transaction"))
		}
		err = installReplacement(target, filepath.Join(staged, fmt.Sprint(i)), change.Path)
		if err == nil && afterWrite != nil {
			err = afterWrite(i + 1)
		}
		if err != nil {
			return abort(err)
		}
	}
	if err := verifyTransactionImages(target, item, false, true); err != nil {
		return abort(err)
	}
	if verifyTree != nil {
		if err := verifyTree(true); err != nil {
			return abort(err)
		}
	}
	if err := meta.Rename("active", "complete"); err != nil {
		return abort(err)
	}
	return syncDir(meta, ".")
}

func acquireReplacementLock(ctx context.Context, lock *os.File) error {
	tick := time.NewTicker(25 * time.Millisecond)
	defer tick.Stop()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil || !errors.Is(err, syscall.EWOULDBLOCK) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
}

func readJournal(meta *os.Root, name, itemHash string, changes []Change) (replacementJournal, error) {
	var journal replacementJournal
	data, err := readAt(meta, name+"/item.json", documentLimit)
	if err != nil || decodeDocument(bytes.NewReader(data), &journal) != nil ||
		journal.ItemHash != itemHash || len(journal.Modes) != len(changes) || !validStageName(journal.Stage) {
		return replacementJournal{}, errors.New("transaction journal does not identify the approved item")
	}
	for _, mode := range journal.Modes {
		if mode > 0777 {
			return replacementJournal{}, errors.New("invalid replacement mode")
		}
	}
	return journal, nil
}

func checkCompletedReplacement(target, meta *os.Root, hash string, item Item) error {
	journal, err := readJournal(meta, "complete", hash, item.Changes)
	if err != nil {
		return err
	}
	if err := verifyTransactionImages(target, item, false, true); err != nil {
		return err
	}
	return recoverReplacementStage(target, journal.Stage, len(item.Changes))
}

// verifyTransactionImages proves that every input still has the approved hash.
// A recovering item may have installed some of its own exact postimages.
func verifyTransactionImages(target *os.Root, item Item, allowBefore, allowAfter bool) error {
	post := make(map[string]string, len(item.Changes))
	for _, change := range item.Changes {
		post[change.Path] = change.After
	}
	remaining := int64(maxTrialArchiveBytes)
	for _, input := range item.Inputs {
		data, err := readAt(target, input.Path, min(remaining, maxFileBytes))
		if err != nil {
			return err
		}
		remaining -= int64(len(data))
		hash := digest(data)
		after, changed := post[input.Path]
		switch {
		case !changed && hash == input.SHA256:
		case changed && ((allowBefore && hash == input.SHA256) || (allowAfter && hash == after)):
		default:
			return errors.New("target inventory has a conflicting input")
		}
	}
	return nil
}

func prepareReplacementJournal(target, meta *os.Root, state, hash string, item Item, bytesAfter map[string][]byte) ([][]byte, replacementJournal, error) {
	budget := maxTrialArchiveBytes
	for _, c := range item.Changes {
		data, ok := bytesAfter[c.Path]
		budget -= len(data)
		if !ok || budget < 0 || len(data) > maxFileBytes || digest(data) != c.After {
			return nil, replacementJournal{}, errors.New("replacement differs from approved postimage")
		}
	}
	if _, err := meta.Lstat("active"); err == nil {
		journal, err := readJournal(meta, "active", hash, item.Changes)
		if err != nil {
			return nil, replacementJournal{}, err
		}
		if err := verifyTransactionImages(target, item, true, true); err != nil {
			return nil, replacementJournal{}, err
		}
		prior := make([][]byte, 0, len(item.Changes))
		for i, change := range item.Changes {
			data, err := readAt(meta, fmt.Sprintf("active/%d", i), min(int64(budget), maxFileBytes))
			if err != nil || digest(data) != change.Before {
				return nil, replacementJournal{}, errors.New("original differs from transaction journal")
			}
			budget -= len(data)
			prior = append(prior, data)
		}
		return prior, journal, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, replacementJournal{}, err
	}
	if err := verifyTransactionImages(target, item, true, false); err != nil {
		return nil, replacementJournal{}, err
	}
	work, err := os.MkdirTemp(state, ".prepare-")
	if err != nil {
		return nil, replacementJournal{}, err
	}
	defer os.RemoveAll(work)
	prior := make([][]byte, 0, len(item.Changes))
	journal := replacementJournal{
		ItemHash: hash, Modes: make([]uint32, 0, len(item.Changes)),
		Stage: ".zazzles-native-" + filepath.Base(work),
	}
	for i, change := range item.Changes {
		file, err := openRegular(target, change.Path)
		if err != nil {
			return nil, replacementJournal{}, err
		}
		info, statErr := file.Stat()
		file.Close()
		data, err := readAt(target, change.Path, min(int64(budget), maxFileBytes))
		if statErr != nil || err != nil || digest(data) != change.Before || info.Mode()&(os.ModeSetuid|os.ModeSetgid|os.ModeSticky) != 0 {
			return nil, replacementJournal{}, errors.New("invalid original during journal preparation")
		}
		budget -= len(data)
		if err := writePrivate(work, fmt.Sprint(i), data); err != nil {
			return nil, replacementJournal{}, err
		}
		prior = append(prior, data)
		journal.Modes = append(journal.Modes, uint32(info.Mode().Perm()))
	}
	data, err := json.Marshal(journal)
	if err != nil {
		return nil, replacementJournal{}, err
	}
	if err := writePrivate(work, "item.json", data); err != nil {
		return nil, replacementJournal{}, err
	}
	if err := syncDir(meta, filepath.Base(work)); err != nil {
		return nil, replacementJournal{}, err
	}
	if err := meta.Rename(filepath.Base(work), "active"); err != nil {
		return nil, replacementJournal{}, err
	}
	return prior, journal, syncDir(meta, ".")
}
