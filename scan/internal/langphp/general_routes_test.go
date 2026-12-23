package langphp

import (
	"slices"
	"strings"
	"testing"
)

// outsideEntries returns the entries whose caller was not read.
func outsideEntries(t *testing.T, files map[string]string) (names, records []string) {
	t.Helper()
	report := phpAnalyze(t, phpFixture(t, files), "")
	entry := map[string]string{}
	for _, e := range report.Entries {
		entry[e.ID] = e.Name
		if e.Function != nil || e.HTTP != nil && e.HTTP.Framework == generalFramework {
			names = append(names, e.Name)
		}
	}
	for _, u := range phpUsesOfKind(report, "command_execution_candidate") {
		records = append(records, entry[u.EntryID])
	}
	slices.Sort(names)
	slices.Sort(records)
	return names, records
}

// A route is a path beside a function, whatever the framework is.
func TestGeneralRoutes(t *testing.T) {
	const handler = "<?php\nnamespace App;\nclass A { public function a($r) { exec('ls ' . $r->get('d')); } public function __invoke($r) { exec('ls ' . $r->d); } }\n"
	for _, tc := range []struct{ name, code, want string }{
		{"closure", `$app->get('/a', function ($r) { exec('ls ' . $r->q['d']); });`, "GET /a"},
		{"arrow function", `$app->post('/a', fn($r) => exec('ls ' . $r->d));`, "POST /a"},
		{"class and method", `$app->get('/a', [\App\A::class, 'a']);`, "GET /a"},
		{"one text for class and method", `$app->get('/a', 'A@a');`, "GET /a"},
		{"class that is called", `Router::delete('/a', \App\A::class);`, "DELETE /a"},
		{"list of verbs", `$app->map(['GET', 'POST'], '/a', [new \App\A(), 'a']);`, "GET /a, POST /a"},
		{"verb as an argument", `$r->addRoute('PUT', '/a', [\App\A::class, 'a']);`, "PUT /a"},
		{"verb and path in one text", `$f3->route('GET /a', '\App\A->a');`, "GET /a"},
		{"no verb", `$r->register('/a', [\App\A::class, 'a']);`, "ANY /a"},
		{"array of options", `add_route('v1', '/a', ['methods' => 'GET', 'callback' => [new \App\A(), 'a']]);`, "GET /a"},
		{"group", `$app->group('/v1', function ($g) { $g->get('/a', [\App\A::class, 'a']); });`, "GET /v1/a"},
		{"prefix in a chain", `Route::prefix('v1')->group(function () { Route::get('/a', [\App\A::class, 'a']); });`, "GET /v1/a"},
		{"prefix in an array", `$r->group(['prefix' => 'v1'], function () use ($r) { $r->get('a', 'A@a'); });`, "GET /v1/a"},
		{"handler later in the chain", `$r->add('a', '/a')->controller([\App\A::class, 'a'])->methods(['POST']);`, "POST /a"},
		{"path from a constant", `const P = '/a'; class R { const Q = '/b'; } $app->get(R::Q, [\App\A::class, 'a']);`, "GET /b"},
		{"table", `return ['/a' => [\App\A::class, 'a'], '/b' => 5];`, "ANY /a"},
		{"list of a table", `$routes = [['GET', '/a', [\App\A::class, 'a']]];`, "GET /a"},
		{"regular expression in the path", `$app->get('/a/{id:\d+}', [\App\A::class, 'a']);`, `GET /a/{id:\d+}`},

		{"NO: value of a cache", `$v = $cache->get('/a', function ($i) { return 1; });`, ""},
		{"NO: key of a cache", `$cache->get('menu', function ($i) { return 1; });`, ""},
		{"NO: regular expression", `preg_replace_callback('/ab/', function ($m) { return $m[0]; }, $s); Str::replace('/\d+/', fn($m) => $m[0], $s);`, ""},
		{"NO: request of a client", `$http->get('/a', ['query' => 1]); $http->get('/a')->then([new \App\A(), 'b']);`, ""},
		{"NO: path without a function", `path_join('/a', $x); $fs->read('/a');`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"src/A.php": handler, "index.php": "<?php\n" + tc.code}
			names, records := outsideEntries(t, files)
			names = slices.DeleteFunc(names, func(n string) bool { return strings.HasPrefix(n, "function ") })
			if got := strings.Join(names, ", "); got != tc.want {
				t.Errorf("routes %q, want %q", got, tc.want)
			}
			if tc.want != "" && !strings.Contains(strings.Join(records, ", "), tc.want) {
				t.Errorf("records under %q, want %q", records, tc.want)
			}
		})
	}
}

