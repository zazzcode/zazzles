package langpy

import (
	"fmt"
	"slices"
	"sort"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

type pythonDep struct {
	dep                               analysis.Dependency
	protection, container, key, entry string
	// late marks a path that code of a late branch set or returned. A full list
	// drops these first.
	late bool
}
type pythonBoundCallable struct {
	module   *pythonModule
	fn       *sitter.Node
	closure  map[string]pythonValue
	made     *pythonFlow // the state at a def in a handler, else nil
	evidence []analysis.Evidence
	indirect bool // the call does not show all arguments
	open     bool // another import can give another function (importOpen)
}

type pythonValue struct {
	configuration parse.ConfigurationPaths
	finite        *pythonFiniteValue
	callable      *pythonBoundCallable
	// others are functions that this value can be instead of callable; replaced: it
	// can also be one that is not known. Only an entry of a path table sets them.
	others   []*pythonBoundCallable
	replaced bool

	deps            []pythonDep
	gaps            []analysis.Gap
	fields          map[string]pythonValue
	literal         string
	constant        bool
	known           string   // the kind of the literal that this value surely is (known_values.go)
	choices         []string // the texts of a constant with no single one (constantLookup)
	binding, table  string
	driver          string
	templateEscape  string
	evidence        []analysis.Evidence
	built, rendered bool
	unknown         bool
	// taken marks a name that a function around binds, so that it is not the one of the file; made
	// is the expression or the def that alone sets it there, and inner says that this function is
	// not around the handler but the handler itself, or one that it calls. See openEnclosingNames.
	taken, inner bool
	made         *sitter.Node
	// file is the name under which the file has this text.
	file string
	// unnamed is the gap of a name whose value is not known (noteOpen), when this value comes from
	// it: the name itself, what a call that names it returns, or a value that has such a part.
	unnamed *analysis.Gap
	// guessed: the text comes from a function that another import can replace. It rules out no
	// branch, and an output of the template that it names is recorded also when it escapes.
	guessed bool
	// methods resolves self.<name>() for a class-based resource handler.
	methods map[string]*pythonBoundCallable
	// thread is a threading.Thread whose target runs on start().
	thread *pythonThread
	// regex is set on the match object of a literal re.match/fullmatch/search.
	regex *pythonRegex
}

// pythonRegex is the literal expression of a re match whose object a value
// holds (close-findings-gaps D-4).
type pythonRegex struct {
	pattern, flags, text string
	call                 analysis.Evidence
}
type pythonThread struct {
	callable *pythonBoundCallable
	args     []pythonValue
	node     *sitter.Node
}
type pythonWrite struct {
	value    pythonValue
	entry    string
	evidence analysis.Evidence
}
type pythonFlow struct {
	configuredLogs  *parse.ConfiguredLogging
	selectionActive bool
	// outputEscapes is set while a template output that escapes is recorded.
	outputEscapes bool
	// settledQuiet drops the records of such outputs: a template found by its name.
	settledQuiet bool
	templateUsed map[string]bool
	// unpacked is set while the outputs of an inline template with **data are read.
	unpacked      *unpackedData
	witnessValues map[uintptr]pythonValue
	set           *pythonSet
	module        *pythonModule
	route         pythonRoute
	invocation    analysis.InvocationContext
	report        *analysis.AnalysisReport
	env           map[string]pythonValue
	settled       map[string]bool // the parameters whose argument is a settled path (settledPath)
	context       []analysis.Evidence
	gaps          []analysis.Gap
	depth         int
	work          *int
	headerWork    *int // the calls that readHere follows
	followed      *wsgiFollowed
	// late is set in the branches after the first elif of a chain. They have
	// their own limit of helper calls, so that they take none from the code that
	// follows the chain.
	late     bool
	lateWork *int
	// holds are the conditions under which the current statement runs. The context
	// also keeps those of helpers that have returned, and only some of a long chain.
	holds []analysis.Evidence
	// entryGaps are gaps of the entry that are not part of the flow after them.
	entryGaps *[]analysis.Gap
	stack     map[string]bool
	returns   pythonValue
	imports   map[string]pythonImport
	inputs    map[string]pythonValue
	guards    map[string][]analysis.Gap
	// sqlAssign caches the assignments of a name in a scope for SQL text records.
	sqlAssign map[sqlAssignKey][]sqlAssignStep
	// sqlWork bounds and records one SQL text argument's reading; sqlDepth is the
	// helper level the reading is in; sqlReturns caches the returns of helpers.
	sqlWork    *sqlTextWork
	sqlDepth   int
	sqlReturns map[uintptr][]*sitter.Node
	// path holds the calls that are open on the way to the statement being
	// read, outermost first. context keeps calls that have returned too.
	path []analysis.Evidence
	// entered is the call that followed_methods.go runs now. repeats is set in its caller: the
	// arguments were read before, so their calls are not noted again.
	entered uintptr
	repeats bool
	// read holds which calls were read (statement_calls.go), and aloneBudget the limit of those
	// that a function which is read on its own reads there.
	read        *readCalls
	aloneBudget *methodBudget
	logWrites   *parse.LogWrites
	// logWriteList are the writes in the body that is read (log_writes.go).
	logWriteList *parse.LogWriteList
	// alone: this reads such a call. A lambda or a comprehension in it then has its own names.
	alone  bool
	budget *methodBudget // of the calls that followed_methods.go runs, else nil
}

func pyBody(n *sitter.Node) *sitter.Node {
	if b := pyField(n, "body"); b != nil {
		return b
	}
	if n != nil {
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if c := n.NamedChild(i); c.Kind() == "block" {
				return c
			}
		}
	}
	return nil
}
func (f *pythonFlow) gap(kind, detail string, n *sitter.Node) analysis.Gap {
	return analysis.Gap{Kind: kind, Detail: detail, At: parse.Span(f.module.file, n)}
}
func (f *pythonFlow) keepGaps(gaps []analysis.Gap) {
	if f.entryGaps != nil {
		*f.entryGaps = pythonMergeGaps(*f.entryGaps, gaps)
	}
}

