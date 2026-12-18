package main

import (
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
		"**`context_complete: false`** means a list was cut to its limit.",
		"say it only with the record's status and its reason or limit. It closes nothing.",
		"Say “runs here”, never that the line protects or that a route is protected.",
	},
	"references/shared-code.md": {
		"Only `selected: true` is your work.",
		"fetch the rest with `card_ids` before you say that you know every caller",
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
