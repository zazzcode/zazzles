package langpy

import (
	"maps"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"slices"
	"strings"
)

// pyKeepOnceAbove is the length from which the joined lists of a value keep equal
// items once. Without it they double with each branch that changes the value.
const pyKeepOnceAbove = 64

func pyCombine(a, b pythonValue) pythonValue {
	choice := wsgiCombine(&a, &b)
	if pyEmpty(a) || pyEmpty(b) {
		if pyEmpty(a) {
			a = b
		}
		a.others, a.replaced = choice.others, choice.replaced
		return a
	}
	a.configuration = parse.JoinConfiguration(a.configuration, b.configuration)
	a.finite = nil
	if !a.constant || !b.constant || a.literal != b.literal || !slices.Equal(a.choices, b.choices) {
		a.constant = false
		a.literal = ""
		a.choices = nil
	}
	if len(b.deps) > 0 && a.binding != b.binding {
		a.binding = ""
	}
	a.rendered = a.rendered && b.rendered
	a.unknown = a.unknown || b.unknown
	a.taken = a.taken && b.taken
	if a.unnamed == nil {
		a.unnamed = b.unnamed
	}
	if a.file != b.file {
		a.file = ""
	}
	a.guessed = a.guessed || b.guessed

	a.deps = pyMergeDeps(a.deps, b.deps)
	if len(a.deps) > 64 {
		slices.SortStableFunc(a.deps, func(x, y pythonDep) int {
			switch {
			case x.late == y.late:
				return 0
			case y.late:
				return -1
			}
			return 1
		})
		a.deps = a.deps[:64]
		a.gaps = append(a.gaps, analysis.Gap{Kind: "dependency_limit", Detail: "Python value exceeds 64 dependency paths", At: a.deps[0].dep.Source.Span})
	}

	a.gaps = append(append([]analysis.Gap{}, a.gaps...), b.gaps...)
	if len(a.gaps) > pyKeepOnceAbove {
		a.gaps = pythonMergeGaps(a.gaps, nil)
	}
	a.built = a.built || b.built

	if a.table == "" {
		a.table = b.table
	}
	a.evidence = append(append([]analysis.Evidence{}, a.evidence...), b.evidence...)
	if len(a.evidence) > pyKeepOnceAbove {
		a.evidence = pythonMergeEvidence(a.evidence, nil)
	}
	if a.fields == nil {
		a.fields = b.fields
	}
	if choice.binding != "" {
		a.binding, a.callable = choice.binding, choice.callable
	}
	a.others, a.replaced = choice.others, choice.replaced
	return a
}
func pyEmpty(v pythonValue) bool {
	return len(v.configuration) == 0 && len(v.deps) == 0 && len(v.gaps) == 0 && v.fields == nil && !v.constant && v.binding == "" && len(v.evidence) == 0 && !v.built && !v.rendered && !v.unknown && v.callable == nil && v.unnamed == nil
}
func pyMergeDeps(a, b []pythonDep) []pythonDep {
	out := make([]pythonDep, 0, len(a)+len(b))
	seen := make(map[uint64][]int, len(a)+len(b))
	for _, list := range [][]pythonDep{a, b} {
		for _, d := range list {
			hash := dependencyHash(&d.dep)
			at := slices.IndexFunc(seen[hash], func(i int) bool {
				o := &out[i]
				return o.protection == d.protection && o.container == d.container && o.key == d.key && o.entry == d.entry && sameDependency(&o.dep, &d.dep)
			})
			if at < 0 {
				seen[hash] = append(seen[hash], len(out))
				out = append(out, d)
			} else if !d.late {
				out[seen[hash][at]].late = false
			}
		}
	}
	return out
}

// keepLate marks a value that code of a late branch sets or returns.
func (f *pythonFlow) keepLate(v pythonValue) pythonValue {
	if !f.late {
		return v
	}
	v.configuration = v.configuration.Late()
	v.deps = slices.Clone(v.deps)
	for i := range v.deps {
		v.deps[i].late = true
	}
	if v.fields != nil {
		fields := make(map[string]pythonValue, len(v.fields))
		for key, field := range v.fields {
			fields[key] = f.keepLate(field)
		}
		v.fields = fields
	}
	return v
}

