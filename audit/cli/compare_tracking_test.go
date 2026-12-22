package cli

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/evidence"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// The answer keys of these tests are the "Tracking answer keys" tables of
// audit/testdata/compare/README.md, written by hand before any tracking output existed.

// trackWant is one advisory entry's expected status, strength and row-unit counts; a negative
// count is not checked.
type trackWant struct {
	key, status, strength string
	reasons               []string
	units                 [4]int
}

// libraryWant is one library entry's expected status and strength.
type libraryWant struct {
	pkg, status, strength string
}

func trackEntry(t *testing.T, v evidence.ComparisonView, key string) evidence.AdvisoryTrack {
	t.Helper()
	for _, a := range v.Tracking.Advisories {
		if a.Key == key {
			return a
		}
	}
	var keys []string
	for _, a := range v.Tracking.Advisories {
		keys = append(keys, a.Key)
	}
	t.Fatalf("no tracking entry %s in %v", key, keys)
	return evidence.AdvisoryTrack{}
}

func strengthText(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// checkTrackingInvariants checks the tracking invariants against the comparator's own JSONL rows:
// each entry's outcomes sum to its key's row count, and where each row names one unit per
// side, the units_* values equal the distinct units the key affects.
func checkTrackingInvariants(t *testing.T, v evidence.ComparisonView, rows []compare.Row) {
	t.Helper()
	type count struct {
		rows     int
		units    [2]map[string]bool
		ambiguos bool
	}
	byKey := map[string]*count{}
	for _, r := range rows {
		if r.Kind != compare.KindAdvisory || r.Advisory == nil {
			continue
		}
		k := compare.ProjectKey(r.Project.Dir, r.Project.Ecosystem) + " " + r.Advisory.Key
		c := byKey[k]
		if c == nil {
			c = &count{units: [2]map[string]bool{{}, {}}}
			byKey[k] = c
		}
		c.rows++
		for i, side := range []compare.RowSide{r.Before, r.After} {
			if len(side.Units) > 1 {
				c.ambiguos = true
			} else if len(side.Units) == 1 && slices.Contains(side.Affected, r.Advisory.Key) {
				c.units[i][side.Units[0].ID] = true
			}
		}
	}
	for _, a := range v.Tracking.Advisories {
		o := a.Outcomes
		c := byKey[a.Project+" "+a.Key]
		n := 0
		if c != nil {
			n = c.rows
		}
		if sum := o.Cleared + o.Remaining + o.New + o.Inconclusive; sum != n || a.RowsTotal != n {
			t.Errorf("%s: outcomes %+v sum %d, rows_total %d, the key has %d rows", a.Key, o, sum, a.RowsTotal, n)
		}
		if c != nil && !c.ambiguos && (a.UnitsBefore != len(c.units[0]) || a.UnitsAfter != len(c.units[1])) {
			t.Errorf("%s: units %d/%d, rows show %d/%d", a.Key, a.UnitsBefore, a.UnitsAfter, len(c.units[0]), len(c.units[1]))
		}
		if a.UnitsBasis != "row_units" || a.OutcomesBasis != "comparator_rows" {
			t.Errorf("%s: bases %s %s", a.Key, a.UnitsBasis, a.OutcomesBasis)
		}
		if len(a.RowIDs) != min(n, 50) || a.RowIDsOmitted != n-len(a.RowIDs) {
			t.Errorf("%s: %d row IDs, %d omitted, %d rows", a.Key, len(a.RowIDs), a.RowIDsOmitted, n)
		}
	}
}

func TestComparisonEvidenceTracking(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm", "pnpm")
	claims := "npm/evidence-claims/"
	frozen := func(fixture string) (string, string) {
		dir := t.TempDir()
		reports := func(side string) []string {
			base := "../testdata/compare/" + fixture + "/" + side
			return []string{base + "/all.json", base + "/prod.json"}
		}
		return auditFixture(t, fixture+"/before", frozenContext(t, dir, "npm", "before", nil, reports("before")...)),
			auditFixture(t, fixture+"/after", frozenContext(t, dir, "npm", "after", nil, reports("after")...))
	}
	live := func(before, after, context string, flags ...string) func() (string, string) {
		return func() (string, string) {
			return auditFixture(t, before, context, flags...), auditFixture(t, after, context, flags...)
		}
	}
	const skip = -1
	for _, tc := range []struct {
		name      string
		bundles   func() (string, string)
		want      []trackWant
		libraries []libraryWant
		check     func(t *testing.T, v evidence.ComparisonView)
	}{
		{"partial repair", live("npm/evidence-partial-repair/before", "npm/evidence-partial-repair/after", "npm"), []trackWant{
			{"GHSA-xxx1-xxx1-xxx1@npm/lib", "remediated", "live_feed_range", nil, [4]int{1, 0, 0, 0}},
			{"GHSA-xxx2-xxx2-xxx2@npm/lib", "open", "", nil, [4]int{1, 1, 0, 0}},
			{"GHSA-xxx3-xxx3-xxx3@npm/lib", "open", "", nil, [4]int{1, 1, 0, 0}},
		}, []libraryWant{{"lib", "partially_remediated", "live_feed_range"}}, func(t *testing.T, v evidence.ComparisonView) {
			lib := v.Tracking.Libraries[0]
			if !slices.Equal(lib.VersionsBefore, []string{"2.1.0"}) || !slices.Equal(lib.VersionsAfter, []string{"2.4.0"}) || len(lib.Advisories) != 3 {
				t.Errorf("library = %+v", lib)
			}
		}},
		{"fix-one", live("npm/base", "npm/fix-one", "npm"), []trackWant{
			{"GHSA-aaaa-aaaa-aaaa@npm/vuln", "partially_remediated", "two_sided_predicate", []string{"remaining_units"}, [4]int{2, 1, 0, 0}},
			{"GHSA-bbbb-bbbb-bbbb@npm/clean", "new", "", nil, [4]int{0, 1, 0, 0}},
		}, []libraryWant{{"clean", "new", ""}, {"vuln", "partially_remediated", "two_sided_predicate"}}, func(t *testing.T, v evidence.ComparisonView) {
			a := trackEntry(t, v, "GHSA-aaaa-aaaa-aaaa@npm/vuln")
			if a.Outcomes.Cleared != 1 || a.Outcomes.Remaining != 1 || a.BasisCounts["+common_predicate"] != 1 || a.Ecosystem != "npm" || a.Package != "vuln" {
				t.Errorf("key A = %+v", a)
			}
		}},
		{"(d) live-feed fix", live(claims+"fix/before", claims+"fix/after", "npm"), []trackWant{
			{"GHSA-pppp-pppp-pppp@npm/p", "remediated", "live_feed_range", nil, [4]int{1, 0, 0, 0}},
		}, nil, nil},
		{"(e) frozen fix", func() (string, string) { return frozen("npm/evidence-claims/fix") }, []trackWant{
			{"GHSA-pppp-pppp-pppp@npm/p", "remediated", "frozen_source", nil, [4]int{1, 0, 0, 0}},
		}, nil, nil},
		{"(g) live removal", live(claims+"removal/before", claims+"removal/after", "npm"), []trackWant{
			{"GHSA-gggg-gggg-gggg@npm/gone", "remediated", "removal", nil, [4]int{1, 0, 0, 0}},
		}, []libraryWant{{"gone", "remediated", "removal"}}, func(t *testing.T, v evidence.ComparisonView) {
			lib := v.Tracking.Libraries[0]
			if !slices.Equal(lib.VersionsBefore, []string{"1.0.0"}) || len(lib.VersionsAfter) != 0 {
				t.Errorf("library versions = %v %v", lib.VersionsBefore, lib.VersionsAfter)
			}
		}},
		{"(h) frozen removal", func() (string, string) { return frozen("npm/evidence-claims/removal") }, []trackWant{
			{"GHSA-gggg-gggg-gggg@npm/gone", "remediated", "frozen_source", nil, [4]int{1, 0, 0, 0}},
		}, nil, nil},
		{"(i) unknown unit", live(claims+"unknown/before", claims+"unknown/after", "npm", "--scope", "prod"), []trackWant{
			{"GHSA-jjjj-jjjj-jjjj@npm/k", "unverified", "live_feed_range", []string{"units_unknown"}, [4]int{1, 0, 1, 1}},
		}, []libraryWant{{"k", "unverified", "live_feed_range"}}, nil},
		{"(j) project absent after", live(claims+"absent/before", claims+"absent/after", "npm"), []trackWant{
			{"GHSA-mmmm-mmmm-mmmm@npm/s", "unverified", "", []string{"project_absent_after"}, [4]int{1, 0, 0, 0}},
		}, []libraryWant{{"s", "unverified", ""}}, func(t *testing.T, v evidence.ComparisonView) {
			a := v.Tracking.Advisories[0]
			if a.Project != "npm:svc" || a.ScopeBefore != "all" || a.ScopeAfter != "all" ||
				a.Outcomes != (compare.Transitions{}) || a.BandBefore == nil || a.BandAfter != nil || len(a.IDs) == 0 {
				t.Errorf("one-sided entry = %+v", a)
			}
		}},
		{"(k) unbound clear", live(claims+"fix/before", claims+"fix/after", ""), []trackWant{
			{"GHSA-pppp-pppp-pppp@npm/p", "remediated", "live_feed_range", []string{"binding_not_bound"}, [4]int{1, 0, 0, 0}},
		}, nil, nil},
		{"feed-drop", live("npm/base", "npm/feed-drop", "npm"), []trackWant{
			{"GHSA-aaaa-aaaa-aaaa@npm/vuln", "unverified", "", []string{"feed_omission_same_version"}, [4]int{2, 0, 0, 0}},
		}, []libraryWant{{"vuln", "unverified", ""}}, nil},
		{"evidence-moves", live("npm/evidence-moves/before", "npm/evidence-moves/after", "npm"), []trackWant{
			{"GHSA-nnnn-nnnn-nnnn@npm/newbad", "new", "", nil, [4]int{0, 1, 0, 0}},
			{"GHSA-rrrr-rrrr-rrrr@npm/rep", "remediated", "live_feed_range", nil, [4]int{1, 0, 0, 0}},
		}, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before, after := tc.bundles()
			e, _ := compareEvidence(t, before, after)
			_, rows, _ := compareStream(t, before, after)
			v := e.Comparisons[0]
			checkTrackingInvariants(t, v, rows)
			for _, w := range tc.want {
				a := trackEntry(t, v, w.key)
				if a.Status != w.status || strengthText(a.Strength) != w.strength {
					t.Errorf("%s: %s %q, want %s %q (reasons %v)", w.key, a.Status, strengthText(a.Strength), w.status, w.strength, a.Reasons)
				}
				for _, reason := range w.reasons {
					if !slices.Contains(a.Reasons, reason) {
						t.Errorf("%s: reasons %v lack %s", w.key, a.Reasons, reason)
					}
				}
				got := [4]int{a.UnitsBefore, a.UnitsAfter, a.UnitsUnknownBefore, a.UnitsUnknownAfter}
				for i := range got {
					if w.units[i] != skip && got[i] != w.units[i] {
						t.Errorf("%s: units %v, want %v", w.key, got, w.units)
						break
					}
				}
			}
			if tc.libraries != nil {
				var got []libraryWant
				for _, l := range v.Tracking.Libraries {
					got = append(got, libraryWant{l.Package, l.Status, strengthText(l.Strength)})
				}
				if !slices.Equal(got, tc.libraries) {
					t.Errorf("libraries = %v, want %v", got, tc.libraries)
				}
			}
			if tc.check != nil {
				tc.check(t, v)
			}
		})
	}
}

