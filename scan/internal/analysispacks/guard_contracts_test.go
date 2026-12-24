package analysispacks

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// guardedBy is a command record whose one path is guarded by the condition.
func guardedBy(text string) analysis.CandidateUse {
	return analysis.CandidateUse{Kind: "command_execution_candidate",
		Context: []analysis.Evidence{{Kind: "branch_precondition", Text: text, Span: analysis.Span{File: "a.php", StartLine: 4, EndLine: 4, StartByte: 60, EndByte: 90}}},
		Command: &analysis.CommandFacts{Paths: []analysis.CommandPath{{Dependency: 0, Operand: analysis.CommandSlotShell, Protection: "guarded", Controls: []int{0}, OnlyChecked: true}}}}
}

func guardNames(use analysis.CandidateUse) string {
	var guards []string
	for _, c := range GuardContracts(use) {
		guards = append(guards, c.Guard)
	}
	return strings.Join(guards, " ")
}

// The contract is given for a condition that consists only of such checks. Any
// other condition keeps the contracts that it had without this row.
func TestPartOfTextContract(t *testing.T) {
	for _, tt := range []struct{ text, guards string }{
		{"line.startsWith('git ')", "part_of_text"},
		{"(!line.endsWith('.log'))", "part_of_text"},
		{"req.body?.line?.startsWith(\"git \")", "part_of_text"},
		{"body['line'].includes(`git`)", "part_of_text"},
		// A check for a quote can be all that a quoted value needs.
		{`line.includes('\'')`, ""},
		{`line.includes("'")`, ""},
		{`line.startswith(('git ', '"'))`, ""},
		{`'"' in line`, ""},
		{"(line.includes(';') || line.includes('|'))", "part_of_text"},
		{"line.startsWith('git ') && !line.includes(';')", "part_of_text"},
		{"if (!line.startsWith('git ')) { return res.end(); }", "part_of_text"},
		{"if (!line.startsWith('git ')) return res.end();", "part_of_text"},
		{"if (line.includes(';')) throw new Error('no')", "part_of_text"},
		{"line.startswith('git ')", "part_of_text"},
		{"line.startswith(('git ', 'svn '))", "part_of_text"},
		{"not line.endswith('.log')", "part_of_text"},
		{"'git' in line", "part_of_text"},
		{"';' not in line and '|' not in line", "part_of_text"},
		{"line.startswith('git ') or line.endswith('.log')", "part_of_text"},
		{"if ';' in line:\n    abort(400)", "part_of_text"},
		{"if not line.startswith('git '):\n    abort(400)", "part_of_text"},

		// Another check in the same condition.
		{"line.startsWith('git ') && known.has(line)", ""},
		{"known.has(line) && line.startsWith('git ')", ""},
		{"req.path.startsWith('/jobs') && known.has(line)", ""},
		{"line.startswith('git ') and line in JOBS", ""},
		{"if (line.startswith('git ')) and line in JOBS:\n    pass", ""},
		{"line.startsWith('git ') && JOBS.includes(line)", "allow_list"},
		{"line.includes('git') && /^[a-z ]+$/.test(line)", "anchored_regex"},
		{"typeof line === 'string' && line.includes(';')", ""},
		// A check in the body or in another branch of a guard.
		{"if (!known.has(line)) { console.log(line.startsWith('git ')); return res.end(); }", ""},
		{"if (!known.has(line)) { console.log('no ' + line.slice(0, 20)); return res.end(); }", ""},
		{"if line not in JOBS:\n    print('git' in line)\n    abort(400)", ""},
		{"if (line.startsWith('-')) { return res.end(); } else if (!JOBS.includes(line)) { return res.end(); }", "allow_list part_of_text"},
		{"if (line.includes('-')) { return res.end(); } else if (!JOBS.includes(line)) { return res.end(); }", "allow_list part_of_text"},
		{"if (line.includes(';')) { return res.end(); } else if (line.includes('|')) { return res.end(); }", "part_of_text"},
		{"if (line.includes(';')) { if (req.headers.accept?.includes('json')) return res.json({}); return res.end(); }", "part_of_text"},
		{"if (line.includes(';')) { return res.end(); } else if (!JOBS.includes('git ' + line)) { return res.end(); }", "allow_list part_of_text"},
		{"if (line.startsWith('-')) { return res.end(); } else if (!JOBS.includes(`git ${line}`)) { return res.end(); }", "allow_list part_of_text"},
		{"if line.startswith('-'):\n    abort(400)\nelif f'git {line}' not in ALLOWED:\n    abort(400)", "allow_list part_of_text"},
		{"if line.startswith('-'):\n    abort(400)\nelif line + '.sh' not in ALLOWED:\n    abort(400)", "allow_list part_of_text"},
		{"if line.startswith('-'):\n    abort(400)\nelif line not in ALLOWED:\n    abort(400)", "allow_list part_of_text"},
		{"if line.startswith('-'):\n    abort(400)\nelif line not in ('git status', 'git fetch'):\n    abort(400)", "allow_list part_of_text"},
		{"if (';' in checked) { return; }", "part_of_text"},
		{"';' in valid_line", "part_of_text"},
		// Forms that are not read, or that can check the whole value.
		{"line.endsWith(suffix)", ""},
		{"line.startsWith(sign(line))", ""},
		{"line.startsWith(`${line}`)", ""},
		{"line.startsWith('git ' + line)", ""},
		{"line.startsWith('git ') === ok", ""},
		{"check(line.startsWith('git '))", ""},
		{"line.trim().startsWith('git ')", ""},
		{"line.slice(0, 3) === 'git'", ""},
		{"line[:3] == 'git'", ""},
		{"line.split(' ')[0] === 'git'", ""},
		{"'git' in names(line)", ""},
		{"line in JOBS[:2]", ""},
		{"line in JOBS", ""},
		{"line === ' in progress'", ""},
		{"JOBS.includes(line)", "allow_list"},
		{"JOBS.includes('git ' + line)", "allow_list"},
		{"JOBS.includes(`git ${line}`)", "allow_list"},
		{"line in ('git status', 'git fetch')", "allow_list"},
	} {
		if got := guardNames(guardedBy(tt.text)); got != tt.guards {
			t.Errorf("%s: contracts %q, want %q", tt.text, got, tt.guards)
		}
	}
}