func pyTransfer(v pythonValue, e analysis.Evidence) pythonValue {
	v.configuration = v.configuration.Transfer(e, "")
	v.deps = append([]pythonDep{}, v.deps...)
	for i := range v.deps {
		v.deps[i].dep.Transfers = append(append([]analysis.Evidence{}, v.deps[i].dep.Transfers...), e)
		if len(v.deps[i].dep.Transfers) > 48 {
			v.deps[i].dep.Transfers = v.deps[i].dep.Transfers[:48]
			// One gap says it: a gap for each further step made 'x' + a + a + ... quadratic.
			if !slices.ContainsFunc(v.gaps, func(g analysis.Gap) bool { return g.Kind == "transfer_limit" }) {
				v.gaps = append(v.gaps, analysis.Gap{Kind: "transfer_limit", Detail: "Python path exceeds 48 transfers", At: e.Span})
			}
		}

	}
	return v
}
func pyProtect(v pythonValue, p string) pythonValue {
	v.configuration = v.configuration.ClassifyTransform(p)
	v.deps = append([]pythonDep{}, v.deps...)
	for i := range v.deps {
		v.deps[i].protection = p
	}
	return v
}
func (f *pythonFlow) evalChildren(n *sitter.Node) pythonValue {
	var v pythonValue
	for i := uint(0); i < n.NamedChildCount(); i++ {
		v = pyCombine(v, f.eval(n.NamedChild(i)))
	}
	return v
}
func (f *pythonFlow) eval(n *sitter.Node) pythonValue {
	v := f.evalNative(n)
	if f.route.dispatch != nil {
		v = f.wsgiFunction(v, n)
	}
	v.finite = nil
	if proof := f.proveFinite(n); proof != nil {
		v.finite = &pythonFiniteValue{proof, f.invocation.ID}
	}
	return v
}
func (f *pythonFlow) evalNative(n *sitter.Node) pythonValue {
	if n != nil {
		if v, ok := f.witnessValues[n.Id()]; ok {
			return v
		}
	}

	if n == nil {
		return pythonValue{}
	}
	m := f.module
	switch n.Kind() {
	case "identifier":
		name := pyText(m, n)
		v, ok := f.env[name]
		if ok && !v.open() {
			return pyTransfer(v, m.evidence("value_reference", n))
		}
		if text, constant := pyStaticString(m, m.vars[name]); constant && !ok {
			return pythonValue{literal: text, constant: true, file: name, evidence: []analysis.Evidence{m.evidence("constant_binding", n)}}
		}
		unnamed := f.noteOpen(n)
		if object, ok := f.madeObject(n, name); ok {
			object.unnamed = unnamed
			return object
		}
		if f.qualified(pyText(m, n)) == "flask.request" {
			return pythonValue{binding: "flask_request"}
		}
		if f.qualified(pyText(m, n)) == "flask.session" {
			return f.source(n, "session", "")
		}
		binding := f.wsgiTableName(n)
		if binding == "" && f.packageLogger(n, 0) {
			binding = pyPackageLogger
		}
		unresolved := f.gap("python_value_unresolved", "Value definition is not resolved: "+name, n)
		return pythonValue{unknown: true, unnamed: unnamed, binding: binding, gaps: []analysis.Gap{unresolved}}
	case "integer", "float", "true", "false", "none":
		return pythonValue{literal: pyText(m, n), constant: true}
	case "string":
		if text, ok := pyLiteral(m, n); ok {
			return pythonValue{literal: text, constant: true, evidence: []analysis.Evidence{m.evidence("literal", n)}}
		}
		v := f.evalChildren(n)
		v.built = true
		return pyTransfer(v, m.evidence("string_interpolation", n))
	case "interpolation":
		return pyTransfer(f.evalChildren(n), m.evidence("string_interpolation", n))
	case "assignment", "augmented_assignment":
		if declaresOnly(n) {
			return pythonValue{}
		}
		f.falconBody(n)
		left, right := n.ChildByFieldName("left"), n.ChildByFieldName("right")
		v := f.eval(right)
		if n.Kind() == "augmented_assignment" {
			v = pyCombine(f.eval(left), v)
			v.built = true
		} else {
			f.storeInputs(left)
		}
		v = pyTransfer(v, m.evidence("assignment", n))
		f.pageField(n, left, v)
		if left != nil && left.Kind() == "identifier" {
			f.env[pyText(m, left)] = f.keepLate(v)
		} else if left != nil && n.Kind() == "assignment" && (left.Kind() == "pattern_list" || left.Kind() == "tuple_pattern") {
			// Tuple unpacking: each target conservatively inherits the whole value.
			for i := uint(0); i < left.NamedChildCount(); i++ {
				if target := left.NamedChild(i); target.Kind() == "identifier" {
					f.env[pyText(m, target)] = f.keepLate(pyTransfer(v, m.evidence("tuple_unpack", target)))
				}
			}
		}
		return v
	case "named_expression":
		if f.route.dispatch == nil {
			return f.evalChildren(n)
		}
		v := f.eval(n.ChildByFieldName("value"))
		f.env[pyText(m, n.ChildByFieldName("name"))] = v
		return v
	case "attribute", "subscript":
		return f.project(n)
	case "call":
		if v, ok := f.decodeCall(n); ok {
			return v
		}
		unnamed := f.noteOpen(n.ChildByFieldName("function"))
		v := f.call(n)
		if unnamed != nil {
			v.unnamed = unnamed
		}
		return v
	case "conditional_expression":
		if n.NamedChildCount() == 3 {
			f.eval(n.NamedChild(1))
			v := pyJoin(f.eval(n.NamedChild(0)), f.eval(n.NamedChild(2)), 0)
			return pyTransfer(v, m.evidence("conditional_value", n))
		}
		return pythonValue{gaps: []analysis.Gap{f.gap("python_expression_unresolved", "unsupported conditional shape", n)}}
	case "binary_operator", "boolean_operator", "comparison_operator":
		if n.Kind() == "binary_operator" && pyText(m, n.ChildByFieldName("operator")) == "+" {
			if text, ok := pyStaticString(m, n); ok {
				return pythonValue{literal: text, constant: true, evidence: []analysis.Evidence{m.evidence("literal", n)}}
			}
		}

		var v pythonValue
		pathObject := false
		for i := uint(0); i < n.NamedChildCount(); i++ {
			child := f.eval(n.NamedChild(i))
			pathObject = pathObject || child.binding == "pathlib_path"
			v = pyCombine(v, child)
		}
		if n.Kind() == "binary_operator" {
			v.built = true
			if pathObject && pyText(m, n.ChildByFieldName("operator")) == "/" {
				// pathlib's / operator joins path components and stays a path object.
				v.binding = "pathlib_path"
			}
		}
		if n.Kind() == "comparison_operator" {
			v = pyProtect(v, "non_content")
		}
		return pyTransfer(v, m.evidence("expression", n))
	case "lambda":
		if definitionInput(n) {
			return f.localCallable(n)
		}
		return f.evalChildren(n)
	case "dictionary":
		v := pythonValue{fields: map[string]pythonValue{}}
		var constants []analysis.Evidence
		plain := true // each value so far is a constant
		for i := uint(0); i < n.NamedChildCount(); i++ {
			pair := n.NamedChild(i)
			if pair.Kind() == "dictionary_splat" {
				v, constants = pyCombine(withEvidence(v, constants), f.evalChildren(pair)), nil
				plain = false
				continue
			}
			k := pair.ChildByFieldName("key")
			key, ok := pyLiteral(m, k)
			if !ok && k != nil {
				f.eval(k)
			}
			value := f.eval(pair.ChildByFieldName("value"))
			if plain = plain && plainConstant(value); plain && i > pyKeepOnceAbove {
				// In a long table one more constant only adds the place where it stands.
				constants = append(constants, value.evidence...)
			} else {
				v, constants = pyCombine(withEvidence(v, constants), value), nil
			}
			if ok {
				v.fields[key] = value
			}
		}
		return withEvidence(v, constants)
	case "set_comprehension":
		return f.comprehension(n)
	case "list_comprehension", "dictionary_comprehension", "generator_expression":
		var v pythonValue
		if n.Kind() == "generator_expression" && definitionInput(n) {
			// Creating a generator evaluates only its first iterable.
			for i := uint(0); i < n.NamedChildCount(); i++ {
				if clause := n.NamedChild(i); clause.Kind() == "for_in_clause" {
					first := f.eval(clause.ChildByFieldName("right"))
					v.generator = &pythonGenerator{module: m, node: n, first: first, env: maps.Clone(f.env), imports: maps.Clone(f.imports)}
					break
				}
			}
		} else {
			v = f.comprehension(n)
		}
		v.gaps = append(v.gaps, f.gap("python_comprehension_unresolved", "iteration, key restrictions and comprehensions require review", n))
		v.built = true
		return v
	case "list", "tuple", "expression_list", "set":
		v := f.evalChildren(n)
		v.generator = nil // iterating a container does not run generators stored in it
		return v
	case "parenthesized_expression", "await":
		return f.evalChildren(n)
	case "not_operator":
		return pyTransfer(pyProtect(f.evalChildren(n), "non_content"), m.evidence("expression", n))
	case "unary_operator":
		return pyTransfer(f.evalChildren(n), m.evidence("expression", n))
	default:
		return f.evalChildren(n)
	}
}

