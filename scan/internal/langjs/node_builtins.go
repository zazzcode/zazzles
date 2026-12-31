package langjs

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// nodeCompletion reports a callback that a module of Node itself calls once, with the result
// of the project's own call: fs.readFile(p, (err, data) => ...), zlib.gunzip(buf, done),
// crypto.pbkdf2(..., (err, key) => ...), timers.setTimeout(later, 10, file). Its parameters
// hold what the project gave the call, so it is read as a call of the function around it.
//
// Spec rule 2 lists what is known to be safe to leave out, so this is the whole list. Any
// other callback of Node stays a root, whatever its module: a server, a socket, an emitter,
// a stream, readline, process messages, fs.watch, util.deprecate(f), promisify(f), and
// whatever a call returns (fs.createReadStream(p).on('data', f)). The decision model then
// asks who sets its values.
//
// For fs, zlib and crypto the call must name the function of the module itself, stand alone
// (an expression statement, awaited or not, so that the project keeps nothing it returns),
// and get the callback as its last argument; fs.watch and fs.watchFile return a watcher and
// are not one-shot. For timers it is setTimeout, setInterval or setImmediate of the module,
// with the callback first.
func (s *moduleSet) nodeCompletion(m *sourceModule, call, arg *sitter.Node) bool {
	if call == nil || arg == nil || call.Kind() != "call_expression" {
		return false
	}
	module, name := s.nodeFunctionOf(m, calleeOf(call))
	args := call.ChildByFieldName("arguments")
	file, _ := fsCoreModule(module)
	switch plain := strings.TrimPrefix(module, "node:"); {
	case plain == "timers":
		return (name == analysispacks.JSSetTimeout || name == analysispacks.JSSetInterval || name == analysispacks.JSSetImmediate) && sameNode(argumentAt(args, 0), arg)
	case file:
		if name == "watch" || name == "watchFile" {
			return false
		}
	case plain == "zlib", plain == "crypto":
	default:
		return false
	}
	return name != "" && standsAlone(call) && sameNode(lastArgument(args), arg)
}

// nodeErrorFirst reports a call of fs, zlib or crypto: its completion callback gets the
// error first, (err, data) => ...
func (s *moduleSet) nodeErrorFirst(m *sourceModule, call *sitter.Node) bool {
	module, _ := s.nodeFunctionOf(m, calleeOf(call))
	if file, _ := fsCoreModule(module); file {
		return true
	}
	switch strings.TrimPrefix(module, "node:") {
	case "zlib", "crypto":
		return true
	}
	return false
}

// nodeFunctionOf is the module of Node and the name of the function that a callee names
// directly: fs and readFile in fs.readFile, require('node:fs').readFile, fs.promises.readFile,
// readFile of import { readFile } from 'fs' or of const { readFile } = require('fs'). A
// method of what a call or new returns is none: fs.createReadStream(p).on.
func (s *moduleSet) nodeFunctionOf(m *sourceModule, callee *sitter.Node) (module, name string) {
	switch callee.Kind() {
	case "member_expression":
		if module := s.nodeModuleOf(m, unwrapTS(callee.ChildByFieldName("object"))); module != "" {
			return module, textNode(callee.ChildByFieldName("property"), m.src)
		}
	case "identifier":
		defs := s.nameDefs(m, callee)
		if len(defs) != 1 || defs[0].param != nil {
			return "", ""
		}
		if imp := defs[0].imp; imp != nil {
			if imp.name != "default" && imp.name != "*" && nodeModule(imp.module) {
				return imp.module, imp.name
			}
			return "", ""
		}
		if ref := defs[0].ref; ref.n != nil && len(ref.fields) == 1 && ref.n.Kind() == "call_expression" {
			if path, ok := moduleLoad(m, ref.n); ok && nodeModule(path) {
				return path, ref.fields[0]
			}
		}
	}
	return "", ""
}

// nodeModuleOf is the module of Node that a value is: fs after const fs = require('fs') or
// import fs from 'node:fs', require('fs') itself, fs.promises of it.
func (s *moduleSet) nodeModuleOf(m *sourceModule, n *sitter.Node) string {
	switch n.Kind() {
	case "call_expression":
		if path, ok := moduleLoad(m, n); ok && nodeModule(path) {
			return path
		}
	case "member_expression":
		if fsModuleItself(s.nodeModuleOf(m, unwrapTS(n.ChildByFieldName("object")))) && textNode(n.ChildByFieldName("property"), m.src) == "promises" {
			return analysispacks.NodeFSPromises
		}
	case "identifier":
		defs := s.nameDefs(m, n)
		if len(defs) != 1 || defs[0].param != nil {
			return ""
		}
		if imp := defs[0].imp; imp != nil {
			if (imp.name == "default" || imp.name == "*") && nodeModule(imp.module) {
				return imp.module
			}
			if imp.name == "promises" && fsModuleItself(imp.module) {
				return analysispacks.NodeFSPromises
			}
			return ""
		}
		if ref := defs[0].ref; ref.n != nil && ref.n.Kind() == "call_expression" {
			if path, ok := moduleLoad(m, ref.n); ok && nodeModule(path) {
				switch {
				case len(ref.fields) == 0:
					return path
				case len(ref.fields) == 1 && ref.fields[0] == "promises" && fsModuleItself(path):
					return analysispacks.NodeFSPromises
				}
			}
		}
	}
	return ""
}

// nodeModule reports the modules of Node whose completion callbacks nodeCompletion knows.
func nodeModule(path string) bool {
	if file, _ := fsCoreModule(path); file {
		return true
	}
	switch strings.TrimPrefix(path, "node:") {
	case "zlib", "crypto", "timers":
		return true
	}
	return false
}

// fsModuleItself reports a spelling of the module fs that is not its promises object.
func fsModuleItself(module string) bool {
	core, promises := fsCoreModule(module)
	return core && !promises
}

// standsAlone reports a call whose result nothing keeps: a statement of its own, awaited
// or not.
func standsAlone(call *sitter.Node) bool {
	p := call.Parent()
	for p != nil && (p.Kind() == "parenthesized_expression" || p.Kind() == "await_expression") {
		p = p.Parent()
	}
	return p != nil && p.Kind() == "expression_statement"
}

// argumentAt is the i-th argument of a call, comments left out.
func argumentAt(args *sitter.Node, i int) *sitter.Node {
	if args == nil {
		return nil
	}
	for j := uint(0); j < args.NamedChildCount(); j++ {
		if c := args.NamedChild(j); c.Kind() != "comment" {
			if i == 0 {
				return c
			}
			i--
		}
	}
	return nil
}

// lastArgument is the last argument of a call, comments left out.
func lastArgument(args *sitter.Node) *sitter.Node {
	if args == nil {
		return nil
	}
	for j := int(args.NamedChildCount()) - 1; j >= 0; j-- {
		if c := args.NamedChild(uint(j)); c.Kind() != "comment" {
			return c
		}
	}
	return nil
}
