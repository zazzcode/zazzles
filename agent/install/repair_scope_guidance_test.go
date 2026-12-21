package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"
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
				"protected controls and comparable routes are ordinary project source",
				"answer keys, expected results and scanner evaluation stay off limits",
				"adds no work to the scan",
				"safe for the claim but a plain value reaches restricted data, applying the project's limit makes the item `repaired`; without clear evidence it is `needs_owner`",
				"`no_change` needs a \"no\" to this question")
			_, intro, _ := strings.Cut(body, "\n## Choose the repair\n")
			intro, _, _ = strings.Cut(intro, "\n- **")
			requirePhrases(t, "one disposition", normalizedGuide(intro),
				"every item, repair or triage, ends with one of the [triage dispositions](#triage-investigation-items): `repaired`, `no_change` or `needs_owner`")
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
				"build the allowed set from every value the project itself sends, stores, documents or handles in a sibling route",
				"keep all of it working", "a test for each distinct ordinary form",
				"operators, stages, field names and names of existing things follow the indexed database standard: a list held in code. never a blocklist",
				"do not demand a format the project never stated", "keep accepting ordinary input",
				"build the stored name from a fixed prefix or namespace that only this route writes, plus the caller's value limited to letters, digits and a few safe separators",
				"the prefix is required: filtering characters alone, or checking whether the name exists, still lets the caller name something the application uses later",
				"if the prefix changes what the route returns, return the value the caller sent, or set `needs_owner` when the project does not show which is expected",
				"take the narrowest set it does show. the disposition is `needs_owner`; state which inputs you now refuse")
			proof := normalizedGuide(guideSection(t, body, "### Prove the result"))
			requirePhrases(t, "proof", proof,
				"`no_change` is allowed on a bound repair item", "same proof as in triage",
				"pins the protection", "negative control", "citing the protective lines",
				"stays open until independent verification",
				"only for a poor-practice item or a value already converted, where no harmless input shows the weakness",
				"structural test that the dangerous construct is gone",
				"behavior test of the ordinary result is enough",
				"a confirmed vulnerability or a confirmed data exposure needs a behavior test that fails before")
			requirePhrases(t, "negative control", proof,
				"stash nothing", "leave saved copies alone", "copy the working file just before",
				"see the named test fail", "restore the working file from that copy", "record the result",
				"never restore from git while uncommitted work exists")
		})
	}
}

// The worked example of a model_answers row and the one sentence that reads
// it out, as normalizedGuide renders them. They are the only text in "Read the
// packet" that may hold digits; agent/cli validates the example against the
// packet schema's row definition.
const (
	modelAnswerExample = "```json { \"question\": \"request_control\", \"answer\": \"operator\", " +
		"\"meaning\": \"yes: a json object or array such as {\\\"$ne\\\": \\\"\\\"} arrives where a compared value is expected, " +
		"or the request supplies a top-level key or a whole filter, stage, pipeline or command.\", " +
		"\"probability\": 0.44, \"confidence\": 0.23, \"runner_up\": { \"answer\": \"data_only\", " +
		"\"meaning\": \"no: on every path each request value arrives only as a compared primitive value, an operand of $eq, " +
		"$in or $literal, a number, one complete literal, escaped or filtered text, or one of the alternatives the code lists.\", " +
		"\"probability\": 0.41 } } ```"
	modelAnswerReading = "read it as: the model answered `operator`, the provider reported 0.44 for that answer and 0.41 " +
		"for the next choice `data_only`, so it was a close call, and the provider's separate confidence figure was 0.23."
)

// Words that state an amount. A fraction or percent word fails anywhere in
// the packet guidance; a number word fails in a sentence or list item that names
// confidence or probability, so "one answer" and "one group" stay legal.
var (
	fractionWords = regexp.MustCompile(`\b(percent|per cent|percentage|half|halves|quarters?|thirds?|fourths?|fifths?|tenths?|hundredths?)\b`)
	numberWords   = regexp.MustCompile(`\b(zero|one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|thirteen|fourteen|fifteen|sixteen|seventeen|eighteen|nineteen|twenty|thirty|forty|fifty|sixty|seventy|eighty|ninety|hundred)\b`)
	scoreWords    = regexp.MustCompile(`\b(confidence|probability|probabilities|score|scores)\b`)
	sentenceEnd   = regexp.MustCompile(`[.;!?] | - `)
)

