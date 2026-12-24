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
		Command: &analysis.CommandFacts{Paths: []analysis.CommandPath{{Dependency: 0, Operand: analysis.CommandSlotShell, Protection: "guarded", Controls: []int{0}}}}}
}

func guardNames(use analysis.CandidateUse) string {
	var guards []string
	for _, c := range GuardContracts(use) {
		guards = append(guards, c.Guard)
	}
	return strings.Join(guards, " ")
}

// A check that reads only a part of a text is told apart from a check of the
// whole value, in every language and also inside one condition.
func TestPartOfTextContract(t *testing.T) {
	for _, tt := range []struct{ text, guards string }{
		{"line.startsWith('git ')", "part_of_text"},
		{"line.endsWith(suffix)", "part_of_text"},
		{"line.startswith(('git ', 'svn '))", "part_of_text"},
		{"str_starts_with($line, 'git ')", "part_of_text"},
		{"line.includes('git')", "part_of_text"},
		{"line.includes(`git`)", "part_of_text"},
		{"line.includes(';') || line.includes(\"|\")", "part_of_text"},
		{"line.indexOf('git') === 0", "part_of_text"},
		{"'git' in line", "part_of_text"},
		{"';' not in line", "part_of_text"},
		{"str_contains($line, 'git')", "part_of_text"},
		{"strpos($line, 'git') === 0", "part_of_text"},
		{"line.slice(0, 3) === 'git'", "part_of_text"},
		{"line[:3] == 'git'", "part_of_text"},
		{"line.split(' ')[0] === 'git'", "part_of_text"},
		{"explode(' ', $line)[0] === 'git'", "part_of_text"},
		{"['git', 'svn'].includes(line.split(' ')[0])", "allow_list part_of_text"},
		{"line.startsWith('git ') && JOBS.includes(line)", "allow_list part_of_text"},
		{"line.includes('git') && JOBS.includes(line)", "allow_list part_of_text"},
		{"line.startsWith('git ') && /^[a-z ]+$/.test(line)", "anchored_regex part_of_text"},
		{"JOBS.includes(line)", "allow_list"},
		{"JOBS.includes('git ' + line)", "allow_list"},
		{"JOBS.includes(`git ${line}`)", "allow_list"},
		{"line in ('git status', 'git fetch')", "allow_list"},
		{`line.includes('\'')`, "part_of_text"},
		{"line in JOBS[:2]", "part_of_text"},
		{"any(line.startswith(p) for p in ('git ', 'svn '))", "allow_list part_of_text"},
		{"line in JOBS", ""},
		{"JOBS.find((job) => job === line)", ""},
		{"line === 'git status'", ""},
	} {
		if got := guardNames(guardedBy(tt.text)); got != tt.guards {
			t.Errorf("%s: contracts %q, want %q", tt.text, got, tt.guards)
		}
	}
}

// The contract is given only for a control of a guarded command path. On every
// other record, and for a check of something else, nothing changes.
func TestPartOfTextOnlyOnGuardedPath(t *testing.T) {
	const text = "line.startsWith('git ') || line.includes('git')"
	at := func(file string, start, end int) analysis.CandidateUse {
		use := guardedBy("JOBS.has(line)")
		use.Context = append(use.Context, analysis.Evidence{Kind: "guard", Text: text, Span: analysis.Span{File: file, StartLine: 9, EndLine: 9, StartByte: start, EndByte: end}})
		return use
	}
	raw := guardedBy(text)
	raw.Command.Paths[0].Protection = "raw"
	query := analysis.CandidateUse{Kind: "sql_query_candidate", Context: []analysis.Evidence{{Kind: "branch_precondition", Text: text}}}
	for name, use := range map[string]analysis.CandidateUse{"before": at("a.php", 10, 40), "after": at("a.php", 95, 120), "other file": at("b.php", 65, 80), "raw path": raw, "query": query} {
		if got := guardNames(use); got != "allow_list" {
			t.Errorf("%s: contracts %q", name, got)
		}
	}
	if got := guardNames(at("a.php", 65, 80)); got != "part_of_text" {
		t.Errorf("the condition of a control: contracts %q", got)
	}
}

// A project's own method can have the name of such a check, so its body is
// still requested.
func TestPartOfTextAnswersNoFollowUp(t *testing.T) {
	use := guardedBy("line.startsWith('git ') && line.slice(0, 3) === 'git'")
	for _, symbol := range []string{"store.find", "policy.index", "repo.slice", "rules.startsWith", "substr"} {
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
