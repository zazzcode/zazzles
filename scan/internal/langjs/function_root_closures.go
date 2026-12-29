package langjs

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// enterClosure reads a function that stands in the body, with the values around it. from
// is what the call works on that gets the function: the list of list.map(f).
func (f *flow) enterClosure(fn *sitter.Node, from value) { f.enterClosureAs(fn, from, false) }

// enterClosureAs is enterClosure. errorFirst says that the first parameter is the error of a
// completion callback of Node (nodeErrorFirst), which gets none of from.
func (f *flow) enterClosureAs(fn *sitter.Node, from value, errorFirst bool) {
	x, m, body := f.outside, f.module, fn.ChildByFieldName("body")
	key := keyOf(m, fn)
	if body == nil || x.all && x.seen[key] || !x.all && !x.way[key] {
		return
	}
	x.seen[key] = true
	child := *f
	child.env, child.uses, child.returns, child.conditions, child.work = x.closureEnv(f.env, m, fn), nil, nil, nil, 0
	child.context = append(slices.Clip(f.context), m.evidence("invoked_callable", body))
	child.gaps = slices.Clip(f.gaps)
	x.bind(&child, fn, from)
	if child.entry.ID != f.entry.ID {
		child.path = nil
	}
	if !x.all && child.entry.ID != f.entry.ID && child.entry.Kind == analysis.FunctionEntryKind {
		// The records are the root's own: what it inherits is the code around it. A function
		// read in its own function shows the calls of the language that get it by its name.
		var handing []originRef
		if x.forced != nil && x.forced.key == key {
			handing = x.use(m, fn).languageAt
		}
		around, gaps := x.aroundContext(m, fn, f.context, handing)
		child.context = append(around, child.context[len(f.context):]...)
		// The code around a root around it is shown again within this root's budget.
		child.gaps = append(slices.DeleteFunc(slices.Clone(child.gaps), aroundGap), gaps...)
	}
	if errorFirst {
		child.withoutError(fn)
	}
	back := f.aheadOfLogs(fn.EndByte())
	child.statements(body)
	back()
	f.uses = append(f.uses, child.uses...)
	if x.ownRoot(f, fn) {
		f.uses = append(f.uses, x.readOwnRoot(f, fn, from)...)
	}
}

// ownRoot reports a function in the handler of a known entry that is handed to a package:
// bus.on('job', (msg) => ...) in a route, a resolver or a gRPC method. The package calls it
// with data of its own, whenever, so it is a root of its own, as it is anywhere else. The
// entry reads it too, with its own values; those records stay as they are.
func (x *rootSearch) ownRoot(f *flow, fn *sitter.Node) bool {
	if x.all || f.entry.ID == "" || f.entry.Kind == analysis.FunctionEntryKind {
		return false
	}
	if _, known := x.entryOf(f.module, fn); known {
		return false
	}
	u := x.use(f.module, fn)
	return u.root && u.passed
}

// readOwnRoot reads a function that ownRoot reports as its own root. It keeps the values
// that it takes from the function around it, but a record of the root needs a value of its
// own parameters: one with values of the entry only is the entry's record.
func (x *rootSearch) readOwnRoot(f *flow, fn *sitter.Node, from value) []analysis.CandidateUse {
	m := f.module
	child := *f
	child.entry, child.invocation, child.path = analysis.EntryPoint{}, analysis.InvocationContext{}, nil
	child.env, child.uses, child.returns, child.conditions, child.work = x.closureEnv(f.env, m, fn), nil, nil, nil, 0
	around, gaps := x.aroundContext(m, fn, f.context, nil)
	child.context = append(around, m.evidence("invoked_callable", fn.ChildByFieldName("body")))
	// The limits of the entry are not those of the root.
	child.gaps = append(slices.DeleteFunc(slices.Clone(f.gaps), func(g analysis.Gap) bool { return slices.Contains(f.entry.Gaps, g) || aroundGap(g) }), gaps...)
	x.bind(&child, fn, from)
	back := f.aheadOfLogs(fn.EndByte())
	child.statements(fn.ChildByFieldName("body"))
	back()
	own := child.entry.ID
	return slices.DeleteFunc(child.uses, func(u analysis.CandidateUse) bool {
		return u.EntryID == own && !slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool {
			return d.Source.Kind == "input_source" && x.pick.claims[own][spanPlace(d.Source.Span)]
		})
	})
}

