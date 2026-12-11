package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/report"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// The answer keys in these tests are written by hand from the fixtures under
// audit/testdata/compare (see its README); none is copied from a comparison run.

// auditFixture runs an offline audit of a compare fixture with the named comparison context and
// returns the bundle directory. The fixture is cloned so that the run never writes to testdata.
func auditFixture(t *testing.T, fixture, context string, flags ...string) string {
	t.Helper()
	dir := t.TempDir()
	target := cloneFixture(t, dir, filepath.Join("compare", fixture))
	return auditTarget(t, target, filepath.Join(dir, "bundle"), context, flags...)
}

func auditTarget(t *testing.T, target, out, context string, flags ...string) string {
	t.Helper()
	args := []string{"run", "--target", target, "--out", out, "--no-input"}
	if context != "" {
		if !strings.ContainsRune(context, os.PathSeparator) {
			context = filepath.Join("../testdata/compare/contexts", context+".json")
		}
		args = append(args, "--comparison-context", context)
	}
	expect(t, 0, testEnv(), append(args, flags...)...)
	return out
}

func compareArgs(before, after string, extra ...string) []string {
	return append([]string{"compare", "--before", before, "--after", after}, extra...)
}

func decodeSummary(t *testing.T, line string) compare.Summary {
	t.Helper()
	var s compare.Summary
	dec := json.NewDecoder(strings.NewReader(line))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		t.Fatalf("summary: %v\n%s", err, line)
	}
	return s
}

func compareSummary(t *testing.T, before, after string, extra ...string) compare.Summary {
	t.Helper()
	return decodeSummary(t, expect(t, 0, testEnv(), compareArgs(before, after, extra...)...).stdout)
}

// compareStream returns the summary and detail rows of one jsonl replay.
func compareStream(t *testing.T, before, after string, extra ...string) (compare.Summary, []compare.Row, []string) {
	t.Helper()
	got := expect(t, 0, testEnv(), compareArgs(before, after, append([]string{"--format", "jsonl"}, extra...)...)...)
	lines := strings.Split(strings.TrimSuffix(got.stdout, "\n"), "\n")
	// Every line validates against the published comparison schema in current mode.
	for i, line := range lines {
		if err := schema.Validate(schema.Comparison, []byte(line), schema.Current); err != nil {
			t.Fatalf("line %d does not match the comparison schema: %v", i, err)
		}
	}
	s := decodeSummary(t, lines[0])
	var rows []compare.Row
	for i, line := range lines[1:] {
		var r compare.Row
		dec := json.NewDecoder(strings.NewReader(line))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&r); err != nil {
			t.Fatalf("row %d: %v", i+1, err)
		}
		rows = append(rows, r)
	}
	return s, rows, lines
}

func advisoryOutcomes(rows []compare.Row) map[string][]string {
	out := map[string][]string{}
	for _, r := range rows {
		if r.Kind == compare.KindAdvisory {
			out[r.Outcome] = append(out[r.Outcome], r.Subject)
		}
	}
	for k := range out {
		slices.Sort(out[k])
	}
	return out
}

func checkTally(t *testing.T, label string, got *compare.Tally, want compare.Tally) {
	t.Helper()
	if got == nil || *got != want {
		t.Errorf("%s tally = %+v, want %+v", label, got, want)
	}
}

func writeJSON(t *testing.T, path string, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	put(t, path, b)
	return path
}

// TestCompareFeedOmission is the Audit 15 red test: the vulnerable lock is unchanged and the
// advisory simply disappears from the feed. Subtracting counts would report two fixed copies;
// the comparison must report zero clears and keep both copies inconclusive.
func TestCompareFeedOmission(t *testing.T) {
	fakeTools(t, "npm", "pnpm")
	base := auditFixture(t, "npm/base", "npm")
	drop := auditFixture(t, "npm/feed-drop", "npm")
	s, rows, _ := compareStream(t, base, drop)
	checkTally(t, "copy whole", s.Counts.Copy.Whole, compare.Tally{BeforeAffected: 2, Inconclusive: 2})
	// Transitions count advisory-unit pairs: one advisory on two copies is two transitions.
	if s.Counts.Transitions.Whole.Cleared != 0 || s.Counts.Transitions.Whole.Inconclusive != 2 {
		t.Errorf("transitions = %+v, want zero cleared and two inconclusive", s.Counts.Transitions.Whole)
	}
	if s.Status != "partial" || !slices.Contains(s.StatusReasons, "inconclusive_rows") {
		t.Errorf("status = %s %v", s.Status, s.StatusReasons)
	}
	advisories := 0
	for _, r := range rows {
		if r.Kind != compare.KindAdvisory {
			continue
		}
		advisories++
		if r.Outcome != compare.OutcomeInconclusive || !slices.Contains(r.Reasons, "feed_omission_same_version") || r.MatchBasis != "anchor" {
			t.Errorf("row %s = %s %s %v", r.Subject, r.Outcome, r.MatchBasis, r.Reasons)
		}
	}
	if advisories != 2 {
		t.Errorf("advisory rows = %d, want one per copy", advisories)
	}
	if m := s.MovementCounts; m.VersionsChanged != 0 || m.PackagesAdded != 0 || m.InputsChanged != 0 || *m.EdgesAdded != 0 {
		t.Errorf("identical locks moved: %+v", m)
	}
}

