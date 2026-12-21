package main

import (
	"path/filepath"
	"strings"
	"testing"
)

const sharedCodeGuide = "references/shared-code.md"

// sharedCodeRules are the rules of spec 06 section 8 and the packet fields of
// 6.1 that the installed shared-code guide must hold, each as a phrase of
// the guide with its whitespace folded. Removing one fails
// TestInstallSharedCodeGuidance.
var sharedCodeRules = map[string]string{
	"8.1 every caller":         "list every caller of the shared place in the code",
	"8.1 callers without":      "Include callers without a finding, background jobs, scripts and tests.",
	"8.2 same contract":        "every caller needs the same contract there",
	"8.2 several places":       "A repair at one place covers only the values that pass through it.",
	"8.2 every place":          "Check every place of the item and every value that reaches its operation.",
	"8.3 callers differ":       "the limit depends on the caller",
	"8.3 built structure":      "the function receives a structure the caller already built",
	"8.4 two parts":            "An item is `repaired` only when both are done.",
	"8.5 wrapper coverage":     "the entries that do not record it: they may bypass it or use another",
	"8.5 trust boundary":       "changes a trust boundary",
	"8.5 output":               "Encode where the output context is known, once.",
	"8.5 safe function beside": "add a safe one, move the callers step by step with their tests",
	"8.6 shared first":         "The shared repair comes first, in its own draft, with a test per caller",
	"8.6 one engineer":         "The lead assigns the shared file to one engineer.",
	"8.6 rescan":               "A finding that disappears is not closed",
	"8.6 rollback":             "revert the shared draft with a new commit",
	"8.7 every caller checked": "Every caller has its own check: callers with a finding, callers without one, and callers safe today.",
	"8.7 one by one":           "Items close one by one through independent verification, never as a group, also when one commit repaired them.",
	"8.1 record searches":      "Record the list with the searches that found it.",
	"8.1 code-only caller":     "A caller found only in the code is proved like any other.",
	"8.2 compare per caller":   "Compare, per caller, what it passes, what it expects back and what it may reach.",
	"8.3 some and not others":  "the shared function is right for some callers and wrong for others",
	"8.3 where it is built":    "Then repair where the structure is built",
	"8.4 reach question link":  "[reach question](sources.md#check-what-a-plain-value-reaches)",
	"8.5 read both":            "also a weaker one; read both.",
	"8.5 lone wrapper":         "An entry whose wrapper no other entry records counts as one with no listed wrapper.",
	"8.6 callers wait":         "Callers that need their own repairs wait for it.",
	"8.6 others do not edit":   "Others do not edit it until that draft is reviewed.",
	"8.6 rescan first":         "rescan the affected entries before caller work",
	"8.6 stacked drafts held":  "Caller drafts stacked on it are held and carried forward by merging.",
	"8.7 attack and ordinary":  "Use the attack input where a caller has one, and ordinary input for all.",
	"middleware sentence":      "That no middleware is listed proves nothing about an entry.",
	"notes before counts":      "Read them before you rely on a count or an empty list.",
	"empty unless notes":       "`[]` means none is listed, unless `shared_code_notes` says that some places or entries are not shown.",
	"entries without items":    "A request by `entry_ids` returns their other items, if any, or only `entries_without_items`, without a route or file.",
	"where to find them":       "Find them by `id` in the `entries` records of `findings.json`",
	"different wrapper html":   "the entries with a different listed wrapper are listed only there.",
	"they may bypass":          "They may bypass the wrapper: read and prove them like any other caller.",
	"not listed is not safe":   "An entry that is not listed, or that has no finding, is not shown to be safe.",
	"lists incomplete":         "None of these lists is complete: search the code.",
	"packet field":             "Each packet's `shared_places` names the places in the code that its use is listed at",
	"callers outside":          "`selected: false` marks a caller outside your selection.",
	"input recorded":           "It is not where the code reads it, and it decides nothing.",
	"older report":             "`shared_code_recorded: false` means the build that wrote the report records no list",
	"350 affected first":       "`impact_entries` counts the affected entries, not the caller list: start with those.",
}

// sharedCodeGuideProblems checks a guide body against the rules, the limit of
// 120 lines and language neutrality outside its Language notes.
func sharedCodeGuideProblems(body string) []string {
	var problems []string
	flat := strings.Join(strings.Fields(body), " ")
	for name, rule := range sharedCodeRules {
		if !strings.Contains(flat, rule) {
			problems = append(problems, "missing rule "+name)
		}
	}
	if lines := strings.Count(body, "\n"); lines > 120 {
		problems = append(problems, "longer than 120 lines")
	}
	rules, _, _ := strings.Cut(body, "\n## Language notes\n")
	for _, word := range ruleWords {
		if strings.Contains(" "+strings.Join(strings.Fields(rules), " ")+" ", " "+word+" ") {
			problems = append(problems, "names "+word+" outside Language notes")
		}
	}
	return problems
}

// TestInstallSharedCodeGuidance is AC-12: both installed copies hold the
// guide with section 8 and the fixed middleware sentence; removing any rule
// fails; every card links it; SKILL.md and sources.md route to it on the
// packet field.
func TestInstallSharedCodeGuidance(t *testing.T) {
	source := readFixture(t, filepath.Join("..", "assets", "remediate"), sharedCodeGuide)
	if problems := sharedCodeGuideProblems(source); len(problems) > 0 {
		t.Fatalf("source guide: %v", problems)
	}
	for name, rule := range sharedCodeRules {
		folded := strings.Join(strings.Fields(source), " ")
		if problems := sharedCodeGuideProblems(strings.Replace(folded, rule, "", 1)); len(problems) == 0 {
			t.Errorf("removing %s fails no check", name)
		}
	}
	before, notes, _ := strings.Cut(source, "\n## Language notes\n")
	if len(sharedCodeGuideProblems(before+"\nCall PDO here.\n\n## Language notes\n"+notes)) == 0 {
		t.Error("a library named outside Language notes fails no check")
	}

	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		if got := readFixture(t, target, dir+"/"+sharedCodeGuide); got != source {
			t.Errorf("%s/%s differs from the source guide", dir, sharedCodeGuide)
		}
		skill := readFixture(t, target, dir+"/SKILL.md")
		routed := false
		for row := range strings.SplitSeq(skill, "\n") {
			routed = routed || strings.Contains(row, "`shared_places`") && strings.Contains(row, "](references/shared-code.md)")
		}
		if !routed {
			t.Errorf("%s: no route names `shared_places` and the shared-code guide", dir)
		}
		sources := readFixture(t, target, dir+"/references/sources.md")
		_, read, _ := strings.Cut(sources, "\n## Read the packet\n")
		read, _, _ = strings.Cut(read, "\n## ")
		flat := strings.Join(strings.Fields(read), " ")
		if !strings.Contains(flat, "**`shared_places`** share code, not a repair") || !strings.Contains(flat, "](shared-code.md)") {
			t.Errorf("%s: Read the packet does not route shared_places to the guide", dir)
		}
	}
}
