package freshness

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

var update = flag.Bool("update", false, "rewrite the generated runtime schedule snapshot")

const (
	scheduleSources   = "testdata/schedule-sources"
	snapshotFile      = "runtime-schedules.json"
	scheduleFixtures  = "../../testdata/runtime/schedules"
	upstreamSourceEnv = "AUDIT_SCHEDULE_SOURCES"
)

func readFile(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func loadValid(t *testing.T, name string) *Snapshot {
	t.Helper()
	s, err := LoadSnapshot(readFile(t, name))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Validate(); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return s
}

func sourceFS(t *testing.T) fstest.MapFS {
	t.Helper()
	files := fstest.MapFS{}
	entries, err := os.ReadDir(scheduleSources)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		files[entry.Name()] = &fstest.MapFile{Data: readFile(t, filepath.Join(scheduleSources, entry.Name()))}
	}
	return files
}

// withListedDigest replaces a pinned file and records its new digest and size in sources.json,
// so the generator's rule checks are reached.
func withListedDigest(t *testing.T, files fstest.MapFS, name string, data []byte) {
	t.Helper()
	old := files[name].Data
	oldSum, newSum := sha256.Sum256(old), sha256.Sum256(data)
	manifest := bytes.Replace(files["sources.json"].Data, []byte(hex.EncodeToString(oldSum[:])), []byte(hex.EncodeToString(newSum[:])), 1)
	manifest = bytes.Replace(manifest, []byte(`"bytes": `+itoa(len(old))+`}`), []byte(`"bytes": `+itoa(len(data))+`}`), 1)
	files["sources.json"] = &fstest.MapFile{Data: manifest}
	files[name] = &fstest.MapFile{Data: data}
}

func itoa(n int) string {
	data, _ := json.Marshal(n)
	return string(data)
}

