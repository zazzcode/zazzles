package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/schema"
	"github.com/zazzcode/zazzles/audit/internal/testgraph"
)

func TestRawReplayDigest(t *testing.T) {
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	out := filepath.Join(dir, "out")
	recommendationRun(t, env, target, out)
	m := runManifest(t, out)
	if m.Digest == nil || m.Dependencies == nil || m.Digest.SHA256 != digest(get(t, filepath.Join(out, digestName))) ||
		m.Dependencies.SHA256 != digest(get(t, filepath.Join(out, dependenciesName))) {
		t.Fatalf("run.json digest references %+v %+v", m.Digest, m.Dependencies)
	}
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", out, "--out", replay)
	for _, name := range []string{digestName, dependenciesName} {
		if !bytes.Equal(get(t, filepath.Join(out, name)), get(t, filepath.Join(replay, name))) {
			t.Errorf("raw replay did not reproduce %s byte for byte", name)
		}
	}
	if mode, err := schema.ValidateBundle(replay, recommendationEvaluator); err != nil || mode != schema.Current {
		t.Fatalf("replayed bundle: %s %v", mode, err)
	}
}

// withoutDigestReferences rewrites run.json without the digest references, as an earlier build
// wrote it.
func withoutDigestReferences(t *testing.T, out string) {
	t.Helper()
	path := filepath.Join(out, "raw", "run.json")
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(get(t, path), &doc); err != nil {
		t.Fatal(err)
	}
	delete(doc, "digest")
	delete(doc, "dependencies")
	m, err := readManifest(get(t, path))
	if err != nil {
		t.Fatal(err)
	}
	m.Digest, m.Dependencies = nil, nil
	var buf bytes.Buffer
	e := json.NewEncoder(&buf)
	e.SetIndent("", "  ")
	if err := e.Encode(m); err != nil {
		t.Fatal(err)
	}
	put(t, path, buf.Bytes())
}

func TestDigestOnEnrichAndReport(t *testing.T) {
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	original := filepath.Join(dir, "original")
	recommendationRun(t, env, target, original)
	wantMarkdown, wantRecords := get(t, filepath.Join(original, digestName)), get(t, filepath.Join(original, dependenciesName))
	normal := expect(t, 0, env, "report", "--out", original)

	t.Run("enrich builds and records both files", func(t *testing.T) {
		out := filepath.Join(t.TempDir(), "out")
		copyTree(t, original, out)
		for _, name := range []string{digestName, dependenciesName} {
			if err := os.Remove(filepath.Join(out, name)); err != nil {
				t.Fatal(err)
			}
		}
		withoutDigestReferences(t, out)
		expect(t, 0, env, "enrich", "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0")
		m := runManifest(t, out)
		if m.Digest == nil || m.Dependencies == nil || m.Dependencies.SHA256 != digest(get(t, filepath.Join(out, dependenciesName))) {
			t.Fatalf("enrich did not record the digest: %+v %+v", m.Digest, m.Dependencies)
		}
	})
	t.Run("report re-renders from the stored records", func(t *testing.T) {
		out := filepath.Join(t.TempDir(), "out")
		copyTree(t, original, out)
		records := filepath.Join(out, dependenciesName)
		before, _ := os.Stat(records)
		put(t, filepath.Join(out, digestName), []byte("stale\n"))
		result := expect(t, 0, env, "report", "--out", out)
		after, _ := os.Stat(records)
		if !bytes.Equal(get(t, filepath.Join(out, digestName)), wantMarkdown) || !after.ModTime().Equal(before.ModTime()) ||
			!bytes.Equal(get(t, records), wantRecords) {
			t.Fatal("report did not re-render digest.md byte-identically from the untouched records")
		}
		if !strings.HasSuffix(strings.TrimSpace(result.stdout), filepath.Join(filepath.Base(out), digestName)) || !strings.Contains(result.stdout, "See ") {
			t.Fatalf("report did not print the verdict line: %s", result.stdout)
		}
	})
	t.Run("report builds both files for a bundle without records", func(t *testing.T) {
		out := filepath.Join(t.TempDir(), "out")
		copyTree(t, original, out)
		for _, name := range []string{digestName, dependenciesName} {
			if err := os.Remove(filepath.Join(out, name)); err != nil {
				t.Fatal(err)
			}
		}
		withoutDigestReferences(t, out)
		expect(t, 0, env, "report", "--out", out)
		if !bytes.Equal(get(t, filepath.Join(out, digestName)), wantMarkdown) || !bytes.Equal(get(t, filepath.Join(out, dependenciesName)), wantRecords) {
			t.Fatal("report built different files")
		}
		if m := runManifest(t, out); m.Digest == nil || m.Dependencies == nil || m.Dependencies.SHA256 != digest(wantRecords) {
			t.Fatalf("report did not record the files: %+v", m.Dependencies)
		}
		if mode, err := schema.ValidateBundle(out, recommendationEvaluator); err != nil || mode != schema.Current {
			t.Fatalf("bundle after report: %s %v", mode, err)
		}
	})
	for _, damage := range []string{"missing raw", "failing digests"} {
		t.Run("report without intact raw: "+damage, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "out")
			copyTree(t, original, out)
			for _, name := range []string{digestName, dependenciesName} {
				if err := os.Remove(filepath.Join(out, name)); err != nil {
					t.Fatal(err)
				}
			}
			withoutDigestReferences(t, out)
			if damage == "missing raw" {
				if err := os.RemoveAll(filepath.Join(out, "raw")); err != nil {
					t.Fatal(err)
				}
			} else {
				lock := filepath.Join(out, "raw", "projects", "1", "package-lock.json")
				put(t, lock, append(get(t, lock), ' '))
			}
			result := invoke(env, "report", "--out", out)
			if result.code != normal.code {
				t.Fatalf("exit %d, want %d", result.code, normal.code)
			}
			if strings.Count(result.stderr, "digest: not written") != 1 {
				t.Fatalf("stderr: %q", result.stderr)
			}
			for _, name := range []string{digestName, dependenciesName} {
				if _, err := os.Stat(filepath.Join(out, name)); !os.IsNotExist(err) {
					t.Errorf("%s was written", name)
				}
			}
		})
	}
}