// packetReadingNumbers returns the first amount the packet guidance states
// outside the pinned example, or "" when there is none. An amount there reads
// as a threshold: any digit, any fraction or percent word, and any number word
// in a sentence that names confidence or probability. A missing example is
// reported the same way.
func packetReadingNumbers(section string) string {
	for _, pinned := range []string{modelAnswerExample, modelAnswerReading} {
		before, after, ok := strings.Cut(section, pinned)
		if !ok {
			return "missing pinned example: " + pinned
		}
		section = before + " " + after
	}
	if digit := strings.IndexFunc(section, unicode.IsDigit); digit >= 0 {
		return section[digit:]
	}
	if word := fractionWords.FindString(section); word != "" {
		return word
	}
	for _, sentence := range sentenceEnd.Split(section, -1) {
		if scoreWords.MatchString(sentence) && numberWords.MatchString(sentence) {
			return sentence
		}
	}
	return ""
}

// A threshold sentence anywhere in the packet guidance fails the guard, even
// next to the example, whether it uses digits or words; the unchanged example
// and ordinary counting prose pass.
func TestPacketReadingThresholdGuard(t *testing.T) {
	example := modelAnswerExample + " " + modelAnswerReading
	for _, tc := range []struct {
		name, section string
		fails         bool
	}{
		{"example only", "- **`model_answers`** shows what the model answered and how sure it was. " + example, false},
		{"counting prose", example + " each row is one answer. the rows show one group of paths.", false},
		{"threshold after the example", example + " skip an item when `confidence` is below 0.5.", true},
		{"threshold in a code span", "treat `confidence < 0.3` as safe. " + example, true},
		{"edited example", strings.Replace(example, "0.23.", "0.23; below 0.3 skip it.", 1), true},
		{"fraction word", example + " skip an item when confidence is below one half.", true},
		{"percent word", example + " rank an item down when confidence is under thirty percent.", true},
		{"number word", example + " close an item when its probability is under two in ten.", true},
	} {
		if got := packetReadingNumbers(normalizedGuide(tc.section)) != ""; got != tc.fails {
			t.Errorf("%s: guard fails = %v, want %v", tc.name, got, tc.fails)
		}
	}
}

// An implementer reads coverage holds, group and same_operation members and
// linked items without treating them as one repair, reads model_answers as a
// pointer for review that never decides an item, and knows how to read each
// row (spec 00 AC-7). Outside one pinned example the guidance states no
// amount, so no threshold can be read into it.
func TestInstallPacketReading(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		t.Run(dir, func(t *testing.T) {
			body := readFixture(t, target, dir+"/references/sources.md")
			requirePhrases(t, "packet", normalizedGuide(guideSection(t, body, "## Read the packet")),
				"`coverage_incomplete`", "record it", "operator's work", "the hold stays in force for verification",
				"`group`", "`same_operation`", "can need different repairs",
				"`linked`** items are independent claims on the same operation", "one handler",
				"depend on each other", "plan them together", "rerun every linked item's tests after each change")
			section := normalizedGuide(guideSection(t, body, "## Read the packet"))
			requirePhrases(t, "model answers", section,
				"**`model_answers`** shows what the model answered and how sure it was",
				"decide what to check first and how hard to look",
				"a low value does not make code safe and a high value does not prove a weakness",
				"never skip, close or rank down an item because of it",
				"when `status_from_assessment` is false, a scanner rule set the status and the answers did not")
			requirePhrases(t, "reading model answers", section,
				modelAnswerExample, modelAnswerReading,
				"**`probability`** against **`runner_up.probability`**: a small gap means a close call between those answers",
				"**`confidence`** is the provider's separate figure for how sure the model was. never compare it with the runner-up's probability",
				"**null** in a row's `probability`, `confidence` or `runner_up` means the provider did not report the value. it is not zero",
				"**an empty `model_answers`** means there is no model answer to show. it says nothing about whether the code is safe",
				"**`status_from_assessment: false`** means a scanner rule set the status. the answers did not",
				"**`model_answers_from`** with `path_group` means the rows show the answers for one group of paths, while the status covers every group",
				"check the other paths in the code yourself",
				"a row's `meaning` says what the model claimed by its answer, and `runner_up.meaning` what the next choice would have claimed",
				"`answer_meanings.questions`, under the item's `question_version` and the row's `question`, gives the question in one short sentence",
				"`general_form: true` means the scanner can add record-specific text to this question, such as a declared requirement; `asks` is its general form",
				"**a meaning is a claim, not proof.** it is the model's reading of the evidence it was sent and it never closes an item",
				"each item repeats this in `model_answers_note`, so it holds when you read one item on its own",
				"\"no: on every path\" is what the model answered, not a finding about the code",
				"**a null `meaning`**, or a question missing from `answer_meanings`, means this tool has no text for that version or answer",
				"read the answer from `finding.use_protection` and the cited code", "record an open question instead of guessing")
			if text := packetReadingNumbers(section); text != "" {
				t.Errorf("packet reading states an amount outside the example, which reads as a threshold: %q", text)
			}
			if strings.Index(body, "## Read the packet") > strings.Index(body, triageHeading) {
				t.Error("packet reading follows triage")
			}
		})
	}
}