func TestRuntimeSnapshotGenerated(t *testing.T) {
	generated, err := GenerateSnapshot(os.DirFS(scheduleSources))
	if err != nil {
		t.Fatal(err)
	}
	if *update {
		if err := os.WriteFile(snapshotFile, generated, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := LoadSnapshot(generated)
	if err != nil {
		t.Fatal(err)
	}
	for _, runtime := range snapshotRuntimes {
		t.Run(runtime, func(t *testing.T) {
			committed, err := LoadSnapshot(readFile(t, snapshotFile))
			if err != nil {
				t.Fatal(err)
			}
			want, _ := json.Marshal(committed.Runtime(runtime))
			have, _ := json.Marshal(got.Runtime(runtime))
			if committed.Runtime(runtime) == nil || !bytes.Equal(want, have) {
				t.Fatalf("generated %s schedule differs from %s; regenerate with -update and review the diff", runtime, snapshotFile)
			}
		})
	}
	t.Run("bytes", func(t *testing.T) {
		if !bytes.Equal(generated, readFile(t, snapshotFile)) {
			t.Fatalf("%s differs from the generated snapshot; regenerate with -update", snapshotFile)
		}
	})
	t.Run("identity", func(t *testing.T) {
		for _, name := range []string{"node-schedule-facts.json", "php-facts.json", "java-facts.json", "pep-0790.rst", "python-releases.toml"} {
			files := sourceFS(t)
			changed := bytes.Clone(files[name].Data)
			changed[len(changed)/2] ^= 0x01
			files[name] = &fstest.MapFile{Data: changed}
			if _, err := GenerateSnapshot(files); err == nil || !strings.Contains(err.Error(), name) {
				t.Errorf("a changed byte in %s gave %v", name, err)
			}
		}
	})
	t.Run("rules", func(t *testing.T) {
		for _, tc := range []struct{ file, old, new, want string }{
			{"pep-0790.rst", "3.15.0 final: Friday, 2026-10-09", "3.15.0 final: Friday, 2026-10-16", "pep-0790.rst"},
			{"python-releases.toml", "2028-10-01", "2028-11-01", "python-releases.toml: upstream identity"},
			{"node-schedule-facts.json", `"lines": {`, `"lines": {"v24":{"start":"2025-01-01","end":"2027-01-01"},`, "duplicate node line v24"},
			{"php-facts.json", `"security_end": "2027-12-31"`, `"security_end": "2027-12-30"`, "php 8.3"},
			{"php-facts.json", `"date": "2024-11-21"`, `"date": "2024-11-22"`, "php 8.4 date override"},
			{"php-facts.json", `"security": "2019-01-10"`, `"security": "2023-01-10"`, "php 7.0 security override"},
			{"java-facts.json", `"17", "21", "25"]`, `"17", "21", "35"]`, "long-term line 35"},
			{"java-facts.json", `"release": "2026-09-15"`, `"release": "2027-01-15"`, "java 27"},
		} {
			files := sourceFS(t)
			data := bytes.Replace(files[tc.file].Data, []byte(tc.old), []byte(tc.new), 1)
			if bytes.Equal(data, files[tc.file].Data) {
				t.Fatalf("%s lacks %s", tc.file, tc.old)
			}
			withListedDigest(t, files, tc.file, data)
			if _, err := GenerateSnapshot(files); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("%s -> %s: %v, want %q", tc.old, tc.new, err, tc.want)
			}
		}
	})
}

// TestRuntimeScheduleUpstreamSources compares the transcriptions with the upstream files at
// their pinned commits. It runs only when AUDIT_SCHEDULE_SOURCES names a directory holding
// fetched copies of schedule.json and branches.inc; it never fetches.
func TestRuntimeScheduleUpstreamSources(t *testing.T) {
	dir := os.Getenv(upstreamSourceEnv)
	if dir == "" {
		t.Skip(upstreamSourceEnv + " is not set")
	}
	var manifest sourceManifest
	if err := json.Unmarshal(readFile(t, filepath.Join(scheduleSources, "sources.json")), &manifest); err != nil {
		t.Fatal(err)
	}
	for _, source := range manifest.Sources {
		if source.Path == nil || source.SHA256 == nil || source.Bytes == nil {
			continue
		}
		data := readFile(t, filepath.Join(dir, filepath.Base(*source.Path)))
		if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != *source.SHA256 || len(data) != *source.Bytes {
			t.Fatalf("%s differs from its pinned identity", *source.Path)
		}
	}
	var upstream map[string]map[string]any
	if err := json.Unmarshal(readFile(t, filepath.Join(dir, "schedule.json")), &upstream); err != nil {
		t.Fatal(err)
	}
	var facts struct {
		Lines map[string]map[string]string `json:"lines"`
	}
	if err := json.Unmarshal(readFile(t, filepath.Join(scheduleSources, "node-schedule-facts.json")), &facts); err != nil {
		t.Fatal(err)
	}
	if len(upstream) != len(facts.Lines) {
		t.Fatalf("schedule.json has %d lines, the transcription %d", len(upstream), len(facts.Lines))
	}
	for key, row := range upstream {
		for _, field := range []string{"alpha", "start", "lts", "maintenance", "end"} {
			value, _ := row[field].(string)
			if facts.Lines[key][field] != value {
				t.Errorf("node %s %s: upstream %q, transcribed %q", key, field, value, facts.Lines[key][field])
			}
		}
	}
	var php phpFacts
	if err := json.Unmarshal(readFile(t, filepath.Join(scheduleSources, "php-facts.json")), &php); err != nil {
		t.Fatal(err)
	}
	branches := string(readFile(t, filepath.Join(dir, "branches.inc")))
	block := regexp.MustCompile(`(?s)\$BRANCHES = \[(.*?)\n\];`).FindStringSubmatch(branches)
	if block == nil {
		t.Fatal("branches.inc has no $BRANCHES block")
	}
	entries := regexp.MustCompile(`'([0-9.]+)' => \[([^\]]*)\]`).FindAllStringSubmatch(block[1], -1)
	if len(entries) != len(php.Overrides) {
		t.Fatalf("branches.inc has %d overrides, the transcription %d", len(entries), len(php.Overrides))
	}
	for i, entry := range entries {
		o := php.Overrides[i]
		values := map[string]string{}
		for _, kv := range regexp.MustCompile(`'(\w+)' => '([0-9-]+)'`).FindAllStringSubmatch(entry[2], -1) {
			values[kv[1]] = kv[2]
		}
		value := func(p *string) string {
			if p == nil {
				return ""
			}
			return *p
		}
		if entry[1] != o.Branch || values["stable"] != value(o.Stable) || values["security"] != value(o.Security) || values["date"] != value(o.Date) {
			t.Errorf("override %s: upstream %v, transcribed %+v", entry[1], values, o)
		}
	}
}

func TestRuntimeScheduleValidate(t *testing.T) {
	for _, name := range []string{snapshotFile, "legacy-2026-12-07.json", filepath.Join(scheduleFixtures, "harness.json"),
		filepath.Join(scheduleFixtures, "valid.json"), filepath.Join(scheduleFixtures, "replacement.json")} {
		s := loadValid(t, name)
		if !bytes.Equal(Canonical(s), readFile(t, name)) {
			t.Errorf("%s is not canonical", name)
		}
	}
	for _, tc := range []struct{ file, code string }{
		{"invalid-schema.json", "schedule_unknown_schema"},
		{"invalid-boundary.json", "schedule_unknown_boundary"},
		{"invalid-source-identity.json", "schedule_missing_source_identity"},
		{"invalid-unsorted.json", "schedule_unsorted_lines"},
		{"invalid-duplicate.json", "schedule_duplicate_line"},
		{"invalid-gap-python.json", "schedule_gap"},
		{"invalid-gap-node.json", "schedule_gap"},
		{"invalid-release-order.json", "schedule_date_order"},
		{"invalid-active-order.json", "schedule_date_order"},
		{"invalid-prerelease-order.json", "schedule_date_order"},
		{"invalid-date-shape.json", "schedule_malformed_date"},
		{"invalid-retrieved.json", "schedule_retrieved_missing"},
		{"invalid-non-canonical.json", "schedule_non_canonical"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			s, err := LoadSnapshot(readFile(t, filepath.Join(scheduleFixtures, tc.file)))
			if err == nil {
				err = s.Validate()
			}
			var scheduleErr *scheduleError
			if !errors.As(err, &scheduleErr) || scheduleErr.Code != tc.code {
				t.Fatalf("got %v, want %s", err, tc.code)
			}
		})
	}
	// Rejections built from valid.json with one change each.
	for _, tc := range []struct {
		name, code string
		edit       func(s *Snapshot)
	}{
		{"malformed line", "schedule_malformed_line", func(s *Snapshot) { s.Runtimes[1].Lines[0].Line = "three" }},
		{"unknown runtime", "schedule_unknown_runtime", func(s *Snapshot) { s.Runtimes[1].Runtime = "ruby" }},
		{"runtimes out of order", "schedule_unknown_runtime", func(s *Snapshot) { s.Runtimes[0], s.Runtimes[1] = s.Runtimes[1], s.Runtimes[0] }},
		{"missing runtime", "schedule_missing_runtime", func(s *Snapshot) { s.Runtimes = s.Runtimes[:2] }},
		{"no runtimes", "schedule_missing_runtime", func(s *Snapshot) { s.Runtimes = nil }},
		{"too large", "schedule_too_large", func(s *Snapshot) { s.Runtimes[0].Interpretation = strings.Repeat("x", snapshotLimit) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			edited := loadValid(t, filepath.Join(scheduleFixtures, "valid.json"))
			tc.edit(edited)
			s, err := LoadSnapshot(Canonical(edited))
			if err == nil {
				err = s.Validate()
			}
			var scheduleErr *scheduleError
			if !errors.As(err, &scheduleErr) || scheduleErr.Code != tc.code {
				t.Fatalf("got %v, want %s", err, tc.code)
			}
		})
	}
}

