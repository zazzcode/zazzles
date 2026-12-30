package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// countingFiles counts the bundle files each query reads.
type countingFiles struct {
	schema.Files
	reads map[string]int
}

func (c *countingFiles) Read(name string, limit int64) ([]byte, error) {
	c.reads[name]++
	return c.Files.Read(name, limit)
}

// countReads makes every later query read through a counting double and returns its counts.
func countReads(t *testing.T) *countingFiles {
	t.Helper()
	serial(t)
	counter := &countingFiles{reads: map[string]int{}}
	saved := queryFiles
	queryFiles = func(dir string) (schema.Files, func() error, error) {
		files, closer, err := saved(dir)
		counter.Files = files
		return counter, closer, err
	}
	t.Cleanup(func() { queryFiles = saved })
	return counter
}

// setRecords replaces a bundle's dependencies.jsonl and records its digest.
func setRecords(t *testing.T, out string, records []depdigest.Record) []byte {
	t.Helper()
	data, err := depdigest.Encode(records)
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(out, dependenciesName), data)
	m := runManifest(t, out)
	m.Dependencies.SHA256 = digest(data)
	if err := writeRunManifest(out, m); err != nil {
		t.Fatal(err)
	}
	return data
}

// TestQuerySchemaAndValidate is AC6.
func TestQuerySchemaAndValidate(t *testing.T) {
	parallel(t)
	for kind, name := range map[string]string{"findings": schema.Findings, "remediation": schema.Remediation, "run": schema.Run,
		"candidate-inputs": schema.CandidateInputs, "dependency": schema.Dependency, "usage": schema.Usage, "inventory": schema.Inventory} {
		want, err := schema.Raw(name)
		if err != nil {
			t.Fatal(err)
		}
		if got := queryOK(t, "schema", kind); got != string(want) {
			t.Errorf("schema %s is not the embedded file byte for byte", kind)
		}
	}
	results := func(t *testing.T, output string) map[string]string {
		got := map[string]string{}
		for _, line := range jsonLines(t, output) {
			got[line["file"].(string)] = line["result"].(string)
		}
		return got
	}
	out := queryTwoControllers(t)
	good := results(t, queryOK(t, "validate", "--bundle", out))
	for _, file := range []string{"raw/run.json", "findings.json", companionName, candidateInputsPath, "raw/projects/1/usage.json", dependenciesName} {
		if good[file] != schema.ResultValid {
			t.Errorf("good bundle: %s is %q", file, good[file])
		}
	}
	legacy08 := filepath.Join("..", "testdata", "recommendations", "legacy08")
	for name, bundle := range map[string]string{"evaluator-4": evaluatorFourBundle(t, t.TempDir()), "legacy08": legacy08} {
		for file, result := range results(t, queryOK(t, "validate", "--bundle", bundle)) {
			if result != schema.ResultLegacy && result != schema.ResultAbsent {
				t.Errorf("%s: %s is %q", name, file, result)
			}
		}
	}
	if got := results(t, queryOK(t, "validate", "--bundle", legacy08)); got[dependenciesName] != schema.ResultAbsent || got["raw/enrichment.json"] != schema.ResultLegacy {
		t.Errorf("legacy08: %v", got)
	}

	t.Run("corrupted file names its JSON pointer", func(t *testing.T) {
		bundle := copyBundle(t, out)
		data := strings.Replace(string(get(t, filepath.Join(bundle, "findings.json"))), `"scope":"all"`, `"scope":7`, 1)
		put(t, filepath.Join(bundle, "findings.json"), []byte(data))
		m := runManifest(t, bundle)
		m.AdvisoryEvidence.SHA256 = digest([]byte(data))
		if err := writeRunManifest(bundle, m); err != nil {
			t.Fatal(err)
		}
		r := queryRun(t, "validate", "--bundle", bundle)
		if r.code != 3 || r.stdout != "" || !strings.Contains(r.stderr, `{"file":"findings.json","schema":"zazzles.audit/v1","mode":"current","result":"invalid","error":"/scope: `) {
			t.Fatalf("exit %d\nstdout %q\nstderr %s", r.code, r.stdout, r.stderr)
		}
	})
	t.Run("corrupted record names its line", func(t *testing.T) {
		bundle := copyBundle(t, out)
		lines := fileLines(t, filepath.Join(bundle, dependenciesName))
		lines[1] = strings.Replace(lines[1], `"order":2`, `"order":"2"`, 1)
		data := []byte(strings.Join(lines, "\n") + "\n")
		put(t, filepath.Join(bundle, dependenciesName), data)
		m := runManifest(t, bundle)
		m.Dependencies.SHA256 = digest(data)
		if err := writeRunManifest(bundle, m); err != nil {
			t.Fatal(err)
		}
		r := queryRun(t, "validate", "--bundle", bundle)
		if r.code != 3 || r.stdout != "" || !strings.Contains(r.stderr, `"result":"invalid","line":2,"error":"/order: `) {
			t.Fatalf("exit %d\nstdout %q\nstderr %s", r.code, r.stdout, r.stderr)
		}
		if r := queryRun(t, "deps", "--bundle", bundle); r.code != 3 || r.stdout != "" || !strings.Contains(r.stderr, `"line":2,"pointer":"/order"`) {
			t.Fatalf("deps on an invalid record: exit %d, %s", r.code, r.stderr)
		}
	})
	t.Run("missing records are absent", func(t *testing.T) {
		bundle := copyBundle(t, out)
		if err := os.Remove(filepath.Join(bundle, dependenciesName)); err != nil {
			t.Fatal(err)
		}
		withoutDigestReferences(t, bundle)
		if got := results(t, queryOK(t, "validate", "--bundle", bundle)); got[dependenciesName] != schema.ResultAbsent {
			t.Fatalf("missing dependencies.jsonl: %v", got)
		}
		// Built in memory, the records are the ones the bundle stored.
		if got, want := queryOK(t, "deps", "--bundle", bundle), queryOK(t, "deps", "--bundle", out); got != want {
			t.Fatalf("records built in memory differ from the stored ones:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("legacy bundles answer every subcommand", func(t *testing.T) {
		evaluatorFour := evaluatorFourBundle(t, t.TempDir())
		for name, tc := range map[string]struct {
			bundle string
			args   [][]string
		}{
			"evaluator-4": {evaluatorFour, [][]string{{"summary"}, {"summary", "--units"}, {"deps"}, {"dep", "zazzles-fixture-parent"},
				{"copy", "node_modules/zazzles-fixture-child"}, {"why", "zazzles-fixture-child"}, {"residual"}, {"advisories"}}},
			"legacy08": {legacy08, [][]string{{"summary"}, {"summary", "--units"}, {"deps", "--kind", "dependency"}, {"dep", "zazzles-fixture-parent"},
				{"copy", "node_modules/zazzles-fixture-child"}, {"why", "zazzles-fixture-child"}, {"residual"}, {"advisories"}}},
		} {
			for _, args := range tc.args {
				got := queryOK(t, append(args, "--bundle", tc.bundle)...)
				if args[0] == "copy" && !strings.Contains(got, `"copy":"c-`) {
					t.Errorf("%s: copy without an ID: %s", name, got)
				}
			}
		}
		// legacy08's companion has no copy IDs; computed from raw/, they are the anchored ones.
		copyLine := jsonLines(t, queryOK(t, "copy", "node_modules/zazzles-fixture-child", "--bundle", legacy08))[0]
		if copyLine["copy"] != "c-e53789083b" {
			t.Errorf("legacy08 copy ID %v, want the anchored c-e53789083b", copyLine["copy"])
		}
		// Without raw/, copy IDs use the locator fallback.
		withoutRaw := oldLayoutBundle(t, t.TempDir())
		if err := os.RemoveAll(filepath.Join(withoutRaw, "raw")); err != nil {
			t.Fatal(err)
		}
		fallback := facts.CopyID(".", "npm", "unattributed>node_modules/zazzles-fixture-child", 10)
		copyLine = jsonLines(t, queryOK(t, "copy", "node_modules/zazzles-fixture-child", "--bundle", withoutRaw))[0]
		if copyLine["copy"] != fallback {
			t.Errorf("copy ID without raw/ %v, want the locator fallback %s", copyLine["copy"], fallback)
		}
		for _, args := range [][]string{{"summary"}, {"deps"}, {"residual"}, {"why", "zazzles-fixture-child"}} {
			queryOK(t, append(args, "--bundle", withoutRaw)...)
		}
		// Without raw/ only the copy's own step has a version: the companion records it.
		why := jsonLines(t, queryOK(t, "why", "zazzles-fixture-child", "--bundle", withoutRaw))[0]["shortest"].([]any)
		if len(why) != 2 || why[0] != "zazzles-fixture-parent" || why[1] != "zazzles-fixture-child@1.0.0" {
			t.Errorf("shortest without raw/: %v", why)
		}
	})
}

var verdictTotals = regexp.MustCompile(`(\d+) affected copies in [^:]+: (\d+) production, (\d+) development\.\nPlanned: (\d+) cleared by [^.]+\. Left: (\d+) in (\d+) lines?\. Code change likely: (\d+) rows?\.`)

// TestQuerySummaryMatchesDigest is AC7.
func TestQuerySummaryMatchesDigest(t *testing.T) {
	parallel(t)
	for name, out := range map[string]string{"two-controllers": queryTwoControllers(t), "pnpm-workspace": queryWorkspace(t)} {
		t.Run(name, func(t *testing.T) {
			markdown := get(t, filepath.Join(out, digestName))
			match := verdictTotals.FindStringSubmatch(string(markdown))
			if match == nil {
				t.Fatalf("no verdict in digest.md:\n%s", markdown)
			}
			summary := jsonLines(t, queryOK(t, "summary", "--bundle", out, "--units"))[0]
			for i, field := range []string{"total", "prod", "dev", "planned", "left", "residual_lines", "code_change_likely"} {
				if got := summary[field].(json.Number).String(); got != match[i+1] {
					t.Errorf("%s: summary %s, verdict %s", field, got, match[i+1])
				}
			}
			totals, err := depdigest.ParseTotals(markdown)
			if err != nil {
				t.Fatal(err)
			}
			bands := summary["by_band"].(map[string]any)
			for band, n := range totals.ByBand {
				if bands[band].(json.Number).String() != strconv.Itoa(n) {
					t.Errorf("by_band %s: %v, digest %d", band, bands[band], n)
				}
			}
			// Independently of digest.md: the totals of an in-memory build from findings.json.
			q, err := openQuery(out)
			if err != nil {
				t.Fatal(err)
			}
			built, err := q.build()
			q.close()
			if err != nil {
				t.Fatal(err)
			}
			independent := built.Header.Totals()
			sum := 0
			for _, n := range independent.ByScope {
				sum += n
			}
			for field, want := range map[string]int{"total": sum, "prod": independent.ByScope["prod"], "dev": independent.ByScope["dev"]} {
				if got := summary[field].(json.Number).String(); got != strconv.Itoa(want) {
					t.Errorf("%s: summary %s, in-memory build %d", field, got, want)
				}
			}
			if len(bands) != len(independent.ByBand) {
				t.Errorf("by_band %v, in-memory build %v", bands, independent.ByBand)
			}
			for band, n := range independent.ByBand {
				if bands[band] == nil || bands[band].(json.Number).String() != strconv.Itoa(n) {
					t.Errorf("by_band %s: %v, in-memory build %d", band, bands[band], n)
				}
			}
			units := summary["units"].(map[string]any)
			for _, label := range []string{"affected_package_versions", "advisories", "advisory_id_sets", "occurrences"} {
				if units[label] == nil {
					t.Errorf("--units lacks %s: %v", label, units)
				}
			}
			if name == "two-controllers" && (units["native_tool_count"] == nil || units["native_tool"] != "npm 12.2.0") {
				t.Errorf("--units lacks the native tool count: %v", units)
			}
		})
	}
}

// TestQueryReadsOnlyWhatItNeeds is AC8, on the synthetic large graph with stored records.
func TestQueryReadsOnlyWhatItNeeds(t *testing.T) {
	skipUnderRace(t)
	fakeTools(t)
	out := largeGraphBundle(t)
	counter := countReads(t)
	copyID := jsonLines(t, queryOK(t, "why", "zz-v0-0", "--bundle", out))[0]["copy"].(string)
	for _, tc := range []struct {
		args                    []string
		findings, inputs, notes bool
	}{
		{args: []string{"summary"}},
		{args: []string{"summary", "--units"}, findings: true},
		{args: []string{"deps"}},
		{args: []string{"deps", "--decision"}},
		{args: []string{"dep", "dep:package.json:zz-d0"}, findings: true},
		{args: []string{"copy", copyID}, findings: true},
		{args: []string{"why", "zz-v0-0"}, findings: true},
		{args: []string{"residual"}, findings: true},
		{args: []string{"advisories"}, findings: true},
		{args: []string{"release", "zz-d0", "1.0.5"}, findings: true, inputs: true},
		{args: []string{"validate"}, findings: true, inputs: true},
	} {
		clear(counter.reads)
		start := time.Now()
		queryOK(t, append(tc.args, "--bundle", out)...)
		elapsed := time.Since(start)
		findings, inputs := counter.reads["findings.json"] > 0, counter.reads[candidateInputsPath] > 0
		t.Logf("query %s: %v; read %v", strings.Join(tc.args, " "), elapsed.Round(time.Millisecond), slices.Sorted(func(yield func(string) bool) {
			for name := range counter.reads {
				if !yield(name) {
					return
				}
			}
		}))
		if inputs && !tc.inputs {
			t.Errorf("query %v decompressed the candidate inputs", tc.args)
		}
		if findings && !tc.findings {
			t.Errorf("query %v decoded findings.json", tc.args)
		}
	}
}

// TestSavedBundleQueries is AC9, on the saved NodeGoat audit after replay.
func TestSavedBundleQueries(t *testing.T) {
	root := os.Getenv(savedBundlesEnv)
	if root == "" {
		t.Skip(savedBundlesEnv + " is not set")
	}
	saved := filepath.Join(root, "nodegoat")
	if _, err := os.Stat(filepath.Join(saved, "raw", "run.json")); err != nil {
		t.Fatal(err)
	}
	fakeTools(t)
	env := testEnv()
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	out := filepath.Join(t.TempDir(), "out")
	if r := invoke(ownEnv(t, env), "ingest", "--raw", saved, "--reevaluate", "--out", out); r.code != 0 && r.code != 1 {
		t.Fatalf("replay exited %d: %s", r.code, r.stderr)
	}
	residual := jsonLines(t, queryOK(t, "residual", "--by", "controller", "--bundle", out))
	first := residual[0]
	t.Logf("residual --by controller, first line: %v", first)
	// The specification's figures (copies 39, shared 10) predate the 03 review, which keeps
	// targets per location and joins moves; on the replayed bundle grunt-npm-install's 38
	// vendored copies stay left and only it reaches them, and its range_excludes copy and the
	// copies it shared are now cleared by rows. The measured values are asserted.
	if first["controller"] != "dep:package.json:grunt-npm-install" || first["copies"].(json.Number).String() != "38" ||
		first["shared"].(json.Number).String() != "0" {
		t.Errorf("first controller line %v, want grunt-npm-install with copies 38 and shared 0", first)
	}
	why := jsonLines(t, queryOK(t, "why", "request@2.88.0", "--bundle", out))
	cypress := false
	for _, line := range why {
		t.Logf("why request@2.88.0: %v", line)
		for _, c := range line["controllers"].([]any) {
			cypress = cypress || c == "dep:package.json:cypress"
		}
	}
	if !cypress {
		t.Error("why request@2.88.0 does not name cypress as controller")
	}
	// A copy reached through several installs of request prints one line per install.
	lines := strings.Split(strings.TrimSuffix(queryOK(t, "release", "request", "2.88.0", "--bundle", out), "\n"), "\n")
	seen := map[string]bool{}
	for _, line := range lines {
		if seen[line] {
			t.Errorf("release request 2.88.0 repeats a line: %s", line)
		}
		seen[line] = true
	}
	t.Logf("release request 2.88.0: %d lines", len(lines))
}

// decisionRecords crafts a project's records from the fixture's: each member of the decision
// set by one clause, and records that the rule must not select.
func decisionRecords(t *testing.T, base []depdigest.Record, empty bool) ([]depdigest.Record, []string) {
	t.Helper()
	find := func(id string) depdigest.Record {
		for _, r := range base {
			if r.ID == id {
				data, _ := json.Marshal(r)
				var clone depdigest.Record
				if err := json.Unmarshal(data, &clone); err != nil {
					t.Fatal(err)
				}
				return clone
			}
		}
		t.Fatalf("fixture has no record %s", id)
		return depdigest.Record{}
	}
	order := 0
	row := func(r depdigest.Record) depdigest.Record {
		order++
		r.Order = new(order)
		return r
	}
	dep := func(name, class, target, basis string) depdigest.Record {
		r := find("dep:package.json:zq-alpha")
		r.ID, r.Name, r.Basis = "dep:package.json:"+name, name, basis
		r.Action.Class, r.Action.Target, r.Residual, r.Alternatives = class, target, nil, nil
		if target == "" {
			r.Target, r.Action.Commands, r.Action.CommandReason = nil, nil, "no_command_for_class"
		}
		return r
	}
	residual := find("dep:package.json:zq-beta").Residual[0]
	cause := func(r depdigest.Record, class, worst string) depdigest.Record {
		c := residual
		c.ID, c.Route.Class, c.WorstBand = r.ID+"#"+c.Reason, class, worst
		r.Residual = []depdigest.ResidualCause{c}
		return r
	}
	group := func(id, class, worst string) depdigest.Record {
		g := find("res:.:shared:zq-common")
		g.ID, g.Group.Route.Class, g.Group.WorstBand = id, class, worst
		return g
	}
	viaStep := dep("a-via-step", "refresh-in-range", "", "step")
	viaStep.Clears.Via = "set:.:refresh"
	plain := dep("e-higher-step-copy-only", "bump", "1.1.0", "plan")
	if empty {
		return []depdigest.Record{row(viaStep), row(plain), group("res:.:shared:g-override-moderate", "override", "moderate")}, nil
	}
	// The fixture states no Node version, so it has no upgrade. The record is one of another run.
	line, _, _ := bytes.Cut(get(t, "../testdata/agent-intake/node-ordering/dependencies.jsonl"), []byte("\n"))
	var runtime depdigest.Record
	if err := json.Unmarshal(line, &runtime); err != nil || runtime.ID != "rt:.:node" {
		t.Fatalf("%s: %v", runtime.ID, err)
	}
	runtime.Runtime.Impact = []string{"zq-alpha"}
	set := find("set:.:refresh")
	set.Basis = "step"
	alternatives := dep("f-full-coverage", "parent-led", "1.1.0", "plan")
	alternatives.Alternatives = []depdigest.Alternative{{Kind: "full-coverage", Target: "2.0.0", Change: "major", Clears: 1, Status: "complete"}}
	records := []depdigest.Record{
		row(runtime), row(set), row(viaStep), row(dep("b-override", "override", "", "plan")),
		row(cause(dep("c-residual-none", "parent-led", "1.1.0", "plan"), "none", "moderate")),
		row(cause(dep("d-residual-high", "bump", "1.1.0", "plan"), "override", "high")),
		row(plain), row(alternatives), find("pkg:.:refresh:zq-dc"),
		group("res:.:shared:g-override-moderate", "override", "moderate"), group("res:.:shared:h-none-low", "none", "low"),
		group("res:.:vendored:i-override-critical", "override", "critical"),
	}
	return records, []string{"rt:.:node", "set:.:refresh", "dep:package.json:b-override", "dep:package.json:c-residual-none",
		"dep:package.json:d-residual-high", "dep:package.json:f-full-coverage", "res:.:shared:h-none-low", "res:.:vendored:i-override-critical"}
}

var decisionLine = regexp.MustCompile(`(?m)^Decision set: (.*)$`)

// verdictDecision lists the record IDs the digest's verdict line names for one project.
func verdictDecision(t *testing.T, header depdigest.Header, records []depdigest.Record) []string {
	t.Helper()
	markdown, _ := depdigest.Render(header, records)
	match := decisionLine.FindStringSubmatch(string(markdown))
	if match == nil {
		t.Fatalf("no decision line:\n%s", markdown)
	}
	var ids []string
	if match[1] == "none." {
		return nil
	}
	text := strings.TrimSuffix(match[1], " Open their records; every other row is complete here.")
	for _, clause := range strings.Split(strings.TrimSuffix(text, "."), "; ") {
		if numbers, ok := strings.CutPrefix(clause, "rows "); ok {
			for _, n := range strings.Split(numbers, ", ") {
				for _, r := range records {
					if r.Order != nil && strconv.Itoa(*r.Order) == n {
						ids = append(ids, r.ID)
					}
				}
			}
		}
		if groups, ok := strings.CutPrefix(clause, "left-open groups "); ok {
			for _, g := range strings.Split(groups, ", ") {
				ids = append(ids, strings.Trim(g, "`"))
			}
		}
	}
	return ids
}

// TestQueryDecisionSet is AC10's decision set: deps --decision returns exactly the records the
// verdict line names, as stored, without reading digest.md.
func TestQueryDecisionSet(t *testing.T) {
	out := queryTwoControllers(t)
	q, err := openQuery(out)
	if err != nil {
		t.Fatal(err)
	}
	built, err := q.build()
	q.close()
	if err != nil {
		t.Fatal(err)
	}
	for _, empty := range []bool{false, true} {
		bundle := copyBundle(t, out)
		records, want := decisionRecords(t, built.Records, empty)
		data := setRecords(t, bundle, records)
		if verdict := verdictDecision(t, built.Header, records); !slices.Equal(verdict, want) {
			t.Fatalf("crafted records: verdict names %v, want %v", verdict, want)
		}
		counter := countReads(t)
		for _, args := range [][]string{{"--decision"}, {"--decision", "--kind", "package"}} {
			got := queryOK(t, append([]string{"deps", "--bundle", bundle}, args...)...)
			var wantLines []string
			for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
				for _, id := range want {
					if strings.Contains(line, `"id":"`+id+`"`) {
						wantLines = append(wantLines, line)
					}
				}
			}
			if wantText := strings.Join(wantLines, "\n"); strings.TrimSuffix(got, "\n") != wantText {
				t.Errorf("deps %v (empty set %v):\n%s\nwant:\n%s", args, empty, got, wantText)
			}
		}
		if counter.reads[digestName] != 0 {
			t.Error("deps --decision read digest.md")
		}
	}
}

// TestQueryAdvisorySymbols is AC10's symbols: the sorted, deduplicated union of the OSV and NVD
// affected-symbol names, at most 10, omitted when there are none.
func TestQueryAdvisorySymbols(t *testing.T) {
	parallel(t)
	out := queryTwoControllers(t)
	retouchFindings(t, out, queryFixtureMetadata)
	symbols := map[string]any{}
	for _, line := range jsonLines(t, queryOK(t, "advisories", "--bundle", out)) {
		if value, present := line["symbols"]; present {
			symbols[line["id"].(string)] = value
		}
	}
	want := []any{"merge", "parse01", "parse02", "parse03", "parse04", "parse05", "parse06", "parse07", "parse08", "parse09"}
	if got, _ := symbols["GHSA-zq00-0000-0001"].([]any); !slices.Equal(got, want) {
		t.Errorf("OSV and NVD symbols: %v", got)
	}
	if got, _ := symbols["GHSA-zq00-0000-0002"].([]any); !slices.Equal(got, []any{"render"}) {
		t.Errorf("NVD-only symbols: %v", got)
	}
	if _, present := symbols["GHSA-zq00-0000-0003"]; present || len(symbols) != 2 {
		t.Errorf("symbols written without affected symbols: %v", symbols)
	}
}

// TestQueryAdvisoryID is AC10's --id: only the named advisories, by primary ID or alias, and
// exit 2 for an ID the bundle does not hold.
func TestQueryAdvisoryID(t *testing.T) {
	parallel(t)
	out := queryTwoControllers(t)
	retouchFindings(t, out, queryFixtureMetadata)
	ids := func(args ...string) []string {
		var got []string
		for _, line := range jsonLines(t, queryOK(t, append([]string{"advisories", "--bundle", out}, args...)...)) {
			got = append(got, line["id"].(string))
		}
		return got
	}
	if got := ids("--id", "CVE-2026-0001"); !slices.Equal(got, []string{"GHSA-zq00-0000-0001"}) {
		t.Errorf("--id by alias: %v", got)
	}
	if got := ids("--id", "GHSA-zq00-0000-0003,npm-advisory:201"); !slices.Equal(got, []string{"GHSA-zq00-0000-0002", "GHSA-zq00-0000-0003"}) {
		t.Errorf("--id by primary ID and alias: %v", got)
	}
	// An ID and its own alias name one advisory, printed once.
	if got := ids("--id", "GHSA-zq00-0000-0001,CVE-2026-0001"); !slices.Equal(got, []string{"GHSA-zq00-0000-0001"}) {
		t.Errorf("--id with an ID and its alias: %v", got)
	}
	r := queryRun(t, "advisories", "--bundle", out, "--id", "GHSA-zq00-0000-0001,GHSA-nope-nope-nope")
	if r.code != 2 || r.stdout != "" || r.stderr != `{"error":"unknown_id","id":"GHSA-nope-nope-nope"}`+"\n" {
		t.Fatalf("unknown --id: exit %d, %q, %q", r.code, r.stdout, r.stderr)
	}
}

// TestQueryShownID: a line names the record a reader sees only when it is not the ID.
func TestQueryShownID(t *testing.T) {
	parallel(t)
	out := queryTwoControllers(t)
	retouchFindings(t, out, func(f *model.Findings) {
		for i := range f.Projects[0].Libraries {
			for j := range f.Projects[0].Libraries[i].Advisories {
				if a := &f.Projects[0].Libraries[i].Advisories[j]; a.ID() == "GHSA-zq00-0000-0001" {
					a.IDs = append(a.IDs, "GHSA-zq99-0000-0001")
					a.URL = model.GitHubAdvisoryURL + "GHSA-zq99-0000-0001"
				}
			}
		}
	})
	shown := map[string]any{}
	for _, line := range jsonLines(t, queryOK(t, "advisories", "--bundle", out)) {
		if value, present := line["shown_id"]; present {
			shown[line["id"].(string)] = value
		}
	}
	if len(shown) != 1 || shown["GHSA-zq00-0000-0001"] != "GHSA-zq99-0000-0001" {
		t.Errorf("shown_id: %v", shown)
	}
}

// TestQueryBoundedReads checks that no query follows a link out of the bundle or reads a file
// beyond its limit; either is a reported error.
func TestQueryBoundedReads(t *testing.T) {
	parallel(t)
	out := queryTwoControllers(t)
	outside := filepath.Join(t.TempDir(), "outside")
	t.Run("file link out", func(t *testing.T) {
		bundle := copyBundle(t, out)
		put(t, outside+".json", get(t, filepath.Join(bundle, "findings.json")))
		if err := os.Remove(filepath.Join(bundle, "findings.json")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside+".json", filepath.Join(bundle, "findings.json")); err != nil {
			t.Fatal(err)
		}
		for _, args := range [][]string{{"advisories"}, {"dep", "zq-alpha"}, {"validate"}} {
			r := queryRun(t, append(args, "--bundle", bundle)...)
			if r.code != 3 || r.stdout != "" || !strings.Contains(r.stderr, "findings.json is not a regular file inside the bundle") {
				t.Errorf("query %v through a link: exit %d, %s", args, r.code, r.stderr)
			}
		}
	})
	t.Run("directory link out", func(t *testing.T) {
		bundle := copyBundle(t, out)
		moved := filepath.Join(t.TempDir(), "raw")
		if err := os.Rename(filepath.Join(bundle, "raw"), moved); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(moved, filepath.Join(bundle, "raw")); err != nil {
			t.Fatal(err)
		}
		if r := queryRun(t, "summary", "--bundle", bundle); r.code != 3 || r.stdout != "" || !strings.Contains(r.stderr, `"file":"raw/run.json"`) {
			t.Errorf("query through a linked raw/: exit %d, %s", r.code, r.stderr)
		}
	})
	t.Run("file over its limit", func(t *testing.T) {
		bundle := copyBundle(t, out)
		usage := filepath.Join(bundle, "raw", "projects", "1", "usage.json")
		put(t, usage, append(get(t, usage), make([]byte, usageFileLimit)...))
		for _, args := range [][]string{{"dep", "zq-alpha"}, {"validate"}} {
			r := queryRun(t, append(args, "--bundle", bundle)...)
			if r.code != 3 || r.stdout != "" || !strings.Contains(r.stderr, "usage.json exceeds its 1048576-byte limit") {
				t.Errorf("query %v on an oversized file: exit %d, %s", args, r.code, r.stderr)
			}
		}
	})
}

// TestQueryLimitsMatchReaders pins the schema package's read limits to the audit's own.
func TestQueryLimitsMatchReaders(t *testing.T) {
	if schema.FindingsLimit != copyByteLimit || schema.RemediationLimit != prettyCompanionLimit || schema.InputsLimit != candidateInputLimit ||
		schema.DependenciesLimit != depdigest.FileLimit || schema.UsageLimit != usageFileLimit ||
		schema.RecordLimit != depdigest.RecordLimit {
		t.Fatal("schema read limits differ from the audit's readers")
	}
}
