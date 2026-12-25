package pipeline_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/cli"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

// TestPageOfTwoLanguages: a file that one language reads as a page and another one as its own
// source is listed once, so the saved report is valid.
func TestPageOfTwoLanguages(t *testing.T) {
	server := "const express=require('express');const app=express();app.set('view engine','tpl');app.set('views',process.env.V);app.get('/s',(req,res)=>{res.render('index',{q:req.query.q})});app.listen(1);\n"
	for name, files := range map[string]map[string]string{
		"PHP":   {"legacy/index.php": "<?php echo htmlspecialchars($_GET['q']);\n"},
		"Flask": {"api/app.py": "from flask import Flask,render_template,request\napp=Flask(__name__)\n@app.route('/s')\ndef s():\n    return render_template('index.html',q=request.args.get('q'))\n", "api/templates/index.html": "<p>{{ q }}</p>\n"},
	} {
		root := t.TempDir()
		files["server.js"], files["package.json"] = server, "{\"name\":\"fixture\"}\n"
		for file, text := range files {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(root, file)), 0o700); err != nil {
				t.Fatal(err)
			}
			writeObservedFixture(t, root, file, []byte(text))
		}
		r, err := pipeline.Analyze(root, "")
		if err != nil {
			t.Fatal(err)
		}
		listed := map[string]int{}
		for _, f := range r.Files {
			listed[f.Span.File]++
		}
		for file := range files {
			if file != "package.json" && listed[file] != 1 {
				t.Errorf("%s: %s is listed %d times", name, file, listed[file])
			}
		}
		var out, stderr bytes.Buffer
		if code := cli.Run([]string{"--analyze", "--run-manifest", "--output-dir", t.TempDir(), root}, &out, &stderr); code != 0 {
			t.Errorf("%s: exit %d: %s", name, code, &stderr)
		}
	}
}

func TestObservedInputSet(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"server.js", "app.py", "index.php"} {
		data, err := os.ReadFile(filepath.Join("testdata", "mixed", "three-language", name))
		if err != nil {
			t.Fatal(err)
		}
		if name == "server.js" {
			data = append([]byte("const helper = require('./helper');\n"), data...)
		}
		writeObservedFixture(t, root, name, data)
	}
	writeObservedFixture(t, root, "helper.js", []byte("exports.value = 1;\n"))
	writeObservedFixture(t, root, "package.json", []byte("{\"name\":\"fixture\",\"dependencies\":{\"express\":\"4.0.0\"}}\n"))
	if err := os.Mkdir(filepath.Join(root, "node_modules"), 0700); err != nil {
		t.Fatal(err)
	}
	writeObservedFixture(t, root, "node_modules/skipped.js", []byte("throw new Error('fixture-only');"))
	if err := os.Mkdir(filepath.Join(root, ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	writeObservedFixture(t, root, ".git/unread.js", []byte("private excluded canary"))
	outdir := t.TempDir()
	var out, stderr bytes.Buffer
	if code := cli.Run([]string{"--analyze", "--run-manifest", "--output-dir", outdir, root}, &out, &stderr); code != 0 {
		t.Fatalf("mixed offline scan exit %d: %s", code, &stderr)
	}
	names, err := filepath.Glob(filepath.Join(outdir, "*", "run-*", "scan-run.json"))
	if err != nil || len(names) != 1 {
		t.Fatalf("manifest paths %v: %v", names, err)
	}
	data, err := os.ReadFile(names[0])
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Profile string `json:"profile"`
		Target  *struct {
			InputsSHA256 string `json:"inputs_sha256"`
			Inputs       []struct {
				Path   string  `json:"path"`
				State  string  `json:"state"`
				SHA256 *string `json:"sha256"`
			} `json:"inputs"`
		} `json:"target"`
	}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	if m.Profile != analysis.RunCoverageProfile || m.Target == nil {
		t.Fatalf("mixed acquisition did not produce an observed read set: profile %q, target present %t", m.Profile, m.Target != nil)
	}
	files := []string{"app.py", "helper.js", "index.php", "node_modules/skipped.js", "package.json", "server.js"}
	found := map[string]string{}
	for _, observation := range m.Target.Inputs {
		if observation.State == "read" && observation.SHA256 != nil {
			found[observation.Path] = *observation.SHA256
		}
	}
	h := sha256.New()
	add := func(field string) {
		var n [8]byte
		binary.BigEndian.PutUint64(n[:], uint64(len(field)))
		h.Write(n[:])
		h.Write([]byte(field))
	}
	add("scan-inputs/v1")
	slices.Sort(files)
	for _, file := range files {
		raw, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			t.Fatal(err)
		}
		expected := fmt.Sprintf("%x", sha256.Sum256(raw))
		if found[file] != expected {
			t.Errorf("read observation for %s = %q, want %s", file, found[file], expected)
		}
		add(file)
		add(expected)
	}
	if len(found) != len(files) || m.Target.InputsSHA256 != fmt.Sprintf("%x", h.Sum(nil)) {
		t.Fatalf("recorded full reads = %v, digest = %s", found, m.Target.InputsSHA256)
	}
	for _, workers := range []int{1, 3} {
		inputs := analysis.NewInputRecorder(root)
		if _, err := pipeline.AnalyzeWithOptions(root, "", nil, pipeline.Options{Inputs: inputs, Workers: workers}); err != nil {
			t.Fatal(err)
		}
		if inputs.Snapshot().SHA256 != m.Target.InputsSHA256 {
			t.Fatalf("%d workers: expected framed input digest %s, got %s", workers, m.Target.InputsSHA256, inputs.Snapshot().SHA256)
		}
	}
	writeObservedFixture(t, root, ".git/unread.js", []byte("different unread canary"))
	if digest := observedFixtureDigest(t, root); digest != m.Target.InputsSHA256 {
		t.Fatal("unread excluded bytes changed receipt")
	}
	writeObservedFixture(t, root, "helper.js", []byte("exports.value = 2;\n"))
	if digest := observedFixtureDigest(t, root); digest == m.Target.InputsSHA256 {
		t.Fatal("changed consumed bytes did not change receipt")
	}

}

