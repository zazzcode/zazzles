package langjava

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"unicode/utf8"

	sitter "github.com/tree-sitter/go-tree-sitter"
	java "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

const (
	maxSourceBytes  = 2 << 20
	maxNodes        = 250000
	maxDepth        = 512
	maxExcerptBytes = 256
)

var returns = parse.ReturnGrammar{
	Return: "return_statement",
	Value: map[string][]parse.Operand{
		"parenthesized_expression": parse.AnyOperand,
		"cast_expression":          {{Field: "value"}},
	},
}

// RunWithRegistrations inventories callables, follows supported HTTP handler
// inputs and returns the collector rows used by the debug listing.
// A saved handoff does not create an entry or invoke the registered method.
func RunWithRegistrations(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.Registrations, error) {
	var registrations registrationCollector
	out, err := run(inv, entry, nil, &registrations)
	if err != nil {
		return nil, parse.Registrations{}, err
	}
	return out, registrations.save(out), nil
}

// Routes reads the same HTTP declarations without following calls.
func Routes(inv parse.Inventory) ([]analysis.Route, []analysis.Gap, error) {
	var routes []analysis.Route
	out, err := run(inv, "", &routes, nil)
	if err != nil {
		return nil, nil, err
	}
	return routes, out.Gaps, nil
}

