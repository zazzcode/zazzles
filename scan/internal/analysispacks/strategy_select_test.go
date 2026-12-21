package analysispacks_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

const strategyCatalogFile = "../../../agent/internal/codescan/strategies.json"

type strategyWant struct {
	primary, basis string
	also           []string
	matched        map[string]string
}

func checkStrategy(t *testing.T, name string, got analysis.StrategyChoice, want strategyWant) {
	t.Helper()
	if got.Primary == nil || *got.Primary != want.primary || got.Basis == nil || *got.Basis != want.basis || got.Reason != nil {
		t.Errorf("%s: primary/basis = %v/%v reason %v, want %s/%s", name, deref(got.Primary), deref(got.Basis), deref(got.Reason), want.primary, want.basis)
	}
	if want.also == nil {
		want.also = []string{}
	}
	if !slices.Equal(got.Also, want.also) {
		t.Errorf("%s: also = %v, want %v", name, got.Also, want.also)
	}
	if want.matched == nil {
		want.matched = map[string]string{}
	}
	if !maps.Equal(got.Matched, want.matched) {
		t.Errorf("%s: matched = %v, want %v", name, got.Matched, want.matched)
	}
}

func deref(s *string) string {
	if s == nil {
		return "<null>"
	}
	return *s
}

// TestSelectStrategy is AC-4 with TestSelectorsMatchSpecification, which
// holds every row of section 4.2 to a literal copy: the selection rules of
// 4.3, a name finding without bind-values and a contract SQL finding that
// names both strategies.
func TestSelectStrategy(t *testing.T) {
	confirmed := "confirmed_vulnerability"
	for _, tt := range []struct {
		name string
		in   analysispacks.StrategyInput
		want strategyWant
	}{
		{"document operator", analysispacks.StrategyInput{Kind: "nosql_query_candidate", Status: confirmed,
			Answers: map[string]string{"operation": "database_query", "request_control": "operator", "injection_protection": "vulnerable"}},
			strategyWant{"build-structure-in-code", "answer", nil, map[string]string{"request_control": "operator"}}},
		{"interpolated $where text beside an injection answer", analysispacks.StrategyInput{Kind: "nosql_query_candidate", Status: confirmed,
			Answers: map[string]string{"injection_protection": "vulnerable"}, Codes: []string{analysispacks.CodeInterpolatedQueryText}},
			strategyWant{"remove-dynamic-code", "fact", []string{"build-structure-in-code"}, nil}},
		{"name finding never gets bind-values", analysispacks.StrategyInput{Kind: "sql_query_candidate", Status: confirmed,
			Answers: map[string]string{"operation": "runs_sql", "request_control": "name", "injection_protection": "vulnerable"}},
			strategyWant{"map-names-to-a-list", "answer", nil, map[string]string{"request_control": "name"}}},
		{"contract SQL names both", analysispacks.StrategyInput{Kind: "sql_query_candidate", Status: confirmed,
			Answers: map[string]string{"validation": "insufficient", "protection": "insufficient", "injection_protection": "vulnerable"}},
			strategyWant{"bind-values", "answer", []string{"map-names-to-a-list"}, map[string]string{"injection_protection": "vulnerable"}}},
		{"credential response first", analysispacks.StrategyInput{Kind: analysis.AuthorizationKind, Status: confirmed,
			Answers: map[string]string{"access_adequacy": "inadequate"}, Codes: []string{analysispacks.CodeDataExposure, analysispacks.CodeResponseFields}},
			strategyWant{"keep-secrets-out-of-output", "fact", []string{"limit-records-to-the-caller"}, nil}},
		{"confirmed census read limits records first", analysispacks.StrategyInput{Kind: analysis.AuthorizationKind, Status: confirmed,
			Answers: map[string]string{"access_adequacy": "inadequate"}, Codes: []string{analysispacks.CodeDataExposure}},
			strategyWant{"limit-records-to-the-caller", "answer", []string{"keep-secrets-out-of-output"}, map[string]string{"access_adequacy": "inadequate"}}},
		{"review census read", analysispacks.StrategyInput{Kind: analysis.AuthorizationKind, Status: "needs_evidence",
			Answers: map[string]string{"access_adequacy": "unknown"}, Codes: []string{analysispacks.CodeDataExposure}},
			strategyWant{"keep-secrets-out-of-output", "fact", nil, nil}},
		{"unknown matches nothing: kind default", analysispacks.StrategyInput{Kind: "open_redirect_candidate", Status: "poor_practice",
			Answers: map[string]string{"destination_control": "unknown", "destination_restriction": "prefix_or_substring"}},
			strategyWant{"restrict-destination", "kind", nil, nil}},
		{"cannot_tell matches nothing", analysispacks.StrategyInput{Kind: "nosql_query_candidate", Status: "needs_evidence",
			Answers: map[string]string{"operation": "cannot_tell", "request_control": "cannot_tell", "injection_protection": "unknown"}},
			strategyWant{"build-structure-in-code", "kind", nil, nil}},
		{"missing answers on a review record", analysispacks.StrategyInput{Kind: "xss_candidate", Status: "needs_review"},
			strategyWant{"encode-for-the-output", "kind", nil, nil}},
		{"practice rule with a matching answer", analysispacks.StrategyInput{Kind: "nosql_query_candidate", Status: "poor_practice", PracticeRule: true,
			Answers: map[string]string{"request_control": "expression_text"}, Codes: []string{analysispacks.CodeInterpolatedQueryText}},
			strategyWant{"remove-dynamic-code", "practice_rule", nil, map[string]string{"request_control": "expression_text"}}},
		{"also lists at most two, never the primary or a repeat", analysispacks.StrategyInput{Kind: "command_execution_candidate", Status: confirmed,
			Answers: map[string]string{"shell_syntax_protection": "vulnerable", "executable_control": "unsafe", "argument_control": "unsafe"}},
			strategyWant{"constrain-the-process-call", "answer", nil, map[string]string{"shell_syntax_protection": "vulnerable"}}},
	} {
		checkStrategy(t, tt.name, analysispacks.SelectStrategy(tt.in), tt.want)
	}
	t.Run("status", func(t *testing.T) {
		for status, established := range map[string]bool{confirmed: true, "poor_practice": true, "needs_review": false, "needs_evidence": false, "supported_potential": false} {
			got := analysispacks.SelectStrategy(analysispacks.StrategyInput{Kind: "path_traversal_candidate", Status: status, Answers: map[string]string{"path_traversal": "vulnerable"}})
			if got.Primary == nil || *got.Primary != "contain-file-paths" || got.Established != established {
				t.Errorf("%s: %+v", status, got)
			}
		}
		for _, status := range []string{"protected_for_claim", "not_applicable"} {
			// The status is checked before the kind.
			for _, kind := range []string{"path_traversal_candidate", "outbound_http_candidate"} {
				got := analysispacks.SelectStrategy(analysispacks.StrategyInput{Kind: kind, Status: status, Answers: map[string]string{"path_traversal": "vulnerable"}})
				if got.Primary != nil || deref(got.Reason) != analysis.StrategyNoRepairForStatus || got.Established || got.Basis != nil || len(got.Also)+len(got.Matched) != 0 {
					t.Errorf("%s %s: %+v", kind, status, got)
				}
			}
		}
		for _, kind := range []string{"outbound_http_candidate", "xss_data_candidate", "account_creation_candidate", "unregistered_candidate"} {
			got := analysispacks.SelectStrategy(analysispacks.StrategyInput{Kind: kind, Status: "needs_review"})
			if got.Primary != nil || deref(got.Reason) != analysis.StrategyNoStrategyForKind {
				t.Errorf("%s: %+v", kind, got)
			}
		}
	})
	t.Run("pure", func(t *testing.T) {
		in := analysispacks.StrategyInput{Kind: "sql_query_candidate", Status: confirmed, Answers: map[string]string{"injection_protection": "vulnerable"}}
		first, second := analysispacks.SelectStrategy(in), analysispacks.SelectStrategy(in)
		a, _ := json.Marshal(first)
		b, _ := json.Marshal(second)
		if !bytes.Equal(a, b) || in.Answers["injection_protection"] != "vulnerable" || len(in.Answers) != 1 {
			t.Errorf("selection is not pure: %s / %s / %v", a, b, in.Answers)
		}
	})
	t.Run("every choice validates", func(t *testing.T) {
		got := analysispacks.SelectStrategy(analysispacks.StrategyInput{Kind: "sql_query_candidate", Status: confirmed, Answers: map[string]string{"injection_protection": "vulnerable"}})
		if err := analysis.ValidateStrategy(&got, analysis.CandidateUse{Kind: "sql_query_candidate", Assessment: analysis.Assessment{Status: "completed", FindingStatus: confirmed, Answers: map[string]string{"injection_protection": "vulnerable"}}}, confirmed); err != nil {
			t.Error(err)
		}
	})
}

