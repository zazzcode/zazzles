package comparison

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	auditcli "github.com/zazzcode/zazzles/audit/cli"
)

func TestSnapshotUsesOnlyReferencedRawEvidence(t *testing.T) {
	req, _ := frozenAuditPair(t)
	unrelated := filepath.Join(req.BeforeBundle, "raw", "unrelated")
	if err := os.Mkdir(unrelated, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(req.BeforeBundle, "findings.json"), filepath.Join(unrelated, "symlink")); err != nil {
		t.Fatal(err)
	}
	out, err := Compare(req)
	if err != nil || !out.Qualified || len(out.Cleared) != 1 {
		t.Fatalf("unrelated raw entry affected comparison: %v, %v", out.Qualified, err)
	}
}

func TestSnapshotLegacyRawLayout(t *testing.T) {
	legacy := filepath.Join(auditTestData, "recommendations", "legacy08", "raw")
	current := filepath.Join(auditTestData, "recommendations", "bundle")
	s, err := captureBundle(legacy, t.TempDir())
	if err != nil || s.findings != legacyFindings || !validDigest(s.digests[s.findings]) {
		t.Fatalf("legacy findings path = %q, %v", s.findings, err)
	}
	a, b, err := Discover(legacy, current)
	if err != nil || !validID(a, "s-") || !validID(b, "s-") || a == b {
		t.Fatalf("legacy and current side IDs = %q, %q, %v", a, b, err)
	}
}

func TestSnapshotAggregateLimits(t *testing.T) {
	req, _ := frozenAuditPair(t)
	run := mustRead(t, filepath.Join(req.BeforeBundle, "raw", "run.json"))
	findings := mustRead(t, filepath.Join(req.BeforeBundle, "findings.json"))
	for name, tc := range map[string]snapshotLimits{
		"file count": {files: 1, bytes: 1 << 20},
		"byte":       {files: 100, bytes: int64(max(len(run), len(findings)))},
	} {
		_, err := captureBoundedBundle(req.BeforeBundle, t.TempDir(), tc)
		if err == nil || !strings.Contains(err.Error(), "aggregate snapshot "+name+" limit") {
			t.Errorf("%s limit error = %v", name, err)
		}
	}
}

func TestSnapshotRejectsMissingOrLinkedReference(t *testing.T) {
	req, _ := frozenAuditPair(t)
	evidence := filepath.Join(req.BeforeBundle, "raw", "comparison-context.json")
	moved := filepath.Join(t.TempDir(), "capture.json")
	if err := os.Rename(evidence, moved); err != nil {
		t.Fatal(err)
	}
	if out, err := Compare(req); err == nil || len(out.Parts) != 0 {
		t.Fatalf("missing referenced capture accepted: %+v, %v", out, err)
	}
	if err := os.Symlink(moved, evidence); err != nil {
		t.Fatal(err)
	}
	if out, err := Compare(req); err == nil || len(out.Parts) != 0 {
		t.Fatalf("linked referenced capture accepted: %+v, %v", out, err)
	}
}

func TestValidateBaselineContext(t *testing.T) {
	req, _ := frozenAuditPair(t)
	manifest := filepath.Join(req.BeforeBundle, "raw", "run.json")
	digest := sum(mustRead(t, manifest))
	if err := ValidateBaselineContext(req.BeforeBundle, digest, *req.Context); err != nil {
		t.Fatal(err)
	}
	wrong := *req.Context
	wrong.FeedFixture += "-alternate"
	if err := ValidateBaselineContext(req.BeforeBundle, digest, wrong); err == nil {
		t.Fatal("accepted a different declared fixture")
	}
	if err := ValidateBaselineContext(req.AfterBundle, digest, *req.Context); err == nil {
		t.Fatal("accepted a substituted manifest with the same fixture")
	}
}