// aliasBundle audits one side of npm/evidence-aliases. An enriched side is served the
// fixture's synthetic OSV records offline; any other request fails the run's lookups.
func aliasBundle(t *testing.T, side string, enriched bool) string {
	t.Helper()
	dir := t.TempDir()
	target := cloneFixture(t, dir, "compare/npm/evidence-aliases/"+side)
	out := filepath.Join(dir, "bundle")
	env := testEnv()
	args := []string{"run", "--target", target, "--out", out, "--no-input", "--comparison-context", "../testdata/compare/contexts/npm.json"}
	if enriched {
		setenv(t, cachedir.EnvVar, t.TempDir())
		services := &capturedServices{entries: map[string][]byte{}}
		records, err := filepath.Glob("../testdata/compare/npm/evidence-aliases/osv/*.json")
		if err != nil || len(records) != 3 {
			t.Fatalf("osv records: %v %v", records, err)
		}
		for _, path := range records {
			services.entries["osv/"+filepath.Base(path)] = get(t, path)
		}
		useServices(&env, services)
		args = append(args, "--sources", "osv", "--no-cache")
	}
	expect(t, 0, env, args...)
	return out
}

// lookup runs a tracking lookup and decodes it strictly after validating it against the schema.
func lookup(t *testing.T, before, after string, extra ...string) evidence.TrackingLookup {
	t.Helper()
	got := expect(t, 0, testEnv(), compareArgs(before, after, append([]string{"--format", "evidence"}, extra...)...)...)
	if err := schema.Validate(schema.ComparisonEvidence, []byte(got.stdout), schema.Current); err != nil {
		t.Fatalf("lookup does not match its schema: %v\n%s", err, truncateText(got.stdout, 400))
	}
	var l evidence.TrackingLookup
	dec := json.NewDecoder(strings.NewReader(got.stdout))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&l); err != nil {
		t.Fatalf("decode lookup: %v", err)
	}
	if l.Schema != evidence.ComparisonSchema || l.Kind != "tracking" || len(l.Comparisons) != 1 || l.Comparisons[0].Role != evidence.RolePair {
		t.Fatalf("lookup header = %s %s %d", l.Schema, l.Kind, len(l.Comparisons))
	}
	return l
}