// definitionInput distinguishes creation of a deferred expression in
// a definition header from the ordinary reading of callback arguments.
func definitionInput(n *sitter.Node) bool {
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "default_parameter", "typed_default_parameter", "decorator", "class_definition":
			return true
		case "block":
			return false
		}
	}
	return false
}

// storeInputs reads only the expressions needed to locate the target.
// An identifier on its own takes a value without first reading it.
func (f *pythonFlow) storeInputs(n *sitter.Node) {
	if n == nil {
		return
	}
	switch n.Kind() {
	case "attribute":
		f.eval(n.ChildByFieldName("object"))
	case "subscript":
		f.evalChildren(n)
	case "tuple_pattern", "pattern_list", "list_pattern", "list_splat_pattern", "parenthesized_expression":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			f.storeInputs(n.NamedChild(i))
		}
	}
}

// comprehension reads a comprehension as before, but first gives each loop variable what
// its loop goes over (see loopItems): the call in [run(c) for c in request.args.getlist('c')]
// then gets the request value. The loops are read once, in their own order. The value of
// the comprehension has what its loops go over; see withoutLoopCopies.
func (f *pythonFlow) comprehension(n *sitter.Node) pythonValue {
	return f.iterate(n, nil)
}

// A generator used as a default captures the first iterable when the
// function is defined. Read the rest only when a consumer iterates it.
type pythonGenerator struct {
	module  *pythonModule
	node    *sitter.Node
	first   pythonValue
	env     map[string]pythonValue
	imports map[string]pythonImport
}

