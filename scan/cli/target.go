package cli

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

type targetObservation struct {
	analysis.TargetState
	index map[string]targetIndexEntry
}

type targetIndexEntry struct {
	mode string
	oid  string
}

func observeTarget(root string) targetObservation {
	state := targetObservation{TargetState: analysis.TargetState{Worktree: "unknown"}}
	metadataPath := filepath.Join(root, ".git")
	fi, err := os.Lstat(metadataPath)
	if err != nil || !fi.IsDir() {
		return targetUnknown(state)
	}
	metadata, err := os.OpenRoot(metadataPath)
	if err != nil {
		return targetUnknown(state)
	}
	defer metadata.Close()
	opened, err := metadata.Stat(".")
	if err != nil || !os.SameFile(fi, opened) {
		return targetUnknown(state)
	}
	revision, ok := readTargetRevision(metadata)
	if !ok {
		return targetUnknown(state)
	}
	format := "sha1"
	if len(revision) == sha256.Size*2 {
		format = "sha256"
	}
	state.Revision, state.ObjectFormat = &revision, &format
	tree, index, ok := observeTargetGit(root, metadata, revision, format)
	if tree != "" {
		state.Tree = &tree
	}
	if !ok {
		return targetUnknown(state)
	}
	state.index = index
	if stagedTargetTree(index, format) != tree {
		state.Worktree = "dirty"
	}
	return state
}

func targetUnknown(state targetObservation) targetObservation {
	state.Limits = []string{"git_observation_unavailable"}
	return state
}

func readTargetRevision(git *os.Root) (string, bool) {
	raw, err := readTargetMetadata(git, "HEAD")
	if err != nil {
		return "", false
	}
	head := strings.TrimSuffix(string(raw), "\n")
	ref, sym := strings.CutPrefix(head, "ref: ")
	if !sym {
		return head, targetObjectID(head)
	}
	if !strings.HasPrefix(ref, "refs/heads/") || !analysis.SafeInputPath(ref) ||
		strings.ContainsAny(ref, " \t\r\n") {
		return "", false
	}
	raw, err = readTargetMetadata(git, ref)
	if err == nil {
		value := strings.TrimSuffix(string(raw), "\n")
		return value, targetObjectID(value)
	}
	if !os.IsNotExist(err) {
		return "", false
	}
	packed, err := readTargetMetadata(git, "packed-refs")
	if err != nil {
		return "", false
	}
	var revision string
	for _, line := range strings.Split(string(packed), "\n") {
		if oid, name, found := strings.Cut(line, " "); found && name == ref {
			if revision != "" || !targetObjectID(oid) {
				return "", false
			}
			revision = oid
		}
	}
	return revision, revision != ""
}

// Read the verified loose or whole packed commit directly. The Git subprocess handles only a
// checked copy of index bytes inside a private repository. It never opens the
// target's configuration, object database, refs, hooks, alternates or worktree.
func observeTargetGit(root string, metadata *os.Root, revision, format string) (string, map[string]targetIndexEntry, bool) {
	tree, ok := readTargetTree(metadata, revision, format)
	if !ok {
		return "", nil, false
	}
	indexBytes, err := readTargetMetadata(metadata, "index")
	if err != nil || !validTargetIndexChecksum(indexBytes, format) {
		return tree, nil, false
	}
	git, err := exec.LookPath("git")
	if err != nil {
		return tree, nil, false
	}
	git, err = filepath.EvalSymlinks(git)
	if err != nil || !filepath.IsAbs(git) {
		return tree, nil, false
	}
	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return tree, nil, false
	}
	realRoot, err := filepath.EvalSymlinks(absoluteRoot)
	if err != nil || targetInside(realRoot, git) {
		return tree, nil, false
	}
	tempBase, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil || !filepath.IsAbs(tempBase) || targetInside(realRoot, tempBase) {
		return tree, nil, false
	}
	temp, err := os.MkdirTemp(tempBase, "scan-git-")
	if err != nil {
		return tree, nil, false
	}
	defer os.RemoveAll(temp)
	if err := prepareTargetGit(temp, revision, format, indexBytes); err != nil {
		return tree, nil, false
	}
	rawIndex, err := targetGitCommand(git, temp, "ls-files", "--cached", "--stage", "-z")
	if err != nil {
		return tree, nil, false
	}
	index, ok := parseTargetIndex(rawIndex, len(revision))
	indexAfter, err := readTargetMetadata(metadata, "index")
	headAfter, headOK := readTargetRevision(metadata)
	if err != nil || !bytes.Equal(indexBytes, indexAfter) || !headOK || headAfter != revision {
		return tree, nil, false
	}
	return tree, index, ok
}