// The path of an attribute belongs to the method below it, the one of the class to all.
func TestGeneralRouteAttributes(t *testing.T) {
	for _, tc := range []struct{ name, code, want string }{
		{"verb as a name", `class A { #[Get('/a')] public function a($d) { exec($d); } }`, "GET /a"},
		{"named path", `class A { #[Route(path: '/a', methods: ['POST'])] public function a($d) { exec($d); } }`, "POST /a"},
		{"prefix of the class", `#[Prefix('v1')] class A { #[Get('a')] public function a($d) { exec($d); } }`, "GET /v1/a"},
		{"class that is called", `#[Route('/a')] class A { public function __invoke($d) { exec($d); } }`, "ANY /a"},
		{"other attribute", `class A { #[Query('a')] public function a($d) { exec($d); } }`, "function A::a (a.php:2)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if names, records := outsideEntries(t, map[string]string{"a.php": "<?php\n" + tc.code}); strings.Join(names, ", ") != tc.want || strings.Join(records, ", ") != tc.want {
				t.Errorf("entries %q, records %q, want %q", names, records, tc.want)
			}
		})
	}
}

func TestPHPPathText(t *testing.T) {
	for text, want := range map[string]bool{
		"/": true, "/a/{id}": true, "/a[/{id}]": true, `/a/(?P<id>\d+)`: true, `/{a:[a-z]{2}}`: true,
		"": false, "a": false, "//host/a": false, `/^a$/`: false, `/a b/`: false, `/(a|b)+/i`: false,
	} {
		if got := phpPathText(text); got != want {
			t.Errorf("phpPathText(%q) = %v", text, got)
		}
	}
}

// The walk of the file leaves the body of a handler to its route.
func TestGeneralRouteOfAFileEntry(t *testing.T) {
	_, records := outsideEntries(t, map[string]string{"index.php": "<?php\n$app->get('/a', function () { exec('ls ' . $_GET['d']); });\nexec('id ' . $_GET['u']);"})
	if want := []string{"FILE /index.php", "GET /a"}; !slices.Equal(records, want) {
		t.Errorf("records under %q, want %q", records, want)
	}
}

