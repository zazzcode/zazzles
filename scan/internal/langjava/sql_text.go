package langjava

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

type javaSQLArgument struct {
	node   *sitter.Node
	inputs []*sitter.Node
	pieces []parse.SQLTextPiece
	deps   []analysis.Dependency
}

// Both the handler and helper bind only String formals. A fixed helper
// actual is a literal, so its text belongs in the statement, not a hole.
func (f *invocation) readSQLArgument(a *javaSQLArgument, node *sitter.Node) bool {
	src := f.handler.class.src
	switch node.Kind() {
	case "parenthesized_expression":
		children := codeChildren(node)
		return len(children) == 1 && f.readSQLArgument(a, children[0])
	case "binary_expression":
		op := node.ChildByFieldName("operator")
		return op != nil && op.Kind() == "+" &&
			f.readSQLArgument(a, node.ChildByFieldName("left")) &&
			f.readSQLArgument(a, node.ChildByFieldName("right"))
	case "identifier":
		bound, ok := f.values[src.text(node)]
		if !ok {
			return false
		}
		if bound.key == "" {
			if bound.node == nil || bound.node.Kind() != "string_literal" {
				return false
			}
			// A single helper actual may occur many times in its body.
			if bound.node.EndByte()-bound.node.StartByte() > maxExcerptBytes {
				return f.sqlTextGap(bound.node, "work_limit", "Java SQL helper literal exceeds the excerpt limit.")
			}
			return f.readSQLArgument(a, bound.node)
		}
		a.inputs = append(a.inputs, node)
		dep := bound.dep
		dep.Transfers = append(slices.Clone(dep.Transfers), src.evidence("sql_argument", node))
		a.deps = append(a.deps, dep)
		a.pieces = append(a.pieces, parse.SQLTextPiece{Hole: true})
		return true
	case "string_literal":
		raw := src.text(node)
		if len(raw) < 2 || raw[0] != '"' || raw[len(raw)-1] != '"' {
			return false
		}
		text := raw[1 : len(raw)-1]
		if strings.ContainsAny(text, "\\\"\r\n\x00") {
			return false
		}
		a.pieces = append(a.pieces, parse.SQLTextPiece{Text: text})
		return true
	}
	return false
}

// Only a single matching argument with fully read, side-effect-free
// operands can extend the straight-line prefix through a nested expression.
func (f *invocation) recordSQLText(m *method, call *sitter.Node, continuing bool) bool {
	src := m.class.src
	receiver := call.ChildByFieldName("object")
	if receiver == nil || receiver.Kind() != "identifier" || call.ChildByFieldName("type_arguments") != nil || src.unicodeEscape {
		return false
	}
	src.remaining -= int(call.DescendantCount())
	if src.remaining < 0 {
		return false
	}
	if call.EndByte()-call.StartByte() > maxExcerptBytes {
		return f.sqlTextGap(call, "work_limit", "Java SQL argument inspection exceeds the excerpt limit.")
	}
	nodes := codeChildren(call.ChildByFieldName("arguments"))
	if len(nodes) > maxArguments {
		return f.sqlTextGap(call, "work_limit", "Java call exceeds the argument inspection limit.")
	}
	args := make([]javaSQLArgument, len(nodes))
	statement, count := -1, 0
	for i, node := range nodes {
		args[i].node = node
		if !f.readSQLArgument(&args[i], node) {
			return false
		}
		count += len(args[i].deps)
		if parse.SQLStatementText(args[i].pieces).Matched {
			if statement >= 0 {
				return f.sqlTextGap(call, "java_sql_text_ambiguous", "More than one argument matches SQL text.")
			}
			statement = i
		}
	}
	if statement < 0 {
		return false
	}
	for i := range args {
		if i != statement && len(args[i].pieces) != 1 {
			return false
		}
	}
	if count > 0 && !f.addSQLText(m, call, args, statement) {
		return false
	}
	if !continuing {
		return true
	}
	// An accepted nested call can affect whether later reads run.
	for _, a := range args {
		for _, input := range a.inputs {
			f.notePrior(call, input, nil, f.values[src.text(input)])
		}
	}
	f.notePrior(call, receiver, nil, f.values[src.text(receiver)])
	return true
}

func (f *invocation) sqlTextGap(call *sitter.Node, kind, detail string) bool {
	src := f.handler.class.src
	f.out.Gaps = append(f.out.Gaps, analysis.Gap{Kind: kind, Detail: detail, At: parse.Span(src.file.Span.File, call)})
	return false
}

