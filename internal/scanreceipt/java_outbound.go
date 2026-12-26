package scanreceipt

import (
	"regexp"
	"strings"
)

const fixedHead = "java-spring-head-observation-v1"
const restClient = "org.springframework.web.client.RestOperations"

// Observation holds the same destination evidence in either reader.
// The operand and the literal may live in different methods.
type Observation[E any] struct {
	Sink, Method                                        Site
	Kind, Invocation, API, Library, Operation, Contract string
	Origin, Slot, Transport, PathOrigin, StorageKey     string
	Dependencies, Paths, Origins, Gaps                  int
	Status                                              string
	Decision                                            bool
	Operand, Literal                                    Site
	Context, Binding, Transfers                         []E
}

// CheckObservation verifies an unjudged, constant Java HTTP destination.
func CheckObservation[E any](o Observation[E], site func(E) Site) string {
	if !o.Sink.java() {
		if o.API == fixedHead || o.Contract == fixedHead || o.Library == restClient {
			return "Java client requires a Java source"
		}
		return ""
	}
	if o.Kind != "outbound_http_candidate" || o.Invocation == "" || o.API != fixedHead || o.Contract != fixedHead || o.Library != restClient || o.Operation != "RestOperations.headForHeaders" {
		return "Java observation requires an invocation and a matching HTTP operation"
	}
	if o.Status != "not_run" || o.Decision {
		return "Java observation cannot carry a decision"
	}
	if o.Origin != "constant" || o.Slot != "" || o.Transport != "" || o.Paths != 0 || o.Dependencies != 0 ||
		o.Origins != 1 || o.PathOrigin != "constant" || o.StorageKey != "" || o.Gaps != 0 {
		return "Java observation requires a single fixed destination"
	}
	if o.Sink.Kind != o.Kind || o.Operand.Kind != "destination_operand" || !o.Sink.contains(o.Operand) {
		return "Java destination and receiver citations disagree"
	}
	if !o.fixedLiteral(site) || !o.consistentSource(site) || !singleJavaArgument(o.Sink, o.Operand) {
		return "Java destination and literal citations disagree"
	}
	return ""
}

func (o Observation[E]) fixedLiteral(site func(E) Site) bool {
	// The client accounts for a receiver and field, plus an optional import.
	// A helper adds its call and signature to this invocation's binding.
	n := len(o.Binding)
	via := n == 4 || n == 5
	if via {
		n -= 2
	}
	if !fieldBinding(o.Sink, o.Operand, o.Context, o.Binding[:n], site) {
		return false
	}
	extra := o.Context[n:]
	if o.Literal.Kind != "destination_literal" || len(extra) != 1 && len(extra) != 3 && len(extra) != 4 {
		return false
	}
	handler := site(extra[len(extra)-1])
	if handler.Kind != "invoked_callable" || o.Method.Kind != "java_method" || o.Method.Start != handler.Start || !o.Method.contains(handler) {
		return false
	}
	if via != (len(extra) >= 3) {
		return false
	}
	if via {
		call, signature := site(extra[0]), site(extra[1])
		if call != site(o.Binding[n]) || signature != site(o.Binding[n+1]) {
			return false
		}
		if call.Kind != "helper_call" || signature.Kind != "helper_signature" || !o.Method.contains(call) || call.File != o.Sink.File || signature.File != o.Sink.File ||
			call.Digest != o.Sink.Digest || signature.Digest != o.Sink.Digest || handler.End > call.Start || signature.End > o.Sink.Start {
			return false
		}
		if len(extra) == 4 {
			if len(o.Transfers) != 2 || site(extra[2]) != site(o.Transfers[1]) {
				return false
			}
			actual, formal := site(o.Transfers[0]), site(o.Transfers[1])
			return actual.Kind == "argument" && formal.Kind == "parameter" && singleJavaArgument(call, actual) && signature.contains(formal) && sameLiteral(o.Literal, actual)
		}
	} else if !o.Method.contains(o.Sink) || handler.End > o.Sink.Start {
		return false
	}
	// A helper may itself supply the literal directly.
	return len(o.Transfers) == 0 && sameLiteral(o.Literal, o.Operand)
}