// TestWriterUsesTheSharedSelection: the writer selects with the table of
// scanmeaning, which both saved-report readers check a saved choice against.
// For the input of every row and every kind default the writer's primary,
// also, basis and matched are the shared selection's; a practice rule changes
// the basis and nothing else.
func TestWriterUsesTheSharedSelection(t *testing.T) {
	type input struct {
		kind    string
		answers map[string]string
		codes   []string
	}
	var inputs []input
	kinds := map[string]bool{}
	for _, row := range scanmeaning.StrategySelectors() {
		in := input{kind: row.Kind, answers: map[string]string{}}
		for q, values := range row.Answers {
			in.answers[q] = values[0]
		}
		if row.Code != "" {
			in.codes = []string{row.Code}
		}
		inputs = append(inputs, in)
		if !kinds[row.Kind] {
			kinds[row.Kind] = true
			inputs = append(inputs, input{kind: row.Kind}, input{kind: row.Kind, answers: in.answers, codes: scanmeaning.ClosedStrategyCodes()})
		}
	}
	if len(kinds) != 21 || len(inputs) != 35+2*21 {
		t.Fatalf("%d kinds and %d inputs", len(kinds), len(inputs))
	}
	for _, in := range inputs {
		want, ok := scanmeaning.SelectStrategy(in.kind, in.answers, in.codes)
		if !ok {
			t.Fatalf("%s: no shared selection", in.kind)
		}
		for _, rule := range []bool{false, true} {
			basis := want.Basis
			if rule {
				basis = "practice_rule"
			}
			got := analysispacks.SelectStrategy(analysispacks.StrategyInput{Kind: in.kind, Status: "poor_practice", Answers: in.answers, Codes: in.codes, PracticeRule: rule})
			checkStrategy(t, fmt.Sprintf("%s %v %v, rule %v", in.kind, in.answers, in.codes, rule), got, strategyWant{want.Primary, basis, want.Also, want.Matched})
		}
	}
	if _, ok := scanmeaning.SelectStrategy("outbound_http_candidate", nil, nil); ok {
		t.Error("an observation kind has a shared selection")
	}
}