func (f *pythonFlow) consumeGenerator(v pythonValue) pythonValue {
	g := v.generator
	if g == nil {
		return v
	}
	h := f.clone()
	h.module, h.env, h.imports = g.module, maps.Clone(g.env), maps.Clone(g.imports)
	result := h.iterate(g.node, &g.first)
	result.gaps = pythonMergeGaps(result.gaps, v.gaps)
	return result
}

func (f *pythonFlow) iterate(n *sitter.Node, first *pythonValue) pythonValue {
	env, own := f.env, false
	defer func() { f.env = env }()
	items, bound := map[uintptr]pythonValue{}, map[uintptr]bool{}
	var targets []*sitter.Node
	for i := uint(1); i < n.NamedChildCount(); i++ {
		if c := n.NamedChild(i); c.Kind() == "for_in_clause" {
			if right := c.ChildByFieldName("right"); right != nil {
				var v pythonValue
				if first != nil {
					v, first = *first, nil
				} else {
					v = f.eval(right)
				}
				v = f.consumeGenerator(v)
				items[right.Id()] = v
				if len(v.deps) > 0 && !own {
					f.env, own = maps.Clone(env), true // the loop variables live in the comprehension
					if f.env == nil {
						f.env = map[string]pythonValue{}
					}
				}
				if left := c.ChildByFieldName("left"); left != nil && len(v.deps) > 0 {
					bound[left.Id()] = true
					targets = append(targets, left)
				}
				f.loopItems(c.ChildByFieldName("left"), v)
			}
		}
	}
	var v pythonValue
	for i := uint(0); i < n.NamedChildCount(); i++ {
		c := n.NamedChild(i)
		if c.Kind() != "for_in_clause" {
			v = pyCombine(v, f.eval(c))
			continue
		}
		for j := uint(0); j < c.NamedChildCount(); j++ {
			part := c.NamedChild(j)
			if read, ok := items[part.Id()]; ok {
				v = pyCombine(v, read)
			} else if !bound[part.Id()] {
				v = pyCombine(v, f.eval(part))
			}
		}
	}
	return f.withoutLoopCopies(v, targets)
}

