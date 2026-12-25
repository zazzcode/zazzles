package langjs

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/internal/sensitivefields"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

type importBinding struct {
	module, name string
	declaration  *sitter.Node
}
type sourceModule struct {
	shadowQueries        map[shadowQuery]bool
	interpreterMutations map[string]bool
	// names is the lazily built index of the names that the file binds; see constant.
	names *parse.Bindings
	// source is what parse.AttachSQLTextSource reads of this file, built once.
	source *sourceCache
	top    *topNames // see topLevel
	// claimBody is the function of a function entry while one record of it is assembled; see
	// functionBody.
	claimBody analysis.Span
	// recovered names the byte-preserving grammar workarounds that parsed this module.
	recovered []string
	// awaitedCalls are generic calls whose `await` was blanked for parsing.
	awaitedCalls map[uint]bool
	// commandNames holds CommonJS destructured child_process members. They are
	// kept apart from imports so no other analyzer's module resolution changes.
	commandNames map[string]importBinding
	// fsNames holds CommonJS destructured Node fs members, kept apart from imports
	// for the same reason.
	fsNames        map[string]importBinding
	commentsReady  bool
	comments       []parse.SourceComment
	browserGlobals map[string]analysis.Evidence
	file           string
	src            []byte
	hash           string
	tree           *sitter.Tree
	funcs          map[string]*sitter.Node
	exports        map[string]*sitter.Node
	// requireExport is the module path of `module.exports = require('./x')`, and
	// exportHolder the top-level object literal of `module.exports = store`.
	// Only the shared module lookup (moduleMember) reads them; every older
	// reader sees the exports table as it was.
	requireExport string
	exportHolder  *sitter.Node
	// exportRefs caches exportReferences.
	exportRefs      []*sitter.Node
	exportRefsKnown bool
	imports         map[string]importBinding
	express         map[string]bool
	receivers       map[string]bool
	// applicationCount caches applications.
	applicationCount int
	applicationsRead bool
	// uses caches the use calls on verified receivers; see guard_order.go.
	uses     []receiverCall
	usesRead bool
	// mounts lists the use calls that get a router, by router.
	mounts map[string][]receiverCall
	// unreadUses names the receivers that have a use which is not read.
	unreadUses map[string]bool
	// identNodes lists the identifiers of the module by their text.
	identNodes map[string][]*sitter.Node
	// callsByName lists the calls of a plain name.
	callsByName map[string][]*sitter.Node
	// parameterPlaces caches parameterReceivers by function and position.
	parameterPlaces map[string][]receiverPlace
	// order caches runsFirst by the two calls.
	order map[[2]uintptr]bool
	// usePaths caches usePath by call.
	usePaths map[uintptr]usePathResult
	// generatedOn names the application that generated endpoints are registered
	// on, empty when it is not known; see resources.go.
	generatedOn string
	// bindings is the lazily built write index; see binding_index.go.
	bindings *bindingIndex
	// calls caches call-site resolutions by node; see call_index.go.
	calls map[uintptr]callResolution
	// refsUnstable names module bindings with a use that is not a plain read;
	// see callable_summary.go.
	refsUnstable map[string]bool
	// written counts the writes that writesTo compares; see route_values.go.
	written map[string]int
	// stages caches stagesOf by the call of the registration.
	stages map[stageKey][]routeValue
	// origins is the lazily built index of assignments and calls in origin_definitions.go.
	origins *originIndex
	// scopeIndex is the lazily built index of declared names; see scope_names.go.
	scopeIndex *scopeNames
	// scopeNodeLists lists the nodes of each scope that walkScope reads; see scopeNodes.
	scopeNodeLists map[uintptr][]*sitter.Node
	// registered is the lazily built index of registrations; see http_dispatch_context.go.
	registered *registrationIndex
	// passedReceivers gives, by function node, the parameters that calls in a
	// scanned module binds to a verified Express receiver; see express_passed_receiver.go.
	passedReceivers map[uintptr]map[string][]receiverPlace
}

