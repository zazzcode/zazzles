package nativecandidate

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path"
	"slices"
	"strings"
)

// Keep the controller's I/O bounded independently of the container's scratch
// limit. Larger projects need a streaming resolver profile.
const maxTrialArchiveBytes = 64 << 20

func packTrialInputs(dir string, r Request) ([]byte, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	var b bytes.Buffer
	tw := tar.NewWriter(&b)
	capacity := min(int64(maxTrialArchiveBytes), int64(r.Budget.ScratchMiB)<<20)
	for _, in := range r.Inputs {
		data, err := readAt(root, in.Path, min(int64(maxFileBytes), capacity-int64(b.Len())-2048))
		if err != nil || digest(data) != in.SHA256 {
			return nil, errors.New("trial snapshot differs from request")
		}
		if err := tw.WriteHeader(&tar.Header{Name: in.Path, Mode: 0600, Typeflag: tar.TypeReg, Size: int64(len(data))}); err != nil {
			return nil, err
		}
		if _, err := tw.Write(data); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	if int64(b.Len()) > capacity {
		return nil, errors.New("input archive exceeds trial budget")
	}
	return b.Bytes(), nil
}

// Never extract container output on the host. Inspect the entire working
// directory, then return replacement bytes for permitted existing files.
func readTrialChanges(archive []byte, r Request) (map[string][]byte, error) {
	if len(archive) > maxTrialArchiveBytes || int64(len(archive)) > int64(r.Budget.ScratchMiB)<<20 {
		return nil, errors.New("trial export exceeds budget")
	}
	expected := map[string]Input{}
	dirs := map[string]bool{".": true}
	for _, in := range r.Inputs {
		expected[in.Path] = in
		for p := path.Dir(in.Path); p != "."; p = path.Dir(p) {
			dirs[p] = true
		}
	}
	seen := map[string]bool{}
	changes := map[string][]byte{}
	tr := tar.NewReader(bytes.NewReader(archive))
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, errors.New("malformed trial archive")
		}
		name := strings.TrimSuffix(strings.TrimPrefix(h.Name, "./"), "/")
		if name == "" && h.Name == "./" {
			name = "."
		}
		if !validPath(name) || seen[name] {
			return nil, errors.New("unsafe or duplicate trial output")
		}
		seen[name] = true
		if h.Typeflag == tar.TypeDir && dirs[name] {
			continue
		}
		in, ok := expected[name]
		if !ok || h.Typeflag != tar.TypeReg || h.Size < 0 || h.Size > maxFileBytes {
			return nil, errors.New("unexpected trial output")
		}
		data, err := io.ReadAll(io.LimitReader(tr, h.Size))
		if err != nil || int64(len(data)) != h.Size {
			return nil, errors.New("truncated trial output")
		}
		if digest(data) != in.SHA256 {
			if !slices.Contains(r.AllowedPaths, name) {
				return nil, errors.New("trial changed a protected input")
			}
			changes[name] = data
		}
		delete(expected, name)
	}
	if len(expected) != 0 {
		return nil, errors.New("trial removed a declared input")
	}
	return changes, nil
}

// transferTrial runs a trusted invocation between import and export, without a
// host mount. Native command selection belongs to the qualified adapter.
func (x ociExecutor) transferTrial(ctx context.Context, r Request, snapshot string, run func(context.Context, string) error) (map[string][]byte, error) {
	input, err := packTrialInputs(snapshot, r)
	if err != nil {
		return nil, err
	}
	var changes map[string][]byte
	err = x.withTrial(ctx, func(ctx context.Context, id string) error {
		if _, err := x.command(ctx, id, []string{"/bin/mkdir", "-m", "0700", "/trial/input", "/trial/.tmp", "/trial/.home"}); err != nil {
			return err
		}
		if _, err := x.runExec(ctx, id, bytes.NewReader(input), x.budget.LogBytes, []string{"/bin/tar", "-xf", "-", "-C", "/trial/input"}); err != nil {
			return err
		}
		if err := run(ctx, id); err != nil {
			return err
		}
		unexpected, err := x.command(ctx, id, []string{"/usr/bin/find", "/trial", "-mindepth", "1", "-maxdepth", "1",
			"!", "(", "-type", "d", "(", "-name", "input", "-o", "-name", ".home", "-o", "-name", ".tmp", ")", ")", "-print0"})
		if err != nil || len(unexpected) != 0 {
			return errors.New("unexpected trial storage outside input and private caches")
		}
		out, err := x.runExec(ctx, id, nil, min(maxTrialArchiveBytes, x.budget.ScratchMiB<<20), []string{"/bin/tar", "-cf", "-", "-C", "/trial/input", "."})
		if err != nil {
			return err
		}
		changes, err = readTrialChanges(out, r)
		return err
	})
	return changes, err
}
