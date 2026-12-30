package langjs

import (
	"os"
	"path/filepath"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// TestDeclaredPrismaModels pins the filter list and the independent read
// and write lists. Expected names do not come from the production tables.
func TestDeclaredPrismaModels(t *testing.T) {
	for _, tt := range []struct {
		method              string
		filter, read, write bool
	}{
		{"findUnique", true, true, false},
		{"findUniqueOrThrow", true, true, false},
		{"findFirst", true, true, false},
		{"findFirstOrThrow", true, true, false},
		{"findMany", true, true, false},
		{"count", true, false, false},
		{"update", true, false, true},
		{"updateMany", true, false, true},
		{"delete", true, false, false},
		{"deleteMany", true, false, false},
		{"upsert", true, false, true},
		{"aggregate", true, false, false},
		{"groupBy", true, false, false},
		{"create", false, false, true},
		{"createMany", false, false, true},
		{"FindMany", false, false, false},
		{"findOne", false, false, false},
		{"$queryRawUnsafe", false, false, false},
		{"missing", false, false, false},
	} {
		t.Run(tt.method, func(t *testing.T) {
			s, m, call, later := prismaMethodExample(t, "db.book."+tt.method+"({where: {key}})")
			where, binding, ok := s.prismaFilterCall(m, call)
			if ok != tt.filter || (len(binding) > 0) != tt.filter || (where != nil) != tt.filter || where != nil && where.Utf8Text(m.src) != "{key}" {
				t.Errorf("filter = %t, binding length %d, want membership %t", ok, len(binding), tt.filter)
			}
			f := flow{set: s, module: m}
			fn := call.ChildByFieldName("function")
			row, storage := f.prismaModelCall(call, fn.ChildByFieldName("object"), fn.ChildByFieldName("property"))
			if storage != (tt.read || tt.write) || (row.read != nil) != tt.read || storage && row.model != "prisma:book" {
				t.Errorf("storage = %t, read = %t, model = %q, want read %t, write %t", storage, row.read != nil, row.model, tt.read, tt.write)
			}
			checkPrismaSegment(t, m, later, tt.filter)
		})
	}
}

// TestDeclaredPrismaShapes distinguishes a final segment from a bound
// model call and checks the object and argument requirements.
func TestDeclaredPrismaShapes(t *testing.T) {
	for _, tt := range []struct {
		text    string
		segment bool
	}{
		{"other.book.findUnique({where: {key}})", true},
		{"db.findUnique({where: {key}})", true},
		{"db.book.findUnique({data: {key}})", false},
		{"db.book.findUnique()", false},
		{"db.book.findUnique(7)", false},
	} {
		t.Run(tt.text, func(t *testing.T) {
			s, m, call, later := prismaMethodExample(t, tt.text)
			if _, _, ok := s.prismaFilterCall(m, call); ok {
				t.Errorf("unexpected filter for %s", tt.text)
			}
			checkPrismaSegment(t, m, later, tt.segment)
		})
	}
}

func checkPrismaSegment(t *testing.T, m *sourceModule, later *sitter.Node, want bool) {
	t.Helper()
	scan := pathGuardScan{m: m, info: parse.NewPathGuardInfo(), seen: map[int]bool{}}
	scan.lookupPreconditions(later, 0, []string{"key"})
	if (len(scan.guards) == 1) != want || len(scan.guards) > 1 {
		t.Errorf("preceding lookup count = %d, want one = %t", len(scan.guards), want)
	}
}

// TestDeclaredPrismaClient keeps the two client-only methods apart
// from model methods, other receivers and different case.
func TestDeclaredPrismaClient(t *testing.T) {
	for _, tt := range []struct {
		text, method string
	}{
		{"db.$queryRawUnsafe('label')", "$queryRawUnsafe"},
		{"db.$executeRawUnsafe('label')", "$executeRawUnsafe"},
		{"db.$queryRaw('label')", ""},
		{"db.$queryrawunsafe('label')", ""},
		{"db.book.$executeRawUnsafe('label')", ""},
		{"other.$queryRawUnsafe('label')", ""},
		{"db.findMany('label')", ""},
	} {
		t.Run(tt.text, func(t *testing.T) {
			s, m, call, _ := prismaMethodExample(t, tt.text)
			contract, method, binding, ok := s.sqlLibraryCall(m, call)
			want := tt.method != ""
			if ok != want || (len(binding) > 0) != want || want && (method != tt.method || contract != "prisma-raw-v1") {
				t.Errorf("client = %q, %q, %t, want method %q", contract, method, ok, tt.method)
			}
		})
	}
}

func prismaMethodExample(t testing.TB, text string) (*moduleSet, *sourceModule, *sitter.Node, *sitter.Node) {
	t.Helper()
	root := t.TempDir()
	src := `import {PrismaClient} from '@prisma/client'
const db = new PrismaClient()
function show(key) {
  const row = ` + text + `
  if (!row) return
  display(key)
}`
	if err := os.WriteFile(filepath.Join(root, "books.js"), []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	ps, err := newParsers()
	if err != nil {
		t.Fatal(err)
	}
	s := &moduleSet{root: root, parsers: ps, modules: map[string]*sourceModule{}, allowed: map[string]bool{"books.js": true}}
	t.Cleanup(s.close)
	m, err := s.load("books.js")
	if err != nil {
		t.Fatal(err)
	}
	var call, later *sitter.Node
	walkCalls(m.tree.RootNode(), func(n *sitter.Node) {
		switch n.Utf8Text(m.src) {
		case text:
			call = n
		case "display(key)":
			later = n
		}
	})
	if call == nil || later == nil {
		t.Fatalf("missing calls for %s", text)
	}
	return s, m, call, later
}

// BenchmarkJSPrismaMethods measures both readers including syntax and
// binding work on pre-parsed calls. The separate table test isolates Get.
func BenchmarkJSPrismaMethods(b *testing.B) {
	var cases []func()
	for _, text := range []string{
		"db.book.findUnique({where: {key}})", "db.book.missing({where: {key}})",
		"db.$queryRawUnsafe('label')", "db.missing('label')",
	} {
		s, m, call, _ := prismaMethodExample(b, text)
		if call.ChildByFieldName("function").ChildByFieldName("object").Kind() == "member_expression" {
			cases = append(cases, func() { s.prismaFilterCall(m, call) })
		} else {
			cases = append(cases, func() { s.sqlLibraryCall(m, call) })
		}
	}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		cases[i&3]()
		i++
	}
}