type moduleSet struct {
	// These find the pages of render calls, by package (page_templates.go).
	pages        *parse.PageTemplates
	pageSets     parse.PageSets[value]
	given        parse.ScopeValues          // what made the objects of page calls
	pageMaps     parse.PageMaps             // what the code does to the maps that pages get
	handlerNames map[string]map[string]bool // what each function gets, for page calls
	pageSetups   map[pageScope]pageSetup
	helpersOf    map[pageScope]map[string][]helperDefinition
	// plainParameters says of a parameter that a router passed for it is mounted
	// nowhere; see plainParameter.
	plainParameters         map[string]bool
	sensitiveFields         *sensitivefields.List // the list of names that counts for the target
	inputs                  *analysis.InputRecorder
	swaggerInitializerScope *bool
	disclosurePending       []disclosureEmission
	disclosureCredentials   map[string]map[string][]analysis.Evidence
	disclosurePrisma        map[string]*disclosureSchema
	disclosureMongoose      map[string]*disclosureModel
	disclosureSequelize     map[string]*disclosureModel
	disclosureRelations     map[string][]disclosureRelation
	// sqlText holds the SQL statement text records' state (sql_text_record.go).
	sqlText sqlTextState
	// credentialAttrs names the model attributes a set accessor fills from a
	// fast digest (decision D-6); account enumeration reads it to exclude logins.
	credentialAttrs map[string]bool
	// owned is the lazily built index of owned models (authorization_reads.go).
	owned map[string]analysis.Evidence
	// owner is the lazily built index of owner-reference keys (owner_reference.go).
	owner           map[string][]ownerRef
	pollutionWrites map[uintptr][]pollutionWrite
	pollutionInline map[uintptr]map[uintptr][]pollutionWrite
	witnessPlans    map[string]*jsWitnessPlan
	prismaSchemas   map[string]map[string]map[string]string
	browserStates   map[string]*browserEvents
	tsConfigs       map[string]*tsConfig
	// defsMemo keeps nameDefs for each name while the collection of value uses of step 06
	// runs (runValueUses): it resolves many places through the same names, and defsOf
	// climbs the tree again each time (06.P). Nil outside it. The trees and the import
	// tables do not change in a scan, and no caller changes the definitions it gets.
	defsMemo        map[calledPlaceKey][]originDef
	next            *nextState
	nextConfigs     map[string]*nextConfigFacts
	nextMiddlewares map[string]*nextMiddleware
	nodeHTTP        map[string]*nodeHTTPContext
	servers         *nodeServers
	graphqlRecords  int
	grpcRecords     int
	grpcProtos      map[string]grpcProtoResult
	storageWrites   map[string][]storageWrite
	tableModels     map[string]string
	restResources   []restResource
	signedTokens    []signedToken
	angularUnits    []*angularUnit
	producers       []jsonProducer
	// ownAPI holds server-side helper calls that return the JSON body of a
	// fetch to a route of this repository, keyed by the call's span.
	ownAPI        map[string]ownAPICall
	modelEvidence map[string][]analysis.Evidence
	mounts        *routerMounts   // see router_mounts.go
	values        *valueMemory    // see route_values.go
	routeLimits   routeLimits     // see route_limits.go
	routeObjects  map[string]bool // files whose route(path) calls are reported
	text          *parse.TextSources
	packageFiles  map[string]*packageFile
	contextLimits []analysis.Gap
	contextFields []string
	anyMember     bool // see readsInput
	root          string
	parsers       *parsers
	modules       map[string]*sourceModule
	allowed       map[string]bool
	// summaries caches L4 callable summaries by callable key; see callable_summary.go.
	summaries map[string]*callableSummary
	// summaryNoLoad is set while summaries are built: a summary never loads a
	// module, so it cannot change which files a scan reports.
	summaryNoLoad bool
	// lookupOff, set only by tests, resolves every name as resolveBase does and
	// records nothing the shared module lookup alone reads.
	lookupOff bool
	// storeActive is set when a scanned file names a database package of
	// storePackages; without one no call can derive from it (package_origin.go).
	storeActive bool
	// valueUses is the collection of value uses, when it is asked for (value_uses.go).
	valueUses *jsValueUses
	// functionRefs caches functionsOf by callee (origin_resolution.go).
	functionRefs map[calleeKey]calleeTargets
	// fileOrder is the sorted list moduleFiles last gave.
	fileOrder []string
	// resolveSteps counts the steps of resolveRefs, so a test can measure how
	// the cost of resolving definitions grows with the repository.
	resolveSteps int
}

