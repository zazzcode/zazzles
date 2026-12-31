package comparison

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/intake"
	auditcli "github.com/zazzcode/zazzles/audit/cli"
	"github.com/zazzcode/zazzles/internal/testprogram"
)

var auditTestData = filepath.Join("..", "..", "..", "audit", "testdata")

func TestFrozenAuditComparison(t *testing.T) {
	req, o := frozenAuditPair(t)
	result, err := Compare(req)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Qualified || len(result.Parts) != 1 || !slices.Equal(result.Cleared, req.ExpectedTargets) ||
		result.BeforeFindingsSHA256 != sum(mustRead(t, filepath.Join(req.BeforeBundle, "findings.json"))) ||
		result.AfterManifestSHA256 != sum(mustRead(t, filepath.Join(req.AfterBundle, "raw", "run.json"))) {
		t.Fatalf("expected qualified exact clear, got %+v", result)
	}
	if result.WholeTransitions.Remaining != 1 || result.WholeTransitions.New != 0 {
		t.Fatalf("unexpected whole comparison %+v", result.WholeTransitions)
	}
	projects := []intake.Project{{Dir: ".", Ecosystem: "npm", Members: []string{"."}}}
	if err := result.Validate(*req.Context, req.ExpectedTargets, projects, false); err != nil {
		t.Fatal(err)
	}
	projects[0].Members = append(projects[0].Members, "lost")
	if err := result.Validate(*req.Context, req.ExpectedTargets, projects, false); err == nil {
		t.Fatal("accepted incomplete workspace projection")
	}
	second, err := Compare(req)
	if err != nil || result.ComparisonID != second.ComparisonID {
		t.Fatalf("unstable repeat: %s vs %s, %v", result.ComparisonID, second.ComparisonID, err)
	}
	stale := req
	stale.Context = &Context{req.Context.FeedFixture, strings.Repeat("c", 64)}
	if out, err := Compare(stale); err == nil || len(out.Parts) != 0 {
		t.Fatalf("altered context accepted: %+v, %v", out, err)
	}
	stale = req
	stale.ObjectiveID = "o-" + strings.Repeat("e", 64)
	if out, err := Compare(stale); err == nil || len(out.Parts) != 0 {
		t.Fatalf("altered objective accepted: %+v, %v", out, err)
	}
	stale = req
	stale.ExpectedTargets = append(slices.Clone(req.ExpectedTargets), req.ExpectedTargets[0])
	if out, err := Compare(stale); err == nil || len(out.Parts) != 0 {
		t.Fatalf("duplicate pin accepted: %+v, %v", out, err)
	}

	t.Run("findings substitution", func(t *testing.T) {
		name := filepath.Join(req.AfterBundle, "findings.json")
		original := mustRead(t, name)
		if err := os.WriteFile(name, append(bytes.Clone(original), ' '), 0600); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.WriteFile(name, original, 0600); err != nil {
				t.Error(err)
			}
		})
		if got, err := Compare(req); err == nil || len(got.Parts) != 0 {
			t.Fatalf("replaced findings accepted: %+v, %v", got, err)
		}
	})
	t.Run("relationship identity", func(t *testing.T) {
		phantom := o
		phantom.Targets = slices.Clone(o.Targets)
		phantom.Targets[0].ID = "c-absent"
		file := writeJSON(t, filepath.Join(t.TempDir(), "phantom.json"), phantom)
		pin, err := PinObjective(file)
		if err != nil {
			t.Fatal(err)
		}
		rr, err := Relations(RelationRequest{req.BeforeBundle, file, req.BeforeID, pin.ObjectiveID, pin.ExpectedTargets})
		if err == nil || len(rr.Parents) != 0 {
			t.Fatalf("phantom target accepted: %+v, %v", rr, err)
		}
	})

	t.Run("strict detail", func(t *testing.T) {
		dir := t.TempDir()
		pair, err := capturePair(dir, req.BeforeBundle, req.AfterBundle)
		if err != nil {
			t.Fatal(err)
		}
		data, err := runPublic(pair[0].dir, pair[1].dir, req.ObjectiveFile)
		if err != nil {
			t.Fatal(err)
		}
		body, err := canonicalJSON(o)
		if err != nil {
			t.Fatal(err)
		}
		for name, changed := range map[string][]byte{
			"missing final byte": data[:len(data)-1],
			"altered detail":     bytes.Replace(data, []byte(`"present":true`), []byte(`"present":false`), 1),
			"extra detail":       append(bytes.Clone(data), []byte("{}\n")...),
		} {
			if _, err := parseStream(changed, body, &o, req.BeforeID, req.AfterID, pair); err == nil {
				t.Errorf("%s was accepted", name)
			}
		}
	})

	t.Run("second child failure emits zero receipt", func(t *testing.T) {
		o, req := o, req
		o.Targets = collectBaselineTargets(t, req.BeforeBundle, req.AfterBundle, "")
		if len(o.Targets) != 2 {
			t.Fatalf("baseline targets = %v", o.Targets)
		}
		req.ObjectiveFile = writeJSON(t, filepath.Join(t.TempDir(), "both.json"), o)
		pin, err := PinObjective(req.ObjectiveFile)
		if err != nil {
			t.Fatal(err)
		}
		req.ObjectiveID, req.ExpectedTargets = pin.ObjectiveID, pin.ExpectedTargets
		calls := 0
		got, err := compare(req, func(before, after, objective string) ([]byte, error) {
			calls++
			switch calls {
			case 1:
				return nil, errSummaryOverflow
			case 3:
				return []byte("partial"), errors.New("second child failed")
			default:
				return runPublic(before, after, objective)
			}
		})
		if calls != 3 || err == nil || len(got.Parts) != 0 || len(got.Cleared) != 0 || got.Qualified {
			t.Fatalf("calls=%d result=%+v err=%v", calls, got, err)
		}

		calls = 0
		got, err = compare(req, func(before, after, objective string) ([]byte, error) {
			calls++
			return nil, errors.New("detail stream exceeds limit")
		})
		if calls != 1 || err == nil || len(got.Parts) != 0 {
			t.Fatalf("unrelated limit split: calls=%d result=%+v err=%v", calls, got, err)
		}
	})
	t.Run("nested and singleton overflow", func(t *testing.T) {
		alias := o.Targets[0]
		alias.Advisory += "@npm/vuln"
		nested := o
		nested.Targets = append(collectBaselineTargets(t, req.BeforeBundle, req.AfterBundle, ""), alias)
		file := writeJSON(t, filepath.Join(t.TempDir(), "nested.json"), nested)
		pin, err := PinObjective(file)
		if err != nil {
			t.Fatal(err)
		}
		nestedRequest := req
		nestedRequest.ObjectiveFile, nestedRequest.ObjectiveID, nestedRequest.ExpectedTargets = file, pin.ObjectiveID, pin.ExpectedTargets
		calls := 0
		got, err := compare(nestedRequest, func(before, after, file string) ([]byte, error) {
			calls++
			child, err := readObjective(file)
			if err != nil {
				return nil, err
			}
			if len(child.Targets) > 1 {
				return nil, errSummaryOverflow
			}
			return runPublic(before, after, file)
		})
		if err != nil || calls != 5 || len(got.Parts) != 3 || len(got.Cleared) != 2 || got.Qualified || got.WholeTransitions.Cleared != 1 {
			t.Fatalf("nested comparison: calls=%d result=%+v error=%v", calls, got, err)
		}
		calls = 0
		got, err = compare(req, func(before, after, file string) ([]byte, error) {
			calls++
			return nil, errSummaryOverflow
		})
		if !errors.Is(err, errSummaryOverflow) || calls != 1 || len(got.Parts) != 0 {
			t.Fatalf("singleton comparison: calls=%d result=%+v error=%v", calls, got, err)
		}
	})

}