// targetInside treats an unverified path as unsafe. Callers pass resolved
// paths, but their spelling can still differ on a case-insensitive volume.
func targetInside(root, filename string) bool {
	if !filepath.IsAbs(root) || !filepath.IsAbs(filename) {
		return true
	}
	target, err := os.Stat(root)
	if err != nil || !target.IsDir() {
		return true
	}
	for name := filename; ; name = filepath.Dir(name) {
		info, err := os.Stat(name)
		if err != nil || os.SameFile(target, info) {
			return true
		}
		if filepath.Dir(name) == name {
			return false
		}
	}
}

func validTargetIndexChecksum(data []byte, format string) bool {
	h := targetGitHash(format)
	tail := len(data) - h.Size()
	if tail < 12 || !bytes.HasPrefix(data, []byte("DIRC")) {
		return false
	}
	h.Write(data[:tail])
	return bytes.Equal(h.Sum(nil), data[tail:])
}

func prepareTargetGit(temp, revision, format string, index []byte) error {
	config := "[core]\nrepositoryformatversion=0\nbare=true\n"
	if format == "sha256" {
		config = "[core]\nrepositoryformatversion=1\nbare=true\n[extensions]\nobjectformat=sha256\n"
	}
	for name, data := range map[string][]byte{
		"HEAD": []byte(revision + "\n"), "index": index, "config": []byte(config),
	} {
		if err := os.WriteFile(filepath.Join(temp, name), data, 0600); err != nil {
			return err
		}
	}
	for _, dir := range []string{"objects", "refs"} {
		if err := os.Mkdir(filepath.Join(temp, dir), 0700); err != nil {
			return err
		}
	}
	return nil
}

// safeTargetMetadataDirectory requires every component of dir to be a real
// directory, so no metadata read follows a link inside the Git directory.
func safeTargetMetadataDirectory(root *os.Root, dir string) error {
	if dir == "." {
		return nil
	}
	var prefix string
	for _, part := range strings.Split(filepath.FromSlash(dir), string(filepath.Separator)) {
		prefix = filepath.Join(prefix, part)
		info, err := root.Lstat(prefix)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("unsafe Git metadata directory")
		}
	}
	return nil
}

func readTargetMetadata(root *os.Root, name string) ([]byte, error) {
	if err := safeTargetMetadataDirectory(root, filepath.Dir(name)); err != nil {
		return nil, err
	}
	before, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !before.Mode().IsRegular() || before.Size() > targetFileMaxBytes {
		return nil, fmt.Errorf("unsafe or oversized Git metadata")
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !analysis.SameInputFile(before, opened) {
		return nil, fmt.Errorf("Git metadata identity changed")
	}
	data, err := io.ReadAll(io.LimitReader(file, targetFileMaxBytes+1))
	if err != nil {
		return nil, err
	}
	after, err := root.Lstat(name)
	if err != nil || !analysis.SameInputFile(before, after) || int64(len(data)) != before.Size() {
		return nil, fmt.Errorf("Git metadata changed during read")
	}
	return data, nil
}

func targetGitCommand(git, dir string, args ...string) ([]byte, error) {
	args = append([]string{"--no-pager", "--no-optional-locks", "--no-replace-objects", "--git-dir", dir, "-c", "core.fsmonitor=false", "-c", "core.hooksPath=" + os.DevNull}, args...)
	cmd := exec.Command(git, args...)
	cmd.Dir = dir
	cmd.Env = []string{
		"PATH=" + filepath.Dir(git), "HOME=" + dir, "LC_ALL=C",
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_SYSTEM=" + os.DevNull, "GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_NO_LAZY_FETCH=1", "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0", "GIT_ALLOW_PROTOCOL=",
	}
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(pipe, targetFileMaxBytes+1))
	if err != nil || len(data) > targetFileMaxBytes {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return nil, fmt.Errorf("Git metadata command exceeded its read limit")
	}
	return data, cmd.Wait()
}

