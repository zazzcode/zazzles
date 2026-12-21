package scanmeaning

import (
	"maps"
	"slices"
)

// The basis of a saved repair strategy: what selected it. A practice rule is
// named over the other three when a scanner rule, not the assessment, set a
// status that asks for a repair (StatusFromAssessment); the writer and each
// reader decide that on their own records.
const (
	StrategyBasisAnswer       = "answer"
	StrategyBasisFact         = "fact"
	StrategyBasisKind         = "kind"
	StrategyBasisPracticeRule = "practice_rule"
)

// The closed scanner codes. They tell repairs apart where the kind and the
// answers are the same; each is a fact already saved on the use.
const (
	StrategyCodeInterpolatedQueryText = "interpolated_query_text"
	StrategyCodeResponseFields        = "response_fields"
	StrategyCodeDataExposure          = "data_exposure"
)

// StrategyMaxAlso is the most strategies a choice lists beside the primary.
const StrategyMaxAlso = 2

// StrategySelector maps a finding kind and its saved answers to a strategy.
// It matches when the kind is equal, every named answer is one of the listed
// values, every question in Absent has no saved answer, and Code, when set,
// is one of the finding's codes. Orders are unique within a kind; lower is
// tried first.
type StrategySelector struct {
	Kind     string
	Order    int
	Answers  map[string][]string
	Absent   []string
	Code     string
	Strategy string
}

// StrategySelection is what the table selects for one record: the primary
// strategy, up to StrategyMaxAlso others, the basis (answer, fact or kind,
// never a practice rule) and the saved answers that the primary's selector
// names. Also and Matched are never nil.
type StrategySelection struct {
	Primary string
	Also    []string
	Basis   string
	Matched map[string]string
}

func one(question string, values ...string) map[string][]string {
	return map[string][]string{question: values}
}

