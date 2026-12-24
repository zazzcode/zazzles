package analysispacks

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// registeredQuestionVersions are the question versions the scanner sends:
// the family protocols and the protocols chosen per record.
var registeredQuestionVersions = []string{
	OpenCallProtocol,
	AccountProtocol, AuthorizationProtocol, ParticipationAuthorizationProtocol, ResponseDisclosureProtocol,
	CodeProtocol, CommandProtocol, ConfigurationProtocol, DirectoryDisclosureProtocol, DeserializationProtocol,
	DocumentOperationProtocol, ExposureProtocol, RenderedDocumentProtocol, LoggingProtocol, ConfiguredLoggingProtocol,
	MassAssignmentProtocol, MassAssignmentProtocolV2, NoSQLProtocol, PathProtocol, PollutionProtocol, RedirectProtocol,
	SQLProtocol, SQLTextOperationProtocol, SSRFProtocol, UploadProtocol, ValidationProtocol, XSSProtocol,
}

// TestAnswerMeaningsComplete: every registered question version, every
// question it sends and every answer of that question has text, and the
// catalog holds no other version.
func TestAnswerMeaningsComplete(t *testing.T) {
	catalog, err := AnswerMeanings()
	if err != nil {
		t.Fatal(err)
	}
	defs, err := QuestionDefinitions()
	if err != nil {
		t.Fatal(err)
	}
	want := slices.Sorted(slices.Values(registeredQuestionVersions))
	if got := slices.Sorted(maps.Keys(catalog)); !slices.Equal(got, want) {
		t.Fatalf("catalog versions %v, want %v", got, want)
	}
	answers := 0
	for _, version := range want {
		if !slices.Equal(slices.Sorted(maps.Keys(catalog[version])), slices.Sorted(maps.Keys(defs[version]))) {
			t.Errorf("%s: catalog questions differ from the definitions", version)
		}
		for question, def := range defs[version] {
			m := catalog[version][question]
			if strings.TrimSpace(m.Asks) == "" {
				t.Errorf("%s %s: no question text", version, question)
			}
			if len(def.Choices) == 0 || len(m.Answers) != len(def.Choices) {
				t.Errorf("%s %s: %d answers for %d choices", version, question, len(m.Answers), len(def.Choices))
			}
			for _, c := range def.Choices {
				answers++
				if strings.TrimSpace(m.Answers[c["value"]]) == "" {
					t.Errorf("%s %s %s: no meaning", version, question, c["value"])
				}
			}
		}
	}
	repeats := 0
	for _, questions := range defs {
		for _, def := range questions {
			for _, c := range def.Choices {
				if onlyRepeatsName(c["value"], c["description"]) {
					repeats++
				}
			}
		}
	}
	t.Logf("%d versions, %d answers, %d descriptions that only repeat their name", len(want), answers, repeats)
}

// meaningForbidden are words that would read as permission to drop an item.
// "Close" is forbidden for an item or finding; a control can close a route.
var meaningForbidden = regexp.MustCompile(`(?i)\b(safe|false alarm|false positive|skip|skipped|ignore|ignored|no action|(close[sd]?|closing) (an|the|this|that) (item|finding)|(may|can) be closed)\b`)

// meaningNameWords are languages, frameworks, packages, drivers and sample
// applications. A written text states the definition, so it names none.
var meaningNameWords = append(slices.Clone(strategyNameWords), "juice", "nodegoat", "dvwa", "threatbyte", "vuln-nextjs", "vulnerable-node", "angular", "multer", "morgan", "jquery")

