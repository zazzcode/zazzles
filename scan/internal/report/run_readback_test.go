package report

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestRunPublicationReadBack: the check of a published findings.json gives
// the error it always gave when the file changed after it was written and
// before it was checked, and publishes no marker; an unchanged file, or one
// replaced by the same bytes, is published. A case marked recorded also
// records the size and digest of the new bytes, as a writer that wrote them
// itself would: only the head pass, the wire pass or the checks of the
// decoded pair can refuse it.
func TestRunPublicationReadBack(t *testing.T) {
	m := fixedRunTestManifest()
	written := readRunTestFile(t, mustRunBundle(t, m), analysis.RunFindingsName)
	const digest = "digest_mismatch: recorded findings size or digest differs"
	const document = "invalid_json: invalid JSON document or Unicode"
	for _, tc := range []struct {
		name     string
		limit    int64
		change   func(raw []byte) []byte
		want     string
		recorded bool
	}{
		{"unchanged", 0, nil, "", false},
		{"replaced by the same bytes", 0, func(raw []byte) []byte { return raw }, "", false},
		{"truncated by the last byte", 0, func(raw []byte) []byte { return raw[:len(raw)-1] }, digest, false},
		{"truncated to half", 0, func(raw []byte) []byte { return raw[:len(raw)/2] }, document, false},
		{"emptied", 0, func(raw []byte) []byte { return nil }, document, false},
		{"one byte changed, still valid", 0, func(raw []byte) []byte {
			return replaceOnce(t, raw, "synthetic-private-source", "synthetic-private-sourcf")
		}, digest, false},
		{"one byte appended", 0, func(raw []byte) []byte { return append(raw, ' ') }, digest, false},
		{"grown past the byte limit", int64(len(written)), func(raw []byte) []byte { return append(raw, ' ') },
			"size_limit: artifact exceeds byte limit", false},
		{"an unpaired surrogate", 0, func(raw []byte) []byte {
			return replaceOnce(t, raw, "synthetic-private-source", `\ud800nthetic-private-source`)
		}, document, false},
		{"another schema version", 0, func(raw []byte) []byte {
			return replaceOnce(t, raw, `"schema_version": 4`, `"schema_version": 3`)
		}, "this report has schema_version 3; this build reads schema_version 4: rescan the application with this build", false},
		{"a case alias", 0, func(raw []byte) []byte { return replaceOnce(t, raw, `"uses":`, `"USES":`) },
			"invalid_json: $.uses: case alias of a contract field", false},
		// The wire pass alone refuses these: the decode accepts them.
		{"a case alias, recorded", 0, func(raw []byte) []byte { return replaceOnce(t, raw, `"uses":`, `"USES":`) },
			"invalid_json: $.uses: case alias of a contract field", true},
		{"a duplicate member, recorded", 0, func(raw []byte) []byte {
			return replaceOnce(t, raw, `"uses": [],`, `"uses": [], "uses": [],`)
		}, "invalid_json: $.uses: duplicate object member", true},
		// The head pass alone refuses an unpaired surrogate.
		{"an unpaired surrogate, recorded", 0, func(raw []byte) []byte {
			return replaceOnce(t, raw, "synthetic-private-source", `\ud800nthetic-private-source`)
		}, document, true},
		// Only the checks of the decoded pair (boundRun) refuse a context
		// whose entry and dispatch binding are not in the report.
		{"a dangling reference, recorded", 0, func(raw []byte) []byte {
			return reencodeRunTestReport(t, raw, func(r *analysis.AnalysisReport) {
				r.InvocationContexts = []analysis.InvocationContext{{ID: "context", EntryID: "absent", DispatchBindingID: "absent"}}
			})
		}, "invalid_reference: invocation_contexts[0]: invalid dispatch, entry or input association", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := t.TempDir()
			p := newRunPublication(m)
			if tc.limit > 0 {
				p.limit = tc.limit
			}
			p.before = func(stage, name string) error {
				if stage != "close" || name != analysis.RunFindingsName || tc.change == nil {
					return nil
				}
				runs, err := filepath.Glob(filepath.Join(base, "*", "run-*"))
				if err != nil || len(runs) != 1 {
					t.Fatalf("fresh run not located: %v (%v)", runs, err)
				}
				partial := filepath.Join(runs[0], ".findings.json.partial")
				raw := tc.change(readRunTestFile(t, runs[0], ".findings.json.partial"))
				// A new file under the name, as an editor or a copy makes it.
				if err := os.Remove(partial); err != nil {
					t.Fatal(err)
				}
				writeRunTestFile(t, runs[0], ".findings.json.partial", raw)
				if tc.recorded {
					p.findings.Reset()
					p.findings.Write(raw)
					p.count = int64(len(raw))
				}
				return nil
			}
			dir, err := writeBundle(base, PrepareFresh(newRunTestReport()), p)
			if got := errorText(err); got != tc.want {
				t.Fatalf("err = %q, want %q", got, tc.want)
			}
			_, markerErr := os.Stat(filepath.Join(dir, analysis.RunManifestName))
			if tc.want == "" {
				if _, err := ValidateRun(dir); err != nil {
					t.Fatalf("published run does not validate: %v", err)
				}
			} else if !os.IsNotExist(markerErr) {
				t.Fatalf("a failed check left a marker: %v", markerErr)
			}
			if p.wholeRead != (tc.want != "") || p.wholeReadAccepted { // read whole only when the passes refuse
				t.Fatalf("wholeRead = %v, wholeReadAccepted = %v", p.wholeRead, p.wholeReadAccepted)
			}
		})
	}
}

