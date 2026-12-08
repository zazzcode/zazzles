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
	twoControllers := queryTwoControllers(t)
	retouchFindings(t, twoControllers, queryFixtureMetadata)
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
		{[]string{"--class", "replace,parent-led"}, []string{"dep:package.json:zq-alpha", "dep:package.json:zq-beta"}},
		{[]string{"--kind", "package"}, []string{"pkg:.:override:zq-shared", "pkg:.:refresh:zq-pa"}},
		{[]string{"--kind", "residual-group", "--scope", "prod"}, []string{"res:.:shared:zq-common"}},
		// set:.:refresh's worst non-zero band is high; zq-alpha's is critical.
		{[]string{"--band", "high"}, []string{"set:.:refresh"}},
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
		{"evaluator mismatch", []string{"release", "zazzles-fixture-parent", "1.0.2", "--bundle", evaluatorFour}, 3, `{"error":"evaluator_mismatch","saved":4,"current":5}`},
		{"inputs missing", []string{"release", "next", "15.0.5", "--bundle", workspace}, 3, `{"error":"inputs_missing"}`},
		{"no bundle", []string{"summary", "--bundle", filepath.Join(t.TempDir(), "absent")}, 3, `"error":"unreadable"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := queryRun(tc.args...)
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

// TestQueryReleaseMatchesTrace is AC5: release prints one line per (affected copy, action) for
// the named package, with the result, reason and blocking edges the evaluation trace holds.
func TestQueryReleaseMatchesTrace(t *testing.T) {
	out := queryTwoControllers(t)
	trace := expandTrace(t, get(t, filepath.Join(out, filepath.FromSlash(evaluationTracePath))))
	actions := map[string]map[string]bool{}
	compared, otherPackage := 0, false
	for _, release := range [][2]string{{"zq-alpha", "1.1.0"}, {"zq-beta", "2.0.0"}, {"zq-shared", "1.1.0"}, {"zq-pa", "1.1.0"}} {
		lines := jsonLines(t, queryOK(t, "release", release[0], release[1], "--bundle", out))
		if len(lines) < 2 || lines[0]["evaluator"].(interface{ String() string }).String() != itoa(recommendationEvaluator) {
			t.Fatalf("release %v: %v", release, lines)
		}
		printed := map[string]map[string]any{}
		for _, line := range lines[1:] {
			copy, action, pkg := line["copy"].(string), line["action"].(string), line["package"].(string)
			key := copy + "|" + action + "|" + release[0]
			if printed[key] != nil {
				t.Fatalf("release %v printed (copy, action) %s twice", release, key)
			}
			printed[key] = line
			otherPackage = otherPackage || pkg != release[0]
			if actions[copy] == nil {
				actions[copy] = map[string]bool{}
			}
			actions[copy][action+" "+release[0]] = true
		}
		// Every ledger entry of this release has its line, with the same outcome.
		for key, entries := range trace {
			if !strings.HasSuffix(key, "|"+release[0]) {
				continue
			}
			for _, entry := range entries {
				if entry.Version != release[1] {
					continue
				}
				line := printed[key]
				if line == nil {
					t.Fatalf("release %v has no line for the traced (copy, action) %s", release, key)
				}
				var blocking []string
				for _, edge := range entry.Edges {
					if edge.Result != "clears" {
						blocking = append(blocking, edge.Edge.From+" "+edge.Edge.Range)
					}
				}
				var got []string
				for _, edge := range line["blocking"].([]any) {
					e := edge.(map[string]any)
					from, _ := e["from"].(string)
					got = append(got, from+" "+e["range"].(string))
				}
				reason, _ := line["reason"].(string)
				if line["result"] != entry.Result || reason != entry.Reason || !slices.Equal(got, blocking) {
					t.Errorf("%s %s: release %v %q %v, trace %v %q %v", key, release[1], line["result"], reason, got, entry.Result, entry.Reason, blocking)
				}
				compared++
			}
		}
	}
	if compared < 3 {
		t.Fatalf("only %d (copy, action) pairs could be compared with the trace", compared)
	}
	if !otherPackage {
		t.Fatal("no named controller's copies belong to another package")
	}
	if len(actions["c-98070e9a57"]) < 2 {
		t.Fatalf("zq-shared's copy shows %d candidate actions, want two or more", len(actions["c-98070e9a57"]))
	}
	for _, tc := range []struct{ bundle, want string }{
		{evaluatorFourBundle(t, t.TempDir()), `{"error":"evaluator_mismatch","saved":4,"current":5}` + "\n"},
		{queryWorkspace(t), `{"error":"inputs_missing"}` + "\n"},
	} {
		r := queryRun("release", "zq-alpha", "1.1.0", "--bundle", tc.bundle)
		if r.code != 3 || r.stdout != "" || r.stderr != tc.want {
			t.Errorf("release: exit %d, stdout %q, stderr %q, want %q", r.code, r.stdout, r.stderr, tc.want)
		}
	}
}