// enterHanded reads a function of the project that a call of the language gets, as
// items.forEach(handle) and setTimeout(later, 10, file) do: the function around the call
// leads to it as a call would. from is what it is called with.
func (f *flow) enterHanded(call *sitter.Node, ref originRef, from value, errorFirst bool) {
	x, body := f.outside, ref.n.ChildByFieldName("body")
	key := keyOf(ref.m, ref.n)
	if body == nil || !x.way[key] || x.entering[key] {
		return
	}
	if f.helpers != nil {
		if f.helpers.budget <= 0 {
			f.gaps = append(f.gaps, f.gap("helper_call_limit", "helper call expansion reached its depth or count limit: "+call.Utf8Text(f.module.src), call))
			return
		}
		f.helpers.budget--
	}
	x.entering[key] = true
	defer delete(x.entering, key)
	var conditions []modeledCondition
	child := flow{loggingReport: f.loggingReport, configuredLogs: f.configuredLogs, client: f.client, registration: f.registration, module: ref.m, set: f.set,
		entry: f.entry, invocation: f.invocation, env: map[string]value{}, depth: f.depth + 1, helpers: f.helpers, facts: f.facts, web: f.web, outside: x, conditions: &conditions}
	if ref.m == f.module && functionAround(ref.n) != nil {
		child.env = x.closureEnv(f.env, ref.m, ref.n) // a function written in the one that is read
	}
	child.context = append(slices.Clip(f.context), f.module.evidence("helper_call", call), ref.m.evidence("invoked_callable", body))
	child.path = append(slices.Clip(f.path), f.module.evidence("helper_call", call))
	child.gaps = slices.Clip(f.gaps)
	x.bind(&child, ref.n, from)
	if errorFirst {
		child.withoutError(ref.n)
	}
	back := f.aheadOfLogs(0)
	child.statements(body)
	back()
	f.uses = append(f.uses, child.uses...)
}

// withoutError takes from the first parameter of a completion callback of Node the values
// that bind gave it: it is the error of the call, so fs.writeFile(p, d, (err) => res.json({
// ok: !err })) sends none of p and d.
func (f *flow) withoutError(fn *sitter.Node) {
	if params := parameterPatterns(fn); len(params) > 0 && params[0] != nil && params[0].Kind() == "identifier" {
		f.env[params[0].Utf8Text(f.module.src)] = value{}
	}
}

// closureEnv is the part of env that a function can use: the names that stand in it.
// A copy of all names for each closure made the scan of a large file quadratic.
func (x *rootSearch) closureEnv(env map[string]value, m *sourceModule, fn *sitter.Node) map[string]value {
	out := map[string]value{}
	if len(env) == 0 {
		return out
	}
	for _, name := range x.namesIn(m, fn) {
		if v, ok := env[name]; ok {
			out[name] = v
		}
	}
	return out
}

// namesIn lists the names that stand in a function, once.
func (x *rootSearch) namesIn(m *sourceModule, fn *sitter.Node) []string {
	key := keyOf(m, fn)
	if names, ok := x.names[key]; ok {
		return names
	}
	seen := map[string]bool{}
	var names []string
	walkNodes(fn, func(n *sitter.Node) {
		switch n.Kind() {
		case "identifier", "shorthand_property_identifier", "this":
			if text := n.Utf8Text(m.src); !seen[text] {
				seen[text] = true
				names = append(names, text)
			}
		}
	})
	x.names[key] = names
	return names
}

