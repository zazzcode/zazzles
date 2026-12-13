package main

import (
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

type fileChange struct {
	name, oldMode, newMode, oldBlob, newBlob string
}

type lineSpan struct {
	first, end int // 1-based, with an exclusive end
}

var hunkHeader = regexp.MustCompile(`^@@ -[0-9]+(?:,[0-9]+)? \+([0-9]+)(?:,([0-9]+))? @@`)

const gitOutputLimit = 96 << 20

type gitOutput struct {
	buf      bytes.Buffer
	limit    int
	overflow bool
}

func (b *gitOutput) Write(data []byte) (int, error) {
	if len(data) > b.limit-b.buf.Len() {
		b.overflow = true
		return 0, fmt.Errorf("Git output exceeds lint limit")
	}
	return b.buf.Write(data)
}

const gitStderrLimit = 4 << 10

// gitStderr keeps the start of Git's error output for diagnostics. It accepts
// and discards the rest so a verbose failure cannot stall or fail the command.
type gitStderr struct {
	buf bytes.Buffer
}

func (b *gitStderr) Write(data []byte) (int, error) {
	if room := gitStderrLimit - b.buf.Len(); room > 0 {
		b.buf.Write(data[:min(len(data), room)])
	}
	return len(data), nil
}

func git(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out := gitOutput{limit: gitOutputLimit}
	var stderr gitStderr
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	err := cmd.Run()
	if out.overflow {
		return nil, fmt.Errorf("git %s output exceeds the %d MiB lint limit", args[0], gitOutputLimit>>20)
	}
	if err != nil {
		if detail := bytes.TrimSpace(stderr.buf.Bytes()); len(detail) != 0 {
			return nil, fmt.Errorf("git %s failed: %w (%+q)", args[0], err, detail)
		}
		return nil, fmt.Errorf("git %s failed: %w", args[0], err)
	}
	return out.buf.Bytes(), nil
}

func lintDiff(dir, baseRef, headRef string, out io.Writer) (bool, error) {
	base, err := git(dir, "rev-parse", "--verify", "--end-of-options", baseRef+"^{commit}")
	if err != nil {
		return false, fmt.Errorf("resolve base commit: %w", err)
	}
	head, err := git(dir, "rev-parse", "--verify", "--end-of-options", headRef+"^{commit}")
	if err != nil {
		return false, fmt.Errorf("resolve head commit: %w", err)
	}
	changes, err := lintChanges(dir, string(bytes.TrimSpace(base)), string(bytes.TrimSpace(head)))
	if err != nil {
		return false, err
	}

	findings := diagnostics{out: out}
	for _, change := range changes {
		report := findings.file(change.name)
		if !regularFile(change.newMode) {
			report(1, "expected a regular text file", false)
			continue
		}
		if err := lintChange(dir, change, report); err != nil {
			return findings.errors != 0, fmt.Errorf("lint %+q: %w", change.name, err)
		}
	}
	return findings.errors != 0, nil
}

func lintChanges(dir, base, head string) ([]fileChange, error) {
	// Treat renames as additions so a file entering a covered path is checked.
	raw, err := git(dir, "diff", "--raw", "-z", "--no-abbrev", "--no-relative",
		"--no-renames", "--diff-filter=AMT", base, head, "--")
	if err != nil {
		return nil, err
	}
	fields := bytes.Split(raw, []byte{0})
	if len(fields)%2 != 1 || len(fields[len(fields)-1]) != 0 {
		return nil, fmt.Errorf("unexpected git raw diff format")
	}
	var changes []fileChange
	for i := 0; i+1 < len(fields); i += 2 {
		name := string(fields[i+1])
		if kindForPath(name) == unsupported {
			continue
		}
		meta := strings.Fields(string(fields[i]))
		if len(meta) != 5 || !strings.HasPrefix(meta[0], ":") {
			return nil, fmt.Errorf("unexpected git raw diff entry for %+q", name)
		}
		changes = append(changes, fileChange{
			name: name, oldMode: meta[0][1:], newMode: meta[1], oldBlob: meta[2], newBlob: meta[3],
		})
	}
	return changes, nil
}

func regularFile(mode string) bool {
	return mode == "100644" || mode == "100755"
}

func lintChange(dir string, change fileChange, report fileReport) error {
	if change.oldBlob == change.newBlob {
		return nil
	}
	kind := kindForPath(change.name)
	limit := kind.byteLimit()
	newSize, err := blobSize(dir, change.newBlob)
	if err != nil {
		return err
	}
	if newSize > limit {
		report(1, sizeFinding(limit), false)
		return nil
	}
	var spans []lineSpan
	if regularFile(change.oldMode) {
		oldSize, err := blobSize(dir, change.oldBlob)
		if err != nil {
			return err
		}
		if oldSize <= limit {
			spans, err = addedLines(dir, change.oldBlob, change.newBlob)
			if err != nil || len(spans) == 0 {
				return err
			}
		}
		// Check a bounded replacement in full when its old blob exceeds the cap.
	}
	blob, err := git(dir, "cat-file", "blob", change.newBlob)
	if err != nil {
		return err
	}
	lintContent(change.name, kind, blob, spans, report)
	return nil
}

func blobSize(dir, blob string) (int64, error) {
	raw, err := git(dir, "cat-file", "-s", blob)
	if err != nil {
		return 0, err
	}
	size, err := strconv.ParseInt(string(bytes.TrimSpace(raw)), 10, 64)
	if err != nil || size < 0 {
		return 0, fmt.Errorf("invalid Git blob size")
	}
	return size, nil
}

func addedLines(dir, oldBlob, newBlob string) ([]lineSpan, error) {
	if oldBlob == newBlob {
		return nil, nil
	}
	// Compare blobs directly so path attributes cannot select another diff driver.
	patch, err := git(dir, "diff", "--text", "--no-ext-diff", "--no-textconv", "--no-color",
		"--unified=0", "--inter-hunk-context=0", "--diff-algorithm=myers",
		"--no-indent-heuristic", oldBlob, newBlob, "--")
	if err != nil {
		return nil, err
	}
	var spans []lineSpan
	for line := range bytes.Lines(patch) {
		if !bytes.HasPrefix(line, []byte("@@ ")) {
			continue
		}
		match := hunkHeader.FindSubmatch(line)
		if match == nil {
			return nil, fmt.Errorf("unexpected git hunk header")
		}
		first, err := strconv.Atoi(string(match[1]))
		if err != nil {
			return nil, fmt.Errorf("parse git hunk start: %w", err)
		}
		count := 1
		if len(match[2]) > 0 {
			count, err = strconv.Atoi(string(match[2]))
			if err != nil {
				return nil, fmt.Errorf("parse git hunk length: %w", err)
			}
		}
		if count > 0 {
			spans = append(spans, lineSpan{first: first, end: first + count})
		}
	}
	return spans, nil
}