func writeObservedFixture(t *testing.T, root, name string, data []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name), data, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestEffectiveScope(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"server.js", "index.php", "app.py"} {
		raw, err := os.ReadFile(filepath.Join("testdata", "mixed", "three-language", name))
		if err != nil {
			t.Fatal(err)
		}
		if name == "server.js" {
			raw = append(raw, []byte("\napp.get('/other', (req,res) => res.send('other'))\n")...)
		}
		writeObservedFixture(t, root, name, raw)
	}
	checksPath := filepath.Join(t.TempDir(), "policy.json")
	checks := []byte(`[{"id":"unmatched-policy","method":"GET","path":"/missing","kind":"sql_query","fields":["id"],"validation":"strict","protection":"bound"}]`)
	var pin, value string
	for i := range 2 {
		if i == 1 {
			checks = append(checks, '\n')
		}
		if err := os.WriteFile(checksPath, checks, 0600); err != nil {
			t.Fatal(err)
		}
		target := t.TempDir()
		var out, stderr bytes.Buffer
		args := []string{"--analyze", "--run-manifest", "--output-dir", target, "--entry", "server.js", "--route", "/users", "--entry-kind", "http", "--checks", checksPath, root}
		if code := cli.Run(args, &out, &stderr); code != 0 {
			t.Fatalf("selected scan exit %d: %s", code, &stderr)
		}
		m, bundle := readTypedObservedManifest(t, target)
		if m.Scope == nil {
			t.Fatal("effective scope was not captured")
		}
		want := fmt.Sprintf("%x", sha256.Sum256(checks))
		r, a := m.Scope.Requested, m.Scope.Applied
		if r.Entry == nil || *r.Entry != "server.js" || r.Route == nil || *r.Route != "/users" || r.EntryKind == nil || *r.EntryKind != "http" ||
			r.ChecksSHA256 == nil || *r.ChecksSHA256 != want || !slices.Equal(r.CheckIDs, []string{"unmatched-policy"}) {
			t.Fatalf("wrong requested selectors: %+v", r)
		}
		if i == 1 && (pin == m.Scope.RequestedSHA256 || value == want) {
			t.Fatal("changed checks bytes did not change policy pin")
		}
		pin, value = m.Scope.RequestedSHA256, want
		if len(a.EligibleEntries) != 2 || len(a.SelectedEntries) != 1 || !slices.Equal(a.Runners, []string{"javascript"}) ||
			!slices.Contains(m.Limits, "entry_inventory_unrecorded") {
			t.Fatalf("wrong selected and observed scope: %+v, limits=%v", a, m.Limits)
		}
		if i == 0 {
			validateObservedMutation(t, bundle, m, []observedMutation{
				{"route", func(m *analysis.RunManifest) { v := "/other"; m.Scope.Requested.Route, m.Scope.Applied.Route = &v, &v }},
				{"discovery conflicts with selectors and checks", func(m *analysis.RunManifest) {
					cap := 12
					m.Scope.Requested.DiscoverRoutes, m.Scope.Applied.DiscoverRoutes = true, true
					m.Scope.Requested.DiscoveryLimit, m.Scope.Applied.DiscoveryLimit = &cap, &cap
				}},
				{"early registration lacks reason", func(m *analysis.RunManifest) {
					m.Limits = slices.DeleteFunc(m.Limits, func(label string) bool { return label == "entry_inventory_unrecorded" })
				}},
				{"kind", func(m *analysis.RunManifest) {
					v := "graphql"
					m.Scope.Requested.EntryKind, m.Scope.Applied.EntryKind = &v, &v
				}},
				{"entry id", func(m *analysis.RunManifest) {
					v := "entry-forged"
					m.Scope.Requested.EntryID, m.Scope.Applied.EntryID = &v, &v
				}},
				{"registration file", func(m *analysis.RunManifest) {
					v := "other.js"
					m.Scope.Requested.Entry, m.Scope.Applied.Entry = &v, &v
				}},
				{"wrong runner", func(m *analysis.RunManifest) { m.Scope.Applied.Runners = []string{"php"} }},
				{"safe selector omitted with redaction limit", func(m *analysis.RunManifest) {
					m.Scope.Requested.Route, m.Scope.Applied.Route = nil, nil
					m.Limits = append(m.Limits, "scope_value_redacted")
					slices.Sort(m.Limits)
				}},
			})
		}
		counts := map[string]int{}
		for _, cut := range a.Exclusions {
			counts[cut.Stage]++
		}
		if counts["runner"] != 2 || counts["entry_selection"] != 1 {
			t.Fatalf("scope cuts lost: %v", counts)
		}
	}
	var out, stderr bytes.Buffer
	if code := cli.Run([]string{"--analyze", "--route", "/missing", root}, &out, &stderr); code != 1 || !strings.Contains(stderr.String(), "selected entry scope is absent") {
		t.Fatalf("empty selection changed exit: %d %s", code, &stderr)
	}
}