// A closure whose body only registers routes on its own parameters is the body of a group, not
// the handler of a route, also when the reader records none of its routes: their targets name
// no function of the project. Every other closure stays a handler.
func TestGeneralRouteGroupBody(t *testing.T) {
	const handler = "<?php\nnamespace App;\nclass A { public function a($r) { exec('ls ' . $r->get('d')); } }\n"
	for _, tc := range []struct{ name, code, want string }{
		{"static group on its parameter", `Gate::scope('/', function (Builder $routes) {
    $routes->connect('/articles', ['target' => 'articles', 'do' => 'index']);
    $routes->connect('/articles/{id}', ['target' => 'articles', 'do' => 'view']);
});`, ""},
		{"nested group", `Gate::scope('/', $options, function ($routes) use ($options) {
    $routes->resources('articles', $options, function ($routes) {
        $routes->connect('/feed', 'Feed.show');
    });
    $routes->scope('/admin', function ($admin) {
        $admin->connect('/users', ['target' => 'users']);
    });
});`, ""},
		{"group with a read route keeps its prefix", `Gate::scope('/v2', function ($r) { $r->connect('/x', ['target' => 'x']); $r->get('/a', [\App\A::class, 'a']); });`, "GET /v2/a"},
		{"group closure in a variable", `$cb = function ($r) { $r->connect('/x', ['target' => 'x']); }; Gate::scope('/', $cb);`, ""},
		{"group with a value taken by reference", `Gate::scope('/', function ($r) use (&$o) { $r->connect('/x', ['target' => 'x', 'with' => $o]); });`, ""},
		{"group with a target in a nowdoc text", "Gate::scope('/', function ($r) { $r->connect('/x', ['target' => <<<'T'\nArticles.index\nT]); });", ""},
		{"group with a closure that takes a value it took with use", `Gate::scope('/', function ($r) use ($o) { $r->connect('/x', ['target' => 'x']); $r->fallback(function () use ($o) { return $o; }); });`, ""},
		{"group with joined texts, a class name, a constant and a text in double quotes", `Gate::scope('/', function ($r) { $r->connect('/x' . '/y', ['target' => X::class, 'mode' => MODE, 'name' => "x"]); });`, ""},
		{"group whose route is a group body", `Gate::scope('/v1', function ($r) { $r->register('/a', function ($g) { $g->connect('/b', ['target' => 'b']); }); });`, ""},
		{"real group inside a group on the object of the call", `$app->group('/v1', function () use ($app) { $app->group('/admin', function ($a) { $a->connect('/x', ['target' => 'x']); }); });`, ""},
		{"group in a group, given as a closure in a variable", "$cb = function ($r) { $r->register('/a', function ($g) { $g->connect('/b', ['target' => 'b']); }); };\nGate::scope('/v1', $cb);", ""},
		{"group with named arguments", `Gate::scope(path: '/', callback: function ($r) { $r->connect('/x', ['target' => 'x']); });`, ""},
		{"registration followed by a chain", `Gate::scope('/', function ($r) { $r->connect('/x', ['target' => 'x'])->setPass(['id']); });`, ""},
		{"registration at the end of a chain", `Gate::scope('/', function ($r) { $r->prefix('v1')->connect('/x', ['target' => 'x']); });`, ""},
		{"group that only calls its parameter otherwise", `Gate::scope('/', function ($r) { $r->setExtensions(['json']); $r->connect('/x', 'X.show'); $r->fallbacks(); });`, ""},
		{"group with a comment, static and with a return type", "Gate::scope('/', static function ($r): void {\n    // the pages\n    $r->connect('/x', ['target' => 'x']);\n});", ""},
		{"group whose call may have no object", `Gate::scope('/', function ($r) { $r?->connect('/x', ['target' => 'x']); });`, ""},
		{"group under an object in a field", `class K { function boot() { $this->router->scope('/', function ($r) { $r->connect('/x', ['target' => 'x']); }); } }`, ""},
		{"group under a class with a namespace", `\App\Gate::scope('/', function ($r) { $r->connect('/x', ['target' => 'x']); });`, ""},

		{"handler that registers nothing", `Gate::register('/a', function ($r) { exec('ls ' . $r->q['d']); });`, "ANY /a"},
		{"handler that redirects on its parameter", `Gate::register('/a', function ($req, $res) { $res->redirect('/b', 301); exec('ls ' . $req->d); });`, "ANY /a"},
		{"handler that returns what its parameter gives", `Gate::register('/a', function ($req, $res) { exec('ls ' . $req->d); return $res->render('/a.html', ['d' => 1]); });`, "ANY /a"},
		{"handler that registers on another object", `Gate::register('/a', function ($r) use ($hub) { $hub->connect('/b', ['target' => 'b']); exec('ls ' . $r->d); });`, "ANY /a"},

		// An argument that reads when the code runs makes a handler, without a verb too.
		{"handler that only calls its parameters and reads one in an argument", `Gate::register('/a', function ($req, $res) { $res->render('/a.html', ['id' => $req->id]); });`, "ANY /a"},
		{"handler with a dangerous call in an argument", `Gate::register('/a', function ($res) { $res->render('/a.html', ['out' => exec('ls ' . $_GET['d'])]); });`, "ANY /a"},
		{"handler with a new object in an argument", `Gate::register('/a', function ($res) { $res->render('/a.html', ['at' => new Clock()]); });`, "ANY /a"},
		{"handler with a command in an argument", "Gate::register('/a', function ($res) { $res->render('/a.html', ['ls' => `ls`]); });", "ANY /a"},
		{"handler with a superglobal in an argument", `Gate::register('/a', function ($res) { $res->render('/a.html', ['d' => $_GET['d']]); });`, "ANY /a"},
		{"handler with a static call in an argument", `Gate::register('/a', function ($res) { $res->render('/a.html', ['d' => Input::get('d')]); });`, "ANY /a"},
		{"handler that reads a field of a value it took with use", `Gate::register('/a', function ($res) use ($req) { $res->render('/a.html', ['id' => $req->id]); });`, "ANY /a"},
		{"handler that hands over a closure taking its parameter", `Gate::register('/a', function ($req, $res) { $res->render('/a.html', ['d' => 1]); $res->after(function () use ($req) { exec('ls ' . $req->d); }); });`, "ANY /a"},
		{"handler that hands over an arrow function", `Gate::register('/a', function ($req, $res) { $res->render('/a.html', ['d' => 1]); $res->after(fn () => exec('ls ' . $req->d)); });`, "ANY /a"},
		{"handler with a variable call name", `Gate::register('/a', function ($res) { $m = 'render'; $res->$m('/a.html', ['d' => 1]); });`, "ANY /a"},
		{"handler whose only call has a variable name", `Gate::register('/a', function ($res) use ($m) { $res->$m('/a.html', ['d' => 1]); });`, "ANY /a"},
		{"handler with include in an argument", `Gate::register('/a', function ($res) { $res->render('/a.html', ['d' => include 'x.php']); });`, "ANY /a"},
		{"handler that hands its own parameter whole", `Gate::register('/a', function ($req, $res) { $res->render('/a.html', $req); });`, "ANY /a"},
		{"handler that hands its own parameter in an array", `Gate::register('/a', function ($req, $res) { $res->render('/a.html', ['req' => $req]); });`, "ANY /a"},
		{"handler that hands a superglobal whole", `Gate::register('/a', function ($res) { $res->render('/a.html', ['get' => $_GET]); });`, "ANY /a"},
		{"handler that hands $this", `class K { function boot() { Gate::register('/a', function ($res) { $res->render('/a.html', ['self' => $this]); }); } }`, "ANY /a"},
		{"handler with a variable in a text in double quotes", `Gate::register('/a', function ($req, $res) { $res->render('/a.html', ['d' => "x $req"]); });`, "ANY /a"},
		{"handler with a function call in an argument", `Gate::register('/a', function ($res) { $res->render('/a.html', ['d' => file_get_contents('php://input')]); });`, "ANY /a"},
		{"handler with yield in an argument", `Gate::register('/a', function ($res) { $res->render('/a.html', ['d' => yield]); });`, "ANY /a"},

		// A call that names a verb or a route is a route, whatever its closure calls.
		{"verb: cookie with a path and a domain", `$app->post('/login', function ($req, $res) { exec('ls ' . $req->d); $res->setCookie('sid', $req->sid, 0, '/', 'example.com'); });`, "POST /login"},
		{"verb: download of a path under a name", `$app->get('/dl', function ($req, $res) { exec('ls ' . $req->d); $res->download('/files/report.pdf', 'report.pdf'); });`, "GET /dl"},
		{"verb: redirect with a text", `$app->get('/a', function ($req, $res) { exec('ls ' . $req->d); $res->redirect('/b', 'refresh'); });`, "GET /a"},
		{"verb: template and data, then a chain", `$app->get('/a', function ($req, $res) { exec('ls ' . $req->d); $res->render('/a.html', ['d' => 1])->send(); });`, "GET /a"},
		{"verb: template and data under a condition", `$app->get('/a', function ($req, $res) { if ($req->x) { $res->render('/a.html', ['d' => 1]); } exec('ls ' . $req->d); });`, "GET /a"},
		{"verb in the text of the path", `Hub::route('GET /a', function () { exec('ls ' . $_GET['d']); Hub::render('/a.php', ['d' => 1]); });`, "GET /a"},
		{"verb: template on the object of the call", `$app->get('/a', function () use ($app) { exec('ls ' . $_GET['d']); $app->render('/a.php', array('d' => 1)); });`, "GET /a"},
		{"verb in an argument", `$app->map(['GET'], '/a', function ($res) { exec('ls ' . $_GET['d']); $res->render('/a.html', ['d' => 1]); });`, "GET /a"},
		{"verb: only a call on its parameter", `$app->get('/a', function ($res) { $res->render('/a.html', ['d' => 1]); });`, "GET /a"},
		{"word for a route", `Hub::route('/a', function () { exec('ls ' . $_GET['d']); Hub::render('/a.php', ['d' => 1]); });`, "ANY /a"},
		{"word for a route: only a call on its parameter", `Hub::route('/a', function ($res) { $res->render('/a.html', ['d' => 1]); });`, "ANY /a"},

		// Without a verb: any statement that is no call on a parameter makes a handler.
		{"handler that reads its parameter beside a cookie path", `Gate::register('/login', function ($req, $res) { exec('ls ' . $req->d); $res->setCookie('sid', $req->sid, 0, '/', 'example.com'); });`, "ANY /login"},
		{"handler that hands its parameter on", `Gate::register('/a', function ($req, $res) { $res->render('/a.html', ['d' => 1]); exec('ls ' . read($req)); });`, "ANY /a"},
		{"handler that reads its parameter in an arrow function", `Gate::register('/a', function ($req, $res) { $res->render('/a.html', ['d' => 1]); array_map(fn ($k) => exec('ls ' . $req->d . $k), [1]); });`, "ANY /a"},
		{"handler whose inner closure takes its parameter over", `Gate::register('/a', function ($res) { $res->render('/a.html', ['d' => 1]); $later = function () use ($res) { exec('ls ' . $res->d); }; });`, "ANY /a"},
		{"handler that uses a result of the object of the call", `Gate::register('/a', function () { exec('ls ' . Gate::input('d')); Gate::render('/a.php', ['d' => 1]); });`, "ANY /a"},
		{"handler with a registration in a function inside", `Gate::register('/a', function ($r) { exec('ls ' . $r->d); $later = function () { Gate::connect('/p', ['target' => 'p']); }; });`, "ANY /a"},
		{"handler with a plain call beside a template", `Gate::register('/a', function ($res) { exec('ls ' . $_GET['d']); $res->render('/a.html', ['d' => 1]); });`, "ANY /a"},
		{"handler with a plain call beside a call on the class", `Gate::register('/a', function () { exec('ls ' . $_GET['d']); Gate::render('/a.php', ['d' => 1]); });`, "ANY /a"},
		{"handler with a plain call beside a cookie path", `Gate::register('/a', function ($res) { exec('ls ' . $_GET['d']); $res->setCookie('sid', 'x', 0, '/', 'example.com'); });`, "ANY /a"},
		{"handler with a plain call beside a log line", `Gate::register('/a', function ($log) { exec('ls ' . $_GET['d']); $log->info('/a', ['ip' => 1]); });`, "ANY /a"},
		{"handler with a plain call beside a check", `Gate::register('/a', function ($req) { $req->validate('/rules', ['d' => 'required']); exec('ls ' . $_POST['d']); });`, "ANY /a"},
		{"handler with a static variable", `Gate::register('/a', function ($req, $res) { static $n = 0; exec('ls ' . $_GET['d']); $res->render('/a.html', ['d' => 1]); });`, "ANY /a"},
		{"handler given to a plain function", `add_route('/a', function ($req, $res) { exec('ls ' . $_GET['d']); $res->render('/a.html', ['d' => 1]); });`, "ANY /a"},
		{"handler given to a new object", `new Route('/a', function ($res) { exec('ls ' . $_GET['d']); $res->render('/a.html', ['d' => 1]); });`, "ANY /a"},
		{"handler that assigns", `Gate::register('/a', function ($req, $res) { $id = $req->id; $res->render('/a.html', ['d' => 1]); });`, "ANY /a"},
		{"handler under a condition", `Gate::register('/a', function ($res) { if (LIVE) { $res->render('/a.html', ['d' => 1]); } });`, "ANY /a"},
		{"handler that prints", `Gate::register('/a', function ($res) { echo 'a'; $res->render('/a.html', ['d' => 1]); });`, "ANY /a"},
		{"handler that returns the result", `Gate::register('/a', function ($res) { return $res->render('/a.html', ['d' => 1]); });`, "ANY /a"},
		{"handler that prints the result", `Gate::register('/a', function ($res) { echo $res->render('/a.html', ['d' => 1]); });`, "ANY /a"},
		{"handler that keeps the result", `Gate::register('/a', function ($res) { $out = $res->render('/a.html', ['d' => 1]); });`, "ANY /a"},
		{"handler that returns nothing", `Gate::register('/a', function ($res) { $res->render('/a.html', ['d' => 1]); return; });`, "ANY /a"},

		// An object that is no parameter of the closure is no proof: a field, the class, the
		// object of the call around it, also when the closure reads from it.
		{"handler on an object in a field that it reads", `class K { function boot() { $this->app->add('/a', function () { exec('ls ' . $this->app->request->d); $this->app->render('/a.html', ['d' => 1]); }); } }`, "ANY /a"},
		{"handler on an object in a field", `class K { function boot() { $this->app->add('/a', function () { $this->app->render('/a.html', ['d' => 1]); }); } }`, "ANY /a"},
		{"handler on static that it reads", `class K { static function boot() { static::add('/a', function () { $id = static::input('id'); passthru('ls ' . $id); static::render('/a.php', ['id' => $id]); }); } }`, "ANY /a"},
		{"handler on self that reads a static field", `class K { static $in; static function boot() { self::add('/a', function () { $id = self::$in['id']; passthru('ls ' . $id); self::render('/a.php', ['id' => $id]); }); } }`, "ANY /a"},
		{"handler on self", `class K { static function boot() { self::add('/a', function () { self::render('/a.php', ['d' => 1]); }); } }`, "ANY /a"},
		{"handler whose inner closure reads the class", `Gate::register('/a', function () { $f = function () { return Gate::input('d'); }; passthru('ls ' . $f()); Gate::render('/a.php', ['d' => 1]); });`, "ANY /a"},
		{"handler whose inner closure reads $this", `class K { function boot() { $this->add('/a', function () { $f = function () { return $this->req->id; }; passthru('ls ' . $f()); $this->render('/a.html', ['d' => 1]); }); } }`, "ANY /a"},
		{"handler that reads the class under another spelling", `Gate::register('/a', function () { exec('ls ' . \Gate::input('d')); Gate::render('/a.php', ['d' => 1]); });`, "ANY /a"},
		{"handler that reads the class in small letters", `Gate::register('/a', function () { exec('ls ' . gate::input('d')); Gate::render('/a.php', ['d' => 1]); });`, "ANY /a"},
		{"handler on the class", `Gate::register('/a', function () { Gate::render('/a.php', ['d' => 1]); });`, "ANY /a"},
		{"handler on an object it takes over", `Gate::register('/a', function () use ($res) { $res->render('/a.html', ['d' => 1]); });`, "ANY /a"},
		{"handler on a field of its parameter", `Gate::register('/a', function ($c) { $c->view->render('/a.html', ['d' => 1]); });`, "ANY /a"},
		{"handler on what a function gives", `Gate::register('/a', function ($res) { view($res)->render('/a.html', ['d' => 1]); });`, "ANY /a"},

		// Reads that are no use of the name: another statement beside them makes the handler.
		{"handler that reads its parameters by their names", `Gate::register('/a', function ($req, $res) { $all = compact('req'); passthru('ls ' . $all['req']->d); $res->render('/a.html', ['d' => 1]); });`, "ANY /a"},
		{"handler that reads its arguments as a list", `Gate::register('/a', function () { $a = func_get_args(); passthru('ls ' . $a[0]->d); Gate::render('/a.php', ['d' => 1]); });`, "ANY /a"},
		{"handler whose parameter fills a variable", `Gate::register('/a', function ($req, $res) { $req->body($b); passthru('ls ' . $b); $res->render('/a.html', ['d' => 1]); });`, "ANY /a"},

		// Without a verb and only calls on its parameters: the call itself is no registration.
		{"handler with a path alone", `Gate::register('/a', function ($res) { $res->redirect('/b', 301); });`, "ANY /a"},
		{"handler with two paths", `Gate::register('/a', function ($res) { $res->redirect('/b', '/c'); });`, "ANY /a"},
		{"handler with a variable after the path", `Gate::register('/a', function ($res) use ($data) { $res->render('/a.html', $data); });`, "ANY /a"},
		{"handler with a target before the path", `Gate::register('/a', function ($res) { $res->header('Location', '/b'); });`, "ANY /a"},
		{"handler with a closure and no path", `Gate::register('/a', function ($res) { $res->stream(function ($out) { $out->write('/a', 'b'); }); });`, "ANY /a"},
		{"handler whose arrow function gives the result", `Gate::register('/a', function ($res) { $send = fn () => $res->render('/a.html', ['d' => 1]); });`, "ANY /a"},
		{"handler that is a function with a name", `function show($res) { $res->render('/a.html', ['d' => 1]); } Gate::register('/a', 'show');`, "ANY /a"},
		{"handler without a statement", `Gate::register('/a', function ($res) { });`, "ANY /a"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"src/A.php": handler, "index.php": "<?php\n" + tc.code}
			names, records := outsideEntries(t, files)
			names = slices.DeleteFunc(names, func(n string) bool { return strings.HasPrefix(n, "function ") })
			if got := strings.Join(names, ", "); got != tc.want {
				t.Errorf("routes %q, want %q", got, tc.want)
			}
			// A row with exec has a record, and it is under the route.
			if tc.want != "" && strings.Contains(tc.code, "exec(") && !strings.Contains(strings.Join(records, ", "), tc.want) {
				t.Errorf("records under %q, want %q", records, tc.want)
			}
		})
	}
}

