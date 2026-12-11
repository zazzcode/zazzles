package nativecandidate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

func syntheticGroup(id string) batchGroup {
	return batchGroup{ID: id, Route: "refresh", Targets: []batchTarget{{Dir: ".", Ecosystem: "npm", UnitID: id, Advisory: "ADV"}}}
}

func unitKey(id string) string { return ".|npm|" + id + "|ADV" }

type batchFixture struct {
	resolves, checks, gates, discards []string
	reject                            string
}

func (f *batchFixture) ops() batchOps {
	return batchOps{
		LedgerIdentity: batchLedgerEntry{Ecosystem: "npm", Resolver: "recipe", Scope: "scope", Policy: "policy", Input: "inputs"},
		Resolve: func(ctx context.Context, s batchState, groups []batchGroup) (batchState, error) {
			var ids []string
			for _, g := range groups {
				ids = append(ids, g.ID)
			}
			id := s.ID + strings.Join(ids, "")
			f.resolves = append(f.resolves, id)
			return batchState{Tree: id, ID: id}, nil
		},
		Assess: func(ctx context.Context, initial, previous, s batchState) (batchState, batchAssessment, error) {
			f.gates = append(f.gates, s.ID)
			if f.reject != "" && strings.Contains(s.ID, f.reject) {
				return s, batchAssessment{Retry: true, Reason: "introduced_dependency"}, nil
			}
			var a batchAssessment
			for _, id := range strings.TrimPrefix(s.ID, "0") {
				a.Cleared = append(a.Cleared, unitKey(string(id)))
			}
			return s, a, nil
		},
		Check: func(ctx context.Context, s batchState, tier string) (batchCheck, error) {
			f.checks = append(f.checks, tier+"/"+s.ID)
			return batchCheck{Executed: 1, StepExits: []int{0}}, nil
		},
		Retain:  func(ctx context.Context, s batchState, n int) (string, error) { return "receipt/" + s.ID, nil },
		Discard: func(s batchState) { f.discards = append(f.discards, s.ID) },
	}
}
func fixtureBudget(size int) batchBudget {
	return batchBudget{BatchSize: size, Attempts: 10, TotalSeconds: 60, FullSeconds: 10}
}

var fixtureStart = batchState{Tree: "base", ID: "0"}

func TestBatchSolveKeepsOnlyVerifiedProgress(t *testing.T) {
	f := batchFixture{reject: "b"}
	r, e := runBatches(context.Background(), fixtureStart, []batchGroup{syntheticGroup("b"), syntheticGroup("a")}, fixtureBudget(2), nil, f.ops())
	if e != nil || r.Selected != "receipt/0a" || !slices.Equal(f.resolves, []string{"0ab", "0a", "0ab"}) || !slices.Equal(r.Cleared, []string{unitKey("a")}) || len(r.Remaining) != 1 || r.Remaining[0].Reason != "introduced_dependency" {
		t.Fatalf("result %+v; trials %v; err %v", r, f.resolves, e)
	}
	for _, reason := range []string{"wrong_inputs", "moved_policy"} {
		t.Run(reason, func(t *testing.T) {
			f := batchFixture{}
			ops := f.ops()
			ops.Assess = func(context.Context, batchState, batchState, batchState) (batchState, batchAssessment, error) {
				return batchState{}, batchAssessment{}, errors.New(reason)
			}
			r, e := runBatches(context.Background(), fixtureStart, []batchGroup{syntheticGroup("a"), syntheticGroup("b")}, fixtureBudget(2), nil, ops)
			if e == nil || r.Selected != "" || r.Attempts != 1 || len(f.checks) != 0 || len(f.discards) != 1 {
				t.Fatalf("%+v %v", r, e)
			}
		})
	}
}

