//go:build darwin || linux

package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestReviewExport(t *testing.T) {
	t.Setenv("SCAN_FINDINGS_DIR", "")
	bundle := reviewBundle(t, runFixture, true)
	manifest := filepath.Join(bundle, analysis.RunManifestName)
	findings := filepath.Join(bundle, analysis.RunFindingsName)
	savedBytes := readReviewArtifact(t, findings)
	manifestBytes := readReviewArtifact(t, manifest)

	run := func(args []string, want int, diagnostic string) []byte {
		t.Helper()
		var out, stderr bytes.Buffer
		code := Run(args, &out, &stderr)
		if code != want || want != exitOK && out.Len() != 0 || !strings.Contains(stderr.String(), diagnostic) {
			t.Fatalf("exit %d, output bytes %d, diagnostic %q: %s", code, out.Len(), diagnostic, &stderr)
		}
		return out.Bytes()
	}
	paired := func(findings, manifest string, want int, diagnostic string) []byte {
		t.Helper()
		return run([]string{"--export-html", findings, "--run-manifest-file", manifest}, want, diagnostic)
	}
	t.Run("matching pair", func(t *testing.T) {
		got := paired(findings, manifest, exitOK, "")
		initial := readReviewArtifact(t, filepath.Join(bundle, "findings.html"))
		if len(got) == 0 || !bytes.Equal(got, initial) || !bytes.Contains(got, []byte(`data-review-run-profile="coverage"`)) ||
			!bytes.Contains(got, []byte("data-caller-finding=")) || !bytes.Contains(got, []byte("Content-Security-Policy")) ||
			!bytes.Contains(got, []byte("<details")) {
			t.Fatal("fresh and offline paired pages must preserve provenance, caller disclosure and CSP")
		}
	})
	t.Run("original scanner and current renderer", func(t *testing.T) {
		fixed, err := filepath.Abs("../testdata/remediation/shared-helper/reference/before")
		if err != nil {
			t.Fatal(err)
		}
		fixedFindings := filepath.Join(fixed, analysis.RunFindingsName)
		fixedManifest := filepath.Join(fixed, analysis.RunManifestName)
		original := readReviewArtifact(t, fixedManifest)
		originalFindings := readReviewArtifact(t, fixedFindings)
		var receipt analysis.RunManifest
		if err := json.Unmarshal(original, &receipt); err != nil || receipt.Producer.BinarySHA256 == nil {
			t.Fatalf("fixed fixture lacks original scanner identity: %v", err)
		}
		executable, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		renderer := fmt.Sprintf("%x", sha256.Sum256(readReviewArtifact(t, executable)))
		scanner := *receipt.Producer.BinarySHA256
		if scanner == renderer {
			t.Fatal("fixture must identify a different original producer")
		}
		got := paired(fixedFindings, fixedManifest, exitOK, "")
		if !bytes.Contains(got, []byte(`data-review-producer-binary><code>`+scanner+`</code>`)) ||
			!bytes.Contains(got, []byte(`data-review-renderer-binary><code>`+renderer+`</code>`)) ||
			!bytes.Contains(got, []byte(`data-review-presentation="saved"`)) {
			t.Fatal("HTML must show both the recorded scanner and current renderer identities")
		}
		if !bytes.Contains(got, []byte(receipt.Artifact.SHA256)) ||
			receipt.Artifact.SHA256 != fmt.Sprintf("%x", sha256.Sum256(originalFindings)) {
			t.Fatal("HTML must show the digest of the fixed findings reference")
		}
		if !bytes.Equal(original, readReviewArtifact(t, fixedManifest)) ||
			!bytes.Equal(originalFindings, readReviewArtifact(t, fixedFindings)) {
			t.Fatal("offline rendering rewrote the fixed reference")
		}
	})
	t.Run("standalone and SARIF", func(t *testing.T) {
		out := run([]string{"--export-html", findings}, exitOK, "")
		if len(out) == 0 || bytes.Contains(out, []byte(`data-review-run-profile="coverage"`)) {
			t.Fatal("standalone unexpectedly loaded adjacent provenance")
		}
		sarif := run([]string{"--export-sarif", findings}, exitOK, "")
		control := reviewBundle(t, runFixture, false)
		if !bytes.Equal(sarif, readReviewArtifact(t, filepath.Join(bundle, "findings.sarif"))) ||
			!bytes.Equal(sarif, readReviewArtifact(t, filepath.Join(control, "findings.sarif"))) {
			t.Fatal("paired publication changed SARIF bytes")
		}
		other := filepath.Join(t.TempDir(), "other-version.json")
		writeReviewArtifact(t, other, []byte(`{"schema_version":3,"root":"/unavailable","entries":[],"uses":[]}`))
		run([]string{"--export-html", other}, exitError, "scan: this report has schema_version 3; this build reads schema_version 4: rescan the application with this build")
	})
	t.Run("standalone v4 presentation provenance", func(t *testing.T) {
		native := run([]string{"--export-html", findings}, exitOK, "")
		if !bytes.Contains(native, []byte(`data-review-presentation="saved"`)) {
			t.Fatal("a report of this build must retain saved presentation")
		}
		// A file without presentation 7 is of another version: the export
		// asks for a rescan and changes nothing.
		for _, mode := range []string{"missing", "zero"} {
			t.Run(mode, func(t *testing.T) {
				var current map[string]json.RawMessage
				if err := json.Unmarshal(savedBytes, &current); err != nil {
					t.Fatal(err)
				}
				if mode == "missing" {
					delete(current, "presentation_version")
				} else {
					current["presentation_version"] = json.RawMessage("0")
				}
				payload, err := json.Marshal(current)
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(t.TempDir(), "other-presentation.json")
				writeReviewArtifact(t, path, payload)
				found := "no presentation_version"
				if mode == "zero" {
					found = "presentation_version 0"
				}
				run([]string{"--export-html", path}, exitError, "scan: this report has "+found+"; this build reads presentation_version 7: rescan the application with this build")
				if !bytes.Equal(payload, readReviewArtifact(t, path)) {
					t.Fatal("export mutated the input")
				}
			})
		}
	})
	t.Run("invalid explicit paths", func(t *testing.T) {
		missing := t.TempDir()
		missingFindings := filepath.Join(missing, analysis.RunFindingsName)
		writeReviewArtifact(t, missingFindings, savedBytes)
		paired(missingFindings, filepath.Join(missing, analysis.RunManifestName), exitError, "incomplete_pair:")
		paired(findings, filepath.Join(t.TempDir(), analysis.RunManifestName), exitError, "incomplete_pair:")
		paired(findings, filepath.Join(bundle, "Scan-Run.json"), exitError, "incomplete_pair:")

		linkDir := t.TempDir()
		link := filepath.Join(linkDir, "linked")
		if err := os.Symlink(bundle, link); err != nil {
			t.Fatal(err)
		}
		paired(filepath.Join(link, analysis.RunFindingsName), filepath.Join(link, analysis.RunManifestName), exitError, "unsafe_file:")
		traversal := link + string(os.PathSeparator) + ".." + string(os.PathSeparator)
		paired(traversal+analysis.RunFindingsName, traversal+analysis.RunManifestName, exitError, "unsafe_file:")

		if err := os.Symlink(manifest, filepath.Join(missing, analysis.RunManifestName)); err != nil {
			t.Fatal(err)
		}
		paired(missingFindings, filepath.Join(missing, analysis.RunManifestName), exitError, "unsafe_file:")
	})
	t.Run("usage", func(t *testing.T) {
		for _, args := range [][]string{
			{"--run-manifest-file", manifest}, {"--export-html", findings, "--run-manifest-file="},
			{"--export-html=", "--run-manifest-file", manifest},
			{"--export-html=", "--export-html", findings, "--run-manifest-file", manifest},
			{"--export-sarif", findings, "--run-manifest-file", manifest},
			{"--export-html", findings, "--run-manifest-file", manifest, "--run-manifest-file", manifest},
			{"--export-html", findings, "--run-manifest-file", manifest, "--validate-run", bundle},
			{"--export-html", findings, "--run-manifest-file", manifest, "--judge-limit", "1"},
		} {
			run(args, exitUsage, "usage:")
		}
	})
	t.Run("foreign digest and escaped saved text", func(t *testing.T) {
		mutant := t.TempDir()
		mutantFindings := filepath.Join(mutant, analysis.RunFindingsName)
		mutantManifest := filepath.Join(mutant, analysis.RunManifestName)
		var evidence analysis.AnalysisReport
		if err := json.Unmarshal(savedBytes, &evidence); err != nil || len(evidence.Findings) == 0 {
			t.Fatalf("fixture missing saved findings (%v)", err)
		}
		const hostile = "<script>untrusted fixture</script>"
		for i := range evidence.Findings {
			evidence.Findings[i].Title = hostile
		}
		modified, err := json.Marshal(evidence)
		if err != nil {
			t.Fatal(err)
		}
		writeReviewArtifact(t, mutantFindings, modified)
		writeReviewArtifact(t, mutantManifest, manifestBytes)
		paired(mutantFindings, mutantManifest, exitError, "digest_mismatch:")

		var receipt analysis.RunManifest
		if err := json.Unmarshal(manifestBytes, &receipt); err != nil {
			t.Fatal(err)
		}
		receipt.Artifact.Bytes = int64(len(modified))
		receipt.Artifact.SHA256 = fmt.Sprintf("%x", sha256.Sum256(modified))
		marker, err := analysis.RunCanonicalJSON(receipt)
		if err != nil {
			t.Fatal(err)
		}
		writeReviewArtifact(t, mutantManifest, marker)
		got := paired(mutantFindings, mutantManifest, exitOK, "")
		if !bytes.Contains(got, []byte("&lt;script&gt;untrusted fixture&lt;/script&gt;")) ||
			bytes.Contains(got, []byte(hostile)) {
			t.Fatal("bound saved title was recomputed or rendered without escaping")
		}
	})
	if !bytes.Equal(savedBytes, readReviewArtifact(t, findings)) ||
		!bytes.Equal(manifestBytes, readReviewArtifact(t, manifest)) {
		t.Fatal("rendering changed saved artifacts")
	}
}

func reviewBundle(t *testing.T, fixture string, manifest bool) string {
	t.Helper()
	dst := t.TempDir()
	args := []string{"--analyze", "--json", "--output-dir", dst}
	if manifest {
		args = append(args, "--run-manifest")
	}
	var out, stderr bytes.Buffer
	if code := Run(append(args, fixture), &out, &stderr); code != exitOK {
		t.Fatalf("generate bundle: exit %d: %s", code, &stderr)
	}
	matches, err := filepath.Glob(filepath.Join(dst, "*", "run-*", analysis.RunFindingsName))
	if err != nil || len(matches) != 1 {
		t.Fatalf("expected one findings artifact, got %d (%v)", len(matches), err)
	}
	return filepath.Dir(matches[0])
}

func readReviewArtifact(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func writeReviewArtifact(t *testing.T, name string, data []byte) {
	t.Helper()
	if err := os.WriteFile(name, data, 0600); err != nil {
		t.Fatal(err)
	}
}