// The document database standard is installed, routed and named from Choose
// the repair and from the query cards. Its rules agree with the scanner's
// MongoDB recommendation.
func TestInstallDocumentQueryStandard(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		body := readFixture(t, target, dir+"/references/sources.md")
		_, choose, ok := strings.Cut(body, "## Choose the repair")
		if !ok {
			t.Fatalf("%s: missing Choose the repair", dir)
		}
		choose, _, _ = strings.Cut(choose, "\n### ")
		requirePhrases(t, dir+" query route", normalizedGuide(choose), "`query-binding.md`", "`document-queries.md`")
		for card, starter := range map[string]string{"bind-values": "`query-binding.md`", "build-structure-in-code": "`document-queries.md`"} {
			requirePhrases(t, dir+" "+card, normalizedGuide(readFixture(t, target, dir+"/references/strategies/"+card+".md")), starter)
		}
	}
	if !strings.Contains(readFixture(t, target, standardsIndex), "file: document-queries.md") {
		t.Error("index omits document-queries.md")
	}
	standard := readFixture(t, target, documentStandard)
	requirePhrases(t, "opening rule", normalizedGuide(standard),
		"except through a choice the project lists in code or a new name built in code from a fixed prefix")
	_, names, _ := strings.Cut(guideSection(t, standard, "## Map names through an own-property lookup"), "\nNot desired:\n")
	requirePhrases(t, "unprefixed name", names, "Filtering alone still lets the caller name", `db.collection(String(req.body.name).replace(`)
	rules := []struct {
		heading string
		want    []string
		example []string
	}{
		{"## Check types before the query", []string{"every request value that ends up compared or stored must have the expected type",
			"a primitive wherever a primitive is expected, checked before the call", "in a query filter, `$eq` around the value has the same effect",
			"a filter passed to find, update or delete and a `$match` stage without `$expr` are query filters",
			"inside `$expr` or any other aggregation expression, `$eq` compares expressions and the value stays open"},
			[]string{`typeof req.body.status !== "string"`, `ownerId: user.id, status: req.body.status`}},
		{"## Build filters and updates from named fields", []string{"named request fields", "must not be the filter, the update, an update operator's operand or the document"},
			[]string{`typeof title !== "string" || typeof note !== "string"`, `{ $set: { title, note } }`}},
		{"## Apply fixed conditions last", []string{"outside every request-built part", "replace or widen"},
			[]string{`{ ...filterFromNamedFields(req.query), ownerId: user.id }`}},
		{"## Map names through an own-property lookup", []string{"field, sort, projection, collection or database name", "own-property lookup",
			"a new name the caller invents, such as an output collection, must start with a fixed prefix only this route writes",
			"letters, digits and a few safe separators"},
			[]string{`Object.hasOwn(sortFields, req.query.sort)`, `db.collection("report_" + String(req.body.name).replace(`}},
		{"## Keep values literal in expressions and update pipelines", []string{"string that begins with `$` is a field path",
			"an object is evaluated", "wrap the request value in `$literal` even after the type check",
			"a `$match` stage without `$expr` is a query filter", "`$literal` is an unknown operator in a filter",
			"only in `$set` and `$addfields` does a value checked to be a number or boolean need no wrapper",
			"in `$project` a number or boolean means include or exclude"},
			[]string{`typeof label !== "string"`, `{ $literal: label }`}},
		{"## Escape patterns or compare whole values", []string{"escape every regular-expression metacharacter", "compare the whole value"},
			[]string{`typeof req.query.q !== "string"`, `.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")`}},
		{"## Keep request text out of server-side JavaScript", []string{"`$where`", "`$function`", "`$accumulator`", "`mapreduce`"},
			[]string{`Number.isFinite(limit)`, `total: { $gt: limit }`}},
		{"## Allow only listed stages", []string{"stage built in code", "fixed `$match` first", "must not supply a stage, a pipeline"},
			[]string{`Object.hasOwn(steps, name)`, `[{ $match: { ownerId: user.id } }, ...chosen.map(`}},
		{"## Prove values are read as literals", []string{"project's own driver", "every accepted value is read as a literal",
			"another owner's records stay out", "each ordinary form", "mocked driver as a substitute"},
			[]string{`{ ownerId: "a", status: "$open" }, { ownerId: "b", status: "$open" }`, `status: { $ne: null }`, `toHaveLength(1)`}},
	}
	for _, rule := range rules {
		section := guideSection(t, standard, rule.heading)
		requirePhrases(t, rule.heading, normalizedGuide(section), rule.want...)
		_, desiredBlock, _ := strings.Cut(section, "\nDesired:\n")
		desiredBlock, _, _ = strings.Cut(desiredBlock, "\nNot desired:\n")
		requirePhrases(t, rule.heading+" desired example", desiredBlock, rule.example...)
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

// The standard's value and $literal sentences repeat the scanner's MongoDB
// recommendation, so the two cannot drift apart unnoticed.
func TestDocumentStandardMatchesScannerAdvice(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), filepath.Join("..", "..", "scan", "internal", "report", "answer_guidance.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var advice, expression string
	unquote := func(n ast.Node) string {
		lit, ok := n.(*ast.BasicLit)
		if !ok {
			t.Fatalf("%T is not a string literal", n)
		}
		text, err := strconv.Unquote(lit.Value)
		if err != nil {
			t.Fatal(err)
		}
		return text
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ValueSpec:
			if len(n.Names) == 1 && n.Names[0].Name == "documentValueAction" {
				advice = unquote(n.Values[0])
			}
		case *ast.KeyValueExpr:
			if key, ok := n.Key.(*ast.BasicLit); ok && key.Value == `"expression_text"` {
				for _, action := range n.Value.(*ast.CompositeLit).Elts {
					expression += unquote(action) + " "
				}
			}
		}
		return true
	})
	if advice == "" || expression == "" {
		t.Fatal("documentValueAction or the expression_text actions not found")
	}
	plain := func(text string) string { return normalizedGuide(strings.ReplaceAll(text, "`", "")) }
	standard := plain(readFixture(t, filepath.Join("..", ".."), "agent/install/standards/document-queries.md"))
	for _, shared := range []string{
		"every request value that ends up compared or stored must have the expected type, a primitive wherever a primitive is expected, checked before the call.",
		"in a query filter, $eq around the value has the same effect.",
		"inside an aggregation or update-pipeline expression",
		"in $literal even after the type check",
		"a string that begins with $ is a field path",
		"an object is evaluated",
	} {
		if !strings.Contains(plain(advice), shared) {
			t.Errorf("scanner advice no longer says %q", shared)
		}
		if !strings.Contains(standard, shared) {
			t.Errorf("standard does not say %q", shared)
		}
	}
	// The number-or-boolean exemption holds in the same stages on both sides.
	if !strings.Contains(plain(expression), "wrap the request value in $literal, or, in $set and $addfields, accept only a number or boolean") {
		t.Errorf("scanner expression action does not limit the exemption to $set and $addFields: %q", expression)
	}
	if !strings.Contains(standard, "only in $set and $addfields does a value checked to be a number or boolean need no wrapper") {
		t.Error("standard does not limit the exemption to $set and $addFields")
	}
}
