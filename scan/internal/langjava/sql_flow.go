package langjava

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// recordSQL records a call that takes SQL statement text when an input is in the
// text or in another argument. The text decides, not the receiver.
func (f *flow) recordSQL(call *sitter.Node, nodes []*sitter.Node, values []value) {
	if !slices.ContainsFunc(values, func(v value) bool { return len(v.inputs) > 0 }) {
		return
	}
	if len(nodes) > maxArguments {
		f.gap("work_limit", call, "Java call exceeds the argument inspection limit.")
		return
	}
	statement := -1
	for i, v := range values {
		if !f.holdsStatement(v) {
			continue
		}
		if statement >= 0 {
			f.gap("java_sql_text_ambiguous", call, "More than one argument matches SQL text.")
			return
		}
		statement = i
	}
	if statement < 0 {
		return
	}
	if call.EndByte()-call.StartByte() > maxExcerptBytes {
		f.gap("work_limit", call, "Java SQL argument inspection exceeds the excerpt limit.")
		return
	}
	record := sqlRecord{
		src: f.src, ctx: f.ctx, handler: f.handler, path: f.path, call: call, statement: statement,
		scope: "Java HTTP handler and methods of its class to a depth of three. SQL text and separate arguments have distinct roles.",
	}
	var carried value
	for i, v := range values {
		record.args = append(record.args, f.sqlArgument(nodes[i], v))
		carried.addGap(v.gaps...)
	}
	texts := values[statement].alternatives()
	if len(texts) == 1 && !texts[0].partial {
		record.args[statement].pieces = texts[0].pieces
	}
	record.limits = slices.Concat(carried.gaps, f.limits, f.unread)
	if len(texts) > 1 || texts[0].partial || texts[0].open {
		record.limits = append(record.limits, analysis.Gap{Kind: "java_sql_text_unread", At: parse.Span(f.src.file.Span.File, nodes[statement]),
			Detail: "A part of the SQL statement text was not read, or the text differs between branches."})
	}
	if use, ok := record.build(); ok {
		if !f.written.uses[use.ID] {
			f.written.uses[use.ID] = true
			f.out.Uses = append(f.out.Uses, use)
			for _, g := range record.limits {
				if g.Kind == loopGap {
					f.write(g) // Only a loop that a record depends on is reported.
				}
			}
		}
	} else if f.src.remaining >= 0 {
		f.gap("work_limit", call, sqlCallerLimit)
	}
}

func (f *flow) holdsStatement(v value) bool {
	for _, t := range v.texts {
		for _, p := range t.pieces {
			f.spend(len(p.Text) / 16)
		}
		if parse.SQLStatementText(t.pieces).Matched {
			return true
		}
	}
	return false
}

func (f *flow) sqlArgument(node *sitter.Node, v value) javaSQLArgument {
	a := javaSQLArgument{node: node}
	for _, in := range v.inputs {
		at := in.at
		if at == nil {
			at = node
		}
		a.deps = append(a.deps, analysis.Dependency{Source: *in.source, Transfers: append(in.transfers(), f.src.evidence("sql_argument", at))})
	}
	return a
}