// The selector table of the strategy-index specification, section 4.2. The
// writer selects with it and each saved-report reader checks the saved basis
// and matched answers against it, so the table has this one owner.
var selectors = []StrategySelector{
	{Kind: "nosql_query_candidate", Order: 10, Answers: one("request_control", "operator"), Strategy: "build-structure-in-code"},
	{Kind: "nosql_query_candidate", Order: 11, Answers: one("request_control", "expression_text"), Strategy: "remove-dynamic-code"},
	{Kind: "nosql_query_candidate", Order: 12, Answers: one("request_control", "pattern"), Strategy: "escape-or-compare-patterns"},
	{Kind: "nosql_query_candidate", Order: 13, Answers: one("request_control", "name"), Strategy: "map-names-to-a-list"},
	{Kind: "nosql_query_candidate", Order: 14, Answers: one("request_control", "written_fields"), Strategy: "copy-named-fields"},
	{Kind: "nosql_query_candidate", Order: 20, Code: StrategyCodeInterpolatedQueryText, Strategy: "remove-dynamic-code"},
	{Kind: "nosql_query_candidate", Order: 30, Answers: one("injection_protection", "vulnerable"), Absent: []string{"request_control"}, Strategy: "build-structure-in-code"},
	{Kind: "sql_query_candidate", Order: 10, Answers: one("request_control", "statement_text"), Strategy: "bind-values"},
	{Kind: "sql_query_candidate", Order: 11, Answers: one("request_control", "name"), Strategy: "map-names-to-a-list"},
	{Kind: "sql_query_candidate", Order: 20, Answers: one("injection_protection", "vulnerable"), Absent: []string{"request_control"}, Strategy: "bind-values"},
	{Kind: "sql_query_candidate", Order: 21, Answers: one("injection_protection", "vulnerable"), Absent: []string{"request_control"}, Strategy: "map-names-to-a-list"},
	{Kind: "code_execution_candidate", Order: 10, Answers: one("code_control", "whole_program", "inside_string_literal"), Strategy: "remove-dynamic-code"},
	{Kind: "template_injection_candidate", Order: 10, Answers: one("code_control", "whole_program", "inside_string_literal"), Strategy: "remove-dynamic-code"},
	{Kind: "command_execution_candidate", Order: 10, Answers: one("shell_syntax_protection", "vulnerable"), Strategy: "constrain-the-process-call"},
	{Kind: "command_execution_candidate", Order: 11, Answers: one("executable_control", "unsafe"), Strategy: "constrain-the-process-call"},
	{Kind: "command_execution_candidate", Order: 12, Answers: one("argument_control", "unsafe"), Strategy: "constrain-the-process-call"},
	{Kind: "path_traversal_candidate", Order: 10, Answers: one("path_traversal", "vulnerable"), Strategy: "contain-file-paths"},
	{Kind: "ssrf_candidate", Order: 10, Answers: one("destination_control", "full_url", "host"), Strategy: "restrict-destination"},
	{Kind: "open_redirect_candidate", Order: 10, Answers: one("destination_control", "full_url", "host", "path_only"), Strategy: "restrict-destination"},
	{Kind: "xss_candidate", Order: 10, Answers: one("xss_exposure", "vulnerable"), Strategy: "encode-for-the-output"},
	{Kind: "file_upload_candidate", Order: 10, Answers: one("execution_exposure", "served_executable"), Strategy: "restrict-stored-files"},
	{Kind: "authorization_candidate", Order: 10, Code: StrategyCodeResponseFields, Strategy: "keep-secrets-out-of-output"},
	{Kind: "authorization_candidate", Order: 20, Answers: one("access_adequacy", "inadequate"), Strategy: "limit-records-to-the-caller"},
	{Kind: "authorization_candidate", Order: 30, Code: StrategyCodeDataExposure, Strategy: "keep-secrets-out-of-output"},
	{Kind: "deserialization_candidate", Order: 10, Answers: one("deserialization_exposure", "vulnerable"), Strategy: "parse-plain-data"},
	{Kind: "prototype_write_candidate", Order: 10, Answers: one("prototype_key_control", "vulnerable"), Strategy: "guard-object-keys"},
	{Kind: "mass_assignment_candidate", Order: 10, Answers: one("key_control", "request_chosen"), Strategy: "copy-named-fields"},
	{Kind: "log_sink_candidate", Order: 10, Answers: one("log_exposure", "vulnerable"), Strategy: "keep-secrets-out-of-output"},
	{Kind: "info_exposure_candidate", Order: 10, Answers: one("exposure_output", "internal_state"), Strategy: "keep-secrets-out-of-output"},
	{Kind: "account_enumeration_candidate", Order: 10, Answers: one("existence_disclosure", "discloses"), Strategy: "hide-account-existence"},
	{Kind: "recovery_delivery_candidate", Order: 10, Answers: one("recipient_control", "request_controlled"), Strategy: "protect-account-recovery"},
	{Kind: "recovery_delivery_candidate", Order: 11, Answers: one("secret_quality", "weak"), Strategy: "protect-account-recovery"},
	{Kind: "password_hash_candidate", Order: 10, Answers: one("hash_strength", "fast_digest"), Strategy: "store-passwords-with-a-slow-hash"},
	{Kind: "configuration_candidate", Order: 10, Answers: one("weakness", "weakens"), Strategy: "secure-the-setting"},
	{Kind: "input_validation_candidate", Order: 10, Answers: one("validation", "insufficient"), Strategy: "enforce-the-field-policy"},
}

// Explicit kind defaults. A kind not listed here uses the one strategy of its
// selectors, which TestStrategyTable holds to exactly one.
var kindDefaults = map[string]string{
	"nosql_query_candidate":   "build-structure-in-code",
	"sql_query_candidate":     "bind-values",
	"authorization_candidate": "limit-records-to-the-caller",
}

