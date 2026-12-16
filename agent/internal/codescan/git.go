package codescan

import (
	"bytes"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

func gitOutput(ctx context.Context, root string, args ...string) ([]byte, error) {
	return gitCommand(ctx, root, nil, args...)
}

func gitCommand(ctx context.Context, root string, input io.Reader, args ...string) ([]byte, error) {
	tool := "/usr/bin/git"
	if _, err := os.Stat(tool); err != nil {
		return nil, err
	}
	prefix := []string{"--no-replace-objects", "-c", "core.fsmonitor=false", "-c", "core.hooksPath=/dev/null", "-c", "core.quotePath=false", "-C", root}
	cmd := exec.CommandContext(ctx, tool, append(prefix, args...)...)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_OPTIONAL_LOCKS=0", "GIT_NO_REPLACE_OBJECTS=1", "GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=", "GIT_TERMINAL_PROMPT=0"}
	out := boundedGitOutput{limit: maxGitOutput}
	cmd.Stdout = &out
	cmd.Stdin = input
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	return out.buf.Bytes(), nil
}

type boundedGitOutput struct {
	buf   bytes.Buffer
	limit int
}

func (o *boundedGitOutput) Write(p []byte) (int, error) {
	if len(p) > o.limit-o.buf.Len() {
		return 0, errors.New("git inventory exceeds limit")
	}
	return o.buf.Write(p)
}

type gitTrack struct{ mode, id string }

func verifyGit(req Request, t target) string {
	root, initial, err := openDirectory(req.Repository)
	if err != nil {
		return "unbound_tree"
	}
	defer root.Close()
	physical, err := filepath.EvalSymlinks(req.Repository)
	if err != nil {
		return "unbound_tree"
	}
	physical, err = filepath.Abs(physical)
	if err != nil {
		return "unbound_tree"
	}
	pinned, err := os.Lstat(physical)
	if err != nil || !sameFileSnapshot(initial, pinned) {
		return "unbound_tree"
	}
	git, err := root.Lstat(".git")
	if err != nil || !git.IsDir() {
		return "unbound_tree"
	}
	for _, p := range []string{".git/objects/info/alternates", ".git/objects/info/http-alternates", ".git/shallow", ".git/info/grafts", ".git/commondir"} {
		if _, err := root.Lstat(p); !errors.Is(err, fs.ErrNotExist) {
			return "unbound_tree"
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for _, check := range []struct {
		args     []string
		expected string
	}{
		{[]string{"rev-parse", "--show-toplevel"}, physical},
		{[]string{"rev-parse", "--show-object-format"}, str(t.ObjectFormat)},
		{[]string{"rev-parse", "--verify", "HEAD"}, req.Revision},
		{[]string{"rev-parse", "--verify", "HEAD^{tree}"}, req.Tree},
	} {
		raw, err := gitOutput(ctx, physical, check.args...)
		if err != nil || string(bytes.TrimSuffix(raw, []byte("\n"))) != check.expected {
			return "unbound_tree"
		}
	}
	trackedRaw, err := gitOutput(ctx, physical, "ls-tree", "-r", "-t", "-z", req.Tree)
	if err != nil {
		return "unbound_tree"
	}
	tracked, ok := parseGitRecords(trackedRaw, false, len(req.Revision))
	if !ok {
		return "unbound_tree"
	}
	trees := map[string]bool{req.Tree: true}
	for path, object := range tracked {
		if object.mode == "040000" {
			trees[object.id] = true
			delete(tracked, path)
		}
	}
	if !verifyGitObjects(ctx, physical, req, trees, str(t.ObjectFormat)) {
		return "unbound_tree"
	}
	indexRaw, err := gitOutput(ctx, physical, "ls-files", "--stage", "-z")
	if err != nil {
		return "unbound_tree"
	}
	staged, ok := parseGitRecords(indexRaw, true, len(req.Revision))
	if !ok || len(staged) != len(tracked) {
		return "inputs_changed"
	}
	for path, value := range tracked {
		if staged[path] != value {
			return "inputs_changed"
		}
	}
	var entry string
	if req.ExpectedScope != nil {
		entry = str(req.ExpectedScope.Entry)
	}
	if !verifyInventory(root, t, tracked, str(t.ObjectFormat), entry) {
		return "inputs_changed"
	}
	head, err := gitOutput(ctx, physical, "rev-parse", "--verify", "HEAD")
	if err != nil || string(head) != req.Revision+"\n" {
		return "inputs_changed"
	}
	again, err := gitOutput(ctx, physical, "ls-files", "--stage", "-z")
	pinned, statErr := os.Lstat(physical)
	if err != nil || !bytes.Equal(indexRaw, again) || statErr != nil || !sameFileSnapshot(initial, pinned) {
		return "inputs_changed"
	}
	return ""
}

func parseGitRecords(raw []byte, index bool, oidLength int) (map[string]gitTrack, bool) {
	result := map[string]gitTrack{}
	for record := range strings.SplitSeq(string(raw), "\x00") {
		if record == "" {
			continue
		}
		metadata, path, found := strings.Cut(record, "\t")
		fields := strings.Fields(metadata)
		if !found || !safePath(path) || len(fields) != 3 || !oneOf(fields[0], "100644", "100755", "040000") || len(result) >= maxReferences {
			return nil, false
		}
		mode, id := fields[0], fields[2]
		if index {
			if fields[2] != "0" || mode == "040000" {
				return nil, false
			}
			id = fields[1]
		} else if mode == "040000" && fields[1] != "tree" || mode != "040000" && fields[1] != "blob" {
			return nil, false
		}
		if !isHex(id, oidLength) || result[path].id != "" {
			return nil, false
		}
		result[path] = gitTrack{mode, id}
	}
	return result, true
}

func verifyInventory(root *os.Root, t target, tracked map[string]gitTrack, format, entry string) bool {
	if entry != "" && !completeRegistrationInputReads(entry, t.Inputs) {
		return false
	}
	observations := map[string]inputObservation{}
	directories := map[string][]directoryChild{".": t.RootChildren}
	actual := map[string][]directoryChild{".": {}}
	for _, o := range t.Inputs {
		switch o.State {
		case "read":
			if o.Children != nil {
				directories[o.Path] = o.Children
			} else if o.Digest != nil {
				prior, dup := observations[o.Path]
				if dup && (str(prior.Digest) != str(o.Digest) || *prior.Size != *o.Size) {
					return false
				}
				observations[o.Path] = o
			} else {
				return false
			}
		case "missing":
			if _, err := root.Lstat(o.Path); !errors.Is(err, fs.ErrNotExist) {
				return false
			}
		case "excluded":
			if !(o.Path == ".git" && str(o.Reason) == "skipped_directory") &&
				!(entry != "" && registrationInputExclusion(o)) {
				return false
			}
		default:
			return false
		}
	}
	snapshots := map[string]fs.FileInfo{}
	var bytesRead int64
	seen := 0
	err := fs.WalkDir(root.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		unsafe := errors.New("unsafe independent repository inventory")
		if err != nil {
			return err
		}
		if path == "." {
			return nil
		}
		if seen >= maxReferences {
			return unsafe
		}
		seen++
		parent, name := filepath.ToSlash(filepath.Dir(path)), filepath.Base(path)
		kind := "file"
		if d.IsDir() {
			kind = "directory"
		}
		actual[parent] = append(actual[parent], directoryChild{name, kind})
		if path == ".git" && d.IsDir() {
			return fs.SkipDir
		}
		if d.IsDir() {
			info, err := d.Info()
			if err != nil {
				return unsafe
			}
			snapshots[path] = info
			if _, ok := directories[path]; !ok {
				return unsafe
			}
			if _, ok := actual[path]; !ok {
				actual[path] = []directoryChild{}
			}
			return nil
		}
		if !d.Type().IsRegular() || tracked[path].id == "" || observations[path].Digest == nil {
			return unsafe
		}
		o := observations[path]
		if o.Size == nil || *o.Size > maxPairBytes-bytesRead {
			return unsafe
		}
		verified := verifyBlob(root, path, format, tracked[path], o)
		if verified == nil {
			return unsafe
		}
		snapshots[path] = verified
		bytesRead += *o.Size
		delete(observations, path)
		delete(tracked, path)
		return nil
	})
	if err != nil || len(tracked) > 0 || len(observations) > 0 || len(directories) != len(actual) {
		return false
	}
	for p, list := range actual {
		if !slices.Equal(list, directories[p]) {
			return false
		}
	}
	for path, prior := range snapshots {
		now, err := root.Lstat(path)
		if err != nil || !sameFileSnapshot(prior, now) {
			return false
		}
	}
	for _, o := range t.Inputs {
		if o.State == "missing" {
			if _, err := root.Lstat(o.Path); !errors.Is(err, fs.ErrNotExist) {
				return false
			}
		}
	}
	return true
}

func verifyBlob(root *os.Root, path, format string, tree gitTrack, o inputObservation) fs.FileInfo {
	initial, err := root.Lstat(path)
	if err != nil || !safeRegular(initial) || *o.Size != initial.Size() {
		return nil
	}
	mode := "100644"
	if initial.Mode().Perm()&0100 != 0 {
		mode = "100755"
	}
	if mode != tree.mode {
		return nil
	}
	file, err := openArtifact(root, path)
	if err != nil {
		return nil
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil || !sameFileSnapshot(initial, stat) {
		return nil
	}
	var object hash.Hash = sha1.New()
	if format == "sha256" {
		object = sha256.New()
	} else if format != "sha1" {
		return nil
	}
	_, _ = io.WriteString(object, "blob "+strconv.FormatInt(initial.Size(), 10)+"\x00")
	sum := sha256.New()
	n, err := io.Copy(io.MultiWriter(object, sum), io.LimitReader(file, initial.Size()+1))
	if err != nil || n != initial.Size() || fmt.Sprintf("%x", sum.Sum(nil)) != str(o.Digest) || fmt.Sprintf("%x", object.Sum(nil)) != tree.id {
		return nil
	}
	after, err := root.Lstat(path)
	if err != nil || !sameFileSnapshot(initial, after) {
		return nil
	}
	return after
}

// Git resolves refs and traverses the tree; verify the bytes it read against
// independently pinned object IDs before using that traversal as inventory.
func verifyGitObjects(ctx context.Context, root string, req Request, trees map[string]bool, format string) bool {
	ids := make([]string, 0, len(trees)+1)
	ids = append(ids, req.Revision)
	for oid := range trees {
		ids = append(ids, oid)
	}
	slices.Sort(ids[1:])
	raw, err := gitCommand(ctx, root, strings.NewReader(strings.Join(ids, "\n")+"\n"), "cat-file", "--batch")
	if err != nil {
		return false
	}
	for i, oid := range ids {
		header, body, ok := bytes.Cut(raw, []byte("\n"))
		if !ok {
			return false
		}
		fields := strings.Fields(string(header))
		if len(fields) != 3 || fields[0] != oid {
			return false
		}
		name := "tree"
		if i == 0 {
			name = "commit"
		}
		size, err := strconv.Atoi(fields[2])
		if err != nil || size < 0 || size >= len(body) || body[size] != '\n' || fields[1] != name {
			return false
		}
		data := body[:size]
		if i == 0 && !bytes.HasPrefix(data, []byte("tree "+req.Tree+"\n")) {
			return false
		}
		var h hash.Hash = sha1.New()
		if format == "sha256" {
			h = sha256.New()
		} else if format != "sha1" {
			return false
		}
		_, _ = io.WriteString(h, name+" "+strconv.Itoa(size)+"\x00")
		_, _ = h.Write(data)
		if fmt.Sprintf("%x", h.Sum(nil)) != oid {
			return false
		}
		raw = body[size+1:]
	}
	return len(raw) == 0
}