func TestInputProfile(t *testing.T) {
	root := filepath.Join("testdata", "mixed", "three-language")
	outdir := t.TempDir()
	var plain, bound, stderr bytes.Buffer
	if code := cli.Run([]string{"--analyze", "--json", root}, &plain, &stderr); code != 0 {
		t.Fatalf("ordinary run exit %d: %s", code, &stderr)
	}
	stderr.Reset()
	privateLabel := "/private/synthetic-repository-canary"
	if code := cli.Run([]string{"--analyze", "--json", "--run-manifest", "--repository-id", privateLabel, "--output-dir", outdir, root}, &bound, &stderr); code != 0 {
		t.Fatalf("bound run exit %d: %s", code, &stderr)
	}
	if !bytes.Equal(plain.Bytes(), bound.Bytes()) {
		t.Fatal("observation changed canonical findings")
	}
	m, original := readTypedObservedManifest(t, outdir)
	if m.Profile != analysis.RunCoverageProfile || m.Target.RepositoryID != nil || !slices.Contains(m.Limits, "scope_value_redacted") {
		t.Fatalf("redacted profile not retained: %s %v", m.Profile, m.Limits)
	}
	moved := filepath.Join(t.TempDir(), "offline-copy")
	if err := os.Rename(original, moved); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(moved, analysis.RunManifestName))
	if err != nil || bytes.Contains(data, []byte(privateLabel)) {
		t.Fatalf("private label escaped into receipt: %v", err)
	}
	validate := func(t *testing.T, want int, reason string) {
		t.Helper()
		var out, stderr bytes.Buffer
		if code := cli.Run([]string{"--validate-run", moved}, &out, &stderr); code != want || reason != "" && (!strings.Contains(stderr.String(), reason) || out.Len() != 0) {
			t.Fatalf("moved run exit %d, stdout=%q stderr=%q", code, &out, &stderr)
		}
	}
	validate(t, 0, "")
	for _, tc := range []struct {
		name, code string
		edit       func(*analysis.RunManifest)
	}{
		{"forged digest", "invalid_reference", func(m *analysis.RunManifest) { m.Target.InputsSHA256 = strings.Repeat("0", 64) }},
		{"selected catalog omitted", "invalid_reference", func(m *analysis.RunManifest) {
			m.Scope.Applied.EligibleEntries = []string{}
			m.Scope.Applied.SelectedEntries = []string{}
			m.Scope.Applied.Exclusions = []analysis.InputExclusion{}
		}},
		{"rehash forged file evidence", "invalid_reference", func(m *analysis.RunManifest) {
			for i := range m.Target.Inputs {
				o := &m.Target.Inputs[i]
				if o.Path == "server.js" && o.State == "read" && o.SHA256 != nil {
					digest := strings.Repeat("0", 64)
					o.SHA256 = &digest
				}
			}
			m.Target.InputsSHA256 = analysis.InputDigest(m.Target.Inputs)
		}},
		{"changed observation with forged bytes", "invalid_reference", func(m *analysis.RunManifest) {
			for i := range m.Target.Inputs {
				o := &m.Target.Inputs[i]
				if o.Path == "server.js" && o.State == "read" && o.SHA256 != nil {
					digest, reason, size := strings.Repeat("0", 64), "input_changed_during_read", int64(1)
					o.State, o.SHA256, o.Reason, o.Bytes = "changed", &digest, &reason, &size
				}
			}
			m.Target.Worktree = "changed"
			m.Limits = append(m.Limits, "git_target_changed", "input_changed", "input_changed_during_read")
			slices.Sort(m.Limits)
			slices.SortFunc(m.Target.Inputs, analysis.CompareInputObservations)
			m.Target.InputsSHA256 = analysis.InputDigest(m.Target.Inputs)
		}},
		{"downgrade", "invalid_schema", func(m *analysis.RunManifest) { m.Profile = "report" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var copy analysis.RunManifest
			if err := json.Unmarshal(data, &copy); err != nil {
				t.Fatal(err)
			}
			tc.edit(&copy)
			raw, err := analysis.RunCanonicalJSON(copy)
			if err != nil {
				t.Fatal(err)
			}
			writeObservedFixture(t, moved, analysis.RunManifestName, raw)
			validate(t, 1, tc.code)
		})
	}
	t.Run("identical model request bytes", func(t *testing.T) {
		old := http.DefaultTransport
		defer func() { http.DefaultTransport = old }()
		t.Setenv("OPENAI_API_KEY", "synthetic-offline-key")
		var prior []byte
		for _, optIn := range []bool{false, true} {
			stub := &inputModelTransport{}
			http.DefaultTransport = stub
			output := t.TempDir()
			target := "../langjs/testdata/javascript/path-traversal"
			args := []string{"--analyze", "--judge", "openai", "--judge-limit", "1", "--entry", "server.js", "--output-dir", output}
			if optIn {
				args = append(args, "--run-manifest")
			}
			var out, errOut bytes.Buffer
			if code := cli.Run(append(args, target), &out, &errOut); code != 1 || len(stub.raw) != 1 {
				t.Fatalf("offline stopped judge exit %d, requests %d, stderr %s", code, len(stub.raw), &errOut)
			}
			if optIn {
				if !bytes.Equal(prior, stub.raw[0]) {
					t.Fatal("input capture changed model request")
				}
			} else {
				prior = bytes.Clone(stub.raw[0])
			}
		}
	})
}

