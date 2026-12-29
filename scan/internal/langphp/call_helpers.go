package langphp

import (
	"fmt"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func (f *phpFlow) helperFunction(name string) *sitter.Node {
	if fn, ok := f.module.funcs[name]; ok {
		return fn
	}
	return nil
}

func (f *phpFlow) uniqueFunction(name string) *phpBoundCallable {
	var found *phpBoundCallable
	for _, file := range f.set.files {
		m := f.set.modules[file]
		if m == nil || m.file == f.module.file {
			continue
		}
		if fn, ok := m.funcs[name]; ok {
			if found != nil {
				return nil // ambiguous across modules: stay unresolved
			}
			found = &phpBoundCallable{module: m, fn: fn}
		}
	}
	return found
}

// Helper expansion bounds: one level deeper than Python's depth 3 and a
// larger per-entry call budget, because plain-PHP page assembly chains more
// helpers than a Flask handler (DVWA: page echo -> locale -> session grab).
const (
	phpHelperDepthLimit = 4
	phpHelperWorkLimit  = 256
)

// boundHelper shares the entry's work budget across nested calls and stops
// before following a recursive call or exceeding the depth limit.
func (f *phpFlow) boundHelper(call *sitter.Node, callable *phpBoundCallable, values []phpValue) phpValue {
	m, fn := callable.module, callable.fn
	key := fmt.Sprintf("%s:%d", m.file, fn.StartByte())
	if f.depth >= phpHelperDepthLimit || *f.work >= phpHelperWorkLimit || f.stack[key] {
		if callable.object != nil {
			// An unexpanded method may write any property.
			callable.object.propsUnknown = true
		}
		f.noteLogWritesOf(callable, values)
		if f.closedSummaryCall(call, callable, values) {
			return phpValue{}
		}
		if v, ok := f.applyPHPWitness(call, callable, values); ok {
			return v
		}
		if !f.stack[key] { // a cycle: this flow reads the function already
			f.rootStop(call, m, fn)
		}
		v := phpValue{}
		for _, a := range values {
			v = phpCombine(v, a)
		}
		v = phpProtect(v, "unknown")
		v.gaps = append(v.gaps, f.gap("work_limit", "PHP helper expansion depth/cycle/work limit", call))
		return v
	}
	*f.work++
	f.set.markRun(m, fn)
	f.stack[key] = true
	defer delete(f.stack, key)
	f.context = append(f.context, m.evidence("helper_definition", fn), f.module.evidence("call_binding", call))
	usesBefore := len(f.report.Uses)
	h := f.clone()
	h.module = m
	h.depth++
	h.env = map[string]phpValue{}
	h.globals = superglobalState(f.globals)
	h.helperExits = &phpSuperglobalExits{includeDepth: h.include, changed: map[string]bool{}}
	h.class = callable.class
	if callable.object != nil {
		h.env["this"] = *callable.object
	}
	params := phpField(fn, "parameters")
	pos := 0
	for i := uint(0); params != nil && i < params.NamedChildCount(); i++ {
		p := params.NamedChild(i)
		if p.Kind() == "property_promotion_parameter" && callable.object != nil {
			// A promoted constructor parameter binds like a simple parameter
			// and writes the property of the same name (D-11).
			v := phpValue{}
			if pos < len(values) {
				v = phpTransfer(values[pos], m.evidence("argument_to_parameter", p))
			} else if def := phpField(p, "default_value"); def != nil {
				v = h.eval(def)
			}
			name := phpVarName(m, phpField(p, "name"))
			h.env[name] = v
			this := h.env["this"]
			props := map[string]phpValue{}
			for k, e := range this.props {
				props[k] = e
			}
			props[name] = phpTransfer(v, m.evidence("property_write", p))
			this.props = props
			h.env["this"] = this
			pos++
			continue
		}
		if p.Kind() != "simple_parameter" {
			h.gaps = append(h.gaps, analysis.Gap{Kind: "php_parameter_unresolved", Detail: "unsupported helper parameter", At: parse.Span(m.file, p)})
			pos++
			continue
		}
		v := phpValue{}
		if pos < len(values) {
			v = phpTransfer(values[pos], m.evidence("argument_to_parameter", p))
		} else if def := phpField(p, "default_value"); def != nil {
			v = h.eval(def)
		}
		if phpArrayParameter(m, p) {
			h.noteArrayParameter(p, v)
		}
		h.env[phpVarName(m, phpField(p, "name"))] = v
		pos++
	}
	// `global $x` statements alias the caller's tracked variables.
	globalNames := map[string]bool{}
	if body := phpField(fn, "body"); body != nil {
		for i := uint(0); i < body.NamedChildCount(); i++ {
			if s := body.NamedChild(i); s.Kind() == "global_declaration" {
				for j := uint(0); j < s.NamedChildCount(); j++ {
					g := phpVarName(m, s.NamedChild(j))
					if g == "" {
						continue
					}
					globalNames[g] = true
					if v, ok := f.env[g]; ok {
						h.env[g] = phpTransfer(v, m.evidence("global_binding", s.NamedChild(j)))
					}
				}
			}
		}
	}
	terminated := h.block(phpField(fn, "body"))
	h.joinHelperExits(terminated)
	if callable.object != nil {
		if this, ok := h.env["this"]; ok {
			*callable.object = this
		}
	}
	f.adoptConstants(h.constants)
	f.gaps = phpMergeGaps(f.gaps, h.gaps)
	f.context = phpMergeEvidence(f.context, h.context)
	// A helper's writes to declared globals and to $GLOBALS are visible to the
	// caller (the DVWA connection idiom): propagate them back.
	for g := range globalNames {
		if v, ok := h.env[g]; ok {
			if h.dirty[g] && phpOverwrite(f.env[g], nil) {
				phpWrittenWith(v)
			}
			f.env[g] = v
			f.markDirty(g)
		}
	}
	for k, v := range h.globals {
		// Tracked request elements come back only when the helper changed
		// them; an unchanged copy would mark them dirty at every call.
		if strings.HasPrefix(k, phpSuperglobalPrefix) && !h.dirty[phpGlobalsKeyPrefix+k] {
			continue
		}
		if f.globals == nil {
			f.globals = map[string]phpValue{}
		}
		f.globals[k] = v
		f.markDirty(phpGlobalsKeyPrefix + k)
	}
	f.noteLogReferences(call, fn)
	if !terminated {
		h.returns.gaps = append(h.returns.gaps, h.gaps...)
	}
	if phpSummaryShadow != nil {
		phpSummaryShadow(f, call, callable, values, h.returns, len(f.report.Uses)-usesBefore)
	}
	return phpTransfer(h.returns, f.module.evidence("helper_return", call))
}

// namedCallbacks follows a function of the project that a function of the language gets by
// its name and calls back: call_user_func('run', $d), array_map([$this, 'one'], $rows). Each
// of its parameters gets the other arguments, as a closure there does. It only adds records:
// what the call of the language returns stays as it was.
func (f *phpFlow) namedCallbacks(n *sitter.Node, nodes []*sitter.Node, values []phpValue) {
	if f.report == nil || f.work == nil {
		return
	}
	for i, a := range nodes {
		if phpIsClosure(a) {
			continue
		}
		h := f.set.functionOf(f.module, a, 0)
		if h == nil || phpIsClosure(h.fn) {
			continue
		}
		var given phpValue
		for j, v := range values {
			if j != i {
				given = phpCombine(given, v)
			}
		}
		given.literals, given.constant, given.fields = nil, false, nil
		args := make([]phpValue, len(phpParameters(h.fn)))
		for k := range args {
			args[k] = given
		}
		callable := &phpBoundCallable{module: h.module, fn: h.fn, class: h.class}
		if object, ok := f.callbackObject(a, h); ok {
			callable.object = &object
		}
		// A copy of the flow reads it: what it changes stays out of the records that follow.
		f.clone().boundHelper(n, callable, args)
	}
}

// callbackObject is the object of [$this, 'one'] or [$x, 'one'] when the flow knows it.
func (f *phpFlow) callbackObject(a *sitter.Node, h *phpFunction) (phpValue, bool) {
	if a.Kind() != "array_creation_expression" || h.class == nil || firstChildOfKind(h.fn, "static_modifier") != nil {
		return phpValue{}, false
	}
	parts := phpElements(a)
	if len(parts) != 2 || parts[0].value.Kind() != "variable_name" {
		return phpValue{}, false
	}
	object, ok := f.env[phpVarName(f.module, parts[0].value)]
	return object, ok && object.classDecl != nil
}