// readResolvedInput retains the original logical input path after the caller
// has proved containment and selected the physical file.
func readResolvedInput(inputs *analysis.InputRecorder, file, real, role string, before os.FileInfo) ([]byte, error) {
	data, err := os.ReadFile(real)
	if inputs != nil {
		if err != nil {
			inputs.ObserveError(file, role, err)
		} else {
			after, _ := os.Stat(real)
			inputs.ObserveRead(file, role, data, before, after)
		}
	}
	return data, err
}

func (s *moduleSet) close() {
	for _, m := range s.modules {
		m.tree.Close()
	}
	if s.parsers != nil {
		s.parsers.close()
	}
}

func (s *moduleSet) load(file string) (*sourceModule, error) {
	file = filepath.ToSlash(filepath.Clean(file))
	if m := s.modules[file]; m != nil {
		return m, nil
	}
	if s.summaryNoLoad {
		return nil, fmt.Errorf("module not loaded while building summaries: %s", file)
	}
	if !s.allowed[file] {
		return nil, fmt.Errorf("module outside selected target sources: %s", file)
	}
	src, err := s.inputs.ReadFile(filepath.Join(s.root, filepath.FromSlash(file)), "source")
	if err != nil {
		return nil, err
	}
	if len(src) > 2<<20 {
		return nil, fmt.Errorf("source exceeds 2 MiB limit: %s", file)
	}
	// A set built for an inventory with no JS/TS files opens no grammar; the
	// first module it ever loads opens them. Every other parser use runs inside
	// a flow over a loaded module, so it always finds them open.
	if s.parsers == nil {
		ps, err := newParsers()
		if err != nil {
			return nil, err
		}
		s.parsers = ps
	}
	parseSource := src
	parser := s.parsers.forPath(file)
	if filepath.Ext(file) == ".vue" {
		parseSource = vueScriptSource(src)
		parser = s.parsers.forPath("component.ts")
	}
	tree, recovered := parseRecovered(parser, parseSource)
	if tree == nil {
		return nil, fmt.Errorf("no syntax tree: %s", file)
	}
	var awaited map[uint]bool
	if len(recovered) == 0 && s.nextProjectFor(file) != nil && (strings.HasSuffix(file, ".ts") || strings.HasSuffix(file, ".tsx")) {
		tree, awaited = reparseTypedAwaits(parser, tree, parseSource)
	}
	m := &sourceModule{source: &sourceCache{}, awaitedCalls: awaited, recovered: recovered, file: file, src: src, hash: fmt.Sprintf("%x", sha256.Sum256(src)), tree: tree,
		funcs: map[string]*sitter.Node{}, exports: map[string]*sitter.Node{}, imports: map[string]importBinding{}, express: map[string]bool{}, receivers: map[string]bool{}, commandNames: map[string]importBinding{}, fsNames: map[string]importBinding{}}
	s.modules[file] = m
	top := tree.RootNode()
	defaultName := ""
	for i := uint(0); i < top.NamedChildCount(); i++ {
		n := top.NamedChild(i)
		if n.Kind() == "import_statement" {
			m.readImport(n)
			continue
		}
		m.readCommonJSExport(n)
		exported := n.Kind() == "export_statement"
		if exported {
			byDefault := false
			for j := uint(0); j < n.ChildCount(); j++ {
				byDefault = byDefault || n.Child(j).Kind() == "default"
			}
			if v := n.ChildByFieldName("value"); v != nil {
				switch {
				case isFunction(v):
					m.exports["default"] = v // export default () => ...
				case byDefault && v.Kind() == "object":
					m.exports["default"] = v // export default { merge }
				case byDefault && v.Kind() == "identifier":
					defaultName = v.Utf8Text(src) // export default merge
				}
			}
			n = n.ChildByFieldName("declaration")
			if n == nil {
				continue
			}
			if byDefault && n.Kind() == "function_declaration" {
				m.exports["default"] = n // export default function merge() {}
			}
		}
		if n.Kind() == "function_declaration" {
			if name := n.ChildByFieldName("name"); name != nil {
				m.funcs[name.Utf8Text(src)] = n
				if exported {
					m.exports[name.Utf8Text(src)] = n
				}
			}
		}
		if n.Kind() == "lexical_declaration" || n.Kind() == "variable_declaration" {
			for j := uint(0); j < n.NamedChildCount(); j++ {
				d := n.NamedChild(j)
				name := d.ChildByFieldName("name")
				v := d.ChildByFieldName("value")
				if name != nil && v != nil && name.Kind() == "object_pattern" {
					m.readRequireDestructuring(name, v, d)
					m.readDefaultDestructuring(name, v, d)
					m.readCommandDestructuring(name, v, d)
					m.readFSDestructuring(name, v, d)
				}
				if name == nil || v == nil || name.Kind() != "identifier" {
					continue
				}
				key := name.Utf8Text(src)
				m.readRequire(key, v, d)
				if isFunction(v) {
					m.funcs[key] = v
					if exported {
						m.exports[key] = v
					}
				}
				if v.Kind() == "call_expression" {
					// const r = express.Router().use(mark) is the router too.
					fn := registrationReceiver(src, v).ChildByFieldName("function")
					if fn != nil && expressConstructor(m, fn) && !bindingReassigned(m, key) {
						m.receivers[key] = true
					}
				}
			}
		}
	}
	if s.lookupOff {
		m.requireExport, m.exportHolder = "", nil
	}
	// `export default name` refers to a function declared in this module.
	if fn := m.funcs[defaultName]; fn != nil && m.exports["default"] == nil {
		m.exports["default"] = fn
	}
	return m, nil
}

