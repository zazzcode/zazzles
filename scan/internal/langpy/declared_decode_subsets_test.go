package langpy

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Exercise the gap readers directly. Successful decoding in eval would
// otherwise return before a gap is made.
func TestPythonDecodeGaps(t *testing.T) {
	for _, member := range strings.Fields(decoderMembers + " quote parse_qslx") {
		t.Run(member, func(t *testing.T) {
			f, call := decoderCall(t, "import urllib.parse as u", "u."+member+"(part)")
			dep := analysis.Dependency{Source: f.module.evidence("input_source", pyArgs(call)[0])}
			if _, ok := f.deserializationTransfer(f.gap("python_call_unresolved", "", call), []analysis.Dependency{dep}); ok {
				t.Error("argument source alone should not establish a call transfer")
			}
			dep.Transfers = []analysis.Evidence{f.module.evidence("call_argument_dependency", call)}
			query := member == "parse_qs" || member == "parse_qsl"
			transfer := member != "quote" && member != "parse_qslx"
			for _, kind := range []string{"python_call_unresolved", "python_dispatch_unresolved", "other"} {
				g := f.gap(kind, "", call)
				want := query && kind != "other"
				if e, ok := f.supportedCommandGap(g, nil); ok != want || ok && (e.Kind != "query_string_parse" || e.Text != pyText(f.module, call)) {
					t.Errorf("%s query gap got %v %v, want %v", kind, ok, e, want)
				}
				want = transfer && kind != "other"
				if e, ok := f.deserializationTransfer(g, []analysis.Dependency{dep}); ok != want || ok && (e.Kind != "content_preserving_transfer" || e.Text != pyText(f.module, call)) {
					t.Errorf("%s transfer gap got %v %v, want %v", kind, ok, e, want)
				}
			}
		})
	}
}

func TestPythonDecodeTransferBinding(t *testing.T) {
	for _, tc := range []struct {
		name, imports, expr string
		want                bool
	}{
		{"import", "from urllib.parse import parse_qs as read", "read(part)", true},
		{"missing", "", "urllib.parse.parse_qs(part)", false},
		{"reassigned", "import urllib.parse as u\nu = other", "u.unquote(part)", false},
		{"stream", "import io", "io.BytesIO(part)", true},
		{"builtin", "", "bytes(part)", true},
		{"attribute", "", "part.decode()", true},
		{"neighbor", "", "part.unquote()", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, call := decoderCall(t, tc.imports, tc.expr)
			if ok := f.isDeserializationTransfer(f.module, call.ChildByFieldName("function")); ok != tc.want {
				t.Errorf("transfer %s got %v, want %v", tc.expr, ok, tc.want)
			}
		})
	}
}

func TestPythonDecodePathAndSummary(t *testing.T) {
	for _, member := range strings.Fields(decoderMembers) {
		t.Run(member, func(t *testing.T) {
			f, call := pathTableCall(t, "urllib.parse."+member+"(part)")
			want := member == "unquote" || member == "unquote_plus"
			if _, ok := f.modeledPathGap(f.gap("test", "", call)); ok != want {
				t.Errorf("path got %v, want %v", ok, want)
			}
			c := pythonWitnessCompiler{set: f.set, plan: &pythonWitnessPlan{module: f.module}}
			if ok := c.nativeCall(call); ok != want {
				t.Errorf("summary got %v, want %v", ok, want)
			}
		})
	}
}

func TestPythonDecodeWSGI(t *testing.T) {
	for _, member := range strings.Fields(decoderMembers) {
		t.Run(member, func(t *testing.T) {
			pair := member == "unquote" || member == "unquote_plus"
			for _, tc := range []struct {
				imports, name string
				shadow        bool
			}{
				{"import urllib.parse", "urllib.parse." + member, false},
				{"from urllib.parse import " + member + " as read", "read", false},
				{"from urllib.parse import " + member + " as read", "read", true},
			} {
				f, call := decoderCall(t, tc.imports, tc.name+"(part)")
				c := wsgiCallback{set: f.set, module: f.module, wrapped: map[string]bool{}, named: map[string]bool{}}
				frame := wsgiFrame{module: f.module, env: map[string]wsgiMark{"part": {environ: true, path: true, raw: true}}}
				if tc.shadow {
					frame.env["read"] = wsgiMark{}
				}
				got := c.call(&frame, call)
				// Only the written name propagates environ. A qualified alias
				// can also propagate the path unless shadowed.
				wantPath := pair && !tc.shadow
				wantEnv := pair && tc.name != "read"
				if got.environ != wantEnv || got.path != wantPath || got.raw != wantPath {
					t.Errorf("%s shadow %v got %+v, want environ %v and raw path %v", tc.name, tc.shadow, got, wantEnv, wantPath)
				}
			}
		})
	}
}