// The contract is given only when every control of a guarded command path is
// such a check and nothing else reads the value.
func TestPartOfTextOnlyOnGuardedPath(t *testing.T) {
	const text = "line.startsWith('git ')"
	raw := guardedBy(text)
	raw.Command.Paths[0].Protection = "raw"
	read := guardedBy(text)
	read.Command.Paths[0].OnlyChecked = false
	two := func(other string) analysis.CandidateUse {
		use := guardedBy(text)
		use.Context = append(use.Context, analysis.Evidence{Kind: "terminating_guard", Text: other, Span: analysis.Span{File: "a.php", StartLine: 2, EndLine: 2, StartByte: 10, EndByte: 40}})
		use.Command.Paths[0].Controls = []int{0, 1}
		return use
	}
	at := func(file string, start, end int) analysis.CandidateUse {
		use := guardedBy(text)
		use.Context[0].Text = "line.endsWith('.log')"
		use.Context = append(use.Context, analysis.Evidence{Kind: "guard", Text: text, Span: analysis.Span{File: file, StartLine: 9, EndLine: 9, StartByte: start, EndByte: end}})
		return use
	}
	query := analysis.CandidateUse{Kind: "sql_query_candidate", Context: []analysis.Evidence{{Kind: "branch_precondition", Text: text}}}
	for _, tt := range []struct {
		name   string
		use    analysis.CandidateUse
		guards string
	}{
		{"one check", guardedBy(text), "part_of_text"},
		{"two checks", two("if (line.includes(';')) return;"), "part_of_text part_of_text"},
		{"beside a check without a contract", two("if (!JOBS.has(line)) return;"), ""},
		{"beside an allow-list", two("if (!JOBS.includes(line)) return;"), "allow_list"},
		{"another reader", read, ""},
		{"raw path", raw, ""},
		{"query", query, ""},
		{"condition inside the control", at("a.php", 65, 80), "part_of_text part_of_text"},
		{"before the control", at("a.php", 10, 40), "part_of_text"},
		{"after the control", at("a.php", 95, 120), "part_of_text"},
		{"in another file", at("b.php", 65, 80), "part_of_text"},
	} {
		if got := guardNames(tt.use); got != tt.guards {
			t.Errorf("%s: contracts %q, want %q", tt.name, got, tt.guards)
		}
	}
	// A literal search keeps the allow-list contract where it always had it.
	for _, use := range []analysis.CandidateUse{raw, query} {
		use.Context[0].Text = "line.includes('git')"
		if got := guardNames(use); got != "allow_list" {
			t.Errorf("%s: contracts %q", use.Kind, got)
		}
	}
}

// A project's own method can have the name of such a check, so the contract
// answers no request for a body.
func TestPartOfTextAnswersNoFollowUp(t *testing.T) {
	use := guardedBy("line.startsWith('git ') && line.includes('status')")
	for _, symbol := range []string{"rules.startsWith", "store.includes", "names.endsWith"} {
		if got := GuardContractMember(use, symbol); got != "" {
			t.Errorf("%s is described by %q", symbol, got)
		}
	}
}

func TestCommandGuardContract(t *testing.T) {
	for _, tt := range []struct {
		text, guard, edge string
	}{
		{"is_numeric( $octet[0] ) && is_numeric( $octet[1] )", "is_numeric", "trailing whitespace"},
		{"ctype_digit($port)", "ctype_digit", "0-9"},
		{"preg_match('/^[a-z0-9.]+$/', $host)", "anchored_regex", "before a final newline"},
		{"re.fullmatch(r'[0-9.]+', host)", "anchored_regex", "fullmatch"},
		{"item.match(imgRegex)", "regex_match", "contains a match"},
		{"in_array($cmd, $allowed)", "allow_list", "strict=true"},
		{"ALLOWED.includes(tool)", "allow_list", "SameValueZero"},
		{"intval($count) > 0", "integer_cast", "digits"},
	} {
		contracts := GuardContracts(guardedBy(tt.text))
		if len(contracts) == 0 || contracts[0].Guard != tt.guard || !strings.Contains(contracts[0].Accepts, tt.edge) || contracts[0].At != "a.php:4" {
			t.Fatalf("%s: contracts %+v", tt.text, contracts)
		}
		text := GuardContractText(guardedBy(tt.text))
		if !strings.Contains(text, tt.guard+" at a.php:4") {
			t.Fatalf("%s: rendered contract %q", tt.text, text)
		}
	}
	if c := GuardContracts(guardedBy("valid_octets($octet)")); len(c) != 0 {
		t.Fatalf("an unrecognised control has no contract: %+v", c)
	}
	if text := GuardContractText(guardedBy("valid_octets($octet)")); !strings.Contains(text, "guard_semantics_unknown") {
		t.Fatalf("missing contract instruction: %q", text)
	}
	found := false
	for _, q := range CommandQuestions() {
		found = found || q.Name == "guard_bypass"
	}
	if !found || len(CommandChoices("guard_bypass")) != 4 || CommandProtocol != "command-components-v5" {
		t.Fatal("the bypass question and protocol bump are required")
	}
}