func targetObjectID(value string) bool {
	if len(value) != sha1.Size*2 && len(value) != sha256.Size*2 {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil && strings.ToLower(value) == value
}

func parseTargetIndex(data []byte, oidSize int) (map[string]targetIndexEntry, bool) {
	var index = map[string]targetIndexEntry{}
	for len(data) > 0 {
		line, rest, terminated := bytes.Cut(data, []byte{0})
		header, name, split := bytes.Cut(line, []byte{'\t'})
		words := strings.Split(string(header), " ")
		if !terminated || !split || len(words) != 3 || len(words[1]) != oidSize ||
			!targetObjectID(words[1]) || words[2] != "0" || !analysis.SafeInputPath(string(name)) {
			return nil, false
		}
		switch words[0] {
		case "100644", "100755", "120000", "160000":
		default:
			return nil, false
		}
		if _, exists := index[string(name)]; exists {
			return nil, false
		}
		index[string(name)] = targetIndexEntry{mode: words[0], oid: words[1]}
		data = rest
	}
	return index, true
}

// Hash staged tree metadata without invoking write-tree (which updates the
// index) or asking Git to inspect any working-tree paths.
func stagedTargetTree(index map[string]targetIndexEntry, format string) string {
	directories := map[string]map[string]targetIndexEntry{"": {}}
	for name, entry := range index {
		dir, base := targetSplitPath(name)
		for {
			if directories[dir] == nil {
				directories[dir] = map[string]targetIndexEntry{}
			}
			directories[dir][base] = entry
			if dir == "" {
				break
			}
			dir, base = targetSplitPath(dir)
			entry = targetIndexEntry{mode: "40000"}
		}
	}
	var names []string
	for name := range directories {
		names = append(names, name)
	}
	slices.SortFunc(names, func(a, b string) int { return len(b) - len(a) })
	for _, dir := range names {
		entries := directories[dir]
		var names []string
		for name, e := range entries {
			if e.mode == "40000" {
				name += "/"
			}
			names = append(names, name)
		}
		slices.Sort(names)
		var body bytes.Buffer
		for _, name := range names {
			base := strings.TrimSuffix(name, "/")
			e := entries[base]
			oid, _ := hex.DecodeString(e.oid)
			fmt.Fprintf(&body, "%s %s%c", e.mode, base, byte(0))
			body.Write(oid)
		}
		digest := targetGitHash(format)
		fmt.Fprintf(digest, "tree %d%c", body.Len(), byte(0))
		digest.Write(body.Bytes())
		oid := hex.EncodeToString(digest.Sum(nil))
		if dir == "" {
			return oid
		}
		parent, name := targetSplitPath(dir)
		directories[parent][name] = targetIndexEntry{mode: "40000", oid: oid}
	}
	return ""
}

func targetSplitPath(name string) (string, string) {
	i := strings.LastIndexByte(name, '/')
	if i == -1 {
		return "", name
	}
	return name[:i], name[i+1:]
}

func targetGitHash(format string) hash.Hash {
	if format == "sha256" {
		return sha256.New()
	}
	return sha1.New()
}

func targetValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func targetMetadataChanged(before, after targetObservation) bool {
	for _, pair := range [][2]*string{{before.Revision, after.Revision}, {before.Tree, after.Tree}, {before.ObjectFormat, after.ObjectFormat}} {
		if targetValue(pair[0]) != targetValue(pair[1]) {
			return true
		}
	}
	return before.index != nil && after.index != nil && !maps.Equal(before.index, after.index)
}

// Tree identity reads are bounded per file and in aggregate to cap the extra
// read work. Beyond a bound nothing is read and the worktree stays
// unrecorded. Each read adds one observation to the receipt, so a very large
// analyzed tree can still reach the manifest size ceiling.
const (
	// targetFileMaxBytes is the most that is read of one file, one Git object or
	// the output of one Git command.
	targetFileMaxBytes     = 16 << 20
	targetIdentityMaxFiles = 20_000
	targetIdentityMaxBytes = 512 << 20
)

// A clean tree needs the bytes and mode of every tracked regular file. Read
// the ones analysis did not consume, such as documentation and assets, so the
// receipt can compare them with the index. The caller reads them before the
// final target observation, so a later Git change still shows as changed.
// Excluded paths and files outside the observed walk are never opened.
func recordTrackedFiles(root string, target targetObservation, recorder *analysis.InputRecorder) {
	if recorder == nil || target.index == nil {
		return
	}
	blobs, walk := recorder.GitBlobIDs(), recorder.WalkPaths()
	excluded := map[string]bool{}
	for _, observation := range recorder.Snapshot().Inputs {
		if observation.State == "excluded" {
			excluded[observation.Path] = true
		}
	}
	var paths []string
	var total int64
	for _, name := range slices.Sorted(maps.Keys(target.index)) {
		entry := target.index[name]
		if entry.mode != "100644" && entry.mode != "100755" || walk[name] != "file" || excluded[name] ||
			slices.ContainsFunc(blobs[name], func(id analysis.GitBlobID) bool { return id.Mode != "" }) {
			continue
		}
		path := filepath.Join(root, filepath.FromSlash(name))
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() > targetFileMaxBytes {
			continue
		}
		total += info.Size()
		paths = append(paths, path)
	}
	if len(paths) > targetIdentityMaxFiles || total > targetIdentityMaxBytes {
		return
	}
	for _, path := range paths {
		_, _ = recorder.ReadFileLimit(path, "tree_identity", targetFileMaxBytes)
	}
}

func finalizeTarget(before, after targetObservation, recorder *analysis.InputRecorder, observed analysis.InputSet, entry string) analysis.TargetState {
	state := after.TargetState
	if targetMetadataChanged(before, after) || slices.Contains(observed.Limits, "input_changed") {
		state.Worktree = "changed"
		state.Limits = append(state.Limits, "git_target_changed")
		return state
	}
	if before.Worktree == "dirty" || after.Worktree == "dirty" {
		state.Worktree = "dirty"
		state.Limits = append(state.Limits, "uncommitted_worktree")
		return state
	}
	if recorder == nil || before.index == nil || after.index == nil {
		state.Limits = append(state.Limits, "worktree_unrecorded")
		return state
	}
	dirty, complete, changed := compareTargetInputs(after, recorder, observed, entry)
	switch {
	case changed:
		state.Worktree = "changed"
		state.Limits = append(state.Limits, "git_target_changed")
	case dirty:
		state.Worktree = "dirty"
		state.Limits = append(state.Limits, "uncommitted_worktree")
	case complete:
		state.Worktree = "clean"
	default:
		state.Limits = append(state.Limits, "worktree_unrecorded")
	}
	return state
}

func compareTargetInputs(target targetObservation, recorder *analysis.InputRecorder, observed analysis.InputSet, entry string) (dirty, complete, changed bool) {
	blobs, walk := recorder.GitBlobIDs(), recorder.WalkPaths()
	// A path can be fully read while its registrations are excluded.
	scopeOnly := len(observed.Limits) == 1 && observed.Limits[0] == "entry_inventory_unrecorded" &&
		analysis.CompleteRegistrationInputReads(entry, observed.Inputs)
	complete = observed.RootChildren != nil && (len(observed.Limits) == 0 || scopeOnly)
	directories := map[string]bool{"": observed.RootChildren != nil}
	for _, event := range observed.Inputs {
		if event.State == "excluded" && targetValue(event.Reason) == "skipped_directory" &&
			event.Path != ".git" {
			complete = false
		}
		if event.Children != nil && event.State == "read" {
			directories[event.Path] = true
		}
	}
	for name, kind := range walk {
		if name == ".git" || strings.HasPrefix(name, ".git/") || kind == "directory" {
			continue
		}
		if _, tracked := target.index[name]; !tracked {
			dirty = true
		}
	}
	for name := range blobs {
		if _, tracked := target.index[name]; !tracked {
			dirty = true
		}
	}
	for name, expected := range target.index {
		observations := blobs[name]
		if len(observations) == 0 && trackedInputAbsent(name, walk, directories) {
			dirty = true
		}
		if kind := walk[name]; kind != "" && !expectedTargetKind(expected.mode, kind) {
			dirty = true
		}
		if expected.mode != "100644" && expected.mode != "100755" {
			complete = false
			continue
		}
		mode := ""
		for _, observation := range observations {
			oid := observation.SHA1
			if targetValue(target.ObjectFormat) == "sha256" {
				oid = observation.SHA256
			}
			if oid != expected.oid {
				dirty = true
			}
			if observation.Mode != "" {
				changed = changed || (mode != "" && mode != observation.Mode)
				mode = observation.Mode
			}
		}
		if mode == "" {
			complete = false
		} else if mode != expected.mode {
			dirty = true
		}
	}

	return dirty, complete, changed
}

// A skipped directory is not an observed directory listing. An absent child
// proves absence only when the original walk observed its enclosing listing.
func trackedInputAbsent(name string, walk map[string]string, directories map[string]bool) bool {
	for current := name; current != ""; {
		if _, exists := walk[current]; exists {
			return false
		}
		parent, _ := targetSplitPath(current)
		if directories[parent] {
			return true
		}
		current = parent
	}
	return false
}

func expectedTargetKind(mode, kind string) bool {
	switch mode {
	case "120000":
		return kind == "symlink"
	case "160000":
		return kind == "directory"
	default:
		return kind == "file"
	}
}