// NO, LIMIT. What the group rule does not tell apart, each row with the result of today.
func TestGeneralRouteGroupBodyLimits(t *testing.T) {
	for _, tc := range []struct{ name, code, want string }{
		// Handlers that are taken for a group body: no verb, no word for a route, a body made
		// only of calls on its own parameters, and one of them with a path and a target.
		{"handler that only calls its parameter", `Gate::register('/a', function ($res) { $res->render('/a.html', ['d' => 1]); });`, ""},
		{"handler that only calls its parameter with a value it took with use", `Gate::register('/a', function ($res) use ($d) { $res->render('/a.html', ['d' => $d]); });`, ""},
		{"handler that only sets a cookie with a path and a domain", `Gate::register('/a', function ($res) { $res->setCookie('sid', 'x', 0, '/', 'example.com'); });`, ""},
		{"handler that only writes a log line", `Gate::register('/a', function ($log) { $log->info('/a', ['ip' => 1]); });`, ""},
		{"handler that only checks and renders", `Gate::register('/a', function ($req, $res) { $req->validate('/rules', ['d' => 'required']); $res->send('ok'); });`, ""},
		{"handler with a path and a closure that only calls its parameter", `Gate::register('/a', function ($res) { $res->stream('/a', function ($out) { $out->write('/a', 'b'); }); });`, ""},
		{"handler given to a plain function", `add_route('/a', function ($res) { $res->render('/a.html', ['d' => 1]); });`, ""},
		{"handler given to a new object", `new Route('/a', function ($res) { $res->render('/a.html', ['d' => 1]); });`, ""},
		{"handler under a verb the reader cannot read", `$app->map([Request::METHOD_GET], '/a', function ($res) { $res->render('/a.html', ['d' => 1]); });`, ""},
		{"handler taken for a group inside a group on the object of the call", `$app->group('/v1', function () use ($app) { $app->register('/a', function ($res) { $res->render('/a.html', ['d' => 1]); }); });`, ""},
		{"handler taken for a group inside a group that makes another call", `Gate::scope('/v1', function ($r) { $r->use(new Auth()); $r->register('/a', function ($res) { $res->render('/a.html', ['d' => 1]); }); });`, ""},

		// Group bodies that stay the handler of a route.
		{"group in an arrow function", `Gate::scope('/', fn ($r) => $r->connect('/x', ['target' => 'x']));`, "ANY /"},
		{"group whose routes have no slash", `Gate::scope('/', function ($r) { $r->connect('articles', ['target' => 'x']); });`, "ANY /"},
		{"group in a group without a path", `Gate::scope('/', $options, function ($routes) use ($options) {
    $routes->resources('articles', $options, function ($routes) {
        $routes->connect('/feed', 'Feed.show');
    });
});`, "ANY /"},
		{"group whose paths are built", `Gate::scope('/', function ($r) { foreach (['a', 'b'] as $n) { $r->connect('/' . $n, ['target' => $n]); } });`, "ANY /"},
		{"group whose target is built", `Gate::scope('/', function ($r) use ($opts) { $r->connect('/x', ['target' => 'x'] + $opts); });`, "ANY /"},
		{"group with new in an argument", `Gate::scope('/', function ($r) { $r->registerMiddleware('csrf', new Csrf(['x' => 1])); $r->connect('/x', ['target' => 'x']); });`, "ANY /"},
		{"group that takes the outer router with use", `Gate::scope('/', function ($r) { $r->scope('/admin', function () use ($r) { $r->connect('/x', ['target' => 'x']); }); });`, "ANY /admin"},
		{"group that keeps a result", `Gate::scope('/', function ($r) { $x = $r->connect('/x', ['target' => 'x']); });`, "ANY /"},
		{"group that hands its parameter on", `Gate::scope('/', function ($r) { $r->connect('/x', ['target' => 'x']); more_routes($r); });`, "ANY /"},
		{"group under a condition", `Gate::scope('/', function ($r) { if (DEBUG) { $r->connect('/x', ['target' => 'x']); } });`, "ANY /"},
		{"group on the object of the call", `$app->group('/v1', function () use ($app) { $app->register('/a', ['target' => 'a']); });`, "ANY /v1"},
		{"group on $this", `class K { function boot() { $this->scope('/', function () { $this->connect('/x', ['target' => 'x']); }); } }`, "ANY /"},
		{"group on an object in a field", `class K { function boot() { $this->router->scope('/', function () { $this->router->connect('/x', ['target' => 'x']); }); } }`, "ANY /"},
		{"group on a field of its parameter", `Gate::scope('/', function ($app) { $app->router->connect('/x', ['target' => 'x']); });`, "ANY /"},
		{"group on the class", `Gate::scope('/', function () { Gate::connect('/x', ['target' => 'x']); });`, "ANY /"},
		{"group under a word for a route", `Gate::route('/v1', function ($r) { $r->connect('/x', ['target' => 'x']); });`, "ANY /v1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			names, _ := outsideEntries(t, map[string]string{"index.php": "<?php\n" + tc.code})
			names = slices.DeleteFunc(names, func(n string) bool { return strings.HasPrefix(n, "function ") })
			if got := strings.Join(names, ", "); got != tc.want {
				t.Errorf("routes %q, want %q", got, tc.want)
			}
		})
	}
}

