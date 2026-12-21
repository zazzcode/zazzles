package cli_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var updateNoLoss = flag.Bool("update-no-loss", false, "rewrite the pinned answers of the queries that exist before packet v2")

const noLossFile = "testdata/no-loss/pins.json"

// noLossPin is one answer: the exit code, the size and digest of stdout, and
// stderr as printed.
type noLossPin struct {
	Exit   int    `json:"exit"`
	Bytes  int    `json:"stdout_bytes"`
	SHA256 string `json:"stdout_sha256"`
	Stderr string `json:"stderr"`
}

// noLossCaptures are the saved runs of the pin: the reference pair with its
// manifest, and every saved report of the scanner's captures.
func noLossCaptures(t *testing.T) map[string]string {
	t.Helper()
	dirs := map[string]string{"reference/before": scanReference(t, "before"), "reference/after": scanReference(t, "after")}
	for _, name := range []string{"cards", "hostile", "js", "js-kind", "js-route", "next", "php", "py"} {
		dirs["rule3/"+name] = writeScanPair(t, sharedCodeCaptureBytes(t, "rule3/"+name), nil)
	}
	for _, folder := range []string{"setting-scope", "operation-function"} {
		files, err := filepath.Glob(filepath.Join("..", "..", "scan", "cli", "testdata", folder, "capture-*.json"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no capture in %s: %v", folder, err)
		}
		for _, file := range files {
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			dirs[folder+"/"+strings.TrimSuffix(filepath.Base(file), ".json")] = writeScanPair(t, raw, nil)
		}
	}
	return dirs
}

// TestPacketNoLoss holds every query of the Agent that existed before packet
// v2 to the bytes it answered then: the intake with and without evidence,
// packet v1 by work and entry ID, its errors and exits, and locating,
// comparing and verifying the reference pair.
func TestPacketNoLoss(t *testing.T) {
	t.Parallel()
	got := map[string]noLossPin{}
	ask := func(name string, args []string, request map[string]any) {
		code, stdout, stderr := runAgentRequest(t, args, request)
		got[name] = noLossPin{Exit: code, Bytes: len(stdout), SHA256: sha256Hex(stdout), Stderr: stderr}
	}
	for label, dir := range noLossCaptures(t) {
		ask(label+" inspect", []string{"scan-inspect"}, intakeRequest(dir))
		ask(label+" inspect evidence", []string{"scan-inspect", "--evidence"}, intakeRequest(dir))
		work := sortedValues(intakeWorkIDs(t, dir))
		_, report := savedScanObject(t, dir, "findings.json")
		var entries []string
		for _, v := range report["entries"].([]any) {
			entries = append(entries, v.(map[string]any)["id"].(string))
		}
		slices.Sort(entries)
		entries = slices.Compact(entries)
		if len(work) > 0 {
			ask(label+" packet all work", []string{"scan-packet"}, packetRequest(intakeRequest(dir), "work_ids", work[:min(len(work), 256)]...))
			ask(label+" packet one work", []string{"scan-packet"}, packetRequest(intakeRequest(dir), "work_ids", work[0]))
		}
		ask(label+" packet all entries", []string{"scan-packet"}, packetRequest(intakeRequest(dir), "entry_ids", entries[:min(len(entries), 256)]...))
		ask(label+" packet one entry", []string{"scan-packet"}, packetRequest(intakeRequest(dir), "entry_ids", entries[0]))
	}
	noLossErrors(t, ask)
	noLossPair(t, ask)

	raw, err := json.MarshalIndent(got, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if *updateNoLoss {
		if err := os.MkdirAll(filepath.Dir(noLossFile), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(noLossFile, append(raw, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	saved, err := os.ReadFile(noLossFile)
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]noLossPin
	if err := json.Unmarshal(saved, &want); err != nil {
		t.Fatal(err)
	}
	for name, pin := range want {
		if got[name] != pin {
			t.Errorf("%s: answered %+v, pinned %+v", name, got[name], pin)
		}
	}
	if len(got) != len(want) {
		t.Errorf("asked %d queries, pinned %d", len(got), len(want))
	}
}

// noLossErrors asks each request that packet v1 refuses.
func noLossErrors(t *testing.T, ask func(string, []string, map[string]any)) {
	t.Helper()
	dir := scanReference(t, "before")
	work := sortedValues(intakeWorkIDs(t, dir))
	capture := intakeRequest(dir)
	many := make([]string, 257)
	for n := range many {
		many[n] = fmt.Sprintf("sc-%064x", n)
	}
	both := packetRequest(capture, "work_ids", work...)
	both["entry_ids"] = []string{"entry:v1:missing"}
	extra := packetRequest(capture, "work_ids", work...)
	extra["cursor"] = nil
	carry := intakeRequest(dir)
	carry["carry_forward"] = []any{}
	badCapture := intakeRequest(dir)
	badCapture["mode"] = "other"
	missing := intakeRequest(filepath.Join(t.TempDir(), "none"))
	version := func(v string) map[string]any {
		return map[string]any{"schema": "zazzles.agent.scan-packet/" + v, "capture": capture, "work_ids": work}
	}
	for name, request := range map[string]map[string]any{
		"unknown work ID":     packetRequest(capture, "work_ids", "sc-"+strings.Repeat("0", 64)),
		"unknown entry ID":    packetRequest(capture, "entry_ids", "entry:v1:missing"),
		"unsorted":            packetRequest(capture, "work_ids", work[1], work[0]),
		"duplicate":           packetRequest(capture, "work_ids", work[0], work[0]),
		"both keys":           both,
		"neither key":         {"schema": packetSchemaID, "capture": capture},
		"empty selection":     {"schema": packetSchemaID, "capture": capture, "work_ids": []string{}},
		"257 values":          packetRequest(capture, "work_ids", many...),
		"unknown key":         extra,
		"version 0":           version("v0"),
		"version 99":          version("v99"),
		"no schema":           {"capture": capture, "work_ids": work},
		"schema is no string": {"schema": 2, "capture": capture, "work_ids": work},
		"empty carry_forward": packetRequest(carry, "work_ids", work...),
		"nested capture":      packetRequest(badCapture, "work_ids", work...),
		"missing bundle":      packetRequest(missing, "work_ids", work...),
	} {
		ask("error "+name, []string{"scan-packet"}, request)
	}
}

// noLossPair asks the queries over two bound runs, and packet v1 of a bound
// and a held run.
func noLossPair(t *testing.T, ask func(string, []string, map[string]any)) {
	t.Helper()
	before, after := scanFixtureBinding(t, "before"), scanFixtureBinding(t, "after")
	work := sortedValues(intakeWorkIDs(t, before["bundle_dir"].(string)))
	ask("pair inspect bound", []string{"scan-inspect"}, before)
	ask("pair packet bound", []string{"scan-packet"}, packetRequest(before, "work_ids", work...))
	held := scanFixtureBinding(t, "before")
	held["repository_id"] = "other-repository"
	ask("pair packet held", []string{"scan-packet"}, packetRequest(held, "work_ids", work...))
	full := scanFixtureBinding(t, "before")
	full["run_id"] = "fresh-inventory"
	ask("pair locate", []string{"scan-locate"}, map[string]any{"schema": "zazzles.agent.scan-location/v1", "before": before, "after": full})
	ask("pair compare", []string{"scan-compare"}, map[string]any{"schema": comparisonSchema, "before": before, "after": after})
	verify := journeyRequest(t, "batch", "source_only", before, after)
	verify["work_ids"] = work[:1]
	ask("pair verify batch", []string{"scan-verify"}, verify)
	again := scanFixtureBinding(t, "before")
	again["run_id"] = "synthetic-distinct-change-run"
	ask("pair verify change", []string{"scan-verify"}, journeyRequest(t, "change", "source_only", before, again))
}

// savedProtectionAnswer matches one saved protection_answer member with the
// comma that joins it to the member before it.
var savedProtectionAnswer = regexp.MustCompile(`,\n\s*"protection_answer": "[a-z_]+"`)

// TestProtectionAnswerOptional holds the saved protection_answer optional
// (350 C2): a capture without the key reads with the same answers as the
// capture with it, and the key changes only what is bound to the bytes: a
// work ID or cursor of one form is refused on the other.
func TestProtectionAnswerOptional(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"cards", "js", "py"} {
		t.Run(name, func(t *testing.T) {
			withKey := sharedCodeCaptureBytes(t, "rule3/"+name)
			without := savedProtectionAnswer.ReplaceAll(withKey, nil)
			if n := len(savedProtectionAnswer.FindAll(withKey, -1)); n == 0 || bytes.Contains(without, []byte(`"protection_answer"`)) {
				t.Fatalf("%d saved answers; the stripped form keeps one", n)
			}
			newDir, oldDir := writeScanPair(t, withKey, nil), writeScanPair(t, without, nil)
			newWork, oldWork := intakeWorkIDs(t, newDir), intakeWorkIDs(t, oldDir)
			if len(newWork) == 0 || len(newWork) != len(oldWork) {
				t.Fatalf("%d work items with the key, %d without", len(newWork), len(oldWork))
			}
			// The rows of both forms, joined by use ID, are equal once each
			// position in a table of the response is replaced by the row it
			// names. The tables are ordered by work ID, which is bound to the
			// bytes, so a position differs between the forms where the
			// content does not.
			rows := func(dir string) map[string]map[string]any {
				return resolvedPackets(t, askPacketV2(t, dir, "work_ids", sortedValues(intakeWorkIDs(t, dir))...))
			}
			newRows, oldRows := rows(newDir), rows(oldDir)
			if !reflect.DeepEqual(newRows, oldRows) {
				for id, row := range newRows {
					for k, v := range row {
						if !reflect.DeepEqual(v, oldRows[id][k]) {
							t.Errorf("%s %s: %v with the key, %v without", id, k, v, oldRows[id][k])
						}
					}
				}
				t.Error("the rows of the capture with the key differ from the rows without it")
			}
			// Each row's answer equals the saved key.
			_, report := savedScanObject(t, newDir, "findings.json")
			checked := 0
			for _, v := range report["uses"].([]any) {
				use := v.(map[string]any)
				row, ok := newRows[use["id"].(string)]
				if !ok {
					continue
				}
				checked++
				if saved := use["assessment"].(map[string]any)["protection_answer"]; saved == nil || row["protection_answer"] != saved {
					t.Errorf("%s: row answer %v, saved %v", use["id"], row["protection_answer"], saved)
				}
			}
			if checked != len(newRows) {
				t.Errorf("%d of %d rows have a saved use", checked, len(newRows))
			}
			for id, work := range oldWork {
				if newWork[id] == work {
					t.Fatalf("finding %s keeps work ID %s in both forms", id, work)
				}
			}
			refusedSelections(t, []refusedSelection{
				{"work ID of the form without the key", packetV2Request(intakeRequest(newDir), "work_ids", sortedValues(oldWork)[0]), "invalid_schema: work_ids: unknown work item at index 0"},
				{"work ID of the form with the key", packetV2Request(intakeRequest(oldDir), "work_ids", sortedValues(newWork)[0]), "invalid_schema: work_ids: unknown work item at index 0"},
			})
		})
	}
	t.Run("cursor", func(t *testing.T) {
		skipUnderRace(t)
		_, notify := notifyReport(t)
		report := buildReport(t, []builtFunction{notify}, repeatRecords(600, builtRecord{line: 18, like: likeReview}))
		withKey := scanJSON(t, report)
		for _, v := range report["uses"].([]any) {
			delete(v.(map[string]any)["assessment"].(map[string]any), "protection_answer")
		}
		without := scanJSON(t, report)
		if bytes.Equal(withKey, without) {
			t.Fatal("the built report saves no answer")
		}
		oldDir, newDir := writeScanPair(t, without, nil), writeScanPair(t, withKey, nil)
		firstCursor := func(dir string) string {
			cursor, _ := runPacketV2(t, packetV2Request(intakeRequest(dir), "card_ids", notify.cardID()), 0)["next_cursor"].(string)
			if cursor == "" {
				t.Fatal("the first page has no cursor")
			}
			return cursor
		}
		oldCursor, newCursor := firstCursor(oldDir), firstCursor(newDir)
		if oldCursor == newCursor {
			t.Fatal("both forms give the same cursor")
		}
		const refused = "invalid_schema: cursor belongs to another report or selection"
		refusedSelections(t, []refusedSelection{
			{"cursor of the form without the key", withField(packetV2Request(intakeRequest(newDir), "card_ids", notify.cardID()), "cursor", oldCursor), refused},
			{"cursor of the form with the key", withField(packetV2Request(intakeRequest(oldDir), "card_ids", notify.cardID()), "cursor", newCursor), refused},
		})
	})
}

// resolvedPackets is the packets of a packet v2 response by use ID, each
// without what is bound to the bytes of the report and with what it points to
// in its place: the work ID is left out; a position in locations is the
// location; a position in members is the member, named by its use ID; the
// position of a site or a group is the site or the group with its members;
// and the work ID of the record that represents this one is that record's
// use ID. Lists of members are sets, so they are sorted by use ID. A position
// or a work ID that names no row fails.
func resolvedPackets(t *testing.T, doc map[string]any) map[string]map[string]any {
	t.Helper()
	row := func(table string, at any) map[string]any {
		t.Helper()
		rows := tableRows(doc, table)
		n, ok := at.(float64)
		if !ok || n < 0 || int(n) >= len(rows) || n != float64(int(n)) {
			t.Fatalf("%v is no position in %s (%d rows)", at, table, len(rows))
		}
		return rows[int(n)]
	}
	// at is the row of a position, or nil for the null position.
	at := func(table string, position any) any {
		t.Helper()
		if position == nil {
			return nil
		}
		return row(table, position)
	}
	// member is a row of members without its work ID, with its own two
	// positions resolved.
	member := func(position any) map[string]any {
		t.Helper()
		m := maps.Clone(row("members", position))
		delete(m, "work_id")
		m["caller_definition"], m["operation"] = at("locations", m["caller_definition"]), at("locations", m["operation"])
		return m
	}
	// roster is a table row that lists members: the listed members by use
	// ID, the two totals, and what the row is about.
	roster := func(table string, position any, about string) any {
		t.Helper()
		if position == nil {
			return nil
		}
		r := row(table, position)
		var members []map[string]any
		for _, m := range r["members"].([]any) {
			members = append(members, member(m))
		}
		slices.SortFunc(members, func(a, b map[string]any) int { return strings.Compare(a["use_id"].(string), b["use_id"].(string)) })
		out := map[string]any{"members": members, "members_total": r["members_total"], "members_omitted": r["members_omitted"]}
		if about == "representative" {
			out[about] = member(r[about])
		} else {
			out[about] = at("locations", r[about])
		}
		if len(r) != 4 {
			t.Fatalf("a row of %s has members this test does not resolve: %v", table, r)
		}
		return out
	}
	useOfWork := map[string]any{}
	for _, m := range tableRows(doc, "members") {
		useOfWork[m["work_id"].(string)] = m["use_id"]
	}
	out := map[string]map[string]any{}
	for _, packet := range tableRows(doc, "packets") {
		p := maps.Clone(packet)
		delete(p, "work_id")
		caller := maps.Clone(p["caller"].(map[string]any))
		caller["definition"], caller["registration"] = at("locations", caller["definition"]), at("locations", caller["registration"])
		p["caller"] = caller
		operation := maps.Clone(p["operation"].(map[string]any))
		operation["location"] = at("locations", operation["location"])
		p["operation"] = operation
		for key, position := range map[string]string{"evidence": "location", "blockers": "at"} {
			var list []any
			for _, v := range p[key].([]any) {
				item := maps.Clone(v.(map[string]any))
				item[position] = at("locations", item[position])
				list = append(list, item)
			}
			p[key] = list
		}
		group := maps.Clone(p["group"].(map[string]any))
		if work, ok := group["represented_by"].(string); ok {
			if group["represented_by"] = useOfWork[work]; group["represented_by"] == nil {
				t.Fatalf("%s is represented by %s, which is no member of the response", p["use_id"], work)
			}
		}
		group["roster"] = roster("groups", group["roster"], "representative")
		p["group"] = group
		p["site"] = roster("sites", p["site"], "location")
		var linked []string
		for _, m := range p["linked"].([]any) {
			linked = append(linked, member(m)["use_id"].(string))
		}
		slices.Sort(linked)
		p["linked"] = linked
		out[p["use_id"].(string)] = p
	}
	return out
}
