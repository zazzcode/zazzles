package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestSavedRuntimeFindingsRequireSafeDisplayText(t *testing.T) {
	parallel(t)
	const sentinel = "/Users/zz-sentinel/runtime"
	for _, tc := range []struct {
		name string
		edit func(map[string]any)
	}{
		{"declaration file", func(r map[string]any) {
			r["declarations"].([]any)[0].(map[string]any)["file"] = sentinel
		}},
		{"row context", func(r map[string]any) {
			r["summary"].([]any)[0].(map[string]any)["context"] = sentinel
		}},
		{"suggested reason", func(r map[string]any) {
			r["summary"].([]any)[0].(map[string]any)["suggested_reason"] = sentinel
		}},
		{"fallback", func(r map[string]any) {
			r["summary"].([]any)[0].(map[string]any)["fallback"] = sentinel
		}},
		{"fallback end", func(r map[string]any) {
			r["summary"].([]any)[0].(map[string]any)["fallback_end"] = sentinel
		}},
		{"schedule ID", func(r map[string]any) {
			r["schedule"].(map[string]any)["id"] = sentinel
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := lifecycleOut(t, "eol-node")
			editJSON(t, filepath.Join(out, "findings.json"), func(f map[string]any) {
				tc.edit(f["runtimes"].(map[string]any))
			})
			if got := invoke(ownEnv(t, lifecycleEnv()), "report", "--out", out); got.code != 3 {
				t.Errorf("report exit %d, want invalid saved findings", got.code)
			}
			for _, file := range []string{"report.html", "summary.md"} {
				if strings.Contains(string(get(t, filepath.Join(out, file))), "zz-sentinel") {
					t.Errorf("%s contains a local path sentinel", file)
				}
			}
		})
	}
}

func TestSavedRuntimeFindingsVerifyDeclarationOwnership(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name, environment, context string
		pick                       func(map[string]any) bool
	}{
		{"other runtime", "project", "", func(d map[string]any) bool { return d["file"] == "services/api/.python-version" }},
		{"same runtime different project", "project", "", func(d map[string]any) bool {
			return d["project"] == "apps/web" && d["environment"] == "project" && d["binding"] == "inherited"
		}},
		{"other environment", "project", "", func(d map[string]any) bool { return d["project"] == "." && d["environment"] == "build" }},
		{"other CI context", "ci", ".github/workflows/ci.yml#test", func(d map[string]any) bool {
			return d["project"] == "." && d["environment"] == "ci" && strings.HasSuffix(d["context"].(string), "#e2e")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := lifecycleOut(t, "multi")
			expect(t, 0, lifecycleEnv(), "report", "--out", out)
			editJSON(t, filepath.Join(out, "findings.json"), func(f map[string]any) {
				r := f["runtimes"].(map[string]any)
				var wrong string
				for _, raw := range r["declarations"].([]any) {
					d := raw.(map[string]any)
					if tc.pick(d) {
						wrong = d["id"].(string)
						break
					}
				}
				if wrong == "" {
					t.Fatal("fixture has no declaration to check")
				}
				for _, raw := range r["summary"].([]any) {
					row := raw.(map[string]any)
					if row["project"] == "." && row["runtime"] == "node" && row["environment"] == tc.environment &&
						row["context"] == tc.context {
						row["declarations"] = []any{wrong}
						return
					}
				}
				t.Fatal("fixture has no matching runtime row")
			})
			expect(t, 3, lifecycleEnv(), "report", "--out", out)
		})
	}
}
