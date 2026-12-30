package freshness

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// legacyDigest is the SHA-256 of legacy-2026-12-07.json, the identity a bundle saved without a
// snapshot is evaluated on. It never changes.
const legacyDigest = "82a331442f8e3b777c05b892b6b8470a7fe0e562b93ecd83c5ad212e03ca4b48"

// smallest is the target of a project with a setting of 12 months and no locked packages.
func smallest(s *Snapshot, runtime, current string, at time.Time) (line, end, reason string) {
	choice := s.Target(runtime, current, at, TargetRule{Months: 12})
	return choice.Line, choice.End, choice.Reason
}

func TestRuntimeScheduleStatusAndRecommendation(t *testing.T) {
	s := Legacy()
	at := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct{ runtime, version, status, rec string }{
		// Support ending within 12 months is "ending"; the move target is the oldest line with a year left.
		{"node", "22.12.0", "ending", "24"},
		{"node", "18", "eol", "24"},
		{"node", "24.1.0", "supported", "24"},
		{"php", "8.1.5", "eol", "8.3"},
		{"php", "8.2", "ending", "8.3"},
		{"php", "8.4.1", "supported", "8.3"},
		{"python", "3.10.2", "eol", "3.12"},
		{"python", "3.11", "ending", "3.12"},
		// A line below the oldest listed line is eol once that line is.
		{"python", "2.7", "eol", "3.12"},
		// An unparsable version is unknown, never guessed.
		{"php", "banana", "unknown", "8.3"},
	} {
		if status := s.Status(tc.runtime, tc.version, at); status.Status != tc.status {
			t.Errorf("%s %s status = %+v, want %s", tc.runtime, tc.version, status, tc.status)
		}
		if rec, end, _ := smallest(s, tc.runtime, "", at); rec != tc.rec || end == "" {
			t.Errorf("%s recommended = %q (%q), want %s", tc.runtime, rec, end, tc.rec)
		}
	}
	// A release line that has not started yet is unknown.
	if status := s.Status("php", "8.5.0", time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)); status.Status != "unknown" ||
		!slices.Equal(status.Reasons, []string{"line_not_released"}) {
		t.Fatalf("unreleased line status = %+v", status)
	}
	if rec, _, _ := smallest(s, "ruby", "", at); rec != "" {
		t.Fatalf("unknown runtime recommended %q", rec)
	}
}

func TestRecommendedRuntimeFromFloorAndOrder(t *testing.T) {
	s := Legacy()
	at := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	// A recommendation never goes below the floor line: Node 25 is past support, so the next qualifying line wins.
	if rec, _, _ := smallest(s, "node", "25.1.0", at); rec != "26" {
		t.Errorf("node from 25 = %q", rec)
	}
	if rec, _, _ := smallest(s, "node", "18", at); rec != "24" {
		t.Errorf("node from 18 = %q", rec)
	}
	if rec, _, _ := smallest(s, "php", "banana", at); rec != "8.3" {
		t.Errorf("php unknown floor = %q", rec)
	}
	// Line listing is in line order, without the Node prefix.
	lines := s.Lines("python", at.AddDate(10, 0, 0))
	if len(lines) == 0 || lines[0] != "3.8" || lines[len(lines)-1] != "3.14" {
		t.Errorf("python lines = %v", lines)
	}
	if lines := s.Lines("node", at); slices.Contains(lines, "v24") || !slices.Contains(lines, "24") || slices.Contains(lines, "27") {
		t.Errorf("node lines = %v", lines)
	}
}

// shippedSchedule is the table format builds embedded before bundles saved their snapshot.
type shippedSchedule struct {
	Source string `json:"source"`
	Lines  map[string]struct {
		Start string `json:"start"`
		End   string `json:"end"`
	} `json:"lines"`
}

func readShipped(t *testing.T, runtime string) ([]byte, shippedSchedule) {
	t.Helper()
	data := readFile(t, filepath.Join("testdata", "legacy-source", runtime+"-schedule.json"))
	var schedule shippedSchedule
	if err := json.Unmarshal(data, &schedule); err != nil {
		t.Fatal(err)
	}
	return data, schedule
}

