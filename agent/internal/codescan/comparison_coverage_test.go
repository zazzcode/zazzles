package codescan

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestComparisonCoverageZeroUnion(t *testing.T) {
	for _, tc := range []struct {
		name     string
		change   func(*boundCapture)
		wantHold string
	}{
		{name: "affirmative checked zero"},
		{name: "generic row alone", change: func(c *boundCapture) {
			c.manifest.Coverage.Rows = c.manifest.Coverage.Rows[:1]
		}, wantHold: "coverage_missing"},
		{name: "failed check at zero uses", change: func(c *boundCapture) {
			c.manifest.Coverage.Rows[1].State = "failed"
			c.manifest.Coverage.Rows[1].Complete = false
		}, wantHold: "coverage_incomplete"},
		{name: "missing context at zero uses", change: func(c *boundCapture) {
			c.manifest.Coverage.Rows = nil
		}, wantHold: "coverage_missing"},
		{name: "duplicate logical context", change: func(c *boundCapture) {
			extra := c.manifest.Coverage.Rows[1]
			extra.ID = "additional-row"
			c.manifest.Coverage.Rows = append(c.manifest.Coverage.Rows, extra)
		}, wantHold: "coverage_ambiguous"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before, after := comparisonZeroCoverageCapture(), comparisonZeroCoverageCapture()
			if tc.change != nil {
				tc.change(&after)
			}
			c := compareCoverageTest(t, before, after)
			if !c.full || c.measured != (tc.wantHold == "") {
				t.Fatalf("full=%t measured=%t, holds=%v", c.full, c.measured, c.holds)
			}
			if tc.wantHold != "" && !hasComparisonCoverageHold(c.holds, tc.wantHold) {
				t.Fatalf("missing %q in %v", tc.wantHold, c.holds)
			}
			if !slices.ContainsFunc(c.changes, func(change CoverageChange) bool {
				return change.Subject == "generic-row"
			}) {
				t.Fatalf("generic discovery disappeared from %v", c.changes)
			}
		})
	}

	t.Run("both inventories empty and unmeasured", func(t *testing.T) {
		before, after := comparisonZeroCoverageCapture(), comparisonZeroCoverageCapture()
		before.manifest.Coverage.Rows, after.manifest.Coverage.Rows = nil, nil
		c := compareCoverageTest(t, before, after)
		if c.measured || !hasComparisonCoverageHold(c.holds, "coverage_unmeasured") {
			t.Fatalf("empty coverage supplied a measurement: %+v", c.holds)
		}
	})
}

func TestComparisonCoveragePortable(t *testing.T) {
	before, after := loadPortableComparisonCoverage(t, "before"), loadPortableComparisonCoverage(t, "after")
	c := compareCoverageTest(t, before, after)
	if c.full || c.measured || c.evaluatorChanged {
		t.Fatalf("targeted repair confused with evaluator drift or full coverage: %v", c.holds)
	}
	for _, original := range before.items {
		route := before.index.entries[original.EntryID].HTTP.Path
		switch route {
		case "/one":
			candidate := after.items[0]
			if holds := c.delta(original, &candidate); len(holds) != 0 {
				t.Fatalf("complete and independently assessed /one is held: %v", holds)
			}
		case "/two":
			if holds := c.delta(original, nil); !hasComparisonCoverageHold(holds, "caller_excluded") {
				t.Fatalf("excluded /two lacks its coverage hold: %v", holds)
			}
		default:
			t.Fatalf("unexpected fixture route %q", route)
		}
	}
}

func TestComparisonCoverageLocal(t *testing.T) {
	skipOne := func(c *boundCapture) {
		j := oneJudgment(t, c)
		j.Outcome = "skipped"
		j.Reason = nonempty("use_limit")
	}
	for _, tc := range []struct {
		name         string
		changeBefore func(*boundCapture)
		change       func(*boundCapture)
		want, absent string
	}{
		{name: "missing source path", change: func(c *boundCapture) {
			c.manifest.Target.Inputs = nil
		}, want: "input_path_missing"},
		{name: "judgment lost to a cap", change: func(c *boundCapture) {
			c.manifest.Judgment.Uses[0].Outcome = "skipped"
			c.manifest.Judgment.Uses[0].Reason = nonempty("use_limit")
		}, want: "judgment_lost"},
		{name: "judgment incomplete on both sides", changeBefore: skipOne, change: skipOne,
			want: "judgment_incomplete_both", absent: "judgment_lost"},
		{name: "original partial, candidate complete", changeBefore: func(c *boundCapture) {
			j := oneJudgment(t, c)
			j.PrimaryGroups = append(j.PrimaryGroups, judgmentPathGroup{Group: len(j.PrimaryGroups), Status: "failed"})
		}, want: "judgment_unrecorded", absent: "judgment_incomplete_both"},
		{name: "actual question version changed", change: func(c *boundCapture) {
			c.manifest.Judgment.Uses[0].QuestionVersion = nonempty("different-question")
		}, want: "judgment_policy_changed"},
		{name: "unclassified claim gap", change: func(c *boundCapture) {
			c.manifest.Claims[0].Unclassified = []claimRef{{Ledger: "use_gaps", Index: 0}}
		}, want: "claim_evidence_incomplete"},
		{name: "resolved claim gap", change: func(c *boundCapture) {
			c.manifest.Claims[0].Resolved = []claimRef{{Ledger: "use_gaps", Index: 0}}
		}},
		{name: "changed component", change: func(c *boundCapture) {
			c.manifest.Claims[0].Descriptor.ComponentSHA256 = nonempty("different-component")
		}, want: "component_changed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before, after := loadPortableComparisonCoverage(t, "before"), loadPortableComparisonCoverage(t, "after")
			if tc.changeBefore != nil {
				tc.changeBefore(&before)
			}
			if tc.change != nil {
				tc.change(&after)
			}
			candidate := after.items[0]
			one := slices.IndexFunc(before.items, func(i Item) bool { return before.index.entries[i.EntryID].HTTP.Path == "/one" })
			if one < 0 {
				t.Fatal("missing /one in fixture")
			}
			holds := compareCoverageTest(t, before, after).delta(before.items[one], &candidate)
			if tc.want == "" && len(holds) != 0 || tc.want != "" && !hasComparisonCoverageHold(holds, tc.want) {
				t.Fatalf("want %q in %v", tc.want, holds)
			}
			if tc.absent != "" && hasComparisonCoverageHold(holds, tc.absent) {
				t.Fatalf("unexpected %q in %v", tc.absent, holds)
			}
		})
	}
}

