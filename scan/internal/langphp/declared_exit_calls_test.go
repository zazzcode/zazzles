package langphp

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func exitBody(t *testing.T, source, helper string) (*phpFlow, *sitter.Node, phpValue) {
	t.Helper()
	s, m, _, target, args := phpWitnessHarness(t, helper+"function f($a,$b){"+source+"}")
	if m.tree.RootNode().HasError() || target.fn == nil {
		t.Fatalf("invalid example %q", source)
	}
	body := phpField(target.fn, "body")
	if body == nil || body.NamedChildCount() == 0 {
		t.Fatal("missing body")
	}
	return newPHPWitnessFlow(s, m), body, args[0]
}

// The last call may stop this branch even when the statement reader
// requires an unqualified name. A following statement changes the answer.
func TestPHPExitLast(t *testing.T) {
	for _, tc := range []struct {
		body string
		want bool
	}{
		{"die();", true}, {`\DiE();`, true}, {`\EXIT();`, true},
		{`N\exit();`, false}, {`N\die();`, false}, {`\die(); echo 'tail';`, false},
		{"$o->die();", false}, {"C::exit();", false}, {"die;", false}, {"other();", false},
	} {
		t.Run(tc.body, func(t *testing.T) {
			f, body, _ := exitBody(t, tc.body, "")
			if phpSkips(body) {
				t.Fatal("earlier skip would mask the call check")
			}
			if got := f.authzExits(body); got != tc.want {
				t.Errorf("last statement exit = %t", got)
			}
		})
	}
}

func exitResponse(t *testing.T, m *phpModule, token string) []analysis.BranchResponse {
	t.Helper()
	if token == "" {
		return nil
	}
	i := strings.Index(string(m.src), token)
	if i < 0 || i != strings.LastIndex(string(m.src), token) {
		t.Fatalf("expected one %q in source", token)
	}
	result := analysis.BranchResponse{Kind: analysis.ResponseBody, Literal: strings.Trim(token, "'"),
		Span: analysis.Span{File: m.file, StartLine: 1, EndLine: 1, StartByte: i, EndByte: i + len(token)}}
	if token == "$value" {
		result.Kind = analysis.ResponseUnresolved
		result.Literal = ""
	}
	return []analysis.BranchResponse{result}
}

var phpExitExamples = []string{"die", "exit"}

// A standalone exit is syntax. A returned exit has a real call child.
// Probe that child directly, independently of the branch taken for return.
func TestPHPExitCall(t *testing.T) {
	for _, name := range append([]string{"DiE", "EXIT"}, phpExitExamples...) {
		for _, tc := range []struct{ args, token string }{
			{"", ""}, {"'begin','end'", "'begin'"}, {"$value,'end'", "$value"},
		} {
			t.Run(name+"("+tc.args+")", func(t *testing.T) {
				f, body, _ := exitBody(t, "return "+name+"("+tc.args+");", "")
				stmt := body.NamedChild(0)
				call := stmt.NamedChild(0)
				if stmt.Kind() != "return_statement" || call == nil || call.Kind() != "function_call_expression" || f.callName(call) != name {
					t.Fatal("missing returned call")
				}
				if !phpExitCall(f.module, call) || f.mapCode().Step(call) != parse.Leaves {
					t.Error("call must leave")
				}
				if !f.terminatingCall(stmt) {
					t.Error("single child predicate missed call")
				}
				got, ok := statementResponse(f.module, call)
				if !ok || !reflect.DeepEqual(got, exitResponse(t, f.module, tc.token)) {
					t.Errorf("response = %+v, %t", got, ok)
				}
			})
		}
	}
}

func TestPHPExitStatements(t *testing.T) {
	for _, tc := range []struct {
		expr, kind, token string
		stop, call        bool
	}{
		{"DiE('begin')", "expression_statement", "'begin'", true, true},
		{"die()", "expression_statement", "", true, true},
		{"EXIT('begin')", "exit_statement", "'begin'", true, false},
		{"exit", "exit_statement", "", true, false},
		{`\die('begin')`, "expression_statement", "'tail'", false, false},
		{`\exit('begin')`, "expression_statement", "'tail'", false, false},
		{`N\die('begin')`, "expression_statement", "'tail'", false, false},
		{"$o->die('begin')", "expression_statement", "'tail'", false, false},
		{"other('begin')", "expression_statement", "'tail'", false, false},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			f, body, _ := exitBody(t, tc.expr+"; echo 'tail';", "")
			stmts := statementList(body)
			if len(stmts) != 2 || stmts[0].Kind() != tc.kind || stmts[1].Kind() != "echo_statement" {
				t.Fatal("unexpected statements")
			}
			first := stmts[0]
			got, stop := collectResponses(f.module, stmts)
			if stop != tc.stop || !reflect.DeepEqual(got, exitResponse(t, f.module, tc.token)) {
				t.Errorf("responses = %+v, stop = %t", got, stop)
			}
			if tc.kind == "expression_statement" {
				if first.NamedChildCount() != 1 {
					t.Fatal("expected single child")
				}
				child := first.NamedChild(0)
				if phpExitCall(f.module, child) != tc.call {
					t.Error("wrong call decision")
				}
				if _, ok := statementResponse(f.module, child); ok != tc.call {
					t.Errorf("response recognized = %t", ok)
				}
			}
			if f.terminatingCall(first) != tc.call {
				t.Error("wrong single call decision")
			}
			if f.phpRejectingDeserializationBranch(first) != tc.stop {
				t.Error("wrong branch decision")
			}
			if f.readStmt(first) != tc.stop {
				t.Error("wrong statement decision")
			}
		})
	}
}

