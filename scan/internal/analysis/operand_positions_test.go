package analysis_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

func operandEvidence(kind, text string, start int) analysis.Evidence {
	return analysis.Evidence{Kind: kind, Text: text, Span: analysis.Span{File: "app.js", StartLine: 1, EndLine: 1, StartByte: start, EndByte: start + len(text)}}
}

func operandDependency(start int, slot string) analysis.Dependency {
	return analysis.Dependency{SinkSlot: slot, Source: operandEvidence("input_source", "req.query.v", start),
		Transfers: []analysis.Evidence{operandEvidence("expression", "'x' + req.query.v", start-6)}}
}

// TestOperandPositionProjection: the projection restates today's roles as
// existing_fact entries and adds the single context of a rendering use.
func TestOperandPositionProjection(t *testing.T) {
	strp := func(s string) *string { return &s }
	uses := []analysis.CandidateUse{
		{Kind: "sql_query_candidate", Dependencies: []analysis.Dependency{operandDependency(10, "sql_text")}},
		{Kind: "command_execution_candidate", Dependencies: []analysis.Dependency{operandDependency(10, ""), operandDependency(40, "")},
			Command: &analysis.CommandFacts{Paths: []analysis.CommandPath{{Dependency: 0, Operand: "argument:*"}, {Dependency: 1, Operand: "shell_command"}}}},
		{Kind: "path_traversal_candidate", Dependencies: []analysis.Dependency{operandDependency(10, "")},
			Path: &analysis.PathFacts{Paths: []analysis.PathFlow{{Dependency: 0, Operand: "path"}}}},
		{Kind: "xss_candidate", Dependencies: []analysis.Dependency{operandDependency(10, ""), operandDependency(40, "")},
			XSS: &analysis.XSSFacts{OutputContext: "mixed", Paths: []analysis.XSSPath{{Dependency: 0, OutputContext: "html_attribute"}, {Dependency: 1, OutputContext: "html_text"}}}},
		{Kind: "xss_candidate", Dependencies: []analysis.Dependency{operandDependency(10, "")}, XSS: &analysis.XSSFacts{OutputContext: "url"}},
		{Kind: "xss_candidate", Dependencies: []analysis.Dependency{operandDependency(10, "")}, XSS: &analysis.XSSFacts{OutputContext: "mixed"}},
		{Kind: "xss_data_candidate", Dependencies: []analysis.Dependency{operandDependency(10, "")}, XSS: &analysis.XSSFacts{OutputContext: "api_json"}},
	}
	want := [][]string{
		{"0 sql_text existing_fact"},
		{"1 shell_command existing_fact"},
		{"0 path existing_fact"},
		{"0 html_attribute existing_fact", "1 html_text existing_fact"},
		{"0 url xss_context"},
		nil,
		nil,
	}
	before := make([][]analysis.ClaimOperand, len(uses))
	r := &analysis.AnalysisReport{Uses: slices.Clone(uses)}
	for i := range r.Uses {
		r.Uses[i].ID = "u" + strconv.Itoa(i)
		before[i] = describeOperands(r.Uses[i])
	}
	analysis.ProjectOperandPositions(r)
	if err := analysis.ValidateOperandPositions(r); err != nil {
		t.Fatal(err)
	}
	for i, u := range r.Uses {
		var got []string
		for _, p := range u.OperandPositions {
			if p.KeyPath != nil || p.Reason != nil || p.Slot == nil || *p.Slot != p.Position || p.At != u.Dependencies[p.Dependency].Transfers[0] {
				t.Errorf("use %d: malformed projected entry %+v", i, p)
			}
			got = append(got, strconv.Itoa(p.Dependency)+" "+*p.Slot+" "+p.Read)
		}
		if !slices.Equal(got, want[i]) {
			t.Errorf("use %d: got %q, want %q", i, got, want[i])
		}
		after := describeOperands(u)
		if i == 4 {
			if !slices.Equal(after[0].Roles, []string{"url"}) || len(before[i][0].Roles) != 0 {
				t.Errorf("single-context rendering use roles %v -> %v", before[i], after)
			}
			continue
		}
		if !slices.EqualFunc(before[i], after, func(a, b analysis.ClaimOperand) bool { return slices.Equal(a.Roles, b.Roles) }) {
			t.Errorf("use %d: projected entries changed today's roles %v -> %v", i, before[i], after)
		}
	}
	// A literal-argument entry suppresses the projection and is validated
	// against the use's own contract.
	literal := analysis.CandidateUse{ID: "doc", Kind: "nosql_query_candidate", Dependencies: []analysis.Dependency{operandDependency(10, "")},
		APIModel: &analysis.APIModel{ID: analysis.DocumentOperandContract}}
	literal.OperandPositions = []analysis.OperandPosition{{Slot: strp("filter"), Position: "field_value", KeyPath: []string{"k"}, At: literal.Dependencies[0].Source, Read: analysis.OperandReadLiteral}}
	r = &analysis.AnalysisReport{Uses: []analysis.CandidateUse{literal}}
	analysis.ProjectOperandPositions(r)
	if err := analysis.ValidateOperandPositions(r); err != nil || len(r.Uses[0].OperandPositions) != 1 {
		t.Fatalf("literal entry: %v %+v", err, r.Uses[0].OperandPositions)
	}
	other := literal
	other.APIModel = &analysis.APIModel{ID: "marsdb-collection-v1"}
	if err := analysis.ValidateOperandPositions(&analysis.AnalysisReport{Uses: []analysis.CandidateUse{other}}); err == nil {
		t.Fatal("a literal-argument entry on another contract was accepted")
	}
}