// convertLegacy is the fixed conversion of the shipped tables into the v1 document: day values,
// null retrieval and prerelease dates, the shipped URLs, the Node revision, and the SHA-256 of
// each shipped file.
func convertLegacy(t *testing.T) []byte {
	t.Helper()
	interpretation := map[string]string{
		"node":   "shipped node-schedule.json end is the first unsupported day, 00:00 UTC",
		"python": "shipped python-schedule.json end is the first unsupported day, 00:00 UTC; month ends were stored as the month's last day",
		"php":    "shipped php-schedule.json end is the first unsupported day, 00:00 UTC",
	}
	s := &Snapshot{Schema: snapshotSchema, ID: "legacy-2026-12-07"}
	for _, runtime := range snapshotRuntimes[:3] {
		data, schedule := readShipped(t, runtime)
		sum := sha256.Sum256(data)
		source := ScheduleSource{URL: schedule.Source, SHA256: hex.EncodeToString(sum[:])}
		if runtime == "node" {
			source.Revision = new("c3e8696312969c95643cb52f05f124c161db87b2")
		}
		rt := RuntimeSchedule{Runtime: runtime, Boundary: snapshotBoundary, Interpretation: interpretation[runtime], Sources: []ScheduleSource{source}}
		for key, window := range schedule.Lines {
			rt.Lines = append(rt.Lines, ScheduleLine{Line: strings.TrimPrefix(key, "v"), Release: window.Start, SecurityEnd: window.End})
		}
		rt.Lines = sortLines(rt.Lines)
		s.Runtimes = append(s.Runtimes, rt)
	}
	return Canonical(s)
}

// shippedRuntimeLine is RuntimeLine as builds applied it to the shipped tables before bundles
// saved their snapshot.
func shippedRuntimeLine(schedule shippedSchedule, key string, at time.Time) (string, string) {
	window, listed := schedule.Lines[key]
	start, startErr := time.Parse(time.DateOnly, window.Start)
	end, endErr := time.Parse(time.DateOnly, window.End)
	if !listed || startErr != nil || endErr != nil || at.Before(start) {
		return "", "unknown"
	}
	switch {
	case !at.Before(end):
		return window.End, "eol"
	case end.Before(at.AddDate(1, 0, 0)):
		return window.End, "ending"
	}
	return window.End, "supported"
}

func TestLegacySnapshotMatchesShippedRules(t *testing.T) {
	converted := convertLegacy(t)
	if *update {
		if err := os.WriteFile("legacy-2026-12-07.json", converted, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	committed := readFile(t, "legacy-2026-12-07.json")
	if !bytes.Equal(converted, committed) {
		t.Fatal("legacy-2026-12-07.json differs from the conversion of the shipped tables")
	}
	s := Legacy()
	if s.SHA256() != legacyDigest || s.Retrieved != nil || s.ID != "legacy-2026-12-07" {
		t.Fatalf("legacy identity %s %s", s.ID, s.SHA256())
	}
	for _, runtime := range snapshotRuntimes[:3] {
		_, schedule := readShipped(t, runtime)
		if s.SourceURL(runtime) != schedule.Source {
			t.Errorf("%s source %s", runtime, s.SourceURL(runtime))
		}
		var instants []time.Time
		for _, window := range schedule.Lines {
			for _, value := range []string{window.Start, window.End} {
				day, _ := time.Parse(time.DateOnly, value)
				for _, year := range []int{0, -1} {
					edge := day.AddDate(year, 0, 0)
					instants = append(instants, edge.Add(-time.Second), edge, edge.Add(time.Second))
				}
			}
		}
		for day := time.Date(2012, 1, 1, 0, 0, 0, 0, time.UTC); day.Year() < 2033; day = day.AddDate(0, 0, 5) {
			instants = append(instants, day.Add(13*time.Hour))
		}
		for key := range schedule.Lines {
			version := strings.TrimPrefix(key, "v") + ".1"
			for _, instant := range instants {
				end, status := shippedRuntimeLine(schedule, key, instant)
				got := s.Status(runtime, version, instant)
				if got.Status != status || status != "unknown" && got.End != end {
					t.Fatalf("%s %s at %s: legacy %+v, shipped %s %s", runtime, version, instant, got, status, end)
				}
			}
		}
	}
}