// TestStrategyCatalogFiles is AC-7 of the strategy index and AC-1 of the
// strategy cards: the Agent's embedded strategies.json and the installed card
// index equal the Go catalog, and every catalog ID has exactly one card under
// its title. -update rewrites both generated files.
func TestStrategyCatalogFiles(t *testing.T) {
	want, err := json.MarshalIndent(analysispacks.Strategies(), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	want = append(want, '\n')
	files := map[string][]byte{strategyCatalogFile: want, strategyCardDir + "index.md": strategyIndex()}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if *updateDocs {
			if err := os.WriteFile(name, files[name], 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		got, err := os.ReadFile(name)
		if err != nil || !bytes.Equal(got, files[name]) {
			t.Errorf("%s differs from the Go catalog; run go test ./scan/internal/analysispacks -run TestStrategyCatalogFiles -update", name)
		}
	}
	entries, err := os.ReadDir(strategyCardDir)
	if err != nil {
		t.Fatal(err)
	}
	cards := map[string]bool{}
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".md")
		if !ok || e.Name() == "index.md" || strings.HasPrefix(e.Name(), "data-layers-") {
			continue
		}
		cards[id] = true
		s, known := analysispacks.StrategyByID(id)
		if !known {
			t.Errorf("card %s has no catalog entry", e.Name())
			continue
		}
		body, err := os.ReadFile(strategyCardDir + e.Name())
		if err != nil || !bytes.HasPrefix(body, []byte("# "+s.Title+"\n")) {
			t.Errorf("card %s does not open with the catalog title %q", e.Name(), s.Title)
		}
	}
	for _, s := range analysispacks.Strategies() {
		if !cards[s.ID] {
			t.Errorf("strategy %s has no card", s.ID)
		}
	}
}