// A group body is no route and its arguments read nothing, but a closure handed over in it
// keeps the records of its dangerous calls: under the function, as a closure handed to a
// call that was not read.
func TestGeneralRouteGroupBodyKeepsItsRecords(t *testing.T) {
	_, records := outsideEntries(t, map[string]string{"index.php": "<?php\nGate::scope('/', function ($routes) { $routes->connect('/a', ['target' => 'a']); $routes->fallback(function () { exec('ls ' . $_GET['d']); }); });\n"})
	if want := "function (no name) (index.php:2)"; !slices.Contains(records, want) || slices.Contains(records, "ANY /") {
		t.Errorf("records under %q, want one under %q and none under a route", records, want)
	}
}

// Of several functions in one call the handler is the one under the name handler, else the
// first without a name, else the only one under other names (parse.ChooseHandler).
func TestTheHandlerOfACallWithNamedFunctionsPHP(t *testing.T) {
	const functions = "<?php\nfunction show($r) { exec('ls ' . $r->d); }\nfunction audit($r) { exec('ps ' . $r->d); }\n$list = ['x' => 1];\n"
	for _, tc := range []struct{ code, want string }{
		{`$app->get('/a', guard: 'audit', handler: 'show');`, "show"},
		{`$app->get('/a', handler: 'show', guard: 'audit');`, "show"},
		{`$app->get('/a', 'audit', handler: 'show');`, "show"},
		{`$app->get('/a', 'show', guard: 'audit');`, "show"},
		{`$app->get('/a', ['guard' => 'audit', 'handler' => 'show']);`, "show"},
		{`$app->get('/a', ['guard' => 'audit', show(...)]);`, "show"},
		{`$app->get('/a', guard: 'audit', handler: ['run' => 'show']);`, "show"},
		{`$app->get('/a', handler: 'show', options: ['prefix' => 'v1']);`, "show"},
		{`return ['/a' => ['guard' => 'audit', 'handler' => 'show']];`, "show"},
		{`$app->get('/a', run: 'show');`, "show"},
		{`$app->get('/a', ['run' => 'show', 'x' => 5]);`, "show"},
		{`$app->get('/a', 'text', 5, null, ['x' => 1], $list, run: 'show');`, "show"},
		{`$app->get('/a', [\Pkg\X::class, 'm'], handler: 'show', guard: 'audit');`, "show"},
		{`$app->get('/a', 'show', $unknown);`, "show"},
		{`$app->get('/a', $unknown, 'show');`, "show"},
		{`$app->get('/a', 'show', view: $tpl);`, "show"},
		{`$app->get('/a', 'show', view: 'audit');`, "show"},
		{`$app->get('/a', 'show', callback: 'audit');`, "show"},
		{`return ['/a' => ['uses' => 'show', 'controller' => $x]];`, "show"},
		{`return ['/a' => ['uses' => 'show', 'as' => 'show']];`, "show"},
		{`$app->get('/a', ['timeout' => $t], uses: 'show');`, "show"},
		{`$app->get('/a', ['where' => ['id' => '\d+']], uses: 'show');`, "show"},
		{`$app->get('/a', [5, 'text'], uses: 'show');`, "show"},
		{`$app->get('/a', [$x, $y], uses: 'show');`, "show"},
		{`$app->get('/a', ['x' => $x, 'y' => 'm'], uses: 'show');`, "show"},

		// A function directly in the array counts before one nested deeper.
		{`add_route('v1', '/a', ['methods' => 'GET', 'callback' => 'show', 'args' => ['id' => ['validate_callback' => 'audit']]]);`, "show"},
		{`add_route('v1', '/a', ['args' => ['id' => ['validate_callback' => 'audit']], 'methods' => 'GET', 'callback' => 'show']);`, "show"},
		{`add_route('v1', '/a', ['callback' => 'show', 'args' => ['id' => ['validate_callback' => 'audit'], 'x' => ['validate_callback' => function ($v) { return $v; }]]]);`, "show"},
		{`add_route('v1', '/a', ['methods' => 'GET', 'args' => ['id' => ['run' => 'show']]]);`, "show"},
		{`$app->get('/a', ['x' => ['run' => 'show'], 'y' => ['z' => ['check' => 'audit']]]);`, "show"},
		// The arguments of the call stand side by side, whatever is nested in them.
		{`$app->get('/a', options: ['uses' => 'show'], guard: 'audit');`, ""},
		{`$app->get('/a', guard: ['x' => 'audit'], uses: 'show');`, ""},
		{`$app->get('/a', view: $t, options: ['run' => 'show']);`, "show"},
		{`add_route('v1', '/a', ['callback' => 'show', 'schema' => 'audit', 'args' => ['id' => ['run' => 'show']]]);`, ""},
		{`add_route('v1', '/a', ['callback' => $unknown, 'args' => ['id' => ['validate_callback' => 'audit']]]);`, ""},
		{`add_route('v1', '/a', ['callback' => [\Pkg\X::class, 'm'], 'args' => ['check' => 'audit']]);`, ""},

		// LIMIT: a word other than handler says nothing.
		{`$app->get('/a', 'audit', view: 'show');`, "audit"},
		{`$app->get('/a', ['options' => ['uses' => 'show'], 'guard' => 'audit']);`, "audit"},
		{`$app->get('/a', ['callback' => $unknown], guard: 'audit');`, "audit"},
		{`return ['/a' => ['uses' => 'show', 'view' => 'audit']];`, ""},

		{`$pair = [\Pkg\X::class, 'm']; $app->get('/a', $pair, guard: 'audit');`, ""},
		{`$app->get('/a', Other::class, guard: 'audit');`, ""},
		{`$app->get('/a', ['run' => 'show', 'x' => 'audit'], guard: 'audit');`, ""},
		// Two names that say nothing, or a handler that is not read: no function is it.
		{`$app->get('/a', run: 'show', guard: 'audit');`, ""},
		{`$app->get('/a', ['run' => 'show', 'x' => 'audit']);`, ""},
		{`$app->get('/a', [\Pkg\X::class, 'm'], guard: 'audit');`, ""},
		{`$app->get('/a', \Pkg\X::class, guard: 'audit');`, ""},
		{`$app->get('/a', 'Pkg\X@m', guard: 'audit');`, ""},
		{`$app->get('/a', new \Pkg\X(), guard: 'audit');`, ""},
		{`$app->get('/a', $unknown, guard: 'audit');`, ""},
		{`$app->get('/a', $x->m, guard: 'audit');`, ""},
		{`$app->get('/a', handler: [\Pkg\X::class, 'm'], guard: 'audit');`, ""},
		{`$app->get('/a', 'audit', handler: $unknown);`, ""},
		{`$app->get('/a', ['guard' => 'audit', 'handler' => [\Pkg\X::class, 'm']]);`, ""},
		{`$app->get('/a', ['handler' => $unknown], guard: 'audit');`, ""},
		{`return ['/a' => ['guard' => 'audit', 'handler' => $unknown]];`, ""},
		{`$app->get('/a', 'show', 'audit');`, "show"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			report := phpAnalyze(t, phpFixture(t, map[string]string{"index.php": functions + tc.code}), "")
			names, got := map[string]string{}, []string{}
			for _, c := range report.Callables {
				names[c.ID] = c.Name
			}
			for _, e := range report.Entries {
				for _, b := range report.DispatchBindings {
					if b.EntryID == e.ID && e.HTTP != nil && strings.HasSuffix(e.Name, " /a") {
						got = append(got, names[b.CallableID])
					}
				}
			}
			if strings.Join(got, ", ") != tc.want {
				t.Errorf("handlers %q, want %q", got, tc.want)
			}
		})
	}
}