// matches lists a lookup's advisory entries as "package matched_by status".
func matches(l evidence.TrackingLookup) []string {
	var out []string
	for _, a := range l.Comparisons[0].Advisories {
		out = append(out, a.Package+" "+a.MatchedBy+" "+a.Status)
	}
	return out
}

func TestComparisonEvidenceLookup(t *testing.T) {
	fakeTools(t, "npm", "pnpm")
	before, after := aliasBundle(t, "before", true), aliasBundle(t, "after", true)

	t.Run("a GHSA ID matches by ID", func(t *testing.T) {
		l := lookup(t, before, after, "--advisory", "GHSA-c2c2-c2c2-c2c2")
		if got := matches(l); !slices.Equal(got, []string{"lib-a id remediated"}) || l.AliasCoverage != "complete" {
			t.Errorf("matches = %v, coverage %s", got, l.AliasCoverage)
		}
		c := l.Comparisons[0]
		if len(c.Units) != 1 || c.Units[0].BeforeUnit.Name != "lib-a" || c.Claim.Value == "" || c.ComparisonID == "" ||
			len(c.Libraries) != 1 || c.Libraries[0].Package != "lib-a" {
			t.Errorf("comparison = %+v", c)
		}
		if a := c.Advisories[0]; !slices.Equal(a.Aliases, []string{"CVE-2026-10001", "CVE-2026-10002"}) {
			t.Errorf("aliases = %v", a.Aliases)
		}
	})
	t.Run("its CVE alias matches by alias", func(t *testing.T) {
		l := lookup(t, before, after, "--advisory", "cve-2026-10002")
		if got := matches(l); !slices.Equal(got, []string{"lib-a alias remediated"}) {
			t.Errorf("matches = %v", got)
		}
	})
	t.Run("a CVE aliasing two keys returns both", func(t *testing.T) {
		l := lookup(t, before, after, "--advisory", "CVE-2026-10001")
		if got := matches(l); !slices.Equal(got, []string{"lib-a alias remediated", "lib-b alias open"}) {
			t.Errorf("matches = %v", got)
		}
	})
	for _, query := range []string{"lib-b", "lib-b@npm", "@scope/pkg@npm", "@scope/pkg"} {
		t.Run("library "+query, func(t *testing.T) {
			l := lookup(t, before, after, "--library", query)
			c := l.Comparisons[0]
			name := strings.TrimSuffix(query, "@npm")
			if len(c.Libraries) != 1 || c.Libraries[0].Package != name || c.Libraries[0].Status != "open" || len(c.Advisories) != 1 ||
				c.Advisories[0].MatchedBy != "library" {
				t.Errorf("%s: %+v", query, c)
			}
		})
	}
	for _, tc := range []struct {
		name string
		args []string
		code string
	}{
		{"unknown advisory", []string{"--format", "evidence", "--advisory", "GHSA-9999-9999-9999"}, "unknown_advisory"},
		{"pnpm is not npm", []string{"--format", "evidence", "--library", "lib-b@pnpm"}, "unknown_library"},
		{"advisory with summary", []string{"--advisory", "GHSA-c2c2-c2c2-c2c2"}, "usage"},
		{"advisory with jsonl", []string{"--format", "jsonl", "--advisory", "GHSA-c2c2-c2c2-c2c2"}, "usage"},
		{"advisory with row", []string{"--row", "r-x", "--advisory", "GHSA-c2c2-c2c2-c2c2"}, "usage"},
		{"advisory and library", []string{"--format", "evidence", "--advisory", "GHSA-c2c2-c2c2-c2c2", "--library", "lib-a"}, "usage"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := expect(t, 2, testEnv(), compareArgs(before, after, tc.args...)...)
			if got.stdout != "" || !strings.Contains(got.stderr, `"`+tc.code+`"`) {
				t.Errorf("stdout %q stderr %q", got.stdout, got.stderr)
			}
		})
	}

	t.Run("an entry cut from the evidence output is still found", func(t *testing.T) {
		_, full := compareEvidence(t, before, after)
		var doc evidence.ComparisonEvidence
		if err := json.Unmarshal([]byte(full), &doc); err != nil {
			t.Fatal(err)
		}
		v := doc.Comparisons[0]
		units, _ := json.Marshal(v.Units)
		tracked, _ := json.Marshal(v.Tracking)
		serial(t)
		defer func(limit int) { evidence.ComparisonLimit = limit }(evidence.ComparisonLimit)
		evidence.ComparisonLimit = len(full) - len(units) - len(tracked) + 300
		cut, _ := compareEvidence(t, before, after)
		ct := cut.Comparisons[0].Tracking
		if !slices.Contains(cut.Limits, "section_cut:tracking") || len(ct.Advisories) == len(v.Tracking.Advisories) ||
			ct.AdvisoriesCut != len(v.Tracking.Advisories)-len(ct.Advisories) {
			t.Fatalf("tracking was not cut: limits %v, %d of %d kept, %d cut", cut.Limits, len(ct.Advisories), len(v.Tracking.Advisories), ct.AdvisoriesCut)
		}
		missing := ""
		for _, a := range v.Tracking.Advisories {
			if !slices.ContainsFunc(ct.Advisories, func(c evidence.AdvisoryTrack) bool { return c.Key == a.Key }) {
				missing = a.IDs[0]
			}
		}
		if l := lookup(t, before, after, "--advisory", missing); len(l.Comparisons[0].Advisories) != 1 {
			t.Errorf("cut advisory %s not found: %v", missing, matches(l))
		}
	})

	t.Run("the html lookup shows the JSON values", func(t *testing.T) {
		l := lookup(t, before, after, "--advisory", "CVE-2026-10001")
		page := expect(t, 0, testEnv(), compareArgs(before, after, "--format", "html", "--advisory", "CVE-2026-10001")...).stdout
		section := roleSection(t, page, "pair")
		var want []string
		for _, a := range l.Comparisons[0].Advisories {
			want = append(want, a.Project+" "+a.Key+" "+a.Status+" "+strengthCell(a.Strength))
			if !strings.Contains(section, `data-matched-by="`+a.Project+" "+a.Key+`">alias<`) {
				t.Errorf("%s is not shown matched by alias", a.Key)
			}
		}
		if got := trackRows(section); !slices.Equal(slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(want))) || len(got) != 2 {
			t.Errorf("page rows = %v, JSON %v", got, want)
		}
		if !strings.Contains(page, `data-alias-coverage="complete"`) || strings.Count(section, "<tr data-unit=") != len(l.Comparisons[0].Units) {
			t.Error("the page lacks the alias coverage or the matched units")
		}
	})

	t.Run("with --parent every role is reported", func(t *testing.T) {
		got := expect(t, 0, testEnv(), compareArgs(before, after, "--parent", after, "--format", "evidence", "--advisory", "GHSA-c2c2-c2c2-c2c2")...)
		var l evidence.TrackingLookup
		if err := json.Unmarshal([]byte(got.stdout), &l); err != nil {
			t.Fatal(err)
		}
		var roles []string
		for _, c := range l.Comparisons {
			var statuses []string
			for _, a := range c.Advisories {
				statuses = append(statuses, a.Status)
			}
			roles = append(roles, c.Role+" "+strings.Join(statuses, ","))
		}
		if !slices.Equal(roles, []string{"parent_step remediated", "immediate ", "full_stack remediated"}) {
			t.Errorf("roles = %v", roles)
		}
	})

	t.Run("an unenriched side", func(t *testing.T) {
		offline := aliasBundle(t, "after", false)
		got := expect(t, 2, testEnv(), compareArgs(before, offline, "--format", "evidence", "--advisory", "CVE-2026-10009")...)
		if got.stdout != "" || !strings.Contains(got.stderr, `"aliases_not_enriched"`) {
			t.Errorf("stdout %q stderr %q", got.stdout, got.stderr)
		}
		l := lookup(t, before, offline, "--advisory", "CVE-2026-10003")
		if got := matches(l); !slices.Equal(got, []string{"@scope/pkg alias open"}) || l.AliasCoverage != "incomplete" {
			t.Errorf("matches = %v, coverage %s", got, l.AliasCoverage)
		}
	})
}