func sameLiteral(literal, argument Site) bool {
	literal.Kind = argument.Kind
	return literal == argument
}

// After the role checks, a fixed observation has a bounded set of complete
// excerpts from one source. The dispatch definition is the one exception.
// Its span covers the method but its text ends before the body.
func (o Observation[E]) consistentSource(site func(E) Site) bool {
	handler := site(o.Context[len(o.Context)-1])
	method := o.Method
	if handler.FirstLine != method.FirstLine || method.LastLine < handler.LastLine ||
		len(method.Text) > method.End-method.Start || !strings.HasPrefix(method.Text, handler.Text) {
		return false
	}
	// Compare the part actually recorded, including whitespace and comments
	// between the parameter list and the body.
	method.End = method.Start + len(method.Text)
	method.LastLine = method.FirstLine + strings.Count(method.Text, "\n")
	if method.LastLine > o.Method.LastLine {
		return false
	}
	excerpts := []Site{method, o.Sink, o.Operand, o.Literal}
	for _, rows := range [][]E{o.Context, o.Transfers} {
		for _, row := range rows {
			excerpts = append(excerpts, site(row))
		}
	}
	// Every binding is already identical to the corresponding context site.
	return consistentExcerpts(excerpts)
}

// Syntax nodes are disjoint or nested. Check their original byte slices,
// including equal spans cited under different roles. A digest without the
// source file cannot independently authenticate disjoint text.
func consistentExcerpts(sites []Site) bool {
	for i, s := range sites {
		if s.Start < 0 || s.End <= s.Start || len(s.Text) != s.End-s.Start ||
			s.FirstLine <= 0 || s.LastLine < s.FirstLine || s.LastLine-s.FirstLine != strings.Count(s.Text, "\n") {
			return false
		}
		for _, prev := range sites[:i] {
			if prev.File != s.File || prev.Digest != s.Digest {
				return false
			}
			a, b := prev, s
			if a.Start > b.Start || a.Start == b.Start && a.End < b.End {
				a, b = b, a
			}
			if a.End <= b.Start {
				if a.LastLine > b.FirstLine || a.End == b.Start && a.LastLine != b.FirstLine {
					return false
				}
				continue
			}
			if b.End > a.End {
				return false
			}
			offset := b.Start - a.Start
			if a.Text[offset:b.End-a.Start] != b.Text || b.FirstLine-a.FirstLine != strings.Count(a.Text[:offset], "\n") {
				return false
			}
		}
	}
	return true
}

// Match whole quoted literals first. A destination can itself
// contain comment markers. Keep the original byte positions in either case.
var javaLiteralOrComment = regexp.MustCompile(`(?s)"(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*'|/\*.*?\*/|//[^\r\n]*`)

func withoutJavaComments(text string) string {
	if !strings.Contains(text, "/") {
		return text
	}
	return javaLiteralOrComment.ReplaceAllStringFunc(text, func(part string) string {
		if part[0] != '/' {
			return part
		}
		return strings.Repeat(" ", len(part))
	})
}

// The parser accepts one identifier or quoted literal. Derive both
// boundaries from the complete call before consulting the saved range.
// Masking comments preserves byte offsets, including in multiline calls.
func singleJavaArgument(call, argument Site) bool {
	if call.Start < 0 || len(call.Text) > 256 || len(call.Text) != call.End-call.Start || !call.contains(argument) {
		return false
	}
	text := withoutJavaComments(call.Text)
	open := strings.IndexByte(text, '(')
	if open < 0 || !strings.HasSuffix(text, ")") {
		return false
	}
	inside := text[open+1 : len(text)-1]
	value := strings.TrimSpace(inside)
	start := call.Start + open + 1 + strings.Index(inside, value)
	return value != "" && argument.Start == start && argument.End == start+len(value) && argument.Text == value
}