const sqlCallerLimit = "Java SQL caller evidence exceeds the excerpt limit."

func (f *invocation) addSQLText(m *method, call *sitter.Node, args []javaSQLArgument, statement int) bool {
	record := sqlRecord{
		src: m.class.src, ctx: f.ctx, handler: f.handler, call: call, args: args, statement: statement,
		scope: "Java HTTP handler and at most one same-class helper. SQL text and separate arguments have distinct roles.",
	}
	if f.via != nil {
		record.path = []visit{{f.via, m}}
	}
	use, ok := record.build()
	if !ok {
		return record.src.remaining >= 0 && f.sqlTextGap(call, "work_limit", sqlCallerLimit)
	}
	f.out.Uses = append(f.out.Uses, use)
	return true
}

// Both walks describe a call with SQL text here, so that the same evidence
// gives the same record.
type sqlRecord struct {
	src       *source
	ctx       *analysis.InvocationContext
	handler   *method
	path      []visit
	call      *sitter.Node
	args      []javaSQLArgument
	statement int
	limits    []analysis.Gap
	scope     string
}

// build fails when the work of the file is used up or when a signature or call
// on the path does not fit an excerpt.
func (r *sqlRecord) build() (analysis.CandidateUse, bool) {
	const kind = "sql_query_candidate"
	src, call := r.src, r.call
	src.remaining -= int(r.handler.node.ChildCount())
	for _, v := range r.path {
		src.remaining -= int(v.method.node.ChildCount())
	}
	params := r.handler.node.ChildByFieldName("parameters")
	if src.remaining < 0 || params.EndByte()-r.handler.node.StartByte() > maxExcerptBytes {
		return analysis.CandidateUse{}, false
	}
	var path, callers []analysis.Evidence
	for _, v := range r.path {
		helper, ok := v.evidence()
		if !ok {
			return analysis.CandidateUse{}, false
		}
		path, callers = append(path, helper[0]), append(callers, helper...)
	}
	sink := src.evidence(kind, call)
	name := call.ChildByFieldName("name")
	receiver := call.ChildByFieldName("object")
	if receiver == nil {
		receiver = name
	}
	binding := src.rangeEvidence("sink_binding", receiver, name)
	evidence := map[string][]analysis.Evidence{
		"sink_binding":     {binding},
		"invoked_callable": {src.rangeEvidence("invoked_callable", r.handler.node, params)},
		"control_flow":     append([]analysis.Evidence{sink}, callers...),
	}
	c := &analysis.Completeness{
		ClaimKind: "injection",
		Required:  []string{"input_source", "sink_binding", "invoked_callable", "control_flow"},
		Evidence:  evidence,
		Blockers:  []analysis.Gap{}, Coverage: append([]analysis.Gap{}, r.limits...), Judged: r.limits,
		Scope: r.scope,
	}
	use := analysis.CandidateUse{
		Kind: kind, Sink: sink, EntryID: r.ctx.EntryID, InvocationContextID: r.ctx.ID,
		APIModel:     analysispacks.SQLContract(analysispacks.SQLTextContract),
		Context:      append([]analysis.Evidence{binding}, callers...),
		Completeness: c, Assessment: analysis.Assessment{Status: "not_run"}, CallPath: path,
	}
	use.ID = parse.SnapshotID("candidate", sink, r.ctx.ID, kind+analysis.CallPathKey(use.CallPath))
	for i, a := range r.args {
		role, slot := "bound_parameters", parse.SQLTextParametersSlot
		if i == r.statement {
			role, slot = "query_text", parse.SQLTextSlot
		}
		evidence[role] = append(evidence[role], src.evidence(role, a.node))
		for _, dep := range a.deps {
			dep.SinkSlot = slot
			use.Dependencies = append(use.Dependencies, dep)
			evidence["input_source"] = append(evidence["input_source"], dep.Source)
		}
	}
	query, text := evidence["query_text"][0], r.args[r.statement]
	if shape, ok := parse.SQLTextPlacementEvidence(text.pieces, query.Span); ok {
		evidence[parse.SQLTextPlacementKind] = []analysis.Evidence{shape}
	} else if len(text.deps) > 0 && text.pieces != nil {
		gap := analysis.Gap{Kind: "work_limit", Detail: "SQL statement placement exceeds the evidence limit.", At: query.Span}
		c.Coverage = append(c.Coverage, gap)
		c.Judged = append(c.Judged, gap)
	}
	src.attachSQLSource(&use)
	return use, true
}
