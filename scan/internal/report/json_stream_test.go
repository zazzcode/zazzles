package report

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

// encoderIndented is what the report writers used before WriteIndentedJSON.
func encoderIndented(t *testing.T, v any) []byte {
	t.Helper()
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func requireSameIndented(t *testing.T, name string, v any) {
	t.Helper()
	want := encoderIndented(t, v)
	var got bytes.Buffer
	if err := WriteIndentedJSON(&got, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if !bytes.Equal(got.Bytes(), want) {
		i := 0
		for i < len(want) && i < got.Len() && want[i] == got.Bytes()[i] {
			i++
		}
		lo := max(0, i-80)
		t.Fatalf("%s: bytes differ at %d (want %d bytes, got %d)\nwant …%q\ngot  …%q", name, i, len(want), got.Len(),
			want[lo:min(len(want), i+80)], got.Bytes()[lo:min(got.Len(), i+80)])
	}
}

func requireSameReport(t *testing.T, name string, r *analysis.AnalysisReport, p *Prepared) {
	t.Helper()
	requireSameIndented(t, name+" findings.json", r)
	requireSameIndented(t, name+" findings.sarif", SARIFPrepared(p))
}

// The saved captures carry the real report and SARIF types, filled by scans
// of all three languages.
func TestWriteIndentedJSONMatchesEncoderOnCaptures(t *testing.T) {
	var paths []string
	err := filepath.WalkDir("../../cli/testdata", func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() == "findings.json" {
			paths = append(paths, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) < 5 {
		t.Fatalf("captures found: %d", len(paths))
	}
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var saved analysis.AnalysisReport
		if err := json.Unmarshal(raw, &saved); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		p, _ := PrepareSaved(&saved)
		requireSameReport(t, path, &saved, p)
	}
}

// Fresh reports of this build, as a scan writes them.
func TestWriteIndentedJSONMatchesEncoderOnFreshFixtures(t *testing.T) {
	for _, fixture := range []string{"python/outbound", "python/routes", "mixed/three-language", "express-login", "typescript"} {
		r, err := pipeline.Analyze(fixtureRoot(fixture), "")
		if err != nil {
			t.Fatalf("%s: %v", fixture, err)
		}
		p := PrepareFresh(r)
		requireSameReport(t, fixture, p.Report, p)
	}
}

// HTML characters, invalid UTF-8, JavaScript line separators, raw messages
// that are not compact, empty and nil containers and numbers keep the
// Encoder's text.
func TestWriteIndentedJSONMatchesEncoderOnEdgeText(t *testing.T) {
	odd := "<script>a && b > c</script> \xff\xfe bad \u2028\u2029 \x00\x1f \"q\" \\ é 😀"
	r := &analysis.AnalysisReport{
		SchemaVersion: analysis.ReportSchemaVersion, Root: odd,
		Uses: []analysis.CandidateUse{{ID: odd, Kind: "sql_query_candidate", Assessment: analysis.Assessment{Status: "failed", Reason: odd}}},
		Gaps: []analysis.Gap{{Kind: "unlocated", Detail: odd}, {}},
	}
	p := PrepareFresh(r)
	requireSameReport(t, "edge report", p.Report, p)
	requireSameIndented(t, "edge values", map[string]any{
		"text":   odd,
		"raw":    json.RawMessage(" {\"b\" : [ 1 ,2, {} ,[] ], \"a\":\"<&>\" } "),
		"empty":  []any{},
		"nilmap": map[string]any(nil),
		"nested": []any{map[string]any{}, []any{[]any{}}, nil, true, 0.1, 1e21, 1e-7, -0.0, 123456789012345678},
		"bytes":  []byte(odd),
	})
	requireSameIndented(t, "top-level string", odd)
	requireSameIndented(t, "top-level empty", []string{})
}

type failingWriter struct {
	left int
	err  error
}

func (w *failingWriter) Write(b []byte) (int, error) {
	if len(b) > w.left {
		n := w.left
		w.left = 0
		return n, w.err
	}
	w.left -= len(b)
	return len(b), nil
}

func TestWriteIndentedJSONReturnsWriteErrors(t *testing.T) {
	want := errors.New("disk full")
	big := make([]string, 20000)
	for i := range big {
		big[i] = strings.Repeat("x", 40)
	}
	size := len(encoderIndented(t, big))
	for _, left := range []int{0, 100, size / 2, size - 1} {
		if err := WriteIndentedJSON(&failingWriter{left: left, err: want}, big); !errors.Is(err, want) {
			t.Fatalf("failure after %d of %d bytes: err = %v", left, size, err)
		}
	}
	if err := WriteIndentedJSON(&failingWriter{left: size, err: want}, big); err != nil {
		t.Fatalf("exact fit: %v", err)
	}
}

// An output that fails part way is not left under its name: findings.json
// is either complete or absent, and no partial file stays in the run folder.
func TestBundleLeavesNoPartialOutput(t *testing.T) {
	for _, tc := range []struct {
		name   string
		limit  int64
		failAt string
		absent []string
	}{
		{"findings.json over the byte limit mid-stream", 64, "", []string{"findings.json", "findings.html", "findings.sarif"}},
		{"findings.html flush fails", 0, "findings.html", []string{"findings.html", "findings.sarif"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newRunPublication(fixedRunTestManifest())
			if tc.limit > 0 {
				p.limit = tc.limit
			}
			p.before = func(stage, name string) error {
				if stage == "flush" && name == tc.failAt {
					return errors.New("injected failure")
				}
				return nil
			}
			dir, err := writeBundle(t.TempDir(), PrepareFresh(newRunTestReport()), p)
			if err == nil || dir == "" {
				t.Fatalf("dir = %q, err = %v", dir, err)
			}
			for _, name := range tc.absent {
				if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
					t.Errorf("%s left after a failed write: %v", name, err)
				}
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range entries {
				if strings.HasPrefix(e.Name(), ".") {
					t.Errorf("partial file left: %s", e.Name())
				}
			}
			if tc.failAt == "findings.html" {
				var saved analysis.AnalysisReport
				if err := json.Unmarshal(readRunTestFile(t, dir, "findings.json"), &saved); err != nil {
					t.Fatalf("complete findings.json: %v", err)
				}
			}
		})
	}
}

// TestBundleKeepsAnOutputThatAppearsFirst: an output is published by an
// exclusive rename where the platform has one, so a file that appeared under
// its name while it was written is kept, and no partial file is left.
func TestBundleKeepsAnOutputThatAppearsFirst(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("exclusive rename is used on darwin and linux only")
	}
	for _, name := range []string{"findings.json", "findings.html", "findings.sarif"} {
		t.Run(name, func(t *testing.T) {
			base := t.TempDir()
			p := newRunPublication(fixedRunTestManifest())
			p.before = func(stage, output string) error {
				if stage != "close" || output != name {
					return nil
				}
				dirs, err := filepath.Glob(filepath.Join(base, "*", "run-*"))
				if err != nil || len(dirs) != 1 {
					t.Fatalf("run folder: %v %v", dirs, err)
				}
				return os.WriteFile(filepath.Join(dirs[0], name), []byte("preserve"), 0600)
			}
			dir, err := writeBundle(base, PrepareFresh(newRunTestReport()), p)
			if !errors.Is(err, fs.ErrExist) {
				t.Fatalf("dir = %q, err = %v", dir, err)
			}
			if got := readRunTestFile(t, dir, name); string(got) != "preserve" {
				t.Fatalf("%s replaced", name)
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range entries {
				if strings.HasPrefix(e.Name(), ".") {
					t.Errorf("partial file left: %s", e.Name())
				}
			}
		})
	}
}
