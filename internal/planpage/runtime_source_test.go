package planpage

import (
	"fmt"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// The parts of a page that say where the version of a runtime comes from.
func cardsIn(t *testing.T, doc string) string {
	t.Helper()
	text, _, _ := strings.Cut(plain(part(t, doc, "p1")), "The path, step by step")
	return text
}

func warnedOf(t *testing.T, doc string) string {
	t.Helper()
	text := plain(doc)
	_, text, found := strings.Cut(text, "Warnings requiring attention")
	if !found {
		t.Fatal("the page has no warnings")
	}
	return text
}

// TestThePageNamesWhatStatesTheRuntime: the Runtime row and the warnings name the version and its file, and the warnings
// name each other version, for three runtimes and for a release that was measured.
func TestThePageNamesWhatStatesTheRuntime(t *testing.T) {
	in := func(file, text string) plan.InFile { return plan.InFile{File: file, Text: text} }
	for name, tc := range map[string]struct {
		runtime, line string
		by            plan.StatedBy
		from, others  string
	}{
		"Node": {"node", "18.x", plan.StatedBy{Version: "18.5.0", File: "frontend/dockerfile", Others: []plan.InFile{in("infrastructure/Dockerfile", "node:20.19.2-bookworm"), in("ci.yml", "22")}},
			"Node 18.5.0, from frontend/dockerfile.", "Not used, and different: node:20.19.2-bookworm in infrastructure/Dockerfile and 22 in ci.yml."},
		"PHP": {"php", "8.1.x", plan.StatedBy{Version: "8.1.0", File: "composer.json", Others: []plan.InFile{}}, "PHP 8.1.0, from composer.json.", ""},
		"Python": {"python", "3.11", plan.StatedBy{File: "Dockerfile", Others: []plan.InFile{in("tox.ini", "3.12"), in("tox.ini", "3.12"), in("ci.yml", "3.13")}, OthersMore: 4},
			"Python 3.11, from Dockerfile.", "Not used, and different: 3.12 in tox.ini, 3.13 in ci.yml and 4 more."},
		"measured": {"node", "22.x", plan.StatedBy{Version: "22.4.1", Others: []plan.InFile{in("", "20.1.0")}},
			"Node 22.4.1, from a measured release.", "Not used, and different: 20.1.0 (measured)."},
		"an unfriendly name": {"node", "22.x", plan.StatedBy{File: "<b>a</b>", Others: []plan.InFile{in("c", "<i>1</i>")}},
			"Node 22.x, from <b>a</b>.", "Not used, and different: <i>1</i> in c."},
	} {
		t.Run(name, func(t *testing.T) {
			r := changed(t, made(t, madeProject("west", madeStep("spoke"))), func(b *plan.Beside) {
				b.Support = []plan.Support{{Name: tc.runtime, Today: &plan.SupportLine{Line: tc.line, Status: plan.StatusSupported}, DeclaredIn: []string{}, StatedBy: &tc.by}}
			})
			doc := drawn(t, r)
			if strings.Contains(doc, "<b>a") || strings.Contains(doc, "<i>1") {
				t.Error("a name of the record is markup")
			}
			cards, warned := cardsIn(t, doc), warnedOf(t, doc)
			has(t, "the card", cards, "Stays on "+runtimeName(tc.runtime)+" "+tc.line+". "+tc.from)
			lacks(t, "the card", cards, "Not used, and different")
			has(t, "the warnings", warned, tc.from, tc.others)
			if tc.others == "" {
				lacks(t, "the warnings", warned, "Not used, and different")
			}
			if difference := differenceOf(doc, r); difference != "" {
				t.Error(difference)
			}
		})
	}
}

// TestThePageNamesAnUnusableVersion: when no version is known, the page names the file that says too little.
func TestThePageNamesAnUnusableVersion(t *testing.T) {
	r := changed(t, made(t, madeProject("west", madeStep("spoke"))), func(b *plan.Beside) {
		b.Support = []plan.Support{{Name: "php", DeclaredIn: []string{"Dockerfile", "composer.json"}, NotUsable: []plan.InFile{{File: "Dockerfile", Text: "php:8-apache"}, {File: "composer.json", Text: "<9"}}}}
	})
	doc := drawn(t, r)
	has(t, "the card", cardsIn(t, doc), "Which PHP version the project uses today is not known. Dockerfile names php:8-apache, which is no exact version line.")
	lacks(t, "the card", cardsIn(t, doc), "composer.json names")
	has(t, "the warnings", warnedOf(t, doc), "Dockerfile names php:8-apache, which is no exact version line.", "composer.json names <9, which is no exact version line.")
	if difference := differenceOf(doc, r); difference != "" {
		t.Error(difference)
	}
}

// TestThePageSaysThatTheVersionIsALowerBound: the lowest version that a project allows is no version of today. The page
// says so for three runtimes, with and without a file, and names the files that say too little.
func TestThePageSaysThatTheVersionIsALowerBound(t *testing.T) {
	for name, tc := range map[string]struct {
		runtime, line string
		by            *plan.StatedBy
		want          string
	}{
		"Node":           {"node", "22.x", &plan.StatedBy{Version: "22.0.0", File: "package.json", Others: []plan.InFile{{File: "ci.yml", Text: "20"}}}, "Node 22.0.0 is the lowest version that package.json allows. Which one runs is not known."},
		"PHP":            {"php", "8.1.x", &plan.StatedBy{Version: "8.1.0", File: "composer.json", Others: []plan.InFile{{File: "ci.yml", Text: "20"}}}, "PHP 8.1.0 is the lowest version that composer.json allows. Which one runs is not known."},
		"Python, a line": {"python", "3.9", &plan.StatedBy{File: "pyproject.toml", Others: []plan.InFile{{File: "ci.yml", Text: "20"}}}, "Python 3.9 is the lowest version that pyproject.toml allows. Which one runs is not known."},
		"without a file": {"node", "22.x", nil, "Node 22.x is the lowest version that the project allows. Which one runs is not known."},
	} {
		t.Run(name, func(t *testing.T) {
			r := changed(t, made(t, madeProject("west", madeStep("spoke"))), func(b *plan.Beside) {
				b.Support = []plan.Support{{Name: tc.runtime, Today: &plan.SupportLine{Line: tc.line, Status: plan.StatusEOL, End: ptr("2025-04-30")}, DeclaredIn: []string{},
					LowerBound: true, StatedBy: tc.by, NotUsable: []plan.InFile{{File: ".version", Text: "latest"}}}}
			})
			doc := drawn(t, r)
			cards, warned := cardsIn(t, doc), warnedOf(t, doc)
			has(t, "the card", cards, "Stays on the "+runtimeName(tc.runtime)+" version of today. "+tc.want)
			lacks(t, "the card", cards, ".version names")
			has(t, "the warnings", warned, "Lowest allowed: "+tc.line+", ", tc.want, ".version names latest, which is no exact version line.")
			if tc.by != nil {
				has(t, "the warnings", warned, "Not used, and different: 20 in ci.yml.")
			}
			lacks(t, "the page", plain(doc), ", from ", "Today: "+tc.line, "Stays on "+runtimeName(tc.runtime))
			if difference := differenceOf(doc, r); difference != "" {
				t.Error(difference)
			}
		})
	}
}

// TestThePageNamesVersionFilesThatDiffer: when version files disagree, the page names them and what each one says.
func TestThePageNamesVersionFilesThatDiffer(t *testing.T) {
	for runtime, files := range map[string][]plan.InFile{
		"python": {{File: ".python-version", Text: "3.11"}, {File: "Pipfile.lock", Text: "3.12"}},
		"node":   {{File: ".nvmrc", Text: "18"}, {File: ".node-version", Text: "20.1.0"}},
	} {
		r := changed(t, made(t, madeProject("west", madeStep("spoke"))), func(b *plan.Beside) {
			b.Support = []plan.Support{{Name: runtime, DeclaredIn: []string{}, VersionFiles: files}}
		})
		doc := drawn(t, r)
		want := "These files name different versions, and Audit takes none of them: " + files[0].Text + " in " + files[0].File + " and " + files[1].Text + " in " + files[1].File + "."
		has(t, "the card", cardsIn(t, doc), "Which "+runtimeName(runtime)+" version the project uses today is not known. "+want)
		has(t, "the warnings", warnedOf(t, doc), want)
		if difference := differenceOf(doc, r); difference != "" {
			t.Error(difference)
		}
	}
}

// TestTheSourceStandsOncePerPlan: with two phases, only the first card speaks of today. Each option of a fork is a plan of
// its own.
func TestTheSourceStandsOncePerPlan(t *testing.T) {
	for name, tc := range map[string]struct {
		record plan.Record
		want   int
	}{"two phases": {twoPhasesOf(t), 1}, "a fork": {richFork(t), 2}} {
		r := changed(t, tc.record, func(b *plan.Beside) {
			b.Support = []plan.Support{{Runtime: ptr("kiln"), Name: "kiln", Today: &plan.SupportLine{Line: "7", Status: plan.StatusEOL}, DeclaredIn: []string{}, StatedBy: &plan.StatedBy{Version: "7.2.1", File: "kiln.cfg", Others: []plan.InFile{}}}}
		})
		doc := drawn(t, r)
		if got := strings.Count(cardsIn(t, doc), "Kiln 7.2.1, from kiln.cfg."); got != tc.want {
			t.Errorf("%s: the cards say it %d times, want %d", name, got, tc.want)
		}
		if difference := differenceOf(doc, r); difference != "" {
			t.Errorf("%s: %s", name, difference)
		}
	}
}

// twoPhasesOf has a major upgrade in Phase 2 that waits for a new runtime.
func twoPhasesOf(t *testing.T) plan.Record {
	t.Helper()
	in := madeProject("west", madeStep("spoke"), madeStep("rim", leaves, waits))
	in.Runtimes = []plan.Runtime{kiln()}
	r := made(t, in)
	if !twoPhases(r.Projects[0]) {
		t.Fatal(fmt.Sprint("no two phases: ", r.Projects[0].Shape))
	}
	return r
}

// TestAnOlderRecordNamesNoSource: a record that does not say where the version comes from has a page without a word of it.
func TestAnOlderRecordNamesNoSource(t *testing.T) {
	old := 0
	for _, name := range append([]string{"capital", "juice-shop", "vuln-nextjs", "vuln-symfony", "vuln-yarn-berry", "vuln-yarn-classic"}, handNames...) {
		r := saved(t, name)
		for _, p := range r.Projects {
			if p.Beside != nil && len(p.Beside.Support) > 0 {
				old++
			}
		}
		lacks(t, name, plain(drawn(t, r)), ", from .", ", from a measured", "Not used, and different", "no exact version line")
	}
	if old < 5 {
		t.Errorf("only %d projects have a runtime", old)
	}
}