func TestPHPExitShadow(t *testing.T) {
	for _, name := range phpExitExamples {
		t.Run(name, func(t *testing.T) {
			helper := "function " + name + "($x){return $x;}"
			f, body, arg := exitBody(t, "return "+name+"($a);", helper)
			stmt := body.NamedChild(0)
			call := stmt.NamedChild(0)
			if f.module.funcs[name] == nil || f.builtin(name) || call == nil || f.callName(call) != name {
				t.Fatal("expected a local function and its call")
			}
			if f.terminatingCall(stmt) || !phpExitCall(f.module, call) {
				t.Error("only the terminating call requires a builtin")
			}
			if len(arg.deps) != 1 {
				t.Fatal("missing argument dependency")
			}
			got := f.callValues(call, phpArgs(call), []phpValue{arg}, arg)
			if !reflect.DeepEqual(got, phpValue{}) {
				t.Errorf("local helper displaced empty result: %+v", got)
			}
		})
	}
	f, body, _ := exitBody(t, "DiE($a);", "function die($x){return $x;}")
	stmt := body.NamedChild(0)
	if f.module.funcs["die"] == nil || f.builtin("die") || stmt.Kind() != "expression_statement" || phpSkips(body) {
		t.Fatal("missing shadowed expression")
	}
	if !f.authzExits(body) || f.terminatingCall(stmt) || f.phpRejectingDeserializationBranch(body) || f.readStmt(stmt) {
		t.Error("local definition changed the wrong decision")
	}
}

func TestPHPExitValues(t *testing.T) {
	for _, tc := range []struct {
		name  string
		empty bool
	}{
		{"die", true}, {"exit", true}, {`\die`, true}, {`\exit`, true},
		{"DiE", false}, {"EXIT", false}, {`\DiE`, false}, {`\EXIT`, false},
		{`N\exit`, false}, {`N\die`, false}, {"dieX", false}, {"exitX", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, call, v := declaredBuiltinCall(t, tc.name)
			if f.callName(call) != tc.name || len(phpArgs(call)) != 1 {
				t.Fatal("wrong call")
			}
			if tc.empty {
				if !reflect.DeepEqual(v, phpValue{}) {
					t.Errorf("want empty result, got %+v", v)
				}
				return
			}
			if len(v.deps) != 1 || v.deps[0].dep.Source.Kind != "input_source" || v.deps[0].protection != "unknown" || len(v.gaps) != 1 || v.gaps[0].Kind != "php_call_unresolved" {
				t.Fatalf("lost fallback: %+v", v)
			}
			transfers := v.deps[0].dep.Transfers
			if len(transfers) != 1 || transfers[0].Kind != "call_argument_dependency" {
				t.Errorf("unexpected transfers %+v", transfers)
			}
		})
	}
}

func TestPHPExitSteps(t *testing.T) {
	for _, tc := range []struct {
		expr, kind string
		step       parse.Step
	}{
		{"DiE", "expression_statement", parse.Leaves}, {"dieX", "expression_statement", parse.Block},
		{"die()", "expression_statement", parse.Block}, {"exit", "exit_statement", parse.Leaves},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			f, body, _ := exitBody(t, tc.expr+";", "")
			stmt := body.NamedChild(0)
			step := f.mapCode().Step
			if stmt.Kind() != tc.kind || step(stmt) != tc.step {
				t.Fatalf("unexpected %s step %v", stmt.Kind(), step(stmt))
			}
			if tc.expr == "die()" && step(stmt.NamedChild(0)) != parse.Leaves {
				t.Error("call child should leave")
			}
		})
	}
}

// Measure the callers with pre-parsed hits and misses. Keep the call
// arguments empty so repeated dispatch cannot accumulate flow evidence.
func BenchmarkPHPExit(b *testing.B) {
	root := b.TempDir()
	source := []byte(`<?php function f(){die(); DiE(); \exit(); other(); return exit();}`)
	if err := os.WriteFile(filepath.Join(root, "index.php"), source, 0600); err != nil {
		b.Fatal(err)
	}
	s, err := newPHPSet(root)
	if err != nil {
		b.Fatal(err)
	}
	defer s.close()
	m := s.modules["index.php"]
	f := newPHPWitnessFlow(s, m)
	stmts := statementList(phpField(m.funcs["f"], "body"))
	var calls []*sitter.Node
	for _, stmt := range stmts {
		n := stmt.NamedChild(0)
		if n == nil || n.Kind() != "function_call_expression" {
			b.Fatal("missing call")
		}
		calls = append(calls, n)
	}
	if len(calls) != 5 || !f.terminatingCall(stmts[0]) || f.terminatingCall(stmts[2]) || !phpExitCall(m, calls[4]) {
		b.Fatal("unexpected calls")
	}
	b.Run("Statement", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; b.Loop(); i++ {
			f.terminatingCall(stmts[i%4])
		}
	})
	b.Run("Response", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; b.Loop(); i++ {
			statementResponse(m, calls[i%len(calls)])
		}
	})
	b.Run("Values", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; b.Loop(); i++ {
			f.callValues(calls[i%len(calls)], nil, nil, phpValue{})
		}
	})
}