func (m *sourceModule) readImport(n *sitter.Node) {
	path := n.ChildByFieldName("source")
	module, ok := stringLiteral(path, m.src)
	if !ok {
		return
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		clause := n.NamedChild(i)
		if clause.Kind() != "import_clause" {
			continue
		}
		for j := uint(0); j < clause.NamedChildCount(); j++ {
			c := clause.NamedChild(j)
			switch c.Kind() {
			case "identifier":
				m.imports[c.Utf8Text(m.src)] = importBinding{module, "default", n}
				if module == "express" {
					m.express[c.Utf8Text(m.src)] = true
				}
			case "namespace_import":
				if c.NamedChildCount() > 0 {
					m.imports[c.NamedChild(0).Utf8Text(m.src)] = importBinding{module, "*", n}
					if module == "express" {
						m.express[c.NamedChild(0).Utf8Text(m.src)] = true
					}
				}
			case "named_imports":
				for k := uint(0); k < c.NamedChildCount(); k++ {
					spec := c.NamedChild(k)
					name := spec.ChildByFieldName("name")
					alias := spec.ChildByFieldName("alias")
					if name == nil {
						continue
					}
					if alias == nil {
						alias = name
					}
					m.imports[alias.Utf8Text(m.src)] = importBinding{module, name.Utf8Text(m.src), n}
				}
			}
		}
	}
}