// oneJudgment returns the judgment row of the /one item's use in a capture.
func oneJudgment(t *testing.T, c *boundCapture) *judgmentUse {
	t.Helper()
	one := slices.IndexFunc(c.items, func(i Item) bool { return c.index.entries[i.EntryID].HTTP.Path == "/one" })
	if one < 0 {
		t.Fatal("missing /one in fixture")
	}
	for i := range c.manifest.Judgment.Uses {
		if c.manifest.Judgment.Uses[i].UseID == c.items[one].UseID {
			return &c.manifest.Judgment.Uses[i]
		}
	}
	t.Fatalf("missing judgment row for %s", c.items[one].UseID)
	return nil
}

func loadPortableComparisonCoverage(t *testing.T, side string) boundCapture {
	t.Helper()
	dir := filepath.Join("..", "..", "..", "scan", "testdata", "remediation", "shared-helper", "reference", side)
	raw, err := loadCapture(dir, new(budget))
	if err != nil {
		t.Fatal(err)
	}
	return boundCapture{capture: raw, pin: raw.pins()}
}

func TestComparisonCoverageWorkloadAndDrift(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*manifest)
		want   string
	}{
		{name: "actual workload", change: func(m *manifest) {
			m.Judgment.FollowUpBase = new(95)
			m.Judgment.Counts = map[string]int{"transport_attempts": 98}
			m.Judgment.QuestionVersions = []string{"newly-observed-question"}
		}},
		{name: "check digest", change: func(m *manifest) {
			m.Scope.Applied.ChecksSHA256 = nonempty("different-checks")
		}, want: "checks_changed"},
		{name: "build", change: func(m *manifest) {
			m.Producer.BuildRevision = nonempty("different-build")
		}, want: "scanner_changed"},
		{name: "requested discovery", change: func(m *manifest) {
			m.Scope.Requested.DiscoverRoutes, m.Scope.Requested.DiscoveryLimit = true, new(1)
		}, want: "discovery_policy_changed"},
		{name: "applied discovery", change: func(m *manifest) {
			m.Scope.Applied.DiscoverRoutes, m.Scope.Applied.DiscoveryLimit = true, new(1)
		}, want: "discovery_policy_changed"},
		{name: "model", change: func(m *manifest) {
			m.Judgment.Model = nonempty("different-model")
		}, want: "judgment_policy_changed"},
		{name: "effective caps", change: func(m *manifest) {
			m.Judgment.Caps["use_limit"] = 1
		}, want: "judgment_caps_changed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before, after := comparisonZeroCoverageCapture(), comparisonZeroCoverageCapture()
			tc.change(after.manifest)
			c := compareCoverageTest(t, before, after)
			if !c.sameTree || c.evaluatorChanged != (tc.want != "") {
				t.Fatalf("same-tree evaluator drift=%t, holds=%v", c.evaluatorChanged, c.holds)
			}
			if tc.want != "" && !hasComparisonCoverageHold(c.holds, tc.want) {
				t.Fatalf("missing %q in %v", tc.want, c.holds)
			}
		})
	}
}