// calls returns the count of helper calls that this part of the handler uses,
// and its limit.
func (f *pythonFlow) calls() (*int, int) {
	if f.late && f.lateWork != nil {
		return f.lateWork, 96
	}
	return f.work, 24
}

func (s *pythonSet) analyze(out *analysis.AnalysisReport, r pythonRoute) {
	m := r.module
	handler := m.evidence("invoked_callable", r.fn)
	site := r.registeredIn()
	registration := site.evidence("entry_registration", r.decorator)
	registration.Span = r.route.Registration
	registration.Text = string(site.src[registration.Span.StartByte:registration.Span.EndByte])
	registration.ModelText = parse.ModelSource(site.src, uint(registration.Span.StartByte), uint(registration.Span.EndByte), site.comments)
	instance := r.instance
	if instance == "" {
		instance = m.file + ":" + m.hash + ":" + r.route.Framework
	}
	entry := parse.HTTPEntry(r.route, registration, instance)
	entry.Gaps = append([]analysis.Gap{}, r.gaps...)
	mechanism := "decorator_registration"
	if r.generated {
		mechanism = "factory_expansion"
	}
	registered := []analysis.Evidence{handler, site.evidence("route_registration", r.decorator)}
	if r.function != nil {
		entry, mechanism = *r.function, "function_origin_unread"
		registered = append(registered[:1], entry.Function.HandedOver...)
	}
	invocation := parse.RegisterInvocation(out, entry, &handler, mechanism, nil, r.gaps)
	if r.function == nil && r.route.Framework == generalFramework {
		nameHandler(out, handlerName(pythonDefinition{m, r.fn}))
	}
	if r.generated {
		out.Registrations[len(out.Registrations)-1].DerivedFrom = r.provenance
	}
	work, lateWork, headerWork := 0, 0, 0
	followed := wsgiFollowed{}
	f := &pythonFlow{set: s, module: m, route: r, followed: &followed, invocation: invocation, report: out, env: map[string]pythonValue{}, context: append(registered, r.receiver.evidence...), gaps: append([]analysis.Gap{}, r.gaps...), work: &work, lateWork: &lateWork, headerWork: &headerWork, entryGaps: &[]analysis.Gap{}, stack: map[string]bool{}, aloneBudget: &methodBudget{what: budgetAlone}, logWrites: &parse.LogWrites{}}
	defer f.closeEntry()
	defer func() {
		if f.aloneBudget.cut != nil {
			f.keepGaps([]analysis.Gap{*f.aloneBudget.cut})
		}
	}()
	f.configuredLogs = &parse.ConfiguredLogging{}
	f.guards = map[string][]analysis.Gap{}
	f.inputs = map[string]pythonValue{}
	f.imports = map[string]pythonImport{}
	f.context = append(f.context, s.formPolicies(r)...)
	f.openEnclosingNames(r.fn)
	f.limitOpenNames(r.fn)
	keys := []string{}
	for k := range r.closures {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := r.closures[k]
		taken := f.env[k].taken
		if !v.isText() && taken {
			continue // an object gives its name no value, and openEnclosingNames took the name
		}
		if !v.isText() {
			// The name is taken, so it is neither an empty text nor the name of the file.
			f.env[k] = pythonValue{unknown: true, gaps: []analysis.Gap{{Kind: "python_value_unresolved", Detail: "Value definition is not resolved: " + k, At: v.evidence[0].Span}}}
			continue
		}
		value := v.value()
		if !taken {
			value.file = k
		}
		f.env[k] = value
		f.invocation.Closures = append(f.invocation.Closures, analysis.InputBinding{Constant: &v.text, Role: "closure", Parameter: k, Origin: analysis.InputOrigin{Kind: "constant", Evidence: v.evidence}})
	}
	f.context = append(f.context, r.provenance...)
	f.parameters(r.fn)
	if r.function != nil {
		f.aroundLogs(r.fn)
	}
	f.noteReads(r.fn)
	out.InvocationContexts[len(out.InvocationContexts)-1] = f.invocation
	if body := r.fn.ChildByFieldName("body"); r.fn.Kind() == "lambda" {
		since := f.begin()
		f.eval(body)
		f.readRest(since, nil, body)
	} else {
		f.block(body)
	}
	out.Uses = append(out.Uses, f.configuredLogs.Uses()...)
	f.keepGaps(f.configuredLogs.Gaps())
	f.finishValidation()
	f.gaps = append(f.gaps, followed.gaps...)
	if r.dispatch != nil && !followed.run {
		f.gaps = append(f.gaps, analysis.Gap{Kind: "python_dispatch_unresolved", Detail: "The call of the function that the request path selects is not followed", At: r.route.Registration})
	}
}

