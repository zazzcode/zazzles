package langpy

import (
	"regexp"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// A request through a client object, such as requests.Session().get(url) or
// client.get(url), is known by two names: that of the method and that of what made the
// client. The record says that the operation is taken from its name
// (analysis.OperationFromNameGap), the model sees the line that makes the client, and a
// closed question asks whether the call sends a request (analysispacks.NamedOperation).
// What only looks like a client, such as a dictionary of a client package, is left to that
// question. Two rules of fixed meaning come first: a name of the standard library keeps its
// meaning (standardName), and the result of a request is a response, not a client
// (responseOfRequest).

// clientMethods send a request. The value is the position of the URL.
var clientMethods = map[string]int{"get": 0, "post": 0, "put": 0, "patch": 0, "delete": 0, "head": 0, "options": 0, "fetch": 0, "urlopen": 0, "open": 0, "urlretrieve": 0, "ws_connect": 0,
	"request": 1, "stream": 1}

var (
	// clientWord is the name rule: a client is named after HTTP, or after the two clients
	// whose names do not say it, requests and urllib. Without a word every get(value) would
	// be taken for a request.
	clientWord = regexp.MustCompile(`(?i)http|requests|urllib|fetch`)
	// connectionClass takes the host itself: http.client.HTTPConnection(host).
	connectionClass = regexp.MustCompile(`(?i)http\w*connection$`)
)

func clientName(q string) bool { return clientWord.MatchString(q) && !standardName(q) }

// standardModules are the top-level modules of Python's standard library
// (sys.stdlib_module_names of Python 3.14, without the private ones).
var standardModules = func() map[string]bool {
	out := map[string]bool{}
	for _, name := range strings.Fields(`abc annotationlib antigravity argparse array ast asyncio atexit base64 bdb binascii bisect builtins bz2
		cProfile calendar cmath cmd code codecs codeop collections colorsys compileall compression concurrent configparser contextlib
		contextvars copy copyreg csv ctypes curses dataclasses datetime dbm decimal difflib dis doctest email encodings ensurepip enum
		errno faulthandler fcntl filecmp fileinput fnmatch fractions ftplib functools gc genericpath getopt getpass gettext glob graphlib
		grp gzip hashlib heapq hmac html http idlelib imaplib importlib inspect io ipaddress itertools json keyword linecache locale
		logging lzma mailbox marshal math mimetypes mmap modulefinder msvcrt multiprocessing netrc nt ntpath nturl2path numbers opcode
		operator optparse os pathlib pdb pickle pickletools pkgutil platform plistlib poplib posix posixpath pprint profile pstats pty
		pwd py_compile pyclbr pydoc pydoc_data pyexpat queue quopri random re readline reprlib resource rlcompleter runpy sched secrets
		select selectors shelve shlex shutil signal site smtplib socket socketserver sqlite3 sre_compile sre_constants sre_parse ssl stat
		statistics string stringprep struct subprocess symtable sys sysconfig syslog tabnanny tarfile tempfile termios textwrap this
		threading time timeit tkinter token tokenize tomllib trace traceback tracemalloc tty turtle turtledemo types typing unicodedata
		unittest urllib uuid venv warnings wave weakref webbrowser winreg winsound wsgiref xml xmlrpc xxlimited xxlimited_35 xxsubtype
		zipapp zipfile zipimport zlib zoneinfo`) {
		out[name] = true
	}
	return out
}()

// standardName reports a name of the standard library, whose meaning is fixed: the name
// rules do not apply to it. contextlib.redirect_stdout redirects an output stream, and
// http.cookies holds cookies. The standard library's own HTTP clients, in http.client and
// urllib.request, are read as other clients are.
func standardName(q string) bool {
	top, _, _ := strings.Cut(q, ".")
	return standardModules[top] && !strings.HasPrefix(q, "http.client.") && !strings.HasPrefix(q, "urllib.request.")
}

// responseOfRequest reports a value that a request returned, or that a method of such a
// value returned: requests.get(url).json() is data, not a client.
func responseOfRequest(m *pythonModule, value *sitter.Node) bool {
	for value != nil {
		switch value.Kind() {
		case "parenthesized_expression", "await":
			value = value.NamedChild(0)
			continue
		case "call":
		default:
			return false
		}
		fn := value.ChildByFieldName("function")
		switch {
		case fn == nil:
			return false
		case fn.Kind() == "identifier":
			_, sends := clientMethods[pyText(m, fn)]
			return sends
		case fn.Kind() != "attribute":
			return false
		}
		if _, sends := clientMethods[pyText(m, fn.ChildByFieldName("attribute"))]; sends {
			return true
		}
		value = fn.ChildByFieldName("object")
	}
	return false
}

// clientCall records a request of a client when a value from outside selects its URL.
func (f *pythonFlow) clientCall(n, fn *sitter.Node, q, method string, object *sitter.Node, nodes []*sitter.Node, values []pythonValue, kwNodes []*sitter.Node, kwValues []pythonValue) {
	m := f.module
	position, sends := clientMethods[method]
	var made []analysis.Evidence
	keys := []string{"url"}
	switch {
	case f.outbound(q):
		return
	case q != "" && connectionClass.MatchString(q) && clientName(q):
		position, keys = 0, []string{"host"}
	case q != "" && clientName(q) && pyKeywordIn(m, n, "base_url") != nil:
		position, keys = len(nodes), []string{"base_url"}
	case !sends || object == nil:
		return
	case q != "" && !strings.Contains(q, "("):
		if !clientName(q) {
			return
		}
	default:
		var ok bool
		if made, ok = f.clientMaker(object, 0); !ok {
			return
		}
	}
	if position == 1 && len(nodes) == 1 {
		position = 0 // stream(url)
	}
	var destination pythonValue
	if position < len(values) {
		destination = values[position]
	}
	for _, key := range keys {
		if keyword, value := pythonKeywordValue(m, n, kwNodes, kwValues, key); keyword != nil {
			destination = value
		}
	}
	if !fromOutside(destination) {
		return
	}
	f.namedSSRF(n, pyText(m, fn), fn, destination, made)
}

// clientMaker finds the line that makes a client and reports whether its name says that it
// sends requests: a call, a local name, a name of a with block, a typed parameter, a
// module value, also of another file, or a field that the class sets.
func (f *pythonFlow) clientMaker(object *sitter.Node, depth int) ([]analysis.Evidence, bool) {
	m := f.module
	if object == nil || depth > 3 {
		return nil, false
	}
	evidence := func(in *pythonModule, at, name *sitter.Node) ([]analysis.Evidence, bool) {
		if name == nil {
			return nil, false
		}
		q := f.set.qualified(in, pyText(in, name))
		if q == "" && in == m {
			q = f.qualified(pyText(in, name)) // an import inside of the function
		}
		if !clientName(q) {
			return nil, false
		}
		return []analysis.Evidence{in.evidence("sink_binding", at)}, true
	}
	maker := func(in *pythonModule, value *sitter.Node) ([]analysis.Evidence, bool) {
		if value != nil && value.Kind() == "call" && !responseOfRequest(in, value) {
			return evidence(in, value, value.ChildByFieldName("function"))
		}
		return nil, false
	}
	switch object.Kind() {
	case "parenthesized_expression", "await":
		return f.clientMaker(object.NamedChild(0), depth+1)
	case "call":
		return maker(m, object)
	case "identifier":
		name := pyText(m, object)
		for p := object.Parent(); p != nil; p = p.Parent() {
			if p.Kind() != "function_definition" {
				continue
			}
			var at *sitter.Node
			typed := false
			pyWalk(p, func(n *sitter.Node) {
				switch n.Kind() {
				case "assignment":
					if left := n.ChildByFieldName("left"); left != nil && pyText(m, left) == name && !declaresOnly(n) {
						at, typed = n.ChildByFieldName("right"), false
					}
				case "as_pattern":
					if alias := n.ChildByFieldName("alias"); alias != nil && pyText(m, alias) == name {
						at, typed = n.NamedChild(0), false
					}
				case "typed_parameter", "typed_default_parameter":
					if pyText(m, n.NamedChild(0)) == name && at == nil {
						at, typed = n, true
					}
				}
			})
			switch {
			case typed:
				return evidence(m, at, at.ChildByFieldName("type"))
			case at != nil:
				return maker(m, at)
			}
		}
		if target, key := f.set.resolve(m, name, 0); target != nil {
			return maker(target, target.vars[key])
		}
	case "attribute":
		field := pyText(m, object.ChildByFieldName("attribute"))
		if pyText(m, object.ChildByFieldName("object")) != "self" {
			if target, key := f.set.resolve(m, pyText(m, object), 0); target != nil {
				return maker(target, target.vars[key])
			}
			return nil, false
		}
		for p := object.Parent(); p != nil; p = p.Parent() {
			if p.Kind() != "class_definition" {
				continue
			}
			var value *sitter.Node
			pyWalk(p, func(n *sitter.Node) {
				if n.Kind() == "assignment" && !declaresOnly(n) && pyText(m, n.ChildByFieldName("left")) == "self."+field {
					value = n.ChildByFieldName("right")
				}
			})
			return maker(m, value)
		}
	}
	return nil, false
}

func (f *pythonFlow) outbound(q string) bool {
	for _, p := range []string{"requests.", "httpx."} {
		if strings.HasPrefix(q, p) {
			switch strings.TrimPrefix(q, p) {
			case "get", "post", "put", "patch", "delete", "head", "request":
				return true
			}
		}
	}
	return q == "urllib.request.urlopen"
}

// pyNetworkClients are the network clients of the standard library whose names do not say
// HTTP. Their meaning is fixed, so they are listed and not known by a name rule: the first
// argument, or the keyword given here, is the host or the URL that they connect to.
var pyNetworkClients = map[string]string{
	"ftplib.FTP": "host", "ftplib.FTP_TLS": "host",
	"smtplib.SMTP": "host", "smtplib.SMTP_SSL": "host", "smtplib.LMTP": "host",
	"poplib.POP3": "host", "poplib.POP3_SSL": "host",
	"imaplib.IMAP4": "host", "imaplib.IMAP4_SSL": "host",
	"telnetlib.Telnet":          "host",
	"socket.create_connection":  "address", // a (host, port) pair
	"asyncio.open_connection":   "host",
	"xmlrpc.client.ServerProxy": "uri", "xmlrpc.client.Server": "uri",
	"urllib.robotparser.RobotFileParser": "url", // read() requests it
}

// networkClient records a network client of the standard library when a value from
// outside selects its host or URL.
func (f *pythonFlow) networkClient(n, fn *sitter.Node, q string, values []pythonValue, kwNodes []*sitter.Node, kwValues []pythonValue) {
	key, listed := pyNetworkClients[q]
	if !listed || f.set.commandTampered(f.module, strings.Split(q, ".")[0]) {
		return
	}
	var destination pythonValue
	if len(values) > 0 {
		destination = values[0]
	}
	if keyword, value := pythonKeywordValue(f.module, n, kwNodes, kwValues, key); keyword != nil {
		destination = value
	}
	if fromOutside(destination) {
		f.ssrf(n, q, fn, destination, analysispacks.PythonNetworkClientContract, nil)
	}
}