// TestCompareNestedCopyClear is the positive control on the same lineage: one nested copy is
// fixed, its sibling stays vulnerable and an unrelated upgrade introduces a new advisory.
func TestCompareNestedCopyClear(t *testing.T) {
	fakeTools(t, "npm", "pnpm")
	base := auditFixture(t, "npm/base", "npm")
	fix := auditFixture(t, "npm/fix-one", "npm")
	s, rows, _ := compareStream(t, base, fix)
	checkTally(t, "copy whole", s.Counts.Copy.Whole, compare.Tally{BeforeAffected: 2, AfterAffected: 2, Cleared: 1, Remaining: 1, Survivors: 1, New: 1})
	want := map[string][]string{"cleared": {"vuln"}, "remaining": {"vuln"}, "new": {"clean"}}
	if got := advisoryOutcomes(rows); !equalOutcomes(got, want) {
		t.Errorf("outcomes = %v, want %v", got, want)
	}
	for _, r := range rows {
		if r.Kind == compare.KindAdvisory && r.Outcome == "cleared" &&
			(r.Before.Units[0].Location != "node_modules/a/node_modules/vuln" || r.After.Units[0].Version != "1.1.0") {
			t.Errorf("cleared the wrong copy: %+v", r.Before.Units)
		}
		if r.Kind == compare.KindAdvisory && r.Outcome == "new" && !slices.Contains(r.Reasons, "remediation_regression") {
			t.Errorf("new advisory lacks the regression reason: %v", r.Reasons)
		}
	}
	if s.Counts.Record.Whole != nil || s.Counts.Record.WholeReason != "no_record_precision_project" {
		t.Errorf("copy-precision project produced record totals: %+v", s.Counts.Record)
	}
}

func equalOutcomes(got, want map[string][]string) bool {
	if len(got) != len(want) {
		return false
	}
	for k, v := range want {
		if !slices.Equal(got[k], v) {
			return false
		}
	}
	return true
}

