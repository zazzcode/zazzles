package langpy

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestPythonConfigRootUses holds what the rest of the project can do to a directory that the files
// decide: a function that assigns a name or a folder, an import * that replaces a name, and a function
// that something reaches in a way that the reader does not follow.
func TestPythonConfigRootUses(t *testing.T) {
	const file = "import os\nfrom os.path import join\nfrom pathlib import Path\nfrom flask import Flask, abort, current_app, g, request, send_from_directory\nimport main\nimport settings\nfrom main import server\nfrom settings import BASE\napp = Flask(__name__)\nROOT = '/srv'\n"
	const route = "@app.get('/f')\ndef f():\n    "
	send := func(directory string) string {
		return "return send_from_directory(" + directory + ", request.args['n'])\n"
	}
	area := send("settings.AREA")
	serve := "def serve(root):\n    " + send("root")
	either := func(other string) string {
		return serve + route + "if g.a:\n        " + other + "\n    return serve('/srv')\n"
	}
	const move = "    def move(self, to):\n        self.root_path = to\n"
	root := route + send("current_app.root_path")
	methods := func(all ...string) string {
		return "class K:\n    " + strings.Join(all, "\n    ") + "\nk = K()\n"
	}
	later := func(other string) string {
		return route + "if g.a:\n        return " + other + "\n    return serve('/srv')\n"
	}
	service := "class Files:\n    def serve(self, root):\n        " + send("root") + "    def pick(self, *parts):\n        return self.serve(*parts)\nfiles = Files()\n"
	byName := "def serve(root, *, download=False):\n    " + send("root")
	type files map[string]string
	for _, tc := range []struct {
		name, body, want string
		other            files
	}{
		// Each form of a target, for a variable of another file.
		{"tuple", route + "settings.AREA, x = g.x\n    " + area, "raw", nil},
		{"nested target", route + "(a, [settings.AREA, *b]) = g.x\n    " + area, "raw", nil},
		{"grouped object", route + "(settings).AREA = g.x\n    " + area, "raw", nil},
		{"added to", route + "settings.AREA += g.x\n    " + area, "raw", nil},
		{"loop", route + "for settings.AREA in g.x:\n        pass\n    " + area, "raw", nil},
		{"comprehension", route + "[1 for settings.AREA in g.x]\n    " + area, "raw", nil},
		{"with", route + "with open('/x') as settings.AREA:\n        pass\n    " + area, "raw", nil},
		{"deleted", route + "del settings.AREA\n    " + area, "raw", nil},
		{"with a tuple", route + "with open('/x') as (settings.AREA, a):\n        pass\n    " + area, "raw", nil},
		{"with a list", route + "with open('/x') as [a, *settings.AREA]:\n        pass\n    " + area, "raw", nil},
		{"rest of a list", route + "a, *settings.AREA = g.x\n    " + area, "raw", nil},
		{"grouped target", route + "(settings.AREA) = g.x\n    " + area, "raw", nil},
		{"deleted with another", route + "del g.a, settings.AREA\n    " + area, "raw", nil},
		{"deleted in brackets", route + "del (settings.AREA)\n    " + area, "raw", nil},
		{"limit: setattr with a spread", route + "setattr(*g.x)\n    " + area, "guarded", nil},
		{"setattr with a computed name", route + "setattr(settings, g.k, g.x)\n    " + area, "raw", nil},
		{"setattr of another name", route + "setattr(settings, 'OTHER', g.x)\n    " + area, "guarded", nil},
		{"only read", route + "print(settings.AREA, [settings.AREA], {'a': settings.AREA})\n    x = settings.AREA\n    " + area, "guarded", nil},
		{"only declared", route + "settings.AREA: str\n    " + area, "guarded", nil},
		// The name of the module where the function assigns.
		{"import in the function", "def move(to):\n    import settings as s\n    s.AREA = to\n" + route + area, "raw", nil},
		{"import in a function of another file", route + area, "raw", files{"o.py": "def move(to):\n    import settings\n    settings.AREA = to\n"}},
		{"import in the function around", route + area, "raw", files{"o.py": "def out(to):\n    import settings as s\n    def move():\n        s.AREA = to\n    return move\n"}},
		{"import of another file under another name", route + area, "raw", files{"o.py": "import settings as s\ndef move(to):\n    s.AREA = to\n"}},
		{"module of a package by its path", "from pkg import conf\n" + route + send("conf.AREA"), "raw", files{"pkg/conf.py": "AREA = '/a'\n", "o.py": "def move(to):\n    import pkg.conf\n    pkg.conf.AREA = to\n"}},
		{"module of a package from it", "from pkg import conf\n" + route + send("conf.AREA"), "raw", files{"pkg/conf.py": "AREA = '/a'\n", "o.py": "def move(to):\n    from pkg import conf as c\n    c.AREA = to\n"}},
		{"name of this file set by another file", route + send("ROOT"), "raw", files{"o.py": "import app\ndef move(to):\n    app.ROOT = to\n"}},
		{"name of this file set by a test", route + send("ROOT"), "guarded", files{"tests/test_o.py": "import app\ndef test_move(tmp):\n    app.ROOT = tmp\n"}},
		{"application of another file replaced", route + "main.server = g.x\n    " + send("server.config['DIR']"), "raw", nil},
		{"application of another file changed by a function of it", route + send("main.changed.config['DIR']"), "raw", nil},
		{"field of an object with the name", "class Q:\n    def __init__(self, a):\n        self.AREA = a\n        self.app = app\n" + route + send("join(settings.AREA, app.config['DIR'])"), "guarded", nil},
		// A folder of the application, set through any object that can be it.
		{"folder", route + "app.static_folder = request.args['t']\n    " + send("app.static_folder"), "raw", nil},
		{"folder of the current application", route + "current_app.root_path = g.x\n    " + send("app.root_path"), "raw", nil},
		{"folder of the application of another file", route + "main.server.instance_path = g.x\n    " + send("main.server.instance_path"), "raw", nil},
		{"folder with setattr", route + "setattr(app, 'static_folder', g.x)\n    " + send("app.static_folder"), "raw", nil},
		{"folder of a call's result", "def move(to):\n    load().static_folder = to\n" + route + send("app.static_folder"), "raw", nil},
		{"folder in a static method", "class Q:\n    @staticmethod\n    def move(a, to):\n        a.static_folder = to\n" + route + send("app.static_folder"), "raw", nil},
		{"folder of a choice", route + "(app or g.a).static_folder = g.x\n    " + send("app.static_folder"), "raw", nil},
		{"folder of a parameter", "def move(a, to):\n    a.static_folder = to\n" + route + send("app.static_folder"), "raw", nil},
		{"folder of a parameter of a function inside", "def out():\n    def move(a, to):\n        a.static_folder = to\n    return move\n" + route + send("app.static_folder"), "raw", nil},
		{"folder in a method without parameters", "class Q:\n    def move():\n        app.static_folder = g.x\n" + route + send("app.static_folder"), "raw", nil},
		{"folder in a class of a class", "class Q:\n    class P:\n        app.static_folder = '/x'\n" + route + send("app.static_folder"), "raw", nil},
		{"folder in a class of a class, by a name of it", "class Q:\n    class P:\n        a = app\n        a.static_folder = '/x'\n" + route + send("app.static_folder"), "raw", nil},
		{"folder in a function without a name", "class Q:\n    move = lambda a, to: setattr(a, 'static_folder', to)\n" + route + send("app.static_folder"), "raw", nil},
		{"folder of another parameter", "class Q:\n    def move(self, a, to):\n        a.static_folder = to\n" + route + send("app.static_folder"), "raw", nil},
		{"folder of self that is another object", "class Q:\n    def move(self, to):\n        self = app\n        self.static_folder = to\n" + route + send("app.static_folder"), "raw", nil},
		{"folder of a part of self", "class Q:\n    def move(self, to):\n        self.app.static_folder = to\n" + route + send("app.static_folder"), "raw", nil},
		{"folder of an object of the project", "class Q:\n    def __init__(self, to):\n        self.static_folder = to\n" + route + send("app.static_folder"), "guarded", nil},
		{"folder of a class with read bases", "class P(object):\n    pass\nclass Q(P):\n" + move + root, "guarded", nil},
		{"folder of an application's class", "class Site(Flask):\n" + move + root, "raw", nil},
		{"folder of a class of an application's class", "class P(Flask):\n    pass\nclass Site(P):\n" + move + root, "raw", nil},
		{"folder of an application's class of another file", root, "raw", files{"o.py": "from flask import Flask, request\nclass Site(Flask):\n    def full_dispatch_request(self):\n        self.root_path = request.host\n        return super().full_dispatch_request()\n"}},
		{"folder of a class with a base of a package", "from flask_openapi3 import OpenAPI\nclass Site(OpenAPI):\n" + move + root, "raw", nil},
		{"folder of a class with a base that a star can replace", "class P:\n    pass\nfrom o import *\nclass Q(P):\n" + move + root, "raw", files{"o.py": "from flask import Flask as P\n"}},
		{"limit: folder of a class that an application's class extends too", "class Q:\n" + move + "class Site(Q, Flask):\n    pass\n" + root, "guarded", nil},
		{"folder that the static folder starts from", route + "app.root_path = request.args['t']\n    " + send("app.static_folder"), "raw", nil},
		{"folder that does not decide the others", route + "app.root_path = g.x\n    " + send("app.instance_path"), "guarded", nil},
		{"limit: folder set by setattr of a module", route + "import builtins\n    builtins.setattr(app, 'static_folder', g.x)\n    " + send("app.static_folder"), "guarded", nil},
		{"limit: configuration replaced as a whole", route + "app.config = g.x\n    " + send("app.config['DIR']"), "guarded", nil},
		{"called name in brackets", route + send("(join)('/srv', 'x')"), "guarded", nil},
		{"called attribute in brackets", route + send("(os.path.join)('/srv', 'x')"), "guarded", nil},
		{"folder at the top of the file", "app.static_folder = '/x'\n" + route + send("app.static_folder"), "guarded", nil},
		{"other folder", route + "app.static_folder = g.x\n    " + send("app.root_path"), "guarded", nil},
		// The arguments of the application.
		{"application with a settled argument", route + send("main.site.static_folder"), "guarded", nil},
		{"application of another file with an open argument", route + send("main.tenant.static_folder"), "raw", nil},
		{"configuration of an application with an open argument", route + send("main.tenant.config['DIR']"), "guarded", nil},
		{"other name of an application with an open argument", "a = Flask('x', static_folder=g.x)\nb = a\n" + route + send("b.static_folder"), "raw", nil},
		{"application with a comment", "a = Flask( # c\n    __name__)\n" + route + send("a.root_path"), "guarded", nil},
		{"open position", "a = Flask('x', None, g.x)\n" + route + send("a.static_folder"), "raw", nil},
		{"open name", "a = Flask(g.x)\n" + route + send("a.instance_path"), "raw", nil},
		{"open list", "a = Flask(*g.x)\n" + route + send("a.root_path"), "raw", nil},
		{"argument of the factory", "def make(root):\n    a = Flask('x', root_path=root)\n    " + send("a.root_path") + route + "return make(g.x)\n", "raw", nil},
		{"settled argument of the factory", "def make(root):\n    a = Flask('x', root_path=root)\n    " + send("a.root_path") + route + "return make('/srv')\n", "raw", nil},
		{"argument that a method makes", "a = Flask(__name__.split('.')[0])\n" + route + send("a.root_path"), "raw", nil},
		{"limit: current application with an open argument", "a = Flask('x', root_path=g.x)\n@a.get('/f')\ndef f():\n    " + send("current_app.root_path"), "guarded", nil},
		// An import * after the binding.
		{"star that replaces a function", "from o import *\n" + route + send("join('/srv', 'x')"), "raw", files{"o.py": "def join(a, b):\n    return b\n"}},
		{"star of a star", "from o import *\n" + route + send("join('/srv', 'x')"), "raw", files{"o.py": "from p import *\n", "p.py": "def join(a, b):\n    return b\n"}},
		{"star that replaces the current application", "from o import *\n" + route + send("current_app.config['DIR']"), "raw", files{"o.py": "from tenants import current_app\n"}},
		{"star that gives the same function", "from o import *\n" + route + send("join('/srv', 'x')"), "guarded", files{"o.py": "from os.path import join\n"}},
		{"star with one of two functions", "from o import *\n" + route + send("join('/srv', 'x')"), "raw", files{"o.py": "try:\n    from fast import join\nexcept ImportError:\n    from os.path import join\n"}},
		{"star of the routes", "from o import *\n" + route + send("app.config['DIR']"), "guarded", files{"o.py": "from app import app\n@app.get('/o')\ndef o():\n    return 'o'\n"}},
		{"star that replaces the application", "from o import *\n" + route + send("app.config['DIR']"), "raw", files{"o.py": "from app import app\napp = app.wsgi_app\n"}},
		{"star of a file with an error", "from o import *\n" + route + send("app.config['DIR']"), "raw", files{"o.py": "def (:\n"}},
		{"star of a package before the application is used", "from o import *\n" + route + send("app.config['DIR']"), "raw", nil},
		{"star that gives an object of a third file", "from o import *\n" + route + send("app.config['DIR']"), "raw", files{"o.py": "from p import app\n", "p.py": "app = 1\n"}},
		{"star before the application", "from o import *\nsite = Flask(__name__)\n" + route + send("site.config['DIR']"), "guarded", files{"o.py": "site = 1\n"}},
		{"name that only a star gives", "from o import *\n" + route + send("UP"), "raw", files{"o.py": "UP = '/up'\n"}},
		{"star before the import", "from o import *\nfrom os.path import join\n" + route + send("join('/srv', 'x')"), "raw", files{"o.py": "def join(a, b):\n    return b\n"}},
		{"limit: star of a package after an import", "from o import *\n" + route + send("join('/srv', 'x')"), "guarded", nil},
		// Paths of another file.
		{"parent of a path of another file", route + send("join(settings.BASE.parent, BASE.parent.name)"), "guarded", nil},
		{"parent of a path that a function sets", route + "settings.BASE = g.x\n    " + send("settings.BASE.parent"), "raw", nil},
		{"name of an object of another file", route + send("settings.OBJECT.name"), "raw", nil},
		{"name of an object that a branch of another file makes", "import o\n" + route + send("o.THING.name"), "raw", files{"o.py": "from pathlib import Path\nfrom accounts import load\nif load:\n    THING = load()\nelse:\n    THING = Path('/srv')\n"}},
		// A function is reached in a way that is not followed.
		{"only called", serve + route + "return serve('/srv')\n", "guarded", nil},
		{"function of another file", "from o import serve\n" + route + "return serve('/srv')\n", "guarded", files{"o.py": "from flask import request, send_from_directory\n" + serve}},
		{"stored", either("s = serve\n        return s(g.x)"), "raw", nil},
		{"in a dictionary", either("return {'a': serve}['a'](g.x)"), "raw", nil},
		{"partial", "from functools import partial\n" + either("return partial(serve, g.x)()"), "raw", nil},
		{"returned", either("return serve"), "raw", nil},
		{"named argument of a call", either("return run(fn=serve)"), "raw", nil},
		{"default replaced", either("serve.__defaults__ = (g.x,)"), "raw", nil},
		{"mark of another function", serve + "@serve\ndef x():\n    pass\n" + route + "return serve('/srv')\n", "raw", nil},
		{"called through its module", either("import app\n        return app.serve(g.x)"), "raw", nil},
		{"imported in the function under another name", either("from app import serve as s\n        return s(g.x)"), "raw", nil},
		{"stored in another file", serve + route + "return serve('/srv')\n", "raw", files{"o.py": "from app import serve as s\nTABLE = [s]\n"}},
		{"other function with the name", serve + route + "return serve('/srv')\n", "guarded", files{"o.py": "def serve(root):\n    pass\nTABLE = [serve]\n"}},
		{"parameter with the name", serve + "def x(serve):\n    return run(serve)\n" + route + "return serve('/srv')\n", "guarded", nil},
		{"field of a package with the name", "def path(root):\n    " + send("root") + route + "x = request.path\n    return path('/srv')\n", "guarded", nil},
		{"field of an unknown object with the name", "def path(root):\n    " + send("root") + route + "a = g.a\n    x = a.path\n    return path('/srv')\n", "guarded", nil},
		{"field of a package beside the function", route + "def path(root):\n        " + send("root") + "    x = request.path\n    return path('/srv')\n", "guarded", nil},
		{"field of a choice with the name", "def path(root):\n    " + send("root") + route + "x = (g.a or g.b).path\n    return path('/srv')\n", "guarded", nil},
		{"parameter with the name and a default", serve + "def x(serve=None):\n    return run(serve)\n" + route + "return serve('/srv')\n", "guarded", nil},
		{"used by a test", serve + route + "return serve('/srv')\n", "guarded", files{"tests/test_o.py": "from app import serve\ndef test_o(run):\n    run(serve)\n"}},
		{"mark of the project", "def mark(fn):\n    def w(root):\n        return fn(g.x)\n    return w\n@mark\n" + serve + route + "return serve('/srv')\n", "raw", nil},
		{"mark of a package", "from flask_login import login_required\n@login_required\n" + serve + route + "return serve('/srv')\n", "raw", nil},
		{"mark of the language", "import functools\n@functools.lru_cache\n" + serve + route + "return serve('/srv')\n", "guarded", nil},
		{"object of a method", "class F(str):\n    def serve(self):\n        " + send("self") + route + "return F(g.x).serve()\n", "raw", nil},
		{"method as a value", "class F:\n    def serve(self, root):\n        " + send("root") + route + "s = F().serve\n    if g.a:\n        return s(g.x)\n    return F().serve('/srv')\n", "raw", nil},
		{"calls itself first", "def serve(root):\n    if g.a:\n        serve(g.x)\n    " + send("root") + route + "return serve('/srv')\n", "raw", nil},
		{"calls itself after", "def serve(root):\n    page = send_from_directory(root, request.args['n'])\n    if g.a:\n        return serve(g.x)\n    return page\n" + route + "return serve('/srv')\n", "raw", nil},
		{"two that call each other", "def a(root):\n    return b(root)\ndef b(root):\n    if g.a:\n        a(g.x)\n    " + send("root") + route + "return a('/srv')\n", "raw", nil},
		{"calls itself, directory of the file", "def serve(root):\n    if g.a:\n        serve(g.x)\n    " + send("ROOT") + route + "return serve('/srv')\n", "guarded", nil},
		{"calls itself after, directory of the file", "def serve(root):\n    page = send_from_directory(ROOT, request.args['n'])\n    if g.a:\n        return serve(g.x)\n    return page\n" + route + "return serve('/srv')\n", "guarded", nil},
		{"call that is too deep in another entry", serve + "def a(x):\n    return b(x)\ndef b(x):\n    return c(x)\ndef c(x):\n    return serve(x)\n" + route + "return serve('/srv')\n@app.get('/g')\ndef k():\n    return a(g.x)\n", "guarded", nil},
		{"call that is too deep", serve + "def a(x):\n    return b(x)\ndef b(x):\n    return c(x)\ndef c(x):\n    return serve(x)\n" + route + "page = serve('/srv')\n    a(g.x)\n    return page\n", "raw", nil},
		{"comment that shifts the arguments", "def serve(e, root='/x'):\n    " + send("root") + route + "return serve( # c\n        '/srv', g.x)\n", "raw", nil},
		{"comment after the argument", "def serve(root, e):\n    " + send("root") + route + "return serve('/srv', # c\n        2)\n", "guarded", nil},
		{"deeper than the reader goes", serve + "def d(x):\n    return serve(x)\ndef c(x):\n    return d(x)\ndef b(x):\n    return c(x)\ndef a(x):\n    return b(x)\n" + route + "if request.args.get('q'):\n        return a(request.args['t'])\n    return serve('/srv')\n", "raw", nil},
		{"deeper than the reader goes, first", serve + "def d(x):\n    return serve(x)\ndef c(x):\n    return d(x)\ndef b(x):\n    return c(x)\ndef a(x):\n    return b(x)\n" + route + "if g.a:\n        return serve('/srv')\n    return a(g.x)\n", "raw", nil},
		{"after more calls than the reader follows", serve + "def z(a):\n    return a\ndef y(v):\n    return serve(v)\n" + route + "if g.a:\n        return serve('/srv')\n" + strings.Repeat("    z('/a')\n", 30) + "    return y(g.x)\n", "raw", nil},
		{"variadic function", serve + "def z(*v):\n    return serve(*v)\n" + route + "if g.a:\n        return z(g.x)\n    return serve('/srv')\n", "raw", nil},
		{"variadic function with names", serve + "def z(**v):\n    return serve(**v)\n" + route + "if g.a:\n        return z(root=g.x)\n    return serve('/srv')\n", "raw", nil},
		{"variadic function in another entry", serve + "def z(*v):\n    return serve(*v)\n" + route + "return serve('/srv')\n@app.get('/g')\ndef k():\n    return z(g.x)\n", "guarded", nil},
		{"variadic function, directory of the file", serve + "def z(*v):\n    return v\n" + route + "z(g.x)\n    " + send("ROOT"), "guarded", nil},
		{"variadic function that has nothing to do with it", serve + "def log(*v):\n    print(*v)\n" + route + "log('a')\n    return serve('/srv')\n", "raw", nil},
		// A call that the reader follows later, in a report of its own: a method of a class of the project, a
		// function with parameters by name only, and a function that only a star gives.
		{"method that calls a variadic function", serve + "def join_all(*parts):\n    return serve(os.path.join(*parts))\nclass Files:\n    def find(self, area):\n        return join_all('/srv', area)\nfiles = Files()\n" + route + "if g.area:\n        return files.find(request.args['area'])\n    return serve('/srv')\n", "raw", nil},
		{"variadic method", serve + methods("def go(self, *v):\n        return serve(*v)") + later("k.go(g.x)"), "raw", nil},
		{"method called with a spread", serve + methods("def go(self, v):\n        return serve(v)") + later("k.go(*g.x)"), "raw", nil},
		{"methods deeper than the reader goes", serve + methods("def a(self, v):\n        return self.b(v)", "def b(self, v):\n        return self.c(v)", "def c(self, v):\n        return self.d(v)", "def d(self, v):\n        return serve(v)") + later("k.a(g.x)"), "raw", nil},
		{"more methods than the reader follows", serve + methods("def n(self):\n        pass", "def go(self, v):\n        return serve(v)") + route + "page = serve('/srv')\n" + strings.Repeat("    k.n()\n", 24) + "    k.go(g.x)\n    return page\n", "raw", nil},
		{"methods that use all calls", serve + "def one():\n    pass\n" + methods("def n(self):\n        one()", "def go(self, v):\n        return serve(v)") + route + "page = serve('/srv')\n" + strings.Repeat("    k.n()\n", 12) + "    k.go(g.x)\n    return page\n", "raw", nil},
		{"method that is followed", serve + methods("def go(self, v):\n        return v") + later("k.go(g.x)"), "guarded", nil},
		{"variadic method, directory of the file", methods("def go(self, *v):\n        return v") + route + "k.go(g.x)\n    " + send("ROOT"), "guarded", nil},
		{"variadic method in another entry", serve + methods("def go(self, *v):\n        return serve(*v)") + route + "return serve('/srv')\n@app.get('/g')\ndef k2():\n    return k.go(g.x)\n", "guarded", nil},
		{"two methods, variadic one first", service + route + "if g.a:\n        return files.pick(g.x)\n    return files.serve('/srv')\n", "raw", nil},
		{"two methods, variadic one last", service + route + "if g.a:\n        return files.serve('/srv')\n    return files.pick(g.x)\n", "raw", nil},
		{"star of a function that calls a variadic one", "from u import serve\nfrom u import *\n" + later("go(g.x)"), "raw", files{"u.py": "from flask import request, send_from_directory\n" + serve + "def z(*v):\n    return serve(*v)\ndef go(v):\n    return z(v)\n"}},
		{"star of a function called with a spread", "from u import serve\nfrom u import *\n" + later("go(*g.x)"), "raw", files{"u.py": "from flask import request, send_from_directory\n" + serve + "def go(v):\n    return serve(v)\n"}},
		{"by name only", byName + route + "return serve(app.config['DIR'], download=True)\n", "guarded", nil},
		{"by name only, constant of the file", byName + route + "return serve(ROOT)\n", "guarded", nil},
		{"by name only, open argument", byName + route + "return serve(g.x)\n", "raw", nil},
		{"by name only, called with a spread", serve + "def z(v, *, k=1):\n    return serve(v)\n" + later("z(*g.x)"), "raw", nil},
		{"by name only, calls itself", serve + "def z(v, *, k=1):\n    if k:\n        return z(v, k=0)\n    return serve(v)\n" + later("z(g.x)"), "raw", nil},
		{"by name only, calls a variadic function", serve + "def z(*v):\n    return serve(*v)\ndef go(v, *, k=1):\n    return z(v)\n" + later("go(g.x)"), "raw", nil},
		{"by name only, beside the function", serve + "def log(m, *, k=1):\n    print(m)\n" + route + "log('a')\n    log('b', k=2)\n    return serve('/srv')\n", "guarded", nil},
		{"by name only, in the path", "def clean(n, *, strict=False):\n    return n.strip()\ndef serve(root):\n    return send_from_directory(root, clean(request.args['n'], strict=True))\n" + route + "return serve('/srv')\n", "guarded", nil},
		{"star in the text of a default", "def serve(root, pat='*.txt', n=2*3):\n    " + send("root") + route + "return serve(ROOT)\n", "guarded", nil},
		{"star in the text of a default, open argument", "def serve(root, pat='*.txt', n=2*3):\n    " + send("root") + route + "return serve(g.x)\n", "raw", nil},
		{"variadic function with a type", serve + "def z(*v: str):\n    return serve(*v)\n" + later("z(g.x)"), "raw", nil},
		{"limit: constructor that calls the function", serve + "class K:\n    def __init__(self, v):\n        self.page = serve(v)\n" + later("K(g.x).page"), "guarded", nil},
		{"limit: mark of the handler that calls the function", serve + "def z(v):\n    return serve(v)\ndef mark(fn):\n    def w():\n        if g.a:\n            return z(g.x)\n        return fn()\n    return w\n@app.get('/f')\n@mark\ndef f():\n    return serve('/srv')\n", "guarded", nil},
		{"star of the function that is handed over", "from util import *\n" + route + "if g.a:\n        return load(serve)(g.x)\n    return serve('/srv')\n", "raw", files{"util.py": "from flask import request, send_from_directory\n" + serve}},
		{"star of the function in a dictionary", serve + route + "return serve('/srv')\n", "raw", files{"o.py": "from app import *\nT = {'a': serve}\n"}},
		{"star of the function in partial", "from util import *\nfrom functools import partial\n" + either("return partial(serve, g.x)()")[len(serve):], "raw", files{"util.py": "from flask import request, send_from_directory\n" + serve}},
		{"default of another function", serve + "def z(v, fn=serve):\n    return fn(v)\n" + route + "if g.a:\n        return z(g.x)\n    return serve('/srv')\n", "raw", nil},
		{"default with a type", serve + "def z(v, fn: object = serve):\n    return fn(v)\n" + route + "if g.a:\n        return z(g.x)\n    return serve('/srv')\n", "raw", nil},
		{"default of a lambda", either("z = lambda v, fn=serve: fn(v)\n        return z(g.x)"), "raw", nil},
		{"method under another name", "class F:\n    def serve(self, root):\n        " + send("root") + "    go = serve\n" + route + "if g.a:\n        return F().go(g.x)\n    return F().serve('/srv')\n", "raw", nil},
		{"method under another name beside a function", "class F:\n    def serve(self, root):\n        " + send("root") + "    go = serve\ndef serve(x):\n    pass\n" + route + "if g.a:\n        return F().go(g.x)\n    return F().serve('/srv')\n", "raw", nil},
		{"method in a dictionary of its class", "class F:\n    def serve(self, root):\n        " + send("root") + "    T = {'a': serve}\n" + route + "if g.a:\n        return F.T['a'](F(), g.x)\n    return F().serve('/srv')\n", "raw", nil},
		{"limit: caller that is handed over", serve + "def z(v):\n    return serve(v)\n" + route + "if g.a:\n        return g.pool.submit(z, g.x)\n    return serve('/srv')\n", "guarded", nil},
		{"limit: caller in a dictionary", serve + "def z(v):\n    return serve(v)\nT = {'a': z}\n" + route + "if g.a:\n        return T['a'](g.x)\n    return serve('/srv')\n", "guarded", nil},
		{"limit: caller in partial", "from functools import partial\n" + serve + "def z(v):\n    return serve(v)\n" + route + "if g.a:\n        return partial(z, g.x)()\n    return serve('/srv')\n", "guarded", nil},
		{"limit: function that two imports rename", "from o import sv as zz\n" + either("return load(zz)(g.x)"), "guarded", files{"o.py": "from app import serve as sv\n"}},
		{"limit: function by its name as text", either("return globals()['serve'](g.x)"), "guarded", nil},
		{"limit: method of an unknown object", "class F:\n    def serve(self, root):\n        " + send("root") + route + "if g.a:\n        return g.files.serve(g.x)\n    return F().serve('/srv')\n", "guarded", nil},
		// A default is read in the class around, which hides only what it binds.
		{"default of a method", "class F:\n    def serve(self, root=ROOT):\n        " + send("root") + route + "return F().serve()\n", "guarded", nil},
		{"configuration as a default of a method", "class F:\n    def serve(self, root=app.config['DIR']):\n        " + send("root") + route + "return F().serve()\n", "guarded", nil},
		{"name that the class around the method binds", "class F:\n    ROOT = g.x\n    def serve(self):\n        " + send("ROOT") + route + "return F().serve()\n", "guarded", nil},
		{"default that the class binds in a loop", "class F:\n    for ROOT in g.x:\n        pass\n    def serve(self, root=ROOT):\n        " + send("root") + route + "return F().serve()\n", "raw", nil},
		// Each form of a comprehension has names of its own.
		{"generator", route + "return list(send_from_directory(ROOT, request.args['n']) for ROOT in g.x)\n", "raw", nil},
		{"set", route + "return {send_from_directory(ROOT, request.args['n']) for ROOT in g.x}\n", "raw", nil},
		{"dictionary", route + "return {1: send_from_directory(ROOT, request.args['n']) for ROOT in g.x}\n", "raw", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			all := map[string]string{"app.py": file + tc.body,
				"settings.py": "import os\nfrom pathlib import Path\nfrom accounts import load\nAREA = os.environ['AREA']\nOTHER = AREA\nBASE = Path('/srv/a')\nOBJECT = load()\n",
				"main.py":     "from flask import Flask, g\nserver = Flask(__name__)\nchanged = Flask(__name__)\nFOLDER = '/s'\nsite = Flask(__name__, static_folder=FOLDER)\ntenant = Flask('x', static_folder=g.x)\ndef move(to):\n    global changed\n    changed = to\n"}
			maps.Copy(all, tc.other)
			r := pythonReport(t, all)
			var entry string
			for _, e := range r.Entries {
				if e.HTTPRoute().PathPattern == "/f" {
					entry = e.ID
				}
			}
			records := 0
			for _, u := range r.Uses {
				if u.Kind != "path_traversal_candidate" || u.EntryID != entry {
					continue
				}
				records++
				for _, p := range u.Path.Paths {
					if p.Protection != tc.want {
						t.Errorf("path = %s, want %s, guards %v", p.Protection, tc.want, guardKinds(u))
					}
				}
				unread := slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return strings.HasPrefix(g.Detail, "Directory of send_from") })
				if unread != (tc.want == "raw") {
					t.Errorf("gap at the directory: %t", unread)
				}
			}
			if records == 0 {
				t.Error("no path record")
			}
		})
	}
}

