package scanreceipt

import (
	"slices"
	"strings"
)

// Binding copies can agree with each other and still contradict the
// declaration. Check the call and the original field together. The caller
// has already checked fieldBinding, including the two or three site count.
func javaHeadCall[E any](call, operand, handler, method Site, binding []E, site func(E) Site) (javaDestinationScope, bool) {
	var scope javaDestinationScope
	t := lexJava(call.Text)
	if !t.cites(call, call) {
		return scope, false
	}
	start := t
	qualified := t.take("this", ".")
	name := t.name()
	if name == "" || !t.take(".", "headForHeaders") || !start[:len(start)-len(t)].cites(call, site(binding[0])) || !t.singleArgument(call, operand) {
		return scope, false
	}
	if !qualified {
		scope.receiver = name
	}
	scope.inputs = javaHandlerInputs(handler)
	if scope.inputs == nil {
		return scope, false
	}
	field := site(binding[1])
	if field.Start < method.End && field.End > method.Start {
		return scope, false
	}
	if !declaresClient(field, name, len(binding) == 3) {
		return scope, false
	}
	if len(binding) == 2 {
		return scope, true
	}
	proof := site(binding[2])
	tokens := lexJava(proof.Text)
	if proof.End > field.Start || proof.End > method.Start || !tokens.cites(proof, proof) || !tokens.take("import") {
		return scope, false
	}
	simple, ok := tokens.typeName(restClient)
	return scope, ok && !simple && tokens.take(";") && len(tokens) == 0
}

// A field declaration may introduce several variables. Names in other
// initializers, annotation arguments and array dimensions cannot bind
// this receiver. A simple type needs exactly one explicit import.
func declaresClient(field Site, name string, imported bool) bool {
	t := lexJava(field.Text)
	if !t.cites(field, field) {
		return false
	}
	mods := t.modifiers()
	if !mods.final || mods.static {
		return false
	}
	simple, ok := t.typeName(restClient)
	if !ok || simple != imported {
		return false
	}
	return t.declaresScalar(name)
}

// Array declarators on a sibling do not change the selected variable.
func (t javaSequence) declaresScalar(name string) bool {
	found := false
	for len(t) > 0 {
		id := t.name()
		if id == "" {
			return false
		}
		array := false
		for len(t) > 0 {
			for len(t) > 0 && t[0].text == "@" {
				if !t.annotation() {
					return false
				}
			}
			if !t.take("[", "]") {
				break
			}
			array = true
		}
		if id == name {
			if found || array {
				return false
			}
			found = true
		}
		if t.take("=") && !t.initializer() {
			return false
		}
		if t.take(";") {
			return found && len(t) == 0
		}
		if !t.take(",") {
			return false
		}
	}
	return false
}

// Stop at a top-level declarator separator. Commas inside a call,
// an anonymous class or explicit type arguments belong to the value.
func (t *javaSequence) initializer() bool {
	initial := len(*t)
	var stack []string
	for len(*t) > 0 {
		tok := (*t)[0].text
		switch tok {
		case ",", ";":
			if len(stack) == 0 {
				return len(*t) < initial
			}
		case "(":
			stack = append(stack, ")")
		case "[":
			stack = append(stack, "]")
		case "{":
			stack = append(stack, "}")
		case ")", "]", "}":
			if len(stack) == 0 || tok != stack[len(stack)-1] {
				return false
			}
			stack = stack[:len(stack)-1]
		case "<":
			if len(stack) == 0 && (*t).genericArguments() {
				continue
			}
		}
		*t = (*t)[1:]
	}
	return false
}

// The source walk has only formal parameters in scope on this prefix.
// A parameter can hide an unqualified field. Explicit this bypasses it.
type javaDestinationScope struct {
	receiver string
	inputs   map[string]string
}

// Read the last parameter list from the complete handler header.
// Annotation arguments are balanced before inspecting any formal.
func javaHandlerInputs(header Site) map[string]string {
	t := lexJava(header.Text)
	if !t.cites(header, header) {
		return nil
	}
	for len(t) > 0 && t[0].text != "(" {
		if t[0].text == "@" {
			if !t.annotation() {
				return nil
			}
		} else {
			t = t[1:]
		}
	}
	if !t.take("(") {
		return nil
	}
	inputs := map[string]string{}
	if t.take(")") && len(t) == 0 {
		return inputs
	}
	for len(inputs) < 16 {
		name, typ := t.httpParameter()
		if name == "" || inputs[name] != "" {
			return nil
		}
		inputs[name] = typ
		if t.take(")") && len(t) == 0 {
			return inputs
		}
		if !t.take(",") {
			return nil
		}
	}
	return nil
}

const javaStringType = "java.lang.String"
const javaResponseType = "jakarta.servlet.http.HttpServletResponse"

func (t *javaSequence) httpParameter() (string, string) {
	t.takeParameterModifiers()
	for _, typ := range []string{javaStringType, javaResponseType} {
		rest := *t
		if _, ok := rest.typeName(typ); ok {
			name := rest.name()
			*t = rest
			return name, typ
		}
	}
	return "", ""
}

// Match a call to a non-overridable instance helper. A helper may
// supply a literal internally even with several parameters. A value
// forwarded to the destination must occupy the only parameter slot.
func (s javaDestinationScope) helper(call, sig Site, transfer *javaForwarding) bool {
	args, decl := lexJava(call.Text), lexJava(sig.Text)
	if !args.cites(call, call) || !decl.cites(sig, sig) {
		return false
	}
	args.take("this", ".")
	method := args.name()
	if method == "" || !args.take("(") || !decl.instanceHelper(method) {
		return false
	}
	var names [16]string
	for i := range names {
		if len(args) == 0 || len(decl) == 0 {
			return false
		}
		param, actual := decl, args[:1]
		name, typ := decl.httpParameter()
		isString := typ == javaStringType
		if name == s.receiver || name == "" || slices.Contains(names[:i], name) {
			return false
		}
		names[i] = name
		if strings.HasPrefix(args[0].text, "\"") {
			if !isString {
				return false
			}
			args = args[1:]
		} else if s.inputs[args.name()] != typ {
			return false
		}
		if transfer != nil {
			formal := param[:len(param)-len(decl)]
			if !isString || name != transfer.operand.Text || !formal.cites(sig, transfer.formal) || !actual.cites(call, transfer.actual) {
				return false
			}
		}
		if args.take(")") {
			return len(args) == 0 && decl.take(")") && len(decl) == 0
		}
		if transfer != nil || !args.take(",") || !decl.take(",") {
			return false
		}
	}
	return false
}

type javaForwarding struct{ actual, formal, operand Site }