func TestFrozenPassReceiptCoverage(t *testing.T) {
	req, _ := frozenAuditPair(t)
	manifest := filepath.Join(req.AfterBundle, "raw", "run.json")
	name := filepath.Join(req.AfterBundle, "raw", "comparison-context.json")
	manifestBytes, contextBytes := mustRead(t, manifest), mustRead(t, name)
	for _, tc := range []struct {
		name  string
		edit  func(origin, project map[string]any, receipts []any)
		valid bool
	}{
		{"reordered distinct receipts", func(_, _ map[string]any, receipts []any) {
			receipts[0], receipts[1] = receipts[1], receipts[0]
		}, true},
		{"missing receipt", func(origin, _ map[string]any, receipts []any) {
			origin["receipts"] = receipts[:1]
		}, false},
		{"duplicate request", func(_, _ map[string]any, receipts []any) {
			receipts[1] = receipts[0]
		}, false},
		{"excess receipt with matching response", func(origin, _ map[string]any, receipts []any) {
			origin["receipts"] = append(receipts, map[string]any{
				"request_sha256":  strings.Repeat("1", 64),
				"response_sha256": receipts[0].(map[string]any)["response_sha256"],
				"fixture_sha256":  origin["feed_fixture_sha256"],
			})
		}, false},
		{"unrelated receipt response", func(_, _ map[string]any, receipts []any) {
			receipts[1].(map[string]any)["response_sha256"] = strings.Repeat("1", 64)
		}, false},
		{"wrong receipt fixture", func(_, _ map[string]any, receipts []any) {
			receipts[1].(map[string]any)["fixture_sha256"] = strings.Repeat("1", 64)
		}, false},
		{"substituted observed scope", func(_, project map[string]any, _ []any) {
			passes := project["passes"].([]any)
			passes[1].(map[string]any)["scope"] = passes[0].(map[string]any)["scope"]
		}, false},
		{"substituted observed project", func(_, project map[string]any, _ []any) {
			project["dir"] = "unrelated"
		}, false},
		{"substituted observed response", func(_, project map[string]any, _ []any) {
			project["passes"].([]any)[1].(map[string]any)["response_sha256"] = strings.Repeat("1", 64)
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var captured, record map[string]any
			if err := json.Unmarshal(contextBytes, &captured); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(manifestBytes, &record); err != nil {
				t.Fatal(err)
			}
			origin := captured["declared"].(map[string]any)["evidence_origin"].(map[string]any)
			receipts := origin["receipts"].([]any)
			if len(receipts) != 2 || receipts[0].(map[string]any)["response_sha256"] != receipts[1].(map[string]any)["response_sha256"] {
				t.Fatal("the fixture must contain identical all and production responses")
			}
			project := captured["observed"].(map[string]any)["projects"].([]any)[0].(map[string]any)
			tc.edit(origin, project, receipts)
			writeJSON(t, name, captured)
			record["comparison_context"].(map[string]any)["sha256"] = sum(mustRead(t, name))
			writeJSON(t, manifest, record)
			if err := ValidateBaselineContext(req.AfterBundle, sum(mustRead(t, manifest)), *req.Context); (err == nil) != tc.valid {
				t.Errorf("baseline validation valid=%v, error=%v", tc.valid, err)
			}
			changed := req
			var err error
			_, changed.AfterID, err = Discover(req.BeforeBundle, req.AfterBundle)
			if err != nil {
				t.Fatal(err)
			}
			out, err := Compare(changed)
			if tc.valid && (err != nil || !out.Qualified) || !tc.valid && (err == nil || len(out.Parts) != 0 || out.Qualified) {
				t.Errorf("comparison valid=%v, error=%v, parts=%d, qualified=%v", tc.valid, err, len(out.Parts), out.Qualified)
			}
		})
	}
}

func TestUnpinnedFrozenComparisonIsDescriptive(t *testing.T) {
	req, _ := frozenAuditPair(t)
	req.Context = nil
	out, err := Compare(req)
	if err != nil || out.Qualified || len(out.Cleared) != 1 {
		t.Fatalf("unpinned comparison: error=%v, qualified=%v, clears=%v", err, out.Qualified, out.Cleared)
	}
}