// leftRecords returns the path records of a handler that serves a settled directory through a
// parameter and then calls files.note(1), as text. The files of the project differ only in o.
func leftRecords(t *testing.T, o map[string]string) []string {
	t.Helper()
	all := map[string]string{"app.py": "from flask import Flask, request, send_from_directory\nfrom o import files\napp = Flask(__name__)\ndef serve(root):\n    return send_from_directory(root, request.args['n'])\n@app.get('/f')\ndef f():\n    page = serve('/srv')\n    files.note(1)\n    return page\n"}
	maps.Copy(all, o)
	r, err := Analyze(pythonFixture(t, all), "")
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, u := range r.Uses {
		if u.Kind == "path_traversal_candidate" {
			text, err := json.MarshalIndent(u, "", " ")
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, string(text))
		}
	}
	return out
}

// TestPythonConfigRootRecords holds that the record of a directory without its root is the same in
// every field, whether the reader stops at a call while it reads the handler or while it reads the
// methods that the handler calls.
func TestPythonConfigRootRecords(t *testing.T) {
	const object = "class Files:\n    def note(self, a):\n        return a\nfiles = Files()\n"
	kept := leftRecords(t, map[string]string{"o.py": object})
	first := leftRecords(t, map[string]string{"o/__init__.py": "", "o/files.py": "def note(*a):\n    return a\n"})
	later := leftRecords(t, map[string]string{"o.py": strings.Replace(object, "self, a", "self, *a", 1)})
	if len(first) != 1 || !slices.Equal(first, later) {
		t.Errorf("records differ: %s\n%s", first, later)
	}
	if !strings.Contains(first[0], "input_facts") || strings.Contains(first[0], analysis.PathGuardFrameworkRoot) || !strings.Contains(first[0], "Directory of send_from") {
		t.Errorf("record without a root = %s", first[0])
	}
	if len(kept) != 1 || !strings.Contains(kept[0], analysis.PathGuardFrameworkRoot) {
		t.Errorf("record of a call that is followed = %s", kept)
	}
}