func TestBatchChecksAndRollback(t *testing.T) {
	for name, check := range map[string]batchCheck{"masked": {Executed: 1, StepExits: []int{9}}, "empty": {StepExits: []int{0}}} {
		t.Run(name, func(t *testing.T) {
			f := batchFixture{}
			ops := f.ops()
			ops.Check = func(context.Context, batchState, string) (batchCheck, error) { return check, nil }
			r, e := runBatches(context.Background(), fixtureStart, []batchGroup{syntheticGroup("a")}, fixtureBudget(1), nil, ops)
			if e != nil || r.Selected != "" || r.Remaining[0].Reason != "fast_check_failed" {
				t.Fatalf("%+v %v", r, e)
			}
		})
	}
	groups := []batchGroup{syntheticGroup("a"), syntheticGroup("b")}
	for _, interaction := range []bool{false, true} {
		f := batchFixture{}
		ops := f.ops()
		check := ops.Check
		ops.Check = func(ctx context.Context, s batchState, tier string) (batchCheck, error) {
			c, e := check(ctx, s, tier)
			if interaction && s.ID == "0ab" && tier == "full" {
				c.StepExits[0] = 9
			}
			return c, e
		}
		r, e := runBatches(context.Background(), fixtureStart, groups, fixtureBudget(1), nil, ops)
		if e != nil {
			t.Fatal(e)
		}
		if interaction {
			if r.Selected != "receipt/0a" || !slices.Equal(f.gates, []string{"0a", "0ab", "0a"}) || !slices.Equal(f.checks, []string{"fast/0a", "fast/0ab", "full/0ab", "full/0a"}) {
				t.Fatalf("recovery %+v gates %v checks %v", r, f.gates, f.checks)
			}
		} else if r.Selected != "receipt/0ab" || !slices.Equal(f.checks, []string{"fast/0a", "fast/0ab", "full/0ab"}) {
			t.Fatalf("normal %+v checks %v", r, f.checks)
		}
	}
	t.Run("canceled attempt cleanup", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		f := batchFixture{}
		ops := f.ops()
		ops.Check = func(ctx context.Context, s batchState, tier string) (batchCheck, error) {
			child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestBatchFixtureService$")
			child.Env = append(os.Environ(), "ZAZZLES_BATCH_FIXTURE_SERVICE=1")
			stdin, err := child.StdinPipe()
			if err != nil {
				return batchCheck{}, err
			}
			defer stdin.Close()
			if err := child.Start(); err != nil {
				return batchCheck{}, err
			}
			cancel()
			if err := child.Wait(); err == nil || child.ProcessState == nil || child.ProcessState.Success() {
				t.Fatal("fixture service survived cancellation")
			}
			return batchCheck{}, ctx.Err()
		}
		r, e := runBatches(ctx, fixtureStart, groups, fixtureBudget(1), nil, ops)
		if !errors.Is(e, context.Canceled) || r.Stop != "canceled" || r.Selected != "" || !slices.Equal(f.discards, []string{"0a"}) {
			t.Fatalf("%+v err %v discarded %v", r, e, f.discards)
		}
	})
}