// bind gives the parameters of a function their values. Those of a root hold outside
// data. A known entry stays the entry of what stands in its handler.
func (x *rootSearch) bind(f *flow, fn *sitter.Node, from value) {
	m, body := f.module, fn.ChildByFieldName("body")
	inputs := generalInputs(m, body)
	// As in a route known by its shape, the second parameter can be the response.
	var response []analysis.InputBinding
	if name := handlerParameter(body, 1, m.src); name != "" {
		response = []analysis.InputBinding{parse.HTTPInput("http.response", name, parameterEvidence(m, body, 1))}
	}
	outside := x.all
	if !x.all {
		u := x.use(m, fn)
		entry, known := x.entryOf(m, fn)
		forced := x.forced != nil && x.forced.key == keyOf(m, fn)
		switch {
		case known:
			f.entry, outside = entry, true
			f.invocation = x.invocationOf(entry)
			f.gaps = append(f.gaps, entry.Gaps...)
			f.context = append(f.context, entry.Location)
			if entry.HTTP != nil {
				// The settings of the application, such as its templates, stand where the
				// route is registered.
				if file, _, ok := strings.Cut(entry.InstanceID, ":"); ok {
					if owner := f.set.modules[file]; owner != nil {
						f.registration = owner
					}
				}
				// The route knows its response: it is no outside data.
				name := ""
				if len(response) > 0 {
					name = response[0].Parameter
				}
				for _, i := range f.invocation.Inputs {
					if i.Role == "http.response" {
						name, response = i.Parameter, nil
					}
				}
				inputs = slices.DeleteFunc(inputs, func(i analysis.InputBinding) bool { return i.Parameter == name })
				response = slices.DeleteFunc(response, func(i analysis.InputBinding) bool { return i.Parameter != name })
			}
		case forced:
			// The parameters of the functions around it can hold outside data too.
			inputs = append(closureInputs(m, fn), inputs...)
			var limit []analysis.Gap
			if x.forced.gap.Kind != "" {
				limit = append(limit, x.forced.gap)
			}
			e := x.make(m, fn, u, inputs, limit...)
			f.entry, f.invocation, outside = e.entry, e.invocation, true
			f.gaps = append(f.gaps, e.entry.Gaps...)
			for _, g := range limit {
				if !slices.Contains(f.gaps, g) {
					f.gaps = append(f.gaps, g)
				}
			}
			f.context = append(append(f.context, e.entry.Location), u.handed...)
		case f.entry.ID != "" && f.entry.Kind != analysis.FunctionEntryKind:
			if len(u.handed) > 0 {
				f.gaps = append(f.gaps, analysis.FunctionOrigin(parse.Span(m.file, fn)))
			}
		case u.root:
			e := x.make(m, fn, u, inputs)
			f.entry, f.invocation, outside = e.entry, e.invocation, true
			f.gaps = append(f.gaps, e.entry.Gaps...)
			f.context = append(append(f.context, e.entry.Location), u.handed...)
		}
	}
	for _, input := range inputs {
		f.env[input.Parameter] = from
	}
	if outside {
		requested := f.invocation.Inputs
		if f.entry.HTTP != nil && slices.ContainsFunc(requested, func(i analysis.InputBinding) bool { return i.Role == "http.request" }) && !nextFramework(f.entry.HTTP.Framework) {
			f.seedInvocation() // the fields of the request are known
			return
		}
		f.invocation.Inputs = append(inputs, response...)
		f.seedInvocation()
		if f.entry.ID != "" && !x.all {
			x.pick.claim(f.entry.ID, inputs)
		}
	}
}

// closureInputs are the parameters of the functions around a function.
func closureInputs(m *sourceModule, fn *sitter.Node) []analysis.InputBinding {
	var around []*sitter.Node
	for p := functionAround(fn); p != nil; p = functionAround(p) {
		around = append(around, p)
	}
	var out []analysis.InputBinding
	for i := len(around) - 1; i >= 0; i-- {
		if body := around[i].ChildByFieldName("body"); body != nil {
			out = append(out, generalInputs(m, body)...)
		}
	}
	return out
}

// enterHandedArguments reads the functions of the project that a call of the language gets,
// by their names or written in place (handed are their places in values). They are called
// with what the call works on and with its other arguments: f in setTimeout((f) => ..., 10,
// file) gets file, out in zlib.inflate(buf, (err, out) => ...) gets buf.
func (f *flow) enterHandedArguments(call, fn, args *sitter.Node, chained value, values []value, handed []int) {
	errorFirst := f.set.nodeErrorFirst(f.module, call)
	from := chained
	if fn.Kind() == "member_expression" && len(chained.deps) == 0 {
		from = f.eval(fn.ChildByFieldName("object"))
	}
	for i, v := range values {
		if !slices.Contains(handed, i) {
			from = combine(from, v)
		}
	}
	for _, i := range handed {
		if arg := args.NamedChild(uint(i)); isFunction(arg) {
			f.enterClosureAs(arg, from, errorFirst)
			continue
		}
		for _, ref := range f.outside.functionsAt(f.module, args.NamedChild(uint(i))) {
			f.enterHanded(call, ref, from, errorFirst)
		}
	}
}

// handedByName runs the step of enterHandedArguments for a call that templateCall models
// whole, such as fs.readFile(p, after): its value is returned before the arguments are read,
// so a function handed to it by its name would not be read under the function around it.
// The function gets the other arguments, as for any other call of the language.
func (f *flow) handedByName(call, fn, args *sitter.Node) {
	if f.outside == nil || f.outside.all || args == nil {
		return
	}
	var handed []int
	for i := uint(0); i < args.NamedChildCount(); i++ {
		if arg := args.NamedChild(i); (arg.Kind() == "identifier" || arg.Kind() == "member_expression") && f.set.languageCallback(f.module, call, arg) && len(f.outside.functionsAt(f.module, arg)) > 0 {
			handed = append(handed, int(i))
		}
	}
	if len(handed) == 0 {
		return
	}
	values := make([]value, args.NamedChildCount())
	for i := range values {
		if !slices.Contains(handed, i) {
			values[i] = f.eval(args.NamedChild(uint(i)))
		}
	}
	f.enterHandedArguments(call, fn, args, value{}, values, handed)
}
