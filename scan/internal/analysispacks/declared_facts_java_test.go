package analysispacks

import "testing"

// TestJavaRequestLookupAllocatesNothing checks the zero row as well as a read.
func TestJavaRequestLookupAllocatesNothing(t *testing.T) {
	n := testing.AllocsPerRun(1000, func() {
		read, hit := JavaRequestMethods.Get("getParameter")
		missing, known := JavaRequestMethods.Get("GetParameter")
		if !hit || !read.Read || read.Returns != JavaRequestObject || known || missing.Read || missing.Returns != JavaRequestObject {
			t.Fatal("unexpected servlet request membership or return kind")
		}
	})
	if n != 0 {
		t.Errorf("request method lookups allocated %v times, want zero", n)
	}
}

// TestJavaCodeMethods pins both original bindings and the catalog library names.
func TestJavaCodeMethods(t *testing.T) {
	want := map[string]JavaCodeMethod{
		"eval": {
			Receiver:  "javax.script.ScriptEngine",
			Operation: "ScriptEngine.eval",
			Contract:  JavaScriptEngineContract,
			Kind:      "code_execution_candidate",
			Context:   "server",
		},
		"compileInline": {
			Receiver:  "com.github.jknack.handlebars.Handlebars",
			Operation: "Handlebars.compileInline",
			Contract:  JavaTemplateContract,
			Kind:      TemplateKind,
			Context:   "template_engine",
		},
	}
	for name, binding := range want {
		if row, ok := JavaCodeMethods.Get(name); !ok || row != binding {
			t.Errorf("%q got %+v, present %v, want %+v", name, row, ok, binding)
		}
		model := CodeContract(binding.Contract)
		if model == nil || model.Library != binding.Receiver {
			t.Errorf("%q got catalog entry %+v, want library %q", name, model, binding.Receiver)
		}
	}
	for _, name := range []string{"", "Eval", "compileinline", "ScriptEngine.eval", "Handlebars.compileInline"} {
		if row, ok := JavaCodeMethods.Get(name); ok || row != (JavaCodeMethod{}) {
			t.Errorf("%q got %+v, present %v, want no row", name, row, ok)
		}
	}
}

// TestJavaCodeLookupAllocatesNothing checks both fixed keys and a miss.
func TestJavaCodeLookupAllocatesNothing(t *testing.T) {
	hits := 0
	allocations := testing.AllocsPerRun(1000, func() {
		hits = 0
		for _, name := range []string{JavaEval, JavaCompileInline, "absent"} {
			if row, ok := JavaCodeMethods.Get(name); ok && row.Contract != "" {
				hits++
			}
		}
	})
	if hits != 2 || allocations != 0 {
		t.Errorf("got %d hits and %v allocations, want two hits and no allocations", hits, allocations)
	}
}