func TestDigestBuildFailureIsRecorded(t *testing.T) {
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	normal := filepath.Join(dir, "normal")
	recommendationRun(t, env, target, normal)
	saved := buildRecords
	t.Cleanup(func() { buildRecords = saved })
	buildRecords = func(in depdigest.Input) depdigest.Result {
		r := saved(in)
		r.Unbalanced, r.Records = "a covered copy of project . is not cleared by any plan action", nil
		return r
	}
	out := filepath.Join(dir, "out")
	args := []string{"run", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0"}
	result := invoke(env, args...)
	if result.code != 0 {
		t.Fatalf("exit %d, want the exit code of the same run with a digest (0): %s", result.code, result.stderr)
	}
	if strings.Count(result.stderr, "digest: not written") != 1 || strings.Contains(result.stdout, "See ") {
		t.Fatalf("stdout %q stderr %q", result.stdout, result.stderr)
	}
	for _, name := range []string{digestName, dependenciesName} {
		if _, err := os.Stat(filepath.Join(out, name)); !os.IsNotExist(err) {
			t.Errorf("%s was written", name)
		}
	}
	m := runManifest(t, out)
	if !slices.Contains(m.Limits, digestUnbalanced) || m.Digest != nil || m.Dependencies != nil {
		t.Fatalf("run.json limits %v digest %+v", m.Limits, m.Digest)
	}
	// The limit describes the publish, not the evidence: a raw replay with a working builder
	// writes both files and drops it.
	buildRecords = saved
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", out, "--out", replay)
	if m := runManifest(t, replay); slices.Contains(m.Limits, digestUnbalanced) || m.Digest == nil {
		t.Fatalf("replay limits %v", m.Limits)
	}
	if !bytes.Equal(get(t, filepath.Join(normal, "findings.json")), get(t, filepath.Join(replay, "findings.json"))) {
		t.Fatal("the digest limit leaked into findings.json")
	}
}

func TestFinishPrintsVerdict(t *testing.T) {
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	out := filepath.Join(dir, "out")
	args := []string{"run", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0"}
	result := expect(t, 0, env, args...)
	canonical, err := canonicalOutput(out)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(result.stdout), "\n")
	if len(lines) != 2 || lines[0] != filepath.Join(canonical, "report.html") ||
		lines[1] != "3 affected copies (3 prod): 3 planned in 1 rows, 0 left. See "+filepath.Join(canonical, digestName) {
		t.Fatalf("stdout:\n%s", result.stdout)
	}
	h := depdigest.Header{Projects: []depdigest.ProjectHeader{
		{Dir: ".", Ecosystem: "npm", State: 1, Affected: 4, ByScope: map[string]int{"prod": 1}},
		{Dir: "services/php", Ecosystem: "php", State: 3, Reason: "unsupported: ecosystem"},
	}}
	line := h.ConsoleLine(nil, "audit-out/digest.md")
	if line != "4 affected copies in computed projects (1 prod): 0 planned in 0 rows, 4 left; `services/php` not computed (unsupported: ecosystem). See audit-out/digest.md" {
		t.Fatalf("line %q", line)
	}
	var stdout, stderr bytes.Buffer
	finishWith(model.Findings{}, out, digestSummary{}, &stdout, &stderr)
	if strings.Contains(stdout.String(), "See ") {
		t.Fatal("a verdict line was printed without a digest")
	}
}

func TestDigestSizeBudget(t *testing.T) {
	fakeTools(t)
	dir := t.TempDir()
	graph := testgraph.Build(30, 190, 700)
	target := filepath.Join(dir, "target")
	put(t, filepath.Join(target, "package.json"), graph.Manifest)
	put(t, filepath.Join(target, "package-lock.json"), graph.Lockfile)
	put(t, filepath.Join(dir, "audit.json"), graph.Audit)
	env := testEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = graph.Registry()
	out := filepath.Join(dir, "out")
	audit := filepath.Join(dir, "audit.json")
	expect(t, 0, env, "ingest", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0",
		"--no-cache", "--npm-all", audit, "--npm-prod", audit)
	md, records := fileSize(t, filepath.Join(out, digestName)), fileSize(t, filepath.Join(out, dependenciesName))
	decoded, err := depdigest.Decode(get(t, filepath.Join(out, dependenciesName)))
	if err != nil {
		t.Fatal(err)
	}
	largest := 0
	for _, line := range bytes.Split(get(t, filepath.Join(out, dependenciesName)), []byte("\n")) {
		largest = max(largest, len(line))
	}
	t.Logf("30 dependencies, 190 affected copies: digest.md %d bytes (target 20480, cap 32768); dependencies.jsonl %d bytes, %d records, largest %d bytes",
		md, records, len(decoded), largest)
	if md > depdigest.DigestLimit || records > 150_000 || largest > depdigest.RecordLimit {
		t.Fatalf("digest.md %d bytes, dependencies.jsonl %d bytes, largest record %d bytes", md, records, largest)
	}
}

// TestDigestOverCapRecorded checks run.json records over_cap for a digest written whole.
func TestDigestOverCapRecorded(t *testing.T) {
	var m manifest
	digestOutput{markdown: []byte("x\n"), records: []byte("{}\n"), overCap: true}.record(&m)
	if m.Digest == nil || !m.Digest.OverCap || m.Dependencies == nil || slices.Contains(m.Limits, digestUnbalanced) {
		t.Fatalf("manifest %+v %+v %v", m.Digest, m.Dependencies, m.Limits)
	}
	digestOutput{unbalanced: true}.record(&m)
	if m.Digest != nil || m.Dependencies != nil || !slices.Equal(m.Limits, []string{digestUnbalanced}) {
		t.Fatalf("unbalanced manifest %+v %v", m.Digest, m.Limits)
	}
}

// TestReportRerenderSkipsTrials checks that re-rendering stored records prepares no trial
// replay and leaves run.json's digest hash matching the file.
func TestReportRerenderSkipsTrials(t *testing.T) {
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	out := filepath.Join(dir, "out")
	recommendationRun(t, env, target, out)
	put(t, filepath.Join(out, digestName), []byte("stale\n"))
	stale := runManifest(t, out)
	stale.Digest.SHA256 = strings.Repeat("0", 64)
	if err := writeRunManifest(out, stale); err != nil {
		t.Fatal(err)
	}
	before := trialReplays.Load()
	expect(t, 0, env, "report", "--out", out)
	if trialReplays.Load() != before {
		t.Fatal("report prepared a trial replay to re-render stored records")
	}
	m := runManifest(t, out)
	if m.Digest == nil || m.Digest.SHA256 != digest(get(t, filepath.Join(out, digestName))) {
		t.Fatalf("run.json digest %+v does not match digest.md", m.Digest)
	}
	if mode, err := schema.ValidateBundle(out, recommendationEvaluator); err != nil || mode != schema.Current {
		t.Fatalf("bundle after report: %s %v", mode, err)
	}
}

// TestDigestRecordOverCapIsRecorded checks the over-cap failure is recorded with its own limit
// code, writes neither file, keeps the exit code and is removed from limits on read.
func TestDigestRecordOverCapIsRecorded(t *testing.T) {
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	saved := buildRecords
	t.Cleanup(func() { buildRecords = saved })
	buildRecords = func(in depdigest.Input) depdigest.Result {
		r := saved(in)
		r.Unbalanced, r.Limit, r.Records = "record x exceeds 4,096 bytes after every cap", depdigest.LimitOverCap, nil
		return r
	}
	out := filepath.Join(dir, "out")
	result := invoke(env, "run", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0")
	if result.code != 0 || strings.Count(result.stderr, "digest: not written ("+digestOverCap+")") != 1 {
		t.Fatalf("exit %d stderr %q", result.code, result.stderr)
	}
	if _, err := os.Stat(filepath.Join(out, digestName)); !os.IsNotExist(err) {
		t.Fatal("digest.md was written")
	}
	if m := runManifest(t, out); !slices.Contains(m.Limits, digestOverCap) || slices.Contains(m.Limits, digestUnbalanced) {
		t.Fatalf("limits %v", m.Limits)
	}
	buildRecords = saved
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", out, "--out", replay)
	if m := runManifest(t, replay); slices.Contains(m.Limits, digestOverCap) || m.Digest == nil {
		t.Fatalf("replay limits %v", m.Limits)
	}
}