// TestCompareBoundReplay checks identity, binding and byte-identical replay.
func TestCompareBoundReplay(t *testing.T) {
	log := fakeTools(t, "npm", "pnpm")
	base := auditFixture(t, "npm/base", "npm")
	again := auditFixture(t, "npm/base", "npm")
	drop := auditFixture(t, "npm/feed-drop", "npm")
	fix := auditFixture(t, "npm/fix-one", "npm")

	// Under the fixed test clock the two audits write byte-identical bundles, so their side IDs
	// agree; real runs differ in recorded timings and get distinct side IDs with empty movement.
	same := compareSummary(t, base, again)
	if same.BeforeID != same.AfterID || same.Counts.Copy.Whole.Cleared != 0 || same.Counts.Copy.Whole.Remaining != 2 ||
		same.Binding.Status != "bound" {
		t.Errorf("identical audits in different dirs: %s %s %+v %+v", same.BeforeID, same.AfterID, same.Counts.Copy.Whole, same.Binding)
	}
	for _, r := range compareRowsOf(t, base, again) {
		if r.Kind == compare.KindMovement {
			t.Errorf("identical inputs produced movement %s %v", r.Subject, r.Reasons)
		}
	}
	changed := compareSummary(t, base, fix)
	if changed.BeforeID == changed.AfterID || changed.ComparisonID == same.ComparisonID ||
		!strings.HasPrefix(changed.BeforeID, "s-") || !strings.HasPrefix(changed.ComparisonID, "x-") {
		t.Errorf("changed lock kept identities: %+v", changed)
	}
	if changed.Binding.Status != "bound" || changed.Binding.BeforeProvenance != "manifest" {
		t.Errorf("binding = %+v", changed.Binding)
	}
	if feed := compareSummary(t, base, drop); feed.BeforeID == feed.AfterID {
		t.Error("a different feed response kept the side identity")
	}

	// Replay: the same pair is byte-identical across repeats and relocated bundles, the summary is
	// the first jsonl line, each --row is the matching jsonl line, and detail_sha256 covers the rows.
	argv := get(t, log)
	trees := []string{treeDigest(t, base), treeDigest(t, fix)}
	first, rows, lines := compareStream(t, base, fix)
	_, _, repeat := compareStream(t, base, fix)
	relocated, elsewhere := filepath.Join(t.TempDir(), "moved", "before"), filepath.Join(t.TempDir(), "elsewhere")
	copyTree(t, base, relocated)
	copyTree(t, fix, elsewhere)
	_, _, moved := compareStream(t, relocated, elsewhere)
	if !slices.Equal(lines, repeat) || !slices.Equal(lines, moved) {
		t.Error("replay is not byte-identical across repeats and relocation")
	}
	if summary := expect(t, 0, testEnv(), compareArgs(base, fix)...).stdout; summary != lines[0]+"\n" {
		t.Error("summary differs from the first jsonl line")
	}
	detail := strings.Join(lines[1:], "\n") + "\n"
	if sum := sha256.Sum256([]byte(detail)); hex.EncodeToString(sum[:]) != first.DetailSHA256 || first.DetailCount != len(rows) {
		t.Errorf("detail digest or count do not cover the rows: %d rows", len(rows))
	}
	for i, r := range rows {
		if got := expect(t, 0, testEnv(), compareArgs(base, fix, "--row", r.ID)...).stdout; got != lines[i+1]+"\n" {
			t.Errorf("--row %s differs from its jsonl line", r.ID)
		}
	}
	if !bytes.Equal(argv, get(t, log)) {
		t.Error("compare started a package-manager subprocess")
	}
	if treeDigest(t, base) != trees[0] || treeDigest(t, fix) != trees[1] {
		t.Error("compare wrote to an input bundle")
	}
}

func compareRowsOf(t *testing.T, before, after string) []compare.Row {
	t.Helper()
	_, rows, _ := compareStream(t, before, after)
	return rows
}

// TestCompareFrozenSource proves the exact frozen-source path end to end: receipts computed from
// the saved feed responses make the source coverage complete without changing the answer key.
// fixtureContent is the synthetic frozen feed fixture every frozen declaration names.
const fixtureContent = "synthetic frozen feed fixture 1"

// frozenContext writes a declaration of the ecosystem's saved context that names a frozen feed
// fixture file beside it and links every report to it by a receipt. edit may change the
// evidence origin before it is written.
func frozenContext(t *testing.T, dir, ecosystem, name string, edit func(map[string]any), reports ...string) string {
	t.Helper()
	var d map[string]any
	if err := json.Unmarshal(get(t, "../testdata/compare/contexts/"+ecosystem+".json"), &d); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(dir, "fixture.bin"), []byte(fixtureContent))
	fixture := digest([]byte(fixtureContent))
	receipts := []map[string]string{}
	for _, r := range reports {
		receipts = append(receipts, map[string]string{"request_sha256": digest([]byte("request " + filepath.Base(r))),
			"response_sha256": digest(get(t, r)), "fixture_sha256": fixture})
	}
	origin := map[string]any{"class": "frozen_fixture", "feed_fixture": "fixture-1", "feed_fixture_sha256": fixture,
		"feed_fixture_file": "fixture.bin", "receipts": receipts}
	if edit != nil {
		edit(origin)
	}
	d["evidence_origin"] = origin
	return writeJSON(t, filepath.Join(dir, name+".json"), d)
}