// closeEntry gives the entry the gaps of its reading. It runs also when the reading fails: the
// records until then are kept.
func (f *pythonFlow) closeEntry() {
	for i := range f.report.Entries {
		if e := &f.report.Entries[i]; e.ID == f.invocation.EntryID {
			e.Gaps = pythonMergeGaps(pythonMergeGaps(e.Gaps, f.gaps), *f.entryGaps)
		}
	}
}
func (f *pythonFlow) clone() *pythonFlow {
	c := *f
	c.witnessValues = nil
	c.holds = slices.Clip(f.holds)
	c.env = map[string]pythonValue{}
	for k, v := range f.env {
		c.env[k] = v
	}
	c.gaps = append([]analysis.Gap{}, f.gaps...)
	c.context = append([]analysis.Evidence{}, f.context...)
	c.guards = map[string][]analysis.Gap{}
	for k, v := range f.guards {
		c.guards[k] = append([]analysis.Gap{}, v...)
	}
	c.returns = pythonValue{}
	c.imports = map[string]pythonImport{}
	for k, v := range f.imports {
		c.imports[k] = v
	}
	return &c
}
func (f *pythonFlow) merge(branches ...*pythonFlow) {
	keys := map[string]bool{}
	for _, b := range branches {
		f.mergeGuards(b)
		f.gaps = pythonMergeGaps(f.gaps, b.gaps)
		f.returns = pyJoin(f.returns, b.returns, 0)
		for k := range b.env {
			keys[k] = true
		}
	}
	for key := range keys {
		var v pythonValue
		for _, b := range branches {
			if value, ok := b.env[key]; ok {
				v = pyJoin(v, value, 0)
			} else {
				v = pyJoin(v, pythonValue{unknown: true}, 0)
			}
		}
		v.known = ""
		if first := branches[0].env[key]; !slices.ContainsFunc(branches, func(b *pythonFlow) bool {
			other := b.env[key]
			return other.known != first.known || other.literal != first.literal
		}) {
			v.known = first.known
		}
		f.env[key] = v
	}
}

