package freshness

import (
	"bytes"
	"cmp"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// TestRuntimeScheduleNodeLTS: the snapshot records lts_start for every Node.js LTS
// line of the pinned schedule.json and for no other line; validation rejects a malformed,
// misordered or misplaced value; the legacy snapshot keeps its bytes.
func TestRuntimeScheduleNodeLTS(t *testing.T) {
	s := Embedded()
	want := map[string]string{"4": "2015-10-12", "6": "2016-10-18", "8": "2017-10-31", "10": "2018-10-30",
		"12": "2019-10-21", "14": "2020-10-27", "16": "2021-10-26", "18": "2022-10-25", "20": "2023-10-24",
		"22": "2024-10-29", "24": "2025-10-28", "26": "2026-10-28", "27": "2027-10-20"}
	for _, line := range s.Runtime("node").Lines {
		got := ""
		if line.LTSStart != nil {
			got = *line.LTSStart
		}
		if got != want[line.Line] {
			t.Errorf("node %s lts_start %q, want %q", line.Line, got, want[line.Line])
		}
	}
	for _, runtime := range []string{"python", "php"} {
		for _, line := range s.Runtime(runtime).Lines {
			if line.LTSStart != nil {
				t.Errorf("%s %s has lts_start", runtime, line.Line)
			}
		}
	}
	if bytes.Contains(Legacy().Bytes(), []byte("lts_start")) || Legacy().SHA256() != legacyDigest {
		t.Error("the legacy snapshot changed")
	}
	// Each invalid value is refused with its code.
	for _, tc := range []struct{ name, runtime, line, value, code string }{
		{"malformed", "node", "24", "2025-10", "schedule_malformed_date"},
		{"before release", "node", "24", "2025-05-05", "schedule_date_order"},
		{"at security end", "node", "24", "2028-04-30", "schedule_date_order"},
		{"python", "python", "3.12", "2024-01-01", "schedule_malformed"},
		{"php", "php", "8.3", "2024-01-01", "schedule_malformed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var doc Snapshot
			if err := json.Unmarshal(Embedded().Bytes(), &doc); err != nil {
				t.Fatal(err)
			}
			rt := doc.Runtime(tc.runtime)
			i := slices.IndexFunc(rt.Lines, func(l ScheduleLine) bool { return l.Line == tc.line })
			rt.Lines[i].LTSStart = new(tc.value)
			loaded, err := LoadSnapshot(Canonical(&doc))
			if err != nil {
				t.Fatal(err)
			}
			if err := loaded.Validate(); err == nil || !strings.HasPrefix(err.Error(), tc.code+":") {
				t.Errorf("got %v, want %s", err, tc.code)
			}
		})
	}
	// The generator refuses a transcription whose lts date is not a day.
	files := sourceFS(t)
	data := bytes.Replace(files["node-schedule-facts.json"].Data, []byte(`"lts": "2026-10-28"`), []byte(`"lts": "2026-10"`), 1)
	if bytes.Equal(data, files["node-schedule-facts.json"].Data) {
		t.Fatal("node-schedule-facts.json lacks the Node 26 lts date")
	}
	withListedDigest(t, files, "node-schedule-facts.json", data)
	if _, err := GenerateSnapshot(fstest.MapFS(files)); err == nil || !strings.Contains(err.Error(), "node 26") {
		t.Errorf("a month lts date gave %v", err)
	}
}

// TestRuntimeTargetNeverPrereleaseOrCurrent: the newest line of a choice is never a prerelease or
// scheduled line and, for Node.js, never a Current-only line, odd or even.
func TestRuntimeTargetNeverPrereleaseOrCurrent(t *testing.T) {
	s := Embedded()
	for _, tc := range []struct{ runtime, at, line string }{
		// 26 is Current from 2026-05-05 and LTS from 2026-10-28.
		{"node", "2026-10-27T23:59:59Z", "24"},
		{"node", "2026-10-28T00:00:00Z", "26"},
		// 25 is an odd Current line; 27 is in prerelease, then Current, then LTS.
		{"node", "2025-11-01T00:00:00Z", "24"},
		{"node", "2026-12-12T00:00:00Z", "26"},
		{"node", "2027-05-01T00:00:00Z", "26"},
		{"node", "2027-10-20T00:00:00Z", "27"},
		// 3.15 is in prerelease until its release on 2026-10-09; 3.16 until 2027-10-06.
		{"python", "2026-10-08T00:00:00Z", "3.14"},
		{"python", "2026-10-09T00:00:00Z", "3.15"},
		{"python", "2027-08-01T00:00:00Z", "3.15"},
		// PHP 8.6 is released on 2026-11-19.
		{"php", "2026-11-18T00:00:00Z", "8.5"},
		{"php", "2026-11-19T00:00:00Z", "8.6"},
	} {
		got := s.Target(tc.runtime, "", at(tc.at), TargetRule{Months: 6})
		if newest := cmp.Or(got.Newest, got.Line); newest != tc.line {
			t.Errorf("%s at %s: newest %q, want %s", tc.runtime, tc.at, newest, tc.line)
		}
	}
}
