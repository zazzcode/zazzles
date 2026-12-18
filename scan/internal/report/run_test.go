//go:build darwin || linux

package report

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestRunManifestBytes(t *testing.T) {
	base := t.TempDir()
	r := newRunTestReport()
	m := fixedRunTestManifest()
	var manifests [][]byte
	for range 2 {
		dir, err := WriteRunBundle(base, r, m)
		if err != nil {
			t.Fatal(err)
		}
		if info, err := os.Stat(dir); err != nil || info.Mode().Perm() != 0700 {
			t.Fatalf("run directory must be private: %v (%v)", info, err)
		}
		data := readRunTestFile(t, dir, analysis.RunManifestName)
		findings := readRunTestFile(t, dir, analysis.RunFindingsName)
		if !bytes.HasSuffix(findings, []byte("\n")) || !bytes.HasSuffix(data, []byte("\n")) ||
			!bytes.Contains(findings, []byte("synthetic-private-root")) || !bytes.Contains(findings, []byte("synthetic-private-source")) {
			t.Fatal("missing fixture canaries or final LF")
		}
		for _, value := range [][]byte{[]byte("synthetic-private-root"), []byte("synthetic-private-source"), []byte(base)} {
			if bytes.Contains(data, value) {
				t.Fatalf("manifest exposed a fixture path or source")
			}
		}
		digest := fmt.Sprintf("%x", sha256.Sum256(findings))
		want := fmt.Sprintf(`{"artifact":{"bytes":%d,"path":"findings.json","presentation_version":7,"schema_version":4,"sha256":"%s"},"claims":null,"coverage":null,"judgment":null,"limits":["binary_sha256_unknown","build_revision_unknown","coverage_unrecorded","inputs_unrecorded","scanner_version_unknown"],"producer":{"binary_sha256":null,"build_revision":null,"scanner_version":null},"profile":"report","schema":"zazzles.scan.run/v1","scope":null,"target":null}`+"\n", len(findings), digest)
		if string(data) != want {
			t.Fatalf("manifest bytes differ from independent canonical encoding: %s", data)
		}
		info, err := os.Stat(filepath.Join(dir, analysis.RunManifestName))
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatalf("publication marker must be private: %v (%v)", info, err)
		}
		summary, err := ValidateRun(dir)
		if err != nil || summary.Profile != "report" || summary.FindingsSHA256 != digest ||
			summary.ManifestSHA256 != fmt.Sprintf("%x", sha256.Sum256(data)) {
			t.Fatalf("validation = %+v (%v)", summary, err)
		}
		manifests = append(manifests, data)
	}
	if !bytes.Equal(manifests[0], manifests[1]) {
		t.Fatal("equivalent inputs produced different manifests")
	}
}

