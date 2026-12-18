package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/judge"
)

const sharedHelperRepository = "urn:zazzles:fixtures:shared-helper"

func TestSharedHelperBundle(t *testing.T) {
	source, err := filepath.Abs("../testdata/remediation/shared-helper")
	if err != nil {
		t.Fatal(err)
	}
	reference := os.DirFS(source)
	if err := checkSharedHelperDigests(reference); err != nil {
		t.Fatal(err)
	}
	t.Run("pinned producer", func(t *testing.T) { testSharedHelperPinnedProducer(t, reference) })
	t.Setenv("OPENAI_API_KEY", "offline-fixture-placeholder")
	t.Setenv("JUDGE_SKIP_FAMILY", "")
	t.Setenv("JUDGE_ONLY_FAMILY", "")
	old := newJudgeClient
	t.Cleanup(func() { newJudgeClient = old })
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	var first [2]sharedHelperCapture
	for copyNumber := range 2 {
		parent, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		root := filepath.Join(parent, "target")
		if err := os.Mkdir(root, 0700); err != nil {
			t.Fatal(err)
		}
		gitCommand := func(args ...string) string {
			t.Helper()
			cmd := exec.Command(git, append([]string{"-C", root}, args...)...)
			cmd.Env = []string{
				"PATH=" + os.Getenv("PATH"), "HOME=" + parent, "LC_ALL=C",
				"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_OPTIONAL_LOCKS=0",
				"GIT_AUTHOR_NAME=Fixture", "GIT_AUTHOR_EMAIL=fixture@example.invalid",
				"GIT_COMMITTER_NAME=Fixture", "GIT_COMMITTER_EMAIL=fixture@example.invalid",
				"GIT_AUTHOR_DATE=2000-01-01T00:00:00Z", "GIT_COMMITTER_DATE=2000-01-01T00:00:00Z",
			}
			b, err := cmd.Output()
			if err != nil {
				t.Fatalf("fixture git %s: %v (%s)", args[0], err, b)
			}
			return strings.TrimSpace(string(b))
		}
		gitCommand("init", "--quiet", "--template=", "--object-format=sha1", "--initial-branch=fixture")
		wd, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		t.Chdir(parent)
		for i, phase := range []string{"before", "after"} {
			app := targetTestRead(t, filepath.Join(source, phase, "app.py"))
			if err := os.WriteFile(filepath.Join(root, "app.py"), app, 0644); err != nil {
				t.Fatal(err)
			}
			gitCommand("add", "app.py")
			gitCommand("-c", "commit.gpgsign=false", "commit", "--quiet", "-m", "Synthetic shared helper "+phase)
			revision, tree := gitCommand("rev-parse", "HEAD"), gitCommand("rev-parse", "HEAD^{tree}")
			newJudgeClient = func(provider, model, key string) (*judge.Client, error) {
				c, err := judge.New(provider, model, key)
				if err == nil {
					c.UseEndpoint("http://offline-fixture.invalid/decisions", &http.Client{Transport: sharedHelperTransport{bound: i == 1}})
				}
				return c, err
			}
			index := targetTestRead(t, filepath.Join(root, ".git", "index"))
			args := []string{"--checks", filepath.Join(source, "checks.json"), "--repository-id", sharedHelperRepository,
				"--judge", "openai", "--judge-model", "shared-helper-fixture", "--judge-concurrency", "1"}
			if i == 1 {
				args = append(args, "--route", "/one")
			}
			manifest, findings, dir := buildCoverageTestRun(t, "target", args...)
			validateCoveragePair(t, dir, manifest, "")
			var m analysis.RunManifest
			decodeCoverageFixture(t, manifest, &m)
			saved, err := analysis.DecodeRunFindings(findings)
			if err != nil {
				t.Fatal(err)
			}
			if m.Target.Revision == nil || *m.Target.Revision != revision || m.Target.Tree == nil || *m.Target.Tree != tree ||
				gitCommand("status", "--porcelain", "--ignored") != "" ||
				!bytes.Equal(index, targetTestRead(t, filepath.Join(root, ".git", "index"))) ||
				!bytes.Equal(app, targetTestRead(t, filepath.Join(root, "app.py"))) {
				t.Fatal("capture must identify its clean local Git snapshot")
			}
			checkSharedHelperCapture(t, phase, m, saved)
			checkSharedHelperStrategies(t, saved, phase == "before")
			if copyNumber == 0 {
				// The capture is written before it is compared, so the
				// recipe can replace a reference that differs.
				if output := os.Getenv("SCAN_SHARED_HELPER_OUTPUT"); output != "" {
					saveSharedHelperPair(t, output, phase, sharedHelperCapture{manifest, findings})
				}
				checkSharedHelperReference(t, source, phase, m, findings)
				t.Run(phase+" changed bytes", func(t *testing.T) {
					path := filepath.Join(dir, analysis.RunFindingsName)
					if err := os.WriteFile(path, append(bytes.Clone(findings), '\n'), 0644); err != nil {
						t.Fatal(err)
					}
					validateCoveragePair(t, dir, manifest, "digest_mismatch")
					if err := os.WriteFile(path, findings, 0644); err != nil {
						t.Fatal(err)
					}
				})
				if phase == "after" {
					t.Run("after missing exclusion", func(t *testing.T) {
						m.Scope.Applied.Exclusions = slices.DeleteFunc(slices.Clone(m.Scope.Applied.Exclusions), func(entry analysis.InputExclusion) bool {
							return entry.Reason == "entry_not_selected"
						})
						bad, err := analysis.RunCanonicalJSON(m)
						if err != nil {
							t.Fatal(err)
						}
						validateCoveragePair(t, dir, bad, "invalid_reference")
					})
				}
			}

			if copyNumber == 0 {
				first[i] = sharedHelperCapture{manifest, findings}
			} else if !bytes.Equal(first[i].manifest, manifest) || !bytes.Equal(first[i].findings, findings) {
				t.Errorf("canonical %s capture changed across root paths", phase)
			}
		}
		t.Chdir(wd)
	}
}

