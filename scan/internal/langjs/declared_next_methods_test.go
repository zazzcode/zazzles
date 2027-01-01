package langjs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Keep the positions independent of the declared names. A miss sorts after
// all methods, even when it looks like an HTTP method.
func TestNextMethodRank(t *testing.T) {
	for i, name := range []string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"} {
		t.Run(name, func(t *testing.T) {
			if got := methodOrder(name); got != i {
				t.Fatalf("rank of %q = %d, want %d", name, got, i)
			}
		})
	}
	for _, name := range []string{"get", "GET ", "DEL", "ALL", "TRACE", "default", ""} {
		if got := methodOrder(name); got != 7 {
			t.Errorf("rank of %q = %d, want 7", name, got)
		}
	}
}

// Feed the reader two declarations of HEAD to expose the stable tie.
// A framework build need not accept the duplicate for the reader to see it.
const nextMethodSource = `export function OPTIONS() {}
export function get() {}
export default function Home() {}
export function PATCH() {}
export const PUT = () => {}
function update() {}
export { update as POST }
export function HEAD() {}
export function DELETE() {}
export function GET() {}
export function TRACE() {}
export function HEAD() {return 1}`

const nextMethodFile = "app/books/route.ts"

func nextMethodSpan(file, source string, line int) analysis.Span {
	lines := strings.Split(source, "\n")
	start := len(source) - len(strings.Join(lines[line-1:], "\n"))
	return analysis.Span{File: file, StartLine: line, EndLine: line, StartByte: start, EndByte: start + len(lines[line-1])}
}

func nextMethodProject(t testing.TB) (*moduleSet, *sourceModule, *nextProject) {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "app", "books"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "package.json"), []byte(`{"dependencies":{"next":"15.2.2"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, nextMethodFile), []byte(nextMethodSource), 0600); err != nil {
		t.Fatal(err)
	}
	inv, err := testInventory(root)
	if err != nil {
		t.Fatal(err)
	}
	s, files, err := openJavaScriptSet(inv)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.close)
	s.detectNextProjects(files)
	p := s.nextProjectFor(nextMethodFile)
	if p == nil {
		t.Fatal("missing Next.js project")
	}
	m, err := s.load(nextMethodFile)
	if err != nil {
		t.Fatal(err)
	}
	return s, m, p
}

// Check entries before report assembly applies its own ordering.
func TestNextMethodEntries(t *testing.T) {
	s, m, p := nextMethodProject(t)
	out := new(analysis.AnalysisReport)
	s.nextRouteEntries(out, m, p)
	want := []struct {
		method string
		line   int
	}{
		{"GET", 10}, {"HEAD", 8}, {"HEAD", 12}, {"POST", 7}, {"PUT", 5}, {"PATCH", 4}, {"DELETE", 9}, {"OPTIONS", 1},
	}
	if len(out.Entries) != len(want) {
		t.Fatalf("entries = %d, want %d", len(out.Entries), len(want))
	}
	for i, w := range want {
		e := out.Entries[i]
		span := nextMethodSpan(nextMethodFile, nextMethodSource, w.line)
		if e.HTTP == nil || e.HTTP.Method != w.method || e.HTTP.Router != "app" || e.HTTP.Surface != "route_handler" ||
			e.Name != w.method+" /books" || e.Location.Span != span || e.Location.Text != nextMethodSource[span.StartByte:span.EndByte] || len(e.Gaps) != 0 {
			t.Errorf("entry %d = %s at %+v, gaps %+v, want %s at %+v", i, e.Name, e.Location, e.Gaps, w.method, span)
		}
	}
	if len(out.Gaps) != 1 || out.Gaps[0].Kind != "next_route_default_export" || out.Gaps[0].At != nextMethodSpan(nextMethodFile, nextMethodSource, 3) {
		t.Errorf("default export gap = %+v", out.Gaps)
	}
}

// Inventory walks source order. Pages API routes use only the default.
func TestNextMethodInventory(t *testing.T) {
	const pages = "pages/api/pages.ts"
	const source = "export function GET() {}\nexport default function home() {}"
	root := nextRepo(t, map[string]string{nextMethodFile: nextMethodSource, pages: source})
	inv, err := routeInventory(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		method string
		line   int
	}{
		{"OPTIONS", 1}, {"PATCH", 4}, {"PUT", 5}, {"POST", 7}, {"HEAD", 8}, {"DELETE", 9}, {"GET", 10}, {"HEAD", 12}, {"ALL", 2},
	}
	if len(inv.Routes) != len(want) || len(inv.Gaps) != 0 {
		t.Fatalf("%d routes, gaps %+v", len(inv.Routes), inv.Gaps)
	}
	for i, w := range want {
		file, text, framework, path, name := nextMethodFile, nextMethodSource, "nextjs", "/books", w.method
		if w.method == "ALL" {
			file, text, framework, path, name = pages, source, "nextjs-pages", "/api/pages", "default"
		}
		span := nextMethodSpan(file, text, w.line)
		r := inv.Routes[i]
		if r.Method != w.method || r.PathPattern != path || r.Framework != framework || r.ID != framework+":"+file+":"+w.method ||
			r.Handler.Name != name || r.Handler.Kind != "export" || r.Registration != span || r.Handler.Span != span ||
			len(r.Steps) != 1 || r.Steps[0].Kind != "registration" || r.Steps[0].Symbol.Span != span {
			t.Errorf("route %d = %+v, want %s at %+v", i, r, w.method, span)
		}
	}
}

func TestNextMethodFiles(t *testing.T) {
	const alias = "export { view as POST } from './helper'"
	const missing = "export { missing as GET } from './missing'"
	root := nextRepo(t, map[string]string{
		"app/alt/route.js":     alias,
		"app/alt/helper.js":    "export function view() {}",
		"app/test/route.js":    missing,
		"app/_closed/route.ts": "export function GET() {}",
		"app/same/route.js":    "export function PUT() {}",
		"app/same/page.js":     "export default function Page() {}",
	})
	r := analyzeNext(t, root)
	post, get := entryNamed(r, "POST /alt"), entryNamed(r, "GET /test")
	if post == nil || post.Location.Text != alias || len(post.Gaps) != 0 ||
		get == nil || get.Location.Text != missing || !hasNextGap(get.Gaps, "unresolved_handler") {
		t.Errorf("re-exported entries = %+v, %+v", post, get)
	}
	if entryNamed(r, "PUT /same") != nil || entryNamed(r, "GET /_closed") != nil ||
		!hasNextGap(r.Gaps, "next_route_conflict") || !hasNextGap(r.Gaps, "next_route_not_routable") {
		t.Errorf("competing files produced entries %+v and gaps %+v", r.Entries, r.Gaps)
	}
	inv, err := routeInventory(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"nextjs:app/alt/route.js:POST", "nextjs:app/same/route.js:PUT", "nextjs:app/test/route.js:GET"}
	if len(inv.Routes) != len(want) || len(inv.Gaps) != 0 {
		t.Fatalf("inventory %+v", inv)
	}
	for i, id := range want {
		if inv.Routes[i].ID != id {
			t.Errorf("inventory %d = %s, want %s", i, inv.Routes[i].ID, id)
		}
	}
}
