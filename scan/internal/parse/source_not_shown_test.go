package parse

import (
	"fmt"
	"strings"
	"testing"
)

// TestSliceIsMonotonic: functions that share a name with the record change only the
// line of names, up to its limit. The hook that decides the answer stays.
func TestSliceIsMonotonic(t *testing.T) {
	whole, last := "", 0
	for n := range 301 {
		src := slicedSource
		for i := range n {
			src += fmt.Sprintf("\ndef helper_%03d():\n    return db.total\n", i)
		}
		shown, cut, ok := sliceOf(t, slicedFile(t, src), EntryRoute{Method: "GET", Path: "/x"}, SQLTextExcerptWholeFileLimit, slicedOperation)
		code, names, _ := strings.Cut(shown, SQLTextNotShown)
		if n == 0 {
			whole = code
		}
		if !ok || cut || code != whole || !strings.Contains(code, "    ready()") {
			t.Fatalf("%d helpers change the source: %v %v\n%s", n, ok, cut, code)
		}
		if grows := len(shown) - last; n > 0 && (grows < 0 || grows > len(", helper_000")+len(", … +1")) || len(names) > SQLTextNamesLimit+20 {
			t.Errorf("%d helpers: %d bytes more, %d bytes of names", n, grows, len(names))
		}
		if n == 140 && strings.Contains(names, "…") {
			t.Errorf("140 names do not fit: %s", names)
		}
		if n == 300 && !strings.Contains(names, ", … +") {
			t.Errorf("the others are not counted: %s", names)
		}
		last = len(shown)
	}
}

// TestSliceNames: a name is an identifier, a route or code before the first string,
// never text of a string or comment, and never long.
func TestSliceNames(t *testing.T) {
	src := "\"\"\"SAFE: a docstring\"\"\"\nimport path, json\nx.note = 'SAFE'\nx.checked = \\\n  'SAFE' # SAFE\nx." + strings.Repeat("long", 30) + " = 1\nrun(1)\n"
	f := relevantFile(t, src)
	f.Comments = SourceComments(f.Root, f.Src, true)
	shown, _, ok := sliceOf(t, f, EntryRoute{}, SQLTextExcerptWholeFileLimit, "run(1)")
	if want := "run(1)\n" + SQLTextNotShown + "path, json, x.note =, x.checked = \\, x." + strings.Repeat("long", 14) + "lo]\n"; !ok || shown != want {
		t.Errorf("got  %q\nwant %q", shown, want)
	}
}

// TestSliceNamesCounted: a name that stands for several statements has their number, and
// a name that does not fit counts each of them. Synthetic.
func TestSliceNamesCounted(t *testing.T) {
	f := relevantFile(t, "run(1)\na = 1\nuse('x')\na = 2\nb = 1\nuse('y')\nuse('z')\n").Indexed()
	blocks := f.blocks("a.py", []sourceLines{{0, len("run(1)")}})
	const all = "a ×2, use( ×3, b, "
	for limit, want := range map[int]string{
		len(all):      "a ×2, use( ×3, b]",
		len(all) - 1:  "a ×2, use( ×3, … +1]",
		len("a ×2, "): "a ×2, … +4]",
		0:             "… +6]",
	} {
		if line, ok := f.notShown("a.py", blocks, nil, limit); !ok || line.ModelText != SQLTextNotShown+want {
			t.Errorf("%d: got %q, want %q", limit, line.ModelText, want)
		}
	}
}
