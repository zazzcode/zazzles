package facts

import (
	"testing"
	"time"
)

var ageNow = time.Date(2026, 6, 10, 12, 0, 0, 0, time.UTC)

func aged(published string) Release {
	r := release(nil)
	r.Published = published
	return r
}

func agedGraph(policy *ReleaseAgePolicy) Graph {
	graph := directCandidateGraph(">=1.0.0")
	node := graph.Nodes["example"]
	node.ReleaseAge = policy
	graph.Nodes["example"] = node
	return graph
}

func TestReleaseAgeHoldsYoungRelease(t *testing.T) {
	policy := &ReleaseAgePolicy{Minutes: 1440, AssessedAt: ageNow}
	// 1.0.2 is the lowest clearing release but is 20 hours old; 1.0.3 is older than a day.
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{"example": available(map[string]Release{
		"1.0.2": aged("2026-06-09T16:00:00Z"), "1.0.3": aged("2026-06-01T00:00:00Z"),
	})}}
	result := recommendFixture(agedGraph(policy), flaggedProject("example", "1.0.0", "<1.0.2"), evidence)
	if result.Actions[0].Target != "1.0.3" {
		t.Fatalf("target = %q, want 1.0.3: %+v", result.Actions[0].Target, result)
	}
	node := Node{Name: "example", ReleaseAge: policy}
	if e, reason := (&candidateSearch{}).releaseAge(node, "1.0.2", aged("2026-06-09T16:00:00Z")); e != "ineligible" || reason != "release_too_new" {
		t.Fatalf("1.0.2 not held: %s %s", e, reason)
	}
}

func TestReleaseAgeResolvesToSkipsYoungRelease(t *testing.T) {
	policy := &ReleaseAgePolicy{Minutes: 1440, AssessedAt: ageNow}
	evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{"example": available(map[string]Release{
		"1.0.2": aged("2026-06-01T00:00:00Z"), "1.0.3": aged("2026-06-10T08:00:00Z"),
	})}}
	result := recommendFixture(agedGraph(policy), flaggedProject("example", "1.0.0", "<1.0.2"), evidence)
	if got := result.Actions[0].ResolvesTo; got != "1.0.2" {
		t.Fatalf("resolves_to = %q, want 1.0.2", got)
	}
}

func TestReleaseAgeExclusionsAndZero(t *testing.T) {
	young := map[string]Release{"1.0.2": aged("2026-06-10T08:00:00Z")}
	for name, policy := range map[string]*ReleaseAgePolicy{
		"excluded name":    {Minutes: 1440, AssessedAt: ageNow, Exclude: []string{"example"}},
		"excluded version": {Minutes: 1440, AssessedAt: ageNow, Exclude: []string{"example@1.0.1||1.0.2"}},
		"glob":             {Minutes: 1440, AssessedAt: ageNow, Exclude: []string{"exam*"}},
		"zero":             {Minutes: 0, AssessedAt: ageNow},
		"none":             nil,
	} {
		evidence := &candidateEvidence{packages: map[string]ReleaseSnapshot{"example": available(young)}}
		result := recommendFixture(agedGraph(policy), flaggedProject("example", "1.0.0", "<1.0.2"), evidence)
		if result.Actions[0].Target != "1.0.2" {
			t.Fatalf("%s: target = %q, want 1.0.2", name, result.Actions[0].Target)
		}
	}
	other := &ReleaseAgePolicy{Minutes: 1440, AssessedAt: ageNow, Exclude: []string{"example@1.0.9"}}
	if e, reason := (&candidateSearch{}).releaseAge(Node{Name: "example", ReleaseAge: other}, "1.0.2", aged("2026-06-10T08:00:00Z")); e != "ineligible" || reason != "release_too_new" {
		t.Fatalf("other-version exclusion must not apply: %s %s", e, reason)
	}
}

func TestReleaseAgeMissingPublishTimeIsUnknown(t *testing.T) {
	node := Node{Name: "example", ReleaseAge: &ReleaseAgePolicy{Minutes: 1440, AssessedAt: ageNow}}
	s := &candidateSearch{}
	if e, reason := s.releaseAge(node, "1.0.2", release(nil)); e != "unknown" || reason != "release_age_unknown" {
		t.Fatalf("got %s %s", e, reason)
	}
	if e, reason := s.releaseAge(node, "1.0.2", aged("2026-06-09T12:00:00Z")); e != "eligible" || reason != "" {
		t.Fatalf("exactly one day old must be eligible: %s %s", e, reason)
	}
}

func TestReleaseAgeFloor(t *testing.T) {
	s := &candidateSearch{}
	twenty := aged("2026-06-09T16:00:00Z")
	// Floor alone (no manager setting) holds a 20-hour-old release.
	floorOnly := Node{Name: "example", ReleaseAge: &ReleaseAgePolicy{Minutes: 1440, FloorMinutes: 1440, AssessedAt: ageNow}}
	if e, reason := s.releaseAge(floorOnly, "1.0.2", twenty); e != "ineligible" || reason != "release_too_new" {
		t.Fatalf("floor alone: %s %s", e, reason)
	}
	// Floor 0 with a manager minimum still holds.
	manager := Node{Name: "example", ReleaseAge: &ReleaseAgePolicy{Minutes: 1440, AssessedAt: ageNow}}
	if e, _ := s.releaseAge(manager, "1.0.2", twenty); e != "ineligible" {
		t.Fatalf("manager only: %s", e)
	}
	// An exclusion relaxes the manager's part only: the floor still holds, a larger manager minimum is relaxed to it.
	excluded := Node{Name: "example", ReleaseAge: &ReleaseAgePolicy{Minutes: 4320, FloorMinutes: 1440, Exclude: []string{"example"}, AssessedAt: ageNow}}
	if e, _ := s.releaseAge(excluded, "1.0.2", twenty); e != "ineligible" {
		t.Fatalf("exclusion bypassed the floor: %s", e)
	}
	if e, _ := s.releaseAge(excluded, "1.0.2", aged("2026-06-08T00:00:00Z")); e != "eligible" {
		t.Fatalf("excluded and past the floor must be eligible: %s", e)
	}
}
