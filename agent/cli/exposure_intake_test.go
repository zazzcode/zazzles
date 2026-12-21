package cli_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// exposureFolder holds two pinned reports of one application with their
// receipts, free and judged, written by the scanner's TestExposureRoundTrip.
var exposureFolder = filepath.Join("..", "..", "scan", "cli", "testdata", "data-exposure")

// exposureRecord is what the Agent says of one record of a capture.
type exposureRecord struct {
	Status, Action, Protection string
	FromAssessment             bool
}

// TestExposureIntake is 350.20 and 350.23 for the Agent: it reads the reports
// with the counts of their receipts, sends each exposure to repair whether a
// scanner rule or the assessment established it, and shows it apart from a
// vulnerability in both packets, in the index and in the review log. Every
// change of the scanner's corpus is refused by the rule it names.
func TestExposureIntake(t *testing.T) {
	t.Parallel()
	const exposed = "confirmed_data_exposure"
	want := map[string]map[string]exposureRecord{
		"free": {
			"trace.js:2":   {exposed, "repair", "not_judged", false},
			"server.js:10": {"protected_for_claim", "preserve", "protects", false},
			"server.js:11": {"needs_review", "investigate", "not_judged", false},
			"server.js:12": {"needs_review", "investigate", "not_judged", false},
			"server.js:13": {"poor_practice", "repair", "not_judged", false},
			"worker.js:2":  {"poor_practice", "repair", "not_judged", false},
		},
		"judged": {
			"trace.js:2":   {exposed, "repair", "does_not_protect", true},
			"server.js:10": {"needs_evidence", "investigate", "not_judged", true},
			"server.js:11": {exposed, "repair", "does_not_protect", true},
			"server.js:12": {exposed, "repair", "does_not_protect", true},
			"server.js:13": {"confirmed_vulnerability", "repair", "does_not_protect", true},
			"worker.js:2":  {exposed, "repair", "does_not_protect", true},
		},
	}
	totals := map[string]map[string]any{
		"free":   {exposed: 2.0, "poor_practice": 2.0, "needs_review": 6.0, "protected_for_claim": 1.0},
		"judged": {exposed: 5.0, "confirmed_vulnerability": 1.0, "needs_review": 4.0, "needs_evidence": 1.0},
	}
	packets := map[string]string{}
	work := map[string]map[string]string{}
	for run, records := range want {
		dir := exposurePair(t, run, exposureCase{})
		counts := runScanInspect(t, intakeRequest(dir), 0)["counts"].(map[string]any)
		if got := counts["findings_by_status"].(map[string]any); !maps.Equal(got, totals[run]) {
			t.Errorf("%s: findings_by_status = %v, want %v", run, got, totals[run])
		}
		ids := sortedValues(intakeWorkIDs(t, dir))
		one := runScanPacket(t, packetRequest(intakeRequest(dir), "work_ids", ids...), 0)
		two := askPacketV2(t, dir, "work_ids", ids...)
		members := rowsBy(two, "members", "work_id")
		work[run] = map[string]string{}
		for _, v := range one["packets"].([]any) {
			p := v.(map[string]any)
			at := p["operation"].(map[string]any)["location"].(map[string]any)
			place := fmt.Sprintf("%s:%v", at["path"], at["start_line"])
			if p["kind"] == "input_validation_candidate" {
				continue
			}
			id := p["work_id"].(string)
			work[run][fmt.Sprintf("%s from %v", place, p["entry"].(map[string]any)["path"])] = id
			m := members[id]
			got := exposureRecord{p["status"].(string), p["action"].(string), m["protection_answer"].(string), m["status_from_assessment"].(bool)}
			if m["status"] != p["status"] || p["status_from_assessment"] != m["status_from_assessment"] || got != records[place] {
				t.Errorf("%s %s: %+v, want %+v", run, place, got, records[place])
			}
		}
		lines := runScanIndex(t, indexRequestOf(intakeRequest(dir), "card"), 0)["lines"].([]any)
		if card := lines[0].(map[string]any); len(lines) != 1 || card["path"] != "trace.js" || card["exposed"] != 1.0 || card["vulnerable"] != 0.0 || card["worst"] != "exposed" {
			t.Errorf("%s: the index has the cards %v", run, lines)
		}
		request := packetRequest(intakeRequest(dir), "work_ids", ids...)
		request["schema"] = "zazzles.agent.scan-packet/v2"
		_, raw, _ := runAgentRequest(t, []string{"scan-packet"}, request)
		packets[run] = saveBytes(t, raw)
	}

	// The second scan judged what the first one could not: the message whose
	// handler nobody calls rose to an exposure, the shared one stayed one.
	files := map[string]string{"src/app.js": scenarioSource}
	for _, name := range []string{"server.js", "trace.js", "worker.js"} {
		raw, err := os.ReadFile(filepath.Join(exposureFolder, "app", name))
		if err != nil {
			t.Fatal(err)
		}
		files[name] = string(raw)
	}
	app, log := synthApp(t, files), newReviewLog(t, "first_log")
	for place, next := range map[string]string{"worker.js:2 from <nil>": "recheck", "trace.js:2 from /one": "skip"} {
		runReview(t, 0, "record", log, map[string]any{"packet": packets["free"], "work_ids": []any{work["free"][place]}, "application": app,
			"outcome": safeOutcome("no_change"), "by": engineer})
		if got, _, item := checkNext(t, log, packets["judged"], app, work["judged"][place]); got != next || (next == "recheck") != slices.Contains(stringList(item["reasons"]), "the status rose to "+exposed) {
			t.Errorf("%s: the review log says %s with the reasons %v, want %s", place, got, item["reasons"], next)
		}
	}
	if text := reportText(t, log, packets["judged"]); !strings.Contains(text, "onfirmed data exposure") {
		t.Error("the report of the review log does not name the exposure")
	}

	var corpus struct{ Cases []exposureCase }
	raw, err := os.ReadFile(filepath.Join(exposureFolder, "mutations.json"))
	if err != nil || json.Unmarshal(raw, &corpus) != nil || len(corpus.Cases) == 0 {
		t.Fatalf("corpus: %v", err)
	}
	for _, c := range corpus.Cases {
		t.Run(c.Name, func(t *testing.T) {
			code, stdout, stderr := runAgentRequest(t, []string{"scan-inspect"}, intakeRequest(exposurePair(t, c.Capture, c)))
			if code != 1 || len(stdout) != 0 || c.Agent == "" || !strings.Contains(stderr, c.Agent) {
				t.Errorf("exit %d with %q, want the rule %q", code, stderr, c.Agent)
			}
		})
	}
}

