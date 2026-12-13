package evidence

import "strings"

// Source states, a closed list.
const (
	stateMatches      = "matches"
	stateNoMatches    = "no_matches"
	stateMissingInput = "missing_input"
	stateFailed       = "failed"
	stateStale        = "stale"
	statePartial      = "partial"
)

// Next steps that recover a non-final state.
const (
	stepProvideInput = "provide_input"
	stepInstallTool  = "install_tool"
	stepEnableSource = "enable_source"
	stepRerunSource  = "rerun_source"
	stepRecapture    = "recapture"
)

// verdict is a source state with its reason and recovery step.
type verdict struct {
	state, reason, next string
}

// final reports whether the state needs no recovery.
func (v verdict) final() bool { return v.state == stateMatches || v.state == stateNoMatches }

// supplies reports whether a detector in this state supplies its project's counts: failed,
// missing and stale detectors do not.
func (v verdict) supplies() bool {
	return v.state != stateFailed && v.state != stateMissingInput && v.state != stateStale
}

// failureText maps an exact failure-text prefix to its verdict. Pattern words must equal the
// text's words in order, "*" stands for one word (a tool name or subcommand), and the last
// pattern word is a prefix of its text word. The texts are those the run, discovery and
// normalization steps write into a project or pass reason.
var failureText = []struct {
	pattern string
	verdict verdict
}{
	{"canceled", verdict{stateFailed, "canceled", stepRerunSource}},
	{"lockfile changed during audit", verdict{stateStale, "lockfile_changed", stepRecapture}},
	{"tool is unavailable", verdict{stateMissingInput, "tool_unavailable", stepInstallTool}},
	{"* was not found on a trusted absolute PATH", verdict{stateMissingInput, "tool_unavailable", stepInstallTool}},
	{"packageManager pins pnpm@", verdict{stateMissingInput, "tool_unavailable", stepInstallTool}},
	{"unsupported audit tool", verdict{stateFailed, "unsupported_tool", stepRerunSource}},
	{"unsupported packageManager pin", verdict{stateFailed, "unsupported_pin", stepRerunSource}},
	{"unsupported audit invocation", verdict{stateFailed, "unsupported_invocation", stepRerunSource}},
	{"* version check failed", verdict{stateFailed, "version_check_failed", stepRerunSource}},
	{"* audit flag support is unverified", verdict{stateFailed, "flags_unverified", stepRerunSource}},
	{"* * timed out after", verdict{stateFailed, "timed_out", stepRerunSource}},
	{"* * did not exit normally", verdict{stateFailed, "abnormal_exit", stepRerunSource}},
	{"* * audit exited with code", verdict{stateFailed, "exit_code", stepRerunSource}},
	{"tool exited 1 without valid findings", verdict{stateFailed, "parse_error", stepRerunSource}},
	{"lockfile evidence missing", verdict{stateFailed, "lockfile_missing", stepRerunSource}},
	{"expected lockfile could not be read", verdict{stateFailed, "lockfile_unreadable", stepRerunSource}},
	{"lockfile generation failed", verdict{stateFailed, "lockfile_generation_failed", stepRerunSource}},
	{"lockfile generation unavailable", verdict{stateFailed, "lockfile_generation_failed", stepRerunSource}},
	{"workspace member has its own Node lockfile and the workspace root has none", verdict{stateFailed, "member_lockfile_only", stepRerunSource}},
	{"competing Node lockfiles:", verdict{stateFailed, "competing_lockfiles", stepRerunSource}},
	{"packageManager conflicts with", verdict{stateFailed, "manager_conflict", stepRerunSource}},
	{"package.json is unreadable or malformed", verdict{stateFailed, "manifest_unreadable", stepRerunSource}},
}

// unclassified is the verdict of failure text no prefix matches.
var unclassified = verdict{stateFailed, "unclassified_failure", stepRerunSource}

// classify maps free failure text to its verdict by the prefix table.
func classify(text string) verdict {
	words := strings.Fields(text)
	for _, row := range failureText {
		if prefixMatch(strings.Fields(row.pattern), words) {
			return row.verdict
		}
	}
	return unclassified
}

func prefixMatch(pattern, words []string) bool {
	if len(words) < len(pattern) {
		return false
	}
	last := len(pattern) - 1
	for i, want := range pattern {
		switch {
		case want == "*":
		case i == last && strings.HasPrefix(words[i], want):
		case words[i] != want:
			return false
		}
	}
	return true
}

// projectStatus maps a project status that never ran a detector to its verdict.
func projectStatus(status string) (verdict, bool) {
	switch status {
	case "no_lockfile", "unsupported":
		return verdict{stateMissingInput, status, stepProvideInput}, true
	case "excluded":
		return verdict{stateMissingInput, "excluded", stepEnableSource}, true
	}
	return verdict{}, false
}