func comparisonZeroCoverageCapture() boundCapture {
	id, invocationID, check := nonempty("entry-id"), nonempty("invocation-id"), nonempty("declared-check")
	e := entry{ID: *id, Kind: "grpc", InstanceID: "instance", GRPC: &savedGRPC{Package: "foo", Service: "Bar", Method: "Read"}}
	inv := invocation{ID: *invocationID, EntryID: e.ID, DispatchID: "dispatch"}
	d := dispatch{ID: inv.DispatchID, EntryID: e.ID, CallableID: "callable", RegistrationID: "registration", Mechanism: "dispatch", Resolution: "resolved", Stage: new(0)}
	site := evidence{Text: "register()", Span: span{File: "service.py", StartLine: 1, EndByte: 5}, SHA256: strings.Repeat("a", 64)}
	s := AppliedScope{ScopePolicy: ScopePolicy{ChecksSHA256: nonempty("checks"), CheckIDs: []string{*check}}, SelectedEntries: []string{e.ID}, EligibleEntries: []string{e.ID}}
	return boundCapture{pin: Pins{Tree: nonempty("same-tree")}, capture: capture{
		index: reportIndex{
			entries:       map[string]entry{e.ID: e},
			invocations:   map[string]invocation{inv.ID: inv},
			dispatch:      map[string]dispatch{d.ID: d},
			registrations: map[string]registration{"registration": {Origin: site}},
			callables:     map[string]callable{"callable": {Name: "Bar.Read", Language: "python", Definition: site}},
		},
		manifest: &manifest{
			Producer: producer{Binary: nonempty("scanner")},
			Target:   &target{Inputs: []inputObservation{{Path: "service.py", State: "read", Roles: []string{"source"}}}},
			Scope:    &scanScope{Requested: s.ScopePolicy, Applied: s},
			Coverage: &scanCoverage{Rows: []coverageRow{
				{ID: "generic-row", coverageEvent: coverageEvent{Surface: "grpc", EntryID: id, InvocationID: invocationID, State: "unknown"}, Reasons: []string{"coverage_completion_unrecorded"}},
				{ID: "check-row", coverageEvent: coverageEvent{Surface: "grpc", EntryID: id, InvocationID: invocationID, CheckID: check, State: "checked_zero"}, Complete: true},
			}},
			Judgment: &scanJudgment{FollowUpBase: new(0), Caps: map[string]int{"use_limit": 20}},
		},
	}}
}

func compareCoverageTest(t *testing.T, before, after boundCapture) coverageComparison {
	t.Helper()
	got, err := compareCoverage(before, after, new(budget))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func hasComparisonCoverageHold(holds []Hold, reason string) bool {
	return slices.ContainsFunc(holds, func(hold Hold) bool { return hold.Reason == reason })
}

func TestComparisonCheckedZeroInstanceNamespaces(t *testing.T) {
	capture := func(source bool, sha string) boundCapture {
		c := comparisonZeroCoverageCapture()
		for id, e := range c.index.entries {
			e.Location = evidence{Kind: "entry_registration", Text: "register()",
				Span: span{File: "service.py", StartLine: 1, EndByte: 7}, SHA256: sha}
			e.InstanceID = "service.py:primary"
			if source {
				e.InstanceID = "service.py:" + sha + ":primary"
			}
			c.index.entries[id] = e
		}
		return c
	}
	for _, tc := range []struct {
		name          string
		before, after bool
		want          bool
	}{
		{"source to opaque", true, false, false},
		{"opaque to source", false, true, false},
		{"unchanged opaque", false, false, true},
		{"witnessed source movement", true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := capture(tc.before, strings.Repeat("a", 64))
			after := capture(tc.after, strings.Repeat("b", 64))
			result := compareCoverageTest(t, before, after)
			if result.measured != tc.want || !tc.want && !hasComparisonCoverageHold(result.holds, "coverage_missing") {
				t.Fatalf("measured=%t, want %t, holds=%v", result.measured, tc.want, result.holds)
			}
		})
	}
}

// TestComparisonFollowUpShare: an older baseline recorded follow_up_percent 25;
// current runs record 100. The difference explains itself as workload and
// holds nothing unless the older share cut a follow-up on either side.
func TestComparisonFollowUpShare(t *testing.T) {
	for _, tc := range []struct {
		name string
		cut  bool
	}{{"no follow-up cut", false}, {"a follow-up cut by the share", true}} {
		t.Run(tc.name, func(t *testing.T) {
			before, after := comparisonZeroCoverageCapture(), comparisonZeroCoverageCapture()
			before.manifest.Judgment.Caps["follow_up_percent"] = 25
			after.manifest.Judgment.Caps["follow_up_percent"] = 100
			if tc.cut {
				var u scanUse
				if err := json.Unmarshal([]byte(`{"assessment":{"follow_up":{"kind":"helper_body","symbol":"h","status":"follow_up_cap_reached"}}}`), &u); err != nil {
					t.Fatal(err)
				}
				before.index.uses = map[string]scanUse{"use": u}
			}
			c := compareCoverageTest(t, before, after)
			if c.evaluatorChanged != tc.cut || hasComparisonCoverageHold(c.holds, "judgment_caps_changed") != tc.cut {
				t.Fatalf("evaluator changed %t, holds %v", c.evaluatorChanged, c.holds)
			}
			workload := slices.ContainsFunc(c.changes, func(ch CoverageChange) bool {
				return ch.Subject == "judgment_workload:follow_up_percent" && ch.Before == "25" && ch.After == "100" && ch.Reason == "judgment_workload_changed"
			})
			if workload == tc.cut {
				t.Fatalf("workload change recorded %t, changes %v", workload, c.changes)
			}
		})
	}
}
