package langpy

import (
	"encoding/json"
	"fmt"
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"slices"
	"strconv"
	"strings"
)

// staticWorkLimit bounds one module's finite source interpretation.
const staticWorkLimit = 40000

// Static discovery interprets a finite syntax subset over selected source snapshots.
// It never loads Python modules or invokes target code in a Python runtime.
type pythonStaticValue struct {
	// A registration can still use the current value for its path, but the
	// handler reads the captured name later, after another possible write.
	rebound *captureWindow
	// A temporary read can carry different capture evidence. Mutating a
	// list must still change the collection held by the receiver.
	listOwner   *pythonStaticValue
	proofString bool
	keyStrings  map[string]bool
	text        string
	known       bool
	tainted     *bool
	items       []*pythonStaticValue
	keys        map[string][]analysis.Evidence
	fields      map[string]*pythonStaticValue
	module      *pythonModule
	fn          *sitter.Node
	receiver    bool
	// kind names a framework receiver created by a verified constructor.
	kind string
	// routes holds Pyramid route names bound to their patterns.
	routes map[string]string
	// route is a route definition awaiting registration by its consumer.
	route *staticRoute
	// class is a statically defined class; instance an instance of one.
	class, instance *staticClass
	// doubt is the name on the way to this value for which an import * can give another function
	// or class.
	doubt    string
	closure  map[string]*pythonStaticValue
	evidence []analysis.Evidence
}
type pythonStatic struct {
	conditional       bool // current branch depends on a name that can change
	alternativeReturn bool // another branch may return before this one
	proof             bool
	// noComments skips comments in a dictionary or a list. Without it a comment is
	// an unknown item.
	noComments bool
	// guessed gets the first name that was read although another import of it can apply.
	// nil: nobody asks.
	guessed    *string
	set        *pythonSet
	module     *pythonModule
	env        map[string]*pythonStaticValue
	stack      map[string]bool
	work       *int
	depth      int
	sites      map[string]int
	routes     *[]pythonRoute
	returned   *pythonStaticValue
	pos        uint // start of the statement being interpreted
	provenance []analysis.Evidence
}

// handedOver reports a value that a handler takes along from the call that registers it. Taken
// along is only what the scan reads as a text, a whole number, True, False or None, or as an
// object or class of the project. Any other value is not taken along, for example a function, a
// list, an object of a library or a setting from the environment. Its name is not the one of the
// file all the same (openEnclosingNames). A route definition of aiohttp or Django counts as an
// object. Evidence is needed, for an input cannot have an origin without it.
func (v *pythonStaticValue) handedOver() bool {
	return v.known && v.fn == nil && v.module == nil && v.fields == nil && v.items == nil && len(v.evidence) > 0
}

// isText reports a value that is no class, object or route definition. For one that is handed
// over, the handler takes the text as its value; for the others it takes only the name, and
// registerAdapter leaves them out.
func (v *pythonStaticValue) isText() bool {
	return v.class == nil && v.instance == nil && v.route == nil
}

func staticText(text string) *pythonStaticValue {
	return &pythonStaticValue{text: text, known: true, proofString: true}
}
func staticUnknown() *pythonStaticValue { return &pythonStaticValue{} }
func staticEnv(in map[string]*pythonStaticValue) map[string]*pythonStaticValue {
	out := map[string]*pythonStaticValue{}
	for k, v := range in {
		out[k] = v
	}
	return out
}
func (s *pythonSet) dynamicRouteEntries() []pythonRoute {
	var out []pythonRoute
	sites := map[string]int{}
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || m.tree.RootNode().HasError() {
			continue
		}
		s.contain("generated route discovery", m, func() {
			count := 0
			f := &pythonStatic{set: s, module: m, env: map[string]*pythonStaticValue{}, stack: map[string]bool{}, work: &count, routes: &out, sites: sites}
			f.block(m.tree.RootNode())
		})
	}
	s.adapterEntries(&out, sites)
	s.wsgiEntries(&out)
	return out
}
func (f *pythonStatic) evidence(kind string, n *sitter.Node) analysis.Evidence {
	return f.module.evidence(kind, n)
}
func (f *pythonStatic) gap(n *sitter.Node, detail string) { f.gapIn(f.module, n, detail) }