func TestCompareFrozenSource(t *testing.T) {
	fakeTools(t, "npm", "pnpm")
	dir := t.TempDir()
	declare := func(name string, responses ...string) string {
		return frozenContext(t, dir, "npm", name, nil, responses...)
	}
	reports := func(fixture string) []string {
		return []string{"../testdata/compare/" + fixture + "/all.json", "../testdata/compare/" + fixture + "/prod.json"}
	}
	base := auditFixture(t, "npm/base", declare("base", reports("npm/base")...))
	fix := auditFixture(t, "npm/fix-one", declare("fix", reports("npm/fix-one")...))
	if strings.Contains(string(get(t, filepath.Join(fix, "raw", "comparison-context.json"))), "fixture.bin") {
		t.Error("the capture saved the fixture file path")
	}
	s := compareSummary(t, base, fix)
	for _, c := range s.Coverage {
		if c.Dimension == "source" && (c.Status != "complete" || len(c.Reasons) != 0) {
			t.Errorf("frozen source coverage = %+v", c)
		}
	}
	checkTally(t, "copy whole", s.Counts.Copy.Whole, compare.Tally{BeforeAffected: 2, AfterAffected: 2, Cleared: 1, Remaining: 1, Survivors: 1, New: 1})

	// Receipts for another state's responses do not match the saved passes, and a fixture
	// digest Audit did not observe itself is only supplied text: neither is a frozen source.
	partial := auditFixture(t, "npm/fix-one", declare("partial", reports("npm/base")...))
	unobserved := auditFixture(t, "npm/fix-one", frozenContext(t, dir, "npm", "unobserved", func(o map[string]any) {
		delete(o, "feed_fixture_file")
	}, reports("npm/fix-one")...))
	for name, after := range map[string]string{"unmatched pass": partial, "unobserved fixture": unobserved} {
		s := compareSummary(t, base, after)
		for _, c := range s.Coverage {
			if c.Dimension == "source" && c.Status != "partial" {
				t.Errorf("%s treated as frozen: %+v", name, c)
			}
		}
		// The nested clear still rests on the predicate the surviving copy evidences after.
		_, rows, _ := compareStream(t, base, after)
		for _, r := range rows {
			if strings.Contains(r.MatchBasis, "frozen_source") {
				t.Errorf("%s: row %s rests on a frozen source", name, r.ID)
			}
		}
	}
	// A fixture file whose bytes do not match the declared digest is refused at capture.
	mismatch := frozenContext(t, dir, "npm", "mismatch", func(o map[string]any) {
		o["feed_fixture_sha256"] = digest([]byte("another fixture"))
	}, reports("npm/fix-one")...)
	target := cloneFixture(t, t.TempDir(), "compare/npm/fix-one")
	r := expect(t, 2, testEnv(), "run", "--target", target, "--out", filepath.Join(t.TempDir(), "bundle"), "--no-input", "--comparison-context", mismatch)
	if !strings.Contains(r.stderr, "does not match feed_fixture_sha256") {
		t.Errorf("mismatch stderr = %q", r.stderr)
	}
}

func workspaceObjective(t *testing.T, beforeID, kind string, extra map[string]any) string {
	t.Helper()
	o := map[string]any{"schema": compare.ObjectiveSchema, "kind": kind, "before_id": beforeID, "scope": "all",
		"projects": []map[string]any{{"dir": ".", "ecosystem": "pnpm", "members": []string{"apps/a"}}}}
	for k, v := range extra {
		o[k] = v
	}
	return writeJSON(t, filepath.Join(t.TempDir(), "objective.json"), o)
}

