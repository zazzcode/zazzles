package analysispacks

import (
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Strategy is one repair pattern. A finding names it by ID; an installed card
// of the same ID tells an agent how to repair the pattern. A published ID is
// never removed or given another meaning.
type Strategy struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Pattern string `json:"pattern"`
}

// Selector maps a finding kind and its saved answers to a strategy. It matches
// when the kind is equal, every named answer is one of the listed values, every
// question in Absent has no saved answer, and Code, when set, is one of the
// finding's codes. Orders are unique within a kind; lower is tried first.
type Selector struct {
	Kind     string
	Order    int
	Answers  map[string][]string
	Absent   []string
	Code     string
	Strategy string
}

// StrategyInput is everything selection reads. It holds no source text, path,
// language, package, contract ID or confidence.
type StrategyInput struct {
	Kind, Status string
	Answers      map[string]string // empty unless the assessment is completed
	Codes        []string
	PracticeRule bool // the repair status comes from a scanner rule, not from the assessment
}

// Closed scanner codes. They tell repairs apart where the kind and the answers
// are the same; each is built from facts already saved on the use.
const (
	CodeInterpolatedQueryText = "interpolated_query_text"
	CodeResponseFields        = "response_fields"
	CodeDataExposure          = "data_exposure"
)

// StrategyCodes lists the closed codes in order.
func StrategyCodes() []string {
	return []string{CodeDataExposure, CodeInterpolatedQueryText, CodeResponseFields}
}

// Each title and pattern covers everything that each selecting answer, code,
// practice rule and kind default of the strategy describes, and no more.
var strategies = []Strategy{
	{"bind-values", "Bind outside values apart from the statement", "A value from outside the code is placed inside the text of a query statement."},
	{"build-structure-in-code", "Build query structure in code", "A value from outside the code supplies query operators, keys, or a whole filter, stage, pipeline or command document."},
	{"constrain-the-process-call", "Constrain the process call", "A value from outside the code reaches a shell command, chooses the program or its shell settings, or becomes an option or code the program acts on."},
	{"contain-file-paths", "Contain file paths under a fixed root", "A value from outside the code chooses a file path that can leave the intended directory."},
	{"copy-named-fields", "Copy only named fields", "A value from outside the code chooses which fields or properties a write sets."},
	{"encode-for-the-output", "Encode for the output context", "Untrusted text reaches browser markup or script without the encoding its context needs."},
	{"enforce-the-field-policy", "Enforce the field policy on the server", "A declared rule for a request field is not enforced on the server."},
	{"escape-or-compare-patterns", "Escape patterns or compare plain values", "Text from outside the code supplies the syntax of a regular-expression pattern."},
	{"guard-object-keys", "Keep outside keys away from object prototypes", "A key from outside the code reaches a prototype lookup and a later write."},
	{"hide-account-existence", "Answer the same whether an account exists", "A response tells a caller without a login whether an account exists."},
	{"keep-secrets-out-of-output", "Keep secrets and personal data out of logs and responses", "Credentials, personal data, sensitive stored fields or internal server state reach a log or a response."},
	{"limit-records-to-the-caller", "Limit records and functions to the caller", "An ordinary request can act on a record or use a function meant for someone else."},
	{"map-names-to-a-list", "Map names to a fixed list", "A value from outside the code chooses a name the code does not list: a field, column, table, collection, database, sort order, projection or keyword."},
	{"parse-plain-data", "Parse outside bytes as plain data", "Bytes from outside the code reach a deserializer that can create objects whose types or behavior the data chooses."},
	{"protect-account-recovery", "Protect account recovery", "A recovery secret can reach a recipient that is not tied to the account, or the secret can be guessed."},
	{"remove-dynamic-code", "Keep outside values out of evaluated code and expressions", "A value from outside the code becomes code, a template, a database-side script, or an expression or field path that the database evaluates."},
	{"restrict-destination", "Restrict where outbound requests and redirects go", "A value from outside the code chooses where the server connects or where the browser is sent."},
	{"restrict-stored-files", "Restrict stored upload types and names", "An upload keeps a type or extension the client chose."},
	{"secure-the-setting", "Secure the deployed setting", "A deployed setting weakens the application."},
	{"store-passwords-with-a-slow-hash", "Store passwords with a slow hash", "A password is stored as a fast digest."},
}

func one(question string, values ...string) map[string][]string {
	return map[string][]string{question: values}
}

