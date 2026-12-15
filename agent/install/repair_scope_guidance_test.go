package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const documentStandard = ".zazzles/standards/document-queries.md"

// guideSection returns the text under heading up to the next heading of the
// same or a higher level.
func guideSection(t *testing.T, body, heading string) string {
	t.Helper()
	_, section, ok := strings.Cut(body, "\n"+heading+"\n")
	if !ok {
		t.Fatalf("missing %q", heading)
	}
	level := heading[:strings.Index(heading, " ")+1]
	for _, stop := range []string{"\n## ", "\n" + level} {
		section, _, _ = strings.Cut(section, stop)
	}
	return section
}

// Every item, repair or triage, answers the reach question with the project's
// own limit, or stays with the owner with an expected-fail test.
func TestInstallRepairScopeQuestion(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		t.Run(dir, func(t *testing.T) {
			body := readFixture(t, target, dir+"/references/sources.md")
			scope := normalizedGuide(guideSection(t, body, "### Check what a plain value reaches"))
			requirePhrases(t, "scope", scope,
				"for every item, repair and triage", "for each caller",
				"plain, well-typed request value can still reach data or effects the route appears meant to restrict",
				"another user's records",
				"look for the intended limit in the project's own code before asking",
				"another route on the same collection, table or resource that fixes the owner, a flag or the returned fields",
				"a response shape that leaves a field out", "a check on a sibling route", "cite it",
				"one consistent limit, apply it as part of the same repair with its own failing test",
				"name the route it came from",
				"missing or contradictory, keep the injection repair", "the disposition is `needs_owner`",
				"two or three plausible answers", "expected-fail test that shows what is still reachable",
				"never report such an item as simply repaired",
				"safe controls and comparable routes are ordinary project source",
				"answer keys, expected results and scanner evaluation stay off limits",
				"adds no work to the scan")
			triage := normalizedGuide(triageSection(t, body))
			requirePhrases(t, "triage", triage, "(#check-what-a-plain-value-reaches)")
			if strings.Contains(triage, "if the intended scope is unclear") {
				t.Error("triage keeps its own scope rule")
			}
			if strings.Index(body, "### Check what a plain value reaches") < strings.Index(body, "## Choose the repair") {
				t.Error("scope rule sits outside Choose the repair")
			}
		})
	}
}

// Limits keep the project's own ordinary input working, and proof rules cover
// no_change repair items, structural proof and negative controls.
func TestInstallRepairBehaviorAndProof(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		t.Run(dir, func(t *testing.T) {
			body := readFixture(t, target, dir+"/references/sources.md")
			requirePhrases(t, "normal behavior", normalizedGuide(guideSection(t, body, "### Keep ordinary input working")),
				"before limiting names, fields, stages or formats",
				"what the project itself sends and stores (callers, pages, seeds, defaults, sibling routes)",
				"keep all of it working", "a test for each distinct ordinary form",
				"prefer the rule that blocks the weakness over a list of allowed values",
				"refuse names of existing collections and operator characters instead of inventing a prefix",
				"record the question")
			proof := normalizedGuide(guideSection(t, body, "### Prove the result"))
			requirePhrases(t, "proof", proof,
				"`no_change` is allowed on a bound repair item", "same proof as in triage",
				"pins the protection", "negative control", "citing the protective lines",
				"stays open until independent verification",
				"no harmless input shows the weakness", "poor practice", "already converted",
				"structural test that the dangerous construct is gone",
				"behavior test of the ordinary result is enough")
			requirePhrases(t, "negative control", proof,
				"stash nothing", "leave saved copies alone", "copy the working file just before",
				"see the named test fail", "restore the working file from that copy", "record the result",
				"never restore from git while uncommitted work exists")
		})
	}
}

// An implementer reads coverage holds, group and same_operation members and
// linked items without treating them as one repair.
func TestInstallPacketReading(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		t.Run(dir, func(t *testing.T) {
			body := readFixture(t, target, dir+"/references/sources.md")
			requirePhrases(t, "packet", normalizedGuide(guideSection(t, body, "## Read the packet")),
				"`coverage_incomplete`", "record it", "operator's work",
				"`group`", "`same_operation`", "can need different repairs",
				"linked", "one handler", "depend on each other")
			if strings.Index(body, "## Read the packet") > strings.Index(body, triageHeading) {
				t.Error("packet reading follows triage")
			}
		})
	}
}