// block returns true when the modeled path cannot fall through.
func (f *pythonFlow) addUse(kind string, n *sitter.Node, v pythonValue) *analysis.CandidateUse {
	v.gaps = append(v.gaps, f.guardGaps(v)...)
	deps := []analysis.Dependency{}
	for _, d := range v.deps {
		deps = append(deps, d.dep)
	}
	u := analysis.CandidateUse{ID: fmt.Sprintf("use:%s:%s:%d:%s", f.invocation.ID, f.module.file, n.StartByte(), kind), EntryID: f.invocation.EntryID, InvocationContextID: f.invocation.ID, Kind: kind, Sink: f.module.evidence(kind, n), Dependencies: deps, Context: append([]analysis.Evidence{}, f.context...), Gaps: append(append([]analysis.Gap{}, f.gaps...), v.gaps...), Assessment: analysis.Assessment{Status: "not_run"}, CallPath: f.path}
	f.report.Uses = append(f.report.Uses, u)
	return &f.report.Uses[len(f.report.Uses)-1]
}

func (f *pythonFlow) finishValidation() {
	sunk := map[string]bool{}
	for _, u := range f.report.Uses {
		if u.EntryID != f.invocation.EntryID || u.Kind != "sql_query_candidate" {
			continue
		}
		for _, d := range u.Dependencies {
			for key, v := range f.inputs {
				for _, input := range v.deps {
					if input.dep.Source.Span == d.Source.Span {
						sunk[key] = true
					}
				}
			}
		}
	}
	keys := []string{}
	for key := range f.inputs {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		policy := f.fieldPolicy(key)
		if sunk[key] && len(policy) == 0 {
			continue
		}
		v := f.inputs[key]
		if len(v.deps) == 0 {
			continue
		}
		sink := v.deps[0].dep.Source
		u := analysis.CandidateUse{ID: "input:" + f.invocation.ID + ":" + key, EntryID: f.invocation.EntryID, InvocationContextID: f.invocation.ID, Kind: "input_validation_candidate", Sink: sink, Context: append([]analysis.Evidence{}, f.context...), Gaps: append([]analysis.Gap{}, f.gaps...), Assessment: analysis.Assessment{Status: "not_run"}, Dependencies: []analysis.Dependency{v.deps[0].dep}}
		if len(policy) > 0 {
			f.validationClaim(&u, key, v, policy)
		} else {
			u.Gaps = append(u.Gaps, analysis.Gap{Kind: "input_validation_unresolved", Detail: key + ": assess actual enforcing conditions in handler; no external business policy was supplied", At: sink.Span})
		}
		f.report.Uses = append(f.report.Uses, u)
	}
}
