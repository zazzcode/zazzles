package langpy

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

type pythonReceiver struct {
	kind, prefix, templates string
	evidence                []analysis.Evidence
	uncertain               bool
	// prefixOpen: the receiver is made with a prefix that is not literal text, or with
	// options (**kw) that can hold one.
	prefixOpen bool
	// application: the receiver is made as an application, the object that routers are
	// mounted on. Another object can still mount it (handedOver).
	application bool
	// made is the place of the call that makes it, as an identity.
	made string
}
type pythonRoute struct {
	selector      *pythonSelectorBinding
	generated     bool
	instance      string
	closures      map[string]*pythonStaticValue
	provenance    []analysis.Evidence
	route         analysis.Route
	module        *pythonModule
	fn, decorator *sitter.Node
	receiver      pythonReceiver
	html          bool
	// methods resolves self.<name> calls inside a class-based handler.
	methods map[string]*pythonBoundCallable
	// dispatch is the registry callable a request-path-selected call resolves to
	// in this finite-registry context (WSGI path routing).
	dispatch *pythonBoundCallable
	// table is the path table that holds dispatch itself, selecting the function that
	// returns dispatch. One of them is nil.
	table     *wsgiTable
	selecting *pythonBoundCallable
	// site is the module of the registration when the handler stands in another one.
	site *pythonModule
	// function is the entry of a function that the project does not call. It is no route.
	function *analysis.EntryPoint
	// owner is the class of a method that is read without its framework.
	owner *pythonOwner
	// fields are the fields that the constructor takes from outside, with the lines that say so.
	fields map[string][]analysis.Evidence
	gaps   []analysis.Gap
}

// registeredIn returns the module in which the registration of the route stands.
func (r pythonRoute) registeredIn() *pythonModule {
	if r.site != nil {
		return r.site
	}
	return r.module
}

func (s *pythonSet) receiver(m *pythonModule, name string, depth int) pythonReceiver {
	if depth > 8 {
		return pythonReceiver{}
	}
	m, key := s.resolve(m, name, 0)
	if m == nil {
		return pythonReceiver{}
	}
	return s.receiverOf(m, m.vars[key], nil, depth)
}