// StrategySelectors returns a copy of the selector table in kind and order.
func StrategySelectors() []StrategySelector {
	out := make([]StrategySelector, 0, len(selectors))
	for _, s := range selectors {
		c := s
		c.Answers = map[string][]string{}
		for q, v := range s.Answers {
			c.Answers[q] = slices.Clone(v)
		}
		c.Absent = slices.Clone(s.Absent)
		out = append(out, c)
	}
	return out
}

// KindDefaultStrategy is the strategy a kind gets when no selector matches,
// or "" for a kind without a strategy.
func KindDefaultStrategy(kind string) string {
	if id, ok := kindDefaults[kind]; ok {
		return id
	}
	for _, s := range selectors {
		if s.Kind == kind {
			return s.Strategy
		}
	}
	return ""
}

// StrategyNamed reports a strategy that the table names: the strategy of a
// selector or a kind default. A saved-report reader holds such an ID to the
// selection, and accepts a well-formed ID that the table does not name,
// which a build with another table wrote.
func StrategyNamed(id string) bool {
	for _, s := range selectors {
		if s.Strategy == id {
			return true
		}
	}
	for _, named := range kindDefaults {
		if named == id {
			return true
		}
	}
	return false
}

// StrategyCodesFrom lists, sorted, the closed codes of a record from the
// three saved facts that set them: the gap of interpolated query text,
// response fields on the authorization record, and its data-exposure facet.
// Each caller reads the facts from its own records.
func StrategyCodesFrom(interpolatedQueryText, responseFields, dataExposureFacet bool) []string {
	codes := []string{}
	if dataExposureFacet {
		codes = append(codes, StrategyCodeDataExposure)
	}
	if interpolatedQueryText {
		codes = append(codes, StrategyCodeInterpolatedQueryText)
	}
	if responseFields {
		codes = append(codes, StrategyCodeResponseFields)
	}
	return codes
}

// ClosedStrategyCodes is the closed list of the codes, sorted.
func ClosedStrategyCodes() []string { return StrategyCodesFrom(true, true, true) }

func (s StrategySelector) matches(kind string, answers map[string]string, codes []string) bool {
	if s.Kind != kind || s.Code != "" && !slices.Contains(codes, s.Code) {
		return false
	}
	for q, values := range s.Answers {
		if !slices.Contains(values, answers[q]) {
			return false
		}
	}
	for _, q := range s.Absent {
		if answers[q] != "" {
			return false
		}
	}
	return true
}

// SelectStrategy is the selection of the strategy-index specification,
// section 4.3, without the status and without the practice rule: the
// matching selector of the lowest order is primary, the strategies of the
// other matching selectors follow in order, and a kind whose selectors match
// nothing gets its default. answers are those of a completed assessment,
// else empty; unknown, cannot_tell and missing answers match nothing. ok is
// false for a kind without a strategy. It is a pure function of its input
// and the table.
func SelectStrategy(kind string, answers map[string]string, codes []string) (s StrategySelection, ok bool) {
	fallback := KindDefaultStrategy(kind)
	if fallback == "" {
		return StrategySelection{}, false
	}
	s = StrategySelection{Primary: fallback, Also: []string{}, Basis: StrategyBasisKind, Matched: map[string]string{}}
	var matching []StrategySelector
	for _, row := range selectors {
		if row.matches(kind, answers, codes) {
			matching = append(matching, row)
		}
	}
	slices.SortStableFunc(matching, func(a, b StrategySelector) int { return a.Order - b.Order })
	for i, row := range matching {
		if i == 0 {
			s.Primary, s.Basis = row.Strategy, StrategyBasisFact
			for _, q := range slices.Sorted(maps.Keys(row.Answers)) {
				s.Matched[q], s.Basis = answers[q], StrategyBasisAnswer
			}
			continue
		}
		if row.Strategy != s.Primary && !slices.Contains(s.Also, row.Strategy) && len(s.Also) < StrategyMaxAlso {
			s.Also = append(s.Also, row.Strategy)
		}
	}
	return s, true
}
