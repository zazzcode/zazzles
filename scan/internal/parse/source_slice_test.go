package parse

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// relevantPadding is source of at least size bytes: functions that nothing reads.
func relevantPadding(size int) string {
	var b strings.Builder
	for i := 0; b.Len() < size; i++ {
		fmt.Fprintf(&b, "\ndef padding_%d():\n    return '%s'\n", i, strings.Repeat("x", 1000))
	}
	return b.String()
}

func sentOf(blocks []analysis.Evidence) string {
	out := ""
	for _, b := range blocks {
		out += sentText(b) + "\n"
	}
	return out
}

// sliceOf slices a file for the last occurrence of each place. A place is needed
// unless it begins with "~", and it mounts the router when it begins with "^".
func sliceOf(t *testing.T, f SourceFile, entry EntryRoute, limit int, places ...string) (shown string, cut, ok bool) {
	t.Helper()
	var at []sourcePlace
	for _, text := range places {
		text, extra := strings.CutPrefix(text, "~")
		text, mount := strings.CutPrefix(text, "^")
		from := strings.LastIndex(string(f.Src), text)
		if from < 0 {
			t.Fatalf("missing %q", text)
		}
		p := sourcePlace{span: analysis.Span{File: "a.py", StartByte: from, EndByte: from + len(text)}, rank: min(len(at), 1)}
		if extra {
			p.rank = 2
		}
		if mount {
			p.rank, p.kind = 2, "router_mount"
		}
		at = append(at, p)
	}
	f = f.Indexed().opened(at)
	blocks, cut, ok := f.slice("a.py", at, entry, limit)
	size := sentBytes(blocks)
	if line, some := f.notShown("a.py", blocks, nil, SQLTextNamesLimit); ok && some {
		blocks = append(blocks, line)
	}
	end := -1
	for _, b := range blocks {
		if b.Text != string(f.Src[b.Span.StartByte:b.Span.EndByte]) || b.Span.StartLine != 1+strings.Count(string(f.Src[:b.Span.StartByte]), "\n") {
			t.Errorf("block %+v is not its source: %q", b.Span, sentText(b))
		}
		if !strings.HasPrefix(b.ModelText, SQLTextNotShown) {
			if b.Span.StartByte <= end {
				t.Errorf("block %+v overlaps the one before", b.Span)
			}
			end = b.Span.EndByte
		}
	}
	if ok && size > limit {
		t.Errorf("%d bytes, over the limit of %d", size, limit)
	}
	return sentOf(blocks), cut, ok
}

func checkSlice(t *testing.T, shown string, want, not []string) {
	t.Helper()
	for _, text := range want {
		if !strings.Contains(shown, text) {
			t.Errorf("not shown: %q in\n%s", text, shown)
		}
	}
	for _, text := range not {
		if strings.Contains(shown, text) {
			t.Errorf("shown: %q in\n%s", text, shown)
		}
	}
}

// slicedSource has a statement for each reason to send one or not.
const slicedSource = `import sqlite3
# a note
ALLOWED = set()
ALLOWED.add("name")
db = None
SETTINGS = {
    'depth': 1,
}

def unused():
    return helper_of_unused()

def helper_of_unused():
    return 1

def clean(value):
    # a note inside
    return shape(value)

def shape(value):
    return value.strip()

def make(
    first,
):
    app.before(check)
    app.use(db)

def check():
    return 'checked'

@hook
def before():
    ready()

def ready():
    return 'ready'

class Repo:
    limit = 3
    def other(self):
        return db.total
    def another(self):
        return 2

@route("/other")
def other_entry():
    return db.execute("SELECT 2")

@route("/<name>")
def wide_entry():
    # a note in an entry
    return widen(1)

def widen(value):
    return value + 1

def entry(value):
    return db.execute("SELECT 1" + clean(value))
`

const slicedOperation = "db.execute(\"SELECT 1\""

func slicedFile(t *testing.T, src string) SourceFile {
	t.Helper()
	f := relevantFile(t, src)
	f.Comments = SourceComments(f.Root, f.Src, true)
	for _, path := range []string{"/other", "/<name>"} {
		at := strings.Index(src, "@route(\""+path)
		f.Entries = append(f.Entries, EntryStatement{at, at + strings.Index(src[at:], "\n\ndef "), EntryRoute{Method: "GET", Path: path}})
		if next := strings.Index(src[at+1:], "\n\n@route"); path == "/other" && next >= 0 {
			f.Entries[0].To = at + 1 + next
		}
	}
	return f
}