// TestPythonConfigRootPaths holds that each record keeps its own path when the handler and a method
// that it calls reach one operation, in an entry with a call that is not followed.
func TestPythonConfigRootPaths(t *testing.T) {
	r := pythonReport(t, map[string]string{"app.py": "from flask import Flask, request, send_from_directory\napp = Flask(__name__)\ndef serve(root):\n    return send_from_directory(root, request.args['n'])\nclass Files:\n    def go(self, v):\n        return serve(v)\n    def note(self, *v):\n        pass\nfiles = Files()\n@app.get('/f')\ndef f():\n    page = serve('/srv')\n    files.go('/b')\n    files.note(1)\n    return page\n"})
	var paths []string
	route := pathUses(r)["/f"].EntryID
	for _, u := range r.Uses {
		if u.Kind == "path_traversal_candidate" && u.EntryID == route {
			paths = append(paths, analysis.CallPathKey(u.CallPath))
			if len(guardKinds(u)) > 0 {
				t.Errorf("guards = %v", guardKinds(u))
			}
		}
	}
	if len(paths) != 2 || paths[0] == paths[1] {
		t.Errorf("paths = %q", paths)
	}
}

// TestPythonConfigRootFailure holds that a method whose reading fails counts as not followed.
func TestPythonConfigRootFailure(t *testing.T) {
	pythonStatementHook = func(_ *pythonModule, n *sitter.Node) {
		if n.Kind() == "pass_statement" {
			panic("stop")
		}
	}
	defer func() { pythonStatementHook = nil }()
	records := leftRecords(t, map[string]string{"o.py": "class Files:\n    def note(self, a):\n        pass\nfiles = Files()\n"})
	if len(records) != 1 || strings.Contains(records[0], analysis.PathGuardFrameworkRoot) {
		t.Errorf("records = %s", records)
	}
}