// describeOperands returns a use's descriptor operands through the public
// claim projection.
func describeOperands(u analysis.CandidateUse) []analysis.ClaimOperand {
	r := &analysis.AnalysisReport{Uses: []analysis.CandidateUse{u}, Findings: []analysis.Finding{{ID: "f", UseID: u.ID}}}
	return analysis.DescribeClaims(r, nil)[0].Descriptor.Operands
}

// TestClaimDescriptorOperandUnrecorded: operand_unrecorded is absent where
// every dependency has a role and present for a dependency with only a
// null-slot entry, and for a use without dependencies.
func TestClaimDescriptorOperandUnrecorded(t *testing.T) {
	strp := func(s string) *string { return &s }
	doc := func(slots ...*string) analysis.CandidateUse {
		u := analysis.CandidateUse{ID: "doc", Kind: "nosql_query_candidate", APIModel: &analysis.APIModel{ID: analysis.DocumentOperandContract}}
		for i, slot := range slots {
			d := operandDependency(10+40*i, "")
			u.Dependencies = append(u.Dependencies, d)
			p := analysis.OperandPosition{Dependency: i, Slot: slot, Position: "whole", KeyPath: []string{}, At: d.Source, Read: analysis.OperandReadLiteral}
			if slot == nil {
				p.Position, p.KeyPath, p.Reason = "unknown", nil, strp("slot_unknown")
			}
			u.OperandPositions = append(u.OperandPositions, p)
		}
		return u
	}
	for _, tc := range []struct {
		name string
		use  analysis.CandidateUse
		want bool
	}{
		{"every dependency located", doc(strp("filter"), strp("update")), false},
		{"one dependency without a slot", doc(strp("filter"), nil), true},
		{"no dependency", analysis.CandidateUse{ID: "doc", Kind: "nosql_query_candidate"}, true},
		{"no saved positions", func() analysis.CandidateUse { u := doc(strp("filter")); u.OperandPositions = nil; return u }(), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := analysis.ValidateOperandPositions(&analysis.AnalysisReport{Uses: []analysis.CandidateUse{tc.use}}); err != nil {
				t.Fatal(err)
			}
			r := &analysis.AnalysisReport{Uses: []analysis.CandidateUse{tc.use}, Findings: []analysis.Finding{{ID: "f", UseID: tc.use.ID}}}
			unknowns := analysis.DescribeClaims(r, nil)[0].Descriptor.Unknowns
			if slices.Contains(unknowns, "operand_unrecorded") != tc.want {
				t.Fatalf("unknowns %v", unknowns)
			}
		})
	}
}