func at(value string) time.Time {
	for _, layout := range []string{time.RFC3339, time.DateOnly} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed
		}
	}
	panic(value)
}

func TestRuntimeLifecycleBoundaries(t *testing.T) {
	s := loadValid(t, filepath.Join(scheduleFixtures, "valid.json"))
	for _, tc := range []struct {
		runtime, version, at, status, end string
		reasons                           []string
	}{
		{"python", "3.0.4", "2027-04-29T23:59:00Z", "ending", "2027-04-30", nil},
		{"python", "3.0", "2027-04-30T00:00:00Z", "eol", "2027-04-30", nil},
		{"python", "3.1", "2027-09-30T00:00:00Z", "ending", "2027-10", nil},
		{"python", "3.1", "2027-10-15T00:00:00Z", "ending", "2027-10", []string{"end_month_precision"}},
		{"python", "3.1", "2027-11-01T00:00:00Z", "eol", "2027-10", nil},
		{"python", "3.2", "2027-10-01T00:00:00Z", "supported", "2028-10", nil},
		{"python", "3.2", "2027-10-01T00:00:01Z", "ending", "2028-10", nil},
		{"python", "3.3", "2028-02-29T00:00:00Z", "supported", "2029-03-01", nil},
		{"python", "3.3", "2028-02-29T00:00:01Z", "ending", "2029-03-01", nil},
		{"python", "3.4", "2028-02-29T00:00:00Z", "ending", "2029-02-28", nil},
		// Phases before release.
		{"python", "3.5.0a1", "2027-01-01T00:00:00Z", "unknown", "2032-10", []string{"line_prerelease", "provisional_date"}},
		{"python", "3.5", "2026-12-31T23:59:59Z", "unknown", "2032-10", []string{"line_not_released", "provisional_date"}},
		{"python", "3.6", "2028-01-01T00:00:00Z", "unknown", "2033-10", []string{"line_not_released", "provisional_date"}},
		{"python", "3.5", "2027-10-01T00:00:00Z", "supported", "2032-10", []string{"provisional_date"}},
		// Lines the schedule does not list.
		{"node", "99999999999999999999999.0.0", "2027-01-01T00:00:00Z", "unknown", "", []string{"line_newer_than_schedule"}},
		{"python", "3.9", "2027-01-01T00:00:00Z", "unknown", "", []string{"line_newer_than_schedule"}},
		{"node", "2.1.0", "2016-01-01T00:00:00Z", "unknown", "", []string{"line_not_in_schedule"}},
		{"python", "banana", "2027-01-01T00:00:00Z", "unknown", "", []string{"unparsable_version"}},
		{"ruby", "3.3", "2027-01-01T00:00:00Z", "unknown", "", []string{"unparsable_version"}},
		{"python", "1.5.2", "2019-06-01T00:00:00Z", "unknown", "", []string{"line_older_than_schedule"}},
		{"python", "1.5.2", "2020-01-01T00:00:00Z", "eol", "", []string{"older_than_oldest_listed_eol"}},
		{"node", "0.10.48", "2016-12-30T00:00:00Z", "unknown", "", []string{"line_older_than_schedule"}},
		{"node", "0.10.48", "2016-12-31T00:00:00Z", "eol", "", []string{"older_than_oldest_listed_eol"}},
	} {
		got := s.Status(tc.runtime, tc.version, at(tc.at))
		if got.Status != tc.status || got.End != tc.end || !slices.Equal(got.Reasons, tc.reasons) {
			t.Errorf("%s %s at %s = %+v, want %s %s %v", tc.runtime, tc.version, tc.at, got, tc.status, tc.end, tc.reasons)
		}
	}
	if got := s.Status("python", "3.1", at("2027-01-01")); got.Line != "3.1" || got.Precision != "month" {
		t.Errorf("month precision not reported: %+v", got)
	}
	// AddDate normalizes 2028-02-29 plus one year to 2029-03-01.
	if got := at("2028-02-29").AddDate(1, 0, 0); !got.Equal(at("2029-03-01")) {
		t.Fatalf("AddDate gave %s", got)
	}
}

