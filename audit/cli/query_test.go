package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// queryGoldenCases are the golden outputs of each fixture, by name and arguments.
var queryGoldenCases = map[string][]struct {
	name string
	args []string
}{
	"two-controllers": {
		{"summary", []string{"summary"}}, {"summary-units", []string{"summary", "--units"}},
		{"deps", []string{"deps"}}, {"deps-decision", []string{"deps", "--decision"}},
		{"dep", []string{"dep", "dep:package.json:zq-alpha"}}, {"copy", []string{"copy", "node_modules/zq-shared"}},
		{"why", []string{"why", "zq-shared"}}, {"residual-controller", []string{"residual"}},
		{"residual-owner", []string{"residual", "--by", "owner"}}, {"residual-reason", []string{"residual", "--by", "reason"}},
		{"advisories", []string{"advisories"}}, {"release", []string{"release", "zq-alpha", "1.1.0"}},
		{"validate", []string{"validate"}},
	},
	"pnpm-workspace": {
		{"summary", []string{"summary"}}, {"deps", []string{"deps"}}, {"deps-decision", []string{"deps", "--decision"}},
		{"dep", []string{"dep", "dep:targets/react2shell/package.json:next"}}, {"copy", []string{"copy", "c-991778639b"}},
		{"why", []string{"why", "next"}}, {"residual-controller", []string{"residual"}},
		{"residual-owner", []string{"residual", "--by", "owner"}}, {"residual-reason", []string{"residual", "--by", "reason"}},
		{"advisories", []string{"advisories", "--band", "critical"}}, {"validate", []string{"validate"}},
	},
}

// TestQueryGoldens is AC1: each subcommand's jsonl and table output on the two-controller
// fixture and the pnpm workspace fixture equals its golden.
func TestQueryGoldens(t *testing.T) {
	parallel(t)
	twoControllers := queryTwoControllers(t)
	retouchFindings(t, twoControllers, queryFixtureMetadata)
	remove(t, twoControllers, planName) // It was made from the findings as they were before.
	bundles := map[string]string{"two-controllers": twoControllers, "pnpm-workspace": queryWorkspace(t)}
	for fixture, cases := range queryGoldenCases {
		for _, tc := range cases {
			for _, format := range []string{"jsonl", "table"} {
				t.Run(fixture+"/"+tc.name+"."+format, func(t *testing.T) {
					got := queryOK(t, append(tc.args, "--bundle", bundles[fixture], "--format", format)...)
					golden := filepath.Join("..", "testdata", "query", fixture, tc.name+"."+format)
					if *update {
						put(t, golden, []byte(got))
					}
					if want := string(get(t, golden)); got != want {
						t.Fatalf("output differs from %s:\n%s\nwant:\n%s", golden, got, want)
					}
				})
			}
		}
	}
	jsonl := queryOK(t, "advisories", "--bundle", twoControllers)
	table := queryOK(t, "advisories", "--bundle", twoControllers, "--format", "table")
	if !strings.Contains(jsonl, `\u001b[31mnone\u0007`) || strings.ContainsAny(table, "\x1b\x07") || !strings.Contains(table, "none") {
		t.Fatal("control characters in package metadata were not escaped in jsonl and removed in the table")
	}
}

// fileLines splits a JSON Lines file into its lines.
func fileLines(t *testing.T, name string) []string {
	t.Helper()
	return strings.Split(strings.TrimSuffix(string(get(t, name)), "\n"), "\n")
}