func (s *moduleSet) resolve(m *sourceModule, name string) (*sourceModule, *sitter.Node) {
	if s.lookupOff {
		return s.resolveBase(m, name)
	}
	parts := strings.Split(name, ".")
	if len(parts) == 3 {
		if imp, ok := m.imports[parts[0]]; ok && imp.name == "*" {
			if target := s.importModule(m, imp.module); target != nil && exportedName(target, parts[1]) {
				obj := topVariable(target, parts[1])
				if obj != nil && obj.Kind() == "object" && !exportMemberAssigned(target, parts[1], parts[2]) {
					if method := objectMethod(obj, parts[2], target.src); method != nil {
						return target, method
					}
				}
			}
			if target := s.importModule(m, imp.module); target != nil {
				if obj := target.exports[parts[1]]; obj != nil && obj.Kind() == "object" && !exportMemberAssigned(target, parts[1], parts[2]) {
					if method := objectMethod(obj, parts[2], target.src); method != nil {
						return target, method
					}
				}
			}
		}
		// db.users.find, where db exports { users: require('./users') }.
		if imp, ok := m.imports[parts[0]]; ok && (imp.name == "default" || imp.name == "*") && !memberWritten(m, parts[0], parts[1]) {
			access := accessDefault
			if imp.name == "*" {
				access = importAccess(imp)
			}
			if sub := s.memberModule(s.importModule(m, imp.module), parts[1], access); sub != nil {
				if hm, fn := s.moduleMember(sub, parts[2], accessRequire, 1); fn != nil {
					return hm, fn
				}
			}
		}
	}
	if len(parts) == 2 {
		if imp, ok := m.imports[parts[0]]; ok && (imp.name == "default" || imp.name == "*") {
			if target := s.importModule(m, imp.module); target != nil {
				access := accessDefault
				if imp.name == "*" {
					access = importAccess(imp)
				}
				if !memberWritten(m, parts[0], parts[1]) {
					if hm, fn := s.moduleMember(target, parts[1], access, 0); fn != nil {
						return hm, fn
					}
				}
				if imp.name == "default" {
					if fn := exportedMember(target, parts[1]); fn != nil {
						return target, fn
					}
				}
				if imp.name == "*" {
					if exported := target.exports[parts[1]]; exported != nil {
						return target, exported
					}
					if obj := target.exports["default"]; obj != nil && obj.Kind() == "object" {
						return target, property(obj, parts[1], target.src)
					}
				}
			}
		}
	}

	if n := m.funcs[name]; n != nil {
		return m, n
	}
	imp, ok := m.imports[name]
	if !ok {
		return nil, nil
	}
	for _, p := range s.moduleCandidates(m, imp.module) {
		if !s.allowed[p] {
			continue
		}
		target, err := s.load(p)
		if err != nil {
			return nil, nil
		}
		key := imp.name
		if key == "*" {
			key = "default"
		}
		if member, ok := strings.CutPrefix(key, "default."); ok {
			if hm, fn := s.moduleMember(target, member, accessDefault, 0); fn != nil {
				return hm, fn
			}
			return target, exportedMember(target, member)
		}
		if target.exports[key] == nil && key != "default" {
			// A named import or require destructuring of an export clause, a
			// re-export or a member of module.exports.
			if hm, fn := s.moduleMember(target, key, importAccess(imp), 0); fn != nil {
				return hm, fn
			}
			// A named import has always reached a member of an exported object.
			if hm, fn := s.moduleMember(target, key, accessDefault, 0); fn != nil {
				return hm, fn
			}
			if fn := exportedMember(target, key); fn != nil {
				return target, fn
			}
		}
		return target, target.exports[key]
	}
	return nil, nil
}

// newModuleSetHook, set only by tests, adjusts each module set when it is made
// (for example to switch the shared module lookup off).
var newModuleSetHook func(*moduleSet)

