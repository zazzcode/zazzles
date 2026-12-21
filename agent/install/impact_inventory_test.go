package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/cli"
)

// agentCall runs one request through the Agent's command line, as the
// installed skill does, and decodes the response.
func agentCall(t *testing.T, command string, request map[string]any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "request.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	if code := cli.Run([]string{command, path}, strings.NewReader(""), &out, &stderr); code != 0 {
		t.Fatalf("%s: exit %d: %s", command, code, &stderr)
	}
	var doc map[string]any
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func listOf(doc map[string]any, key string) []map[string]any {
	var out []map[string]any
	list, _ := doc[key].([]any)
	for _, v := range list {
		out = append(out, v.(map[string]any))
	}
	return out
}

func stringsOf(v any) []string {
	list, _ := v.([]any)
	out := make([]string, len(list))
	for n, x := range list {
		out[n] = x.(string)
	}
	return out
}

// repairInventory follows steps 1, 4 and 5 of "Plan and select": every
// index page of the three kinds; for each line its packets, a card by
// card_ids paged to the end, a route or setting by its work_ids in sorted
// batches of at most 256; repair_order read from the saved responses. drop
// leaves out the responses of one line, as a lost file would. It returns
// the index lines, and an error when a row disagrees with the index or a
// work ID of the intake does not stand in exactly one row.
func repairInventory(t *testing.T, capture map[string]any, drop int) ([]map[string]any, error) {
	t.Helper()
	request := map[string]any{"schema": "zazzles.agent.scan-index/v1", "capture": capture, "kinds": []string{"card", "route", "setting"}, "cursor": nil}
	var lines []map[string]any
	for {
		doc := agentCall(t, "scan-index", request)
		lines = append(lines, listOf(doc, "lines")...)
		if doc["next_cursor"] == nil {
			if doc["lines_total"] != float64(len(lines)) {
				return lines, fmt.Errorf("read %d of %v lines", len(lines), doc["lines_total"])
			}
			break
		}
		request["cursor"] = doc["next_cursor"]
	}
	stand := map[string]int{}
	for n, line := range lines {
		if line["repair_rank"] != float64(n+1) {
			return lines, fmt.Errorf("the ranks have a gap at line %d", n+1)
		}
		var responses []map[string]any
		if line["kind"] == "card" {
			request := map[string]any{"schema": "zazzles.agent.scan-packet/v2", "capture": capture, "card_ids": []string{line["id"].(string)}}
			for {
				doc := agentCall(t, "scan-packet", request)
				responses = append(responses, doc)
				if doc["next_cursor"] == nil {
					break
				}
				request["cursor"] = doc["next_cursor"]
			}
		} else {
			work := stringsOf(line["work_ids"])
			slices.Sort(work)
			for batch := range slices.Chunk(work, 256) {
				responses = append(responses, agentCall(t, "scan-packet", map[string]any{"schema": "zazzles.agent.scan-packet/v2", "capture": capture, "work_ids": batch}))
			}
		}
		if n == drop {
			continue
		}
		for _, doc := range responses {
			for _, row := range listOf(doc, "repair_order") {
				if row["id"] != line["id"] {
					continue
				}
				if row["repair_rank"] != line["repair_rank"] || row["worst"] != line["worst"] || row["impact_entries"] != line["impact_entries"] {
					return lines, fmt.Errorf("rank %v: the packet says %v %v %v", line["repair_rank"], row["repair_rank"], row["worst"], row["impact_entries"])
				}
				for _, id := range stringsOf(row["work_ids"]) {
					stand[id]++
				}
			}
		}
	}
	for _, item := range listOf(agentCall(t, "scan-inspect", capture), "items") {
		if id := item["work_id"].(string); stand[id] != 1 {
			return lines, fmt.Errorf("the work ID %s stands in %d rows: the inventory is incomplete", id, stand[id])
		}
	}
	return lines, nil
}

// nextItem is step 3: the lowest rank inside the selection that is not
// held; every other item stays pending.
func nextItem(lines []map[string]any, selected func(map[string]any) bool, held map[string]bool) map[string]any {
	for _, line := range lines {
		if selected(line) && !held[line["id"].(string)] {
			return line
		}
	}
	return nil
}