func run(inv parse.Inventory, entry string, routes *[]analysis.Route, registrations *registrationCollector) (*analysis.AnalysisReport, error) {
	root, err := os.OpenRoot(inv.Root)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	parser, err := parse.OpenParser(java.Language())
	if err != nil {
		return nil, err
	}
	defer parser.Close()

	out := &analysis.AnalysisReport{
		SyntaxOnly:         true,
		Root:               inv.Root,
		SchemaVersion:      analysis.ReportSchemaVersion,
		Entries:            []analysis.EntryPoint{},
		Registrations:      []analysis.EntryRegistration{},
		DispatchBindings:   []analysis.DispatchBinding{},
		InvocationContexts: []analysis.InvocationContext{},
		Uses:               []analysis.CandidateUse{},
		Callables:          []analysis.Callable{},
		Files:              []analysis.Evidence{},
		Gaps:               []analysis.Gap{},
		Limitations:        []string{"Java coverage is limited to syntax: concrete methods and lambdas directly returned by methods."},
	}
	// Keep only the rows after closing each file's tree. Merge and sort once,
	// so an unrelated file never makes us reindex every earlier operation.
	var functions []analysis.EnclosingFunction
	for _, file := range inv.Files {
		if file.Language != lang.Java {
			continue
		}
		if entry != "" && file.Path != entry {
			inv.Inputs.RecordPathExclusion(file.Path, "registration", "entry_not_selected")
			continue
		}
		raw, err := readSource(root, file.Path, inv.Inputs)
		if err != nil {
			inv.Inputs.ObserveError(file.Path, "java_syntax", err)
			return nil, fmt.Errorf("read Java source %q: %w", file.Path, err)
		}
		src := source{
			raw: raw, fields: inv.SensitiveFields, imports: map[string]importBinding{},
			remaining: maxExpansion, registrations: registrations,
		}
		rows, err := src.readCallables(parser, out, file.Path, routes)
		if err != nil {
			return nil, fmt.Errorf("attach Java methods in %q: %w", file.Path, err)
		}
		functions = append(functions, rows...)
	}
	if err := out.MergeFunctions(functions); err != nil {
		return nil, err
	}
	if len(out.Entries) > 0 {
		out.SyntaxOnly = false
		out.Limitations = []string{"Java analysis is partial. It covers annotated HTTP handlers and selected logging calls, directly or through one same-class helper."}
	}
	if entry != "" {
		if len(out.Files) == 0 {
			return nil, fmt.Errorf("Java entry %q is missing from the inventory", entry)
		}
		if err := parse.FinalizeEntries(out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func readSource(root *os.Root, path string, inputs *analysis.InputRecorder) ([]byte, error) {
	if !analysis.SafeInputPath(path) {
		return nil, fmt.Errorf("invalid source path")
	}
	before, err := root.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !before.Mode().IsRegular() {
		return nil, fmt.Errorf("expected a regular file")
	}
	if before.Size() > maxSourceBytes {
		return nil, fmt.Errorf("source exceeds 2 MiB")
	}
	f, err := root.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(before, opened) {
		return nil, fmt.Errorf("source changed before reading")
	}
	raw, err := io.ReadAll(io.LimitReader(f, maxSourceBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxSourceBytes {
		return nil, fmt.Errorf("source exceeds 2 MiB")
	}
	after, err := root.Lstat(path)
	if err != nil {
		return nil, err
	}
	inputs.ObserveRead(path, "java_syntax", raw, before, after)
	if !analysis.SameInputFile(before, after) || int64(len(raw)) != before.Size() {
		return nil, fmt.Errorf("source changed during reading")
	}
	return raw, nil
}

func (s *source) readCallables(parser *sitter.Parser, out *analysis.AnalysisReport, path string, routes *[]analysis.Route) ([]analysis.EnclosingFunction, error) {
	raw := s.raw
	file := analysis.Evidence{
		Kind:   "java_source",
		SHA256: fmt.Sprintf("%x", sha256.Sum256(raw)),
		Span:   analysis.Span{File: path, StartLine: 1, EndLine: 1 + bytes.Count(raw, []byte("\n")), EndByte: len(raw)},
	}
	s.file = file
	out.Files = append(out.Files, file)
	tree := parser.Parse(raw, nil)
	if tree != nil {
		defer tree.Close()
	}
	if tree == nil || tree.RootNode().HasError() || !utf8.Valid(raw) {
		if s.registrations != nil {
			s.registrations.unread(path, parse.UnreadSyntax)
		}
		out.Gaps = append(out.Gaps, analysis.Gap{Kind: "java_syntax_error", Detail: "Java syntax could not be read.", At: file.Span})
		return nil, nil
	}
	root := tree.RootNode()
	cursor := root.Walk()
	defer cursor.Close()
	if s.registrations != nil && bytes.Contains(raw, []byte("::")) {
		s.invocations = make(map[uint][]*sitter.Node)
	}
	start := len(out.Callables)
	if root.DescendantCount() > maxNodes || !s.collect(cursor, out, nil, 0) {
		out.Callables = out.Callables[:start]
		if s.registrations != nil {
			s.registrations.unread(path, parse.UnreadFailed)
		}
		out.Gaps = append(out.Gaps, analysis.Gap{Kind: "work_limit", Detail: "Java syntax exceeds the node or nesting limit.", At: file.Span})
		return nil, nil
	}
	if len(out.Callables) == start {
		return nil, nil
	}
	first := len(out.Uses)
	s.discover(root, out, out.Callables[start:], routes)
	rows, _, err := s.enclosingMethods(root, out.Uses[first:])
	return rows, err
}

// Each method starts a new scope. A lambda ends the enclosing method's scope
// for its descendants, but local classes can still introduce their own methods.
func (s *source) collect(cursor *sitter.TreeCursor, out *analysis.AnalysisReport, returned *string, top uint) bool {
	file, raw := s.file, s.raw
	if cursor.Depth() > maxDepth {
		return false
	}
	node := cursor.Node()
	if cursor.Depth() == 1 {
		top = node.StartByte()
		s.declare(node)
	}
	switch node.Kind() {
	case "method_invocation":
		if s.invocations != nil {
			s.invocations[top] = append(s.invocations[top], node)
		}
	case "block_comment", "line_comment":
		s.maskComment(node)
	case "method_declaration":
		body := node.ChildByFieldName("body")
		if body == nil {
			return true
		}
		name := node.ChildByFieldName("name")
		if name == nil {
			out.Gaps = append(out.Gaps, analysis.Gap{Kind: "java_syntax_error", Detail: "Java method has no readable name.", At: parse.Span(file.Span.File, node)})
			return true
		}
		method := string(raw[name.StartByte():name.EndByte()])
		// Compute once. A large identifier may own many return statements.
		label, valid := analysis.ReturnedFunctionLabel(method)
		if !valid {
			label = ""
		}
		returned = &label
		addCallable(out, file, raw, node, body.StartByte(), "java_method", method)
	case "lambda_expression":
		if returned != nil && parse.Returned(node, &returns) {
			if *returned != "" {
				addCallable(out, file, raw, node, node.EndByte(), "java_returned_lambda", *returned)
			} else {
				out.Gaps = append(out.Gaps, analysis.Gap{Kind: "work_limit", Detail: "Returned Java lambda label exceeds the saved label limit.", At: parse.Span(file.Span.File, node)})
			}
		}
		returned = nil
	case "class_body":
		returned = nil
	}
	if !cursor.GotoFirstChild() {
		return true
	}
	for {
		if !s.collect(cursor, out, returned, top) {
			return false
		}
		if !cursor.GotoNextSibling() {
			break
		}
	}
	cursor.GotoParent()
	return true
}

func addCallable(out *analysis.AnalysisReport, file analysis.Evidence, raw []byte, n *sitter.Node, end uint, kind, name string) {
	span := parse.Span(file.Span.File, n)
	text := excerpt(raw, n.StartByte(), end)
	def := analysis.Evidence{Kind: kind, Text: text, Span: span, SHA256: file.SHA256}
	out.Callables = append(out.Callables, analysis.Callable{
		ID:         parse.SnapshotID("callable", def, span.File, "lexical-body"),
		Name:       name,
		Language:   string(lang.Java),
		Definition: def,
	})
}