// TestSliceOfAFile: what is sent and what is named, for a small file and for a large
// one.
func TestSliceOfAFile(t *testing.T) {
	entry := EntryRoute{Method: "GET", Path: "/x"}
	small, cut, ok := sliceOf(t, slicedFile(t, slicedSource), entry, SQLTextExcerptWholeFileLimit, slicedOperation)
	if !ok || cut {
		t.Fatalf("no whole slice: %v %v", ok, cut)
	}
	// The table of these tests does not know the members of a class (Reads).
	const names = SQLTextNotShown + "sqlite3, SETTINGS, unused, helper_of_unused, make, check, Repo, limit, other, another, other_entry"
	checkSlice(t, small, []string{
		// Whole: the place, what it reads, what runs, and the entry that may run.
		"def entry(value):\n    return db.execute(\"SELECT 1\" + clean(value))", "db = None", "def clean(value):\n", "    return shape(value)\n\ndef shape(value):\n    return value.strip()",
		"ALLOWED = set()\nALLOWED.add(\"name\")", "@hook\ndef before():\n    ready()\n\ndef ready():\n    return 'ready'",
		"@route(\"/<name>\")\ndef wide_entry():\n", "    return widen(1)\n\ndef widen(value):\n    return value + 1",
		names + "]\n"},
		[]string{"import sqlite3", "'depth'", "def unused", "SELECT 2", "a note", "'checked'", "def make", "class Repo", "/other"})
	large, cut, ok := sliceOf(t, slicedFile(t, slicedSource+relevantPadding(3*SQLTextExcerptWholeFileLimit)), entry, SQLTextExcerptWholeFileLimit, slicedOperation)
	padding := ""
	for i := range strings.Count(relevantPadding(3*SQLTextExcerptWholeFileLimit), "def ") {
		padding += fmt.Sprintf(", padding_%d", i)
	}
	if !ok || cut || strings.Replace(large, padding, "", 1) != small {
		t.Errorf("the size of the file decides: %v %v\n%s", ok, cut, large)
	}
	// A record with no known route can share its request with every entry.
	unknown, _, _ := sliceOf(t, slicedFile(t, slicedSource), EntryRoute{}, SQLTextExcerptWholeFileLimit, slicedOperation)
	checkSlice(t, unknown, []string{"SELECT 2", "return widen(1)"}, nil)
	// Two places: the statement of each is whole.
	both, _, _ := sliceOf(t, slicedFile(t, slicedSource), entry, SQLTextExcerptWholeFileLimit, slicedOperation, "helper_of_unused()\n")
	checkSlice(t, both, []string{"return helper_of_unused()", "SELECT 1", SQLTextNotShown + "sqlite3, SETTINGS, make, check, Repo, limit, other, another, other_entry]\n"}, nil)
	// No selection.
	if _, _, ok := sliceOf(t, slicedFile(t, slicedSource+"def broken(:\n"), entry, SQLTextExcerptWholeFileLimit, slicedOperation); ok {
		t.Error("a selection of a file with a syntax error")
	}
	if _, _, ok := sliceOf(t, slicedFile(t, slicedSource), entry, SQLTextExcerptWholeFileLimit, slicedOperation, "# a note\n"); ok {
		t.Error("a selection without the statement of a place")
	}
}

// TestSliceBudget: what a limit leaves out first: from the end of the order in which each
// statement is followed by what it reads. Each step is named.
func TestSliceBudget(t *testing.T) {
	entry := EntryRoute{Method: "GET", Path: "/x"}
	src := slicedSource // with a body of 500 bytes in the functions that a step cuts
	for _, line := range []string{"    # a note in an entry\n", "    ready()\n", "    # a note inside\n", "    return value.strip()\n", "    return value + 1\n"} {
		src = strings.Replace(src, line, line+"    '"+strings.Repeat("x", 500)+"'\n", 1)
	}
	seen := map[string]bool{}
	for limit := 5000; limit > 0; limit -= 5 {
		shown, cut, ok := sliceOf(t, slicedFile(t, src), entry, limit, slicedOperation, "~def shape")
		if !ok {
			if limit > 1500 {
				t.Errorf("no selection at %d bytes", limit)
			}
			break
		}
		if !strings.Contains(shown, "SELECT 1") || strings.Contains(shown, "a note") {
			t.Fatalf("at %d:\n%s", limit, shown)
		}
		_, names, _ := strings.Cut(shown, SQLTextNotShown)
		state := ""
		for _, part := range []struct{ name, text, label string }{
			{"widen", "    return value + 1", "widen"}, {"entry", "return widen(1)", "wide_entry"}, {"ready", "return 'ready'", "ready"},
			{"hook", "    ready()", "before"}, {"clean", "    return shape(value)", "clean"}, {"shape", "return value.strip()", "shape"}} {
			whole := strings.Contains(shown, part.text)
			if whole {
				state += part.name + " "
			}
			if named := strings.Contains(names, part.label+",") || strings.Contains(names, part.label+"]"); named == whole {
				t.Errorf("at %d %s is whole %v and named %v:\n%s", limit, part.name, whole, named, names)
			}
		}
		seen[state] = true
		if cut == strings.Contains(state, "widen") {
			t.Errorf("at %d cut is %v: %s", limit, cut, state)
		}
	}
	for _, want := range []string{"widen entry ready hook clean shape ", "entry ready hook clean shape ", "ready hook clean shape ", "hook clean shape ", "clean shape ", "clean ", ""} {
		if !seen[want] {
			t.Errorf("no limit leaves %q in %v", want, seen)
		}
	}
	// A needed statement is never cut, however small the limit.
	if _, cut, ok := sliceOf(t, slicedFile(t, src), entry, 100, slicedOperation, "def make("); ok || !cut {
		t.Errorf("needed statements in 100 bytes: %v %v", ok, cut)
	}
}