// TestPythonConfigRootSpread holds that a function with parameters by name only is not entered from a
// call with a spread, also when that call is read alone: the spread can fill any parameter.
func TestPythonConfigRootSpread(t *testing.T) {
	for arguments, want := range map[string]int{"c=request.args['c']": 1, "c=request.args['c'], **g.x": 0} {
		r := pythonReport(t, map[string]string{"app.py": "import os\nfrom flask import Flask, g, request\napp = Flask(__name__)\ndef run(*, c, d=1):\n    os.system(c)\n@app.get('/f')\ndef f():\n    g.t[run(" + arguments + ")] = 1\n    return 'f'\n"})
		routes, records := map[string]bool{}, 0
		for _, e := range r.Entries {
			routes[e.ID] = e.HTTP != nil
		}
		for _, u := range r.Uses {
			if u.Kind == "command_execution_candidate" && routes[u.EntryID] {
				records++
			}
		}
		if records != want {
			t.Errorf("run(%s): %d records of the route, want %d", arguments, records, want)
		}
	}
}

// TestPythonConfigRootFunction holds the rule for a function that the project does not call, whose
// calls are read only once.
func TestPythonConfigRootFunction(t *testing.T) {
	for parameters, want := range map[string]bool{"v, n": true, "v, n, *, k=1": false, "v, *n": false} {
		r := pythonReport(t, map[string]string{"a.py": "from flask import g, send_from_directory\ndef serve(root, n):\n    return send_from_directory(root, n)\ndef z(" + parameters + "):\n    return v\ndef lib(name):\n    z(g.x, name)\n    return serve('/srv', name)\n"})
		records := 0
		for _, u := range r.Uses {
			if u.Kind == "path_traversal_candidate" {
				records++
				if got := slices.Contains(guardKinds(u), analysis.PathGuardFrameworkRoot); got != want {
					t.Errorf("z(%s): framework root %t, want %t", parameters, got, want)
				}
			}
		}
		if records != 1 {
			t.Errorf("z(%s): %d records", parameters, records)
		}
	}
}

