package judge

import (
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The expressions identify the two ends of a path. Byte ranges disambiguate
// even repeated identical expressions on one line. Direct operations retain
// the original file, line and text representation.
type sqlTextTarget struct {
	documentSpan
	Range *sqlTextRange `json:"byte_range,omitempty"`
}

type sqlTextRange struct {
	Start int `json:"start"`
	End   int `json:"end_exclusive"`
}

func sqlTarget(e analysis.Evidence) sqlTextTarget {
	return sqlTextTarget{documentRef(e), &sqlTextRange{e.Span.StartByte, e.Span.EndByte}}
}

func sqlInvocation(use analysis.CandidateUse) (sqlTextTarget, *sqlTextTarget, []sqlTextTarget, []string) {
	var calls []sqlTextTarget
	for _, ev := range use.Context {
		if ev.Kind == "sql_invocation" {
			calls = append(calls, sqlTarget(ev))
		}
	}
	if len(calls) == 0 {
		return sqlTextTarget{documentSpan: documentRef(use.Sink)}, nil, nil, nil
	}
	var limits []string
	for _, g := range use.Gaps {
		if g.Kind == "sql_source_unresolved" {
			limits = append(limits, g.Detail)
		}
	}
	return sqlTarget(use.Sink), &calls[0], calls[1:], limits
}

type sqlSourceRange struct {
	sqlTextExcerpt
	EndLine int `json:"end_line,omitempty"`
}

// Keep a literal block when two selected statements differ by exactly one
// newline. Never bridge a gap over comments, intervening code or another file.
func sqlInvocationExcerpts(u analysis.CandidateUse, kept []analysis.Evidence) []sqlSourceRange {
	var stop analysis.Evidence
	focused := false
	for _, e := range u.Context {
		if e.Kind == "sql_source" {
			focused = true
		}
		if e.Kind == "sql_source_end" {
			stop = e
		}
	}
	out := make([]sqlSourceRange, 0, len(kept))
	last := -1
	for _, e := range kept {
		sp := e.Span
		text := documentText(e)
		end := 0
		if focused {
			if stop.Span.File != "" && sqlTextContains(e, stop) && sqlTextContains(stop, u.Sink) {
				n := stop.Span.EndByte - sp.StartByte
				if n > 0 && n <= len(text) {
					text = text[:n]
					sp.EndByte = stop.Span.EndByte
					sp.EndLine = stop.Span.EndLine
				}
			}
			end = sp.EndLine
			if len(out) > 0 && last+1 == sp.StartByte {
				prev := &out[len(out)-1]
				if prev.File == sp.File && prev.EndLine+1 == sp.StartLine {
					prev.Text += "\n" + text
					prev.EndLine = end
					last = sp.EndByte
					continue
				}
			}
		}
		out = append(out, sqlSourceRange{sqlTextExcerpt{sp.File, sp.StartLine, text}, end})
		last = sp.EndByte
	}
	return out
}
