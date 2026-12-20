package analysispacks

import (
	"slices"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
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

// Selector is one row of the selector table, which internal/scanmeaning owns
// with the selection: both saved-report readers check a saved choice against
// the same table.
type Selector = scanmeaning.StrategySelector

// StrategyInput is everything selection reads. It holds no source text, path,
// language, package, contract ID or confidence.
type StrategyInput struct {
	Kind, Status string
	Answers      map[string]string // empty unless the assessment is completed
	Codes        []string
	PracticeRule bool // the repair status comes from a scanner rule, not from the assessment
}

// The closed scanner codes, as scanmeaning names them.
const (
	CodeInterpolatedQueryText = scanmeaning.StrategyCodeInterpolatedQueryText
	CodeResponseFields        = scanmeaning.StrategyCodeResponseFields
	CodeDataExposure          = scanmeaning.StrategyCodeDataExposure
)

// StrategyCodes lists the closed codes in order.
func StrategyCodes() []string { return scanmeaning.StrategyCodes(true, true, true) }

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

// Strategies returns the catalog sorted by ID.
func Strategies() []Strategy { return slices.Clone(strategies) }

// StrategySelectors returns the selector table in kind and order.
func StrategySelectors() []Selector { return scanmeaning.StrategySelectors() }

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
func KindDefaultStrategy(kind string) string { return scanmeaning.KindDefaultStrategy(kind) }

// SelectStrategy chooses a finding's strategy. It is a pure function of its
// input and the catalog; it never changes a status. The status decides
// whether there is a strategy, the shared selection of scanmeaning which one
// and on what basis, and a practice rule is named over that basis.
func SelectStrategy(in StrategyInput) analysis.StrategyChoice {
	c := analysis.StrategyChoice{Also: []string{}, Matched: map[string]string{}, Established: analysis.StrategyEstablished(in.Status)}
	reason := func(r string) analysis.StrategyChoice {
		c.Reason = &r
		return c
	}
	if !analysis.StrategyEstablished(in.Status) && !strategyReviewStatus(in.Status) {
		return reason(analysis.StrategyNoRepairForStatus)
	}
	selected, ok := scanmeaning.SelectStrategy(in.Kind, in.Answers, in.Codes)
	if !ok {
		return reason(analysis.StrategyNoStrategyForKind)
	}
	if in.PracticeRule {
		selected.Basis = analysis.StrategyBasisPracticeRule
	}
	c.Primary, c.Basis, c.Also, c.Matched = &selected.Primary, &selected.Basis, selected.Also, selected.Matched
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
