package parse

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestSliceOfAFunctionThatMounts: which parts of a function are sent for the mount of a
// router in it. Synthetic.
func TestSliceOfAFunctionThatMounts(t *testing.T) {
	const src = "limit = 9\n\ndef unused():\n    return limit\n\n@hook\ndef make(app, size=limit):\n    spare = 1\n    kept = 2\n    app.use(kept)\n    # a note\n    app.mount(one)\n    app.use(two)\n    app.mount(three)\n    app.use(four)\n\nclass Setup:\n    def other(self):\n        return 1\n    def run(self, app):\n        app.use(five)\n        app.mount(six)\n        app.use(seven)\n    def last(self):\n        return 2\n"
	const setup = "class Setup:\n    def other(self):\n        return 1\n    def run(self, app):\n        app.use(five)\n        app.mount(six)\n"
	const run = "    kept = 2\n    app.use(kept)\n    app.mount(one)\n"
	for _, tt := range []struct {
		name   string
		places []string
		want   string
	}{
		{"the first mount", []string{"^app.mount(one)"}, "limit = 9\n@hook\ndef make(app, size=limit):\n" + run + SQLTextNotShown + "unused, make, spare, app.use(two), app.mount(three), app.use(four), Setup, other, run, last]\n"},
		{"the last of two mounts", []string{"^app.mount(one)", "^app.mount(three)"}, "limit = 9\n@hook\ndef make(app, size=limit):\n" + run + "    app.use(two)\n    app.mount(three)\n" + SQLTextNotShown + "unused, make, spare, app.use(four), Setup, other, run, last]\n"},
		{"a middleware after it", []string{"^app.mount(one)", "~app.use(four)"}, ""},
		{"two functions", []string{"^app.mount(one)", "^app.mount(six)"}, "limit = 9\n@hook\ndef make(app, size=limit):\n" + run + setup + "    def last(self):\n        return 2\n" +
			SQLTextNotShown + "unused, make, spare, app.use(two), app.mount(three), app.use(four), Setup, other, run, last, app.use(seven)]\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := relevantFile(t, src)
			f.Comments = SourceComments(f.Root, f.Src, true)
			shown, cut, ok := sliceOf(t, f, EntryRoute{}, SQLTextExcerptWholeFileLimit, tt.places...)
			if tt.want == "" { // a place that is no mount and has no kind keeps the function whole
				checkSlice(t, shown, []string{"    spare = 1\n", "    app.use(four)\n"}, nil)
			} else if shown != tt.want || cut || !ok {
				t.Errorf("%v %v\n got %q\nwant %q", cut, ok, shown, tt.want)
			}
		})
	}
	// Middleware evidence keeps its own statement, wherever it stands. This pins a known
	// limit: here it stands after the mount, where it may not run for the record.
	f := relevantFile(t, src).Indexed()
	place := func(kind, text string) sourcePlace {
		at := strings.Index(src, text)
		return sourcePlace{span: analysis.Span{File: "a.py", StartByte: at, EndByte: at + len(text)}, rank: 2, kind: kind}
	}
	places := []sourcePlace{place("middleware_registration", "app.use(four)"), place("mount_binding", "app.mount(one)")}
	f = f.opened(places)
	blocks, _, _ := f.slice("a.py", places, EntryRoute{}, SQLTextExcerptWholeFileLimit)
	checkSlice(t, sentOf(blocks), []string{run, "    app.use(four)\n"}, []string{"spare", "app.use(two)", "app.mount(three)"})
	// A limit counts what is sent, and leaves out the last of the parts first.
	shown, cut, ok := sliceOf(t, relevantFile(t, src), EntryRoute{}, 400, "^app.mount(three)")
	if !ok || cut {
		t.Errorf("the part does not fit: %v %v\n%s", ok, cut, shown)
	}
	shown, cut, ok = sliceOf(t, relevantFile(t, src), EntryRoute{}, 330, "^app.mount(three)")
	if _, names, _ := strings.Cut(shown, SQLTextNotShown); !ok || !cut || !strings.Contains(shown, "    app.mount(three)\n") || !strings.Contains(names, "app.use(two)") {
		t.Errorf("cut %v %v\n%s", ok, cut, shown)
	}
}

// TestSliceOfANestedMount pins a known limit: a function whose mount is not a statement
// of its own block, or with mounts in two blocks, stays whole, also what follows the
// mount. Synthetic.
func TestSliceOfANestedMount(t *testing.T) {
	for name, src := range map[string]string{
		"a condition":           "def make(app):\n    spare = 1\n    if app.ready:\n        app.mount(one)\n    app.use(late)\n",
		"a try":                 "def make(app):\n    spare = 1\n    try:\n        app.mount(one)\n    except ValueError:\n        pass\n    app.use(late)\n",
		"a loop":                "def make(app):\n    spare = 1\n    for one in app.all:\n        app.mount(one)\n    app.use(late)\n",
		"a callback":            "def make(app):\n    spare = 1\n    def run():\n        app.mount(one)\n    app.use(late)\n",
		"two nested blocks":     "def make(app):\n    spare = 1\n    if app.ready:\n        app.mount(one)\n    else:\n        app.mount(two)\n    app.use(late)\n",
		"its block and another": "def make(app):\n    spare = 1\n    app.mount(one)\n    if app.ready:\n        app.mount(two)\n    app.use(late)\n",
		"two methods":           "class Setup:\n    def make(self, app):\n        app.mount(one)\n        app.use(late)\n    def more(self, app):\n        app.mount(two)\n        app.use(late)\n",
	} {
		t.Run(name, func(t *testing.T) {
			places := []string{"^app.mount(one)"}
			if strings.Contains(src, "app.mount(two)") {
				places = append(places, "^app.mount(two)")
			}
			if shown, cut, ok := sliceOf(t, relevantFile(t, src), EntryRoute{}, SQLTextExcerptWholeFileLimit, places...); shown != src || cut || !ok {
				t.Errorf("%v %v\n got %q\nwant %q", cut, ok, shown, src)
			}
		})
	}
}