func frozenAuditPair(t *testing.T) (Request, objective) {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0700); err != nil {
		t.Fatal(err)
	}
	testprogram.Write(t, filepath.Join(bin, "npm"), mustRead(t, filepath.Join(auditTestData, "fake-tools", "tool.sh")))
	if err := os.WriteFile(filepath.Join(bin, "npm-cli.js"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("HOME", dir)
	t.Setenv("FAKE_LOG", filepath.Join(dir, "npm-args"))
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("XDG_CACHE_HOME", dir)
	fixture := []byte("comparison package synthetic frozen feed")
	if err := os.WriteFile(filepath.Join(dir, "feed.bin"), fixture, 0600); err != nil {
		t.Fatal(err)
	}
	ctx := &Context{"comparison-fixture", sum(fixture)}
	bundles := [2]string{}
	for i, name := range []string{"base", "fix-one"} {
		targetDir := filepath.Join(dir, name)
		if err := os.Mkdir(targetDir, 0700); err != nil {
			t.Fatal(err)
		}
		var receipts []map[string]string
		for _, file := range []string{"package.json", "package-lock.json", "all.json", "prod.json", "all.exit", "prod.exit"} {
			data := mustRead(t, filepath.Join(auditTestData, "compare", "npm", name, file))
			if file == "all.json" || file == "prod.json" {
				if i == 1 {
					var report struct {
						Version         int                        `json:"auditReportVersion"`
						Vulnerabilities map[string]json.RawMessage `json:"vulnerabilities"`
						Metadata        any                        `json:"metadata"`
					}
					if err := json.Unmarshal(data, &report); err != nil {
						t.Fatal(err)
					}
					delete(report.Vulnerabilities, "clean")
					report.Metadata = map[string]any{"vulnerabilities": map[string]int{"high": 1}}
					var err error
					data, err = json.Marshal(report)
					if err != nil {
						t.Fatal(err)
					}
				}
				receipts = append(receipts, map[string]string{"request_sha256": sum([]byte(name + " " + file)), "response_sha256": sum(data), "fixture_sha256": ctx.FeedFixtureSHA256})
			}
			if err := os.WriteFile(filepath.Join(targetDir, file), data, 0600); err != nil {
				t.Fatal(err)
			}
		}
		var declaration map[string]any
		if err := json.Unmarshal(mustRead(t, filepath.Join(auditTestData, "compare", "contexts", "npm.json")), &declaration); err != nil {
			t.Fatal(err)
		}
		declaration["evidence_origin"] = map[string]any{"class": "frozen_fixture", "feed_fixture": ctx.FeedFixture, "feed_fixture_sha256": ctx.FeedFixtureSHA256, "feed_fixture_file": "feed.bin", "receipts": receipts}
		file := writeJSON(t, filepath.Join(dir, name+"-context.json"), declaration)
		bundles[i] = filepath.Join(dir, name+"-bundle")
		var stdout, stderr bytes.Buffer
		args := []string{"run", "--target", targetDir, "--out", bundles[i], "--no-input", "--offline", "--comparison-context", file}
		if exit := auditcli.Run(args, auditcli.Env{}, &stdout, &stderr); exit != 0 {
			t.Fatalf("saved Audit %s: exit %d: %s %s", name, exit, stdout.String(), stderr.String())
		}
	}
	before, after, err := Discover(bundles[0], bundles[1])
	if err != nil {
		t.Fatal(err)
	}
	targets := collectBaselineTargets(t, bundles[0], bundles[1], "cleared")
	if len(targets) != 1 {
		t.Fatalf("expected one real Audit clear, got %v", targets)
	}
	o := objective{objectiveSchema, "bounded", before, []project{{".", "npm", []string{"."}}}, "all", targets}
	file := writeJSON(t, filepath.Join(dir, "objective.json"), o)
	pin, err := PinObjective(file)
	if err != nil {
		t.Fatal(err)
	}
	return Request{bundles[0], bundles[1], file, before, after, pin.ObjectiveID, pin.ExpectedTargets, ctx}, o
}

func collectBaselineTargets(t *testing.T, before, after, outcome string) []target {
	t.Helper()
	data, err := runPublic(before, after, "")
	if err != nil {
		t.Fatal(err)
	}
	var targets []target
	lines := bytes.Split(bytes.TrimSuffix(data, []byte{'\n'}), []byte{'\n'})
	for _, line := range lines[1:] {
		var r detailRow
		if err := json.Unmarshal(line, &r); err != nil {
			t.Fatal(err)
		}
		if r.Kind != "advisory" || r.Advisory.Before == nil || (outcome != "" && r.Outcome != outcome) {
			continue
		}
		for _, u := range r.Before.Units {
			targets = append(targets, target{r.Project.Dir, r.Project.Ecosystem, r.Precision, u.ID, r.Advisory.Before.IDs[0]})
		}
	}
	return targets
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func writeJSON(t *testing.T, path string, value any) string {
	t.Helper()
	body, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