const strategyCardDir = "../../../agent/assets/remediate/references/strategies/"

// strategyIndex renders the installed card index from the catalog: each
// strategy's ID, title and pattern, and the kinds and answers that select it.
func strategyIndex() []byte {
	var b strings.Builder
	b.WriteString(`# Strategy cards

[Code Scan handoff](../sources.md) · [Shared code](../shared-code.md)

A Code Scan packet names the card of each item in ` + "`finding.strategy.cards`" + `: open the card of the primary
strategy, and an ` + "`also`" + ` card only when the item needs it. An item without a strategy or card path: read what the
request controls in the code and match it to a pattern below. When none fits, record that and the reason. A strategy is
the pattern to check, not proof of a weakness. This page is generated from the scanner's catalog.

Data layers, for the cards that touch a store: [JavaScript and TypeScript](data-layers-javascript.md),
[Python](data-layers-python.md), [PHP](data-layers-php.md).
`)
	byStrategy := map[string][]string{}
	for _, sel := range analysispacks.StrategySelectors() {
		byStrategy[sel.Strategy] = append(byStrategy[sel.Strategy], "`"+sel.Kind+"`: "+selectorCondition(sel))
	}
	kinds := map[string]bool{}
	for _, sel := range analysispacks.StrategySelectors() {
		kinds[sel.Kind] = true
	}
	for _, kind := range slices.Sorted(maps.Keys(kinds)) {
		id := analysispacks.KindDefaultStrategy(kind)
		byStrategy[id] = append(byStrategy[id], "`"+kind+"`: when no other row of the kind matches")
	}
	for _, s := range analysispacks.Strategies() {
		fmt.Fprintf(&b, "\n## %s\n\n[`%s`](%s.md). %s\n\nSelected by:\n\n", s.Title, s.ID, s.ID, s.Pattern)
		for _, row := range byStrategy[s.ID] {
			b.WriteString("- " + row + "\n")
		}
	}
	return []byte(b.String())
}

func selectorCondition(sel analysispacks.Selector) string {
	var parts []string
	for _, q := range slices.Sorted(maps.Keys(sel.Answers)) {
		values := make([]string, len(sel.Answers[q]))
		for i, v := range sel.Answers[q] {
			values[i] = "`" + v + "`"
		}
		parts = append(parts, "`"+q+"` is "+strings.Join(values, " or "))
	}
	for _, q := range sel.Absent {
		parts = append(parts, "no `"+q+"` answer")
	}
	if sel.Code != "" {
		parts = append(parts, "code `"+sel.Code+"`")
	}
	return strings.Join(parts, ", ")
}

// TestWriterAsksTheStatusOwner: the writer gives a record a strategy exactly
// when its final status still asks for work, as scanmeaning says and as both
// readers check. It has no list of statuses of its own, so a new active
// status is never written as no_repair_for_status. A status outside the list
// gets no strategy.
func TestWriterAsksTheStatusOwner(t *testing.T) {
	statuses := scanmeaning.FinalStatuses()
	if len(statuses) < 8 {
		t.Fatalf("%d final statuses", len(statuses))
	}
	for _, status := range append(statuses, "a_status_of_no_build", "") {
		outcome, _, known := scanmeaning.FinalStatus(status)
		active := known && outcome.Active()
		c := analysispacks.SelectStrategy(analysispacks.StrategyInput{Kind: "log_sink_candidate", Status: status})
		noRepair := c.Reason != nil && *c.Reason == analysis.StrategyNoRepairForStatus
		if (c.Primary != nil) != active || noRepair == active {
			t.Errorf("%s: primary %v, reason %v, but the status is active: %v", status, deref(c.Primary), deref(c.Reason), active)
		}
		if known && analysis.StrategyNoRepair(status) != noRepair {
			t.Errorf("%s: the writer says no repair: %v, the reader: %v", status, noRepair, !noRepair)
		}
	}
}