// TestCompareWorkspaceObjective uses the pnpm workspace oracle: apps/a fixes its own duplicate,
// drops its dev link to the shared library, apps/b upgrades into a new advisory, a peer host moves
// and the zero-hit importer apps/c changes a clean dependency.
func TestCompareWorkspaceObjective(t *testing.T) {
	fakeTools(t, "npm", "pnpm")
	before := auditFixture(t, "pnpm/workspace-oracle/before", "pnpm")
	after := auditFixture(t, "pnpm/workspace-oracle/after", "pnpm")
	whole := compare.Tally{BeforeAffected: 6, AfterAffected: 6, Cleared: 1, Remaining: 5, Survivors: 5, New: 1}

	d, rows, _ := compareStream(t, before, after)
	checkTally(t, "descriptive whole", d.Counts.Copy.Whole, whole)
	if d.Status != "complete" || d.ObjectiveID != nil || d.ObjectiveResult != nil || d.Counts.Copy.SelectedReason != "descriptive" {
		t.Errorf("descriptive summary = %s %v %v", d.Status, d.StatusReasons, d.Counts.Copy)
	}
	want := map[string][]string{"cleared": {"zz-dup"}, "new": {"zz-clean"},
		"remaining": {"zz-dev", "zz-dup", "zz-peer", "zz-private", "zz-shared"}}
	if got := advisoryOutcomes(rows); !equalOutcomes(got, want) {
		t.Errorf("outcomes = %v, want %v", got, want)
	}
	var dupCopy, dupKey string
	for _, r := range rows {
		if r.Kind == compare.KindAdvisory && r.Outcome == "cleared" {
			dupCopy, dupKey = r.Before.Units[0].ID, r.Advisory.Key
		}
		if r.Kind == compare.KindAdvisory && (r.Subject == "zz-shared" || r.Subject == "zz-peer") && !slices.Contains(r.Reasons, "reach_lost:apps/a") {
			t.Errorf("%s does not record that apps/a no longer reaches it: %v", r.Subject, r.Reasons)
		}
		if strings.Contains(r.Subject, "zz-boot") {
			t.Errorf("the boot document became a project row: %s", r.Subject)
		}
	}

	all, allRows, _ := compareStream(t, before, after, "--objective", workspaceObjective(t, d.BeforeID, "all", nil))
	checkTally(t, "all whole", all.Counts.Copy.Whole, whole)
	// Association under the apps/a objective: its own declaration and manifest changes and the
	// moved peer are objective movement; the zero-hit importer apps/c and apps/b's regression are
	// outside it; the shared lock is unattributed.
	association := map[string]string{}
	for _, r := range allRows {
		association[r.Kind+" "+r.Subject+" "+r.Outcome] = r.Association
	}
	for key, want := range map[string]string{
		"movement declaration:apps/a/package.json>common>dev ": "objective",
		"movement input:apps/a/package.json|member_manifest ":  "objective",
		"movement zz-peer ": "objective",
		"movement zz-tidy ": "collateral",
		"movement declaration:apps/c/package.json>zz-tidy>prod ": "collateral",
		"movement input:pnpm-lock.yaml|lock ":                    "unattributed",
		"advisory zz-clean new":                                  "collateral",
		"advisory zz-dup cleared":                                "objective",
		"advisory zz-dev remaining":                              "collateral",
	} {
		if association[key] != want {
			t.Errorf("%q association = %q, want %q", key, association[key], want)
		}
	}
	for _, r := range allRows {
		if r.Kind == compare.KindMovement && r.Subject == "zz-peer" && !slices.Contains(r.Reasons, "placement_moved") {
			t.Errorf("the peer reparent is not a placement move: %v", r.Reasons)
		}
	}
	checkTally(t, "all selected", all.Counts.Copy.Selected, compare.Tally{BeforeAffected: 4, AfterAffected: 1, Cleared: 1, Remaining: 3, Survivors: 1})
	if all.ObjectiveResult == nil || all.ObjectiveResult.Result != "open" || all.ObjectiveID == nil || all.ComparisonID == d.ComparisonID {
		t.Errorf("all objective = %+v", all.ObjectiveResult)
	}

	threshold := compareSummary(t, before, after, "--objective", workspaceObjective(t, d.BeforeID, "threshold", map[string]any{"severity_floor": "critical"}))
	checkTally(t, "threshold whole", threshold.Counts.Copy.Whole, whole)
	if threshold.ObjectiveResult == nil || threshold.ObjectiveResult.Result != "met_in_compared_state" {
		t.Errorf("threshold objective = %+v", threshold.ObjectiveResult)
	}
	// Key: apps/a keeps three affected high copies after, so a low floor stays open.
	low := compareSummary(t, before, after, "--objective", workspaceObjective(t, d.BeforeID, "threshold", map[string]any{"severity_floor": "low"}))
	checkTally(t, "low threshold whole", low.Counts.Copy.Whole, whole)
	if low.ObjectiveResult == nil || low.ObjectiveResult.Result != "open" {
		t.Errorf("low threshold objective = %+v", low.ObjectiveResult)
	}

	// A bounded target names the advisory by the qualified key a row publishes or by a bare ID.
	for _, advisory := range []string{dupKey, strings.SplitN(dupKey, "@", 2)[0]} {
		target := map[string]any{"dir": ".", "ecosystem": "pnpm", "unit": "copy", "id": dupCopy, "advisory": advisory}
		bounded := compareSummary(t, before, after, "--objective", workspaceObjective(t, d.BeforeID, "bounded", map[string]any{"targets": []any{target}}))
		checkTally(t, "bounded whole", bounded.Counts.Copy.Whole, whole)
		if r := bounded.ObjectiveResult; r == nil || r.Result != "met_in_compared_state" || len(r.Targets) != 1 || r.Targets[0].Outcome != "cleared" || r.Regressions != 1 {
			t.Errorf("bounded objective %s = %+v", advisory, r)
		}
	}

	for _, tc := range []struct {
		name, code string
		objective  string
	}{
		{"unknown key", "objective_unknown_key", workspaceObjective(t, d.BeforeID, "bounded", map[string]any{"targets": []any{
			map[string]any{"dir": ".", "ecosystem": "pnpm", "unit": "copy", "id": "c-0000000000", "advisory": dupKey}}})},
		{"wrong baseline", "objective_wrong_baseline", workspaceObjective(t, d.AfterID, "all", nil)},
		{"invented member", "objective_member", writeJSON(t, filepath.Join(t.TempDir(), "o.json"), map[string]any{
			"schema": compare.ObjectiveSchema, "kind": "all", "before_id": d.BeforeID, "scope": "all",
			"projects": []map[string]any{{"dir": ".", "ecosystem": "pnpm", "members": []string{"apps/zz"}}}})},
		{"threshold without floor", "objective_floor", workspaceObjective(t, d.BeforeID, "threshold", nil)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := expect(t, 2, testEnv(), compareArgs(before, after, "--objective", tc.objective)...)
			if got.stdout != "" || !strings.Contains(got.stderr, tc.code) {
				t.Errorf("stdout %q stderr %q, want %s", got.stdout, got.stderr, tc.code)
			}
		})
	}
	// An objective written for a later schema major is an unsupported input schema: exit 3.
	v2 := writeJSON(t, filepath.Join(t.TempDir(), "v2.json"), map[string]any{
		"schema": "zazzles.audit.comparison-objective/v2", "kind": "all", "before_id": d.BeforeID, "scope": "all",
		"projects": []map[string]any{{"dir": ".", "ecosystem": "pnpm", "members": []string{"apps/a"}}}})
	if got := expect(t, 3, testEnv(), compareArgs(before, after, "--objective", v2)...); got.stdout != "" ||
		!strings.Contains(got.stderr, compare.ObjectiveUnsupported) {
		t.Errorf("v2 objective: stdout %q stderr %q", got.stdout, got.stderr)
	}
}

