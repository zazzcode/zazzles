package langphp

import (
	"strconv"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// sqlTextState lets the call hook track one record per statement across calls.
// The first call carrying a value anchors the record. Later bindings update it
// in place. A statement already recorded by a contract stays with that contract.
type sqlTextState struct {
	assigns    map[string][]sqlTextAssign
	statements map[string]*sqlTextStatement
	absorbed   map[string]bool
	// read is the state of the syntax read in progress; consts indexes the
	// top-level const declarations of the scanned files.
	read   *sqlTextRead
	consts map[string][]sqlTextConstRef
}

// sqlTextStatement is one statement's record under construction.
type sqlTextStatement struct {
	useID  string
	module *phpModule
	sink   *sitter.Node
	// text is the statement text value; textInSlot says its dependencies belong
	// to slot sql_text (the text was an argument of the recorded call).
	text       phpValue
	textInSlot bool
	params     phpValue
	// query is the query_text evidence; prepared is extra context evidence.
	query    []analysis.Evidence
	prepared []analysis.Evidence
	// pieces are the pieces of the text argument as read (holes in place); defs
	// are the definitions they were read from.
	pieces []parse.SQLTextPiece
	defs   []sqlTextDef
	// fragment names a call that gets a part of a statement (sql_fragment.go).
	fragment string
}

type sqlTextAssign struct {
	end   uint
	op    string
	right *sitter.Node
}

func (s *phpSet) sqlTextStateInit() *sqlTextState {
	if s.sqlText == nil {
		s.sqlText = &sqlTextState{assigns: map[string][]sqlTextAssign{}, statements: map[string]*sqlTextStatement{}, absorbed: map[string]bool{}}
	}
	return s.sqlText
}

func sqlTextPos(b uint) string { return strconv.FormatUint(uint64(b), 10) }

// sqlTextAssignedTo returns the assignment `$name = <call n>` that a call is
// the whole right side of.
func sqlTextAssignedTo(n *sitter.Node) *sitter.Node {
	p := n.Parent()
	if p == nil || p.Kind() != "assignment_expression" {
		return nil
	}
	if r := phpField(p, "right"); r == nil || r.StartByte() != n.StartByte() || r.EndByte() != n.EndByte() {
		return nil
	}
	if l := phpField(p, "left"); l != nil && l.Kind() == "variable_name" {
		return p
	}
	return nil
}

func sqlTextContractRecordKind(kind string) bool {
	return kind == "sql_query_candidate" || kind == "nosql_query_candidate"
}

// sqlTextContractStatement reports a statement a contract records at execute():
// the prepared text was built from values, or a bound value carries a
// dependency.
func sqlTextContractStatement(rv phpValue) bool {
	if rv.binding != "db_statement" || rv.sqlText == nil {
		return false
	}
	if rv.sqlText.built {
		return true
	}
	for _, p := range rv.sqlParams {
		if len(p.deps) > 0 {
			return true
		}
	}
	return false
}

// sqlTextCall is the hook, run after the contract paths of a call. before is
// the number of records when the call began, so a record made inside the call
// (a contract, or a helper the call expanded) is seen.
func (f *phpFlow) sqlTextCall(n *sitter.Node, nodes []*sitter.Node, values []phpValue, result phpValue, before int) {
	if n == nil || f.module == nil || f.report == nil || len(nodes) == 0 || len(values) < len(nodes) {
		return
	}
	if n.Kind() == "function_call_expression" {
		// A formatting or joining call builds the text; the call that takes the
		// text is the operation.
		switch sqlTextBuiltinName(f.module, n) {
		case "sprintf", "vsprintf", "implode", "join":
			return
		}
	}
	anyDeps := false
	for _, v := range values {
		if len(v.deps) > 0 {
			anyDeps = true
			break
		}
	}
	if !anyDeps {
		return
	}
	m := f.module
	for _, old := range f.report.Uses[min(before, len(f.report.Uses)):] {
		if sqlTextContractRecordKind(old.Kind) && old.EntryID == f.invocation.EntryID {
			return
		}
	}
	sink := m.evidence("sql_query_candidate", n)
	for _, old := range f.report.Uses {
		if sqlTextContractRecordKind(old.Kind) && old.EntryID == f.invocation.EntryID && old.Sink.Span == sink.Span {
			return
		}
	}
	st := f.set.sqlTextStateInit()
	callKey := f.invocation.ID + "\x00" + m.file + "\x00" + sqlTextPos(n.StartByte())
	if st.absorbed[callKey] {
		return
	}

	textIdx := -1
	var textPieces []parse.SQLTextPiece
	var textDefs []sqlTextDef
	for i, node := range nodes {
		if ok, p, d := f.sqlTextArgument(node, values[i], n.StartByte()); ok {
			textIdx, textPieces, textDefs = i, p, d
			break
		}
	}
	fragment := ""
	if textIdx < 0 {
		if p, d, ok := f.sqlFragment(n, nodes, values); ok {
			textIdx, textPieces, textDefs, fragment = 0, p, d, f.callName(n)
		}
	}
	if textIdx >= 0 {
		if result.binding != "" || result.sqlText != nil {
			// A tracked statement or result: the contract paths own the call.
			return
		}
		params := phpValue{}
		for i, v := range values {
			if i != textIdx {
				params = phpCombine(params, phpSlot(v, parse.SQLTextParametersSlot))
			}
		}
		if len(values[textIdx].deps) == 0 && len(params.deps) == 0 {
			return
		}
		s := &sqlTextStatement{module: m, sink: n, text: values[textIdx], textInSlot: true, params: params, query: []analysis.Evidence{m.evidence("query_text", nodes[textIdx])}, pieces: textPieces, defs: textDefs, fragment: fragment}
		st.absorbed[callKey] = true
		f.sqlTextEmit(s)
		if assignment := sqlTextAssignedTo(n); assignment != nil && fragment == "" {
			st.statements[f.sqlTextStatementKey(m, phpText(m, phpField(assignment, "left")), assignment.EndByte())] = s
		}
		return
	}

	// Prepared then bound: the call carries values; the statement is a variable
	// that holds the text, as the receiver or as an argument.
	var carriers []*sitter.Node
	method := ""
	var receiver *sitter.Node
	if n.Kind() == "member_call_expression" {
		method = phpText(m, phpField(n, "name"))
		if obj := phpField(n, "object"); obj != nil && obj.Kind() == "variable_name" {
			receiver = obj
			carriers = append(carriers, obj)
		}
	}
	for _, node := range nodes {
		if node.Kind() == "variable_name" {
			carriers = append(carriers, node)
		}
	}
	for _, node := range carriers {
		rv := f.eval(node)
		if node == receiver && rv.binding == "db_statement" && (method == "bindParam" || method == "bindValue") {
			// The contract records the statement at execute().
			continue
		}
		if sqlTextContractStatement(rv) || (rv.sqlText != nil && rv.binding != "db_statement") {
			// A statement a contract tracks (a Doctrine statement, or a prepared
			// one with bound values) is recorded by the contract where it runs.
			continue
		}
		s, key := f.sqlTextResolveStatement(node, n.StartByte(), rv)
		if key == "" {
			continue
		}
		if prior := st.statements[key]; prior != nil {
			s = prior
		}
		params := s.params
		added := false
		for i, v := range values {
			if nodes[i] == node {
				continue
			}
			params = phpCombine(params, phpSlot(v, parse.SQLTextParametersSlot))
			if len(v.deps) > 0 {
				added = true
			}
		}
		if !added {
			continue
		}
		params.gaps = phpMergeGaps(params.gaps, nil)
		s.params = params
		st.absorbed[callKey] = true
		st.statements[key] = s
		if s.useID == "" {
			s.module, s.sink = m, n
		}
		f.sqlTextEmit(s)
		return
	}
}

func (f *phpFlow) sqlTextStatementKey(m *phpModule, name string, end uint) string {
	return f.invocation.ID + "\x00" + m.file + "\x00" + name + "\x00" + sqlTextPos(end)
}

// sqlTextResolveStatement finds the text of the statement a variable holds at a
// call, from the value a contract tracked or from the assignment before the
// call. The key identifies the statement: its variable and the assignment that
// made it. An empty key means the variable holds no SQL statement.
func (f *phpFlow) sqlTextResolveStatement(node *sitter.Node, before uint, rv phpValue) (*sqlTextStatement, string) {
	m := f.module
	scope := sqlTextScopeNode(node)
	name := phpText(m, node)
	var assign *sqlTextAssign
	if scope != nil {
		for _, a := range f.sqlTextAssigns(m, scope, name) {
			if a.end > before {
				continue
			}
			a := a
			assign = nil
			if a.op == "=" && a.right != nil {
				assign = &a
			}
		}
	}
	tracked := rv.binding == "db_statement" && rv.sqlText != nil
	if assign != nil {
		key := f.sqlTextStatementKey(m, name, assign.end)
		if tracked && sqlTextValueMatches(*rv.sqlText) {
			s := &sqlTextStatement{module: m, text: *rv.sqlText, query: append([]analysis.Evidence{}, rv.sqlTextEvidence...), prepared: append([]analysis.Evidence{}, rv.sqlTextEvidence...)}
			s.pieces, s.defs = f.sqlTextTrackedPieces(m, assign.right, assign.end, *rv.sqlText)
			if len(s.query) == 0 {
				s.query = []analysis.Evidence{m.evidence("query_text", node)}
			}
			return s, key
		}
		right := assign.right
		switch right.Kind() {
		case "member_call_expression", "scoped_call_expression", "function_call_expression":
			for _, a := range phpArgs(right) {
				if pieces, defs := f.sqlTextRootRead(m, a, assign.end); sqlTextPiecesMatch(pieces) {
					return &sqlTextStatement{module: m, query: []analysis.Evidence{m.evidence("query_text", a)}, pieces: pieces, defs: defs}, key
				}
			}
		}
		return nil, ""
	}
	if tracked && sqlTextValueMatches(*rv.sqlText) {
		scopeStart := uint(0)
		if scope != nil {
			scopeStart = scope.StartByte()
		}
		s := &sqlTextStatement{module: m, text: *rv.sqlText, query: append([]analysis.Evidence{}, rv.sqlTextEvidence...), prepared: append([]analysis.Evidence{}, rv.sqlTextEvidence...)}
		s.pieces = sqlTextMatchingPieces(*rv.sqlText)
		if len(s.query) == 0 {
			s.query = []analysis.Evidence{m.evidence("query_text", node)}
		}
		return s, f.sqlTextStatementKey(m, name, scopeStart)
	}
	return nil, ""
}