// receiverOf reads the expression that makes a receiver. scopes are the functions that
// the expression stands in, none for a name of a file (mount_owner.go).
func (s *pythonSet) receiverOf(m *pythonModule, n *sitter.Node, scopes []*sitter.Node, depth int) pythonReceiver {
	if n == nil || depth > 8 {
		return pythonReceiver{}
	}
	if n.Kind() == "identifier" {
		return s.receiverIn(m, scopes, pyText(m, n), depth+1)
	}
	if n.Kind() != "call" {
		return pythonReceiver{}
	}
	fn := pyText(m, n.ChildByFieldName("function"))
	q := s.qualified(m, fn)
	args := pyArgs(n)
	r := pythonReceiver{evidence: []analysis.Evidence{m.evidence("receiver_binding", n)}, made: m.file + ":" + parse.Itoa(int(n.StartByte()))}
	switch q {
	case "flask.Flask":
		r.kind, r.application = "flask", true
		r.templates = filepath.ToSlash(filepath.Join(filepath.Dir(m.file), "templates"))
		if v := pyKeywordIn(m, n, "template_folder"); v != nil {
			if text, ok := pyLiteral(m, v); ok {
				r.templates = filepath.ToSlash(filepath.Join(filepath.Dir(m.file), text))
			} else {
				r.templates = ""
				r.uncertain = true
			}
		}
	case "quart.Quart":
		r.kind, r.application = "quart", true
	case "quart.Blueprint":
		r.kind = "quart"
		r.prefix, r.prefixOpen = pyPrefixArg(m, n, "url_prefix")
	case "flask.Blueprint":
		r.kind = "flask"
		r.prefix, r.prefixOpen = pyPrefixArg(m, n, "url_prefix")
		if v := pyKeywordIn(m, n, "template_folder"); v != nil {
			r.templates, _ = pyLiteral(m, v)
			r.templates = filepath.ToSlash(filepath.Join(filepath.Dir(m.file), r.templates))
		}
	case "fastapi.FastAPI", "fastapi.APIRouter":
		r.kind, r.application = "fastapi", q == "fastapi.FastAPI"
		r.prefix, r.prefixOpen = pyPrefixArg(m, n, "prefix")
	case "flask_restx.Api":
		r.kind = "flask_restx"
		if len(args) > 0 {
			base := s.receiverIn(m, scopes, pyText(m, args[0]), depth+1)
			r.templates = base.templates
			r.evidence = append(r.evidence, base.evidence...)
		}
	default:
		if strings.HasSuffix(fn, ".namespace") {
			base := s.receiverIn(m, scopes, strings.TrimSuffix(fn, ".namespace"), depth+1)
			if base.kind == "flask_restx" && len(args) > 0 {
				made := r.made
				r = base
				r.made = made
				text, ok := pyLiteral(m, args[0])
				if !ok {
					return pythonReceiver{}
				}
				r.prefix = "/" + strings.Trim(text, "/")
				if p := pyKeywordIn(m, n, "path"); p != nil {
					r.prefix, r.prefixOpen = pyPrefixPart(m, p)
				}
				r.evidence = append(r.evidence, m.evidence("receiver_binding", n))
			}
		}
	}
	return r
}
func (s *pythonSet) routeEntries() []pythonRoute {
	var out []pythonRoute
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || m.tree.RootNode().HasError() {
			continue
		}
		s.walkModule("route discovery", m, func(n *sitter.Node) {
			if n.Kind() == "call" {
				fn := n.ChildByFieldName("function")
				if fn != nil && fn.Kind() == "attribute" && pyText(m, fn.ChildByFieldName("attribute")) == "add_url_rule" {
					recv := s.receiver(m, pyText(m, fn.ChildByFieldName("object")), 0)
					if recv.kind == "flask" {
						s.gaps = append(s.gaps, analysis.Gap{Kind: "python_registration_unresolved", Detail: "Verified Flask add_url_rule registration is outside the supported decorator registration subset; its generated handler/path is not analyzed.", At: parse.Span(m.file, n)})
					}
				}
			}
			if n.Kind() != "decorated_definition" {
				return
			}
			decl := n.ChildByFieldName("definition")
			if decl == nil {
				return
			}
			for i := uint(0); i < n.NamedChildCount(); i++ {
				d := n.NamedChild(i)
				if d.Kind() != "decorator" || d.NamedChildCount() == 0 {
					continue
				}
				call := d.NamedChild(0)
				if call.Kind() != "call" {
					continue
				}
				fn := call.ChildByFieldName("function")
				if fn == nil || fn.Kind() != "attribute" {
					continue
				}
				method := pyText(m, fn.ChildByFieldName("attribute"))
				recvName := pyText(m, fn.ChildByFieldName("object"))
				recv := s.receiver(m, recvName, 0)
				if recv.kind == "" {
					continue
				}
				if method != "route" && method != "get" && method != "post" && method != "put" && method != "patch" && method != "delete" && method != "options" && method != "head" {
					continue
				}
				args := pyArgs(call)
				var pathNode *sitter.Node
				if len(args) > 0 {
					pathNode = args[0]
				} else if recv.kind == "fastapi" {
					pathNode = pyKeywordIn(m, call, "path")
				} else {
					pathNode = pyKeywordIn(m, call, "rule")
				}
				if pathNode == nil {
					s.gaps = append(s.gaps, analysis.Gap{Kind: "dynamic_path", Detail: "Python route path operand is missing or unsupported", At: parse.Span(m.file, d)})
					continue
				}
				path, ok := pyLiteral(m, pathNode)
				if !ok {
					s.gaps = append(s.gaps, analysis.Gap{Kind: "dynamic_path", Detail: "Python route path is not literal", At: parse.Span(m.file, d)})
					continue
				}
				own := path
				prefix, mountGap := s.mountPrefix(m, recvName, recv)
				path = joinRoutePath(prefix, own)
				reg := pythonRegistration{m, n, d, call, fn, recv, recvName, path, mountGap}
				copies, rest, mounted := s.mountCopies(m, recvName, recv)
				if mounted {
					reg.path, reg.mountGap = joinRoutePath(lastPrefix(recv, rest), own), mountOpenGap
				}
				add := func(handler *sitter.Node, verb string) {
					if !mounted || len(rest) > 0 {
						out = append(out, s.routeFromRegistration(reg, handler, verb))
					}
					for _, mount := range copies {
						copyReg := reg
						copyReg.path, copyReg.mountGap = joinRoutePath(mount.prefix, own), ""
						if !mount.read {
							copyReg.mountGap = mountOpenGap
						}
						route := s.routeFromRegistration(copyReg, handler, verb)
						route.route.ID += ":" + mount.owner
						route.instance = mount.owner
						route.provenance = append(route.provenance, mount.evidence)
						out = append(out, route)
					}
				}
				if decl.Kind() == "class_definition" && recv.kind == "flask_restx" {
					bases := decl.ChildByFieldName("superclasses")
					valid := false
					pyWalk(bases, func(c *sitter.Node) {
						if s.qualified(m, pyText(m, c)) == "flask_restx.Resource" {
							valid = true
						}
					})
					if !valid {
						continue
					}
					body := decl.ChildByFieldName("body")
					for j := uint(0); body != nil && j < body.NamedChildCount(); j++ {
						h := body.NamedChild(j)
						if h.Kind() == "decorated_definition" {
							h = h.ChildByFieldName("definition")
						}
						if h != nil && h.Kind() == "function_definition" {
							verb := strings.ToUpper(pyText(m, h.ChildByFieldName("name")))
							switch verb {
							case "GET", "POST", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS":
								add(h, verb)
							}
						}
					}
				} else if decl.Kind() == "function_definition" {
					verbs := []string{strings.ToUpper(method)}
					if method == "route" {
						verbs = []string{"GET"}
						if v := pyKeywordIn(m, call, "methods"); v != nil {
							verbs = nil
							for j := uint(0); j < v.NamedChildCount(); j++ {
								if verb, ok := pyLiteral(m, v.NamedChild(j)); ok {
									verbs = append(verbs, strings.ToUpper(verb))
								}
							}
						}
					}
					for _, verb := range verbs {
						add(decl, verb)
					}
				}
			}
		})
	}
	return out
}

