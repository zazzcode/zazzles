package langjs

import (
	"reflect"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func uploadFieldExample(t testing.TB, prelude, filename string) (*flow, multerBinding) {
	t.Helper()
	f := independentModule(t, "calls.ts", prelude+"\nconst options = { filename: "+filename+" };")
	options := topVariable(f.module, "options")
	if options == nil {
		t.Fatal("missing options")
	}
	return f, multerBinding{options: options}
}

func uploadFieldCallback(t testing.TB, body string) (*sourceModule, *uploadCallback) {
	t.Helper()
	f, b := uploadFieldExample(t, "", "(req, part, done) => { "+body+" }")
	m := f.module
	cb := uploadCallbackOf(m, property(b.options, "filename", m.src))
	if cb == nil || cb.file != "part" || cb.done != "done" {
		t.Fatalf("callback = %+v", cb)
	}
	return m, cb
}

// The result order alone cannot distinguish these visits from alphabetical order.
func TestJSUploadFieldOrder(t *testing.T) {
	if !slices.Equal(uploadClientFields, []string{"originalname", "mimetype"}) {
		t.Errorf("visit order = %q", uploadClientFields)
	}
}

func TestJSUploadDerived(t *testing.T) {
	for _, c := range []struct {
		name, body   string
		names, types []string
	}{
		{"chain", "let a, b; a = b; b = part.originalname; const c = a + part.mimetype;", []string{"a", "b", "c"}, []string{"c"}},
		{"type", "const t = part.mimetype; const u = t;", nil, []string{"t", "u"}},
		{"short", "const {mimetype, originalname} = part;", []string{"originalname"}, []string{"mimetype"}},
		{"renamed", "const {originalname: title, mimetype: type} = part;", nil, nil},
		{"other", "const other = part; const title = other.originalname; const type = req.mimetype;", nil, nil},
		{"computed", "const name = part['originalname']; const type = part['mimetype'];", nil, nil},
		{"case", "const a = part.originalName; const b = part.mimeType;", nil, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, cb := uploadFieldCallback(t, c.body)
			want := map[string]map[string]bool{"originalname": {}, "mimetype": {}}
			for _, k := range c.names {
				want["originalname"][k] = true
			}
			for _, k := range c.types {
				want["mimetype"][k] = true
			}
			if !reflect.DeepEqual(cb.derived, want) {
				t.Errorf("derived = %v, want %v", cb.derived, want)
			}
		})
	}
}

func TestJSUploadConditions(t *testing.T) {
	body := `const label = part.originalname;
if (label === "a" && part.mimetype) done(null, true);
if (label) done(null, false);
const item = part.mimetype === "t" ? 1 : 2;
done(null, label === "b");`
	f, b := uploadFieldExample(t, "", "(req, part, done) => { "+body+" }")
	m := f.module
	cb := uploadCallbackOf(m, property(b.options, "filename", m.src))
	if cb == nil {
		t.Fatal("missing callback")
	}
	at := func(text string) analysis.Evidence {
		return webCollectionEvidence(t, f, "branch_precondition", text)
	}
	both := at(`(label === "a" && part.mimetype)`)
	want := []uploadCondition{
		{analysis.UploadClientDeclaredType, both},
		{analysis.UploadExtensionAllowList, both},
		{analysis.UploadClientDeclaredType, at(`part.mimetype === "t"`)},
		{analysis.UploadExtensionAllowList, at(`label === "b"`)},
	}
	for _, filter := range []bool{false, true} {
		n := 3
		if filter {
			n++
		}
		if got := cb.conditions(m, filter); !reflect.DeepEqual(got, want[:n]) {
			t.Errorf("filter %t, conditions = %+v, want %+v", filter, got, want[:n])
		}
	}
}

func TestJSUploadStoredName(t *testing.T) {
	for _, c := range []struct {
		name, expression, stored, extension string
		direct                              bool
	}{
		{"direct", "part.originalname", "client", "client", true},
		{"wrapped", "(part.originalname)", "client", "client", true},
		{"mime", "part.mimetype", "mixed", "client", false},
		{"derived", "label", "mixed", "client", false},
		{"literal", "part.originalname + '.txt'", "mixed", "fixed", false},
		{"generated", "'copy.txt'", "server_generated", "fixed", false},
		{"tail", "part.originalname + part.mimetype", "mixed", "client", false},
		{"first", "part.mimetype + part.originalname", "mixed", "client", false},
		{"different", "req.originalname", "server_generated", "unknown", false},
		{"computed", "part['originalname']", "server_generated", "unknown", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			m, cb := uploadFieldCallback(t, "const label = part.originalname; done(null, "+c.expression+");")
			results := cb.results(m)
			if len(results) != 1 {
				t.Fatalf("got %d results", len(results))
			}
			n := results[0]
			stored, ext := cb.storedName(m, n)
			direct := cb.clientName(m, n)
			if stored != c.stored || ext != c.extension || direct != c.direct {
				t.Errorf("got %s %s %t, want %s %s %t", stored, ext, direct, c.stored, c.extension, c.direct)
			}
		})
	}
}