// The selector table of the strategy-index specification, section 4.2.
var selectors = []Selector{
	{Kind: "nosql_query_candidate", Order: 10, Answers: one("request_control", "operator"), Strategy: "build-structure-in-code"},
	{Kind: "nosql_query_candidate", Order: 11, Answers: one("request_control", "expression_text"), Strategy: "remove-dynamic-code"},
	{Kind: "nosql_query_candidate", Order: 12, Answers: one("request_control", "pattern"), Strategy: "escape-or-compare-patterns"},
	{Kind: "nosql_query_candidate", Order: 13, Answers: one("request_control", "name"), Strategy: "map-names-to-a-list"},
	{Kind: "nosql_query_candidate", Order: 14, Answers: one("request_control", "written_fields"), Strategy: "copy-named-fields"},
	{Kind: "nosql_query_candidate", Order: 20, Code: CodeInterpolatedQueryText, Strategy: "remove-dynamic-code"},
	{Kind: "nosql_query_candidate", Order: 30, Answers: one("injection_protection", "vulnerable"), Absent: []string{"request_control"}, Strategy: "build-structure-in-code"},
	{Kind: "sql_query_candidate", Order: 10, Answers: one("request_control", "statement_text"), Strategy: "bind-values"},
	{Kind: "sql_query_candidate", Order: 11, Answers: one("request_control", "name"), Strategy: "map-names-to-a-list"},
	{Kind: "sql_query_candidate", Order: 20, Answers: one("injection_protection", "vulnerable"), Absent: []string{"request_control"}, Strategy: "bind-values"},
	{Kind: "sql_query_candidate", Order: 21, Answers: one("injection_protection", "vulnerable"), Absent: []string{"request_control"}, Strategy: "map-names-to-a-list"},
	{Kind: "code_execution_candidate", Order: 10, Answers: one("code_control", "whole_program", "inside_string_literal"), Strategy: "remove-dynamic-code"},
	{Kind: TemplateKind, Order: 10, Answers: one("code_control", "whole_program", "inside_string_literal"), Strategy: "remove-dynamic-code"},
	{Kind: "command_execution_candidate", Order: 10, Answers: one("shell_syntax_protection", "vulnerable"), Strategy: "constrain-the-process-call"},
	{Kind: "command_execution_candidate", Order: 11, Answers: one("executable_control", "unsafe"), Strategy: "constrain-the-process-call"},
	{Kind: "command_execution_candidate", Order: 12, Answers: one("argument_control", "unsafe"), Strategy: "constrain-the-process-call"},
	{Kind: "path_traversal_candidate", Order: 10, Answers: one("path_traversal", "vulnerable"), Strategy: "contain-file-paths"},
	{Kind: "ssrf_candidate", Order: 10, Answers: one("destination_control", "full_url", "host"), Strategy: "restrict-destination"},
	{Kind: "open_redirect_candidate", Order: 10, Answers: one("destination_control", "full_url", "host", "path_only"), Strategy: "restrict-destination"},
	{Kind: "xss_candidate", Order: 10, Answers: one("xss_exposure", "vulnerable"), Strategy: "encode-for-the-output"},
	{Kind: "file_upload_candidate", Order: 10, Answers: one("execution_exposure", "served_executable"), Strategy: "restrict-stored-files"},
	{Kind: analysis.AuthorizationKind, Order: 10, Code: CodeResponseFields, Strategy: "keep-secrets-out-of-output"},
	{Kind: analysis.AuthorizationKind, Order: 20, Answers: one("access_adequacy", "inadequate"), Strategy: "limit-records-to-the-caller"},
	{Kind: analysis.AuthorizationKind, Order: 30, Code: CodeDataExposure, Strategy: "keep-secrets-out-of-output"},
	{Kind: analysis.DeserializationKind, Order: 10, Answers: one("deserialization_exposure", "vulnerable"), Strategy: "parse-plain-data"},
	{Kind: analysis.PollutionKind, Order: 10, Answers: one("prototype_key_control", "vulnerable"), Strategy: "guard-object-keys"},
	{Kind: analysis.MassAssignmentKind, Order: 10, Answers: one("key_control", "request_chosen"), Strategy: "copy-named-fields"},
	{Kind: "log_sink_candidate", Order: 10, Answers: one("log_exposure", "vulnerable"), Strategy: "keep-secrets-out-of-output"},
	{Kind: analysis.ExposureKind, Order: 10, Answers: one("exposure_output", "internal_state"), Strategy: "keep-secrets-out-of-output"},
	{Kind: analysis.AccountEnumerationKind, Order: 10, Answers: one("existence_disclosure", "discloses"), Strategy: "hide-account-existence"},
	{Kind: analysis.RecoveryDeliveryKind, Order: 10, Answers: one("recipient_control", "request_controlled"), Strategy: "protect-account-recovery"},
	{Kind: analysis.RecoveryDeliveryKind, Order: 11, Answers: one("secret_quality", "weak"), Strategy: "protect-account-recovery"},
	{Kind: analysis.PasswordHashKind, Order: 10, Answers: one("hash_strength", "fast_digest"), Strategy: "store-passwords-with-a-slow-hash"},
	{Kind: analysis.ConfigurationKind, Order: 10, Answers: one("weakness", "weakens"), Strategy: "secure-the-setting"},
	{Kind: "input_validation_candidate", Order: 10, Answers: one("validation", "insufficient"), Strategy: "enforce-the-field-policy"},
}