func impactCapture(t *testing.T) map[string]any {
	t.Helper()
	bundle, err := filepath.Abs(filepath.Join("..", "..", "scan", "cli", "testdata", "data-exposure", "judged"))
	if err != nil {
		t.Fatal(err)
	}
	return map[string]any{"schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": bundle}
}

// TestInstalledImpactOrder is 350.27 for the installed workflow: both
// installed copies tell the agent to work the lowest rank that is not
// held, and the steps, followed on a capture, take rank 1 first, the next
// rank while it is held, and rank 1 again once it is resumed.
func TestInstalledImpactOrder(t *testing.T) {
	lines, err := repairInventory(t, impactCapture(t), -1)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) < 2 || lines[0]["worst"] == "review" {
		t.Fatalf("the capture has %d homes, the first %v", len(lines), lines[0]["worst"])
	}
	all := func(map[string]any) bool { return true }
	held := map[string]bool{}
	if first := nextItem(lines, all, held); first["repair_rank"] != 1.0 {
		t.Errorf("the first item has the rank %v", first["repair_rank"])
	}
	held[lines[0]["id"].(string)] = true
	if next := nextItem(lines, all, held); next["repair_rank"] != 2.0 {
		t.Errorf("with rank 1 held the next item has the rank %v", next["repair_rank"])
	}
	delete(held, lines[0]["id"].(string))
	if resumed := nextItem(lines, all, held); resumed["repair_rank"] != 1.0 {
		t.Errorf("after resuming the next item has the rank %v", resumed["repair_rank"])
	}
	routes := func(line map[string]any) bool { return line["kind"] == "route" }
	if picked := nextItem(lines, routes, held); picked != nil && picked["kind"] != "route" {
		t.Errorf("a selection of routes picks a %v", picked["kind"])
	}

	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		body := strings.Join(strings.Fields(readFixture(t, target, dir+"/references/sources.md")), " ")
		for _, phrase := range []string{"Work the lowest rank inside your selection that is not held.", "Keep every other item pending.",
			"A held item stays pending while the next one proceeds.", "The order helps to plan; it decides and closes nothing."} {
			if !strings.Contains(body, phrase) {
				t.Errorf("%s/references/sources.md omits %q", dir, phrase)
			}
		}
	}
}

// TestInstalledRepairInventory is 350.30 for the installed workflow: the
// steps find every home from the intake and the paged index, each work ID
// in one row; a lost response leaves the inventory incomplete; reading the
// same binding again completes it; both installed copies say the steps,
// also after a refresh. The capture has one index page: two pages of 258
// homes, a lost page and a stale cursor are TestIndexRouteHomes, at the
// command line that these steps call.
func TestInstalledRepairInventory(t *testing.T) {
	capture := impactCapture(t)
	lines, err := repairInventory(t, capture, -1)
	if err != nil {
		t.Fatalf("the full inventory: %v", err)
	}
	kinds := map[any]bool{}
	for _, line := range lines {
		kinds[line["kind"]] = true
	}
	if !kinds["card"] || !kinds["route"] {
		t.Errorf("the capture's homes are of the kinds %v", kinds)
	}
	if _, err := repairInventory(t, capture, 0); err == nil || !strings.Contains(err.Error(), "the inventory is incomplete") {
		t.Errorf("a lost response: %v", err)
	}
	if again, err := repairInventory(t, capture, -1); err != nil || len(again) != len(lines) {
		t.Errorf("resuming on the same binding: %d lines, %v", len(again), err)
	}

	// Both installed copies say the steps, after the install and after a
	// refresh, which is a second install over the first.
	target := fixtureTarget(t)
	for _, step := range []string{"install", "refresh"} {
		invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
		for _, dir := range []string{skillDir, guidesDir} {
			body := strings.Join(strings.Fields(readFixture(t, target, dir+"/references/sources.md")), " ")
			for _, phrase := range []string{"Each work ID of the intake must stand in exactly one row", "the inventory is incomplete: read the index again and resume.",
				"in sorted batches of at most 256", "Check that you read `lines_total` lines and that the ranks run from 1 without a gap.",
				"request it again from the same capture and never guess a rank."} {
				if !strings.Contains(body, phrase) {
					t.Errorf("after the %s, %s/references/sources.md omits %q", step, dir, phrase)
				}
			}
		}
	}
}