// exposureCase is one change of the scanner's data-exposure/mutations.json,
// which the scanner's TestExposureCoverage applies too.
type exposureCase struct {
	Name, Capture string
	Record        struct {
		Kind, File string
		Line       int
	}
	Finding, Use map[string]any
	Counts       map[string]float64
	Agent        string
}

// exposurePair writes a capture with its receipt, after the changes of one
// case, and returns its folder.
func exposurePair(t *testing.T, run string, c exposureCase) string {
	t.Helper()
	raw, doc := savedScanObject(t, filepath.Join(exposureFolder, run), "findings.json")
	_, manifest := savedScanObject(t, filepath.Join(exposureFolder, run), "scan-run.json")
	for i, v := range doc["uses"].([]any) {
		u := v.(map[string]any)
		span := u["sink"].(map[string]any)["span"].(map[string]any)
		if c.Finding == nil && c.Use == nil || u["kind"] != c.Record.Kind || span["file"] != c.Record.File || span["start_line"] != float64(c.Record.Line) {
			continue
		}
		for _, change := range []struct {
			object map[string]any
			set    map[string]any
		}{{doc["findings"].([]any)[i].(map[string]any), c.Finding}, {u, c.Use}} {
			for key, value := range change.set {
				in, path := change.object, strings.Split(key, ".")
				for _, member := range path[:len(path)-1] {
					in = in[member].(map[string]any)
				}
				if in[path[len(path)-1]] = value; value == nil {
					delete(in, path[len(path)-1])
				}
			}
		}
		raw = scanJSON(t, doc)
		break
	}
	counts := manifest["coverage"].(map[string]any)["counts"].(map[string]any)["findings_by_status"].(map[string]any)
	for status, n := range c.Counts {
		counts[status] = counts[status].(float64) + n
	}
	return writeScanPair(t, raw, manifest)
}
