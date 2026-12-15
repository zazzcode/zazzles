package codescan

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func siteUse(id string, start int) scanUse {
	return scanUse{ID: id, Kind: "query_candidate", Sink: evidence{Kind: "query_candidate", Span: span{File: "src/store.js", StartLine: 1, EndLine: 1, StartByte: start, EndByte: start + 5}}}
}

func TestScanPacketLimits(t *testing.T) {
	t.Run("evidence", func(t *testing.T) {
		for _, tc := range []struct{ entries, kept, omitted int }{{128, 128, 0}, {129, 128, 1}} {
			u := siteUse("use-a", 0)
			for n := 1; n < tc.entries; n++ {
				u.Context = append(u.Context, evidence{Kind: "context_kind", Span: span{File: "src/store.js", StartLine: n, EndLine: n, StartByte: 10 * n, EndByte: 10*n + 1}})
			}
			u.Context = append(u.Context, u.Context[0]) // An exact repeat is not listed again.
			rows, omitted := useEvidence(u)
			if len(rows) != tc.kept || omitted != tc.omitted {
				t.Errorf("%d entries: kept %d omitted %d", tc.entries, len(rows), omitted)
			}
			if rows[0].Role != "sink" || rows[1].Role != "context" || rows[1].DependencyIndex != nil {
				t.Errorf("evidence order starts %+v %+v", rows[0], rows[1])
			}
		}
	})
	t.Run("evidence order", func(t *testing.T) {
		at := func(n int) evidence {
			return evidence{Kind: fmt.Sprint("k", n), Span: span{File: "src/a.js", StartByte: n, EndByte: n}}
		}
		u := siteUse("use-a", 0)
		u.Dependencies = append(u.Dependencies, struct {
			Source     evidence   `json:"source"`
			SinkSlot   string     `json:"sink_slot"`
			StorageKey string     `json:"storage_key"`
			Transfers  []evidence `json:"transfers"`
		}{Source: at(1), Transfers: []evidence{at(2), at(3)}})
		u.Context = []evidence{at(4)}
		u.Completeness = &struct {
			ClaimKind  string                `json:"claim_kind"`
			Blockers   []gap                 `json:"blockers"`
			Coverage   []gap                 `json:"coverage"`
			Judged     []gap                 `json:"judged_limits"`
			Resolved   []gap                 `json:"resolved_gaps"`
			Required   []string              `json:"required"`
			Evidence   map[string][]evidence `json:"evidence"`
			ModelFacts []string              `json:"model_facts"`
		}{Evidence: map[string][]evidence{"zeta": {at(5)}, "alpha": {at(6), at(4)}}}
		rows, _ := useEvidence(u)
		var roles []string
		for _, r := range rows {
			roles = append(roles, r.Role+"/"+r.Kind)
		}
		want := []string{"sink/query_candidate", "dependency_source/k1", "dependency_transfer/k2", "dependency_transfer/k3", "context/k4",
			"completeness:alpha/k6", "completeness:alpha/k4", "completeness:zeta/k5"}
		if !slices.Equal(roles, want) || *rows[1].DependencyIndex != 0 || rows[1].Location.SHA256 != nil {
			t.Errorf("evidence order = %v", roles)
		}
	})
	t.Run("same operation", func(t *testing.T) {
		for _, tc := range []struct{ others, kept, omitted int }{{64, 64, 0}, {65, 64, 1}} {
			c := capture{index: reportIndex{uses: map[string]scanUse{}}}
			for n := 0; n <= tc.others; n++ {
				id := fmt.Sprintf("use-%03d", n)
				c.index.uses[id] = siteUse(id, 7)
				c.items = append(c.items, Item{WorkID: fmt.Sprintf("sc-%03d", tc.others-n), FindingID: "finding-" + id, UseID: id, Kind: "query_candidate"})
			}
			c.index.uses["elsewhere"] = siteUse("elsewhere", 8)
			c.items = append(c.items, Item{WorkID: "sc-elsewhere", FindingID: "finding-elsewhere", UseID: "elsewhere"})
			c.items[0].LinkedFindingIDs = []string{c.items[1].FindingID}
			c.items[2].GroupedInto = &c.items[0].FindingID
			c.items[3].GroupedInto = &c.items[2].FindingID
			x := newPacketIndex(c, nil, nil)
			self := c.items[0]
			rows, omitted := x.sameOperation(self, c.index.uses[self.UseID])
			if len(rows) != tc.kept || omitted != tc.omitted {
				t.Errorf("%d others: kept %d omitted %d", tc.others, len(rows), omitted)
			}
			if !slices.IsSortedFunc(rows, func(a, b packetSibling) int { return cmp.Compare(a.WorkID, b.WorkID) }) ||
				slices.ContainsFunc(rows, func(r packetSibling) bool { return r.WorkID == self.WorkID || r.WorkID == "sc-elsewhere" }) {
				t.Error("same-site callers are unordered or include self or another site")
			}
			for _, r := range rows {
				group := r.FindingID == c.items[2].FindingID
				if r.SameGroup != group || r.Linked != (r.FindingID == c.items[1].FindingID) {
					t.Errorf("%s: same_group %v linked %v", r.FindingID, r.SameGroup, r.Linked)
				}
			}
		}
	})
	t.Run("response limit", func(t *testing.T) {
		result := packetResponse{Binding: "inspection", PathBase: "scan_root", Holds: []captureHold{}, JudgmentLedger: "absent", EntriesWithoutItem: []string{}}
		full, err := encodePacket(result, maxResponse)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := encodePacket(result, len(full)-1); err == nil || err.Error() != "size_limit: packet response exceeds limit" {
			t.Errorf("over-limit packet error = %v", err)
		}
	})
}