// TestOperandVocabularySchemaParity holds the scanner's vocabularies equal to
// the saved findings schema, and the rendering contexts equal to every single
// context the XSS adapters emit.
func TestOperandVocabularySchemaParity(t *testing.T) {
	schema := readSchemaJSON(t, "../../../docs/scan/schema/zazzles.scan.findings.v4.schema.json").(map[string]any)
	defs := schema["$defs"].(map[string]any)
	enum := func(name string) []string {
		var out []string
		for _, v := range defs[name].(map[string]any)["enum"].([]any) {
			out = append(out, v.(string))
		}
		return out
	}
	for name, values := range map[string][]string{
		"operandRead": analysis.OperandReads, "operandDocumentSlot": analysis.OperandDocumentSlots,
		"operandOutputContext": analysis.OperandOutputContexts, "operandDocumentPosition": analysis.OperandDocumentPositions,
		"operandUnknownReason": analysis.OperandUnknownReasons,
	} {
		if !slices.Equal(enum(name), values) {
			t.Errorf("%s: schema %v, scanner %v", name, enum(name), values)
		}
	}
	if analysis.DocumentOperandContract != analysispacks.MongoDBDocumentContract {
		t.Error("document operand contract differs from the native MongoDB contract")
	}
	emitted := adapterOutputContexts(t)
	for value, where := range emitted {
		if value != "" && value != "mixed" && value != "unknown" && !slices.Contains(analysis.OperandOutputContexts, value) {
			t.Errorf("an XSS adapter emits context %q (%s), not in the vocabulary", value, where)
		}
	}
	for _, value := range analysis.OperandOutputContexts {
		if emitted[value] == "" {
			t.Errorf("vocabulary context %q is not emitted by any adapter", value)
		}
	}
}

// adapterOutputContexts reads the rendering contexts literally written by the
// adapters: the context argument of recordXSS, values assigned to a context
// variable or an output-context field, and the results of the functions that
// classify a context.
func adapterOutputContexts(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	add := func(e ast.Expr, where string) {
		if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			value, err := strconv.Unquote(lit.Value)
			if err != nil {
				t.Fatal(err)
			}
			out[value] = where
		}
	}
	contextTarget := func(e ast.Expr) bool {
		switch x := e.(type) {
		case *ast.Ident:
			return x.Name == "context"
		case *ast.SelectorExpr:
			return x.Sel.Name == "OutputContext" || x.Sel.Name == "outputContext"
		}
		return false
	}
	for _, dir := range []string{"langjs", "langphp", "langpy", "parse"} {
		files, err := filepath.Glob(filepath.Join("..", dir, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no sources in %s: %v", dir, err)
		}
		for _, path := range files {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			where := filepath.Base(path)
			ast.Inspect(file, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.FuncDecl:
					if strings.HasSuffix(x.Name.Name, "OutputContext") || x.Name.Name == "trustBypassContext" {
						ast.Inspect(x.Body, func(m ast.Node) bool {
							if r, ok := m.(*ast.ReturnStmt); ok && len(r.Results) == 1 {
								add(r.Results[0], where)
							}
							return true
						})
					}
				case *ast.CallExpr:
					if s, ok := x.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "recordXSS" && len(x.Args) > 2 {
						add(x.Args[2], where)
					}
				case *ast.AssignStmt:
					for i, target := range x.Lhs {
						if contextTarget(target) && i < len(x.Rhs) {
							add(x.Rhs[i], where)
						}
					}
				case *ast.KeyValueExpr:
					if k, ok := x.Key.(*ast.Ident); ok && k.Name == "OutputContext" {
						add(x.Value, where)
					}
				}
				return true
			})
		}
	}
	return out
}