// withoutLoopCopies drops the paths that reach the value of a comprehension through one of
// its loop variables when the comprehension has another path from the same source: the
// loop variable holds what its loop goes over, and that was read already. Each reading of
// it, in the element, a condition, a key and its value, added one more path and no source.
// A call in the element still gets the value of the loop variable when it is read.
func (f *pythonFlow) withoutLoopCopies(v pythonValue, targets []*sitter.Node) pythonValue {
	if len(targets) == 0 || len(v.deps) < 2 {
		return v
	}
	through := func(d pythonDep) bool {
		return slices.ContainsFunc(d.dep.Transfers, func(e analysis.Evidence) bool {
			return e.Kind == "loop_item" && e.Span.File == f.module.file && slices.ContainsFunc(targets, func(t *sitter.Node) bool {
				return uint(e.Span.StartByte) >= t.StartByte() && uint(e.Span.EndByte) <= t.EndByte()
			})
		})
	}
	source := func(d pythonDep) analysis.Span { return d.dep.Source.Span }
	direct := map[analysis.Span]bool{}
	for _, d := range v.deps {
		if !through(d) {
			direct[source(d)] = true
		}
	}
	kept := make([]pythonDep, 0, len(v.deps))
	for _, d := range v.deps {
		if !through(d) || !direct[source(d)] {
			kept = append(kept, d)
		}
	}
	v.deps = kept
	return v
}

// loopItems gives the variables of a loop the sources of what the loop goes over: an item
// of request.args.getlist('c') carries the request value. What a name held before stays
// possible, gaps included, so a loop that is read now only adds sources. A loop over values
// without a source changes nothing.
func (f *pythonFlow) loopItems(left *sitter.Node, items pythonValue) {
	if left == nil || len(items.deps) == 0 {
		return
	}
	m := f.module
	var bind func(*sitter.Node)
	bind = func(t *sitter.Node) {
		switch t.Kind() {
		case "identifier":
			item := pyCombine(f.evalNative(t), pythonValue{deps: items.deps})
			f.env[pyText(m, t)] = f.keepLate(pyTransfer(item, m.evidence("loop_item", t)))
		case "pattern_list", "tuple_pattern", "list_pattern", "parenthesized_expression", "tuple", "list", "list_splat_pattern":
			for i := uint(0); i < t.NamedChildCount(); i++ {
				bind(t.NamedChild(i))
			}
		}
	}
	bind(left)
}

// plainConstant reports a literal that carries nothing but the place where it stands.
func plainConstant(v pythonValue) bool {
	return v.constant && len(v.deps) == 0 && len(v.gaps) == 0 && len(v.configuration) == 0 && v.fields == nil && v.binding == "" && !v.built && !v.rendered && !v.unknown && v.callable == nil && v.unnamed == nil
}