type inputModelTransport struct{ raw [][]byte }

func (s *inputModelTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	data, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	s.raw = append(s.raw, data)
	return &http.Response{StatusCode: http.StatusUnauthorized, Header: make(http.Header),
		Body: io.NopCloser(strings.NewReader(`{"error":{"message":"synthetic offline account failure"}}`))}, nil
}

func observedFixtureDigest(t *testing.T, root string) string {
	t.Helper()
	rec := analysis.NewInputRecorder(root)
	if _, err := pipeline.AnalyzeWithOptions(root, "", nil, pipeline.Options{Inputs: rec}); err != nil {
		t.Fatal(err)
	}
	return rec.Snapshot().SHA256
}

func readTypedObservedManifest(t *testing.T, outdir string) (analysis.RunManifest, string) {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(outdir, "*", "run-*", "scan-run.json"))
	if err != nil || len(paths) != 1 {
		t.Fatalf("manifest paths %v: %v", paths, err)
	}
	raw, err := os.ReadFile(paths[0])
	if err != nil {
		t.Fatal(err)
	}
	var m analysis.RunManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m, filepath.Dir(paths[0])
}

func TestInputDrift(t *testing.T) {
	root := t.TempDir()
	writeObservedFixture(t, root, "index.php", []byte("<?php echo 'fixture';"))
	outdir := t.TempDir()
	var out, stderr bytes.Buffer
	if code := cli.Run([]string{"--analyze", "--run-manifest", "--output-dir", outdir, root}, &out, &stderr); code != 0 {
		t.Fatalf("non-Git scan exit %d: %s", code, &stderr)
	}
	m := readObservedManifest(t, outdir)
	target, ok := m["target"].(map[string]any)
	if !ok || target["worktree"] != "unknown" {
		t.Fatalf("non-Git observations are missing: %v", m["target"])
	}
}