// TestQueryDepsBytesAndFilters is AC2.
func TestQueryDepsBytesAndFilters(t *testing.T) {
	parallel(t)
	out := queryTwoControllers(t)
	stored := fileLines(t, filepath.Join(out, dependenciesName))
	records := jsonLines(t, strings.Join(stored, "\n"))
	ids := func(output string) []string {
		var got []string
		for _, line := range jsonLines(t, output) {
			if id, ok := line["id"].(string); ok {
				got = append(got, id)
			}
		}
		return got
	}

	var want []string
	for i, r := range records {
		if kind := r["kind"]; kind == "dependency" || kind == "runtime" || kind == "set" {
			want = append(want, stored[i])
		}
	}
	if got := strings.Split(strings.TrimSuffix(queryOK(t, "deps", "--bundle", out), "\n"), "\n"); !slices.Equal(got, want) {
		t.Fatalf("deps lines are not the stored bytes:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	first := strings.SplitN(queryOK(t, "dep", "zq-alpha", "--bundle", out), "\n", 2)[0]
	if !slices.Contains(stored, first) || !strings.Contains(first, `"id":"dep:package.json:zq-alpha"`) {
		t.Fatalf("dep's first line is not the stored record: %s", first)
	}

	for _, tc := range []struct {
		args []string
		want []string
	}{
		{[]string{"--scope", "prod", "--class", "parent-led"}, []string{"dep:package.json:zq-alpha"}},
		{[]string{"--scope", "dev", "--class", "parent-led"}, nil},
		{[]string{"--class", "major,parent-led"}, []string{"dep:package.json:zq-beta", "dep:package.json:zq-alpha"}},
		{[]string{"--kind", "package"}, []string{"pkg:.:refresh:zq-dc"}},
		{[]string{"--kind", "residual-group", "--scope", "prod"}, []string{"res:.:shared:zq-common"}},
		// set:.:refresh's worst non-zero band is moderate; zq-alpha's is critical.
		{[]string{"--band", "moderate"}, []string{"set:.:refresh", "dep:package.json:zq-delta"}},
		{[]string{"--band", "critical", "--class", "parent-led"}, []string{"dep:package.json:zq-alpha"}},
	} {
		if got := ids(queryOK(t, append([]string{"deps", "--bundle", out}, tc.args...)...)); !slices.Equal(got, tc.want) {
			t.Errorf("deps %v: %v want %v", tc.args, got, tc.want)
		}
	}
	limited := jsonLines(t, queryOK(t, "deps", "--bundle", out, "--limit", "2"))
	if len(limited) != 3 || limited[2]["more"] == nil || limited[2]["more"].(interface{ String() string }).String() != itoa(len(want)-2) {
		t.Fatalf("--limit 2 did not add the more line: %v", limited)
	}
}

// TestQueryErrors is AC3.
func TestQueryErrors(t *testing.T) {
	parallel(t)
	out := queryTwoControllers(t)
	workspace := queryWorkspace(t)
	tampered := copyBundle(t, out)
	put(t, filepath.Join(tampered, companionName), append(get(t, filepath.Join(tampered, companionName)), ' '))
	evaluatorFour := evaluatorFourBundle(t, t.TempDir())
	for _, tc := range []struct {
		name   string
		args   []string
		exit   int
		stderr string
	}{
		{"unknown subcommand", []string{"nope", "--bundle", out}, 2, `"error":"unknown_subcommand"`},
		{"missing bundle", []string{"deps"}, 2, `"error":"usage"`},
		{"flag of another subcommand", []string{"summary", "--bundle", out, "--class", "major"}, 2, `"error":"usage"`},
		{"unknown ID", []string{"dep", "dep:package.json:nope", "--bundle", out}, 2, `"error":"unknown_id","id":"dep:package.json:nope"`},
		{"unknown copy", []string{"copy", "c-0000000000", "--bundle", out}, 2, `"error":"unknown_id"`},
		{"ambiguous name", []string{"dep", "next", "--bundle", workspace}, 2,
			`{"error":"ambiguous_name","name":"next","ids":["dep:package.json:next","dep:targets/react2shell/package.json:next"]}`},
		{"tampered companion", []string{"dep", "zq-alpha", "--bundle", tampered}, 3, `{"error":"digest_mismatch","file":"remediation.json"}`},
		{"tampered companion validated", []string{"validate", "--bundle", tampered}, 3, `remediation.json does not match the digest run.json records`},
		{"evaluator mismatch", []string{"release", "zazzles-fixture-parent", "1.0.2", "--bundle", evaluatorFour}, 3, `{"error":"evaluator_mismatch","saved":4,"current":` + itoa(recommendationEvaluator) + `}`},
		{"inputs missing", []string{"release", "next", "15.0.5", "--bundle", workspace}, 3, `{"error":"inputs_missing"}`},
		{"no bundle", []string{"summary", "--bundle", filepath.Join(t.TempDir(), "absent")}, 3, `"error":"unreadable"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := queryRun(t, tc.args...)
			if r.code != tc.exit || r.stdout != "" || !strings.Contains(r.stderr, tc.stderr) {
				t.Fatalf("exit %d (want %d)\nstdout: %q\nstderr: %s", r.code, tc.exit, r.stdout, r.stderr)
			}
			if !strings.HasPrefix(r.stderr, "{") {
				t.Fatalf("standard error is not an error object: %s", r.stderr)
			}
		})
	}
}

// treeDigest hashes every path, mode and file content under a directory.
func treeDigest(t *testing.T, dir string) string {
	t.Helper()
	h := sha256.New()
	err := filepath.WalkDir(dir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		h.Write([]byte(name + "\n" + info.Mode().String() + "\n"))
		if entry.Type().IsRegular() {
			data, err := os.ReadFile(name)
			if err != nil {
				return err
			}
			h.Write(data)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// queryEverySubcommand lists one invocation of every subcommand on the two-controller fixture.
var queryEverySubcommand = [][]string{
	{"summary"}, {"summary", "--units"}, {"deps"}, {"deps", "--decision"}, {"dep", "zq-alpha"},
	{"copy", "node_modules/zq-shared"}, {"why", "zq-shared"}, {"residual"}, {"residual", "--by", "owner"},
	{"residual", "--by", "reason"}, {"advisories"}, {"release", "zq-alpha", "1.1.0"}, {"validate"},
}

// TestQueryIsOfflineAndReadOnly is AC4: with every transport failing on use and the bundle
// directory read-only, every subcommand answers and the bundle is unchanged.
func TestQueryIsOfflineAndReadOnly(t *testing.T) {
	out := copyBundle(t, queryTwoControllers(t))
	used := false
	failing := adviceTransport(func(req *http.Request) (*http.Response, error) {
		used = true
		return &http.Response{StatusCode: 500, Body: http.NoBody}, nil
	})
	serial(t)
	saved := http.DefaultTransport
	http.DefaultTransport = failing
	t.Cleanup(func() { http.DefaultTransport = saved })
	var dirs []string
	_ = filepath.WalkDir(out, func(name string, entry fs.DirEntry, err error) error {
		if err == nil && entry.IsDir() {
			dirs = append(dirs, name)
		} else if err == nil {
			_ = os.Chmod(name, 0444)
		}
		return nil
	})
	slices.Reverse(dirs)
	for _, dir := range dirs {
		if err := os.Chmod(dir, 0555); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		for _, dir := range dirs {
			_ = os.Chmod(dir, 0755)
		}
	})
	before := treeDigest(t, out)
	env := testEnv()
	env.advisoryTransport, env.packageTransport = failing, failing
	for _, args := range queryEverySubcommand {
		r := invoke(env, append(append([]string{"query"}, args...), "--bundle", out)...)
		if r.code != 0 || r.stdout == "" {
			t.Errorf("query %v on a read-only bundle: exit %d, %s", args, r.code, r.stderr)
		}
	}
	if used {
		t.Fatal("a query used an HTTP transport")
	}
	if treeDigest(t, out) != before {
		t.Fatal("a query changed the bundle directory")
	}
}

// releaseLedger runs the evaluator in process over a bundle's saved inputs, prepared as release
// prepares them, and returns each ledger entry keyed by copy, action, install of the moved
// package (at) and package.
func releaseLedger(t *testing.T, out string) map[string][]facts.CandidateEntry {
	t.Helper()
	q, err := openQuery(out)
	if err != nil {
		t.Fatal(err)
	}
	defer q.close()
	f, err := q.loadFindings()
	if err != nil {
		t.Fatal(err)
	}
	b, err := q.rawBundle(true)
	if err != nil {
		t.Fatal(err)
	}
	ledger := map[string][]facts.CandidateEntry{}
	for _, rp := range releaseProjects(b, f, "") {
		ids := copyIDs(rp.copies)
		candidates := facts.EvaluateRecommendations(rp.graph, rp.project, rp.copies, f.Scope, b.candidates, versionPolicy(rp.project.Ecosystem))
		for _, a := range candidates.Assessments {
			for _, r := range a.Results {
				key := ids[a.Location] + "|" + r.Action + "|" + r.Location + "|" + r.Package
				ledger[key] = append(ledger[key], r.Ledger...)
			}
		}
	}
	return ledger
}

// releaseOutcome is a line's or entry's result, reason and blocking edges as one string.
func releaseOutcome(result, reason string, blocking []string) string {
	return result + " " + reason + " [" + strings.Join(blocking, ", ") + "]"
}

// TestQueryReleaseMatchesTrace is AC5: release prints one line per (affected copy, action,
// install of the named package) whose candidate actions include the package, with the result,
// reason and blocking edges the evaluator's ledger holds; the evaluation trace, which does not
// record the install, holds the same outcomes per (copy, action).
func TestQueryReleaseMatchesTrace(t *testing.T) {
	parallel(t)
	compared, otherPackage, twoInstalls := 0, false, false
	actions := map[string]map[string]bool{}
	for fixture, out := range map[string]string{"two-controllers": queryTwoControllers(t), "two-installs": queryTwoInstalls(t)} {
		trace := expandTrace(t, get(t, filepath.Join(out, filepath.FromSlash(evaluationTracePath))))
		ledger := releaseLedger(t, out)
		releases := [][2]string{{"zq-alpha", "1.1.0"}, {"zq-beta", "2.0.0"}, {"zq-shared", "1.1.0"}, {"zq-pa", "1.1.0"}}
		if fixture == "two-installs" {
			releases = [][2]string{{"zq-mid", "1.1.0"}, {"zq-gamma", "1.0.0"}, {"zq-dup", "1.1.0"}}
		}
		for _, release := range releases {
			lines := jsonLines(t, queryOK(t, "release", release[0], release[1], "--bundle", out))
			if len(lines) < 2 || lines[0]["evaluator"].(interface{ String() string }).String() != itoa(recommendationEvaluator) {
				t.Fatalf("%s release %v: %v", fixture, release, lines)
			}
			byAction := map[string][]string{}
			results := map[string]map[string]bool{}
			var keys []string
			for _, line := range lines[1:] {
				copy, action, at, pkg := line["copy"].(string), line["action"].(string), line["at"].(string), line["package"].(string)
				key := copy + "|" + action + "|" + at + "|" + release[0]
				if slices.Contains(keys, key) {
					t.Fatalf("%s release %v printed (copy, action, at) %s twice", fixture, release, key)
				}
				keys = append(keys, key)
				var blocking []string
				for _, edge := range line["blocking"].([]any) {
					e := edge.(map[string]any)
					from, _ := e["from"].(string)
					blocking = append(blocking, from+" "+e["range"].(string))
				}
				reason, _ := line["reason"].(string)
				outcome := releaseOutcome(line["result"].(string), reason, blocking)
				pair := copy + "|" + action + "|" + release[0]
				byAction[pair] = append(byAction[pair], outcome)
				if results[pair] == nil {
					results[pair] = map[string]bool{}
				}
				results[pair][line["result"].(string)] = true
				twoInstalls = twoInstalls || len(results[pair]) > 1
				otherPackage = otherPackage || pkg != release[0]
				if actions[copy] == nil {
					actions[copy] = map[string]bool{}
				}
				actions[copy][action+" "+release[0]] = true
				// The ledger entry for this exact install, when the evaluator reached it.
				for _, entry := range ledger[key] {
					if entry.Version != release[1] {
						continue
					}
					var want []string
					for _, edge := range entry.Edges {
						if edge.Result != "clears" {
							want = append(want, edge.Edge.From+" "+edge.Edge.Range)
						}
					}
					if expected := releaseOutcome(entry.Result, entry.Reason, want); outcome != expected {
						t.Errorf("%s %s: release %s, ledger %s", fixture, key, outcome, expected)
					}
					compared++
				}
			}
			if !slices.IsSorted(keys) {
				t.Errorf("%s release %v lines are not sorted by (copy, action, at): %v", fixture, release, keys)
			}
			// Every traced entry of this release is one of the printed outcomes of its (copy, action).
			for pair, entries := range trace {
				if !strings.HasSuffix(pair, "|"+release[0]) {
					continue
				}
				for _, entry := range entries {
					if entry.Version != release[1] {
						continue
					}
					var want []string
					for _, edge := range entry.Edges {
						if edge.Result != "clears" {
							want = append(want, edge.Edge.From+" "+edge.Edge.Range)
						}
					}
					if !slices.Contains(byAction[pair], releaseOutcome(entry.Result, entry.Reason, want)) {
						t.Errorf("%s %s %s: trace %s is not among the printed %v", fixture, pair, release[1],
							releaseOutcome(entry.Result, entry.Reason, want), byAction[pair])
					}
					compared++
				}
			}
		}
	}
	if compared < 5 {
		t.Fatalf("only %d outcomes could be compared with the ledger and the trace", compared)
	}
	if !otherPackage {
		t.Fatal("no named controller's copies belong to another package")
	}
	if !twoInstalls {
		t.Fatal("no copy reached through two installs of the named package with different results")
	}
	if len(actions["c-98070e9a57"]) < 2 {
		t.Fatalf("zq-shared's copy shows %d candidate actions, want two or more", len(actions["c-98070e9a57"]))
	}
	for _, tc := range []struct{ bundle, want string }{
		{evaluatorFourBundle(t, t.TempDir()), `{"error":"evaluator_mismatch","saved":4,"current":` + itoa(recommendationEvaluator) + "}\n"},
		{queryWorkspace(t), `{"error":"inputs_missing"}` + "\n"},
	} {
		r := queryRun(t, "release", "zq-alpha", "1.1.0", "--bundle", tc.bundle)
		if r.code != 3 || r.stdout != "" || r.stderr != tc.want {
			t.Errorf("release: exit %d, stdout %q, stderr %q, want %q", r.code, r.stdout, r.stderr, tc.want)
		}
	}
}