type sharedHelperCapture struct{ manifest, findings []byte }

func saveSharedHelperPair(t *testing.T, output, phase string, pair sharedHelperCapture) {
	t.Helper()
	if !filepath.IsAbs(output) {
		t.Fatal("SCAN_SHARED_HELPER_OUTPUT requires an absolute scratch directory")
	}
	dir := filepath.Join(output, phase)
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for name, b := range map[string][]byte{analysis.RunManifestName: pair.manifest, analysis.RunFindingsName: pair.findings} {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0644); err != nil {
			t.Fatal(err)
		}
	}
}

type sharedHelperTransport struct{ bound bool }

func (s sharedHelperTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var data struct {
		Questions []struct {
			Name    string                   `json:"name"`
			Choices []struct{ Value string } `json:"choices"`
		} `json:"questions"`
	}
	if err := json.NewDecoder(req.Body).Decode(&data); err != nil {
		return nil, err
	}
	protection, injection, control := "insufficient", "vulnerable", "statement_text"
	if s.bound {
		protection, injection, control = "sufficient", "protected", "data_only"
	}
	values := map[string]string{"validation": "uncertain", "protection": protection, "injection_protection": injection,
		"operation": "runs_sql", "request_control": control}
	answers := make([]map[string]any, 0, len(data.Questions))
	for _, q := range data.Questions {
		choice := values[q.Name]
		if strings.HasPrefix(q.Name, "resolve_") {
			choice = "cite_none"
		}
		if !slices.ContainsFunc(q.Choices, func(v struct{ Value string }) bool { return v.Value == choice }) {
			return nil, fmt.Errorf("unexpected fixture question %q", q.Name)
		}
		answers = append(answers, map[string]any{"type": "choice", "name": q.Name, "choice": choice,
			"probabilities": []map[string]any{{"value": choice, "probability": 1}}})
	}
	b, err := json.Marshal(map[string]any{"model": "shared-helper-fixture", "answers": answers})
	if err != nil {
		return nil, err
	}
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader(b))}, nil
}

