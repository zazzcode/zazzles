//go:build darwin || linux

package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/judge"
)

func TestRunManifestCLI(t *testing.T) {
	t.Setenv("SCAN_FINDINGS_DIR", "")
	for _, format := range []string{"--json", "--sarif"} {
		t.Run(format, func(t *testing.T) {
			var control []byte
			for _, optIn := range []bool{false, true} {
				output := t.TempDir()
				args := []string{"--analyze", format, "--output-dir", output}
				if optIn {
					args = append(args, "--run-manifest")
				}
				var out, stderr bytes.Buffer
				exit := Run(append(args, runFixture), &out, &stderr)
				if exit != exitOK {
					t.Fatalf("exit %d, stderr %s", exit, stderr.String())
				}
				names, err := filepath.Glob(filepath.Join(output, "*", "run-*", "*"))
				if err != nil {
					t.Fatal(err)
				}
				want := 3
				if optIn {
					want++
				}
				if len(names) != want {
					t.Fatalf("artifacts = %v, want %d", names, want)
				}
				_, err = os.Stat(filepath.Join(filepath.Dir(names[0]), "scan-run.json"))
				if optIn && err != nil || !optIn && !os.IsNotExist(err) {
					t.Fatalf("manifest presence, opt-in %t: %v", optIn, err)
				}
				if !optIn {
					control = bytes.Clone(out.Bytes())
				} else if !bytes.Equal(control, out.Bytes()) {
					t.Fatal("opt-in changed stdout bytes")
				}
			}
		})
	}
	t.Run("environment and strings alias", func(t *testing.T) {
		outdir := t.TempDir()
		t.Setenv("SCAN_FINDINGS_DIR", outdir)
		var out, stderr bytes.Buffer
		if code := Run([]string{"--strings", "--run-manifest", runFixture}, &out, &stderr); code != exitOK {
			t.Fatalf("exit %d: %s", code, &stderr)
		}
		matches, err := filepath.Glob(filepath.Join(outdir, "*", "run-*", "scan-run.json"))
		if err != nil || len(matches) != 1 {
			t.Fatalf("environment output manifest: %v (%v)", matches, err)
		}
	})
	t.Run("invalid usage precedes judge initialization", func(t *testing.T) {
		previous := newJudgeClient
		t.Cleanup(func() { newJudgeClient = previous })
		calls := 0
		newJudgeClient = func(provider, model, key string) (*judge.Client, error) {
			calls++
			return nil, errors.New("unexpected judge initialization")
		}
		t.Setenv("OPENAI_API_KEY", "synthetic-fixture")
		for _, args := range [][]string{
			{"--analyze", "--judge", "openai", "--run-manifest", "--output-dir=", runFixture},
			{"--analyze", "--judge", "openai", "--run-manifest", "--output-dir", t.TempDir(), runFixture, runFixture},
			{"--routes", "--run-manifest", runFixture},
			{"--export-html", "findings.json", "--run-manifest"},
			{"--validate-run", ""},
			{"--validate-run", "first", "--validate-run", "second"},
			{"--validate-run", ".", "--json=false"},
			{"--validate-run", ".", "extra"},
		} {
			var out, stderr bytes.Buffer
			if code := Run(args, &out, &stderr); code != exitUsage || out.Len() != 0 {
				t.Errorf("args %v: exit %d, stdout %q, stderr %q", args, code, &out, &stderr)
			}
		}
		if calls != 0 {
			t.Fatalf("%d unexpected judge initializations", calls)
		}
	})
}

const runFixture = "../internal/langjs/testdata/javascript/browser-events"

func TestRunManifestBytes(t *testing.T) {
	t.Setenv("SCAN_FINDINGS_DIR", "")
	outdir := t.TempDir()
	var results [][]byte
	for range 2 {
		var out, stderr bytes.Buffer
		if code := Run([]string{"--strings", "--run-manifest", "--json", "--output-dir", outdir, runFixture}, &out, &stderr); code != exitOK {
			t.Fatalf("manifest producer exit %d: %s", code, stderr.String())
		}
		results = append(results, out.Bytes())
	}
	if !bytes.Equal(results[0], results[1]) {
		t.Fatal("identical scanner inputs changed stdout")
	}
}