// reencodeRunTestReport decodes raw, edits the report and encodes it as the
// writer does.
func reencodeRunTestReport(t *testing.T, raw []byte, edit func(*analysis.AnalysisReport)) []byte {
	t.Helper()
	saved, err := analysis.DecodeRunFindings(raw)
	if err != nil {
		t.Fatal(err)
	}
	edit(saved)
	var out bytes.Buffer
	if err := WriteIndentedJSON(&out, saved); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func mustRunBundle(t *testing.T, m analysis.RunManifest) string {
	t.Helper()
	dir, err := WriteRunBundle(t.TempDir(), newRunTestReport(), m)
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func replaceOnce(t *testing.T, raw []byte, old, replacement string) []byte {
	t.Helper()
	if !bytes.Contains(raw, []byte(old)) {
		t.Fatalf("fragment %q absent", old)
	}
	return bytes.Replace(raw, []byte(old), []byte(replacement), 1)
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return strings.TrimSpace(err.Error())
}

// TestRunFilesStreamPasses: every pass must read the recorded bytes, so a
// change between two passes, in place or by size, fails the streamed read.
func TestRunFilesStreamPasses(t *testing.T) {
	content := []byte(`{"a":"0123456789"}`)
	digest := fmt.Sprintf("%x", sha256.Sum256(content))
	read := func(r io.Reader) error { _, err := io.ReadAll(r); return err }
	for _, tc := range []struct {
		name   string
		change func(dir string)
		ok     bool
	}{
		{"unchanged", func(string) {}, true},
		{"same size, other bytes", func(dir string) {
			rewriteRunTestFile(t, dir, bytes.Replace(content, []byte("0"), []byte("1"), 1))
		}, false},
		{"same bytes written again", func(dir string) { rewriteRunTestFile(t, dir, content) }, false},
		{"shrunk", func(dir string) { resizeRunTestFile(t, dir, "f", int64(len(content)-1)) }, false},
		{"grown", func(dir string) { resizeRunTestFile(t, dir, "f", int64(len(content)+1)) }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeRunTestFile(t, dir, "f", content)
			files, err := openRunFiles(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer files.root.Close()
			first := func(r io.Reader) error {
				err := read(r)
				time.Sleep(10 * time.Millisecond) // a later change time
				tc.change(dir)
				return err
			}
			_, err = files.stream("f", 1<<20, int64(len(content)), digest, first, read)
			if (err == nil) != tc.ok {
				t.Fatalf("err = %v", err)
			}
		})
	}
	dir := t.TempDir()
	writeRunTestFile(t, dir, "f", content)
	files, err := openRunFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer files.root.Close()
	if _, err := files.stream("f", 1<<20, int64(len(content)), strings.Repeat("0", 64), read); err == nil {
		t.Fatal("another digest accepted")
	}
	if _, err := files.stream("f", 4, int64(len(content)), digest, read); err == nil || !strings.HasPrefix(err.Error(), "size_limit:") {
		t.Fatalf("over the limit: %v", err)
	}
}

// rewriteRunTestFile writes the file f in place: the same file, new bytes.
func rewriteRunTestFile(t *testing.T, dir string, raw []byte) {
	t.Helper()
	f, err := os.OpenFile(filepath.Join(dir, "f"), os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteAt(raw, 0); err != nil {
		t.Fatal(err)
	}
}