// A Yarn project's bundle references its declarations file, which Audit needs to read the
// lockfile's copies; the snapshot copies it, so Audit's check of the copied bundle passes.
func TestSnapshotCopiesYarnDeclarations(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	journey := filepath.Join(auditTestData, "yarn-commands", "journey")
	for name, source := range map[string]string{"package.json": "package.json", "yarn.lock": filepath.Join("4", "yarn.lock")} {
		if err := os.MkdirAll(target, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(target, name), mustRead(t, filepath.Join(journey, source)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var packages []string
	for _, name := range []string{"zz-child", "zz-parent", "zz-tool"} {
		packages = append(packages, `{"package":{"name":"`+name+`","version":"1.0.0","ecosystem":"npm","purl":"pkg:npm/`+name+`@1.0.0"}}`)
	}
	osv := filepath.Join(dir, "all.json")
	if err := os.WriteFile(osv, []byte(`{"results":[{"source":{"path":"yarn.lock","type":"lockfile"},"packages":[`+strings.Join(packages, ",")+`]}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("XDG_CACHE_HOME", dir)
	bundle := filepath.Join(dir, "bundle")
	var stdout, stderr bytes.Buffer
	args := []string{"ingest", "--target", target, "--out", bundle, "--offline", "--osv-yarn", ".=" + osv, "--tool-version", "osv-scanner=2.7.1"}
	if exit := auditcli.Run(args, auditcli.Env{}, &stdout, &stderr); exit != 0 {
		t.Fatalf("Audit ingest exit %d: %s %s", exit, stdout.String(), stderr.String())
	}
	var manifest struct {
		Projects []struct {
			YarnDeclarations *fileRef `json:"yarn_declarations"`
		} `json:"projects"`
	}
	if err := json.Unmarshal(mustRead(t, filepath.Join(bundle, "raw", "run.json")), &manifest); err != nil || len(manifest.Projects) != 1 || manifest.Projects[0].YarnDeclarations == nil {
		t.Fatalf("the bundle references no Yarn declarations: %+v, %v", manifest, err)
	}
	ref := manifest.Projects[0].YarnDeclarations
	s, err := captureBundle(bundle, t.TempDir())
	if err != nil || s.digests[ref.Path] != ref.SHA256 {
		t.Fatalf("snapshot of %s: digest %q, want %q, %v", ref.Path, s.digests[ref.Path], ref.SHA256, err)
	}
	if before, after, err := Discover(bundle, bundle); err != nil || before != after {
		t.Fatalf("Audit's check of the copied Yarn bundle: %q %q %v", before, after, err)
	}
}

// A Maven project's bundle references its inventory, which Audit reads in place of a lockfile. The
// snapshot copies it.
func TestSnapshotCopiesInventory(t *testing.T) {
	const name = "raw/projects/1/inventory.json"
	bundle := filepath.Join(auditTestData, "maven", "inventory-bundle")
	want := mustRead(t, filepath.Join(bundle, filepath.FromSlash(name)))
	dir := t.TempDir()
	s, err := captureBundle(bundle, dir)
	if err != nil || s.digests[name] != sum(want) {
		t.Fatalf("snapshot of %s: digest %q, want %q, %v", name, s.digests[name], sum(want), err)
	}
	if !bytes.Equal(mustRead(t, filepath.Join(dir, filepath.FromSlash(name))), want) {
		t.Error("the copied inventory differs")
	}
}

// The scanner's configuration that a pass over an inventory used is copied too.
func TestSnapshotCopiesScannerConfig(t *testing.T) {
	const name = "raw/projects/1/source-1"
	bundle := t.TempDir()
	if err := os.CopyFS(bundle, os.DirFS(filepath.Join(auditTestData, "maven", "inventory-bundle"))); err != nil {
		t.Fatal(err)
	}
	config := []byte("# none\n")
	if err := os.WriteFile(filepath.Join(bundle, filepath.FromSlash(name)), config, 0o600); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(bundle, "raw", "run.json")
	var run map[string]any
	if err := json.Unmarshal(mustRead(t, file), &run); err != nil {
		t.Fatal(err)
	}
	run["projects"].([]any)[0].(map[string]any)["sources"] = []any{map[string]any{"source": "osv-scanner.toml",
		"raw": map[string]string{"path": name, "sha256": sum(config), "scope": "source"}}}
	data, err := json.Marshal(run)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, data, 0o600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if s, err := captureBundle(bundle, dir); err != nil || s.digests[name] != sum(config) {
		t.Fatalf("snapshot of %s: %v", name, err)
	}
	if !bytes.Equal(mustRead(t, filepath.Join(dir, filepath.FromSlash(name))), config) {
		t.Error("the copied configuration differs")
	}
}

// A manager whose detector saves one pass for every scope (intake's one-pass rule, today Yarn's
// OSV-Scanner pass with scope all) proves both scopes with that one successful pass; npm and
// pnpm still need an all and a prod pass, and a failed or missing all pass still holds.
func TestScopeHoldsOnePass(t *testing.T) {
	pass := func(scope string, exit int, reason string) map[string]any {
		return map[string]any{"scope": scope, "exit": exit, "reason": reason, "input": map[string]string{"path": "x", "sha256": "y"}}
	}
	for _, tc := range []struct {
		name, ecosystem string
		passes          []map[string]any
		held            bool
	}{
		{"yarn one all pass", "yarn", []map[string]any{pass("all", 1, "")}, false},
		{"yarn clean all pass", "yarn", []map[string]any{pass("all", 0, "")}, false},
		{"yarn failed all pass", "yarn", []map[string]any{pass("all", 255, "")}, true},
		{"yarn all pass with a reason", "yarn", []map[string]any{pass("all", 1, "timeout")}, true},
		{"yarn no pass", "yarn", nil, true},
		{"yarn prod pass only", "yarn", []map[string]any{pass("prod", 1, "")}, true},
		{"npm all pass only", "npm", []map[string]any{pass("all", 1, "")}, true},
		{"pnpm all pass only", "pnpm", []map[string]any{pass("all", 0, "")}, true},
		{"npm both passes", "npm", []map[string]any{pass("all", 1, ""), pass("prod", 0, "")}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(map[string]any{"projects": []any{map[string]any{
				"project": map[string]any{"dir": ".", "ecosystem": tc.ecosystem}, "passes": tc.passes,
			}}})
			if err != nil {
				t.Fatal(err)
			}
			var s snapshot
			if err := json.Unmarshal(raw, &s.manifest); err != nil {
				t.Fatal(err)
			}
			holds := s.scopeHolds("after", []project{{Dir: ".", Ecosystem: tc.ecosystem}})
			want := []string{"after_scope_pair_unproven:" + projectKey(".", tc.ecosystem)}
			if tc.held != (len(holds) != 0) || tc.held && !slices.Equal(holds, want) {
				t.Errorf("holds %v, held %t", holds, tc.held)
			}
		})
	}
}