// resolveBase is the resolution that held before the shared module lookup
// (moduleMember). A call that resolves only through the lookup is entered so
// that its operations are recorded, but its value is the one a call that is not
// followed gets (lookupOnlyCall); summaries, the call index and namespace
// callees keep this resolution, so every call it followed behaves as before.
func (s *moduleSet) resolveBase(m *sourceModule, name string) (*sourceModule, *sitter.Node) {
	parts := strings.Split(name, ".")
	if len(parts) == 3 {
		if imp, ok := m.imports[parts[0]]; ok && imp.name == "*" {
			if target := s.importModule(m, imp.module); target != nil && exportedName(target, parts[1]) {
				obj := topVariable(target, parts[1])
				if obj != nil && obj.Kind() == "object" && !exportMemberAssigned(target, parts[1], parts[2]) {
					if method := objectMethod(obj, parts[2], target.src); method != nil {
						return target, method
					}
				}
			}
			if target := s.importModule(m, imp.module); target != nil {
				if obj := target.exports[parts[1]]; obj != nil && obj.Kind() == "object" && !exportMemberAssigned(target, parts[1], parts[2]) {
					if method := objectMethod(obj, parts[2], target.src); method != nil {
						return target, method
					}
				}
			}
		}
	}
	if parts := strings.Split(name, "."); len(parts) == 2 {
		if imp, ok := m.imports[parts[0]]; ok && imp.name == "default" {
			if target := s.importModule(m, imp.module); target != nil {
				if fn := exportedMember(target, parts[1]); fn != nil {
					return target, fn
				}
			}
		}
		if imp, ok := m.imports[parts[0]]; ok && imp.name == "*" {
			if target := s.importModule(m, imp.module); target != nil {
				if exported := target.exports[parts[1]]; exported != nil {
					return target, exported
				}
				if obj := target.exports["default"]; obj != nil && obj.Kind() == "object" {
					return target, property(obj, parts[1], target.src)
				}
			}
		}
	}

	if n := m.funcs[name]; n != nil {
		return m, n
	}
	imp, ok := m.imports[name]
	if !ok {
		return nil, nil
	}
	for _, p := range s.moduleCandidates(m, imp.module) {
		if !s.allowed[p] {
			continue
		}
		target, err := s.load(p)
		if err != nil {
			return nil, nil
		}
		key := imp.name
		if key == "*" {
			key = "default"
		}
		if member, ok := strings.CutPrefix(key, "default."); ok {
			return target, exportedMember(target, member)
		}
		if target.exports[key] == nil && key != "default" {
			// require destructuring of a CommonJS module.exports object.
			if fn := exportedMember(target, key); fn != nil {
				return target, fn
			}
		}
		return target, target.exports[key]
	}
	return nil, nil
}

func (s *moduleSet) importModule(m *sourceModule, path string) *sourceModule {
	for _, p := range s.moduleCandidates(m, path) {
		if s.allowed[p] {
			target, err := s.load(p)
			if err == nil {
				return target
			}
			return nil
		}
	}
	return nil
}

// objectMethod returns the callable an object literal holds under key
// (close-findings-gaps D-29): a shorthand method, or a function or arrow
// function value. A spread (which may replace any property), a duplicate
// key, a computed key or an accessor never names a handler statically.
func objectMethod(obj *sitter.Node, key string, src []byte) *sitter.Node {
	var found *sitter.Node
	for i := uint(0); i < obj.NamedChildCount(); i++ {
		p := obj.NamedChild(i)
		var name, value *sitter.Node
		switch p.Kind() {
		case "spread_element":
			return nil
		case "pair":
			name, value = p.ChildByFieldName("key"), p.ChildByFieldName("value")
			if value != nil && !isFunction(value) {
				value = nil
			}
		case "method_definition":
			name, value = p.ChildByFieldName("name"), p
			for j := uint(0); j < p.ChildCount(); j++ {
				if c := p.Child(j); c != nil && !c.IsNamed() && (c.Kind() == "get" || c.Kind() == "set" || c.Kind() == "*") {
					value = nil // accessors and generators are not request handlers
				}
			}
		case "shorthand_property_identifier":
			if p.Utf8Text(src) == key {
				return nil // a reference to another binding, not resolved here
			}
			continue
		default:
			continue
		}
		if name == nil || name.Kind() == "computed_property_name" || strings.Trim(name.Utf8Text(src), `"'`) != key {
			continue
		}
		if found != nil {
			return nil
		}
		found = value
		if found == nil {
			return nil
		}
	}
	return found
}