// Explicit kind defaults. A kind not listed here uses the one strategy of its
// selectors, which TestStrategyCatalogWellFormed holds to exactly one.
var kindDefaults = map[string]string{
	"nosql_query_candidate":    "build-structure-in-code",
	"sql_query_candidate":      "bind-values",
	analysis.AuthorizationKind: "limit-records-to-the-caller",
}

// Strategies returns the catalog sorted by ID.
func Strategies() []Strategy { return slices.Clone(strategies) }

// StrategySelectors returns the selector table in kind and order.
func StrategySelectors() []Selector {
	out := make([]Selector, 0, len(selectors))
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

// StrategyByID returns a catalog strategy, or false for an ID this build does
// not know.
func StrategyByID(id string) (Strategy, bool) {
	i := slices.IndexFunc(strategies, func(s Strategy) bool { return s.ID == id })
	if i < 0 {
		return Strategy{}, false
	}
	return strategies[i], true
}

// KindDefaultStrategy is the strategy a kind gets when no selector matches.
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

func (s Selector) matches(in StrategyInput) bool {
	if s.Kind != in.Kind || s.Code != "" && !slices.Contains(in.Codes, s.Code) {
		return false
	}
	for q, values := range s.Answers {
		if !slices.Contains(values, in.Answers[q]) {
			return false
		}
	}
	for _, q := range s.Absent {
		if in.Answers[q] != "" {
			return false
		}
	}
	return true
}

// SelectStrategy chooses a finding's strategy. It is a pure function of its
// input and the catalog; it never changes a status. unknown, cannot_tell and
// missing answers match nothing.
func SelectStrategy(in StrategyInput) analysis.StrategyChoice {
	c := analysis.StrategyChoice{Also: []string{}, Matched: map[string]string{}, Established: analysis.StrategyEstablished(in.Status)}
	reason := func(r string) analysis.StrategyChoice {
		c.Reason = &r
		return c
	}
	if !analysis.StrategyEstablished(in.Status) && !strategyReviewStatus(in.Status) {
		return reason(analysis.StrategyNoRepairForStatus)
	}
	fallback := KindDefaultStrategy(in.Kind)
	if fallback == "" {
		return reason(analysis.StrategyNoStrategyForKind)
	}
	var matching []Selector
	for _, s := range selectors {
		if s.matches(in) {
			matching = append(matching, s)
		}
	}
	slices.SortFunc(matching, func(a, b Selector) int { return a.Order - b.Order })
	var primary *Selector
	for i := range matching {
		s := &matching[i]
		if primary == nil {
			primary = s
			continue
		}
		if s.Strategy != primary.Strategy && !slices.Contains(c.Also, s.Strategy) && len(c.Also) < analysis.StrategyMaxAlso {
			c.Also = append(c.Also, s.Strategy)
		}
	}
	id, basis := fallback, analysis.StrategyBasisKind
	if primary != nil {
		id, basis = primary.Strategy, analysis.StrategyBasisFact
		for q := range primary.Answers {
			c.Matched[q] = in.Answers[q]
			basis = analysis.StrategyBasisAnswer
		}
	}
	if in.PracticeRule {
		basis = analysis.StrategyBasisPracticeRule
	}
	c.Primary, c.Basis = &id, &basis
	return c
}

// strategyReviewStatus lists the Review statuses that get the pattern to check.
func strategyReviewStatus(status string) bool {
	switch status {
	case "needs_review", "needs_evidence", "supported_potential":
		return true
	}
	return false
}