// TestCompareComposerRecord checks a record-precision clear through the CLI: the production lock
// upgrades past the affected range and the dev advisory stays.
func TestCompareComposerRecord(t *testing.T) {
	fakeTools(t)
	before := composerBundle(t, "before", 1, 1)
	after := composerBundle(t, "after", 1, 0)
	s, rows, _ := compareStream(t, before, after)
	checkTally(t, "record whole", s.Counts.Record.Whole, compare.Tally{BeforeAffected: 2, AfterAffected: 1, Cleared: 1, Remaining: 1, Survivors: 1})
	if s.Counts.Copy.Whole != nil {
		t.Errorf("record-precision project produced copy totals: %+v", s.Counts.Copy)
	}
	for _, r := range rows {
		if r.Kind != compare.KindAdvisory {
			continue
		}
		if r.Precision != compare.PrecisionRecord {
			t.Errorf("%s precision = %s", r.Subject, r.Precision)
		}
		switch r.Subject {
		case "acme/lib":
			if r.Outcome != "cleared" {
				t.Errorf("acme/lib = %s %s %v", r.Outcome, r.MatchBasis, r.Reasons)
			}
		case "acme/devtool":
			if r.Outcome != "remaining" {
				t.Errorf("acme/devtool = %s %v", r.Outcome, r.Reasons)
			}
		default:
			t.Errorf("unexpected advisory row %s", r.Subject)
		}
	}
}