func TestValidateRun(t *testing.T) {
	t.Setenv("SCAN_FINDINGS_DIR", "")
	saved, err := os.ReadFile("../testdata/saved-reports/python-insecure-app/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	source := t.TempDir()
	writeKnownTestRun(t, source, saved)
	dir := filepath.Join(t.TempDir(), "moved-pair")
	if err := os.Rename(source, dir); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	code := Run([]string{"--validate-run", dir}, &out, &stderr)
	if code != exitOK || !json.Valid(out.Bytes()) || stderr.Len() != 0 {
		t.Fatalf("valid offline pair exit %d, stdout %q, stderr %s", code, out.String(), stderr.String())
	}
	var summary map[string]any
	if err := json.Unmarshal(out.Bytes(), &summary); err != nil || len(summary) != 5 ||
		summary["findings_sha256"] != fmt.Sprintf("%x", sha256.Sum256(saved)) || summary["profile"] != "report" {
		t.Fatalf("wrong result: %v (%v)", summary, err)
	}
	for _, tc := range []struct {
		name, code string
		edit       func(t *testing.T, dir string)
	}{
		{"changed byte", "digest_mismatch", func(t *testing.T, dir string) {
			writeTestRunArtifact(t, dir, "findings.json", append(bytes.Clone(saved), ' '))
		}},
		{"broken rehashed join", "invalid_reference", func(t *testing.T, dir string) {
			var fields map[string]any
			if err := json.Unmarshal(saved, &fields); err != nil {
				t.Fatal(err)
			}
			fields["findings"].([]any)[0].(map[string]any)["use_id"] = "outside"
			changed, err := json.Marshal(fields)
			if err != nil {
				t.Fatal(err)
			}
			writeKnownTestRun(t, dir, changed)
		}},
		{"missing marker", "incomplete_pair", func(t *testing.T, dir string) {
			if err := os.Remove(filepath.Join(dir, "scan-run.json")); err != nil {
				t.Fatal(err)
			}
		}},
		{"linked findings", "unsafe_file", func(t *testing.T, dir string) {
			file := filepath.Join(dir, "findings.json")
			outside := filepath.Join(t.TempDir(), "target")
			if err := os.Rename(file, outside); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(outside, file); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeKnownTestRun(t, dir, saved)
			tc.edit(t, dir)
			var out, stderr bytes.Buffer
			if code := Run([]string{"--validate-run", dir}, &out, &stderr); code != exitError || out.Len() != 0 ||
				!strings.HasPrefix(stderr.String(), "scan: "+tc.code+":") {
				t.Fatalf("result %d, stdout %q, stderr %q", code, &out, &stderr)
			}
		})
	}
}

func TestRunPublicationFailure(t *testing.T) {
	t.Setenv("SCAN_FINDINGS_DIR", "")
	for _, format := range []string{"text", "--json", "--sarif"} {
		t.Run(format, func(t *testing.T) {
			outdir := t.TempDir()
			args := []string{"--analyze", "--run-manifest", "--output-dir", outdir}
			if format != "text" {
				args = append(args, format)
			}
			var stderr bytes.Buffer
			code := Run(append(args, runFixture), runFailureWriter{}, &stderr)
			found, err := filepath.Glob(filepath.Join(outdir, "*", "run-*", "scan-run.json"))
			if err != nil || code != exitError || len(found) != 1 {
				t.Fatalf("stdout failure exit %d, manifests %d, stderr %s (%v)", code, len(found), &stderr, err)
			}
			var out, newStderr bytes.Buffer
			if result := Run([]string{"--validate-run", filepath.Dir(found[0])}, &out, &newStderr); result != exitOK {
				t.Fatalf("committed report did not validate after stdout failed: %s", &newStderr)
			}
		})
	}
}

func TestRunManifestStoppedJudge(t *testing.T) {
	t.Setenv("SCAN_FINDINGS_DIR", t.TempDir())
	t.Setenv("OPENAI_API_KEY", "offline-synthetic-key")
	oldTransport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = oldTransport })
	http.DefaultTransport = runStoppedJudgeTransport{}
	var out, stderr bytes.Buffer
	args := []string{"--analyze", "--run-manifest", "--entry", "server.js", "--judge", "openai", "--judge-limit", "1", "../internal/langjs/testdata/javascript/path-traversal"}
	if exit := Run(args, &out, &stderr); exit != exitError || !strings.Contains(stderr.String(), "judge stopped") {
		t.Fatalf("stopped judge exit %d, stderr %s", exit, &stderr)
	}
	markers, err := filepath.Glob(filepath.Join(os.Getenv("SCAN_FINDINGS_DIR"), "*", "run-*", "scan-run.json"))
	if err != nil || len(markers) != 1 {
		t.Fatalf("stopped judge marker: %v (%v)", markers, err)
	}
	out.Reset()
	stderr.Reset()
	if exit := Run([]string{"--validate-run", filepath.Dir(markers[0])}, &out, &stderr); exit != exitOK {
		t.Fatalf("stopped judge publication rejected: %s", &stderr)
	}
}

type runStoppedJudgeTransport struct{}

func (runStoppedJudgeTransport) RoundTrip(_ *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusUnauthorized, Body: io.NopCloser(strings.NewReader(`{"error":{"message":"offline synthetic account failure"}}`)), Header: make(http.Header)}, nil
}

type runFailureWriter struct{}

func (runFailureWriter) Write([]byte) (int, error) { return 0, errors.New("synthetic stdout failure") }

func writeKnownTestRun(t *testing.T, dir string, saved []byte) {
	t.Helper()
	raw := fmt.Sprintf(`{"artifact":{"bytes":%d,"path":"findings.json","presentation_version":7,"schema_version":4,"sha256":"%x"},"claims":null,"coverage":null,"judgment":null,"limits":["binary_sha256_unknown","build_revision_unknown","coverage_unrecorded","inputs_unrecorded","scanner_version_unknown"],"producer":{"binary_sha256":null,"build_revision":null,"scanner_version":null},"profile":"report","schema":"zazzles.scan.run/v1","scope":null,"target":null}`+"\n", len(saved), sha256.Sum256(saved))

	writeTestRunArtifact(t, dir, "findings.json", saved)
	writeTestRunArtifact(t, dir, "scan-run.json", []byte(raw))
}

func writeTestRunArtifact(t *testing.T, dir, name string, data []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
		t.Fatal(err)
	}
}