// Gap details of a path whose prefix is not known.
const (
	mountCountGap = "Blueprint/APIRouter requires exactly one resolved static mount"
	mountOpenGap  = "A part of the prefix of the router or of its mount is not read; the path is shown without it"
)

// pyPrefixPart reads a prefix argument: its literal text, or "" and open when the
// argument is there and is not literal text.
func pyPrefixPart(m *pythonModule, v *sitter.Node) (string, bool) {
	if v == nil {
		return "", false
	}
	text, ok := pyLiteral(m, v)
	return text, !ok
}

// pyPrefixArg reads the prefix that a call names with a keyword. A dictionary splat
// (**options) can hold the keyword: without the keyword itself the prefix is then open.
func pyPrefixArg(m *pythonModule, call *sitter.Node, key string) (string, bool) {
	if v := pyKeywordIn(m, call, key); v != nil {
		return pyPrefixPart(m, v)
	}
	return "", pySplat(call)
}

// pySplat reports a call with a dictionary splat among its arguments.
func pySplat(call *sitter.Node) bool {
	return slices.ContainsFunc(pyArgs(call), func(a *sitter.Node) bool { return a.Kind() == "dictionary_splat" })
}

// pythonMount is one call that mounts a router on another object.
type pythonMount struct {
	owner, kind, prefix string
	// literal: the prefix arguments of the call are literal text. read: so is every
	// part of the prefix, the receiver's own included. keyword: the call names a prefix,
	// so the prefix replaces the one before it (last wins).
	literal, read, keyword bool
	// scoped is the owner of a copy of M.8 (instance).
	scoped string
	// on is the object that it mounts on, read in the scope of the mount (mount_owner.go).
	// Only an application can be the outermost object of a way. Any other object can be a
	// router with a prefix and mounts of its own, which are not joined: the way is then
	// not wholly read.
	on       pythonReceiver
	evidence analysis.Evidence
}

// instance is the identity of the object of a copy: the name of the file, as for generated
// routes, and for a name of a function the place where the object is made besides, since
// two functions can use one name.
func (mount pythonMount) instance(file pythonReceiver) string {
	if mount.on.made == file.made || mount.on.made == "" {
		return mount.owner
	}
	return mount.owner + "@" + mount.on.made[strings.LastIndex(mount.on.made, ":")+1:]
}