func readObservedManifest(t *testing.T, output string) map[string]any {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(output, "*", "run-*", "scan-run.json"))
	if err != nil || len(paths) != 1 {
		t.Fatalf("manifest paths %v: %v", paths, err)
	}
	raw, err := os.ReadFile(paths[0])
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

type observedMutation struct {
	name string
	edit func(*analysis.RunManifest)
}

func validateObservedMutation(t *testing.T, bundle string, original analysis.RunManifest, mutations []observedMutation) {
	t.Helper()
	raw, err := analysis.RunCanonicalJSON(original)
	if err != nil {
		t.Fatal(err)
	}
	defer writeObservedFixture(t, bundle, analysis.RunManifestName, raw)
	for _, mutation := range mutations {
		t.Run(mutation.name, func(t *testing.T) {
			var modified analysis.RunManifest
			if err := json.Unmarshal(raw, &modified); err != nil {
				t.Fatal(err)
			}
			mutation.edit(&modified)
			modified.Scope.RequestedSHA256 = analysis.RunSelectorsDigest(modified.Scope.Requested)
			payload, err := analysis.RunCanonicalJSON(modified)
			if err != nil {
				t.Fatal(err)
			}
			writeObservedFixture(t, bundle, analysis.RunManifestName, payload)
			var out, stderr bytes.Buffer
			if code := cli.Run([]string{"--validate-run", bundle}, &out, &stderr); code != 1 || !strings.Contains(stderr.String(), "invalid_reference") || out.Len() != 0 {
				t.Fatalf("forged receipt exit %d, diagnostic %q", code, &stderr)
			}
		})
	}
}

