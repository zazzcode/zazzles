package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// packetVersionRules are the sentences of the installed guides that tell an
// agent which packet to ask for and how to read it.
var packetVersionRules = map[string][]string{
	"references/sources.md": {
		"Request `scan-packet` with the schema `zazzles.agent.scan-packet/v2`",
		"Use v2 by default. Use v1 when the tool refuses v2",
		"The order helps to plan; it decides and closes nothing.",
		"never load the packet of a whole card into your context",
		"each is still repaired, checked and recorded alone",
		"**`packets`** is the selected work. Every other table is context and assigns nothing.",
		"**`context_complete: false`** means that the response leaves out a row of some list.",
		"any other place, and `linked`: packet v1 for the same work ID",
		"A v2 response for one record is mostly context and usually larger than v1. Save it to a file. Read `packets` first",
		"Hand over the output as a saved file, by its path and with the [reading rule](#read-packet-v2), never as pasted text.",
		"can have no row: find its route by that `id` in the `entries` records of `findings.json`",
		"say it only with the record's status and its reason or limit. It closes nothing.",
		"Say “runs here”, never that the line protects or that a route is protected.",
		"A hold names its triggers by position in `hold_triggers`, where each trigger stands once, whole; the command above resolves them.",
	},
	"references/shared-code.md": {
		"Only `selected: true` is your work.",
		"`card_ids` brings a card's callers only",
		"`siblings_without` names every entry in the same folders without a listed wrapper",
		"A line that runs is not shown to protect.",
		"This is packet v1.",
	},
	"references/review-log.md": {
		"Packet v1 and v2 are accepted; only `packets` are items, never context.",
	},
	"SKILL.md": {"An item whose packet lists `shared_places` or has a `home` on a card"},
}

// TestInstalledPacketVersions is 05.7: both installed copies route to packet
// v2 by default, keep the v1 sections, and keep context apart from work.
func TestInstalledPacketVersions(t *testing.T) {
	source := filepath.Join("..", "assets", "remediate")
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for file, rules := range packetVersionRules {
		want := readFixture(t, source, file)
		flat := strings.Join(strings.Fields(want), " ")
		for _, rule := range rules {
			if !strings.Contains(flat, rule) {
				t.Errorf("%s does not say %q", file, rule)
			}
		}
		for _, dir := range []string{skillDir, guidesDir} {
			got := readFixture(t, target, dir+"/"+file)
			if file != "SKILL.md" && got != want {
				t.Errorf("%s/%s differs from its source", dir, file)
			}
			if file == "SKILL.md" && !strings.Contains(strings.Join(strings.Fields(got), " "), rules[0]) {
				t.Errorf("%s/%s does not route a card's item", dir, file)
			}
		}
	}
	for _, heading := range []string{"\n### Plan and select\n", "\n## Read packet v2\n", "\n## Read the packet\n"} {
		if !strings.Contains(readFixture(t, source, "references/sources.md"), heading) {
			t.Errorf("sources.md lacks the section %q", strings.TrimSpace(heading))
		}
	}
}

// readingRule returns the jq command of the reading rule for packet v2 in a
// guide: from its first line to the closing quote, without the file name.
func readingRule(t *testing.T, name, guide string) string {
	t.Helper()
	const first, last = "jq '. as $r | .packets[] | . as $p | {", "}' "
	_, rest, found := strings.Cut(guide, first)
	body, _, closed := strings.Cut(rest, last)
	if !found || !closed {
		t.Fatalf("%s has no reading rule for packet v2", name)
	}
	return first + body + "}'"
}

// TestReadingRuleResolvesHolds is 363.D: the public and the installed guide
// give one command to read an item of packet v2, and it resolves each
// position of a hold to its whole trigger. A guide that hands out the bare
// item shows numbers without meaning or to_verify.
func TestReadingRuleResolvesHolds(t *testing.T) {
	public, err := os.ReadFile(filepath.Join("..", "..", "docs", "agent", "code-scan-evidence.md"))
	if err != nil {
		t.Fatal(err)
	}
	installed := readingRule(t, "sources.md", readFixture(t, filepath.Join("..", "assets", "remediate"), "references/sources.md"))
	if got := readingRule(t, "the public guide", string(public)); got != installed {
		t.Errorf("the public guide's reading rule differs from the installed one:\n%s\n%s", got, installed)
	}
	if !strings.Contains(installed, "item: ($p | .holds |= map(.triggers |= map($r.hold_triggers[.]))),") {
		t.Errorf("the reading rule does not resolve the hold triggers:\n%s", installed)
	}
}