// exportMemberAssigned reports an assignment anywhere in the module to the
// exported object's member (exports.obj.key = ...) or a second assignment of
// the export itself: the literal no longer names the handler.
func exportMemberAssigned(m *sourceModule, obj, key string) bool {
	member := map[string]bool{"exports." + obj + "." + key: true, "module.exports." + obj + "." + key: true}
	whole := map[string]bool{"exports." + obj: true, "module.exports." + obj: true}
	wholeWrites := 0
	assigned := false
	var visit func(*sitter.Node)
	visit = func(n *sitter.Node) {
		if assigned {
			return
		}
		if n.Kind() == "assignment_expression" || n.Kind() == "augmented_assignment_expression" {
			if left := n.ChildByFieldName("left"); left != nil {
				text := strings.Join(strings.Fields(left.Utf8Text(m.src)), "")
				if member[text] {
					assigned = true
					return
				}
				if whole[text] {
					wholeWrites++
				}
			}
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			visit(n.NamedChild(i))
		}
	}
	visit(m.tree.RootNode())
	return assigned || wholeWrites > 1
}

// sourceFile gives parse.AttachSQLTextSource the JavaScript and TypeScript answers:
// which node is the name of a value, which places only read a name, and which
// binding in a function writes a name that the function does not declare.
func (m *sourceModule) sourceFile() parse.SourceFile {
	cache := m.source
	if cache == nil {
		cache = &sourceCache{} // a module made without one, as in a test
	}
	cache.once.Do(func() {
		var mu sync.Mutex
		outer := map[uint]bool{} // by the place of a binding
		cache.file = parse.SourceFile{Root: m.tree.RootNode(), Src: m.src, Hash: m.hash, Bindings: m.nameBindings(),
			Comments: parse.SourceComments(m.tree.RootNode(), m.src, false),
			// { db } reads db, and the type in db: Pool names an imported class.
			Name: func(n *sitter.Node, _, _ string) bool {
				kind := n.Kind()
				return kind == "identifier" || kind == "shorthand_property_identifier" || kind == "shorthand_property_identifier_pattern" || kind == "type_identifier"
			},
			Reads: func(x parse.Binding) bool {
				parent := x.Parent.Kind()
				return parent == "class_heritage" || parent == "extends_clause" || parent == "decorator"
			},
			// db = connect(), or ({ db } = await connect()), in a function that does
			// not declare db writes the db of the file.
			WritesOuter: func(name string, x parse.Binding) bool {
				mu.Lock()
				defer mu.Unlock()
				if known, ok := outer[x.At]; ok {
					return known
				}
				outer[x.At] = m.writesOuter(name, x)
				return outer[x.At]
			},
			Defines:   m.onlyDefines,
			Functions: jsBindingForms.Functions,
			Block:     "statement_block",
		}.Indexed()
	})
	return cache.file
}

// sourceCache holds the parse.SourceFile of a module. The module points to it,
// so a copy of the module shares it.
type sourceCache struct {
	once sync.Once
	file parse.SourceFile
}

func (m *sourceModule) writesOuter(name string, x parse.Binding) bool {
	at := x.Parent
	for at != nil && jsPatterns[at.Kind()] {
		at = at.Parent()
	}
	if at == nil || !jsAssigns[at.Kind()] {
		return false
	}
	fn := at
	for fn != nil && !jsBindingForms.Functions[fn.Kind()] {
		fn = fn.Parent()
	}
	if fn == nil {
		return false
	}
	return !slices.ContainsFunc(m.nameBindings().All(name), func(o parse.Binding) bool {
		decl := o.Parent
		for decl != nil && jsPatterns[decl.Kind()] {
			decl = decl.Parent()
		}
		return uint(fn.StartByte()) <= o.At && o.At < uint(fn.EndByte()) && decl != nil && !jsAssigns[decl.Kind()]
	})
}

// onlyDefines reports a top-level statement that only gives something a name, in
// the file or, with an export, for other files.
func (m *sourceModule) onlyDefines(n *sitter.Node) bool {
	switch n.Kind() {
	case "import_statement", "function_declaration", "generator_function_declaration", "class_declaration", "abstract_class_declaration", "lexical_declaration",
		"variable_declaration", "interface_declaration", "type_alias_declaration", "enum_declaration", "export_statement":
		return !m.runs(n)
	case "expression_statement":
		// Without a semicolon a comment behind the expression is a child too.
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if kind := n.NamedChild(i).Kind(); kind != "comment" && kind != "assignment_expression" {
				return false
			}
		}
		return !m.runs(n)
	}
	return false
}