func checkSharedHelperCapture(t *testing.T, phase string, m analysis.RunManifest, report *analysis.AnalysisReport) {
	t.Helper()
	repo := m.Target
	before := phase == "before"
	revision, tree := "10451a2a9892173b2bfd09e87a54298524e5a23c", "d180a4cb91afd8d34dd3b29e26309abb9913cd1a"
	checkedIDs := []string{"one-policy", "two-policy"}
	ids := []string{"f074c6edfaff1ca72d07804ef9248186796414ae09a005f21aa3a8f8e55976b2", "b6bbad2d0a8a480af43f9b7554d1d799ac2601ca56ddb0b07ed1c35be127f0b8"}
	wantStatus := "confirmed_vulnerability"
	folded := 1
	if !before {
		revision, tree = "31a1a766ec31ef4d6df5096a66b5ccb76a3988b2", "65c681ee6656e5d35127925f62aee387efd7792d"
		ids = []string{"512da92640ff2eed1498e099a726ae018211ffb78099a708257e702df2d10b91"}
		wantStatus, folded = "protected_for_claim", 0
	}
	if m.Profile != analysis.RunCoverageProfile || m.Artifact.SchemaVersion != 4 || m.Artifact.PresentationVersion != 7 ||
		repo == nil || sharedHelperValue(repo.RepositoryID) != sharedHelperRepository || repo.Worktree != "clean" ||
		sharedHelperValue(repo.Revision) != revision || sharedHelperValue(repo.Tree) != tree ||
		sharedHelperValue(repo.Before.Revision) != revision || sharedHelperValue(repo.After.Revision) != revision ||
		sharedHelperValue(repo.Before.Tree) != tree || sharedHelperValue(repo.After.Tree) != tree ||
		m.Producer.BinarySHA256 == nil || report.Root != "target" ||
		len(sharedHelperEvidenceLimits(m.Limits)) != 0 {
		t.Fatalf("%s capture lost its provenance, profile or portable root label", phase)
	}
	if !slices.Equal(m.Scope.Requested.CheckIDs, checkedIDs) || !slices.Equal(m.Scope.Applied.CheckIDs, checkedIDs) ||
		(before && m.Scope.Requested.Route != nil) || (!before && sharedHelperValue(m.Scope.Requested.Route) != "/one") {
		t.Fatalf("%s capture lost the declared checks or requested scope", phase)
	}
	counts := m.Coverage.Counts
	if counts.Representatives != 1 || counts.FoldedMembers != folded || counts.SelectedEntries != len(ids) ||
		counts.FindingsByStatus[wantStatus] != len(ids) || len(report.Findings) != len(ids) ||
		m.Judgment.Counts.TransportAttempts != len(ids) || m.Judgment.Stop.State != "finished" {
		t.Fatalf("%s caller, group, or assessment counts differ: %+v", phase, counts)
	}
	seen := map[string]bool{}
	for _, row := range m.Coverage.Rows {
		check := sharedHelperValue(row.CheckID)
		if check == "" {
			continue
		}
		if check == "two-policy" && !before {
			if row.State != "excluded" || row.Complete || len(row.UseIDs) != 0 {
				t.Fatal("excluded caller must have no assessment and must remain explicitly incomplete")
			}
		} else if row.State != "observed" || !row.Complete || len(row.UseIDs) != 1 {
			t.Fatalf("%s selected check %s has no complete observation", phase, check)
		}
		if seen[check] {
			t.Fatalf("%s repeats check %s", phase, check)
		}
		seen[check] = true
	}
	if len(seen) != 2 || !seen["one-policy"] || !seen["two-policy"] {
		t.Fatalf("%s captures incomplete check membership", phase)
	}
	for i, id := range ids {
		f := report.Findings[i]
		useID := "candidate:v1:" + id
		if f.UseID != useID || f.ID != "finding:"+useID || f.Status != wantStatus {
			t.Fatalf("%s finding %d differs from the pinned caller", phase, i)
		}
	}
	if before && report.Findings[1].GroupedInto != report.Findings[0].ID {
		t.Fatal("before capture lost its reciprocal display membership")
	}
	t.Logf("%s revision=%s tree=%s findings=%s", phase, revision, tree, m.Artifact.SHA256)
}

