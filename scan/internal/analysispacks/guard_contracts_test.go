package analysispacks

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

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
		{"line in JOBS", ""},
		{"JOBS.find((job) => job === line)", ""},
		{"line === 'git status'", ""},
	} {
		use := analysis.CandidateUse{Kind: "command_execution_candidate", Context: []analysis.Evidence{{Kind: "branch_precondition", Text: tt.text}}}
		var guards []string
		for _, c := range GuardContracts(use) {
			guards = append(guards, c.Guard)
		}
		if got := strings.Join(guards, " "); got != tt.guards {
			t.Errorf("%s: contracts %q, want %q", tt.text, got, tt.guards)
		}
	}
	for symbol, text := range map[string]string{"line.startsWith": "line.startsWith('git ')", "line.includes": "line.includes('git')"} {
		use := analysis.CandidateUse{Kind: "command_execution_candidate", Context: []analysis.Evidence{{Kind: "branch_precondition", Text: text}}}
		if got := GuardContractMember(use, symbol); got != "part_of_text" {
			t.Errorf("%s is described by %q", symbol, got)
		}
	}
}

func TestCommandGuardContract(t *testing.T) {
	guarded := func(text string) analysis.CandidateUse {
		return analysis.CandidateUse{Kind: "command_execution_candidate",
			Context: []analysis.Evidence{{Kind: "branch_precondition", Text: text, Span: analysis.Span{File: "a.php", StartLine: 4}}},
			Command: &analysis.CommandFacts{Paths: []analysis.CommandPath{{Dependency: 0, Operand: analysis.CommandSlotShell, Protection: "guarded", Controls: []int{0}}}}}
	}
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
		contracts := GuardContracts(guarded(tt.text))
		if len(contracts) == 0 || contracts[0].Guard != tt.guard || !strings.Contains(contracts[0].Accepts, tt.edge) || contracts[0].At != "a.php:4" {
			t.Fatalf("%s: contracts %+v", tt.text, contracts)
		}
		text := GuardContractText(guarded(tt.text))
		if !strings.Contains(text, tt.guard+" at a.php:4") {
			t.Fatalf("%s: rendered contract %q", tt.text, text)
		}
	}
	if c := GuardContracts(guarded("valid_octets($octet)")); len(c) != 0 {
		t.Fatalf("an unrecognised control has no contract: %+v", c)
	}
	if text := GuardContractText(guarded("valid_octets($octet)")); !strings.Contains(text, "guard_semantics_unknown") {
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