// gapIn is gap for a node of another module than the one being evaluated.
func (f *pythonStatic) gapIn(m *pythonModule, n *sitter.Node, detail string) {
	if f.proof {
		return
	}
	f.set.gaps = append(f.set.gaps, analysis.Gap{Kind: "python_dynamic_unresolved", Detail: detail, At: parse.Span(m.file, n)})
}
func (f *pythonStatic) tick(n *sitter.Node) bool {
	*f.work++
	if *f.work > staticWorkLimit {
		if *f.work == staticWorkLimit+1 {
			f.gap(n, "Finite source discovery work limit ("+strconv.Itoa(staticWorkLimit)+") reached; remainder unexpanded")
		}
		return false
	}
	return true
}

func (f *pythonStatic) registration(call, handler, location *sitter.Node) {
	if f.depth == 0 {
		return
	}
	fn := call.ChildByFieldName("function")
	if fn == nil || fn.Kind() != "attribute" {
		return
	}
	receiverName := pyText(f.module, fn.ChildByFieldName("object"))
	if !f.lookup(receiverName).receiver {
		f.gap(call, "Generated registration receiver is shadowed, mutable or unbound")
		return
	}
	recv := f.set.receiver(f.module, receiverName, 0)
	if recv.kind != "flask" && recv.kind != "fastapi" && recv.kind != "quart" {
		return
	}
	method := pyText(f.module, fn.ChildByFieldName("attribute"))
	switch method {
	case "get", "post", "put", "patch", "delete", "head", "options", "route", "add_url_rule":
	default:
		return
	}
	var pathNode *sitter.Node
	if nodes := registrationPaths(f.module, call); len(nodes) > 0 {
		pathNode = nodes[0]
	}
	path := f.eval(pathNode)
	if !path.known || !strings.HasPrefix(path.text, "/") {
		f.gap(call, "Generated registration path remains unresolved")
		return
	}
	verbs := []string{strings.ToUpper(method)}
	if method == "add_url_rule" || method == "route" {
		verbs = []string{"GET"}
		if methods := pyKeywordIn(f.module, call, "methods"); methods != nil {
			verbs = nil
			v := f.eval(methods)
			for _, verb := range v.items {
				if verb.known {
					verbs = append(verbs, verb.text)
				}
			}
		}
	}
	prefix, mountGap := f.set.mountPrefix(f.module, receiverName, recv)
	pathText := "/" + strings.TrimLeft(strings.TrimRight(prefix, "/")+"/"+strings.TrimLeft(path.text, "/"), "/")
	site := f.module.file + ":" + strconv.Itoa(int(call.StartByte()))
	if f.sites == nil {
		f.sites = map[string]int{}
	}
	for _, verb := range verbs {
		if f.sites[site] >= 128 {
			if f.sites[site] == 128 {
				f.gap(call, "Derived registration site limit (128) reached; remainder unexpanded")
			}
			f.sites[site]++
			return
		}
		f.sites[site]++
		if len(*f.routes) >= 3333 {
			f.gap(call, "Derived record scan limit (10000) reached")
			return
		}
		definition := handler
		if parent := handler.Parent(); parent != nil && parent.Kind() == "decorated_definition" {
			definition = parent
		}
		reg := pythonRegistration{f.module, definition, location, call, fn, recv, receiverName, pathText, mountGap}
		r := f.set.routeFromRegistration(reg, handler, verb)
		r.generated = true
		r.provenance = pythonMergeEvidence(nil, f.provenance)
		r.closures = map[string]*pythonStaticValue{}
		for k, v := range f.env {
			if v.handedOver() {
				r.closures[k] = v
			}
		}
		var mounts, rest []pythonMount
		all, _ := f.set.mountsOf(f.module, receiverName, recv)
		for _, mount := range all {
			switch {
			case mount.kind != recv.kind:
			case mount.literal:
				mounts = append(mounts, mount)
			default:
				rest = append(rest, mount)
			}
		}
		if len(mounts) == 0 {
			f.appendRoute(r)
		} else {
			if len(rest) > 0 {
				// A mount that is not read: one more entry with the path that is known.
				reg.path, reg.mountGap = joinRoutePath(lastPrefix(recv, rest), path.text), mountOpenGap
				gapRoute := f.set.routeFromRegistration(reg, handler, verb)
				gapRoute.generated, gapRoute.provenance, gapRoute.closures = true, r.provenance, r.closures
				f.appendRoute(gapRoute)
			}
			for _, mount := range mounts {
				copy := r
				copy.gaps = nil
				copy.provenance = append(append([]analysis.Evidence{}, r.provenance...), mount.evidence)
				copy.instance = mount.owner
				copy.route.ID += ":" + mount.owner
				copy.route.PathPattern = "/" + strings.TrimLeft(strings.TrimRight(mount.prefix, "/")+"/"+strings.TrimLeft(path.text, "/"), "/")
				if !mount.read {
					copy.gaps = []analysis.Gap{{Kind: "route_mount_unresolved", Detail: mountOpenGap, At: copy.route.Registration}}
				}
				f.appendRoute(copy)
			}
		}
	}
}

