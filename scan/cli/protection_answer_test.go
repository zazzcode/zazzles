package cli

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// checkProtectionAnswers requires the saved answer of every record's check,
// equal to scanmeaning.ProtectionAnswer for its assessment and the outcome of
// the use's own finding, and returns the answers by the sink line of the use.
func checkProtectionAnswers(t *testing.T, name string, raw []byte) map[string]string {
	t.Helper()
	r, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if n := bytes.Count(raw, []byte(`"protection_answer"`)); n != len(r.Uses) {
		t.Errorf("%s: %d saved answers for %d records", name, n, len(r.Uses))
	}
	findings := map[string]analysis.Finding{}
	for _, f := range r.Findings {
		findings[f.UseID] = f
	}
	at := map[string]string{}
	for _, u := range r.Uses {
		a := u.Assessment
		want, _ := scanmeaning.ProtectionAnswer(a.Status, a.Protection, analysis.OutcomeOf(findings[u.ID]))
		if a.ProtectionAnswer != want {
			t.Errorf("%s: %s saves %q, want %q", name, u.ID, a.ProtectionAnswer, want)
		}
		at[filepath.Base(u.Sink.Span.File)+":"+findings[u.ID].Status] = a.ProtectionAnswer
	}
	return at
}

// TestFreshProtectionAnswer is 350.15 on real scans: every assessment of a
// fresh scan, without a model and with a local stub, saves the answer of its
// check, from the final status of its own finding. A record that the scanner
// settled as Protected without a request protects; an exposure that a rule
// proved without a request is not judged.
func TestFreshProtectionAnswer(t *testing.T) {
	for run, want := range map[string]map[string]string{
		"free": {
			"server.js:protected_for_claim":    "protects",
			"trace.js:confirmed_data_exposure": "not_judged",
			"server.js:poor_practice":          "not_judged",
			"server.js:needs_review":           "not_judged",
		},
		"judged": {
			"trace.js:confirmed_data_exposure":  "does_not_protect",
			"server.js:needs_evidence":          "not_judged",
			"server.js:confirmed_vulnerability": "does_not_protect",
		},
	} {
		t.Run(run, func(t *testing.T) {
			findings, _ := scanExposureFixture(t, run)
			got := checkProtectionAnswers(t, run, findings)
			for key, answer := range want {
				if got[key] != answer {
					t.Errorf("%s: %q, want %q (all: %v)", key, got[key], answer, got)
				}
			}
		})
	}
}

// TestCapturesProtectionAnswer: every saved findings capture that the tests
// read was written by this build, so each of its records saves the answer.
func TestCapturesProtectionAnswer(t *testing.T) {
	var paths []string
	for _, root := range []string{"testdata", "../testdata/remediation/shared-helper/reference"} {
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".json") && !strings.HasSuffix(path, ".json.gz") {
				return err
			}
			raw := readCapture(t, path)
			var top map[string]json.RawMessage
			if json.Unmarshal(raw, &top) == nil && top["schema_version"] != nil && bytes.HasPrefix(top["uses"], []byte("[")) {
				paths = append(paths, path)
				checkProtectionAnswers(t, path, raw)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(paths) < 25 {
		t.Errorf("read %d captures: %v", len(paths), paths)
	}
}

func readCapture(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasSuffix(path, ".gz") {
		r, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		if raw, err = io.ReadAll(r); err != nil {
			t.Fatal(err)
		}
	}
	return raw
}

// TestOneProtectionAnswerWriter: one assignment in the scanner writes the
// saved answer (analysis.SetProtectionAnswers). No reader fills it on read,
// so re-encoding a report never adds it.
func TestOneProtectionAnswerWriter(t *testing.T) {
	assign := regexp.MustCompile(`\.ProtectionAnswer(\s*,\s*_)?\s*=[^=]`)
	var at []string
	err := filepath.WalkDir("..", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		raw, err := os.ReadFile(path)
		for _, line := range strings.Split(string(raw), "\n") {
			if assign.MatchString(line) {
				at = append(at, path+": "+strings.TrimSpace(line))
			}
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(at) != 1 || !strings.HasPrefix(at[0], filepath.Join("..", "internal", "analysis", "saved.go")) {
		t.Errorf("assignments of the saved answer: %q", at)
	}
}
