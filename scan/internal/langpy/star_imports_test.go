package langpy

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// starRecords scans a project and returns the commands that its routes run: the path, the mark
// in the command, and ? when the entry has the limit of an uncertain import. It also checks the
// one rule: what the scan gives without following a star is still there, apart from an entry
// without a handler. Its path has one with a handler then.
func starRecords(t *testing.T, files map[string]string) (string, *analysis.AnalysisReport) {
	t.Helper()
	root := pythonFixture(t, files)
	scan := func(off bool) *analysis.AnalysisReport {
		followStarsOff = off
		defer func() { followStarsOff = false }()
		r, err := Analyze(root, "")
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	before, after := scan(true), scan(false)
	uncertain, routes, handled := map[string]bool{}, map[string]string{}, map[string]bool{}
	for _, e := range after.Entries {
		uncertain[e.ID] = slices.ContainsFunc(e.Gaps, uncertainImport)
		if e.HTTP != nil {
			routes[e.ID] = strings.TrimPrefix(strings.TrimPrefix(e.HTTP.Method+" ", "ALL "), "GET ") + e.HTTP.Path
			if !slices.ContainsFunc(e.Gaps, unhandled) {
				handled[strings.Trim(e.HTTP.Path, "/")] = true
			}
		}
	}
	now := map[string]int{}
	add := func(v any, n int) {
		text, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if now[string(text)] += n; now[string(text)] < 0 {
			t.Errorf("gone with the stars on: %.300s", text)
		}
	}
	for _, u := range after.Uses {
		add(u, 1)
	}
	for _, e := range after.Entries {
		add(e, 1)
	}
	for _, u := range before.Uses {
		if !uncertain[u.EntryID] {
			add(u, -1)
		}
	}
	for _, e := range before.Entries {
		if !uncertain[e.ID] && !(slices.ContainsFunc(e.Gaps, unhandled) && handled[strings.Trim(e.HTTP.Path, "/")]) {
			add(e, -1)
		}
	}
	var out []string
	for _, u := range after.Uses {
		_, mark, found := strings.Cut(u.Sink.Text, "os.system('")
		if path := routes[u.EntryID]; found && path != "" {
			if uncertain[u.EntryID] {
				path += "?"
			}
			out = append(out, path+" "+mark[:strings.IndexByte(mark, '\'')])
		}
	}
	slices.Sort(out)
	return strings.Join(out, "; "), after
}

func unhandled(g analysis.Gap) bool { return g.Kind == "unresolved_handler" }

// runs gives a function that runs a command with its mark.
func runs(name, mark string) string {
	return "import os\ndef " + name + "(value):\n    os.system('" + mark + "' + str(value))\n"
}

func TestStarOfACalledFunction(t *testing.T) {
	const call, fallback = methodRoute + "    go(word)\n", "try:\n    from %s import *\nexcept ImportError:\n    from %s import *\n"
	const store = "import os\nclass Store:\n    def run(self, value):\n        os.system('c' + value)\n"
	a, b := runs("go", "a"), runs("go", "b")
	for _, tt := range []struct {
		name, app, want string
		files           map[string]string
	}{
		{"one star", "from a import *\n" + call, "/r a", nil},
		{"star in a branch", "if fast:\n    from a import *\n" + call, "/r a", nil},
		{"through a package", "from lib import *\n" + call, "/r c", map[string]string{"lib/__init__.py": "from .c import *\n", "lib/c.py": runs("go", "c")}},
		{"by name from a file with a star", "from lib import go\n" + call, "/r c", map[string]string{"lib.py": "from c import *\n", "c.py": runs("go", "c")}},
		{"through a module", "import lib\n" + methodRoute + "    lib.go(word)\n", "/r c", map[string]string{"lib.py": "from c import *\n", "c.py": runs("go", "c")}},
		{"in a listed name", "from c import *\n" + call, "/r c", map[string]string{"c.py": runs("go", "c") + "__all__ = ('other', 'go')\n"}},
		{"not in the listed names", "from c import *\n" + call, "", map[string]string{"c.py": runs("go", "c") + "__all__ = ['other']\n"}},
		{"empty list of names", "from c import *\n" + call, "", map[string]string{"c.py": runs("go", "c") + "__all__ = []\n"}},
		{"list that grows", "from c import *\n" + call, "/r? c", map[string]string{"c.py": runs("go", "c") + "__all__ = ['other']\n__all__ += ['go']\n"}},
		{"list from another file", "from c import *\n" + call, "/r? c", map[string]string{"c.py": "import names\n" + runs("go", "c") + "__all__ = names.all\n"}},
		{"list that a method changes", "from c import *\n" + call, "/r? c", map[string]string{"c.py": runs("go", "c") + "__all__ = []\n__all__.append('go')\n"}},
		{"list that an index changes", "from c import *\n" + call, "/r? c", map[string]string{"c.py": runs("go", "c") + "__all__ = ['x']\n__all__[0] = 'go'\n"}},
		{"list with an escape in a text", "from c import *\n" + call, "/r? c", map[string]string{"c.py": runs("go", "c") + "__all__ = ['g\\x6f']\n"}},
		{"list that is imported", "from c import *\n" + call, "/r? c", map[string]string{"c.py": "from names import __all__\n" + runs("go", "c")}},
		{"list in a branch", "from c import *\n" + call, "/r? c", map[string]string{"c.py": runs("go", "c") + "if fast:\n    __all__ = ['x']\n"}},
		{"list that a method changes replaces the import by name", "from b import go\nfrom a import *\n" + call, "/r? a; /r? b", map[string]string{"a.py": a + "__all__ = []\n__all__.append('go')\n"}},
		{"listed file of a package", "from lib import *\n" + methodRoute + "    c.go(word)\n", "/r c", map[string]string{"lib/__init__.py": "__all__ = ['c']\n", "lib/c.py": runs("go", "c")}},
		{"file of a package that is not listed", "from lib import *\n" + methodRoute + "    c.go(word)\n", "/r? c", map[string]string{"lib/__init__.py": "from .c import other\n", "lib/c.py": runs("go", "c")}},
		{"file of a package replaces the import by name", "from other import c\nfrom lib import *\n" + methodRoute + "    c.go(word)\n", "/r? b; /r? c", map[string]string{"other/__init__.py": "", "other/c.py": b, "lib/__init__.py": "__all__ = ['c']\n", "lib/c.py": runs("go", "c")}},
		{"function with the name of its file", "from lib import *\n" + call, "/r c", map[string]string{"lib/__init__.py": "from .go import *\n", "lib/go.py": runs("go", "c")}},
		{"import for the types only behind a star", "from a import *\nfrom c import *\n" + call, "/r a", map[string]string{"c.py": "from typing import TYPE_CHECKING\nif TYPE_CHECKING:\n    from b import go\n"}},
		{"star for the types only behind a star", "from a import *\nfrom c import *\n" + call, "/r a", map[string]string{"c.py": "from typing import TYPE_CHECKING\nif TYPE_CHECKING:\n    from b import *\n"}},
		{"method with the name around the call", "from a import *\nclass View:\n    def go(self):\n        pass\n    @app.get('/r')\n    def get(self):\n        go(request.args['q'])\n", "/r a", nil},
		{"class by name beside a star", "from c import Store\nfrom d import *\n" + methodRoute + "    Store().run(word)\n", "/r c", map[string]string{"c.py": store, "d.py": "x = 1\n"}},
		{"class by name that the file wraps, beside a star", "from c import Store\nfrom d import *\nStore = wrap(Store)\n" + methodRoute + "    Store().run(word)\n", "", map[string]string{"c.py": store, "d.py": "x = 1\n"}},
		{"star of a file with a package and its own fallback", "from b import go\nfrom c import *\n" + call, "/r? b; /r? c", map[string]string{"c.py": "try:\n    from package import go\nexcept ImportError:\n    " + strings.ReplaceAll(strings.TrimSpace(runs("go", "c")), "\n", "\n    ") + "\n"}},
		{"package function of a star", "from b import go\nfrom c import *\n" + call, "/r? b", map[string]string{"c.py": "from textwrap import dedent as go\n"}},
		{"package function behind two stars", "from b import go\nfrom c import *\n" + call, "/r? b", map[string]string{"c.py": "from d import *\n", "d.py": "from textwrap import dedent as go\n"}},
		{"package function behind a star and an import by name", "from b import go\nfrom c import *\n" + call, "/r? b", map[string]string{"c.py": "from d import go\n", "d.py": "from textwrap import dedent as go\n"}},
		{"import by name of a file with its own function, or else one of a package", "from c import go\nfrom x import *\n" + call, "/r c", map[string]string{"x.py": "x = 1\n", "c.py": "import os\ntry:\n    def go(value):\n        os.system('c' + value)\nexcept ImportError:\n    from package import go\n"}},
		{"package function of a star, and a fallback behind the import", "from b import go\nfrom c import *\n" + call, "/r? b", map[string]string{"b.py": "import os\ntry:\n    from fast import go\nexcept ImportError:\n    def go(value):\n        os.system('b' + value)\n", "c.py": "from textwrap import dedent as go\n"}},
		{"star of the file that the import names", "from b import go\nfrom b import *\n" + call, "/r b", map[string]string{"b.py": "import os\ndef go(value):\n    os.system('b' + value)\n"}},
		{"star of the file that the import names, which can use a package", "from b import go\nfrom b import *\n" + call, "/r b", map[string]string{"b.py": "import os\ntry:\n    def go(value):\n        os.system('b' + value)\nexcept ImportError:\n    from fast import go\n"}},
		{"package function of a file, without a star on the way", "try:\n    from c import go\nexcept ImportError:\n    from b import go\nfrom x import *\n" + call, "/r b", map[string]string{"x.py": "y = 1\n", "c.py": "from textwrap import dedent as go\n"}},
		{"class of a star, or else of an import", "try:\n    from c import *\nexcept ImportError:\n    from b import Kit\n" + methodRoute + "    Kit().run(word)\n", "/r? b", map[string]string{"b.py": "import os\nclass Kit:\n    def run(self, value):\n        os.system('b' + value)\n", "c.py": "import os\nclass Kit:\n    def run(self, value):\n        os.system('c' + value)\n"}},
		{"base class of a star, or else of an import", "try:\n    from c import *\nexcept ImportError:\n    from b import Kit\nclass One(Kit):\n    pass\n" + methodRoute + "    One().run(word)\n", "/r? b", map[string]string{"b.py": "import os\nclass Kit:\n    def run(self, value):\n        os.system('b' + value)\n", "c.py": "import os\nclass Kit:\n    def run(self, value):\n        os.system('c' + value)\n"}},
		{"package function that a star and an import by name reach", "try:\n    from c import *\nexcept ImportError:\n    from hub import go\n" + call, "/r? b", map[string]string{"c.py": "from pk import go\n", "pk.py": "from textwrap import dedent as go\n", "hub.py": "try:\n    from pk import go\nexcept ImportError:\n    from b import go\n"}},
		{"package function of a star, before the import", "from c import *\nfrom b import go\n" + call, "/r b", map[string]string{"c.py": "from textwrap import dedent as go\n"}},
		{"listed name behind a star of a package", "from b import go\nfrom c import *\n" + call, "/r? b", map[string]string{"c.py": "from package import *\n__all__ = ['go']\n"}},
		{"listed name that no statement gives", "from b import go\nfrom c import *\n" + call, "/r? b", map[string]string{"c.py": "__all__ = ['go']\nglobals()['go'] = other\n"}},
		{"star for the types only, last", "from b import go\nfrom typing import TYPE_CHECKING\nif TYPE_CHECKING:\n    from a import *\n" + call, "/r b", nil},
		{"class of a list that grows", "from c import *\n" + methodRoute + "    Store().run(word)\n", "", map[string]string{"c.py": store + "__all__ = ['x']\n__all__ += ['Store']\n"}},
		{"class of a package, or else of a star", "try:\n    from package import Store\nexcept ImportError:\n    from c import *\n" + methodRoute + "    Store().run(word)\n", "", map[string]string{"c.py": store}},
		{"file of an imported package beside a star", "import lib\nfrom d import *\n" + methodRoute + "    lib.c.go(word)\n", "", map[string]string{"lib/__init__.py": "from .c import other\n", "lib/c.py": runs("go", "c"), "d.py": "x = 1\n"}},
		{"marked function of the file beside a star", "from d import *\n@mark\n" + strings.TrimPrefix(b, "import os\n") + call, "", map[string]string{"d.py": "x = 1\n"}},
		{"class by name that a star replaces", "from c import Store\nfrom d import *\n" + methodRoute + "    Store().run(word)\n", "/r d", map[string]string{"c.py": store, "d.py": strings.Replace(store, "'c'", "'d'", 1)}},
		{"name with a line before it", "from c import *\n" + strings.Replace(call, "go(", "_go(", 1), "", map[string]string{"c.py": runs("_go", "c")}},
		{"listed name with a line before it", "from c import *\n" + strings.Replace(call, "go(", "_go(", 1), "/r c", map[string]string{"c.py": runs("_go", "c") + "__all__ = ['_go']\n"}},

		{"two stars, the last one counts", "from b import *\nfrom a import *\n" + call, "/r a", nil},
		{"last star without the name", "from a import *\nfrom c import *\n" + call, "/r a", map[string]string{"c.py": "x = 1\n"}},
		{"stars in try and except", fmt.Sprintf(fallback, "b", "a") + call, "/r? a", nil},
		{"both stars lead to one function", fmt.Sprintf(fallback, "a", "again") + call, "/r a", map[string]string{"again.py": "from a import go\n"}},
		{"star of a package beside it", fmt.Sprintf(fallback, "package", "a") + call, "/r a", nil},
		{"star of a file with a syntax error", "from a import *\nfrom broken import *\n" + call, "/r? a", map[string]string{"broken.py": "def broken(:\n"}},

		{"star after the import by name", "from b import go\nfrom a import *\n" + call, "/r? a; /r? b", nil},
		{"star that can come after it", "from b import go\ntry:\n    from a import *\nexcept ImportError:\n    pass\n" + call, "/r? a; /r? b", nil},
		{"star before the import by name", "from a import *\nfrom b import go\n" + call, "/r b", nil},
		{"star, or else the import by name", "try:\n    from a import *\nexcept ImportError:\n    from b import go\n" + call, "/r? b", nil},
		{"star after the function of the file", b + "from a import *\n" + call, "/r? a; /r? b", nil},
		{"star before the function of the file", "from a import *\n" + b + call, "/r b", nil},
		{"star that does not have the function", b + "from c import *\n" + call, "/r b", map[string]string{"c.py": "x = 1\n"}},
		{"star for the types only", "from typing import TYPE_CHECKING\nif TYPE_CHECKING:\n    from b import *\nfrom a import *\n" + call, "/r a", nil},
		{"import of a package after the star", "from a import *\nfrom package import go\n" + call, "", nil},

		{"star of a file that imports the function back", b + "from c import *\n" + call, "/r b", map[string]string{"c.py": "from app import go\n"}},
		{"two files with a star of each other", "from c import *\n" + call, "", map[string]string{"c.py": "from d import *\n", "d.py": "from c import *\n"}},
		{"parameter with the name", "from a import *\ndef look(go, word):\n    go(word)\n" + methodRoute + "    look(other, word)\n", "", nil},
		{"name of the function around the call", "from a import *\n" + methodRoute + "    go = make()\n    go(word)\n", "", nil},
		{"name that the file gives another value", "from a import *\ngo = wrap(go)\n" + call, "", nil},
		{"function in a function", "from c import *\n" + call, "/r c; /r d", map[string]string{"c.py": "from d import more\n" + runs("go", "c") + "    more(value)\n", "d.py": runs("more", "d")}},
		{"star in the file of the function", "from c import *\n" + call, "/r c; /r d", map[string]string{"c.py": "from d import *\n" + runs("go", "c") + "    more(value)\n", "d.py": runs("more", "d")}},

		{"name that also marks a function", "from a import *\n@go\ndef other():\n    pass\n" + call, "/r a", nil},
		{"function that other code replaces", "from a import *\ndef swap():\n    global go\n    go = other\n" + call, "", nil},
		{"function that other code replaces in its file", "import lib\nlib.go = other\n" + methodRoute + "    lib.go(word)\n", "", map[string]string{"lib.py": "from c import *\n", "c.py": runs("go", "c")}},
		{"function that its own file replaces", "from c import *\n" + call, "", map[string]string{"c.py": runs("go", "c") + "def swap():\n    global go\n    go = other\n"}},
		{"target of a thread", "import threading\nfrom a import *\n" + methodRoute + "    threading.Thread(target=go, args=(word,)).start()\n", "", nil},
		{"value that only a star gives", "from c import *\nfrom b import go\n" + methodRoute + "    handler = {'x': TOOL}.get('x')\n    go(TOOL + word)\n", "/r b", map[string]string{"c.py": "TOOL = 'x'\n"}},
		{"class that the function binds itself", "from c import *\n" + methodRoute + "    Store = pick()\n    Store().run(word)\n", "", map[string]string{"c.py": store}},
		{"name that the function imports itself", "from a import *\n" + methodRoute + "    from package import go\n    go(word)\n", "", nil},
		{"name of a list expression", "from a import *\n" + methodRoute + "    [go(word) for go in others]\n", "", nil},
		{"parameter of a lambda", "from a import *\n" + methodRoute + "    (lambda go: go(word))(other)\n", "", nil},
		{"function that the file replaces in the other file", "import a\nfrom a import *\na.go = other\n" + call, "", nil},
		{"class with two definitions", "from c import *\n" + methodRoute + "    Store().run(word)\n", "", map[string]string{"c.py": store + strings.TrimPrefix(store, "import os\n")}},
		{"method of a class", "from c import *\n" + methodRoute + "    Store().run(word)\n", "/r c", map[string]string{"c.py": store}},
		{"method of an object", "from c import *\n" + methodRoute + "    store.run(word)\n", "/r c", map[string]string{"c.py": store + "store = Store()\n"}},
		{"method of a declared class", "from c import *\ndef look(store: Store, word):\n    store.run(word)\n" + methodRoute + "    look(make(), word)\n", "/r c", map[string]string{"c.py": store}},
		{"class of two stars", fmt.Sprintf(fallback, "d", "c") + methodRoute + "    Store().run(word)\n", "", map[string]string{"c.py": store, "d.py": store}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{"app.py": methodHead + tt.app, "a.py": a, "b.py": b}
			for name, text := range tt.files {
				files[name] = text
			}
			if got, _ := starRecords(t, files); got != tt.want {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

// A route gets its handler through a star, and no route stands twice.
func TestStarOfAHandler(t *testing.T) {
	const urls = "from django.urls import path\n%s\nurlpatterns = [path('i', %s), path('l', %s)]\n"
	views := runs("index", "i") + runs("login", "l")
	table := "from web import Application\nfrom views import *\ndef own(request):\n    pass\napp = Application()\n"
	for _, tt := range []struct {
		name, want string
		entries    int
		files      map[string]string
	}{
		{"import by name", "/i i; /l l", 2, map[string]string{"urls.py": fmt.Sprintf(urls, "from views import index, login", "index", "login"), "views.py": views}},
		{"star", "/i i; /l l", 2, map[string]string{"urls.py": fmt.Sprintf(urls, "from views import *", "index", "login"), "views.py": views}},
		{"star through a package", "/i i; /l l", 2, map[string]string{"urls.py": fmt.Sprintf(urls, "from views import *", "index", "login"), "views/__init__.py": "from .main import *\n", "views/main.py": views}},
		{"module with a star", "/i i; /l l", 2, map[string]string{"urls.py": fmt.Sprintf(urls, "import views", "views.index", "views.login"), "views/__init__.py": "from .main import *\n", "views/main.py": views}},
		{"one listed name", "/i i", 2, map[string]string{"urls.py": fmt.Sprintf(urls, "from views import *", "index", "login"), "views.py": views + "__all__ = ['index']\n"}},
		{"marked handler", "/i i; /l l", 2, map[string]string{"urls.py": fmt.Sprintf(urls, "from views import *", "guard(index)", "login"), "views.py": views}},
		{"class", "/i a; POST /i b", 3, map[string]string{"urls.py": fmt.Sprintf(urls, "from views import *", "View.as_view()", "other"),
			"views.py": "import os\nclass View(Base):\n    def get(self, request):\n        os.system('a' + request.GET['q'])\n    def post(self, request):\n        os.system('b' + request.GET['q'])\n"}},
		{"calls without a known form", "/i i; POST /l l", 2, map[string]string{"app.py": table + "app.add_get('/i', index)\napp.add_post('/l', login)\n", "views.py": views}},
		{"beside a handler of the file", "/i i", 2, map[string]string{"app.py": table + "app.add_get('/o', own)\napp.add_get('/i', index)\n", "views.py": views}},
		{"two methods", "/i i; POST /i i", 2, map[string]string{"app.py": table + "app.add_get('/i', index)\napp.add_post('/i', index)\n", "views.py": views}},
		{"handler after the star", "/i o", 1, map[string]string{"app.py": "from web import Application\nfrom views import *\n" + runs("index", "o") + "app = Application()\napp.add_get('/i', index)\n", "views.py": views}},
		{"handler by name that a star replaces", "/i? o", 1, map[string]string{"app.py": "from web import Application\nfrom own import index\nfrom views import *\napp = Application()\napp.add_get('/i', index)\n", "own.py": runs("index", "o"), "views.py": views}},
		{"handler of a known framework that a star replaces", "/i? o; POST /i? o", 2, map[string]string{"urls.py": "import os\nfrom django.urls import path\ndef index(request):\n    os.system('o' + request.GET['a'])\nfrom views import *\nurlpatterns = [path('i', index)]\n", "views.py": views}},
		{"handler by name that a star gives too", "/i o", 1, map[string]string{"app.py": "from web import Application\nfrom own import index\nfrom views import *\napp = Application()\napp.add_get('/i', index)\n", "own.py": runs("index", "o"), "views.py": "from own import index\n"}},
		{"handler in a file of an imported package beside a star", "", 1, map[string]string{"urls.py": "from django.urls import path\nimport lib\nfrom d import *\nurlpatterns = [path('i', lib.c.index)]\n", "lib/__init__.py": "from .c import other\n", "lib/c.py": views, "d.py": "x = 1\n"}},
		{"one handler twice on a path", "/i i", 1, map[string]string{"urls.py": "from django.urls import path\nfrom views import *\nurlpatterns = [path('i', index), path('i/', index)]\n", "views.py": views}},
		{"file of a package", "/i i; /l l", 2, map[string]string{"urls.py": fmt.Sprintf(urls, "from views import *", "main.index", "main.login"), "views/__init__.py": "__all__ = ['main']\n", "views/main.py": views}},
		{"row of a list", "/i i", 1, map[string]string{"app.py": table + "routes = [('/i', index)]\n", "views.py": views}},
		{"handler that a star replaces", "/i? o", 1, map[string]string{"app.py": "from web import Application\n" + runs("index", "o") + "from views import *\napp = Application()\napp.add_get('/i', index)\n", "views.py": views}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, r := starRecords(t, tt.files)
			entries := 0
			for _, e := range r.Entries {
				if e.HTTP != nil {
					entries++
				}
			}
			if got != tt.want || entries != tt.entries {
				t.Errorf("got  %q with %d routes\nwant %q with %d", got, entries, tt.want, tt.entries)
			}
		})
	}
}

// A route that gets its handler through a star has the same records as with an import by name:
// pages with their scripts, stored values, checked inputs and the function that is shown.
func TestStarHandlersReadLikeNamedOnes(t *testing.T) {
	views := `import sqlite3
from django.shortcuts import render
def show(request, ident):
    return render(request, 'show.html', {'name': request.GET['name']})
def save(request):
    cur = sqlite3.connect('x.db').cursor()
    cur.execute('INSERT INTO notes (text) VALUES (?)', (request.GET['text'],))
def plain(request):
    return render(request, 'plain.html', {})
def notes(request):
    cur = sqlite3.connect('x.db').cursor()
    cur.execute('SELECT * FROM notes WHERE id = ?', (1,))
    note = cur.fetchone()
    return render(request, 'note.html', {'note': note})
`
	digest := regexp.MustCompile(`[0-9a-f]{64}`)
	scan := func(line, entry string) (out []string, kinds map[string]bool) {
		root := pythonFixture(t, map[string]string{"views.py": views, "templates/show.html": "<div id=\"a\">{{ name|safe }}</div>\n",
			"templates/plain.html": "<script>\nfunction draw(e){document.body.innerHTML=e.data;}\nwindow.addEventListener('message',draw);\n</script>\n",
			"templates/note.html":  "<p>{{ note.text|safe }}</p>",
			"urls.py":              "from django.urls import path\n" + line + "\nurlpatterns = [path('show/<ident>', show), path('save', save), path('plain', plain), path('notes', notes)]\n"})
		r, err := Analyze(root, entry)
		if err != nil {
			t.Fatal(err)
		}
		routes := map[string]bool{}
		kinds = map[string]bool{}
		for _, e := range r.Entries {
			routes[e.ID] = e.HTTP != nil
		}
		for _, u := range r.Uses {
			if routes[u.EntryID] || strings.Contains(u.Sink.Text, "innerHTML") {
				text, err := json.Marshal(u)
				if err != nil {
					t.Fatal(err)
				}
				out = append(out, digest.ReplaceAllString(string(text), "*"))
				kinds[u.Kind] = true
				kinds["stored"] = kinds["stored"] || u.XSS != nil && len(u.XSS.RelatedEntries) > 0
				kinds["script"] = kinds["script"] || strings.Contains(u.Sink.Text, "innerHTML")
			}
		}
		for _, g := range r.Gaps {
			if g.Kind == "python_registration_unresolved" {
				out = append(out, "not read: "+g.Detail)
			}
		}
		slices.Sort(out)
		return out, kinds
	}
	for _, entry := range []string{"", "urls.py"} { // the second reads the entries of one file only
		named, kinds := scan("from views import show, save, notes, plain", entry)
		star, _ := scan("from views import *  # the others         ", entry)
		if !kinds["stored"] || !kinds["script"] || !slices.Equal(named, star) {
			t.Errorf("%v: %d records by name, %d by star", kinds, len(named), len(star))
			for i := range min(len(named), len(star)) {
				if named[i] != star[i] {
					t.Errorf("by name %s\nby star %s", named[i], star[i])
					break
				}
			}
		}
	}
}

// A route has the limit of an uncertain import when an import * can put other code in the place
// of its handler, however the registration names it.
func TestStarThatCanReplaceAHandler(t *testing.T) {
	const own, list, last = "def index(request):\n    os.system('o' + request.GET['a'])\n", "urlpatterns = [path('i', index)]\n", "from views import *\n"
	in := func(text string) string {
		return "    " + strings.ReplaceAll(strings.TrimSpace(text), "\n", "\n    ") + "\n"
	}
	for _, tt := range []struct {
		name, app string
		doubt     bool
		files     map[string]string
	}{
		{"star last", own + last + list, true, nil},
		{"star first", last + own + list, false, nil},
		{"star, or else the function", "try:\n    from views import *\nexcept ImportError:\n" + in(own) + list, true, nil},
		{"function in a branch after the star", last + "if fast:\n" + in(own) + list, true, nil},
		{"two stars of which one leads back", own + "try:\n    from views import *\nexcept ImportError:\n    from again import *\n" + list, true, map[string]string{"again.py": "from urls import index\n"}},
		{"star that leads back", own + last + list, false, map[string]string{"views.py": "from urls import index\n"}},
		{"star without the name", own + last + list, false, map[string]string{"views.py": "x = 1\n"}},
		{"name of a tuple", own + last + list, true, map[string]string{"views.py": "index, x = other, 1\n"}},
		{"name of a loop", own + last + list, true, map[string]string{"views.py": "for index in others:\n    pass\n"}},
		{"handler of a package", own + last + list, true, map[string]string{"views.py": "from package.views import index\n"}},
		{"file of a package", own + last + list, true, map[string]string{"views/__init__.py": "__all__ = ['index']\n", "views/index.py": "x = 1\n"}},
		{"table of rows", own + last + "rows = [('i', index)]\nurlpatterns = [path(p, h) for p, h in rows]\n", true, nil},
		{"star in the file of the handler", "import own\nurlpatterns = [path('i', own.index)]\n", true, map[string]string{"own.py": "import os\n" + own + last}},
		{"star in the file between", "from hub import index\n" + list, true, map[string]string{"own.py": "import os\n" + own, "hub.py": "from own import index\n" + last}},
		{"star in the file between that is replaced", "from hub import index\n" + list, false, map[string]string{"own.py": "import os\n" + own, "hub.py": last + "from own import index\n"}},
		{"function around the handler", own + "def mark(f):\n    return f\n" + last + "urlpatterns = [path('i', mark(index))]\n", true, map[string]string{"views.py": "def mark(f):\n    return f\n"}},
		{"package function around the handler", own + "from package import mark\n" + last + "urlpatterns = [path('i', mark(index))]\n", false, map[string]string{"views.py": "from package import mark\n"}},
		{"word after a dot", own + "import conf\ndef mode():\n    pass\n" + last + "urlpatterns = [path('i', index, {'k': conf.mode})]\n", false, map[string]string{"views.py": "def mode():\n    pass\n"}},
		{"name of the function around", own + "def mode():\n    pass\n" + last + "def routes(mode):\n    return [path('i', index, {'k': mode})]\n", false, map[string]string{"views.py": "def mode():\n    pass\n"}},
		{"handler in a function", "def make():\n" + in(own) + "    return [path('i', index)]\n" + last, false, map[string]string{"views.py": "def make():\n    pass\n"}},
		{"two imports by name beside a star", "try:\n    from own import index\nexcept ImportError:\n    from again import index\nfrom views import *\n" + list, false, map[string]string{"own.py": "import os\n" + own, "again.py": "import os\n" + own, "views.py": "x = 1\n"}},
		{"decorator", "from flask import Flask, request\napp = Flask(__name__)\n@app.get('/i')\ndef index():\n    os.system('o' + request.args['a'])\n" + last, false, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{"urls.py": "import os\nfrom django.urls import path\n" + tt.app}
			if tt.files["views.py"] == "" && tt.files["views/__init__.py"] == "" {
				files["views.py"] = runs("index", "i")
			}
			for name, text := range tt.files {
				files[name] = text
			}
			_, r := starRecords(t, files)
			routes := 0
			for _, e := range r.Entries {
				if e.HTTP != nil {
					routes++
					if slices.ContainsFunc(e.Gaps, uncertainImport) != tt.doubt {
						t.Errorf("%s: gaps %v, want the limit %t", e.Name, e.Gaps, tt.doubt)
					}
				}
			}
			if routes == 0 {
				t.Error("no route")
			}
		})
	}
}

// A function that the file imports from a package keeps today's reading beside an import *.
func TestStarBesideAPackageFunction(t *testing.T) {
	_, r := starRecords(t, map[string]string{"app.py": "from flask import Flask, request\nfrom html import escape\nfrom views import *\napp = Flask(__name__)\n@app.route('/i')\ndef index():\n    return '<b>' + escape(request.args['q']) + '</b>'\n",
		"views.py": "from markupsafe import escape\n"})
	for _, e := range r.Entries {
		if slices.ContainsFunc(e.Gaps, uncertainImport) {
			t.Errorf("%s: gaps %v", e.Name, e.Gaps)
		}
	}
}

// The methods of a class can come from a base class, which an import * can replace.
func TestStarOfABaseClass(t *testing.T) {
	const app = "import falcon\nfrom good import Base\n%s\nclass Home(Base):\n    def on_get(self, req, resp):\n        resp.content_type = 'text/html'\n        resp.text = '<i>' + self.clean(req.get_param('q')) + '</i>'\napp = falcon.App()\napp.add_route('/h', Home())\n"
	const good, bad = "from html import escape\nclass Base:\n    def clean(self, s):\n        return escape(s)\n", "class Base:\n    def clean(self, s):\n        return s\n"
	const view = "from flask import Flask, request\nfrom flask.views import MethodView\nfrom good import Base\nfrom bad import *\napp = Flask(__name__)\nclass Home(Base, MethodView):\n    def get(self):\n        return '<i>' + self.clean(request.args['q']) + '</i>'\n"
	for _, tt := range []struct {
		name  string
		files map[string]string
		doubt bool
	}{
		{"star last", map[string]string{"app.py": fmt.Sprintf(app, "from bad import *")}, true},
		{"star without the class", map[string]string{"app.py": fmt.Sprintf(app, "from bad import *"), "bad.py": "x = 1\n"}, false},
		{"class between", map[string]string{"app.py": strings.Replace(fmt.Sprintf(app, "from bad import *\nclass Mid(Base):\n    pass"), "Home(Base)", "Home(Mid)", 1)}, true},
		{"class of a package", map[string]string{"app.py": fmt.Sprintf(app, "from bad import *"), "bad.py": "from package import Base\n"}, true},
		{"object in a variable", map[string]string{"app.py": strings.Replace(fmt.Sprintf(app, "from bad import *"), "app.add_route('/h', Home())", "home = Home()\napp.add_route('/h', home)", 1)}, true},
		{"class in a variable", map[string]string{"app.py": strings.Replace(fmt.Sprintf(app, "from bad import *"), "app.add_route('/h', Home())", "Page = Home\nhome = Page()\napp.add_route('/h', home)", 1)}, true},
		{"object of a function", map[string]string{"app.py": strings.Replace(fmt.Sprintf(app, "from bad import *"), "app.add_route('/h', Home())", "def make():\n    return Home()\nhome = make()\napp.add_route('/h', home)", 1)}, true},
		{"object in a table", map[string]string{"app.py": strings.Replace(fmt.Sprintf(app, "from bad import *"), "app.add_route('/h', Home())", "for path, home in [('/h', Home())]:\n    app.add_route(path, home)", 1)}, true},
		{"base class in a variable", map[string]string{"app.py": strings.Replace(fmt.Sprintf(app, "from bad import *\nKit = Base"), "Home(Base)", "Home(Kit)", 1)}, true},
		{"base class of a function", map[string]string{"app.py": strings.Replace(fmt.Sprintf(app, "from bad import *\ndef mark(c):\n    return c"), "Home(Base)", "Home(mark(Base))", 1)}, true},
		{"own base class before the star", map[string]string{"app.py": strings.Replace(fmt.Sprintf(app, "from bad import *"), "from good import Base", "from html import escape\nclass Base:\n    def clean(self, s):\n        return escape(s)", 1)}, true},
		{"class of a function that a star replaces", map[string]string{"app.py": strings.Replace(fmt.Sprintf(app, "def make():\n    return Home()\nfrom bad import *"), "app.add_route('/h', Home())", "home = make()\napp.add_route('/h', home)", 1), "bad.py": "def make():\n    return other\n"}, true},
		{"object of a class that a star replaces, with an inherited handler", map[string]string{"app.py": strings.Replace(strings.Replace(fmt.Sprintf(app, ""), "Home(Base)", "Mid(Base)", 1), "app.add_route('/h', Home())", "class Home(Mid):\n    pass\nfrom bad import *\nhome = Home()\napp.add_route('/h', home)", 1), "bad.py": "class Home:\n    pass\n"}, true},
		{"class in a function with the name of another one", map[string]string{"app.py": "import falcon\nfrom good import Base\nfrom bad import *\ndef make():\n    class Home(Base):\n        def on_get(self, req, resp):\n            resp.text = self.clean(req.get_param('q'))\n    return Home()\napp = falcon.App()\nhome = make()\napp.add_route('/h', home)\n", "bad.py": "class Home:\n    pass\n"}, false},
		{"handler of a function that a star replaces", map[string]string{"app.py": "import os\nfrom aiohttp import web\ndef make():\n    async def index(request):\n        os.system('i' + request.query['a'])\n    return index\nfrom bad import *\napp = web.Application()\nindex = make()\napp.add_routes([web.get('/h', index)])\n", "bad.py": "def make():\n    return other\n"}, true},
		{"own class with the name of another one", map[string]string{"app.py": strings.Replace(fmt.Sprintf(app, "from bad import *"), "app.add_route('/h', Home())", "home = Home()\napp.add_route('/h', home)", 1), "bad.py": "class Home:\n    pass\n"}, false},
		{"view of a call", map[string]string{"app.py": view + "app.add_url_rule('/h', view_func=Home.as_view('h'))\n"}, true},
		{"view of a decorator", map[string]string{"app.py": view + "@app.route('/h')\nclass Page(Home):\n    pass\n"}, true},
		{"method that no route calls", map[string]string{"app.py": "import os\nfrom good import Base\nfrom bad import *\nclass Home(Base):\n    def on_get(self, word):\n        os.system(self.clean(word))\n"}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{"good.py": good, "bad.py": bad}
			for name, text := range tt.files {
				files[name] = text
			}
			_, r := starRecords(t, files)
			found := 0
			for _, e := range r.Entries {
				if e.HTTP == nil && !strings.Contains(e.Name, "Home") {
					continue
				}
				found++
				if n := len(slices.DeleteFunc(slices.Clone(e.Gaps), func(g analysis.Gap) bool { return !uncertainImport(g) })); e.HTTP != nil && n > 1 {
					t.Errorf("%s: %d gaps for one name", e.Name, n)
				}
				if slices.ContainsFunc(e.Gaps, uncertainImport) != tt.doubt {
					t.Errorf("%s: gaps %v, want the limit %t", e.Name, e.Gaps, tt.doubt)
				}
			}
			if found == 0 {
				t.Error("no entry")
			}
		})
	}
}

// A call without a readable handler is a route when the same object registers another one,
// also when only an import * gives the handler of that one. A second call for one route is none.
func TestStarOfARouteBesideAPackageHandler(t *testing.T) {
	_, r := starRecords(t, map[string]string{"app.py": "from kit import App, thing\nfrom views import *\nsrv = App()\nsrv.add_route('/a', index)\nsrv.add_route('/b', thing)\nsrv.add_route('/a', index)\n", "views.py": runs("index", "i")})
	var got []string
	for _, e := range r.Entries {
		if e.HTTP != nil {
			got = append(got, fmt.Sprintf("%s %t", e.HTTP.Path, slices.ContainsFunc(e.Gaps, unhandled)))
		}
	}
	slices.Sort(got)
	if want := []string{"/a false", "/b true"}; !slices.Equal(got, want) {
		t.Errorf("routes %v, want %v", got, want)
	}
}

// A class can take a method that a table names from a package. That method keeps its entry.
func TestStarOfAClassWithAMethodOfAPackage(t *testing.T) {
	got, r := starRecords(t, map[string]string{"urls.py": "from django.urls import path\nfrom views import *\nurlpatterns = [path('i', Items.as_view({'get': 'list', 'post': 'create'}))]\n",
		"views.py": "import os\nclass Items(Base):\n    def create(self, request):\n        os.system('c' + request.GET['a'])\n"})
	var open []string
	for _, e := range r.Entries {
		if e.HTTP != nil && slices.ContainsFunc(e.Gaps, unhandled) {
			open = append(open, e.HTTP.Method)
		}
	}
	if got != "POST /i c" || !slices.Equal(open, []string{"GET"}) {
		t.Errorf("records %q, open %v", got, open)
	}
}

// A check of the user finds the operation of a route that a star gives.
func TestStarOfAHandlerWithACheck(t *testing.T) {
	root := pythonFixture(t, map[string]string{"urls.py": "from django.urls import path\nfrom views import *\nurlpatterns = [path('i', index)]\n",
		"views.py": "import sqlite3\ndef index(request):\n    sqlite3.connect('x').execute('SELECT ' + request.GET['q'])\n"})
	r, err := AnalyzeWithChecks(root, "", []analysis.Check{{ID: "c1", Kind: "sql_query", Selector: &analysis.EntrySelector{Kind: "http", Method: "ALL", Path: "/i"}, Fields: []string{"q"}, Validation: "a policy", Protection: "data only"}})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(r.Uses, func(u analysis.CandidateUse) bool { return u.Check != nil }) || gapKind(r.Gaps, "python_check_unresolved") {
		t.Errorf("the check found nothing: %v", r.Gaps)
	}
}

// Calls through a star have a limit of their own, so the others keep theirs in every order, and
// the report says when one was left out.
func TestStarCallsHaveALimitOfTheirOwn(t *testing.T) {
	const method = "import os\nclass %s:\n    @staticmethod\n    def run(value):\n        os.system('%s' + value)\n"
	files := map[string]string{"a.py": runs("go", "a") + fmt.Sprintf(method, "Shop", "s"), "store.py": fmt.Sprintf(method, "Store", "m")}
	for _, tt := range []struct{ call, imports, mark string }{
		{"go(word)", "from a import *", "a"},
		{"Shop.run(word)", "from a import *", "s"},
		{"go(word)", "from a import go\nfrom a import *", ""}, // the flow follows it already
	} {
		files["app.py"] = methodHead + tt.imports + "\nfrom store import Store\n" + methodRoute + strings.Repeat("    "+tt.call+"\n", methodCalls+1) + strings.Repeat("    Store.run(word)\n", methodCalls)
		got, r := starRecords(t, files)
		star, methods := strings.Count(got, "/r "+tt.mark), strings.Count(got, "/r m")
		if tt.mark != "" && star != methodCalls || methods != methodCalls {
			t.Errorf("%s: %d calls through the star and %d methods, want %d of each", tt.call, star, methods, methodCalls)
		}
		cut := slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool { return g.Kind == "work_limit" && strings.Contains(g.Detail, "import *") })
		if cut != (tt.mark != "") {
			t.Errorf("%s: the report says that calls were left out: %t", tt.call, cut)
		}
	}
}

// The note that a registration is not read goes away with its handler, and only then.
func TestStarOfARegistrationThatWasNotRead(t *testing.T) {
	const app = "from flask import Flask\nfrom views import *\napp = Flask(__name__)\napp.add_url_rule('/i', view_func=%s)\napp.add_get('/j', index)\n"
	for handler, want := range map[string]bool{"index": false, "View.as_view('v')": true, "other": true} {
		_, r := starRecords(t, map[string]string{"app.py": fmt.Sprintf(app, handler), "views.py": runs("index", "i") + "class View(Base):\n    pass\n"})
		if got := gapKind(r.Gaps, "python_registration_unresolved"); got != want {
			t.Errorf("%s: not read %t, want %t", handler, got, want)
		}
	}
}

// A value of the file after a star is certain, and so is a name that only a star gives, because
// the static reading does not follow it.
func TestStarOfAStaticName(t *testing.T) {
	for text, want := range map[string]bool{"from a import *\nTOOL = 'x'\n": true, "from a import *\n": true, "from b import TOOL\nfrom a import *\n": false} {
		set := orderedPythonSet(t, map[string]string{"a.py": "TOOL = 'a'\n", "b.py": "TOOL = 'b'\n", "app.py": text}, false)
		if got := set.certain(set.modules["app.py"], "TOOL"); got != want {
			t.Errorf("%q: certain %t", text, got)
		}
	}
}

// A name leads through at most 64 places, and the report says so. Files that all import each
// other with a star take no time that grows with the number of ways through them.
func TestStarOnHostileInput(t *testing.T) {
	chain := map[string]string{"app.py": methodHead + "from m0 import *\n" + methodRoute + "    go(word)\n", "m80.py": runs("go", "a")}
	for i := range 80 {
		chain[fmt.Sprintf("m%d.py", i)] = fmt.Sprintf("from m%d import *\n", i+1)
	}
	got, r := starRecords(t, chain)
	if got != "" || !slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool { return strings.Contains(g.Detail, "more than 64 places") }) {
		t.Errorf("a chain of 80 stars gives %q and the gaps %v", got, r.Gaps)
	}
	web, all := map[string]string{"app.py": methodHead + "from m0 import *\n" + methodRoute}, ""
	for i := range 60 {
		all += fmt.Sprintf("from m%d import *\n", i)
	}
	for i := range 60 {
		web[fmt.Sprintf("m%d.py", i)] = strings.Repeat(all, 10)
		web["app.py"] += fmt.Sprintf("    f%d(word)\n", i)
	}
	web["m59.py"] += runs("f1", "a")
	start := time.Now()
	if got, _ := starRecords(t, web); got != "/r a" {
		t.Errorf("files that import each other give %q", got)
	}
	if took := time.Since(start); took > 20*time.Second {
		t.Errorf("files that import each other took %s", took)
	}
}

