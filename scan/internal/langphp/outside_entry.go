package langphp

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// An outside entry is a function that code outside the project calls: the handler of a
// route of any framework, or a function that the project does not call itself. What calls
// it was not read. So each parameter can hold outside data, and so can what a method or
// a field of it gives (phpValue.outside).

// outsideEntry registers such an entry and walks its function.
func (s *phpSet) outsideEntry(out *analysis.AnalysisReport, entry analysis.EntryPoint, h phpFunction, mechanism string) {
	m := h.module
	handler := m.evidence("invoked_callable", h.fn)
	invocation := parse.RegisterInvocation(out, entry, &handler, mechanism, nil, entry.Gaps)
	entryIndex, invocationIndex := len(out.Entries)-1, len(out.InvocationContexts)-1
	for i := range out.Callables {
		if c := &out.Callables[i]; c.Definition == handler && c.Name == "" {
			c.Name = h.name()
		}
	}
	work := 0
	if entry.Function != nil {
		// A root follows fewer functions than a route: a function that it does not follow
		// and that leads to a dangerous call is read as a root of its own.
		work = phpHelperWorkLimit - phpRootHelperWork
	}
	start := work
	f := &phpFlow{
		configuredLogs: &parse.ConfiguredLogging{}, logWrites: &parse.LogWrites{}, set: s, module: m, entry: entry, invocation: invocation, report: out,
		env: map[string]phpValue{}, globals: map[string]phpValue{}, context: []analysis.Evidence{handler},
		work: &work, stack: map[string]bool{}, constants: map[string]string{}, entryModule: m, entryModuleRoot: h.fn,
		class: h.class, symfony: s.symfonyProjectOf(m.file), services: map[string]phpValue{}, general: true,
	}
	if entry.HTTP != nil {
		f.context = append(f.context, entry.Location)
	}
	s.markRun(m, h.fn)
	switch {
	case h.class == nil || firstChildOfKind(h.fn, "static_modifier") != nil:
	case strings.EqualFold(phpText(m, phpField(h.fn, "name")), "__construct"):
		s.objects++ // the root is the constructor: it is read once, as the entry
		f.env["this"] = phpValue{binding: "php_class", class: h.class.fqn, classDecl: h.class, objectID: s.objects, props: map[string]phpValue{}}
	default:
		f.env["this"] = f.symfonyServiceObject(h.class, h.fn)
	}
	for name, v := range s.captured[h.key()] {
		f.env[name] = v
	}
	for name, v := range s.enclosedValues(h) {
		f.env[name] = phpCombine(f.env[name], v)
	}
	route, role := "", "parameter"
	if entry.HTTP != nil {
		route, role = entry.HTTP.Path, "http.value"
	}
	constant := entry.Function != nil && s.functionUses().of(h.key()).onlyConstants() && !s.functionUses().ring(h.key())
	for _, p := range phpParameters(h.fn) {
		name := phpVarName(m, phpField(p, "name"))
		if constant {
			f.env[name] = phpValue{unknown: true}
			continue
		}
		v := f.outsideParameter(p, route, role)
		f.env[name] = v
		if len(v.deps) == 1 {
			f.invocation.Inputs = append(f.invocation.Inputs, parse.HTTPInput(v.deps[0].container, name, v.deps[0].dep.Source))
		}
	}
	if entry.Function != nil && phpIsClosure(h.fn) {
		f.aroundLogs(h.fn)
	}
	if body := phpField(h.fn, "body"); h.fn.Kind() == "arrow_function" {
		f.returnedHTML(body, f.eval(body))
	} else {
		f.block(body)
	}
	out.Uses = append(out.Uses, f.configuredLogs.Uses()...)
	out.InvocationContexts[invocationIndex] = f.invocation
	out.Entries[entryIndex].Gaps = phpMergeGaps(out.Entries[entryIndex].Gaps, f.gaps)
	s.rootWork += 1 + work - start
}

// markRun notes that the flow has read a function under some entry.
func (s *phpSet) markRun(m *phpModule, fn *sitter.Node) {
	if s.run == nil {
		s.run = map[string]bool{}
	}
	s.run[phpFunctionPlace(m, fn)] = true
}

// outsideParameter is the value of a parameter that outside code sets. The declared type
// says what PHP lets through.
func (f *phpFlow) outsideParameter(param *sitter.Node, route, role string) phpValue {
	name, typ := phpVarName(f.module, phpField(param, "name")), phpField(param, "type")
	declared := phpText(f.module, typ)
	lower := strings.TrimPrefix(strings.ToLower(declared), "?")
	switch lower {
	case "callable", "closure", `\closure`:
		return phpValue{unknown: true}
	}
	origin := role
	if route != "" && symfonyPlaceholder(route, name) {
		origin = "http.path"
	}
	v := f.source(param, origin, origin, "")
	v.outside = true
	if typ == nil || phpBuiltinType(lower) || strings.ContainsAny(lower, "|&") {
		return f.symfonyScalarArgument(param, declared, v)
	}
	class := f.set.classIndex().qualify(f.module, strings.TrimPrefix(declared, "?"), typ.StartByte())
	if strings.EqualFold(class, symfonyRequestClass) {
		return phpValue{binding: "symfony_request", class: symfonyRequestClass}
	}
	decl := f.set.typeClass(f.module, typ)
	if decl != nil && decl.kind == "interface" {
		decl = f.symfonyImplementation(class)
	}
	switch {
	case decl == nil:
		v.class = class
	case decl.kind == "enum":
		return phpProtect(v, "non_content")
	default:
		return outsideObject(f.symfonyServiceObject(decl, param), v, 0)
	}
	return v
}