// checkSharedHelperReference reports a difference without stopping the test,
// so that with SCAN_SHARED_HELPER_OUTPUT the recipe writes both pairs in one
// run.
func checkSharedHelperReference(t *testing.T, source, phase string, m analysis.RunManifest, findings []byte) {
	t.Helper()
	dir := filepath.Join(source, "reference", phase)
	refFindings := targetTestRead(t, filepath.Join(dir, analysis.RunFindingsName))
	refManifest := targetTestRead(t, filepath.Join(dir, analysis.RunManifestName))
	var ref analysis.RunManifest
	decodeCoverageFixture(t, refManifest, &ref)
	var out, stderr bytes.Buffer
	if code := Run([]string{"--validate-run", dir}, &out, &stderr); code != 0 {
		t.Errorf("%s reference capture exit %d: %s", phase, code, &stderr)
		return
	}
	// The pinned pair is this build's report: the regenerated findings
	// equal it byte for byte, with no field removed.
	if !bytes.Equal(refFindings, findings) || m.Artifact.SHA256 != fmt.Sprintf("%x", sha256.Sum256(findings)) ||
		ref.Artifact.SHA256 != fmt.Sprintf("%x", sha256.Sum256(refFindings)) {
		t.Errorf("%s regenerated findings differ from the pinned capture", phase)
		return
	}
	// Each regenerating executable has its own producer identity, and the
	// limit codes that say which part of it is unknown.
	m.Producer, ref.Producer = analysis.RunProducer{}, analysis.RunProducer{}
	m.Limits = sharedHelperEvidenceLimits(m.Limits)
	ref.Limits = sharedHelperEvidenceLimits(ref.Limits)
	if !reflect.DeepEqual(m, ref) {
		t.Errorf("%s regenerated receipt evidence differs from the pinned capture", phase)
	}
}

// checkSharedHelperStrategies checks that each finding has a strategy that
// fits its status and answers and, when both callers were scanned, that the
// shared helper's query is listed as a shared operation.
func checkSharedHelperStrategies(t *testing.T, saved *analysis.AnalysisReport, bothCallers bool) {
	t.Helper()
	for _, f := range saved.Findings {
		answers := map[string]string{}
		for _, u := range saved.Uses {
			if u.ID == f.UseID && u.Assessment.Status == "completed" {
				answers = u.Assessment.Answers
			}
		}
		if f.Strategy == nil || analysis.ValidateStrategy(f.Strategy, f.Status, answers) != nil {
			t.Fatalf("%s: regenerated finding lacks a valid strategy: %+v", f.ID, f.Strategy)
		}
		if f.Status == "confirmed_vulnerability" && (f.Strategy.Primary == nil || *f.Strategy.Primary != "bind-values") {
			t.Fatalf("%s: confirmed SQL caller strategy %+v", f.ID, f.Strategy)
		}
	}
	if saved.SharedCode == nil || bothCallers != slices.ContainsFunc(saved.SharedCode.Places, func(p analysis.SharedPlace) bool {
		return p.Role == analysis.SharedRoleOperation && p.Counts.Entries == 2
	}) {
		t.Fatalf("regenerated shared code: %+v", saved.SharedCode)
	}
}

func sharedHelperEvidenceLimits(limits []string) []string {
	return slices.DeleteFunc(slices.Clone(limits), func(limit string) bool {
		return limit == "build_revision_unknown" || limit == "scanner_version_unknown" || limit == "binary_sha256_unknown"
	})
}

func sharedHelperValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

var sharedHelperPinnedFiles = []string{
	"before/app.py",
	"after/app.py",
	"checks.json",
	"reference/before/findings.json",
	"reference/before/scan-run.json",
	"reference/after/findings.json",
	"reference/after/scan-run.json",
}