func TestInputPathExclusions(t *testing.T) {
	root := t.TempDir()
	writeObservedFixture(t, root, "a.js", []byte("const mongo = require('mongodb');\n"))
	writeObservedFixture(t, root, "b.js", []byte("module.exports = 1;\n"))
	writeObservedFixture(t, root, "c.py", []byte("def fixture(): pass\n"))
	if err := os.Mkdir(filepath.Join(root, "node_modules"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		args []string
		want map[string]string
	}{
		{"unselected", nil, map[string]string{"node_modules:walk": "skipped_directory"}},
		{"registration", []string{"--entry", "a.js"}, map[string]string{"node_modules:walk": "skipped_directory",
			"b.js:registration": "entry_not_selected", "c.py:runner": "runner_not_selected"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := t.TempDir()
			args := append([]string{"--analyze", "--run-manifest", "--output-dir", target}, tc.args...)
			var out, stderr bytes.Buffer
			if code := cli.Run(append(args, root), &out, &stderr); code != 0 {
				t.Fatalf("scan exit %d: %s", code, &stderr)
			}
			var plain, bound bytes.Buffer
			plainArgs := append(append([]string{"--analyze", "--json"}, tc.args...), root)
			boundArgs := append(append([]string{"--analyze", "--json", "--run-manifest", "--output-dir", t.TempDir()}, tc.args...), root)
			if code := cli.Run(plainArgs, &plain, &stderr); code != 0 {
				t.Fatalf("ordinary scan exit %d: %s", code, &stderr)
			}
			if code := cli.Run(boundArgs, &bound, &stderr); code != 0 {
				t.Fatalf("bound scan exit %d: %s", code, &stderr)
			}
			if !bytes.Equal(plain.Bytes(), bound.Bytes()) {
				t.Fatal("complete store probe changed canonical findings")
			}
			m, bundle := readTypedObservedManifest(t, target)
			// The store probe completes: no truncation and every JS file observed.
			if slices.Contains(m.Limits, "source_probe_truncated") || !slices.ContainsFunc(m.Target.Inputs, func(o analysis.InputObservation) bool {
				return o.Path == "b.js" && o.State == "read" && o.SHA256 != nil
			}) {
				t.Fatalf("store probe stopped early: limits=%v", m.Limits)
			}
			got := map[string]string{}
			for _, cut := range m.Scope.Applied.Exclusions {
				if cut.Path != nil {
					got[*cut.Path+":"+cut.Stage] = cut.Reason
				}
			}
			if !maps.Equal(got, tc.want) {
				t.Errorf("scope path exclusions = %v; want %v", got, tc.want)
			}
			validateObservedMutation(t, bundle, m, []observedMutation{
				{"skipped directory lacks reason", func(m *analysis.RunManifest) {
					m.Limits = slices.DeleteFunc(m.Limits, func(label string) bool { return label == "directory_inventory_unrecorded" })
				}},
				{"drop walk cut", func(m *analysis.RunManifest) {
					m.Scope.Applied.Exclusions = slices.DeleteFunc(m.Scope.Applied.Exclusions, func(cut analysis.InputExclusion) bool { return cut.Stage == "walk" })
				}},
				{"fabricate generic cut", func(m *analysis.RunManifest) {
					path := "b.js"
					m.Scope.Applied.Exclusions = append(m.Scope.Applied.Exclusions, analysis.InputExclusion{Stage: "acquisition", Path: &path, Reason: "bogus"})
					slices.SortFunc(m.Scope.Applied.Exclusions, analysis.CompareInputExclusions)
				}},
				{"rename both halves of specific cut", func(m *analysis.RunManifest) {
					bogus := "bogus"
					for i := range m.Scope.Applied.Exclusions {
						if m.Scope.Applied.Exclusions[i].Stage == "walk" {
							m.Scope.Applied.Exclusions[i].Reason = bogus
						}
					}
					for i := range m.Target.Inputs {
						o := &m.Target.Inputs[i]
						if o.Reason != nil && *o.Reason == "skipped_directory" {
							o.Reason = &bogus
						}
					}
					slices.SortFunc(m.Scope.Applied.Exclusions, analysis.CompareInputExclusions)
					slices.SortFunc(m.Target.Inputs, analysis.CompareInputObservations)
				}},
			})
		})
	}
}

func TestInputUnsupportedRunner(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"server.js", "app.py", "index.php"} {
		data, err := os.ReadFile(filepath.Join("testdata", "mixed", "three-language", name))
		if err != nil {
			t.Fatal(err)
		}
		writeObservedFixture(t, root, name, data)
	}
	writeObservedFixture(t, root, "untouched.go", []byte("package fixture\n"))
	writeObservedFixture(t, root, "Untouched.java", []byte("class Untouched {}\n"))
	for _, entry := range []string{"", "server.js", "./server.js", "app.py", "index.php"} {
		t.Run(entry, func(t *testing.T) {
			target := t.TempDir()
			args := []string{"--analyze", "--run-manifest", "--output-dir", target}
			if entry != "" {
				args = append(args, "--entry", entry)
			}
			var out, stderr bytes.Buffer
			if code := cli.Run(append(args, root), &out, &stderr); code != 0 {
				t.Fatalf("scan exit %d: %s", code, &stderr)
			}
			m, bundle := readTypedObservedManifest(t, target)
			cuts := map[string]string{}
			for _, cut := range m.Scope.Applied.Exclusions {
				if cut.Stage == "runner" && cut.Path != nil {
					cuts[*cut.Path] = cut.Reason
				}
			}
			if cuts["untouched.go"] != "runner_unsupported" {
				t.Errorf("Go cut = %q", cuts["untouched.go"])
			}
			wantJava := ""
			if entry != "" {
				wantJava = "runner_not_selected"
			}
			if cuts["Untouched.java"] != wantJava {
				t.Errorf("Java cut = %q, want %q", cuts["Untouched.java"], wantJava)
			}
			if entry != "" {
				validateObservedMutation(t, bundle, m, []observedMutation{{
					"early entry file selection lacks reason", func(m *analysis.RunManifest) {
						m.Limits = slices.DeleteFunc(m.Limits, func(label string) bool { return label == "entry_inventory_unrecorded" })
					},
				}})
			}
			validateObservedMutation(t, bundle, m, []observedMutation{
				{"fabricated eligible entry", func(m *analysis.RunManifest) {
					fake := "entry-forged"
					m.Scope.Applied.EligibleEntries = append(m.Scope.Applied.EligibleEntries, fake)
					slices.Sort(m.Scope.Applied.EligibleEntries)
					m.Scope.Applied.Exclusions = append(m.Scope.Applied.Exclusions, analysis.InputExclusion{Stage: "entry_selection", EntryID: &fake, Reason: "entry_not_selected"})
					slices.SortFunc(m.Scope.Applied.Exclusions, analysis.CompareInputExclusions)
				}},
				{"fabricated family settings", func(m *analysis.RunManifest) { m.Scope.Applied.SkipFamilies = []string{"xss"} }},
			})
		})
	}
}