func TestJSUploadDisk(t *testing.T) {
	for _, c := range []struct {
		name, body, stored, extension string
		operands, sources             []string
	}{
		{"name", "done(null, part.originalname);", "client", "client",
			[]string{"part.originalname"},
			[]string{"part.originalname"}},
		{"type", "done(null, part.mimetype);", "mixed", "client",
			[]string{"part.mimetype"},
			[]string{"part.mimetype"}},
		{"both", "done(null, part.originalname + part.mimetype);", "mixed", "client",
			[]string{"part.originalname + part.mimetype"},
			[]string{"part.mimetype", "part.originalname"}},
		{"reverse", "done(null, part.mimetype + part.originalname);", "mixed", "client",
			[]string{"part.mimetype + part.originalname"},
			[]string{"part.mimetype", "part.originalname"}},
		{"repeated", "const first = part.originalname; const type = part.mimetype;\n" +
			"done(null, first + type); done(null, part.originalname + part.mimetype);", "mixed", "client",
			[]string{"first + type", "part.originalname + part.mimetype"},
			[]string{"part.mimetype", "part.originalname"}},
		{"different", "done(null, part.originalname); done(null, 'copy.txt');", "unknown", "unknown",
			[]string{"part.originalname", "'copy.txt'"},
			[]string{"part.originalname"}},
		{"shorthand", "const {originalname} = part; done(null, originalname + '.txt');", "mixed", "fixed",
			[]string{"originalname + '.txt'"}, nil},
		{"none", "other(null, part.originalname);", "unknown", "unknown", nil, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, b := uploadFieldExample(t, "", "(req, part, done) => { "+c.body+" }")
			d := f.set.multerDisk(f.module, b, nil)
			if d.stored != c.stored || d.extension != c.extension || len(d.blockers) != 0 || len(d.callables) != 1 {
				t.Errorf("got %+v, want %s %s and one callback", d, c.stored, c.extension)
			}
			var operands []analysis.Evidence
			for _, text := range c.operands {
				operands = append(operands, webCollectionEvidence(t, f, "upload_operand", text))
			}
			var deps []analysis.Dependency
			for _, text := range c.sources {
				deps = append(deps, analysis.Dependency{
					SinkSlot: "stored_name", Source: webCollectionEvidence(t, f, "input_source", text),
					Transfers: []analysis.Evidence{},
				})
			}
			if !reflect.DeepEqual(d.operands, operands) || !reflect.DeepEqual(d.deps, deps) {
				t.Errorf("operands = %+v, want %+v, dependencies = %+v, want %+v", d.operands, operands, d.deps, deps)
			}
		})
	}
}

func TestJSUploadResolution(t *testing.T) {
	const fn = "(req, data, finish) => finish(null, data.originalname)"
	for _, c := range []struct {
		name, prelude, option string
		resolved              bool
	}{
		{"inline", "", fn, true},
		{"bound", "const choose = " + fn + ";", "choose", true},
		{"declaration", "function choose(r, file, cb) { cb(null, file.originalname); }", "choose", true},
		{"reassigned", "let choose = " + fn + "; choose = other;", "choose", false},
		{"arity", "", "(req, data) => data.originalname", false},
		{"absent", "", "missing", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, b := uploadFieldExample(t, c.prelude, c.option)
			d := f.set.multerDisk(f.module, b, nil)
			if c.resolved {
				if len(d.callables) != 1 || len(d.deps) != 1 || d.stored != "client" || len(d.blockers) != 0 {
					t.Errorf("expected a resolved callback, got %+v", d)
				}
			} else if len(d.callables) != 0 || len(d.deps) != 0 || d.stored != "unknown" ||
				len(d.blockers) != 1 || d.blockers[0].Kind != "upload_callback_unresolved" {
				t.Errorf("expected an unresolved callback, got %+v", d)
			}
		})
	}
}

func TestJSUploadOrigin(t *testing.T) {
	for _, c := range []struct{ member, property, want string }{
		{"file", "originalname", "http.upload_filename"},
		{"files", "originalname", "http.upload_filename"},
		{"file", "filename", "http.upload_filename"},
		{"files", "name", "http.upload_filename"},
		{"file", "mimetype", "http.upload"},
		{"file", "originalName", "http.upload"},
		{"files", "buffer", "http.upload_content"},
		{"other", "originalname", "unknown"},
		{"path", "originalname", "http.url_path"},
	} {
		t.Run(c.member+"_"+c.property, func(t *testing.T) {
			if got := nodeURLUploadOrigin(c.member, c.property); got != c.want {
				t.Errorf("origin = %q, want %q", got, c.want)
			}
		})
	}
}

// Supply the callback evidence directly so this check still runs on a missed field.
func TestJSUploadInputFacts(t *testing.T) {
	f := independentModule(t, "calls.ts", "function show(req, file) { return [file.mimetype, file.originalname]; }")
	m := f.module
	if m.funcs["show"] == nil {
		t.Fatal("missing show function")
	}
	c := &nodeHTTPContext{
		entry:   analysis.EntryPoint{HTTP: &analysis.HTTPEntryMetadata{Framework: "express"}},
		handler: m, registration: m, request: "req", body: m.funcs["show"].ChildByFieldName("body"),
	}
	u := &analysis.CandidateUse{Kind: "file_upload_candidate", Upload: &analysis.UploadFacts{}}
	var want []analysis.InputValueFact
	for i, v := range []struct{ text, origin string }{
		{"file.mimetype", "http.upload"},
		{"file.originalname", "http.upload_filename"},
	} {
		src := webCollectionEvidence(t, f, "input_source", v.text)
		u.Dependencies = append(u.Dependencies, analysis.Dependency{SinkSlot: "stored_name", Source: src})
		want = append(want, analysis.InputValueFact{
			Dependency: i, Origin: v.origin, InitialType: "unknown", SinkType: "unknown",
			Source: src, Transfers: []analysis.Evidence{},
		})
	}
	f.set.nodeInputFacts(u, c)
	if u.InputFacts == nil || !reflect.DeepEqual(u.InputFacts.Values, want) {
		t.Errorf("input facts = %+v, want values %+v", u.InputFacts, want)
	}
}
