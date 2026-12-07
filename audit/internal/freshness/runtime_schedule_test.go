package freshness

import (
	"slices"
	"testing"
	"time"
)

func TestRuntimeScheduleStatusAndRecommendation(t *testing.T) {
	at := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct{ runtime, version, status, rec string }{
		// Support ending within 12 months is "ending"; the move target is the oldest line with a year left.
		{"node", "22.12.0", "ending", "24.0.0"},
		{"node", "18", "eol", "24.0.0"},
		{"node", "24.1.0", "supported", "24.0.0"},
		{"php", "8.1.5", "eol", "8.3.0"},
		{"php", "8.2", "ending", "8.3.0"},
		{"php", "8.4.1", "supported", "8.3.0"},
		{"python", "3.10.2", "eol", "3.12.0"},
		{"python", "3.11", "ending", "3.12.0"},
		// An unlisted or unparsable version is unknown, never guessed.
		{"python", "2.7", "unknown", "3.12.0"},
		{"php", "banana", "unknown", "8.3.0"},
	} {
		if _, _, status := RuntimeLine(tc.runtime, tc.version, at); status != tc.status {
			t.Errorf("%s %s status = %s, want %s", tc.runtime, tc.version, status, tc.status)
		}
		if rec, eol := RecommendedRuntime(tc.runtime, at); rec != tc.rec || eol == "" {
			t.Errorf("%s recommended = %q (%q), want %s", tc.runtime, rec, eol, tc.rec)
		}
	}
	// A release line that has not started yet is unknown.
	if _, _, status := RuntimeLine("php", "8.5.0", time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)); status != "unknown" {
		t.Fatalf("unreleased line status = %s", status)
	}
	if rec, _ := RecommendedRuntime("ruby", at); rec != "" {
		t.Fatalf("unknown runtime recommended %q", rec)
	}
}

func TestRecommendedRuntimeFromFloorAndOrder(t *testing.T) {
	at := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	// A recommendation never goes below the floor line: Node 25 is past support, so the next qualifying line wins.
	if rec, _ := RecommendedRuntimeFrom("node", at, "25.1.0"); rec != "26.0.0" {
		t.Errorf("node from 25 = %q", rec)
	}
	if rec, _ := RecommendedRuntimeFrom("node", at, "18"); rec != "24.0.0" {
		t.Errorf("node from 18 = %q", rec)
	}
	if rec, _ := RecommendedRuntimeFrom("php", at, "banana"); rec != "8.3.0" {
		t.Errorf("php unknown floor = %q", rec)
	}
	// Line listing is ordered by start date then key, without the Node prefix.
	lines := RuntimeLines("python")
	if len(lines) == 0 || lines[0] != "3.8" || lines[len(lines)-1] != "3.14" {
		t.Errorf("python lines = %v", lines)
	}
	if lines := RuntimeLines("node"); slices.Contains(lines, "v24") || !slices.Contains(lines, "24") {
		t.Errorf("node lines = %v", lines)
	}
}