func TestInputFamilySettings(t *testing.T) {
	root := t.TempDir()
	writeObservedFixture(t, root, "server.js", []byte("module.exports = 1;\n"))
	previousTransport := http.DefaultTransport
	stub := &inputModelTransport{}
	http.DefaultTransport = stub
	t.Cleanup(func() { http.DefaultTransport = previousTransport })
	t.Setenv("OPENAI_API_KEY", "synthetic-offline-key")
	for _, tc := range []struct {
		name, envOnly string
		flags         []string
		wantSkip      []string
		wantOnly      []string
		requestedSkip []string
	}{
		{name: "standalone ignores environment", envOnly: "logging"},
		{name: "judged without selectors", flags: []string{"--judge", "openai"}},
		{name: "judged resolves environmental families", envOnly: "xss,sql", flags: []string{"--judge", "openai"}, wantOnly: []string{"sql", "xss"}},
		{name: "judged preserves explicit declarations", flags: []string{"--judge", "openai", "--skip-family", "xss,sql,xss"},
			wantSkip: []string{"sql", "xss"}, requestedSkip: []string{"sql", "xss"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("JUDGE_ONLY_FAMILY", tc.envOnly)
			t.Setenv("JUDGE_SKIP_FAMILY", "")
			outer := t.TempDir()
			args := append([]string{"--analyze", "--run-manifest", "--output-dir", outer}, tc.flags...)
			var out, stderr bytes.Buffer
			if code := cli.Run(append(args, root), &out, &stderr); code != 0 {
				t.Fatalf("scan exit %d: %s", code, &stderr)
			}
			m, bundle := readTypedObservedManifest(t, outer)
			if !slices.Equal(m.Scope.Applied.SkipFamilies, tc.wantSkip) || !slices.Equal(m.Scope.Applied.OnlyFamilies, tc.wantOnly) ||
				!slices.Equal(m.Scope.Requested.SkipFamilies, tc.requestedSkip) || len(m.Scope.Requested.OnlyFamilies) != 0 {
				t.Fatalf("unexpected family settings: %+v", m.Scope)
			}
			out.Reset()
			stderr.Reset()
			if code := cli.Run([]string{"--validate-run", bundle}, &out, &stderr); code != 0 {
				t.Fatalf("offline validation exit %d: %s", code, &stderr)
			}
			validateObservedMutation(t, bundle, m, []observedMutation{{
				"forged family settings", func(m *analysis.RunManifest) {
					m.Scope.Applied.SkipFamilies, m.Scope.Requested.SkipFamilies = []string{"path"}, []string{"path"}
					m.Scope.Applied.OnlyFamilies = []string{}
				},
			}})
		})
	}
	if len(stub.raw) != 0 {
		t.Fatalf("empty fixture produced %d model requests", len(stub.raw))
	}
}