// The entries without a handler make room for those with one. A path whose handler has no room
// keeps its entry.
func TestStarHandlersAtTheLimitOfRoutes(t *testing.T) {
	const paths = maxGeneralRoutes - 100
	for _, tt := range []struct {
		name, item, view   string
		handled, unhandled int
	}{
		{"functions", "f%d", "def f%d(request):\n    pass\n", paths, 0},
		{"classes", "f%d.as_view()", "class f%d(Base):\n    def get(self, request):\n        pass\n    def post(self, request):\n        pass\n", maxGeneralRoutes, paths - (maxGeneralRoutes+1)/2},
	} {
		rows, views := "", ""
		for i := range paths {
			rows += fmt.Sprintf("    path('p%d', "+tt.item+"),\n", i, i)
			views += fmt.Sprintf(tt.view, i)
		}
		r, err := Analyze(pythonFixture(t, map[string]string{"urls.py": "from django.urls import path\nfrom views import *\nurlpatterns = [\n" + rows + "]\n", "views.py": views}), "")
		if err != nil {
			t.Fatal(err)
		}
		open := 0
		for _, e := range r.Entries {
			if slices.ContainsFunc(e.Gaps, unhandled) {
				open++
			}
		}
		if open != tt.unhandled || len(r.Entries)-open != tt.handled || gapKind(r.Gaps, "work_limit") != (tt.unhandled > 0) {
			t.Errorf("%s: %d entries with a handler and %d without, want %d and %d", tt.name, len(r.Entries)-open, open, tt.handled, tt.unhandled)
		}
	}
}