func TestRuntimeScheduleAge(t *testing.T) {
	s := loadValid(t, filepath.Join(scheduleFixtures, "valid.json"))
	for _, tc := range []struct {
		at     string
		days   int
		limits []string
	}{
		{"2027-04-01T23:59:59Z", 90, nil},
		{"2027-04-02T00:00:00Z", 91, []string{"schedule_stale:node", "schedule_stale:python", "schedule_stale:php"}},
		{"2027-01-01T00:00:00Z", 0, nil},
		{"2026-12-31T23:59:59Z", -1, []string{"schedule_future"}},
	} {
		days, ok := s.AgeDays(at(tc.at))
		if !ok || days != tc.days || !slices.Equal(s.limits(at(tc.at)), tc.limits) {
			t.Errorf("at %s: age %d %v limits %v, want %d %v", tc.at, days, ok, s.limits(at(tc.at)), tc.days, tc.limits)
		}
	}
	if got := s.RuntimeLimits("python", at("2027-06-01")); !slices.Equal(got, []string{"schedule_stale:python"}) {
		t.Errorf("python limits %v", got)
	}
	l := Legacy()
	if _, ok := l.AgeDays(at("2026-12-12")); ok || !slices.Equal(l.limits(at("2030-01-01")), []string{"schedule_assumed:legacy-2026-12-07"}) {
		t.Errorf("legacy limits %v", l.limits(at("2030-01-01")))
	}
}

