package nativecandidate

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

// The synthetic nested copy stays vulnerable in base, upgrades in fix-one, and
// loses its feed entry without changing version in feed-drop. The fixed state
// also introduces an unrelated advisory; the phase must hold even if met.
func TestCandidateAuditContract(t *testing.T) {
	binary := os.Getenv("ZAZZLES_AUDIT_BIN")
	if binary == "" {
		t.Skip("set ZAZZLES_AUDIT_BIN to the built Audit CLI")
	}
	dir := t.TempDir()
	fixtures := "../../../audit/testdata"
	write := func(path string, data []byte, mode os.FileMode) {
		t.Helper()
		if err := os.WriteFile(path, data, mode); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "bin"), 0700); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(dir, "bin/npm-cli.js"), nil, 0600)
	script, err := os.ReadFile(filepath.Join(fixtures, "fake-tools/tool.sh"))
	if err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(dir, "npm"), script, 0700)
	run := func(args ...string) []byte {
		t.Helper()
		cmd := exec.Command(binary, args...)
		cmd.Env = []string{"PATH=" + dir, "HOME=" + dir, "FAKE_LOG=" + filepath.Join(dir, "calls")}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("fixture Audit %s: %v: %s", args[0], err, out)
		}
		return out
	}
	bundle := func(name string) string {
		t.Helper()
		target := filepath.Join(dir, "input-"+name)
		if err := os.CopyFS(target, os.DirFS(filepath.Join(fixtures, "compare/npm", name))); err != nil {
			t.Fatal(err)
		}
		// This synthetic detached HEAD lets the lower CLI record a parent revision.
		if err := os.Mkdir(filepath.Join(target, ".git"), 0700); err != nil {
			t.Fatal(err)
		}
		write(filepath.Join(target, ".git", "HEAD"), []byte(fixtureRequest().Parent+"\n"), 0600)
		out := filepath.Join(dir, "bundle-"+name)
		run("run", "--offline", "--no-input", "--target", target, "--out", out, "--comparison-context", filepath.Join(fixtures, "compare/contexts/npm.json"))
		return out
	}
	base := bundle("base")
	var header struct {
		BeforeID string `json:"before_id"`
	}
	if err := json.Unmarshal(run("compare", "--before", base, "--after", base), &header); err != nil {
		t.Fatal(err)
	}
	objective := filepath.Join(dir, "objective.json")
	doc, err := json.Marshal(map[string]any{
		"schema": "zazzles.audit.comparison-objective/v1", "kind": "bounded", "scope": "all", "before_id": header.BeforeID,
		"projects": []map[string]any{{"dir": ".", "ecosystem": "npm", "members": []string{"."}}},
		"targets":  []map[string]string{{"dir": ".", "ecosystem": "npm", "unit": "copy", "id": "c-b28e7c700a", "advisory": "GHSA-aaaa-aaaa-aaaa"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	write(objective, doc, 0600)
	client := AuditClient{Binary: binary}
	for _, tc := range []struct {
		name, result           string
		regressions, undecided int
	}{
		{"base", "open", 0, 0}, {"fix-one", "met_in_compared_state", 1, 0}, {"feed-drop", "inconclusive", 0, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			after := base
			if tc.name != "base" {
				after = bundle(tc.name)
			}
			pair := AuditPair{Before: base, After: after, Objective: objective}
			ref, err := client.Compare(context.Background(), pair, header.BeforeID)
			if err != nil {
				t.Fatal(err)
			}
			if ref.Result != tc.result || ref.Regressions != tc.regressions || ref.Inconclusive != tc.undecided {
				t.Fatalf("compared state = %+v", ref)
			}
			if err := client.Verify(context.Background(), pair, ref); err != nil {
				t.Fatal(err)
			}
			if len(ref.Rows) != 1 {
				t.Fatalf("target rows: %v", ref.Rows)
			}
			row, err := client.Row(context.Background(), pair, ref.Rows[0])
			if err != nil || row.ID != ref.Rows[0] {
				t.Fatalf("row with public Audit ID: %+v %v", row, err)
			}
			if tc.name == "base" {
				req := fixtureRequest()
				req.InputRoot, req.Baseline, req.Objective = "input-base", "bundle-base", "objective.json"
				req.ObjectiveSHA256, req.BeforeID = digest(doc), header.BeforeID
				req.Targets[0].Row, req.Targets[0].Name = row.ID, "vuln"
				req.Runtime, req.Platform, req.Lineage = "node 24", "linux-x64", "lineage-compare-npm"
				req.PolicyID = digest([]byte(`{"class":"saved_outputs"}`))
				for i, in := range req.Inputs {
					b, err := os.ReadFile(filepath.Join(dir, req.InputRoot, in.Path))
					if err != nil {
						t.Fatal(err)
					}
					req.Inputs[i].SHA256 = digest(b)
				}
				reqPath := filepath.Join(dir, "request.json")
				encoded, err := json.Marshal(req)
				if err != nil {
					t.Fatal(err)
				}
				write(reqPath, encoded, 0600)
				output := filepath.Join(dir, "proposal")
				var packet bytes.Buffer
				for range 2 {
					packet.Reset()
					if code := Run(context.Background(), client, []string{"propose", "--request", reqPath, "--out", output}, &packet); code != 0 {
						t.Fatalf("propose exit %d: %s", code, packet.String())
					}
				}
				var index Result
				if err := json.Unmarshal(packet.Bytes(), &index); err != nil || len(index.Attempts) != 1 || len(index.Ranked) != 0 || index.Attempts[0].Reason != "pin_unqualified" {
					t.Fatalf("unqualified fixture: %s", packet.String())
				}
				req.Targets[0].Name = "unrelated"
				invalid, _ := json.Marshal(req)
				write(reqPath, invalid, 0600)
				if code := Run(context.Background(), client, []string{"propose", "--request", reqPath, "--out", filepath.Join(dir, "wrong-target")}, &packet); code != 3 {
					t.Fatalf("accepted unrelated requested package for an objective row: %d", code)
				}
				write(reqPath, encoded, 0600)
				write(filepath.Join(dir, req.InputRoot, "package-lock.json"), []byte("changed source"), 0600)
				if code := Run(context.Background(), client, []string{"propose", "--request", reqPath, "--out", output}, &packet); code != 3 {
					t.Fatalf("accepted stale retry: %d", code)
				}
			}
			if tc.name == "feed-drop" && !slices.Contains(row.Reasons, "feed_omission_same_version") {
				t.Fatalf("lost inherited hold: %+v", row)
			}
			for _, mutate := range []func(*ComparisonRef){
				func(r *ComparisonRef) { r.BeforeID = "s-wrong" },
				func(r *ComparisonRef) { r.DetailSHA256 = "wrong" },
				func(r *ComparisonRef) { r.Rows = []string{"r-wrong"} },
				func(r *ComparisonRef) { r.Schema = "zazzles.audit.comparison/v2" },
			} {
				bad := ref
				mutate(&bad)
				if client.Verify(context.Background(), pair, bad) == nil {
					t.Fatal("accepted substituted evidence")
				}
			}
		})
	}
}
