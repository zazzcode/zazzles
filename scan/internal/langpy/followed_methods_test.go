package langpy

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// methodRecords scans a project and returns the SQL records of its routes, each as the mark in
// its statement and the sources that reach it. It also checks the one rule: everything that the
// scan gives with this following switched off is still there, byte for byte.
func methodRecords(t *testing.T, files map[string]string) (string, *analysis.AnalysisReport) {
	t.Helper()
	root := pythonFixture(t, files)
	scan := func(off bool) *analysis.AnalysisReport {
		followMethodsOff = off
		defer func() { followMethodsOff = false }()
		r, err := Analyze(root, "")
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	before, after := scan(true), scan(false)
	lines := func(r *analysis.AnalysisReport) map[string]int {
		out := map[string]int{}
		add := func(v any) {
			text, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			out[string(text)]++
		}
		for _, u := range r.Uses {
			add(u)
		}
		for _, e := range r.Entries {
			add(e)
		}
		for _, c := range r.InvocationContexts {
			add(c)
		}
		for _, b := range r.DispatchBindings {
			add(b)
		}
		for _, g := range r.Gaps {
			add(g)
		}
		return out
	}
	now := lines(after)
	for line, n := range lines(before) {
		if now[line] < n {
			t.Errorf("gone with the following on: %.400s", line)
		}
	}
	routes := map[string]string{}
	for _, e := range after.Entries {
		if e.HTTP != nil {
			routes[e.ID] = e.HTTP.Path
		}
	}
	var out []string
	for _, u := range after.Uses {
		_, mark, found := strings.Cut(u.Sink.Text, "MARK_")
		if routes[u.EntryID] == "" || u.Kind != "sql_query_candidate" || !found {
			continue
		}
		mark = mark[:strings.IndexFunc(mark, func(r rune) bool { return (r < 'a' || r > 'z') && (r < '0' || r > '9') })]
		var sources []string
		for _, d := range u.Dependencies {
			sources = append(sources, d.Source.Text)
		}
		slices.Sort(sources)
		out = append(out, strings.TrimSpace(routes[u.EntryID]+" "+mark+" "+strings.Join(slices.Compact(sources), ",")))
	}
	slices.Sort(out)
	return strings.Join(out, "; "), after
}

// method gives a method that runs a statement with its mark.
func method(head, mark string) string {
	return "    " + head + "\n        db.cursor().execute(\"SELECT * FROM t WHERE MARK_" + mark + " = '%s'\" % value)\n"
}

const (
	methodHead  = "from flask import Flask, request\napp = Flask(__name__)\n"
	methodRoute = "@app.route('/r')\ndef handler():\n    word = request.args.get('q')\n"
	word        = "request.args"
)

func TestFollowedMethods(t *testing.T) {
	static := "import db\nclass Store:\n    @staticmethod\n" + method("def find(value):", "a")
	object := "import db\nclass Store:\n" + method("def find(self, value):", "a")
	typed := func(head, declared string) string {
		return head + "\ndef look(store: " + declared + ", word):\n    store.find(word)\n" + methodRoute + "    look(make(), word)\n"
	}
	found := "/r a " + word
	for _, tt := range []struct {
		name, app, want string
		files           map[string]string
	}{
		{"static method", "from store import Store\n" + methodRoute + "    Store.find(word)\n", found, map[string]string{"store.py": static}},
		{"awaited static method", "from store import Store\n" + strings.Replace(methodRoute, "def", "async def", 1) + "    await Store.find(word)\n", found, map[string]string{"store.py": strings.Replace(static, "def", "async def", 1)}},
		{"class method", "from store import Store\n" + methodRoute + "    Store.find(word)\n", found, map[string]string{"store.py": "import db\nclass Store:\n    @classmethod\n" + method("def find(cls, value):", "a")}},
		{"through the module", "import store\n" + methodRoute + "    store.Store.find(word)\n", found, map[string]string{"store.py": static}},
		{"through another name", "from store import Store as S\n" + methodRoute + "    S.find(value=word)\n", found, map[string]string{"store.py": static}},
		{"through a package", "from lib import Store\n" + methodRoute + "    Store.find(word)\n", found, map[string]string{"lib/__init__.py": "from .store import Store\n", "lib/store.py": static}},
		{"in the same file", static + methodRoute + "    Store.find(word)\n", found, nil},
		{"object given to the class", "from store import Store\n" + methodRoute + "    Store.find(None, word)\n", found, map[string]string{"store.py": object}},
		{"object made in the call", "from store import Store\n" + methodRoute + "    Store().find(word)\n", found, map[string]string{"store.py": object}},
		{"object made in the function", "from store import Store\n" + methodRoute + "    store = Store()\n    store.find(word)\n", found, map[string]string{"store.py": object}},
		{"object made in the module", "from store import store\n" + methodRoute + "    store.find(word)\n", found, map[string]string{"store.py": object + "store = Store()\n"}},
		{"static method on an object", "from store import Store\n" + methodRoute + "    Store().find(word)\n", found, map[string]string{"store.py": static}},
		{"method of a base", "from store import Store\n" + methodRoute + "    Store().find(word)\n", found, map[string]string{"base.py": strings.Replace(object, "Store", "Base", 1), "store.py": "from base import Base\nclass Store(Base):\n    pass\n"}},
		{"bases with one method", "from store import Store\n" + methodRoute + "    Store().find(word)\n", found, map[string]string{"store.py": "import abc\nfrom typing import Generic, TypeVar\nT = TypeVar('T')\n" + object + "class Other:\n    pass\nclass Both(abc.ABC, Generic[T], Other, Store):\n    pass\n"}},
		{"base from a package after the method's own", "from store import Store\n" + methodRoute + "    Store().find(word)\n", found, map[string]string{"store.py": "from orm import Model\n" + strings.Replace(object, "Store:", "Store(Model):", 1)}},

		{"declared type", typed("from store import Store", "Store"), found, map[string]string{"store.py": object}},
		{"declared type in quotes", typed("from store import Store", "'Store'"), found, map[string]string{"store.py": object}},
		{"declared type of a module", typed("import store", "store.Store"), "", map[string]string{"store.py": object}}, // the parameter has the name of the module
		{"declared type of another module", typed("import shop", "shop.Store"), found, map[string]string{"shop.py": object}},
		{"declared type of a module in quotes", typed("import shop", "'shop.Store'"), found, map[string]string{"shop.py": object}},
		{"optional type", typed("from typing import Optional\nfrom store import Store", "Optional[Store]"), found, map[string]string{"store.py": object}},
		{"optional type of the module", typed("import typing\nfrom store import Store", "typing.Optional[Store]"), found, map[string]string{"store.py": object}},
		{"type or none", typed("from store import Store", "Store | None"), found, map[string]string{"store.py": object}},
		{"annotated type", typed("from typing import Annotated\nfrom store import Store", "Annotated[Store, Depends(make)]"), found, map[string]string{"store.py": object}},
		{"two types", typed("from typing import Union\nfrom store import Store, Other", "Union[Store, Other]"), "", map[string]string{"store.py": object + "class Other:\n    pass\n"}},
		{"two types with a line", typed("from store import Store, Other", "Store | Other"), "", map[string]string{"store.py": object + "class Other:\n    pass\n"}},
		{"list of a type", typed("from store import Store", "list[Store]"), "", map[string]string{"store.py": object}},
		{"no type", "from store import Store\ndef look(store, word):\n    store.find(word)\n" + methodRoute + "    look(make(), word)\n", "", map[string]string{"store.py": object}},
		{"declared type and a second value", "from store import Store\ndef look(store: Store, word):\n    store = other(store)\n    store.find(word)\n" + methodRoute + "    look(make(), word)\n", "", map[string]string{"store.py": object}},
		{"class below with the method", typed("from store import Store", "Store"), "", map[string]string{"store.py": object, "below.py": "from store import Store\nclass Below(Store):\n    def find(self, value):\n        pass\n"}},
		{"class below without the method", typed("from store import Store", "Store"), found, map[string]string{"store.py": object, "below.py": "from store import Store\nclass Below(Store):\n    def other(self, value):\n        pass\n"}},
		{"class two below with the method", typed("from store import Store", "Store"), "", map[string]string{"store.py": object, "below.py": "from store import Store\nclass Below(Store):\n    pass\nclass Last(Below):\n    find = other\n"}},
		{"class below with a mixin that has the method", typed("from store import Store", "Store"), "", map[string]string{"store.py": object, "below.py": "from store import Store\nclass Mixin:\n    def find(self, value):\n        pass\nclass Below(Mixin, Store):\n    pass\n"}},
		{"class below a name that is not resolved", typed("from store import Store", "Store"), "", map[string]string{"store.py": object, "below.py": "from elsewhere import Store\nclass Below(Store):\n    def find(self, value):\n        pass\n"}},
		{"object of the exact class with a class below", "from store import Store\n" + methodRoute + "    Store().find(word)\n", found, map[string]string{"store.py": object, "below.py": "from store import Store\nclass Below(Store):\n    def find(self, value):\n        pass\n"}},

		{"replaced in the calling file", "from store import Store\nStore.find = other\n" + methodRoute + "    Store.find(word)\n", "", map[string]string{"store.py": static}},
		{"replaced in the file of the class", "from store import Store\n" + methodRoute + "    Store.find(word)\n", "", map[string]string{"store.py": static + "Store.find = other\n"}},
		{"replaced in a third file", "from store import Store\n" + methodRoute + "    Store.find(word)\n", "", map[string]string{"store.py": static, "patch.py": "from store import Store\nStore.find = other\n"}},
		{"replaced by its text in a third file", "from store import Store\n" + methodRoute + "    Store.find(word)\n", "", map[string]string{"store.py": static, "patch.py": "from store import Store\nsetattr(Store, 'find', other)\n"}},
		{"replaced by an unknown text in a third file", "from store import Store\n" + methodRoute + "    Store.find(word)\n", "", map[string]string{"store.py": static, "patch.py": "from store import Store\nfor name in names:\n    setattr(Store, name, other)\n"}},
		{"class replaced in a third file", "from store import Store\n" + methodRoute + "    Store.find(word)\n", "", map[string]string{"store.py": static, "patch.py": "import store\nstore.Store = Other\n"}},
		{"replaced in a test only", "from store import Store\n" + methodRoute + "    Store.find(word)\n", found, map[string]string{"store.py": static, "tests/test_store.py": "from store import Store\nStore.find = other\n"}},
		{"fields of another object by their text", "from store import Store\n" + methodRoute + "    Store.find(word)\n", found, map[string]string{"store.py": static, "patch.py": "def update(user, data):\n    for k, v in data.items():\n        setattr(user, k, v)\n"}},

		{"marked by the project", "from store import Store\n" + methodRoute + "    Store.find(word)\n", "", map[string]string{"store.py": strings.Replace(static, "@staticmethod", "@guarded", 1)}},
		{"class marked by a package", "from store import Store\n" + methodRoute + "    Store.find(word)\n", "", map[string]string{"store.py": "from pkg import wrap\n" + strings.Replace(static, "class", "@wrap\nclass", 1)}},
		{"base from a package before the method", "from store import Store\n" + methodRoute + "    Store().find(word)\n", "", map[string]string{"store.py": "from orm import Model\n" + strings.Replace(object, "Store", "Base", 1) + "class Store(Model, Base):\n    pass\n"}},
		{"two bases with the method", "from store import Store\n" + methodRoute + "    Store().find(word)\n", "", map[string]string{"store.py": strings.Replace(object, "Store", "One", 1) + strings.Replace(object[10:], "Store", "Two", 1) + "class Store(One, Two):\n    pass\n"}},
		{"base with two bindings", "from store import Store\n" + methodRoute + "    Store().find(word)\n", "", map[string]string{"base.py": strings.Replace(object, "Store", "Base", 1), "store.py": "try:\n    from fast import Base\nexcept ImportError:\n    from base import Base\nclass Store(Base):\n    pass\n"}},
		{"metaclass of the language", "from store import Store\n" + methodRoute + "    Store.find(word)\n", found, map[string]string{"store.py": "from abc import ABCMeta\n" + strings.Replace(static, "Store:", "Store(metaclass=ABCMeta):", 1)}},
		{"class below an alias of the class", typed("from store import Store", "Store"), "", map[string]string{"store.py": object, "below.py": "from store import Store\nBase = Store\nclass Safe(Base):\n    def find(self, value):\n        pass\n"}},
		{"class below a renamed import of a package with import *", typed("from store import Store", "Store"), "", map[string]string{"store.py": object, "lib/__init__.py": "from store import *\n", "below.py": "from lib import Store as Base\nclass Safe(Base):\n    def find(self, value):\n        pass\n"}},
		{"class below the result of a call", typed("from store import Store", "Store"), "", map[string]string{"store.py": object, "below.py": "from store import Store\nclass Safe(traced(Store)):\n    def find(self, value):\n        pass\n"}},
		{"class that type() makes", typed("from store import Store", "Store"), "", map[string]string{"store.py": object, "below.py": "from store import Store\nSafe = type('Safe', (Store,), {'find': other})\n"}},
		{"class below in a file with a syntax error", typed("from store import Store", "Store"), "", map[string]string{"store.py": object, "below.py": "from store import Store\nclass Safe(Store):\n    def find(self, value):\n        pass\ndef broken(:\n"}},
		{"class of a package with the same method", typed("from store import Store", "Store"), found, map[string]string{"store.py": object, "below.py": "from package import Model\nclass Safe(Model):\n    def find(self, value):\n        pass\nclass Fault(Exception):\n    def find(self, value):\n        pass\n"}},
		{"protocol as the declared type", typed("from store import Store", "Store"), "", map[string]string{"store.py": "from typing import Protocol\n" + strings.Replace(object, "Store:", "Store(Protocol):", 1)}},
		{"object of a module that another file replaces", "import store\n" + methodRoute + "    store.current.find(word)\n", "", map[string]string{"store.py": object + "current = Store()\n", "setup.py": "import store\nstore.current = other()\n"}},
		{"object of a module with a field of its name", "import store\n" + methodRoute + "    store.current.find(word)\n", found, map[string]string{"store.py": object + "current = Store()\n", "setup.py": "class Setup:\n    def __init__(self, x):\n        self.current = x\n"}},
		{"class with __new__", "from store import Store\n" + methodRoute + "    Store().find(word)\n", "", map[string]string{"store.py": object + "    def __new__(cls):\n        return other()\n"}},
		{"class with __getattribute__ in its base", "from store import Store\n" + methodRoute + "    Store().find(word)\n", "", map[string]string{"store.py": "class Base:\n    def __getattribute__(self, name):\n        return other\n" + strings.Replace(object, "Store:", "Store(Base):", 1)}},
		{"metaclass of the project on the base", "from store import Store\n" + methodRoute + "    Store.find(word)\n", "", map[string]string{"store.py": "class Base(metaclass=Registry):\n    pass\n" + strings.Replace(static, "Store:", "Store(Base):", 1)}},
		{"cached property", "from store import Store\n" + methodRoute + "    Store().find(word)\n", "", map[string]string{"store.py": "from functools import cached_property\n" + strings.Replace(object, "    def find", "    @cached_property\n    def find", 1)}},
		{"method under an if", "from store import Store\n" + methodRoute + "    Store().find(word)\n", "", map[string]string{"store.py": "class Store:\n    if old:\n        def find(self, value):\n            db.cursor().execute(\"SELECT * FROM t WHERE MARK_a = '%s'\" % value)\n"}},
		{"field that is declared below the method of the base", "from store import Store\n" + methodRoute + "    Store().find(word)\n", "", map[string]string{"store.py": strings.Replace(object, "Store:", "Base:", 1) + "class Store(Base):\n    find: Callable\n"}},
		{"metaclass through a call", "from store import Store\n" + methodRoute + "    Store.find(word)\n", "", map[string]string{"store.py": "import six\n" + strings.Replace(static, "Store:", "Store(six.with_metaclass(Registry, object)):", 1)}},
		{"decorator through partial", "from store import Store\n" + methodRoute + "    Store().find(word)\n", "", map[string]string{"store.py": "from functools import partial\n" + strings.Replace(object, "    def find", "    @partial(guard, 1)\n    def find", 1)}},
		{"decorator that keeps the code", "from store import Store\n" + methodRoute + "    Store().find(word)\n", found, map[string]string{"store.py": "from functools import lru_cache\n" + strings.Replace(object, "    def find", "    @lru_cache(maxsize=9)\n    def find", 1)}},
		{"local object with a field of its name elsewhere", "from store import Store\n" + methodRoute + "    repo = Store()\n    repo.find(word)\n", found, map[string]string{"store.py": object, "setup.py": "def start(g):\n    g.repo = 1\n"}},
		{"declared type with a name of its own", typed("from typing import Annotated\nfrom store import Store\nDep = Annotated[Store, make]\n", "Dep"), found, map[string]string{"store.py": object}},
		{"class below an object of a package", typed("from store import Store", "Store"), found, map[string]string{"store.py": object, "model.py": "from flask_sqlalchemy import SQLAlchemy\nfrom sqlalchemy.orm import declarative_base\ndb = SQLAlchemy()\nBase = declarative_base()\nclass Safe(db.Model):\n    def find(self, value):\n        pass\nclass Other(Base):\n    def find(self, value):\n        pass\n"}},
		{"class below what a package makes of the class", typed("from store import Store", "Store"), "", map[string]string{"store.py": object, "model.py": "from package import extend\nfrom store import Store\nBase = extend(cls=Store)\nclass Safe(Base):\n    def find(self, value):\n        pass\n"}},
		{"class in a function", methodRoute + "    class Store:\n" + strings.ReplaceAll(method("def find(self):", "a"), "    ", "        ") + "    Store().find()\n", "", map[string]string{}},
		{"class below one of two imports", typed("from store import Store", "Store"), "", map[string]string{"store.py": object, "below.py": "try:\n    from store import Store as Base\nexcept ImportError:\n    from package import Base\nclass Safe(Base):\n    def find(self, value):\n        pass\n"}},
		{"class below a name of import *", typed("from store import Store", "Store"), "", map[string]string{"store.py": object, "below.py": "from package import *\nclass Safe(Base):\n    def find(self, value):\n        pass\n"}},
		{"class below an unknown base with another one that has the method", typed("from store import Store", "Store"), "", map[string]string{"store.py": object, "below.py": "class Mixin:\n    def find(self, value):\n        pass\nclass Safe(make(), Mixin):\n    pass\n"}},
		{"type that names itself", typed("from typing import Annotated\nfrom store import *\nStore = Annotated[Store, 1]\n", "Store"), "", map[string]string{"store.py": object}},
		{"types that name each other", typed("from one import A\n", "A"), "", map[string]string{"one.py": "from typing import Optional\nimport two\nA = Optional[two.B]\n", "two.py": "from typing import Optional\nimport one\nB = Optional[one.A]\n"}},
		{"method that gets the name of a template", "from store import Store\n" + methodRoute + "    Store().send('page.html', value=word)\n", found, map[string]string{"store.py": strings.Replace(object, "find(self", "send(self, page", 1), "templates/page.html": "<p>hello</p>"}},
		{"class below a class of an imported package", typed("from store import Store", "Store"), found, map[string]string{"store.py": object, "model.py": "import peewee\nclass Safe(peewee.Model):\n    def find(self, value):\n        pass\n"}},
		{"base that names its fields", "from store import Store\n" + methodRoute + "    Store().find(word)\n", "", map[string]string{"store.py": "from collections import namedtuple\n" + strings.Replace(object, "Store:", "Base:", 1) + "class Store(namedtuple('Store', 'find id'), Base):\n    pass\n"}},
		{"base that a call of the language makes", "from store import Store\n" + methodRoute + "    Store().find(word)\n", "", map[string]string{"store.py": "from typing import NamedTuple\n" + strings.Replace(object, "Store:", "Base:", 1) + "class Store(NamedTuple('Store', [('find', object)]), Base):\n    pass\n"}},
		{"metaclass of the project", "from store import Store\n" + methodRoute + "    Store.find(word)\n", "", map[string]string{"store.py": strings.Replace(static, "Store:", "Store(metaclass=Registry):", 1)}},
		{"class that extends itself", "from store import Store\n" + methodRoute + "    Store().find(word)\n", "", map[string]string{"store.py": "class Store(Other):\n    pass\nclass Other(Store):\n    pass\n"}},
		{"two definitions", "from store import Store\n" + methodRoute + "    Store.find(word)\n", "", map[string]string{"store.py": static + "    @staticmethod\n    def find(value):\n        pass\n"}},
		{"result of a method", "from store import Store\n" + methodRoute + "    Store().make().find(word)\n", "", map[string]string{"store.py": object + "    def make(self):\n        return other\n"}},
		{"stored result of a method", "from store import Store\n" + methodRoute + "    s = Store()\n    item = s.make()\n    item.find(word)\n", "", map[string]string{"store.py": object + "    def make(self):\n        return other\n"}},
		{"result of a function", "from store import Store, make\n" + methodRoute + "    make().find(word)\n", "", map[string]string{"store.py": object + "def make():\n    return other\n"}},
		{"field of an object", "from store import Store\n" + methodRoute + "    Store.inner.find(word)\n", "", map[string]string{"store.py": object}},
		{"arguments in a list", "from store import Store\n" + methodRoute + "    Store.find(*[word])\n", "", map[string]string{"store.py": static}},
		{"any number of parameters", "from store import Store\n" + methodRoute + "    Store.find(word)\n", "", map[string]string{"store.py": strings.Replace(static, "(value)", "(value, *rest)", 1)}},

		{"after a bare star", "from store import Store\n" + methodRoute + "    Store().find(value=word)\n", found, map[string]string{"store.py": strings.Replace(object, "self, value", "self, *, value", 1)}},
		{"plain function with a bare star", "from store import find\n" + methodRoute + "    find('x', value=word)\n", found, map[string]string{"store.py": "import db\ndef find(kind, *, value):\n    db.cursor().execute(\"SELECT * FROM t WHERE MARK_a = '%s'\" % value)\n"}},
		{"parameter before the star", "from store import find\n" + methodRoute + "    find(word, value='x')\n", "", map[string]string{"store.py": "import db\ndef find(kind, *, value):\n    db.cursor().execute(\"SELECT * FROM t WHERE MARK_a = '%s'\" % value)\n"}},
		{"name that the flow reads by itself", "from store import Store\n" + methodRoute + "    Store().get(word)\n    Store().join(word)\n    Store().split(word)\n", "/r a " + word + "; /r b " + word + "; /r c " + word,
			map[string]string{"store.py": "import db\nclass Store:\n" + method("def get(self, value):", "a") + method("def join(self, value):", "b") + method("def split(self, value):", "c")}},
		{"method that calls another", "from store import Store\n" + methodRoute + "    Store().find(word)\n", "/r a " + word + "; /r b " + word, map[string]string{"store.py": object + "        self.other(value)\n" + method("def other(self, value):", "b")}},
		{"class method that calls another", "from store import Store\n" + methodRoute + "    Store.find(word)\n", "/r a " + word + "; /r b " + word, map[string]string{"store.py": "import db\nclass Store:\n    @classmethod\n" + method("def find(cls, value):", "a") + "        cls.other(value)\n    @staticmethod\n" + method("def other(value):", "b")}},
		{"other method that a class below has too", "from store import Store\n" + methodRoute + "    Store().find(word)\n", found, map[string]string{"store.py": object + "        self.other(value)\n" + method("def other(self, value):", "b") + "class Below(Store):\n    def other(self, value):\n        pass\n"}},
		{"method that calls itself", "from store import Store\n" + methodRoute + "    Store().find(word)\n", found, map[string]string{"store.py": object + "        self.find(value)\n"}},
		{"function that reaches the depth", "from store import Store\n" + methodRoute + "    Store().one(word)\n", found, map[string]string{"store.py": object + "    def two(self, value):\n        self.find(value)\n    def one(self, value):\n        self.two(value)\n"}},
		{"checked and unchecked value", "from store import Store\n" + methodRoute + "    Store.find(int(word))\n    Store.find(word)\n", "/r a " + word + "; /r a " + word, map[string]string{"store.py": static}},
		{"no source from the object", "from store import Store\n" + methodRoute + "    Store().find(word)\n", found, map[string]string{"store.py": strings.Replace(object, "% value", "% (self.table + value)", 1)}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{"app.py": methodHead + tt.app}
			for name, text := range tt.files {
				files[name] = text
			}
			if got, _ := methodRecords(t, files); got != tt.want {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

// A handler that a framework gives its objects: the parameter counts as data from outside, but
// the object of the method does not.
// The arguments of a noted call were read before. They keep the value and the records that they
// had, however they are written, and a second value at a known operation is a record of its own.
func TestFollowedMethodArguments(t *testing.T) {
	store := "import db\nclass Store:\n    @staticmethod\n" + method("def find(value):", "a") +
		"def norm(value, *, upper=False):\n    db.cursor().execute(\"SELECT * FROM t WHERE MARK_b = '%s'\" % value)\n    out = {}\n    out['x'] = value\n    return out\n" +
		"def load(value):\n    db.cursor().execute(\"SELECT * FROM t WHERE MARK_c = %s\" % value)\nclass Reader:\n    @staticmethod\n    def find(value):\n        load(value)\n"
	for name, tc := range map[string]struct{ body, want string }{
		"in the call": {"    Store.find(norm(word))\n", "/r a request.args; /r b request.args"},
		"before it":   {"    v = norm(word)\n    Store.find(v)\n", "/r a request.args; /r b request.args"},
		"nested":      {"    Store.find(norm(norm(norm(word))))\n", "/r a request.args; /r b request.args; /r b request.args; /r b request.args"},
		"known place": {"    load(int(word))\n    Reader.find(word)\n", "/r c request.args; /r c request.args"},
	} {
		t.Run(name, func(t *testing.T) {
			got, _ := methodRecords(t, map[string]string{"store.py": store, "app.py": methodHead + "from store import Reader, Store, load, norm\n" + methodRoute + tc.body})
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFollowedMethodOfADeclaredParameter(t *testing.T) {
	head := "from fastapi import FastAPI, Depends\nfrom typing import Annotated, Optional\nfrom repo import Repo as Items\napp = FastAPI()\n"
	repo := "import db\nclass Base:\n    def __init__(self, conn):\n        self.conn = conn\nclass Repo(Base):\n" + method("async def remove(self, *, value):", "a") +
		"    async def all(self, value):\n        db.cursor().execute(\"SELECT * FROM t WHERE MARK_b = '%s'\" % (self.table + value))\n"
	for name, parameter := range map[string]string{
		"value": "repo: Items = Depends(get(Items))", "annotated": "repo: Annotated[Items, Depends(get(Items))]",
		"optional": "repo: Optional[Items] = Depends(get(Items))", "quotes": "repo: 'Items' = Depends(get(Items))",
	} {
		t.Run(name, func(t *testing.T) {
			got, _ := methodRecords(t, map[string]string{"repo.py": repo,
				"app.py": head + "@app.delete('/items/{item}')\nasync def remove(item: str, " + parameter + "):\n    await repo.remove(value=item)\n    await repo.all(item)\n"})
			if want := "/items/{item} a item: str; /items/{item} b item: str"; got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

// Nothing that the methods hold reaches an old record: a check, an operation behind a condition,
// a stored value and a read of the request (methodRecords compares every line).
func TestFollowedMethodsKeepOldRecords(t *testing.T) {
	store := "import sqlite3\nfrom flask import request\nclass Store:\n    def save(self, value):\n        if not value.isalnum():\n            raise ValueError\n" +
		"        c = sqlite3.connect('x').cursor()\n        c.execute('INSERT INTO notes (text) VALUES (?)', (value,))\n        if request.args.get('more'):\n" +
		"            c.execute(\"SELECT * FROM t WHERE MARK_a = '%s'\" % value)\n        return 'done'\n"
	app := methodHead + "import sqlite3\nfrom store import Store\n" + methodRoute + "    c = sqlite3.connect('x').cursor()\n    c.execute(\"SELECT * FROM t WHERE MARK_b = '%s'\" % word)\n" +
		"    r = Store().save(word)\n    c.execute(\"SELECT * FROM t WHERE MARK_c = '%s'\" % r)\n    return '<p>' + r + word\n" +
		"@app.route('/show')\ndef show():\n    c = sqlite3.connect('x').cursor()\n    c.execute('SELECT text FROM notes')\n    row = c.fetchone()\n    return '<p>' + row['text']\n"
	got, r := methodRecords(t, map[string]string{"app.py": app, "store.py": store})
	for _, want := range []string{"/r a " + word, "/r b " + word, "/r c"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %q", want, got)
		}
	}
	for _, u := range r.Uses {
		if !strings.Contains(u.Sink.Text, "MARK_a") || u.EntryFacts.HTTP == nil {
			continue
		}
		if !slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return strings.Contains(e.Text, "isalnum") }) {
			t.Error("the record of the method does not have the check in the method")
		}
		if slices.ContainsFunc(u.InvocationFacts.Controls, func(c analysis.ApplicableControl) bool { return strings.Contains(c.Evidence.Text, "isalnum") }) {
			t.Error("the entry has a control that only the new following found")
		}
	}
}

// The calls of today keep their limit, and the report says that calls were left out.
func TestFollowedMethodsHaveALimitOfTheirOwn(t *testing.T) {
	app, store := methodHead+"from store import Store\n", "import db\nclass Store:\n"
	calls := ""
	for i := range methodCalls {
		app += fmt.Sprintf("def f%d(value):\n    db.cursor().execute(\"SELECT * FROM t WHERE MARK_f%d = '%%s'\" %% value)\n", i, i)
		calls += fmt.Sprintf("    f%d(word)\n", i)
	}
	many := ""
	for i := range methodCalls + 1 {
		store += method(fmt.Sprintf("def m%d(self, value):", i), fmt.Sprintf("m%d", i))
		many += fmt.Sprintf("    Store().m%d(word)\n", i)
	}
	got, r := methodRecords(t, map[string]string{"app.py": app + methodRoute + many + calls, "store.py": store})
	if n := strings.Count(got, "/r f"); n != methodCalls {
		t.Errorf("%d records of today's calls, want %d", n, methodCalls)
	}
	if n := strings.Count(got, "/r m"); n != methodCalls {
		t.Errorf("%d records of methods, want %d", n, methodCalls)
	}
	if n := len(slices.DeleteFunc(slices.Clone(r.Gaps), func(g analysis.Gap) bool { return !strings.Contains(g.Detail, "calls more methods") })); n != 1 {
		t.Errorf("%d gaps for the calls that were left out, want 1", n)
	}
}

// What the arguments of a method call run was counted before, and a method that calls more
// functions than are followed says so.
func TestFollowedMethodsCountOnce(t *testing.T) {
	store := "import db\ndef clean(value):\n    Audit.seen(value)\n    return value\nclass Audit:\n    @staticmethod\n    def seen(value):\n        print(value)\ndef step(value):\n    pass\ndef three(value):\n    step(value)\ndef two(value):\n    three(value)\ndef one(value):\n    two(value)\nclass Store:\n"
	calls, named := "", ""
	for i := range 9 {
		store += method(fmt.Sprintf("def f%d(self, value):", i), fmt.Sprintf("a%d", i))
		calls += fmt.Sprintf("    Store().f%d(clean(word))\n", i)
		named += fmt.Sprintf("    Store().f%d(value=clean(word))\n", i)
	}
	store += "    def deep(self, value):\n        one(value)\n"
	store += "    def many(self, value):\n" + strings.Repeat("        step(value)\n", 30)
	for name, tc := range map[string]struct {
		body           string
		records, limit int
	}{"arguments": {calls, 9, 0}, "named arguments": {named, 9, 0}, "many functions": {"    Store().many(word)\n", 0, 1}, "deep functions": {"    Store().deep(word)\n", 0, 1}} {
		t.Run(name, func(t *testing.T) {
			got, r := methodRecords(t, map[string]string{"store.py": store, "app.py": methodHead + "from store import Store, clean\n" + methodRoute + tc.body})
			limits := 0
			for _, g := range r.Gaps {
				if strings.HasPrefix(g.Detail, "An entry calls more methods") {
					limits++
				}
			}
			if n := strings.Count(got, word); n != tc.records || limits != tc.limit {
				t.Errorf("%d records and %d limits, want %d and %d: %s", n, limits, tc.records, tc.limit, got)
			}
		})
	}
}

// A function that the entry leaves out at its limit keeps its own records, also when the
// arguments of a noted call reach it.
func TestFollowedMethodsKeepFunctionsThatAreLeftOut(t *testing.T) {
	got, r := methodRecords(t, map[string]string{"templates/w.html": "<p>hello</p>",
		"store.py": "import db\ndef step(value):\n    pass\ndef inner(value):\n    db.cursor().execute(\"SELECT * FROM t WHERE MARK_b = '%s'\" % value)\n    return value\ndef outer(value):\n    return inner(value)\nclass Mailer:\n" +
			method("def send(self, page, value):", "a"),
		"app.py": methodHead + "from store import Mailer, outer, step\n" + methodRoute + strings.Repeat("    step(word)\n", 24) + "    Mailer().send('w.html', {'u': outer(word)})\n"})
	if !strings.Contains(got, "/r a") {
		t.Errorf("the method has no record: %q", got)
	}
	if !slices.ContainsFunc(r.Uses, func(u analysis.CandidateUse) bool { return strings.Contains(u.Sink.Text, "MARK_b") }) {
		t.Error("the function that was left out has no record")
	}
}

// A failure in a method costs only its own records, and the report names it.
func TestFollowedMethodThatFails(t *testing.T) {
	root := pythonFixture(t, map[string]string{"app.py": methodHead + "from store import Store\n" + methodRoute + "    Store().bad(word)\n    Store().find(word)\n",
		"store.py": "import db\nclass Store:\n    def bad(self, value):\n        BOOM\n" + method("def find(self, value):", "a")})
	pythonStatementHook = func(m *pythonModule, n *sitter.Node) {
		if pyText(m, n) == "BOOM" {
			panic("boom")
		}
	}
	defer func() { pythonStatementHook = nil }()
	r, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(r.Gaps, func(g analysis.Gap) bool {
		return g.Kind == "python_analysis_failed" && strings.Contains(g.Detail, "following a method")
	}) {
		t.Errorf("no gap names the failure: %+v", r.Gaps)
	}
	if !slices.ContainsFunc(r.Uses, func(u analysis.CandidateUse) bool {
		return u.EntryFacts.HTTP != nil && strings.Contains(u.Sink.Text, "MARK_a")
	}) {
		t.Error("the record of the other method is gone")
	}
}

// Many classes, bases and calls: the work does not grow with the number of ways through them.
func TestFollowedMethodsOnHostileInput(t *testing.T) {
	var b strings.Builder
	b.WriteString("class C0_0:\n    def go(self, value):\n        pass\nclass C0_1(C0_0):\n    pass\n")
	const levels = 60
	for i := 1; i < levels; i++ {
		fmt.Fprintf(&b, "class C%d_0(C%d_0, C%d_1):\n    pass\nclass C%d_1(C%d_0, C%d_1):\n    pass\n", i, i-1, i-1, i, i-1, i-1)
	}
	calls := strings.Repeat("    C59_0().go(word)\n    C59_0().absent(word)\n", 40)
	store := "from chain import *\n" + "class Loop:\n    def a(self, value):\n        self.b(value)\n        self.c(value)\n    def b(self, value):\n        self.a(value)\n        self.c(value)\n    def c(self, value):\n        self.a(value)\n        self.b(value)\n"
	root := pythonFixture(t, map[string]string{"chain.py": b.String(), "loop.py": store,
		"app.py": methodHead + "from chain import C59_0\nfrom loop import Loop\n" + methodRoute + calls + "    Loop().a(word)\n"})
	steps := 0
	pythonStatementHook = func(*pythonModule, *sitter.Node) { steps++ }
	defer func() { pythonStatementHook = nil }()
	if _, err := Analyze(root, ""); err != nil {
		t.Fatal(err)
	}
	if steps > 2000 {
		t.Errorf("%d statements were read", steps)
	}
}