func withEvidence(v pythonValue, more []analysis.Evidence) pythonValue {
	if len(more) > 0 {
		v.evidence = append(slices.Clip(v.evidence), more...)
		if len(v.evidence) > pyKeepOnceAbove {
			v.evidence = pythonMergeEvidence(v.evidence, nil)
		}
	}
	return v
}

func (f *pythonFlow) project(n *sitter.Node) pythonValue {
	m := f.module
	text := pyText(m, n)
	// The request binding must originate from Flask; lexical assignments override it.
	if n.Kind() == "attribute" {
		obj := n.ChildByFieldName("object")
		key := pyText(m, n.ChildByFieldName("attribute"))
		if f.qualified(pyText(m, obj)) == "flask.request" {
			switch key {
			case "args", "form", "values", "json", "cookies", "headers", "data", "files", "GET", "POST", "META", "_params", "forms", "query", "params":
				return f.source(n, key, "")
			case "method", "app", "remote_addr", "scheme", "is_secure", "endpoint", "url_rule", "blueprint", "resolver_match":
				// The server sets these from its own state: the peer address, the matched
				// rule. The client sends a path, a header, a body. request.user stays outside
				// data: a user chooses the name and the address at sign-up.
			default:
				// A reader that is not known here is still one: request.match_info, request.path.
				if f.route.route.Framework != "wsgi" {
					return f.source(n, generalContainer, key)
				}
			}
		}
		if f.qualified(pyText(m, obj)) == "flask.session" {
			return f.source(n, "session", key)
		}
		if f.qualified(pyText(m, obj)) == "flask.request.rel_url" && key == "query" {
			return f.source(n, "query", "")
		}
		if key == "payload" && f.set.receiver(m, pyText(m, obj), 0).kind == "flask_restx" {
			return f.source(n, "json", "")
		}
		v := f.eval(obj)
		if v.binding == ownerBinding {
			return f.ownerField(n, key)
		}
		if table := f.wsgiTableName(n); table != "" {
			v.binding = table
			return v
		}
		if f.packageLogger(n, 0) {
			v.binding = pyPackageLogger
			return v
		}
		if v.binding == "configuration_url" && (key == "hostname" || key == "port" || key == "scheme") {
			e := m.evidence("configuration_projection", n)
			return pythonValue{configuration: v.configuration.Transfer(e, analysis.ConfiguredURLMetadata)}
		}
		if v.binding == "http_response" && (key == "text" || key == "content") {
			e := m.evidence("external_response_source", n)
			return pythonValue{deps: []pythonDep{{dep: analysis.Dependency{Source: e, Transfers: []analysis.Evidence{}}, protection: "raw"}}}
		}
		return f.projectValue(v, key, n)
	}
	obj := n.ChildByFieldName("value")
	index := n.ChildByFieldName("subscript")
	key, _ := pyLiteral(m, index)
	if key != "" && f.qualified(pyText(m, obj)) == "os.environ" {
		return f.pythonConfigurationRead(n)
	}
	if v, ok := f.constantLookup(n); ok {
		return v
	}
	v := f.eval(obj)
	if f.route.route.Framework == "wsgi" && f.qualified(pyText(m, obj)) == "flask.request" && wsgiInput(key) {
		return f.source(n, "environ", key)
	}
	if f.qualified(pyText(m, obj)) == "flask.session" {
		return f.source(n, "session", key)
	}
	_ = text
	if v.binding == wsgiTableBinding || v.binding == wsgiGroupBinding {
		if selected, ok := f.wsgiSelect(v, f.eval(index), n); ok {
			return selected
		}
	}
	return f.projectValue(v, key, n)
}
func (f *pythonFlow) projectValue(v pythonValue, key string, n *sitter.Node) pythonValue {
	if field, ok := v.fields[key]; ok {
		return pyTransfer(field, f.module.evidence("field_projection", n))
	}
	if v.binding == "db_row" && v.table != "" {
		e := f.module.evidence("storage_source", n)
		return pythonValue{deps: []pythonDep{{dep: analysis.Dependency{Source: e, StorageKey: "python-sql:" + v.table + "." + key, Transfers: append([]analysis.Evidence{}, v.evidence...)}, protection: "raw"}}}
	}
	v = pyTransfer(v, f.module.evidence("field_projection", n))
	if len(v.configuration) > 0 {
		e := f.module.evidence("configuration_projection", n)
		if v.fields != nil && key != "" {
			v.configuration = nil
		} else {
			v.configuration = v.configuration.Transfer(e, analysis.ConfiguredUnknownContent)
		}
	}
	v.deps = append([]pythonDep{}, v.deps...)
	for i := range v.deps {
		if v.deps[i].key == "" || v.deps[i].container == generalContainer && key != "" {
			v.deps[i].key = key
			v.deps[i].dep.Transfers = append(v.deps[i].dep.Transfers, analysis.Evidence{Kind: "field_projection", Text: key, Span: parse.Span(f.module.file, n), SHA256: f.module.hash})
		}
	}
	for _, d := range v.deps {
		if d.key != "" && d.container != "session" && d.container != generalContainer && d.dep.Source.Kind == "input_source" && f.inputs != nil {
			f.inputs[d.container+"."+d.key] = pythonValue{deps: []pythonDep{d}}
		}
	}
	return v
}