// TestCompareLegacyAndIntegrity checks the exact downgrade of each legacy shape and that every
// integrity failure exits 3 with empty stdout and a bounded diagnostic.
func TestCompareLegacyAndIntegrity(t *testing.T) {
	fakeTools(t, "npm", "pnpm")
	current := auditFixture(t, "npm/base", "npm")
	fix := auditFixture(t, "npm/fix-one", "npm")
	uncaptured := auditFixture(t, "npm/base", "")
	legacy08 := filepath.Join("..", "testdata", "recommendations", "legacy08")
	findingsOnly := oldLayoutBundle(t, t.TempDir())
	if err := os.RemoveAll(filepath.Join(findingsOnly, "raw")); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, before, after string
		downgrades          [2][]string
		binding             []string
	}{
		{"current", current, fix, [2][]string{{}, {}}, []string{}},
		{"missing capture", current, uncaptured, [2][]string{{}, {}}, []string{"capture_absent_after"}},
		{"legacy layout", legacy08, legacy08, [2][]string{{"legacy_layout"}, {"legacy_layout"}}, []string{"capture_absent_after", "capture_absent_before"}},
		{"legacy evaluator", evaluatorFourBundle(t, t.TempDir()), fixtureBundlePath, [2][]string{{"legacy_evaluator_4"}, {}}, []string{"capture_absent_after", "capture_absent_before"}},
		{"findings only", findingsOnly, fixtureBundlePath, [2][]string{{"findings_only"}, {}}, []string{"capture_absent_after", "capture_absent_before", "weak_provenance"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, rows, _ := compareStream(t, tc.before, tc.after)
			if !slices.Equal(s.Binding.BeforeDowngrades, tc.downgrades[0]) || !slices.Equal(s.Binding.AfterDowngrades, tc.downgrades[1]) ||
				!slices.Equal(s.Binding.Reasons, tc.binding) {
				t.Errorf("binding = %+v", s.Binding)
			}
			legacy := len(tc.downgrades[0])+len(tc.downgrades[1]) != 0
			if legacy != slices.Contains(s.StatusReasons, "legacy_evidence") || (len(tc.binding) != 0) != (s.Status == "partial") && !legacy {
				t.Errorf("status = %s %v", s.Status, s.StatusReasons)
			}
			// No legacy or unbound comparison of these unchanged pairs credits a clear.
			if tc.name != "current" {
				for _, r := range rows {
					if r.Kind == compare.KindAdvisory && r.Outcome == compare.OutcomeCleared {
						t.Errorf("%s cleared %s", tc.name, r.Subject)
					}
				}
			}
		})
	}

	// An unrelated legacy baseline: the vulnerable packages are merely absent after, and without a
	// bound lineage that absence earns no clear.
	unrelated := compareSummary(t, legacy08, current)
	if unrelated.Counts.Copy.Whole.Cleared != 0 || unrelated.Counts.Copy.Whole.Inconclusive != 3 {
		t.Errorf("unrelated baseline = %+v", unrelated.Counts.Copy.Whole)
	}

	tamper := func(t *testing.T, src string, edit func(dir string)) string {
		t.Helper()
		dir := filepath.Join(t.TempDir(), "bundle")
		copyTree(t, src, dir)
		edit(dir)
		return dir
	}
	appendTo := func(name string) func(string) {
		return func(dir string) {
			path := filepath.Join(dir, filepath.FromSlash(name))
			put(t, path, append(get(t, path), ' '))
		}
	}
	rewrite := func(name, old, repl string) func(string) {
		return func(dir string) {
			path := filepath.Join(dir, filepath.FromSlash(name))
			body := get(t, path)
			if !bytes.Contains(body, []byte(old)) {
				t.Fatalf("%s lacks %q", name, old)
			}
			put(t, path, bytes.Replace(body, []byte(old), []byte(repl), 1))
		}
	}
	findingsOnlyWith := func(edit func(*model.Findings)) func(string) {
		return func(dir string) {
			path := filepath.Join(dir, "findings.json")
			f, err := report.ReadFindings(get(t, path))
			if err != nil {
				t.Fatal(err)
			}
			edit(&f)
			writeJSON(t, path, f)
		}
	}
	oversize := filepath.Join(t.TempDir(), "objective.json")
	put(t, oversize, bytes.Repeat([]byte(" "), objectiveLimit+1))
	for _, tc := range []struct {
		name, code string
		before     string
		extra      []string
	}{
		{"swapped companion", `"file":"remediation.json"`, tamper(t, current, func(dir string) {
			put(t, filepath.Join(dir, companionName), get(t, filepath.Join(fix, companionName)))
		}), nil},
		{"digest mismatch", "digest_mismatch", tamper(t, current, appendTo("raw/projects/1/package-lock.json")), nil},
		{"tampered capture", "comparison-context", tamper(t, current, rewrite("raw/comparison-context.json", "lineage-compare-npm", "lineage-compare-xyz")), nil},
		{"unknown major", "unsupported run manifest", tamper(t, current, rewrite("raw/run.json", manifestSchema, "zazzles.audit.run/v2")), nil},
		{"truncated findings", `"file":"findings.json"`, tamper(t, current, func(dir string) {
			path := filepath.Join(dir, "findings.json")
			body := get(t, path)
			put(t, path, body[:len(body)/2])
		}), nil},
		{"symlink", `"file":"findings.json"`, tamper(t, current, func(dir string) {
			path := filepath.Join(dir, "findings.json")
			moved := filepath.Join(filepath.Dir(dir), "outside.json")
			put(t, moved, get(t, path))
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(moved, path); err != nil {
				t.Fatal(err)
			}
		}), nil},
		{"duplicate identity", "invalid", tamper(t, findingsOnly, findingsOnlyWith(func(f *model.Findings) {
			f.Projects = append(f.Projects, f.Projects[0])
		})), nil},
		// The findings reader itself refuses a project directory outside the target.
		{"unsafe path", "invalid", tamper(t, findingsOnly, findingsOnlyWith(func(f *model.Findings) {
			f.Projects[0].Dir = "../outside"
		})), nil},
		{"oversize objective", "objective_limit", current, []string{"--objective", oversize}},
		// Without enrichment run.json records no findings digest; replay from the raw evidence
		// still exposes a findings.json edited to claim an upgraded version.
		{"edited findings without digest", "does not match the findings derived", tamper(t, current, findingsOnlyWith(func(f *model.Findings) {
			f.Projects[0].Libraries[0].Version = "1.1.0"
		})), nil},
		{"invented member without digest", "does not match the findings derived", tamper(t, current, findingsOnlyWith(func(f *model.Findings) {
			f.Projects[0].Workspaces = append(f.Projects[0].Workspaces, "apps/invented")
		})), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, order := range [][2]string{{tc.before, current}, {current, tc.before}} {
				if tc.extra != nil && order[0] != tc.before {
					continue
				}
				got := invoke(testEnv(), compareArgs(order[0], order[1], tc.extra...)...)
				if got.code != 3 || got.stdout != "" || got.stderr == "" || len(got.stderr) > 4096 || !strings.Contains(got.stderr, tc.code) {
					t.Errorf("exit %d stdout %q stderr %q", got.code, got.stdout, got.stderr)
				}
			}
		})
	}
}