// The document database standard is installed, routed and named from Choose
// the repair. Its rules agree with the scanner's MongoDB recommendation.
func TestInstallDocumentQueryStandard(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		body := readFixture(t, target, dir+"/references/sources.md")
		_, query, ok := strings.Cut(body, "- **Query parameters**")
		if !ok {
			t.Fatalf("%s: missing query parameters route", dir)
		}
		query, _, _ = strings.Cut(query, "\n- **")
		requirePhrases(t, dir+" query route", normalizedGuide(query), "`query-binding.md`", "`document-queries.md`")
	}
	if !strings.Contains(readFixture(t, target, standardsIndex), "file: document-queries.md") {
		t.Error("index omits document-queries.md")
	}
	standard := readFixture(t, target, documentStandard)
	rules := []struct {
		heading string
		want    []string
	}{
		{"## Check types before the query", []string{"every request value that ends up compared or stored must have the expected type",
			"a primitive wherever a primitive is expected, checked before the call", "in a query filter, `$eq` around the value has the same effect",
			"`$eq` protects only in a query filter"}},
		{"## Build filters and updates from named fields", []string{"named request fields", "must not be the filter, the update, an update operator's operand or the document"}},
		{"## Apply fixed conditions last", []string{"outside every request-built part", "replace or widen"}},
		{"## Map names through an own-property lookup", []string{"field, sort, projection, collection or database name", "own-property lookup"}},
		{"## Keep values literal in expressions and update pipelines", []string{"string that begins with `$` is a field path",
			"an object is evaluated", "wrap the request value in `$literal` even after the type check"}},
		{"## Escape patterns or compare whole values", []string{"escape every regular-expression metacharacter", "compare the whole value"}},
		{"## Keep request text out of server-side JavaScript", []string{"`$where`", "`$function`", "`$accumulator`", "`mapreduce`"}},
		{"## Allow only listed stages", []string{"stage built in code", "fixed `$match` first", "must not supply a stage, a pipeline"}},
		{"## Prove values are read as literals", []string{"project's own driver", "every accepted value is read as a literal",
			"another owner's records stay out", "each ordinary form", "mocked driver as a substitute"}},
	}
	for _, rule := range rules {
		section := guideSection(t, standard, rule.heading)
		requirePhrases(t, rule.heading, normalizedGuide(section), rule.want...)
		desired, notDesired := strings.Count(section, "\nDesired:\n"), strings.Count(section, "\nNot desired:\n")
		if desired != 1 || notDesired != 1 || strings.Count(section, "```js") != 2 {
			t.Errorf("%s: want one desired and one not-desired example, got %d and %d", rule.heading, desired, notDesired)
		}
	}
	if got := strings.Count(standard, "\n## "); got != len(rules) {
		t.Errorf("standard has %d rules, test covers %d", got, len(rules))
	}
}

// A project installed before the document standard existed receives it on
// refresh. Its edited index and standards stay as the project left them.
func TestDocumentStandardRefreshKeepsProjectStandards(t *testing.T) {
	source, target := fixtureSource(t), fixtureTarget(t)
	invoke(t, source, target, "install", "--detected")
	starter := readFixture(t, target, documentStandard)
	edited := map[string]string{
		standardsIndex: "standards:\n  - file: query-binding.md\n    purpose: Project route\n",
		queryStandard:  "# Project query rules\n",
		textStandard:   "# Project text rules\n",
	}
	for path, content := range edited {
		writeFixture(t, target, path, content, 0o644)
	}
	if err := os.Remove(filepath.Join(target, documentStandard)); err != nil {
		t.Fatal(err)
	}
	preview := invoke(t, source, target, "install", "--detected", "--dry-run")
	assertAbsent(t, target, documentStandard)
	out := invoke(t, source, target, "install", "--detected")
	for _, text := range []string{preview, out} {
		requirePhrases(t, "refresh output", text, "add "+documentStandard, "review routes in .zazzles/standards/index.yaml")
		for path := range edited {
			if strings.Contains(text, "add "+path) {
				t.Errorf("refresh would replace %s", path)
			}
		}
	}
	assertContents(t, target, documentStandard, starter)
	for path, content := range edited {
		assertContents(t, target, path, content)
	}
	writeFixture(t, target, documentStandard, "# Project document rules\n", 0o644)
	invoke(t, source, target, "install", "--detected")
	assertContents(t, target, documentStandard, "# Project document rules\n")
}