// outsideObject marks an object of a project class that outside code gives. Its class says
// which code its methods run, and its fields hold outside data, also in an object that it
// holds. One field is left unknown: a text that is not public, beside an object. That is
// how a service holds its configuration, and a container makes the service.
func outsideObject(object, source phpValue, depth int) phpValue {
	object.outside, object.deps = true, source.deps
	props, holds := map[string]phpValue{}, false
	for _, p := range object.props {
		holds = holds || p.class != ""
	}
	for name, p := range object.props {
		switch {
		case p.classDecl != nil && depth < 3:
			p = outsideObject(p, source, depth+1)
		case p.class == "" && len(p.deps) == 0 && !phpConstantText(p) && !p.configuration && (!holds || phpPublicField(object.classDecl, name)):
			continue // read as outside data
		}
		props[name] = p
	}
	object.props = props
	return object
}

func phpBuiltinType(name string) bool {
	switch name {
	case "string", "int", "float", "bool", "mixed", "array", "object", "iterable", "null", "false", "true":
		return true
	}
	return false
}

// constructorData is the value of a constructor parameter of the class that is the entry.
// The project makes objects of it with data (new ListFiles($name)) and outside code runs
// them later, as a queue does. When the project makes no object of it, outside code does,
// and gives a text or a number itself. With fixed values only, there is no outside data.
func (f *phpFlow) constructorData(decl *phpClassDecl, position int, param *sitter.Node) (phpValue, bool) {
	if !f.general || decl != f.class || f.depth > 1 {
		return phpValue{}, false
	}
	ctor := f.set.methodOf(decl, "__construct")
	if ctor == nil {
		return phpValue{}, false
	}
	use, typ := f.set.functionUses().of(ctor.key()), phpField(param, "type")
	plain := true
	for _, t := range strings.Split(strings.TrimPrefix(strings.ToLower(phpText(f.module, typ)), "?"), "|") {
		plain = plain && (t == "" || phpBuiltinType(strings.TrimSpace(t)))
	}
	switch {
	case use.given[position] || use.given[-1] || use.named[phpVarName(f.module, phpField(param, "name"))]:
		if !plain && f.set.typeClass(f.module, typ) == nil {
			return phpValue{}, false
		}
	case !plain || len(use.calls) > 0 || f.entry.Function == nil:
		return phpValue{}, false
	}
	return f.outsideParameter(param, "", "constructor"), true
}

// outsidePart is what a method, a field or a key of an outside value gives.
func (f *phpFlow) outsidePart(n *sitter.Node, base phpValue, key string) phpValue {
	v := phpTransfer(phpValue{deps: base.deps, gaps: base.gaps, outside: true}, f.module.evidence("field_projection", n))
	for i := range v.deps {
		if v.deps[i].key == "" {
			v.deps[i].key = key
		}
	}
	return v
}

// outsideCall reads a method of an outside value, and a method that gives the request.
func (f *phpFlow) outsideCall(n *sitter.Node, receiver phpValue, method string, values []phpValue) (phpValue, bool) {
	if !f.general {
		return phpValue{}, false
	}
	if receiver.classDecl != nil {
		if _, fn, _, _ := f.set.classIndex().method(receiver.classDecl, method); fn != nil {
			return phpValue{}, false
		}
	}
	if receiver.outside {
		return f.outsidePart(n, receiver, phpConstantKey(values)), true
	}
	if len(values) == 0 && phpRequestName(method) || receiver.classDecl != nil && phpInputName(method) {
		return f.outsideRequest(n, phpConstantKey(values)), true
	}
	return phpValue{}, false
}

// outsideProperty reads a field of an outside value, and a field that holds the request.
func (f *phpFlow) outsideProperty(n *sitter.Node) (phpValue, bool) {
	if !f.general {
		return phpValue{}, false
	}
	name := phpText(f.module, phpField(n, "name"))
	base := f.eval(phpField(n, "object"))
	switch {
	case base.outside:
		return f.outsidePart(n, base, name), true
	case base.binding == "" && base.classDecl == nil && phpRequestName(name):
		return f.outsideRequest(n, ""), true
	}
	return base, true
}