func TestRecommendedRuntimePrecision(t *testing.T) {
	s := loadValid(t, filepath.Join(scheduleFixtures, "valid.json"))
	for _, tc := range []struct{ current, at, line, end, reason string }{
		// 3.1 ends in 2027-10: its earliest unsupported instant is 2027-10-01, before at plus a
		// year, although its latest is not.
		{"", "2026-10-15T00:00:00Z", "3.2", "2028-10", ReasonEnoughSupport},
		{"", "2026-09-30T00:00:00Z", "3.1", "2027-10", ReasonEnoughSupport},
		// Always above today's line.
		{"3.3.1", "2026-10-15T00:00:00Z", "3.4", "2029-02-28", ReasonEnoughSupport},
		{"2.0", "2026-10-15T00:00:00Z", "3.2", "2028-10", ReasonEnoughSupport},
		// 3.5 is in prerelease and 3.6 unreleased at this instant, so neither is recommended.
		{"3.5", "2027-06-01T00:00:00Z", "", "", ""},
		{"banana", "2027-06-01T00:00:00Z", "3.2", "2028-10", ReasonEnoughSupport},
	} {
		line, end, reason := smallest(s, "python", tc.current, at(tc.at))
		if line != tc.line || end != tc.end || reason != tc.reason {
			t.Errorf("from %q at %s = %s %s %s", tc.current, tc.at, line, end, reason)
		}
	}
	if line, _, reason := smallest(s, "ruby", "", at("2027-01-01")); line != "" || reason != "" {
		t.Errorf("unknown runtime recommended %q", line)
	}
	if got := s.Lines("python", at("2027-01-01")); !slices.Equal(got, []string{"2.0", "3.0", "3.1", "3.2", "3.3", "3.4"}) {
		t.Errorf("released lines %v", got)
	}
}