func TestValidateRun(t *testing.T) {
	m := fixedRunTestManifest()
	for _, tc := range []struct {
		name, code string
		edit       func(t *testing.T, dir string)
	}{
		{"valid pair", "", func(t *testing.T, dir string) { writeRunTestFile(t, dir, ".scan-run-stale.tmp", []byte("ignored")) }},
		{"noncanonical spacing", "invalid_schema", func(t *testing.T, dir string) {
			changeRunFile(t, dir, analysis.RunManifestName, "{\"artifact\"", "{ \"artifact\"")
		}},
		{"missing null section", "invalid_schema", func(t *testing.T, dir string) { changeRunFile(t, dir, analysis.RunManifestName, `,"target":null`, "") }},
		{"missing producer field", "invalid_schema", func(t *testing.T, dir string) {
			changeRunFile(t, dir, analysis.RunManifestName, `"binary_sha256":null,`, "")
		}},
		{"unknown producer reason absent", "invalid_schema", func(t *testing.T, dir string) {
			changeRunFile(t, dir, analysis.RunManifestName, `"build_revision_unknown",`, "")
		}},
		{"spurious producer reason", "invalid_schema", func(t *testing.T, dir string) {
			changeRunFile(t, dir, analysis.RunManifestName, `"build_revision":null`, `"build_revision":"fixture"`)
		}},
		{"nonprivate producer value", "invalid_schema", func(t *testing.T, dir string) {
			changeRunFile(t, dir, analysis.RunManifestName, `"scanner_version":null`, `"scanner_version":"https://private-canary.invalid"`)
		}},
		{"duplicate escaped key", "invalid_json", func(t *testing.T, dir string) {
			changeRunFile(t, dir, analysis.RunManifestName, `"target":null`, `"target":null,"targ\u0065t":null`)
		}},
		{"case alias", "invalid_json", func(t *testing.T, dir string) {
			changeRunFile(t, dir, analysis.RunManifestName, `"target":null`, `"TARGET":null`)
		}},
		{"trailing value", "invalid_json", func(t *testing.T, dir string) {
			changeRunFile(t, dir, analysis.RunManifestName, `"target":null}`, `"target":null}{}`)
		}},
		{"wrong manifest version", "invalid_schema", func(t *testing.T, dir string) { changeRunFile(t, dir, analysis.RunManifestName, "/v1", "/v0") }},
		{"wrong findings version", "invalid_schema", func(t *testing.T, dir string) {
			changeRunFile(t, dir, analysis.RunFindingsName, `"schema_version": 4`, `"schema_version": 3`)
		}},
		{"null findings uses", "invalid_schema", func(t *testing.T, dir string) {
			changeRunFile(t, dir, analysis.RunFindingsName, `"uses": []`, `"uses": null`)
		}},
		{"inputs profile with null evidence", "invalid_schema", func(t *testing.T, dir string) {
			changeRunFile(t, dir, analysis.RunManifestName, `"profile":"report"`, `"profile":"inputs"`)
		}},
		{"coverage requires recorded sections", "invalid_schema", func(t *testing.T, dir string) {
			changeRunFile(t, dir, analysis.RunManifestName, `"profile":"report"`, `"profile":"coverage"`)
		}},
		{"forged totals", "invalid_schema", func(t *testing.T, dir string) {
			changeRunFile(t, dir, analysis.RunManifestName, `"target":null`, `"target":null,"totals":{}`)
		}},
		{"traversal path", "invalid_schema", func(t *testing.T, dir string) {
			changeRunFile(t, dir, analysis.RunManifestName, `"path":"findings.json"`, `"path":"../findings.json"`)
		}},
		{"FIFO findings", "unsafe_file", func(t *testing.T, dir string) {
			path := filepath.Join(dir, analysis.RunFindingsName)
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			if err := syscall.Mkfifo(path, 0600); err != nil {
				t.Fatal(err)
			}
		}},
		{"hard link findings", "unsafe_file", func(t *testing.T, dir string) {
			if err := os.Link(filepath.Join(dir, analysis.RunFindingsName), filepath.Join(dir, "extra-link")); err != nil {
				t.Fatal(err)
			}
		}},
		{"manifest byte boundary", "invalid_json", func(t *testing.T, dir string) {
			resizeRunTestFile(t, dir, analysis.RunManifestName, analysis.RunManifestMaxBytes)
		}},
		{"manifest byte too large", "size_limit", func(t *testing.T, dir string) {
			resizeRunTestFile(t, dir, analysis.RunManifestName, analysis.RunManifestMaxBytes+1)
		}},
		{"findings byte too large", "size_limit", func(t *testing.T, dir string) {
			resizeRunTestFile(t, dir, analysis.RunFindingsName, analysis.RunFindingsMaxBytes+1)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, err := WriteRunBundle(t.TempDir(), newRunTestReport(), m)
			if err != nil {
				t.Fatal(err)
			}
			tc.edit(t, dir)
			_, err = ValidateRun(dir)
			if tc.code == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.HasPrefix(err.Error(), tc.code+":") || strings.Contains(err.Error(), "private-canary") {
				t.Fatalf("want %s got %v", tc.code, err)
			}
		})
	}
	for _, name := range []string{analysis.RunManifestName, analysis.RunFindingsName} {
		t.Run("exact spelling "+name, func(t *testing.T) {
			dir, err := WriteRunBundle(t.TempDir(), newRunTestReport(), m)
			if err != nil {
				t.Fatal(err)
			}
			intermediate := filepath.Join(dir, "temporary-name")
			if err := os.Rename(filepath.Join(dir, name), intermediate); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(intermediate, filepath.Join(dir, strings.ToUpper(name))); err != nil {
				t.Fatal(err)
			}
			if _, err := ValidateRun(dir); err == nil || !strings.HasPrefix(err.Error(), "incomplete_pair:") {
				t.Fatalf("wrong-case sibling accepted: %v", err)
			}
		})
	}
	for _, replace := range []string{analysis.RunManifestName, analysis.RunFindingsName} {
		t.Run("sibling replacement "+replace, func(t *testing.T) {
			dir, err := WriteRunBundle(t.TempDir(), newRunTestReport(), m)
			if err != nil {
				t.Fatal(err)
			}
			files, err := openRunFiles(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer files.root.Close()
			_, err = validateRunFiles(files, func(name string) {
				if name == analysis.RunFindingsName {
					replaceRunTestFile(t, dir, replace)
				}
			})
			if err == nil || !strings.HasPrefix(err.Error(), "unsafe_file:") {
				t.Fatalf("replacement escaped detection: %v", err)
			}
		})
	}
	t.Run("actual streamed limit", func(t *testing.T) {
		dir := t.TempDir()
		writeRunTestFile(t, dir, "limit", []byte("1234"))
		files, err := openRunFiles(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer files.root.Close()
		if _, err := files.read("limit", 4, nil); err != nil {
			t.Fatal(err)
		}
		if _, err := files.read("limit", 4, func() { resizeRunTestFile(t, dir, "limit", 5) }); err == nil || !strings.HasPrefix(err.Error(), "size_limit:") {
			t.Fatalf("growth past streamed limit escaped detection: %v", err)
		}
	})
}

func TestRunPublicationFailure(t *testing.T) {
	base := t.TempDir()
	m := fixedRunTestManifest()
	prior, err := WriteRunBundle(base, newRunTestReport(), m)
	if err != nil {
		t.Fatal(err)
	}
	expected := readRunTestFile(t, prior, analysis.RunManifestName)
	for _, tc := range []struct{ stage, name string }{
		{"write", "findings.json"}, {"flush", "findings.html"}, {"close", "findings.sarif"},
		{"write", analysis.RunManifestName}, {"flush", analysis.RunManifestName}, {"close", analysis.RunManifestName},
		{"rename", analysis.RunManifestName}, {"size", analysis.RunFindingsName},
	} {
		t.Run(tc.stage+" "+tc.name, func(t *testing.T) {
			p := newRunPublication(m)
			p.before = func(stage, name string) error {
				if stage == tc.stage && name == tc.name {
					return errors.New("injected publication failure")
				}
				return nil
			}
			if tc.stage == "size" {
				p.limit = 1
			}
			dir, err := writeBundle(base, PrepareFresh(newRunTestReport()), p)
			if err == nil || dir == "" {
				t.Fatalf("partial run = %q, err = %v", dir, err)
			}
			if _, err := os.Stat(filepath.Join(dir, analysis.RunManifestName)); !os.IsNotExist(err) {
				t.Fatalf("failed publication left marker: %v", err)
			}
			if !bytes.Equal(readRunTestFile(t, prior, analysis.RunManifestName), expected) {
				t.Fatal("earlier run changed")
			}
		})
	}
	t.Run("manifest over its limit", func(t *testing.T) {
		p := newRunPublication(m)
		p.manifestLimit = len(expected) - 1
		dir, err := writeBundle(base, PrepareFresh(newRunTestReport()), p)
		if err == nil || !strings.HasPrefix(err.Error(), "size_limit:") {
			t.Fatalf("err = %v", err)
		}
		for _, want := range []string{"findings.json is complete", "with --entry or --route"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("the message lacks %q: %v", want, err)
			}
		}
		var saved analysis.AnalysisReport
		if err := json.Unmarshal(readRunTestFile(t, dir, analysis.RunFindingsName), &saved); err != nil {
			t.Fatalf("findings: %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, analysis.RunManifestName)); !os.IsNotExist(err) {
			t.Fatalf("manifest: %v", err)
		}
	})
	t.Run("interrupted temp is inert", func(t *testing.T) {
		dir := t.TempDir()
		writeRunTestFile(t, dir, ".scan-run-abandoned.tmp", expected)
		writeRunTestFile(t, dir, analysis.RunFindingsName, readRunTestFile(t, prior, analysis.RunFindingsName))
		if _, err := ValidateRun(dir); err == nil || !strings.HasPrefix(err.Error(), "incomplete_pair:") {
			t.Fatalf("got %v", err)
		}
	})
	for _, target := range []string{"marker", "temporary", "findings"} {
		t.Run("replacement before rename "+target, func(t *testing.T) {
			base := t.TempDir()
			p := newRunPublication(m)
			p.before = func(stage, name string) error {
				if stage != "rename" {
					return nil
				}
				runs, err := filepath.Glob(filepath.Join(base, "*", "run-*"))
				if err != nil || len(runs) != 1 {
					t.Fatalf("fresh run not located: %v (%v)", runs, err)
				}
				switch target {
				case "marker":
					writeRunTestFile(t, runs[0], analysis.RunManifestName, []byte("preserve stale marker"))
				case "temporary":
					temps, err := filepath.Glob(filepath.Join(runs[0], ".scan-run-*.tmp"))
					if err != nil || len(temps) != 1 {
						t.Fatalf("temporary marker not found: %v (%v)", temps, err)
					}
					replaceRunTestFile(t, runs[0], filepath.Base(temps[0]))
				case "findings":
					replaceRunTestFile(t, runs[0], analysis.RunFindingsName)
				}
				return nil
			}
			dir, err := writeBundle(base, PrepareFresh(newRunTestReport()), p)
			if err == nil || !strings.Contains(err.Error(), "unsafe_file") {
				t.Fatalf("unexpected publication: %v", err)
			}
			if target == "marker" {
				if got := readRunTestFile(t, dir, analysis.RunManifestName); string(got) != "preserve stale marker" {
					t.Fatal("existing marker replaced")
				}
			} else if _, err := os.Stat(filepath.Join(dir, analysis.RunManifestName)); !os.IsNotExist(err) {
				t.Fatalf("replacement produced marker: %v", err)
			}
		})
	}
	t.Run("commit syscall preserves existing marker", func(t *testing.T) {
		dir := t.TempDir()
		writeRunTestFile(t, dir, "staged", []byte("next marker"))
		writeRunTestFile(t, dir, analysis.RunManifestName, expected)
		f, err := openRunFiles(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer f.root.Close()
		if err := runRenameExclusive(f.root, "staged", analysis.RunManifestName); !errors.Is(err, os.ErrExist) {
			t.Fatalf("exclusive rename did not reject existing marker: %v", err)
		}
		if !bytes.Equal(readRunTestFile(t, dir, analysis.RunManifestName), expected) {
			t.Fatal("existing marker was overwritten")
		}
	})
	t.Run("concurrent fresh runs", func(t *testing.T) {
		var wg sync.WaitGroup
		type result struct {
			path string
			err  error
		}
		out := make(chan result, 4)
		for range 4 {
			wg.Go(func() {
				dir, err := WriteRunBundle(base, newRunTestReport(), m)
				out <- result{dir, err}
			})
		}
		wg.Wait()
		close(out)
		seen := map[string]bool{prior: true}
		for r := range out {
			if r.err != nil || seen[r.path] {
				t.Fatalf("run collision or failure: %+v", r)
			}
			seen[r.path] = true
			if _, err := ValidateRun(r.path); err != nil {
				t.Fatal(err)
			}
		}
	})
}

func newRunTestReport() *analysis.AnalysisReport {
	return &analysis.AnalysisReport{
		SchemaVersion: analysis.ReportSchemaVersion, Root: "/synthetic-private-root", Uses: []analysis.CandidateUse{},
		Gaps: []analysis.Gap{{Kind: "unlocated", Detail: "synthetic-private-source"}},
	}
}

func fixedRunTestManifest() analysis.RunManifest {
	return analysis.RunManifest{Schema: analysis.RunSchemaV1, Profile: analysis.RunReportProfile, Limits: reportRunLimits(analysis.RunProducer{})}
}

func readRunTestFile(t *testing.T, dir, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func writeRunTestFile(t *testing.T, dir, name string, raw []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), raw, 0600); err != nil {
		t.Fatal(err)
	}
}

func changeRunFile(t *testing.T, dir, name, old, replacement string) {
	t.Helper()
	raw := readRunTestFile(t, dir, name)
	if !bytes.Contains(raw, []byte(old)) {
		t.Fatalf("vector fragment %q absent", old)
	}
	writeRunTestFile(t, dir, name, bytes.Replace(raw, []byte(old), []byte(replacement), 1))
}

func replaceRunTestFile(t *testing.T, dir, name string) {
	t.Helper()
	raw := readRunTestFile(t, dir, name)
	if err := os.Rename(filepath.Join(dir, name), filepath.Join(dir, name+".previous")); err != nil {
		t.Fatal(err)
	}
	writeRunTestFile(t, dir, name, raw)
}

func resizeRunTestFile(t *testing.T, dir, name string, n int64) {
	t.Helper()
	if err := os.Truncate(filepath.Join(dir, name), n); err != nil {
		t.Fatal(err)
	}
}

func TestRunWireBeforeSchema(t *testing.T) {
	base, err := WriteRunBundle(t.TempDir(), newRunTestReport(), fixedRunTestManifest())
	if err != nil {
		t.Fatal(err)
	}
	manifest := readRunTestFile(t, base, analysis.RunManifestName)
	findings := readRunTestFile(t, base, analysis.RunFindingsName)
	for _, tc := range []struct {
		name, file, content, code string
	}{
		{"manifest type then alias", analysis.RunManifestName, `{"schema":0,"PROFILE":"report"}`, "invalid_json"},
		{"manifest alias then type", analysis.RunManifestName, `{"PROFILE":"report","schema":0}`, "invalid_json"},
		{"findings type then alias", analysis.RunFindingsName, `{"schema_version":"4","USES":[]}`, "invalid_json"},
		{"findings alias then type", analysis.RunFindingsName, `{"USES":[],"schema_version":"4"}`, "invalid_json"},
		{"findings type then nested alias", analysis.RunFindingsName, `{"schema_version":"4","uses":[{"SiNk":{}}]}`, "invalid_json"},
		{"findings nested alias then type", analysis.RunFindingsName, `{"uses":[{"SiNk":{}}],"schema_version":"4"}`, "invalid_json"},
		{"findings type then index cap", analysis.RunFindingsName, `{"schema_version":"4","uses":[` + strings.Repeat("null,", 1_000_000) + "null]}", "size_limit"},
		{"findings index cap then type", analysis.RunFindingsName, `{"uses":[` + strings.Repeat("null,", 1_000_000) + `null],"schema_version":"4"}`, "size_limit"},
		{"findings indexed boundary is schema failure", analysis.RunFindingsName, `{"schema_version":"4","uses":[` + strings.Repeat("null,", 999_999) + "null]}", "invalid_schema"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, f := manifest, findings
			if tc.file == analysis.RunManifestName {
				m = []byte(tc.content)
			} else {
				f = []byte(tc.content)
			}
			_, err := validateRunBytes(m, f)
			if err == nil || !strings.HasPrefix(err.Error(), tc.code+":") {
				t.Fatalf("expected %s before schema validation, got %v", tc.code, err)
			}
		})
	}
}

func TestRunReadSizeChangeBelowLimit(t *testing.T) {
	for _, size := range []int64{3, 5} {
		t.Run(fmt.Sprintf("new size %d", size), func(t *testing.T) {
			dir := t.TempDir()
			writeRunTestFile(t, dir, "findings", []byte("1234"))
			files, err := openRunFiles(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer files.root.Close()
			_, err = files.read("findings", 8, func() { resizeRunTestFile(t, dir, "findings", size) })
			if err == nil || !strings.HasPrefix(err.Error(), "unsafe_file:") {
				t.Fatalf("size change under cap escaped detection: %v", err)
			}
		})
	}
}

func TestRunReadDetectsRestoredModificationTime(t *testing.T) {
	dir, err := WriteRunBundle(t.TempDir(), newRunTestReport(), fixedRunTestManifest())
	if err != nil {
		t.Fatal(err)
	}
	files, err := openRunFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer files.root.Close()
	_, err = validateRunFiles(files, func(name string) {
		if name != analysis.RunFindingsName {
			return
		}
		path := filepath.Join(dir, analysis.RunManifestName)
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		data := readRunTestFile(t, dir, analysis.RunManifestName)
		changed := bytes.Clone(data)
		changed[0] = ' '
		writeRunTestFile(t, dir, analysis.RunManifestName, changed)
		if err := os.Chtimes(path, info.ModTime(), info.ModTime()); err != nil {
			t.Fatal(err)
		}
	})
	if err == nil || !strings.HasPrefix(err.Error(), "unsafe_file:") {
		t.Fatalf("replacement despite restored modification time escaped detection: %v", err)
	}
}

func TestRunInputsCleanInventory(t *testing.T) {
	ptr := func(value string) *string { return &value }
	digest := strings.Repeat("1", 64)
	var size int64 = 4
	pin := strings.Repeat("a", 40)
	stage := analysis.TargetState{Revision: &pin, Tree: &pin, ObjectFormat: ptr("sha1"), Worktree: "unknown"}
	for _, name := range []string{"supported", "registration scope", "registration and runner cuts", "unscoped entry limit", "redacted registration", "unread selector", "mismatched selector", "mismatched native selector", "unread scoped exclusion", "scoped incomplete source", "no observations", "directory member missing", "skipped directory", "wrong byte size", "unknown check match", "changed with matching bytes", "changed without bytes"} {
		t.Run(name, func(t *testing.T) {
			manifest := fixedRunTestManifest()
			manifest.Profile = analysis.RunInputsProfile
			manifest.Limits = []string{"binary_sha256_unknown", "build_revision_unknown", "coverage_unrecorded", "repository_id_unrecorded", "scanner_version_unknown"}
			manifest.Target = &analysis.RunTarget{
				Revision: stage.Revision, Tree: stage.Tree, ObjectFormat: stage.ObjectFormat, Worktree: "clean", Before: stage, After: stage,
				RootChildren: []analysis.InputDirectoryEntry{{Name: "server.js", Type: "file"}},
				Inputs:       []analysis.InputObservation{{Path: "server.js", State: "read", SHA256: &digest, Bytes: &size, Roles: []string{"source"}}},
			}
			selectors := analysis.RunSelectors{CheckIDs: []string{}, OnlyFamilies: []string{}, SkipFamilies: []string{}}
			manifest.Scope = &analysis.RunScope{Requested: selectors, RequestedSHA256: analysis.RunSelectorsDigest(selectors),
				Applied: analysis.AppliedRunScope{Runners: []string{"javascript"}, CheckIDs: selectors.CheckIDs, OnlyFamilies: selectors.OnlyFamilies, SkipFamilies: selectors.SkipFamilies,
					EligibleEntries: []string{}, SelectedEntries: []string{}, Exclusions: []analysis.InputExclusion{}}}
			saved := newRunTestReport()
			saved.Files = []analysis.Evidence{{Kind: "file", SHA256: digest, Span: analysis.Span{File: "server.js", EndByte: 4}}}
			switch name {
			case "registration scope", "registration and runner cuts", "unscoped entry limit", "redacted registration", "unread selector",
				"mismatched selector", "mismatched native selector", "unread scoped exclusion", "scoped incomplete source":
				manifest.Limits = append(manifest.Limits, "entry_inventory_unrecorded")
				switch name {
				case "unscoped entry limit":
				case "redacted registration":
					saved.SelectedScope = &analysis.EntrySelection{RegistrationFile: "/private/server.js"}
					manifest.Limits = append(manifest.Limits, "scope_value_redacted")
				default:
					selected := "server.js"
					if name == "unread selector" {
						selected = "absent.js"
					}
					manifest.Scope.Requested.Entry, manifest.Scope.Applied.Entry = &selected, &selected
					saved.SelectedScope = &analysis.EntrySelection{RegistrationFile: selected}
					if name == "mismatched selector" {
						manifest.Scope.Requested.Entry = ptr("other.js")
					}
					if name == "mismatched native selector" {
						saved.SelectedScope.RegistrationFile = "other.js"
					}
				}
				if name == "registration and runner cuts" || name == "unread scoped exclusion" {
					for _, cut := range []struct{ path, stage, reason string }{
						{"worker.js", "registration", "entry_not_selected"},
						{"worker.py", "runner", "runner_not_selected"},
					} {
						manifest.Target.Inputs = append(manifest.Target.Inputs, analysis.InputObservation{
							Path: cut.path, State: "excluded", Reason: &cut.reason, Roles: []string{cut.stage},
						})
						if name != "unread scoped exclusion" {
							manifest.Target.RootChildren = append(manifest.Target.RootChildren, analysis.InputDirectoryEntry{Name: cut.path, Type: "file"})
							manifest.Target.Inputs = append(manifest.Target.Inputs, analysis.InputObservation{
								Path: cut.path, State: "read", SHA256: &digest, Bytes: &size, Roles: []string{"source"},
							})
						}
					}
					manifest.Scope.Applied.Exclusions = analysis.RunInputPathExclusions(manifest.Target.Inputs)
				}
				if name == "scoped incomplete source" {
					manifest.Limits = append(manifest.Limits, "worktree_unrecorded")
				}
				manifest.Scope.RequestedSHA256 = analysis.RunSelectorsDigest(manifest.Scope.Requested)
				slices.Sort(manifest.Limits)
			case "no observations":
				manifest.Target.Inputs = []analysis.InputObservation{}
			case "directory member missing":
				manifest.Target.RootChildren = []analysis.InputDirectoryEntry{}
			case "skipped directory":
				manifest.Target.RootChildren = append(manifest.Target.RootChildren, analysis.InputDirectoryEntry{Name: "vendor", Type: "directory"})
				manifest.Target.Inputs = append(manifest.Target.Inputs, analysis.InputObservation{Path: "vendor", State: "excluded", Reason: ptr("skipped_directory"), Roles: []string{"walk"}})
				manifest.Scope.Applied.Exclusions = analysis.RunInputPathExclusions(manifest.Target.Inputs)
			case "wrong byte size":
				wrong := int64(5)
				manifest.Target.Inputs[0].Bytes = &wrong
			case "changed with matching bytes", "changed without bytes":
				manifest.Target.Worktree = "changed"
				manifest.Limits = append(manifest.Limits, "git_target_changed", "input_changed")
				slices.Sort(manifest.Limits)
				manifest.Target.Inputs[0].State = "changed"
				manifest.Target.Inputs[0].Reason = ptr("input_changed_during_read")
				if name == "changed without bytes" {
					manifest.Target.Inputs[0].SHA256, manifest.Target.Inputs[0].Bytes = nil, nil
				}
			case "unknown check match":
				saved.CheckMatches = []analysis.CheckMatch{{CheckID: "forged", EntryID: "missing"}}
			}
			manifest.Target.InputsSHA256 = analysis.InputDigest(manifest.Target.Inputs)
			err := validateInputFindings(manifest, saved)
			if (err == nil) != (name == "supported" || name == "registration scope" ||
				name == "registration and runner cuts" || name == "changed with matching bytes") {
				t.Fatalf("input findings validation: %v", err)
			}
		})
	}
}

func TestRunInputLimitsAndTypeProbes(t *testing.T) {
	const count = 2500
	directory := "path_type_directory"
	target := analysis.RunTarget{
		Worktree: "unknown", Before: analysis.TargetState{Worktree: "unknown"}, After: analysis.TargetState{Worktree: "unknown"},
		RootChildren: []analysis.InputDirectoryEntry{},
	}
	limits := []string{"git_observation_unavailable", "input_partial", directory, "repository_id_unrecorded", "worktree_unrecorded"}
	for i := range count {
		name := fmt.Sprintf("fixture_%04d", i)
		limits = append(limits, name)
		target.Inputs = append(target.Inputs,
			analysis.InputObservation{Path: name, State: "partial", Reason: &directory, Roles: []string{"directory"}},
			analysis.InputObservation{Path: name, State: "read", Children: []analysis.InputDirectoryEntry{}, Roles: []string{"walk"}})
	}
	target.Inputs = append(target.Inputs, analysis.InputObservation{Path: "missing", State: "missing", Reason: &directory, Roles: []string{"optional"}})
	slices.Sort(limits)
	target.InputsSHA256 = analysis.InputDigest(target.Inputs)
	if err := validateRunTarget(target, nil, limits, true); err != nil {
		t.Fatalf("compatible path probes or missing optional input failed: %v", err)
	}
	withoutPartial := slices.DeleteFunc(slices.Clone(limits), func(label string) bool { return label == "input_partial" })
	if err := validateRunTarget(target, nil, withoutPartial, true); err == nil {
		t.Fatal("incomplete observations accepted without their limit")
	}
	notDirectory := "path_type_nondirectory"
	target.Inputs[0].Reason = &notDirectory
	if err := validateRunTarget(target, nil, limits, true); err == nil {
		t.Fatal("contradictory directory probe accepted")
	}
}

func TestRunGenericPathExclusion(t *testing.T) {
	path, reason := "tsconfig.json", "tsconfig_depth_limit"
	inputs := []analysis.InputObservation{{Path: path, State: "excluded", Reason: &reason, Roles: []string{"configuration"}}}
	scope := analysis.RunScope{Applied: analysis.AppliedRunScope{Exclusions: analysis.RunInputPathExclusions(inputs)}}
	if len(scope.Applied.Exclusions) != 1 || scope.Applied.Exclusions[0].Stage != "acquisition" {
		t.Fatal("acquisition fallback did not retain the configuration cut")
	}
	if err := validateRunPathExclusions(scope, inputs, []string{"tsconfig_depth_limit"}); err != nil {
		t.Fatal(err)
	}
	if err := validateRunPathExclusions(scope, nil, nil); err == nil {
		t.Fatal("acquisition cut without a recorded input was accepted")
	}
	if err := validateRunPathExclusions(analysis.RunScope{}, inputs, nil); err == nil {
		t.Fatal("excluded input without an acquisition cut was accepted")
	}

	// Relabeling a configuration cut on both halves does not justify claiming
	// --entry filtering on a run with no entry-file selector.
	reason = "entry_not_selected"
	inputs[0].Roles = []string{"registration"}
	scope.Applied.Exclusions = analysis.RunInputPathExclusions(inputs)
	if err := validateRunPathExclusions(scope, inputs, nil); err == nil {
		t.Fatal("paired registration cut without entry scoping was accepted")
	}
}

func TestRunInputCutLimitEvidence(t *testing.T) {
	for _, tc := range []struct{ path, stage, reason, limit string }{
		{".git", "walk", "skipped_directory", ""},
		{"nested/.git", "walk", "skipped_directory", "directory_inventory_unrecorded"},
		{"vendor", "walk", "skipped_directory", "directory_inventory_unrecorded"},
		{"project/composer.json", "walk", "artifact_size_limit", "artifact_size_limit"},
		{"project/config/services.yaml", "walk", "config_list_limit", "walk_config_truncated"},
		{"project/compose.yaml", "walk", "deploy_list_limit", "walk_deploy_truncated"},
		{"tsconfig.json", "configuration", "tsconfig_depth_limit", "tsconfig_depth_limit"},
		{"src/module.js", "source_store_probe", "store_package_already_found", "source_probe_truncated"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			o := analysis.InputObservation{Path: tc.path, State: "excluded", Roles: []string{tc.stage}, Reason: &tc.reason}
			s := analysis.RunScope{Applied: analysis.AppliedRunScope{Runners: []string{"javascript"}, Exclusions: analysis.RunInputPathExclusions([]analysis.InputObservation{o})}}
			err := validateRunPathExclusions(s, []analysis.InputObservation{o}, nil)
			if (err == nil) != (tc.limit == "") {
				t.Fatalf("validation without limit: %v", err)
			}
			if tc.limit != "" {
				if err := validateRunPathExclusions(s, []analysis.InputObservation{o}, []string{tc.limit}); err != nil {
					t.Fatalf("validation with matching limit: %v", err)
				}
			}
		})
	}
}