// mountsOf is the one collector of the mounts of a receiver, for decorated and generated
// routes: every register_blueprint or include_router call whose first argument is the
// receiver, in file and source order. router is true when the receiver is made as a
// Blueprint or an APIRouter. A part of a prefix that is not literal text counts as "" and
// leaves the mount unread; so do the receiver's own prefix when the mount keeps it, and
// options (**kw) that can hold a prefix.
func (s *pythonSet) mountsOf(m *pythonModule, name string, r pythonReceiver) (mounts []pythonMount, router bool) {
	target, key := s.resolve(m, name, 0)
	if target == nil {
		return nil, false
	}
	router = s.madeRouter(target, key)
	for _, file := range s.files {
		mod := s.modules[file]
		if mod == nil {
			continue
		}
		eachNode(mod.mountCalls(), func(n *sitter.Node) {
			if n.Kind() != "call" {
				return
			}
			fn := n.ChildByFieldName("function")
			if fn == nil || fn.Kind() != "attribute" {
				return
			}
			if !readMount(mod, n) {
				return
			}
			if tm, tk := s.resolve(mod, pyText(mod, pyArgs(n)[0]), 0); tm != target || tk != key {
				return
			}
			receiverName := pyText(mod, fn.ChildByFieldName("object"))
			// kind stays the reading of the name of the file, which the copies of generated
			// routes are made by (their IDs do not move).
			file := s.receiver(mod, receiverName, 0)
			mount := pythonMount{owner: mod.file + ":" + mod.hash + ":" + receiverName, kind: file.kind, on: s.receiverIn(mod, pyScopes(n), receiverName, 0),
				prefix: r.prefix, literal: true, read: !r.prefixOpen, evidence: mod.evidence("mount_binding", n)}
			mount.scoped = mount.instance(file)
			if v := pyKeywordIn(mod, n, "url_prefix"); v != nil {
				text, open := pyPrefixPart(mod, v)
				mount.prefix, mount.literal, mount.read, mount.keyword = text, !open, !open, true
			}
			if v := pyKeywordIn(mod, n, "prefix"); v != nil {
				text, open := pyPrefixPart(mod, v)
				mount.prefix, mount.keyword = text+mount.prefix, true
				mount.literal, mount.read = mount.literal && !open, mount.read && !open
			}
			if pySplat(n) {
				mount.read = false // the options can hold a prefix
			}
			mounts = append(mounts, mount)
		})
	}
	return mounts, router
}

// madeRouter reports a name that is made as a Blueprint or an APIRouter.
func (s *pythonSet) madeRouter(m *pythonModule, key string) bool {
	ctor := m.vars[key]
	if ctor == nil {
		return false
	}
	q := s.qualified(m, pyText(m, pyField(ctor, "function")))
	return q == "flask.Blueprint" || q == "fastapi.APIRouter" || q == "quart.Blueprint"
}

// lastPrefix is the prefix of the last mount that names one, or the receiver's own.
func lastPrefix(r pythonReceiver, mounts []pythonMount) string {
	prefix := r.prefix
	for _, mount := range mounts {
		if mount.keyword {
			prefix = mount.prefix
		}
	}
	return prefix
}

// joinRoutePath joins a prefix and a route's own path.
func joinRoutePath(prefix, path string) string {
	return "/" + strings.TrimLeft(strings.TrimRight(prefix, "/")+"/"+strings.TrimLeft(path, "/"), "/")
}

// mountCopies gives a router with two or more mounts, one of whose prefix arguments are
// literal text, one entry per such mount on an application that nothing can hang below a
// path (M.8): copies, one per owner and prefix. rest are the other mounts, whose routes get
// one more entry with the gap: a prefix argument that is not text, a mount on any other
// object, which can be a router whose outer prefix is not joined, and a mount on an
// application that a call has together with a second object that holds routes
// (handedOver). mounted is false when the router keeps one entry, the case of mountPrefix.
func (s *pythonSet) mountCopies(m *pythonModule, name string, r pythonReceiver) (copies, rest []pythonMount, mounted bool) {
	mounts, router := s.mountsOf(m, name, r)
	if !router || len(mounts) < 2 {
		return nil, nil, false
	}
	seen := map[[2]string]int{}
	for _, mount := range mounts {
		mount.owner = mount.scoped
		key := [2]string{mount.owner, mount.prefix}
		at, twice := seen[key]
		switch {
		case !mount.literal || !mount.on.application || s.handedOver()[mount.on.made]:
			rest = append(rest, mount)
		case twice:
			// One object and one path give one entry; it says so when one of the mounts is not read.
			copies[at].read = copies[at].read && mount.read
		default:
			seen[key] = len(copies)
			copies = append(copies, mount)
		}
	}
	return copies, rest, len(copies) > 0
}