// TestAnswerMeaningsWellFormed: no meaning only repeats its answer's name,
// written texts name no language, framework, package, driver or sample, no
// text reads as permission to drop an item, and every question is short.
func TestAnswerMeaningsWellFormed(t *testing.T) {
	catalog, err := AnswerMeanings()
	if err != nil {
		t.Fatal(err)
	}
	note, ok := strings.CutSuffix(AnswerMeaningsNote, " and it never closes an item.")
	if word := meaningForbidden.FindString(note); !ok || word != "" {
		t.Errorf("note %q must end by saying it never closes an item and say nothing else of the kind", AnswerMeaningsNote)
	}
	for version, questions := range catalog {
		for question, m := range questions {
			if !strings.HasSuffix(m.Asks, "?") || len(m.Asks) > 160 {
				t.Errorf("%s %s: question text %q is not one short question", version, question, m.Asks)
			}
			if word := meaningForbidden.FindString(m.Asks); word != "" {
				t.Errorf("%s %s: question text says %q", version, question, word)
			}
			for answer, text := range m.Answers {
				if onlyRepeatsName(answer, text) {
					t.Errorf("%s %s %s: meaning %q only repeats the name", version, question, answer, text)
				}
				if word := meaningForbidden.FindString(text); word != "" {
					t.Errorf("%s %s %s: meaning says %q", version, question, answer, word)
				}
			}
		}
	}
	written := slices.Collect(maps.Values(writtenAnswerMeanings))
	written = append(written, slices.Collect(maps.Values(writtenQuestionAsks))...)
	for _, text := range written {
		lower := strings.ToLower(text)
		for _, word := range meaningNameWords {
			if regexp.MustCompile(`\b` + regexp.QuoteMeta(word) + `\b`).MatchString(lower) {
				t.Errorf("written text names %q: %q", word, text)
			}
		}
	}
	// Every written entry is used, so none can drift from its definition unseen.
	defs, err := QuestionDefinitions()
	if err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{}
	for version, questions := range defs {
		for question, def := range questions {
			used[writtenKey(writtenQuestionAsks, version, question)] = true
			for _, c := range def.Choices {
				used[writtenKey(writtenAnswerMeanings, version, question, c["value"])] = true
			}
			if _, ok := generalFormQuestions[version+" "+question]; ok {
				used["general "+version+" "+question] = true
			}
		}
	}
	for key := range writtenQuestionAsks {
		if !used[key] {
			t.Errorf("written question %q is never used", key)
		}
	}
	for key := range writtenAnswerMeanings {
		if !used[key] {
			t.Errorf("written meaning %q is never used", key)
		}
	}
	for key, reason := range generalFormQuestions {
		if !used["general "+key] || reason == "" {
			t.Errorf("general form %q is not a registered question or has no reason", key)
		}
	}
}

// TestOnlyRepeatsName holds the repeat rule to its cases.
func TestOnlyRepeatsName(t *testing.T) {
	for _, tc := range []struct {
		answer, text string
		repeats      bool
	}{
		{"vulnerable", "vulnerable", true},
		{"not_present", "not present", true},
		{"html_text", "html text", true},
		{"whole_program", "whole_program: establish this from the supplied source, verified operand and independent paths; unknown when necessary evidence is absent.", true},
		{"none", "none", true},
		{"none", "No guard is recorded on the operation.", false},
		{"yes", "The fact asked about by this question is established by the supplied evidence.", false},
	} {
		if got := onlyRepeatsName(tc.answer, tc.text); got != tc.repeats {
			t.Errorf("%s %q: repeats = %v, want %v", tc.answer, tc.text, got, tc.repeats)
		}
	}
}

// TestUnknownMeaningIsNull: an unknown version, question or answer has no
// meaning and never borrows a similar one.
func TestUnknownMeaningIsNull(t *testing.T) {
	if _, ok := AnswerMeaning(SQLProtocol, "injection_protection", "vulnerable"); !ok {
		t.Fatal("known answer has no meaning")
	}
	for _, key := range [][3]string{
		{"sql-components-v3", "injection_protection", "vulnerable"},
		{SQLProtocol, "injection", "vulnerable"},
		{SQLProtocol, "injection_protection", "vulnerable_now"},
		{"", "", ""},
	} {
		if text, ok := AnswerMeaning(key[0], key[1], key[2]); ok || text != "" {
			t.Errorf("%v: got %q", key, text)
		}
	}
}

// TestWrittenTextsReviewed: each question's display text was read against
// the definition the scanner sends. reviewedDefinitions pins a digest of
// that definition by hand; a changed instruction or choice, or a new
// version, fails here until a person rereads the question's asks text and
// written meanings and pins the new digest. No -update flag writes it.
func TestWrittenTextsReviewed(t *testing.T) {
	defs, err := QuestionDefinitions()
	if err != nil {
		t.Fatal(err)
	}
	base := defs[SQLProtocol]["injection_protection"]
	edited := QuestionDefinition{Instructions: base.Instructions + " ", Choices: base.Choices}
	redefined := QuestionDefinition{Instructions: base.Instructions, Choices: slices.Clone(base.Choices)}
	redefined.Choices[0] = map[string]string{"value": base.Choices[0]["value"], "description": "changed"}
	if definitionDigest(edited) == definitionDigest(base) || definitionDigest(redefined) == definitionDigest(base) {
		t.Fatal("the digest misses a changed instruction or choice description")
	}
	var stale []string
	seen := map[string]bool{}
	for _, version := range slices.Sorted(maps.Keys(defs)) {
		for _, question := range slices.Sorted(maps.Keys(defs[version])) {
			key := version + " " + question
			seen[key] = true
			if got := definitionDigest(defs[version][question]); reviewedDefinitions[key] != got {
				stale = append(stale, fmt.Sprintf("%q: %q,", key, got))
			}
		}
	}
	for key := range reviewedDefinitions {
		if !seen[key] {
			t.Errorf("reviewedDefinitions pins %q, which the scanner no longer sends", key)
		}
	}
	if len(stale) > 0 {
		t.Errorf("these definitions changed or are new. Reread each question's asks text and written meanings in answer_meaning_texts.go against the definition, then pin:\n%s", strings.Join(stale, "\n"))
	}
}