func testSharedHelperPinnedProducer(t *testing.T, source fs.FS) {
	t.Helper()
	clone := fstest.MapFS{}
	for _, name := range append(slices.Clone(sharedHelperPinnedFiles), "SHA256SUMS") {
		data, err := fs.ReadFile(source, name)
		if err != nil {
			t.Fatal(err)
		}
		clone[name] = &fstest.MapFile{Data: data}
	}
	const manifestName = "reference/before/scan-run.json"
	var m analysis.RunManifest
	decodeCoverageFixture(t, clone[manifestName].Data, &m)
	digest := strings.Repeat("a", 64)
	m.Producer.BinarySHA256 = &digest
	changed, err := analysis.RunCanonicalJSON(m)
	if err != nil {
		t.Fatal(err)
	}
	clone[manifestName].Data = changed
	dir := t.TempDir()
	writeCoverageFixture(t, dir, analysis.RunFindingsName, string(clone["reference/before/findings.json"].Data))
	validateCoveragePair(t, dir, changed, "")
	if err := checkSharedHelperDigests(clone); err == nil || !strings.Contains(err.Error(), manifestName) {
		t.Errorf("expected checksum rejection for the modified frozen producer, got %v", err)
	}
}

func checkSharedHelperDigests(source fs.FS) error {
	sums, err := fs.ReadFile(source, "SHA256SUMS")
	if err != nil {
		return err
	}
	lines := strings.Split(string(sums), "\n")
	if len(lines) != len(sharedHelperPinnedFiles)+1 || lines[len(lines)-1] != "" {
		return fmt.Errorf("SHA256SUMS must list exactly the shared helper's pinned files")
	}
	for i, name := range sharedHelperPinnedFiles {
		raw, err := fs.ReadFile(source, name)
		if err != nil {
			return err
		}
		if lines[i] != fmt.Sprintf("%x  %s", sha256.Sum256(raw), name) {
			return fmt.Errorf("SHA256SUMS mismatch for %s", name)
		}
	}
	return nil
}

// judgedShareRefusal is what both readers say about a judged run that does not
// record the follow-up share 100, under the code invalid_reference.
const judgedShareRefusal = "invalid_reference: judgment.caps: a judged run records follow_up_percent 100"

// TestJudgedRunShare: a judged run records the follow-up share 100. Any other
// share, lower, higher or negative, is a cap that contradicts the run:
// --validate-run and the pair export refuse it with invalid_reference, the
// same answer for each share, and write nothing. The Agent's
// TestJudgedRunShare refuses the same shares with the same text.
func TestJudgedRunShare(t *testing.T) {
	reference := filepath.Join("..", "testdata", "remediation", "shared-helper", "reference", "before")
	findings := targetTestRead(t, filepath.Join(reference, analysis.RunFindingsName))
	manifest := targetTestRead(t, filepath.Join(reference, analysis.RunManifestName))
	for _, share := range []string{"25", "0", "50", "99", "-5"} {
		dir := t.TempDir()
		writeCoverageFixture(t, dir, analysis.RunFindingsName, string(findings))
		changed := bytes.Replace(manifest, []byte(`"follow_up_percent":100`), []byte(`"follow_up_percent":`+share), 1)
		if bytes.Equal(changed, manifest) {
			t.Fatal("the reference records no share of 100")
		}
		writeCoverageFixture(t, dir, analysis.RunManifestName, string(changed))
		want := "scan: " + judgedShareRefusal + "\n"
		for _, args := range [][]string{
			{"--validate-run", dir},
			{"--export-html", filepath.Join(dir, analysis.RunFindingsName), "--run-manifest-file", filepath.Join(dir, analysis.RunManifestName)},
		} {
			var out, stderr bytes.Buffer
			if code := Run(args, &out, &stderr); code != 1 || out.Len() != 0 || stderr.String() != want {
				t.Errorf("share %s, %s: exit %d, %d bytes, stderr %q, want %q", share, args[0], code, out.Len(), stderr.String(), want)
			}
		}
	}
}