// TestCompareReviewerGoldens freezes the full comparison stream of three reviewer cases: an exact
// Node copy clear, a Composer record clear and an inconclusive same-version feed omission. The
// goldens are regenerated with -update and hold no host path.
func TestCompareReviewerGoldens(t *testing.T) {
	fakeTools(t, "npm", "pnpm")
	base := auditFixture(t, "npm/base", "npm")
	check := func(name, before, after string) {
		t.Helper()
		got := expect(t, 0, testEnv(), compareArgs(before, after, "--format", "jsonl")...).stdout
		for _, leak := range []string{os.TempDir(), "/Users/", "/home/", "/var/folders/"} {
			if strings.Contains(got, leak) {
				t.Fatalf("%s holds a host path", name)
			}
		}
		golden := filepath.Join("../testdata/compare/golden", name+".jsonl")
		if *update {
			put(t, golden, []byte(got))
		}
		if got != string(get(t, golden)) {
			t.Fatalf("%s differs from %s", name, golden)
		}
	}
	check("node-exact-clear", base, auditFixture(t, "npm/fix-one", "npm"))
	check("node-feed-omission", base, auditFixture(t, "npm/feed-drop", "npm"))
	check("composer-record-clear", composerBundle(t, "before", 1, 1), composerBundle(t, "after", 1, 0))
}

// composerBundle audits one side of the Composer record fixture against a frozen feed fixture:
// a record clear needs a common frozen source.
func composerBundle(t *testing.T, side string, allExit, prodExit int) string {
	t.Helper()
	dir := t.TempDir()
	target := cloneFixture(t, dir, "compare/composer/record/"+side)
	all, prod := filepath.Join(target, "all.json"), filepath.Join(target, "prod.json")
	installFakeComposer(t, target, "", target, composerFakePass{stdout: string(get(t, all)), exit: allExit},
		composerFakePass{stdout: string(get(t, prod)), exit: prodExit})
	context := frozenContext(t, t.TempDir(), "composer", "frozen", nil, all, prod)
	return auditTarget(t, target, filepath.Join(dir, "bundle"), context, "--ecosystems", "php")
}

// TestCompareBuiltCommand drives one positive and each exit through the built binary, not the
// in-process entry point: 0 for a computed result, 2 for usage, 3 for tampered input.
func TestCompareBuiltCommand(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "audit")
	// Build before the fake tools replace PATH.
	if out, err := exec.Command("go", "build", "-o", bin, "../cmd/audit").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	fakeTools(t, "npm", "pnpm")
	base, fix := auditFixture(t, "npm/base", "npm"), auditFixture(t, "npm/fix-one", "npm")
	tampered := filepath.Join(t.TempDir(), "bundle")
	copyTree(t, fix, tampered)
	path := filepath.Join(tampered, "raw", "projects", "1", "package-lock.json")
	put(t, path, append(get(t, path), ' '))
	for _, tc := range []struct {
		name string
		args []string
		exit int
	}{
		{"computed", compareArgs(base, fix), 0},
		{"usage", compareArgs(base, fix, "--format", "xml"), 2},
		{"tampered", compareArgs(base, tampered), 3},
	} {
		cmd := exec.Command(bin, tc.args...)
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		code := 0
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			code = exit.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		if code != tc.exit || (code == 0) != (stdout.Len() > 0) || (code != 0) != (stderr.Len() > 0) {
			t.Errorf("%s: exit %d stdout %d bytes stderr %q", tc.name, code, stdout.Len(), stderr.String())
		}
	}
}
