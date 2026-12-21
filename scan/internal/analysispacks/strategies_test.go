package analysispacks

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// strategyNameWords are names of languages, frameworks, packages and drivers.
// A strategy states a pattern once, so no catalog text names one.
var strategyNameWords = []string{"javascript", "typescript", "python", "php", "node", "express", "next.js", "nextjs", "flask", "django",
	"symfony", "laravel", "mongo", "mongoose", "sequelize", "mysql", "postgres", "sqlite", "redis", "lodash", "react", "twig", "jinja", "ejs"}

// registeredChoices returns, per kind, every question of a protocol that the
// scanner can choose for a record of that kind, with its closed choices.
func registeredChoices(t *testing.T) map[string]map[string][]string {
	t.Helper()
	out := map[string]map[string][]string{}
	add := func(kind, question string, choices []map[string]string) {
		if out[kind] == nil {
			out[kind] = map[string][]string{}
		}
		for _, c := range choices {
			if !slices.Contains(out[kind][question], c["value"]) {
				out[kind][question] = append(out[kind][question], c["value"])
			}
		}
	}
	if embedded == nil {
		t.Fatal(embeddedErr)
	}
	for _, f := range Families() {
		if f.ObservationOnly {
			continue
		}
		questions, choices, err := embedded.claimQuestions(&f)
		if err != nil {
			t.Fatal(err)
		}
		for _, kind := range f.Kinds {
			for _, q := range questions {
				if f.KindQuestions != nil && !slices.Contains(f.KindQuestions[kind], q.Name) {
					continue
				}
				add(kind, q.Name, choices[q.Name])
			}
		}
	}
	// Protocols chosen per record, beside the family protocols.
	for _, q := range DocumentOperationQuestions() {
		add("nosql_query_candidate", q.Name, DocumentOperationChoices(q.Name))
	}
	for _, q := range SQLTextOperationQuestions() {
		add("sql_query_candidate", q.Name, SQLTextOperationChoices(q.Name))
	}
	for _, q := range ConfiguredLoggingQuestions() {
		add("log_sink_candidate", q.Name, ConfiguredLoggingChoices(q.Name))
	}
	add(analysis.AuthorizationKind, ParticipationAuthorizationQuestion().Name, ParticipationAuthorizationChoices())
	for _, q := range MassAssignmentQuestionsV2() {
		add(analysis.MassAssignmentKind, q.Name, MassAssignmentChoices(q.Name))
	}
	return out
}

// TestStrategyCatalogWellFormed is AC-3: every kind, question and answer of a
// selector is registered, orders are unique within a kind, and no catalog text
// names a language, framework, package or driver.
func TestStrategyCatalogWellFormed(t *testing.T) {
	registered := registeredChoices(t)
	catalog := Strategies()
	used := map[string]bool{}
	for i, s := range catalog {
		if i > 0 && catalog[i-1].ID >= s.ID {
			t.Errorf("IDs not sorted and unique at %s", s.ID)
		}
		if !analysis.ValidStrategyID(s.ID) {
			t.Errorf("%s: invalid ID", s.ID)
		}
		if s.Title == "" || len(s.Title) > 60 || strings.HasSuffix(s.Title, ".") || strings.ToUpper(s.Title[:1]) != s.Title[:1] {
			t.Errorf("%s: title %q must be a short imperative without a period", s.ID, s.Title)
		}
		if strings.Count(s.Pattern, ".") != 1 || !strings.HasSuffix(s.Pattern, ".") {
			t.Errorf("%s: pattern %q must be one sentence", s.ID, s.Pattern)
		}
		for _, text := range []string{s.ID, s.Title, s.Pattern} {
			words := strings.FieldsFunc(strings.ToLower(strings.TrimSuffix(text, ".")), func(r rune) bool { return r == ' ' || r == '-' || r == ',' || r == '\'' })
			for _, word := range strategyNameWords {
				if slices.Contains(words, word) {
					t.Errorf("%s: %q names %q", s.ID, text, word)
				}
			}
		}
	}
	// "request" is true of every record only where the kind is defined by a
	// request: a request field, or an ordinary caller's request. Elsewhere a
	// value can also come from storage or a file.
	requestWords := map[string]string{
		"enforce-the-field-policy":    "a validation record is a request field by definition",
		"limit-records-to-the-caller": "the caller acts through an ordinary request",
		"restrict-destination":        "the title names outbound requests, not their origin",
	}
	for _, s := range catalog {
		if strings.Contains(strings.ToLower(s.Title+" "+s.Pattern), "request") && requestWords[s.ID] == "" {
			t.Errorf("%s: names the request, which is not true of every record that gets it", s.ID)
		}
	}
	orders := map[string]map[int]bool{}
	strategiesOf := map[string]map[string]bool{}
	for _, s := range StrategySelectors() {
		name := s.Kind + "/" + s.Strategy
		if _, ok := StrategyByID(s.Strategy); !ok {
			t.Errorf("%s: strategy not in the catalog", name)
		}
		used[s.Strategy] = true
		questions, ok := registered[s.Kind]
		if !ok {
			t.Errorf("%s: kind is not registered with a protocol", name)
			continue
		}
		if orders[s.Kind] == nil {
			orders[s.Kind], strategiesOf[s.Kind] = map[int]bool{}, map[string]bool{}
		}
		if orders[s.Kind][s.Order] {
			t.Errorf("%s: order %d is not unique", name, s.Order)
		}
		orders[s.Kind][s.Order] = true
		strategiesOf[s.Kind][s.Strategy] = true
		if len(s.Answers) == 0 && s.Code == "" {
			t.Errorf("%s: a selector names an answer or a code", name)
		}
		for q, values := range s.Answers {
			if len(values) == 0 {
				t.Errorf("%s: %s lists no values", name, q)
			}
			for _, v := range values {
				if !slices.Contains(questions[q], v) {
					t.Errorf("%s: %s=%s is not a registered choice", name, q, v)
				}
			}
		}
		for _, q := range s.Absent {
			if _, ok := questions[q]; !ok {
				t.Errorf("%s: absent question %s is not registered", name, q)
			}
		}
		if s.Code != "" && !slices.Contains(scanmeaning.ClosedStrategyCodes(), s.Code) {
			t.Errorf("%s: code %s is not closed", name, s.Code)
		}
	}
	for _, s := range catalog {
		if !used[s.ID] {
			t.Errorf("%s: no selector names it", s.ID)
		}
	}
	// The kind defaults are held beside the table: scanmeaning's
	// TestStrategyTable. Here each must be a strategy of the catalog.
	for kind := range strategiesOf {
		if _, ok := StrategyByID(KindDefaultStrategy(kind)); !ok {
			t.Errorf("%s: its default is not in the catalog", kind)
		}
	}
	for _, kind := range []string{"outbound_http_candidate", "xss_data_candidate", "account_creation_candidate"} {
		if KindDefaultStrategy(kind) != "" {
			t.Errorf("%s is an observation with no repair pattern", kind)
		}
	}
}