// Repeated factory invocations can expose one path with different captures.
// Preserve separate registration contexts instead of colliding or sharing controls.
func (f *pythonStatic) appendRoute(r pythonRoute) {
	if len(*f.routes) >= 3333 {
		f.gapIn(r.module, r.decorator, "Derived record scan limit (10000) reached; remainder unexpanded")
		return
	}
	occurrence := 0
	for _, existing := range *f.routes {
		if existing.route.ID == r.route.ID && existing.instance == r.instance && existing.route.Method == r.route.Method && existing.route.PathPattern == r.route.PathPattern {
			occurrence++
		}
	}
	if occurrence > 0 {
		constants := map[string]string{}
		for k, v := range r.closures {
			constants[k] = v.text
		}
		sites := []analysis.Span{}
		for _, e := range r.provenance {
			if e.Kind == "factory_call" {
				sites = append(sites, e.Span)
			}
		}
		key, _ := json.Marshal(struct {
			Constants  map[string]string
			Sites      []analysis.Span
			Occurrence int
		}{constants, sites, len(*f.routes)})
		r.route.ID += ":" + parse.SnapshotID("registration", r.module.evidence("entry_registration", r.decorator), r.route.ID, string(key))
	}
	*f.routes = append(*f.routes, r)
}

// joinReadings joins the two readings of the registrations. placed is read where a decorator
// stands, without a call of the function around it; called is read by following a call, with
// what that one call hands over. Neither replaces the other, so a placed route stays, and a
// called route is left out when it is a double: the same site, method and path, a handler that
// uses no name which the followed call hands over, and no mount that is read through the call
// only.
func joinReadings(placed, called []pythonRoute) []pythonRoute {
	key := func(r pythonRoute) string {
		at := r.route.Registration
		return fmt.Sprintf("%s:%d:%s:%s", at.File, at.StartByte, r.route.Method, r.route.PathPattern)
	}
	inPlace := map[string]pythonRoute{}
	for _, r := range placed {
		inPlace[key(r)] = r
	}
	out := slices.Clone(placed)
	for _, r := range called {
		if p, ok := inPlace[key(r)]; ok {
			if !usesHandedOver(r) && (r.mountOpen() || !p.mountOpen()) {
				continue
			}
			if r.instance == "" {
				// Without a mount of its own it would share the entry ID of the placed route.
				r.route.ID += ":called"
			}
		}
		out = append(out, r)
	}
	return out
}

// usesHandedOver reports a handler that uses a name which the followed call hands over, with a
// known text or taken by a value that is not known. Any identifier with that spelling counts,
// also a local of the handler: when in doubt both routes stay. A text of the file counts too,
// although the reading in place has it: only the followed call decides a condition with it
// (constantCondition), so its records can differ.
func usesHandedOver(r pythonRoute) bool {
	found := false
	pyWalk(r.fn, func(n *sitter.Node) {
		if !found && n.Kind() == "identifier" {
			v := r.closures[pyText(r.module, n)]
			found = v != nil && v.rebound == nil
		}
	})
	return found
}
