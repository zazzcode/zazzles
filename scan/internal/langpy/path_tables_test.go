package langpy

import (
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Keep the spellings independent of the production tables. The same fixtures
// run on the original maps and after the move.
func pathTableCall(t *testing.T, expr string) (*pythonFlow, *sitter.Node) {
	t.Helper()
	const imports = "import os, pathlib, posixpath, urllib.parse, werkzeug.utils\nfrom pathlib import Path\n"
	set, m, _, _ := pythonWitnessTestFixture(t, imports+"def f(part):\n    return "+expr+"\n")
	call := pyBody(m.funcs["f"]).NamedChild(0).NamedChild(0)
	if call.Kind() != "call" || call.HasError() {
		t.Fatalf("expected a call in %s", expr)
	}
	return pythonWitnessTestFlow(set, m, new(int)), call
}

func TestPythonPathFunctions(t *testing.T) {
	functions := []string{
		"os.path.join", "os.path.abspath", "os.path.normpath", "os.path.realpath",
		"os.path.basename", "os.path.dirname", "os.path.relpath", "os.path.commonpath",
		"os.path.isabs", "os.path.expanduser", "os.path.normcase", "os.getcwd",
		"posixpath.join", "posixpath.abspath", "posixpath.normpath",
		"posixpath.realpath", "posixpath.basename", "posixpath.dirname",
		"urllib.parse.unquote", "urllib.parse.unquote_plus", "werkzeug.utils.secure_filename",
	}
	constructors := []string{"pathlib.Path", "pathlib.PurePath", "pathlib.PosixPath", "pathlib.PurePosixPath"}
	misses := []string{"pathlib.PathExtra", "os.path.joined", "other.join", "OtherPath"}
	for _, group := range []struct {
		names                []string
		modeled, constructor bool
	}{
		{functions, true, false},
		{constructors, true, true},
		{misses, false, false},
	} {
		for _, name := range group.names {
			t.Run(name, func(t *testing.T) {
				// These are syntax probes. A nonconstant argument exercises both
				// name checks even for a function normally called without arguments.
				f, call := pathTableCall(t, name+"(part)")
				parts, known := f.pathParts(f.module, call)
				if known != group.modeled || known && (len(parts) != 1 || pyText(f.module, parts[0]) != "part") {
					t.Errorf("parts %d, known %t, want known %t", len(parts), known, group.modeled)
				}
				if _, ok := f.modeledPathGap(f.gap("test", "", call)); ok != group.modeled {
					t.Errorf("modeled %t, want %t", ok, group.modeled)
				}
				if got := f.pathObject(f.module, call); got != group.constructor {
					t.Errorf("path object %t, want %t", got, group.constructor)
				}
				if v := f.eval(call); (v.binding == "pathlib_path") != group.constructor {
					t.Errorf("call binding %q, want constructor %t", v.binding, group.constructor)
				}
				f.env["made"] = pythonValue{made: call}
				v, found := f.madeObject(call, "made")
				if found != group.constructor || found && v.binding != "pathlib_path" {
					t.Errorf("saved binding %q, found %t, want constructor %t", v.binding, found, group.constructor)
				}
			})
		}
	}
}

func TestPythonPathMethods(t *testing.T) {
	for _, method := range []string{"resolve", "joinpath", "absolute", "with_name", "with_suffix",
		"expanduser", "relative_to", "is_relative_to", "resolve_extra", "read_bytes"} {
		f, call := pathTableCall(t, "p."+method+"(part)")
		_, got := f.modeledPathGap(f.gap("test", "", call))
		want := method != "resolve_extra" && method != "read_bytes"
		if got != want {
			t.Errorf("%s modeled %t, want %t", method, got, want)
		}
		if want && dangerousNames[method] {
			t.Errorf("%s unexpectedly entered the file operation index", method)
		}
	}
}

func TestPythonPathFileMethods(t *testing.T) {
	for _, tc := range []struct{ method, args, role, content string }{
		{"read_text", "", "read", ""},
		{"read_bytes", "", "read", ""},
		{"write_text", "data=part", "write", "part"},
		{"write_bytes", "data=part", "write", "part"},
		{"write_bytes", "part", "write", "part"},
		{"write_text", "encoding=part", "write", ""},
		{"open", "", "read", ""},
		{"open", "'wb'", "write", ""},
		{"open", "mode=part", "unknown", ""},
		{"unlink", "", "delete", ""},
		{"read_text_extra", "", "", ""},
		{"resolve", "", "", ""},
	} {
		expr := "p." + tc.method + "(" + tc.args + ")"
		t.Run(expr, func(t *testing.T) {
			f, call := pathTableCall(t, expr)
			fn := call.ChildByFieldName("function")
			object := fn.ChildByFieldName("object")
			receiver := pythonValue{binding: "pathlib_path"}
			op, contract, role, path, _, data, _, ok := f.pathOperation(call, fn, receiver, object, tc.method)
			if tc.role == "" {
				if ok {
					t.Errorf("unexpected operation %s", op)
				}
				return
			}
			if !dangerousNames[tc.method] || !ok || contract != "python-pathlib-file-v1" || op != "pathlib.Path."+tc.method {
				t.Fatalf("operation %q, contract %q, found %t, indexed %t", op, contract, ok, dangerousNames[tc.method])
			}
			if path != object || role != tc.role || pyText(f.module, data) != tc.content {
				t.Errorf("path %q, role %q, data %q, want p, %q, %q", pyText(f.module, path), role, pyText(f.module, data), tc.role, tc.content)
			}
			if _, _, _, _, _, _, _, bound := f.pathOperation(call, fn, pythonValue{}, object, tc.method); bound {
				t.Error("accepted a method on an unbound object")
			}
		})
	}
}

func TestPythonPathNameConsumers(t *testing.T) {
	if !pyBuiltinNames["open"] || !languageModules["open"] {
		t.Error("open missing from the builtin or route index")
	}
	if position, ok := clientMethods["open"]; !ok || position != 0 {
		t.Error("the independent client method open changed")
	}
	for _, name := range []string{"urllib.parse.unquote", "urllib.parse.unquote_plus", "open"} {
		f, call := pathTableCall(t, name+"(part)")
		c := pythonWitnessCompiler{set: f.set, plan: &pythonWitnessPlan{module: f.module}}
		if !c.nativeCall(call) {
			t.Errorf("%s missing from summaries", name)
		}
		if name != "open" && (!pyDecodeCalls[name] || !wsgiPassThrough[name] ||
			!f.isDeserializationTransfer(f.module, call.ChildByFieldName("function"))) {
			t.Errorf("%s missing from a decoder list", name)
		}
	}
	if !wsgiPassThrough["posixpath.normpath"] || !wsgiPassThrough["os.path.normpath"] {
		t.Error("missing WSGI path normalization")
	}
	for _, tc := range []struct{ name, want string }{
		{"os.path.dirname", "a"}, {"os.path.basename", "b"}, {"os.path.join", "a/b/c"},
	} {
		args := []*pythonStaticValue{staticText("a/b")}
		if tc.name == "os.path.join" {
			args = append(args, staticText("c"))
		}
		v, ok := new(pythonStatic).libraryCall(nil, tc.name, args)
		if !ok || !v.known || v.text != tc.want {
			t.Errorf("%s: got %+v, want %q", tc.name, v, tc.want)
		}
	}

	f, call := pathTableCall(t, "str(Path(__file__).parent / 'views')")
	if got, ok := f.moduleRelativePath(pyArgs(call)[0]); !ok || got != "views" {
		t.Errorf("module-relative path %q, known %t", got, ok)
	}
	f, call = pathTableCall(t, "werkzeug.utils.secure_filename(part)")
	transfer := f.module.evidence("call_transfer", call)
	if len(f.verifiedSanitizers(analysis.Dependency{Transfers: []analysis.Evidence{transfer}})) != 1 {
		t.Error("file name transform missing from the path reader")
	}
}

func TestPythonOpenSummary(t *testing.T) {
	for _, tc := range []struct {
		name      string
		effectful bool
	}{
		{"open", true},
		{"str", false},
	} {
		s, m, _, _ := pythonWitnessTestFixture(t, "def f(part):\n    return "+tc.name+"(part)\n")
		plan := s.witnessPlan(m, m.funcs["f"])
		if plan.reason != "" || plan.effectful != tc.effectful {
			t.Errorf("%s: reason %q, effectful %t, want a compiled plan with effectful %t", tc.name, plan.reason, plan.effectful, tc.effectful)
		}
	}
}