// TestPythonConfigRootWalks holds the rule for the records of the second walk (second_walk.go), for
// the calls that it reads alone (statement_calls.go) and for the ways of calls to one operation.
func TestPythonConfigRootWalks(t *testing.T) {
	const file = "from flask import Flask, g, request, send_from_directory\napp = Flask(__name__)\nROOT = '/srv'\ndef serve(root):\n    return send_from_directory(root, request.args['n'])\ndef z(*v):\n    return serve(*v)\n"
	const route = "@app.get('/f')\ndef f():\n    "
	const late = "if g.a:\n        return 1\n    elif g.b:\n        return 2\n    else:\n" // more calls are followed there
	const function = "from flask import g, send_from_directory\ndef serve(root, n):\n    return send_from_directory(root, n)\ndef lib(name):\n    page = serve('/srv', name)\n"
	for _, tc := range []struct {
		name, code string
		records    int
		root       bool
	}{
		{"one way with an open directory", file + route + "if g.a:\n        return serve('/srv')\n    return serve(g.x)\n", 2, false},
		{"one way with an open directory, first", file + route + "if g.a:\n        return serve(g.x)\n    return serve('/srv')\n", 2, false},
		{"two ways with a settled directory", file + route + "if g.a:\n        return serve('/a')\n    return serve('/srv')\n", 2, true},
		{"open directory after more ways than have a record", file + route + late + strings.Repeat("        serve('/a')\n", 24) + "        return serve(g.x)\n", 24, false},
		{"more settled ways than have a record", file + route + late + strings.Repeat("        serve('/a')\n", 25), 24, true},
		{"branch that only the second walk reads", file + route + "m = 'a'.upper()\n    if m == 'A':\n        return serve('/srv')\n    return 1\n", 1, true},
		{"branch that only the second walk reads, with a call that is refused", file + route + "m = 'a'.upper()\n    if m == 'A':\n        return serve('/srv')\n    return z(g.x)\n", 1, false},
		{"open directory that only the second walk reads", file + route + "m = 'a'.upper()\n    if m == 'A':\n        return serve(g.x)\n    return serve('/srv')\n", 2, false},
		{"refused call in a key", file + route + "g.t[z(g.x)] = 1\n    return serve('/srv')\n", 1, false},
		{"refused call in the else of a loop", file + route + "for i in g.t:\n        pass\n    else:\n        z(g.x)\n    return serve('/srv')\n", 1, false},
		{"call of the language with a spread in a key", file + route + "g.t[print(*g.x)] = 1\n    return serve('/srv')\n", 1, true},
		{"function by name only, called with a spread in a key", file + "def ask(*, w):\n    return serve(w)\n" + route + "g.t[ask(**g.x)] = 1\n    return serve('/srv')\n", 1, false},
		{"more calls in keys than are read", file + route + "page = serve('/srv')\n" + strings.Repeat("    g.t[str(1)] = 1\n", 256) + "    g.t[serve(g.x)] = 1\n    return page\n", 1, false},
		{"many calls in keys", file + route + "page = serve('/srv')\n" + strings.Repeat("    g.t[str(1)] = 1\n", 256) + "    return page\n", 1, true},
		{"function with more calls in keys than are read", function + strings.Repeat("    g.t[str(1)] = 1\n", 256) + "    g.t[serve(g.x, name)] = 1\n    return page\n", 1, false},
		{"function with many calls in keys", function + strings.Repeat("    g.t[str(1)] = 1\n", 256) + "    return page\n", 1, true},
		{"local name in a call behind a star", file + route + "ROOT = g.x\n    return [*send_from_directory(ROOT, request.args['n'])]\n", 1, false},
		{"text in a call behind a star", file + route + "return [*send_from_directory('/srv', request.args['n'])]\n", 1, true},
		{"function that a call behind a star names", file + route + "return [*serve('/srv')]\n", 1, false},
		{"function that a call in brackets names", file + route + "return (serve)('/srv')\n", 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"app.py": tc.code})
			entry := ""
			for _, e := range r.Entries {
				if (e.HTTP == nil) == strings.HasPrefix(tc.code, function) {
					entry = e.ID
				}
			}
			records := 0
			for _, u := range r.Uses {
				if u.Kind != "path_traversal_candidate" || u.EntryID != entry {
					continue
				}
				records++
				if got := slices.Contains(guardKinds(u), analysis.PathGuardFrameworkRoot); got != tc.root {
					t.Errorf("framework root %t, want %t", got, tc.root)
				}
				if strings.HasPrefix(tc.name, "branch that only") && !u.Added {
					t.Error("the record of the second walk lost its mark")
				}
				if u.InputFacts == nil && !strings.HasPrefix(tc.code, function) {
					t.Error("no facts about the input")
				}
			}
			if records != tc.records {
				t.Errorf("%d records, want %d", records, tc.records)
			}
		})
	}
}