// qualified resolves a name to its import-qualified form. Quart's request
// proxy has the Flask request shape, so it shares that source model.
func (f *pythonFlow) qualified(name string) string {
	q := f.qualifiedRaw(name)
	for _, proxy := range []string{"quart.request", "bottle.request"} {
		if q == proxy || strings.HasPrefix(q, proxy+".") {
			return "flask.request" + strings.TrimPrefix(q, proxy)
		}
	}
	if f.general() {
		return packageRequest(q)
	}
	return q
}

func (f *pythonFlow) qualifiedRaw(name string) string {
	root := strings.Split(name, ".")[0]
	if value, shadow := f.env[root]; shadow && !f.importedAround(root) {
		if value.binding == "flask_request" {
			return "flask.request" + strings.TrimPrefix(name, root)
		}
		return ""
	}
	if imp, ok := f.imports[root]; ok {
		q := imp.module
		if imp.name != "" {
			q += "." + imp.name
		}
		return q + strings.TrimPrefix(name, root)
	}
	if f.module.funcs[root] != nil || f.module.vars[root] != nil {
		return ""
	}
	return f.set.qualified(f.module, name)
}

// madeObject returns the logger, the Jinja environment or the path object that a name stands for,
// by the expression that makes it.
func (f *pythonFlow) madeObject(n *sitter.Node, name string) (pythonValue, bool) {
	m := f.module
	unresolved := []analysis.Gap{f.gap("python_value_unresolved", "Value definition is not resolved: "+name, n)}
	for _, made := range f.makers(name) {
		if first := pyFirstLogger(m, made); first != nil && first.Kind() == "call" {
			v := pythonValue{}
			switch f.qualified(pyText(m, first.ChildByFieldName("function"))) {
			case "logging.getLogger":
				v = pythonValue{binding: "logger", evidence: []analysis.Evidence{m.evidence("logger_binding", first)}}
			case "jinja2.Environment", "jinja2.environment.Environment", "jinja2.sandbox.SandboxedEnvironment":
				v = pythonValue{binding: "jinja_environment", evidence: []analysis.Evidence{m.evidence("sink_binding", first)}}
			}
			if v.binding != "" {
				if f.env[name].open() && made != f.env[name].made {
					v.unknown, v.gaps = true, unresolved // it can be another object than the one of the file
				}
				return v, true
			}
		}
		if made.Kind() == "call" && pyPathObjectNames[f.qualified(pyText(m, made.ChildByFieldName("function")))] {
			// A Path(...) keeps its legacy unresolved-value record; the binding only lets a
			// later read, write or / operator recognize the object.
			return pythonValue{unknown: true, binding: "pathlib_path", gaps: unresolved}, true
		}
	}
	return pythonValue{}, false
}