func TestRuntimeScheduleSnapshotLines(t *testing.T) {
	s := Embedded()
	for runtime, lines := range map[string][]string{
		"node":   {"0.8", "0.10", "0.12", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19", "20", "21", "22", "23", "24", "25", "26", "27"},
		"python": {"1.6", "2.0", "2.1", "2.2", "2.3", "2.4", "2.5", "2.6", "2.7", "3.0", "3.1", "3.2", "3.3", "3.4", "3.5", "3.6", "3.7", "3.8", "3.9", "3.10", "3.11", "3.12", "3.13", "3.14", "3.15", "3.16"},
		"php":    {"7.4", "8.0", "8.1", "8.2", "8.3", "8.4", "8.5", "8.6"},
	} {
		var got []string
		for _, line := range s.Runtime(runtime).Lines {
			got = append(got, line.Line)
		}
		if !slices.Equal(got, lines) {
			t.Errorf("%s lines %v", runtime, got)
		}
	}
	// Part 3 rows: release, prerelease, active end, security end and provisional.
	for _, tc := range []struct {
		runtime, line, release, prerelease, active, security string
		provisional                                          bool
	}{
		{"node", "0.8", "2012-06-25", "", "", "2014-07-31", false},
		{"node", "23", "2024-10-16", "", "2025-04-01", "2025-06-01", false},
		{"node", "26", "2026-05-05", "", "2027-10-20", "2029-04-30", false},
		{"node", "27", "2027-04-22", "2026-10-28", "", "2030-04-30", true},
		{"python", "1.6", "2000-09-05", "2000-03-31", "2000-09-05", "2000-09-05", false},
		{"python", "2.7", "2010-07-03", "", "2020-01-01", "2020-01-01", false},
		{"python", "3.8", "2019-10-14", "", "2021-05-03", "2024-10-07", false},
		{"python", "3.10", "2021-10-04", "", "2023-04-05", "2026-10-01", false},
		{"python", "3.11", "2022-10-24", "", "2024-04-24", "2027-10", false},
		{"python", "3.13", "2024-10-07", "", "2026-10-01", "2029-10", false},
		{"python", "3.14", "2025-10-07", "", "2027-10-07", "2030-10", false},
		{"python", "3.15", "2026-10-09", "", "2028-10-03", "2031-10", false},
		{"python", "3.16", "2027-10-06", "2026-10-13", "2029-10-06", "2032-10", true},
		{"php", "7.4", "2019-11-28", "", "2021-11-28", "2022-11-28", false},
		{"php", "8.1", "2021-11-25", "", "2023-11-25", "2025-12-31", false},
		{"php", "8.2", "2022-12-08", "", "2024-12-31", "2026-12-31", false},
		{"php", "8.4", "2024-11-21", "", "2026-12-31", "2028-12-31", false},
		{"php", "8.6", "2026-11-19", "", "2028-12-31", "2030-12-31", false},
	} {
		rt := s.Runtime(tc.runtime)
		i := slices.IndexFunc(rt.Lines, func(l ScheduleLine) bool { return l.Line == tc.line })
		if i < 0 {
			t.Errorf("%s %s missing", tc.runtime, tc.line)
			continue
		}
		l := rt.Lines[i]
		value := func(p *string) string {
			if p == nil {
				return ""
			}
			return *p
		}
		if l.Release != tc.release || l.SecurityEnd != tc.security || value(l.ActiveEnd) != tc.active || l.Provisional != tc.provisional ||
			tc.prerelease != "" && value(l.PrereleaseStart) != tc.prerelease {
			t.Errorf("%s %s = %+v", tc.runtime, tc.line, l)
		}
	}
	instant := at("2026-12-12T00:00:00Z")
	for _, tc := range []struct {
		runtime string
		status  string
		reasons []string
		lines   []string
	}{
		{"node", "eol", []string{"older_than_oldest_listed_eol"}, []string{"0.6"}},
		{"node", "eol", nil, []string{"16", "20", "25"}},
		{"node", "ending", nil, []string{"22"}},
		{"node", "supported", nil, []string{"24", "26"}},
		{"node", "unknown", []string{"line_prerelease", "provisional_date"}, []string{"27"}},
		{"python", "eol", nil, []string{"2.7", "3.7", "3.10"}},
		{"python", "ending", nil, []string{"3.11"}},
		{"python", "supported", nil, []string{"3.12", "3.15"}},
		{"python", "unknown", []string{"line_prerelease", "provisional_date"}, []string{"3.16"}},
		{"php", "eol", []string{"older_than_oldest_listed_eol"}, []string{"5.6", "7.3"}},
		{"php", "eol", nil, []string{"8.1"}},
		{"php", "ending", nil, []string{"8.2"}},
		{"php", "supported", nil, []string{"8.3", "8.6"}},
	} {
		for _, line := range tc.lines {
			if got := s.Status(tc.runtime, line, instant); got.Status != tc.status || !slices.Equal(got.Reasons, tc.reasons) {
				t.Errorf("%s %s = %+v, want %s %v", tc.runtime, line, got, tc.status, tc.reasons)
			}
		}
	}
	for runtime, want := range map[string]string{"node": "24", "python": "3.12", "php": "8.3"} {
		if line, _, _ := smallest(s, runtime, "", instant); line != want {
			t.Errorf("%s recommended %s, want %s", runtime, line, want)
		}
	}
	newYear := at("2026-12-31T00:00:00Z")
	if s.Status("php", "8.2", newYear).Status != "eol" || s.Status("php", "8.3", newYear).Status != "supported" {
		t.Error("PHP 8.2 or 8.3 status wrong at 2026-12-31")
	}
	// The last day of 8.3 is the day of the limit, so it has no more than twelve months.
	if line, _, _ := smallest(s, "php", "", newYear); line != "8.4" {
		t.Errorf("php recommended %s at 2026-12-31", line)
	}
	later := newYear.Add(time.Second)
	if line, _, _ := smallest(s, "php", "", later); s.Status("php", "8.3", later).Status != "ending" || line != "8.4" {
		t.Errorf("php one second later: 8.3 %s, recommended %s", s.Status("php", "8.3", later).Status, line)
	}
	if s.ID != "runtime-schedules-2026-12-26" || s.Retrieved == nil || *s.Retrieved != "2026-12-12" || len(s.limits(instant)) != 0 {
		t.Errorf("snapshot identity %s %v limits %v", s.ID, s.Retrieved, s.limits(instant))
	}
	if got := Precision("2027-10"); got != "month" {
		t.Errorf("precision %s", got)
	}
}

func TestEmbeddedSnapshotsAreReadOnlyCopies(t *testing.T) {
	if !bytes.Equal(Embedded().Bytes(), readFile(t, snapshotFile)) || !bytes.Equal(Legacy().Bytes(), readFile(t, "legacy-2026-12-07.json")) {
		t.Fatal("embedded snapshot bytes differ from the committed files")
	}
}

// TestCanonicalSnapshotLimit measures a saved snapshot by its canonical bytes: an indented copy
// of a snapshot at the limit is accepted, and one byte more is refused.
func TestCanonicalSnapshotLimit(t *testing.T) {
	s := loadValid(t, filepath.Join(scheduleFixtures, "valid.json"))
	s.Runtimes[0].Interpretation += strings.Repeat("x", snapshotLimit-len(Canonical(s)))
	canonical := Canonical(s)
	indented, err := json.MarshalIndent(json.RawMessage(canonical), "", "  ")
	if err != nil || len(canonical) != snapshotLimit || len(indented) <= snapshotLimit {
		t.Fatalf("canonical %d, indented %d bytes: %v", len(canonical), len(indented), err)
	}
	got, err := CanonicalSnapshot(indented)
	if err == nil {
		err = got.Validate()
	}
	if err != nil || !bytes.Equal(got.Bytes(), canonical) {
		t.Fatalf("indented snapshot at the limit: %v", err)
	}
	s.Runtimes[0].Interpretation += "x"
	indented, _ = json.MarshalIndent(json.RawMessage(Canonical(s)), "", "  ")
	var scheduleErr *scheduleError
	if _, err := CanonicalSnapshot(indented); !errors.As(err, &scheduleErr) || scheduleErr.Code != "schedule_too_large" {
		t.Fatalf("snapshot over the limit: %v", err)
	}
	if _, err := CanonicalSnapshot([]byte(`{"schema":`)); !errors.As(err, &scheduleErr) || scheduleErr.Code != "schedule_malformed" {
		t.Fatalf("truncated snapshot: %v", err)
	}
}