// runs reports code that does more than make a value when the file is loaded: a call
// other than require('x'), a decorator of a class, a static block, a write to a member
// that is no export. The body of a function does not run, and a member of a class is
// taken for a definition.
func (m *sourceModule) runs(n *sitter.Node) bool {
	kind := n.Kind()
	switch {
	case jsBindingForms.Functions[kind]:
		return false
	case kind == "decorator" || kind == "class_static_block" || kind == "new_expression":
		return true
	case kind == "call_expression":
		return n.ChildByFieldName("function").Utf8Text(m.src) != "require"
	case kind == "assignment_expression":
		left := n.ChildByFieldName("left")
		if left.Kind() != "identifier" && !strings.HasPrefix(strings.TrimPrefix(left.Utf8Text(m.src), "module.")+".", "exports.") {
			return true
		}
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if c := n.NamedChild(i); (kind != "class_body" || c.Kind() == "class_static_block") && m.runs(c) {
			return true
		}
	}
	return false
}

// entryCall returns the call that registers an entry whose place is at [from, to):
// the function of the handler, the body of it, or the call itself. nil: none.
func (m *sourceModule) entryCall(from, to int) *sitter.Node {
	n := m.tree.RootNode().NamedDescendantForByteRange(uint(from), uint(to))
	if n == nil {
		return nil
	}
	call := n
	if call.Kind() == "expression_statement" && call.NamedChildCount() == 1 {
		call = call.NamedChild(0)
	}
	if call.Kind() == "call_expression" {
		return call
	}
	fn := n
	for fn != nil && !jsBindingForms.Functions[fn.Kind()] {
		fn = fn.Parent()
	}
	if fn == nil || fn.Parent() == nil || fn.Parent().Kind() != "arguments" {
		return nil
	}
	if call = fn.Parent().Parent(); call == nil || call.Kind() != "call_expression" {
		return nil
	}
	return call
}

// onlyCallOf returns the statement that is one call and nothing more:
// app.get('/x', (req, res) => { … }). A chain of calls holds more than the entry. A
// statement in a function counts only when the function is opened (parse.SourceFile.slice).
func onlyCallOf(call *sitter.Node) *sitter.Node {
	if call == nil {
		return nil
	}
	statement := call.Parent()
	if statement == nil || statement.Kind() != "expression_statement" {
		return nil
	}
	return statement
}

// literalRoute returns the route of an entry. Its path is stated only when the call
// names it as literal text, alone and not as the prefix of use().
func (m *sourceModule) literalRoute(e analysis.EntryPoint, call *sitter.Node) parse.EntryRoute {
	if e.HTTP == nil || call == nil {
		return parse.EntryRoute{}
	}
	reg, ok := readRegistration(m.src, call)
	if !ok || reg.chained || e.HTTP.Method == "USE" {
		return parse.EntryRoute{} // the statement can hold more than this route
	}
	route := parse.EntryRoute{Method: e.HTTP.Method}
	paths, dynamic, _ := pathArgs(reg.path, m.src)
	if len(paths) > 0 && !dynamic {
		route.Path = e.HTTP.Path
	}
	if e.HTTP.PrefixUnread != nil || slices.ContainsFunc(e.Gaps, func(g analysis.Gap) bool { return g.Kind == "dynamic_path" }) {
		route.Router = m.file + ":" + reg.receiver.Utf8Text(m.src)
	}
	return route
}

var jsAssigns = map[string]bool{"assignment_expression": true, "augmented_assignment_expression": true, "update_expression": true}

// jsPatterns are the nodes between a name and the assignment or declaration
// that binds it through a pattern.
var jsPatterns = map[string]bool{"object_pattern": true, "array_pattern": true, "pair_pattern": true, "object_assignment_pattern": true,
	"assignment_pattern": true, "rest_pattern": true, "parenthesized_expression": true, "shorthand_property_identifier_pattern": true}
