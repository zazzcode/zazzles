package langjs

import (
	"strings"
	"sync"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// nodeBuiltinsText are the modules of Node itself. The standard library is fixed, so the
// list is complete; a name that only exists with the node: prefix keeps it. The list is
// made by Node 24:
//
//	node -e "console.log(require('module').builtinModules.join(' '))"
const nodeBuiltinsText = `_http_agent _http_client _http_common _http_incoming _http_outgoing _http_server _stream_duplex
_stream_passthrough _stream_readable _stream_transform _stream_wrap _stream_writable _tls_common _tls_wrap
assert assert/strict async_hooks buffer child_process cluster console constants crypto dgram
diagnostics_channel dns dns/promises domain events fs fs/promises http http2 https inspector
inspector/promises module net os path path/posix path/win32 perf_hooks process punycode querystring readline
readline/promises repl stream stream/consumers stream/promises stream/web string_decoder sys timers
timers/promises tls trace_events tty url util util/types v8 vm wasi worker_threads zlib node:sea node:sqlite
node:test node:test/reporters`

var nodeBuiltins = sync.OnceValue(func() map[string]bool {
	out := map[string]bool{}
	for _, name := range strings.Fields(nodeBuiltinsText) {
		out[name] = true
	}
	return out
})

// nodeBuiltinModule reports a module path of Node itself: fs, node:fs, fs/promises.
func nodeBuiltinModule(path string) bool {
	return nodeBuiltins()[path] || strings.HasPrefix(path, "node:") && nodeBuiltins()[strings.TrimPrefix(path, "node:")]
}

// networkModules are the modules of Node whose callbacks get a message from elsewhere: what
// comes in over the network (a server's request, a connection, a response), what another
// part of the program emits (events), and what another thread or process sends
// (worker_threads, child_process, cluster). A function handed to one of them, or to a
// server, socket or emitter that one of them makes, stays a root: Node calls it with data
// that the reader does not follow to it, and nothing else may record it.
var networkModules = map[string]bool{"http": true, "https": true, "http2": true, "net": true, "tls": true, "dgram": true,
	"_http_server": true, "_http_client": true, "_http_incoming": true, "_tls_wrap": true,
	"events": true, "worker_threads": true, "child_process": true, "cluster": true}

// languageModuleValue reports a value of a module of Node itself that calls a function with
// data that the project gives it: fs, timers, zlib, crypto, but not a module that brings a
// message from elsewhere (networkModules).
func (s *moduleSet) languageModuleValue(m *sourceModule, n *sitter.Node) bool {
	path := s.builtinModuleOf(m, n)
	return path != "" && !networkModules[strings.TrimPrefix(path, "node:")]
}

// builtinModuleOf is the module of Node itself that a value is, is read from, is made with
// or is returned by a call on: fs in fs.writeFile, require('fs').readFile, writeFile of
// import { writeFile } from 'node:fs', bus after const bus = new EventEmitter() of events.
// It is "" for anything else: a class of the project that extends one is the project's, and
// so is a value that another file exports or that a parameter holds.
func (s *moduleSet) builtinModuleOf(m *sourceModule, n *sitter.Node) string {
	builtin := func(path string) string {
		if nodeBuiltinModule(path) {
			return path
		}
		return ""
	}
	for depth := 0; n != nil && depth < maxServerDepth; depth++ {
		switch n = unwrapTS(n); n.Kind() {
		case "await_expression":
			n = n.NamedChild(0)
		case "member_expression":
			n = n.ChildByFieldName("object")
		case "call_expression":
			if path, ok := moduleLoad(m, n); ok {
				return builtin(path)
			}
			n = n.ChildByFieldName("function")
		case "new_expression":
			n = n.ChildByFieldName("constructor")
		case "identifier":
			defs := s.nameDefs(m, n)
			if len(defs) != 1 || defs[0].param != nil {
				return ""
			}
			if defs[0].imp != nil {
				return builtin(defs[0].imp.module)
			}
			n = defs[0].ref.n
		default:
			return ""
		}
	}
	return ""
}
