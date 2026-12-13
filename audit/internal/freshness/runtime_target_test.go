package freshness

import (
	"bytes"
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

// admitFrom builds an admission callback from per-line results.
func admitFrom(lines map[string]Admission) func(string) Admission {
	return func(line string) Admission { return lines[line] }
}

// TestRuntimeTargetPolicy checks newest-compatible targeting, the fallback with twelve months
// of support, and the diagnostics when no candidate qualifies.
func TestRuntimeTargetPolicy(t *testing.T) {
	s := Embedded()
	type want struct {
		line, end, reason, fallback, fallbackEnd string
		stepped, limits                          []string
	}
	for _, tc := range []struct {
		name, runtime, current, at string
		admit                      map[string]Admission
		want                       want
	}{
		{"node newest LTS", "node", "18.19.0", "2026-12-12T00:00:00Z", nil,
			want{"26", "2029-04-30", "newest_maintained", "24", "2028-04-30", nil, nil}},
		{"node unbound", "node", "", "2026-12-12T00:00:00Z", nil,
			want{"26", "2029-04-30", "newest_maintained", "24", "2028-04-30", nil, nil}},
		{"python newest stable", "python", "3.9.18", "2026-12-12T00:00:00Z", nil,
			want{"3.15", "2031-10", "newest_maintained", "3.12", "2028-10", nil, nil}},
		{"php newest supported", "php", "8.1.27", "2026-12-12T00:00:00Z", nil,
			want{"8.6", "2030-12-31", "newest_maintained", "8.3", "2027-12-31", nil, nil}},
		{"never below current", "node", "26.1.0", "2026-12-12T00:00:00Z", nil,
			want{"26", "2029-04-30", "newest_maintained", "26", "2029-04-30", nil, nil}},
		{"excluded newest steps down", "node", "18", "2026-12-12T00:00:00Z", map[string]Admission{"26": {Excluded: true}},
			want{"24", "2028-04-30", "stepped_down:excludes_line", "24", "2028-04-30", []string{"26"}, nil}},
		{"php cap steps down", "php", "8.1.27", "2026-12-12T00:00:00Z", map[string]Admission{"8.6": {Excluded: true}},
			want{"8.5", "2029-12-31", "stepped_down:excludes_line", "8.3", "2027-12-31", []string{"8.6"}, nil}},
		{"every line excluded", "node", "18", "2026-12-12T00:00:00Z",
			map[string]Admission{"22": {Excluded: true}, "24": {Excluded: true}, "26": {Excluded: true}},
			want{"26", "2029-04-30", "newest_maintained", "", "", nil, []string{"every_maintained_line_excluded", "no_compatible_fallback"}}},
		{"excluded fallback steps up", "node", "18", "2026-12-12T00:00:00Z",
			map[string]Admission{"24": {Excluded: true}},
			want{"26", "2029-04-30", "newest_maintained", "26", "2029-04-30", nil, nil}},
		{"only compatible line is ending", "node", "18", "2026-12-12T00:00:00Z",
			map[string]Admission{"24": {Excluded: true}, "26": {Excluded: true, NeedsNewer: true}},
			want{"22", "2027-04-30", "stepped_down:excludes_line", "", "", []string{"26", "24"}, []string{"no_compatible_fallback"}}},
		{"no compatible line for mixed requirements", "node", "18", "2026-12-12T00:00:00Z",
			map[string]Admission{"22": {NeedsNewer: true}, "24": {NeedsNewer: true}, "26": {Excluded: true}},
			want{"26", "2029-04-30", "newest_maintained", "", "", nil, []string{"no_compatible_maintained_line", "no_compatible_fallback"}}},
		{"minimum met by the target", "node", "18", "2026-12-12T00:00:00Z",
			map[string]Admission{"22": {NeedsNewer: true}, "24": {NeedsNewer: true}},
			want{"26", "2029-04-30", "newest_maintained", "26", "2029-04-30", nil, nil}},
		{"minimum above every line", "node", "18", "2026-12-12T00:00:00Z",
			map[string]Admission{"22": {NeedsNewer: true}, "24": {NeedsNewer: true}, "26": {NeedsNewer: true}},
			want{"26", "2029-04-30", "newest_maintained", "", "", nil, nil}},
		{"no maintained line", "node", "", "2040-01-01T00:00:00Z", nil,
			want{"", "", "", "", "", nil, []string{"no_maintained_line", "no_line_with_twelve_months"}}},
		// 26 is end-of-life and 27, the only maintained line, ends within twelve months.
		{"no line with twelve months", "node", "", "2029-06-01T00:00:00Z", nil,
			want{"27", "2030-04-30", "newest_maintained", "", "", nil, []string{"no_line_with_twelve_months"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var admit func(string) Admission
			if tc.admit != nil {
				admit = admitFrom(tc.admit)
			}
			got := s.Choose(tc.runtime, tc.current, at(tc.at), admit)
			have := want{got.Line, got.End, got.Reason, got.Fallback, got.FallbackEnd, got.SteppedOver, got.Limits}
			if have.line != tc.want.line || have.end != tc.want.end || have.reason != tc.want.reason ||
				have.fallback != tc.want.fallback || have.fallbackEnd != tc.want.fallbackEnd ||
				!slices.Equal(have.stepped, tc.want.stepped) || !slices.Equal(have.limits, tc.want.limits) {
				t.Errorf("got %+v, want %+v", have, tc.want)
			}
		})
	}
	// The maintained lines at or above the current one, newest first, are what Python projects.
	if got := s.Choose("python", "3.9.18", at("2026-12-12T00:00:00Z"), nil).Maintained; !slices.Equal(got, []string{"3.15", "3.14", "3.13", "3.12", "3.11"}) {
		t.Errorf("python maintained lines %v", got)
	}
	// A snapshot without Node.js LTS starts cannot name an LTS line: the target is the fallback.
	got := Legacy().Choose("node", "18", at("2026-12-12T00:00:00Z"), nil)
	if got.Line != "24" || got.Reason != "stepped_down:lts_unrecorded" || got.Fallback != "24" {
		t.Errorf("legacy node choice %+v", got)
	}
	if got := Legacy().Choose("python", "3.9", at("2026-12-12T00:00:00Z"), nil); got.Line != "3.14" || got.Reason != "newest_maintained" {
		t.Errorf("legacy python choice %+v", got)
	}
}

// TestRuntimeTargetNeverPrereleaseOrCurrent: a target is never a prerelease or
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
		if got := s.Choose(tc.runtime, "", at(tc.at), nil); got.Line != tc.line {
			t.Errorf("%s at %s: target %q, want %s", tc.runtime, tc.at, got.Line, tc.line)
		}
	}
}