func TestPacketSelectionLimit(t *testing.T) {
	for _, tc := range []struct {
		items int
		err   string
	}{{256, ""}, {257, "size_limit: packet selection exceeds 256 items"}} {
		c := capture{index: reportIndex{entries: map[string]entry{"entry-a": {ID: "entry-a"}}}}
		for n := range tc.items {
			c.items = append(c.items, Item{WorkID: fmt.Sprintf("sc-%04d", n), EntryID: "entry-a"})
		}
		selected, _, err := selectPacketItems(c, packetRequest{EntryIDs: []string{"entry-a"}})
		if tc.err == "" && (err != nil || len(selected) != tc.items) || tc.err != "" && (err == nil || err.Error() != tc.err) {
			t.Errorf("%d items: %d selected, error %v", tc.items, len(selected), err)
		}
	}
}

func TestPacketJudgment(t *testing.T) {
	capGate := &judgmentGate{Code: "request_cap", Basis: new("use_slots"), Available: new(int64(3)), Required: new(int64(4))}
	preflight := &judgmentGate{Code: "request_preflight", Basis: new("request_bytes"), Available: new(int64(65536)), Required: new(int64(70000))}
	for _, tc := range []struct {
		row      intakeJudgment
		assessed bool
		meaning  string
		verify   string
	}{
		{intakeJudgment{Outcome: "skipped", Reason: new("family_filter"), Gate: &judgmentGate{Code: "family_filter"}}, false,
			"The run's family selection excluded this use; no request was sent.", "Include the intended family in the effective judgment policy."},
		{intakeJudgment{Outcome: "skipped", Reason: new("evidence_gate"), Gate: &judgmentGate{Code: "evidence_gate"}}, false,
			"The scheduler settled this use at its evidence gate; no request was sent.", "Resolve the recorded missing evidence for the same use."},
		{intakeJudgment{Outcome: "skipped", Reason: new("observation_only"), Gate: &judgmentGate{Code: "observation_only"}}, false,
			"The use is an observation the scheduler does not send for assessment.", "Review the observation and determine whether equivalent judgment coverage is available."},
		{intakeJudgment{Outcome: "skipped", Reason: new("request_cap"), Gate: capGate}, false,
			"The use limit was reached before this use (available 3, required 4 use slots).", "Check the recorded budget and whether the intended current use was reached."},
		{intakeJudgment{Outcome: "skipped", Reason: new("request_preflight"), Gate: preflight}, false,
			"The request for this use failed the request_bytes preflight (available 65536, required 70000).", "Check request eligibility and configured limits."},
		{intakeJudgment{Outcome: "not_run", Reason: new("judge_disabled")}, false,
			"Judgment was disabled for this run.", "Review structural evidence or obtain a separately authorized judged run."},
		{intakeJudgment{Outcome: "not_run", Reason: new("judge_stopped")}, false,
			"The run's judgment stopped before this use.", "Check the stop state and establish coverage for the affected use."},
		{intakeJudgment{Outcome: "not_run", Reason: new("not_reached")}, false,
			"No request was sent for this use, and the run records no gate, failure or stop for it.", "Check the stop state and establish coverage for the affected use."},
		{intakeJudgment{Outcome: "failed", Reason: new("assessment_failed"), Requests: 1, TransportAttempts: 1}, false,
			"The assessment for this use is recorded as failed; no completed result was saved.", "Resolve the recorded failure before comparing judgment outcomes."},
		{intakeJudgment{Outcome: "completed", ExecutionComplete: false, Requests: 2}, true,
			"The assessment completed, but a split group or follow-up of this use or its reuse origin did not complete.", ""},
		{intakeJudgment{Outcome: "reused", ReusedFrom: new("use-b"), ExecutionComplete: false}, true,
			"The assessment completed, but a split group or follow-up of this use or its reuse origin did not complete.", ""},
		{intakeJudgment{Outcome: "completed", ExecutionComplete: true, Requests: 1}, true, "", ""},
		{intakeJudgment{Outcome: "reused", ReusedFrom: new("use-b"), ExecutionComplete: true}, true, "", ""},
	} {
		tc.row.UseID, tc.row.APIModelID = "use-a", new("model-a")
		name := tc.row.Outcome + "/" + str(tc.row.Reason) + fmt.Sprint("/", tc.row.ExecutionComplete)
		t.Run(name, func(t *testing.T) {
			v := judgmentView(&tc.row)
			if v.Assessed != tc.assessed || str(v.Meaning) != tc.meaning || str(v.ToVerify) != tc.verify {
				t.Errorf("view = %v %q %q", v.Assessed, str(v.Meaning), str(v.ToVerify))
			}
			var row, view map[string]any
			decode := func(value any, into *map[string]any) {
				raw, err := json.Marshal(value)
				if err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(raw, into); err != nil {
					t.Fatal(err)
				}
			}
			decode(tc.row, &row)
			decode(v, &view)
			added := slices.Sorted(maps.Keys(view))
			for k, value := range row {
				if !reflect.DeepEqual(view[k], value) {
					t.Errorf("view changed %s", k)
				}
				added = slices.DeleteFunc(added, func(key string) bool { return key == k })
			}
			if !slices.Equal(added, []string{"assessed", "meaning", "to_verify"}) {
				t.Errorf("view adds %v", added)
			}
		})
	}
	if judgmentView(nil) != nil {
		t.Error("a use without a judgment row has a view")
	}
	counts := countUnassessed([]intakeJudgment{
		{Outcome: "completed"}, {Outcome: "reused"}, {Outcome: "completed", ExecutionComplete: false},
		{Outcome: "skipped", Reason: new("evidence_gate")}, {Outcome: "skipped", Reason: new("request_cap")},
		{Outcome: "not_run", Reason: new("not_reached")}, {Outcome: "failed", Reason: new("assessment_failed")},
	})
	want := &unassessedCounts{Total: 4, ByOutcome: map[string]int{"skipped": 2, "not_run": 1, "failed": 1},
		ByReason: map[string]int{"evidence_gate": 1, "request_cap": 1, "not_reached": 1, "assessment_failed": 1}}
	if !reflect.DeepEqual(counts, want) {
		t.Errorf("unassessed = %+v", counts)
	}
}