// mountPrefix is the prefix of a receiver's routes when they get one entry, and the gap
// detail when that prefix is not known: a router mounted not once, or a prefix that is
// not literal text.
func (s *pythonSet) mountPrefix(m *pythonModule, name string, r pythonReceiver) (string, string) {
	mounts, router := s.mountsOf(m, name, r)
	switch {
	case !router && r.prefixOpen:
		return r.prefix, mountOpenGap
	case !router:
		return r.prefix, ""
	case len(mounts) != 1:
		return lastPrefix(r, mounts), mountCountGap
	case !mounts[0].read:
		return lastPrefix(r, mounts), mountOpenGap
	}
	return lastPrefix(r, mounts), ""
}

type pythonRegistration struct {
	module                          *pythonModule
	definition, decorator, call, fn *sitter.Node
	receiver                        pythonReceiver
	receiverName, path, mountGap    string
}

func (s *pythonSet) routeFromRegistration(reg pythonRegistration, handler *sitter.Node, verb string) pythonRoute {
	m, n, d, call, fn := reg.module, reg.definition, reg.decorator, reg.call, reg.fn
	recvName, path, mountGap, recv := reg.receiverName, reg.path, reg.mountGap, reg.receiver

	name := pyText(m, handler.ChildByFieldName("name"))
	r := analysis.Route{ID: fmt.Sprintf("route:%s:%d:%s:%s", m.file, d.StartByte(), verb, path), Method: verb, PathPattern: path, Framework: recv.kind, Registration: parse.Span(m.file, d), Handler: analysis.Symbol{Name: name, Kind: "function", Span: parse.Span(m.file, handler)}}
	r.Steps = []analysis.Step{{Kind: "registration", Symbol: analysis.Symbol{Name: pyText(m, fn), Kind: "decorator", Span: parse.Span(m.file, d)}}, {Kind: "handler", Symbol: r.Handler}}
	pr := pythonRoute{route: r, module: m, fn: handler, decorator: call, receiver: recv, html: recv.kind == "flask"}
	if v := pyKeywordIn(m, call, "response_class"); v != nil {
		pr.html = s.qualified(m, pyText(m, v)) == "fastapi.responses.HTMLResponse"
	}
	if recv.uncertain {
		pr.gaps = append(pr.gaps, analysis.Gap{Kind: "render_configuration_unresolved", Detail: "dynamic receiver/template settings", At: r.Registration})
	}
	if mountGap != "" {
		pr.gaps = append(pr.gaps, analysis.Gap{Kind: "route_mount_unresolved", Detail: mountGap, At: r.Registration})
	}
	// Custom decorators can change arguments, enforce checks, or replace responses.
	pyWalk(n, func(other *sitter.Node) {
		if other.Kind() != "decorator" || other.Id() == d.Id() {
			return
		}
		if other.Parent().Id() != n.Id() {
			return
		}
		text := pyText(m, other)
		if strings.HasPrefix(text, "@"+recvName+".") {
			return
		}
		pr.gaps = append(pr.gaps, analysis.Gap{Kind: "python_decorator_unresolved", Detail: text, At: parse.Span(m.file, other)})
	})
	return pr

}

// Routes returns the Python part of the syntactic route inventory.
func Routes(inv parse.Inventory) ([]analysis.Route, []analysis.Gap, error) {
	py, err := openPythonSet(inv)
	if err != nil {
		return nil, nil, err
	}
	defer py.close()
	var routes []analysis.Route
	for _, r := range py.routeEntries() {
		routes = append(routes, r.route)
	}
	return routes, py.gaps, nil
}