// phpRequestName reports a name that by convention gives the request or its values where
// the project does not define it: $this->request, request('d'), $x->getRequest(), Input::get('d').
func phpRequestName(name string) bool {
	switch strings.TrimPrefix(strings.ToLower(name), "get") {
	case "request", "currentrequest", "input":
		return true
	}
	return false
}

// phpInputName reports a method that gives an input where a class of the project has it
// from a class outside: $this->params('d'), $this->argument('dir').
func phpInputName(name string) bool {
	switch strings.TrimSuffix(strings.TrimPrefix(strings.ToLower(name), "get"), "s") {
	case "param", "argument", "option":
		return true
	}
	return false
}

// openProperty reports a field of the entry's own object that outside code can set: it is
// public, has no value of its own, and the class extends one outside the project.
func (f *phpFlow) openProperty(object phpValue, name string) bool {
	if !f.general || object.classDecl != f.class {
		return false
	}
	d, idx := object.classDecl, f.set.classIndex()
	property := symfonyProperties(d)[name]
	if property == nil || !phpPublicField(d, name) {
		return false
	}
	if typ := strings.TrimPrefix(strings.ToLower(phpText(d.module, phpField(property, "type"))), "?"); typ != "" && typ != "string" && typ != "array" && typ != "mixed" {
		return false
	}
	if _, value := idx.propertyDefault(d, name); value != nil {
		if text := phpText(d.module, value); text != "''" && text != `""` && text != "[]" && !strings.EqualFold(text, "null") {
			return false
		}
	}
	for i := 0; d != nil && i <= phpClassDepth; i++ {
		above, outside := idx.parentOf(d)
		if outside != "" {
			return true
		}
		d = above
	}
	return false
}

func phpPublicField(d *phpClassDecl, name string) bool {
	if p := symfonyProperties(d)[name]; p != nil {
		return phpText(d.module, firstChildOfKind(p, "visibility_modifier")) == "public"
	}
	for _, p := range phpParameters(phpOwnMethod(d, "__construct")) {
		if phpVarName(d.module, phpField(p, "name")) == name {
			return phpText(d.module, phpField(p, "visibility")) == "public"
		}
	}
	return false
}

// callback reads a closure that a function of the language calls with parts of its other
// arguments: array_map(function ($f) { ... }, $files).
func (f *phpFlow) callback(n *sitter.Node, given phpValue) phpValue {
	before := map[string]phpValue{}
	given.literals, given.constant, given.fields = nil, false, nil
	for _, p := range phpParameters(n) {
		name := phpVarName(f.module, phpField(p, "name"))
		if v, ok := f.env[name]; ok {
			before[name] = v
		}
		f.env[name] = phpTransfer(given, f.module.evidence("argument_to_parameter", p))
		defer func() {
			delete(f.env, name)
			if v, ok := before[name]; ok {
				f.env[name] = v
			}
		}()
	}
	return f.eval(n)
}

// outsideRequest is a request value that the code reads without a parameter.
func (f *phpFlow) outsideRequest(n *sitter.Node, key string) phpValue {
	v := f.source(n, "request", "http.value", key)
	v.outside = true
	return v
}

// closure reads a function inside another one. Its body is walked with the values around
// it, except when it is the handler of a route: that is an entry of its own. What it
// captures is kept for that entry.
func (f *phpFlow) closure(n *sitter.Node) phpValue {
	key := phpFunctionPlace(f.module, n)
	switch {
	case f.capture != nil: // a flow that only reads what the closures capture
		if f.capture[key] == nil {
			f.capture[key] = phpCaptured(f, n)
		}
	case f.set.captured[key] == nil:
		if f.set.captured == nil {
			f.set.captured = map[string]map[string]phpValue{}
		}
		f.set.captured[key] = phpCaptured(f, n)
	}
	if f.set.handlers[key] {
		return phpValue{}
	}
	defer f.logWrites.Ahead(f.logWriteList, n.EndByte(), f.logNameIn(n))()
	return f.evalChildren(n)
}

// phpCaptured returns the values that a closure takes from the code around it.
func phpCaptured(f *phpFlow, n *sitter.Node) map[string]phpValue {
	captured := map[string]phpValue{}
	if n.Kind() == "arrow_function" {
		for name, v := range f.env {
			captured[name] = v
		}
	} else if use := firstChildOfKind(n, "anonymous_function_use_clause"); use != nil {
		phpWalk(use, func(v *sitter.Node) {
			if name := phpVarName(f.module, v); name != "" {
				if value, ok := f.env[name]; ok {
					captured[name] = value
				}
			}
		})
	}
	for name, v := range captured {
		captured[name] = phpHeldApart(v) // a later write to the name is not one to the captured value
	}
	if this, ok := f.env["this"]; ok {
		captured["this"] = this
	}
	return captured
}

// phpConstantKey is the key that a call such as request('d') names.
func phpConstantKey(values []phpValue) string {
	if len(values) == 0 {
		return ""
	}
	key, _ := phpSQLText(values[0])
	return key
}
