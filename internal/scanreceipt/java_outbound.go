package scanreceipt

import "strings"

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
	if !o.fixedLiteral(site) || !o.consistentSource(site) {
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
	scope, ok := javaHeadCall(o.Sink, o.Operand, handler, o.Method, o.Binding[:n], site)
	if !ok || !via && scope.inputs[scope.receiver] != "" || via != (len(extra) >= 3) {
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
		if signature.Start < o.Method.End && o.Sink.End > o.Method.Start {
			return false
		}
		if len(extra) == 4 {
			if len(o.Transfers) != 2 || site(extra[2]) != site(o.Transfers[1]) {
				return false
			}
			actual, formal := site(o.Transfers[0]), site(o.Transfers[1])
			return actual.Kind == "argument" && formal.Kind == "parameter" && sameLiteral(o.Literal, actual) &&
				scope.helper(call, signature, &javaForwarding{actual, formal, o.Operand})
		}
		if !scope.helper(call, signature, nil) {
			return false
		}
	} else if !o.Method.contains(o.Sink) || handler.End > o.Sink.Start {
		return false
	}
	// A helper may itself supply the literal directly.
	return len(o.Transfers) == 0 && sameLiteral(o.Literal, o.Operand)
}

func sameLiteral(literal, argument Site) bool {
	literal.Kind = argument.Kind
	return literal == argument && ordinaryJavaLiteral(literal.Text)
}

func ordinaryJavaLiteral(value string) bool {
	return len(value) >= 2 && strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") && !strings.HasPrefix(value, `"""`) && !strings.ContainsAny(value, "\\{}\r\n")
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

// The operand is a single literal or identifier between the parentheses.
func (t javaSequence) singleArgument(call, argument Site) bool {
	if len(t) != 3 || t[0].text != "(" || t[2].text != ")" || t[2].end() != len(call.Text) ||
		!t[1:2].cites(call, argument) {
		return false
	}
	word := t[1:2]
	return ordinaryJavaLiteral(t[1].text) || word.name() != ""
}

// JavaVisits tracks one report. A caller may visit the same helper twice,
// and a helper may contain several operations. Neither the order of the
// records nor the opaque use IDs identify a visit.
type JavaVisits map[javaVisit]bool

type javaVisit struct {
	invocation, file string
	sink, caller     int
}

// RecordObservation joins each fixed Java operation to the method around
// it, when recorded. The function reader already checks that the operation
// lies inside that method. The observation reader checks the call itself.
func RecordObservation[E any](visits *JavaVisits, invocation string, sink, function Site, context []E, site func(E) Site) string {
	if !sink.java() || sink.Kind != "outbound_http_candidate" {
		return ""
	}
	var handler, signature, caller Site
	for _, row := range context {
		s := site(row)
		switch s.Kind {
		case "invoked_callable":
			handler = s
		case "helper_signature":
			signature = s
		case "helper_call":
			caller = s
		}
	}
	method := handler
	if caller.Kind != "" {
		method = signature
	}
	if function.File != "" && (function.Start != method.Start || function.FirstLine != method.FirstLine ||
		!function.contains(method) || method.LastLine > function.LastLine) {
		return "Java method declaration disagrees with the function around the operation"
	}
	key := javaVisit{invocation, sink.File, sink.Start, caller.Start}
	if *visits == nil {
		*visits = make(JavaVisits)
	}
	if (*visits)[key] {
		return "duplicate visit to a Java HTTP operation"
	}
	(*visits)[key] = true
	return ""
}