func TestBatchLedgerReplay(t *testing.T) {
	groups := []batchGroup{syntheticGroup("a"), syntheticGroup("b")}
	first := batchFixture{reject: "a"}
	r, e := runBatches(context.Background(), fixtureStart, groups, fixtureBudget(1), nil, first.ops())
	if e != nil || r.Selected != "receipt/0b" || len(r.Ledger) != 2 {
		t.Fatalf("first %+v %v", r, e)
	}
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	var buf bytes.Buffer
	for _, row := range r.Ledger {
		if err := json.NewEncoder(&buf).Encode(row); err != nil {
			t.Fatal(err)
		}
	}
	pin := Receipt{Path: "history.jsonl", SHA256: digest(buf.Bytes())}
	if err := root.WriteFile(pin.Path, buf.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	sealed := readBatchLedger(root, &pin)
	if err := root.WriteFile(pin.Path, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	_, bad := orderBatchGroups(groups, readBatchLedger(root, &pin), first.ops().LedgerIdentity)
	if bad != "malformed" {
		t.Fatalf("changed history digest: %s", bad)
	}
	replay := batchFixture{reject: "b"}
	next, e := runBatches(context.Background(), fixtureStart, groups, fixtureBudget(1), sealed, replay.ops())
	if e != nil || !slices.Equal(replay.resolves, []string{"0b", "0a"}) || next.Selected != "receipt/0a" || next.History != "compatible" {
		t.Fatalf("replay %+v %v %v", next, replay.resolves, e)
	}
	for _, mode := range []string{"malformed", "incompatible"} {
		prior := slices.Clone(r.Ledger)
		if mode == "malformed" {
			prior[1].BatchSize = 0
		} else {
			prior[1].Scope = "other"
		}
		f := batchFixture{}
		b := fixtureBudget(1)
		b.Attempts = 1
		out, e := runBatches(context.Background(), fixtureStart, groups, b, prior, f.ops())
		if e != nil || out.History != mode || out.Stop != "attempt_budget" || out.Attempts != 1 || out.Selected != "receipt/0a" || !slices.Equal(f.resolves, []string{"0a"}) {
			t.Fatalf("%s %+v %v %v", mode, out, e, f.resolves)
		}
	}
}

func TestBatchProgressAndBudgetHolds(t *testing.T) {
	for _, tc := range []struct {
		name       string
		assessment batchAssessment
		reason     string
	}{
		{"new production reach", batchAssessment{Retry: true, Reason: "expanded_production_reach"}, "expanded_production_reach"},
		{"reversed clear", batchAssessment{Cleared: []string{unitKey("b")}}, "prior_clear_lost"},
		{"unrelated clear", batchAssessment{Cleared: []string{unitKey("a"), unitKey("other")}}, "no_progress"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := batchFixture{}
			ops := f.ops()
			assess := ops.Assess
			ops.Assess = func(ctx context.Context, initial, prior, trial batchState) (batchState, batchAssessment, error) {
				if prior.ID == "0a" {
					return trial, tc.assessment, nil
				}
				return assess(ctx, initial, prior, trial)
			}
			r, e := runBatches(context.Background(), fixtureStart, []batchGroup{syntheticGroup("a"), syntheticGroup("b")}, fixtureBudget(1), nil, ops)
			if e != nil || r.Selected != "receipt/0a" || len(r.Remaining) != 1 || r.Remaining[0].Reason != tc.reason || !slices.Equal(f.checks, []string{"fast/0a", "full/0a"}) {
				t.Fatalf("%+v err %v checks %v", r, e, f.checks)
			}
		})
	}
	t.Run("split exhaustion", func(t *testing.T) {
		f := batchFixture{reject: "b"}
		b := fixtureBudget(2)
		b.Attempts = 1
		r, e := runBatches(context.Background(), fixtureStart, []batchGroup{syntheticGroup("a"), syntheticGroup("b")}, b, nil, f.ops())
		if e != nil || r.Stop != "attempt_budget" || r.Selected != "" || r.Attempts != 1 || len(r.Remaining) != 2 || len(f.checks) != 0 {
			t.Fatalf("%+v %v", r, e)
		}
	})
	t.Run("recovery exhaustion", func(t *testing.T) {
		f := batchFixture{}
		ops := f.ops()
		check := ops.Check
		ops.Check = func(ctx context.Context, s batchState, tier string) (batchCheck, error) {
			c, e := check(ctx, s, tier)
			if tier == "full" {
				c.Exit = 1
			}
			return c, e
		}
		b := fixtureBudget(1)
		b.Attempts = 2
		r, e := runBatches(context.Background(), fixtureStart, []batchGroup{syntheticGroup("a"), syntheticGroup("b")}, b, nil, ops)
		if e != nil || r.Stop != "recovery_budget" || r.Selected != "" || len(r.Cleared) != 0 || len(r.Remaining) != 2 {
			t.Fatalf("%+v %v", r, e)
		}
	})
}

func TestBatchLedgerCostBreaksOnlyEligibleTies(t *testing.T) {
	f := batchFixture{}
	id := f.ops().LedgerIdentity
	var history []batchLedgerEntry
	var groups []batchGroup
	for _, entry := range []struct {
		name, route string
		priority    int
		cost        int64
	}{
		{"a", "refresh", 2, 200},
		{"b", "refresh", 2, 100},
		{"c", "refresh", 1, 300},
		{"d", "parent_patch_minor", 0, 1},
	} {
		g := syntheticGroup(entry.name)
		g.Route = entry.route
		g.Priority = entry.priority
		groups = append(groups, g)
		row := id
		row.Version = 1
		row.BatchSize = 1
		row.GroupIDs = []string{entry.name}
		row.Route = g.Route
		row.Outcome = "accepted"
		row.Cleared = 1
		row.ResolveNS = entry.cost
		history = append(history, row)
	}
	ordered, mode := orderBatchGroups(groups, history, id)
	var ids []string
	for _, g := range ordered {
		ids = append(ids, g.ID)
	}
	if mode != "compatible" || !slices.Equal(ids, []string{"c", "b", "a", "d"}) {
		t.Fatalf("history %s, order %v", mode, ids)
	}
}

func TestBatchFixtureService(t *testing.T) {
	if os.Getenv("ZAZZLES_BATCH_FIXTURE_SERVICE") == "1" {
		_, err := io.Copy(io.Discard, os.Stdin)
		if err != nil {
			t.Fatal(err)
		}
	}
}