// TestScanPacketOperandRolePairs: the packet keeps working on a pair written
// without operand positions and on pairs that carry them, and its operands
// are the derived claim roles.
func TestScanPacketOperandRolePairs(t *testing.T) {
	for _, phase := range []string{"before-without", "before", "after"} {
		t.Run(phase, func(t *testing.T) {
			dir, err := filepath.Abs(filepath.Join("..", "..", "..", "scan", "testdata", "remediation", "operand-roles", "reference", phase))
			if err != nil {
				t.Fatal(err)
			}
			c := operandRoleCapture(t, phase).capture
			var work []string
			for _, item := range c.items {
				if item.Kind == "nosql_query_candidate" {
					work = append(work, item.WorkID)
				}
			}
			slices.Sort(work)
			request, err := json.Marshal(map[string]any{"schema": packetSchema, "work_ids": work,
				"capture": map[string]any{"schema": Schema, "mode": "inspect", "bundle_dir": dir}})
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "request.json")
			if err := os.WriteFile(path, request, 0600); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			code, err := RunPacket(path, &out)
			if err != nil || code == 1 {
				t.Fatalf("packet exit %d: %v", code, err)
			}
			var result struct {
				Packets []struct {
					Claim struct {
						Operands []descriptorOperand `json:"operands"`
					} `json:"claim"`
				} `json:"packets"`
			}
			if err := json.Unmarshal(out.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if len(result.Packets) != len(work) {
				t.Fatalf("%d packets for %d work items", len(result.Packets), len(work))
			}
			for _, p := range result.Packets {
				roles := p.Claim.Operands[0].Roles
				if phase == "before-without" && len(roles) != 0 || phase != "before-without" && len(roles) != 1 {
					t.Errorf("packet operand roles %v", roles)
				}
			}
		})
	}
}
