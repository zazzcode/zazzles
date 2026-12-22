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

// A closure that registers routes is the body of a group, not the handler of a route, also
// when the reader records none of its routes: their targets name no function of the
// project. A closure that registers nothing stays a handler.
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
		{"group in a group without a path", `Gate::scope('/', $options, function ($routes) use ($options) {
    $routes->resources('articles', $options, function ($routes) {
        $routes->connect('/feed', 'Feed.show');
    });
});`, ""},
		{"group on the object of the call", `$app->group('/v1', function () use ($app) { $app->register('/a', ['target' => 'a']); });`, ""},
		{"group with a read route keeps its prefix", `Gate::scope('/v2', function ($r) { $r->connect('/x', ['target' => 'x']); $r->get('/a', [\App\A::class, 'a']); });`, "GET /v2/a"},

		{"handler that registers nothing", `Gate::register('/a', function ($r) { exec('ls ' . $r->q['d']); });`, "ANY /a"},
		{"handler that redirects on its parameter", `Gate::register('/a', function ($req, $res) { $res->redirect('/b', 301); exec('ls ' . $req->d); });`, "ANY /a"},
		{"handler that returns what its parameter gives", `Gate::register('/a', function ($req, $res) { exec('ls ' . $req->d); return $res->render('/a.html', ['d' => 1]); });`, "ANY /a"},
		{"handler that registers on another object", `Gate::register('/a', function ($r) use ($hub) { $hub->connect('/b', ['target' => 'b']); exec('ls ' . $r->d); });`, "ANY /a"},

		// A call that names a verb or a route is a route, whatever its closure calls.
		{"verb: cookie with a path and a domain", `$app->post('/login', function ($req, $res) { exec('ls ' . $req->d); $res->setCookie('sid', $req->sid, 0, '/', 'example.com'); });`, "POST /login"},
		{"verb: download of a path under a name", `$app->get('/dl', function ($req, $res) { exec('ls ' . $req->d); $res->download('/files/report.pdf', 'report.pdf'); });`, "GET /dl"},
		{"verb: redirect with a text", `$app->get('/a', function ($req, $res) { exec('ls ' . $req->d); $res->redirect('/b', 'refresh'); });`, "GET /a"},
		{"verb: template and data, then a chain", `$app->get('/a', function ($req, $res) { exec('ls ' . $req->d); $res->render('/a.html', ['d' => 1])->send(); });`, "GET /a"},
		{"verb: template and data under a condition", `$app->get('/a', function ($req, $res) { if ($req->x) { $res->render('/a.html', ['d' => 1]); } exec('ls ' . $req->d); });`, "GET /a"},
		{"verb in the text of the path", `Hub::route('GET /a', function () { exec('ls ' . $_GET['d']); Hub::render('/a.php', ['d' => 1]); });`, "GET /a"},
		{"verb: template on the object of the call", `$app->get('/a', function () use ($app) { exec('ls ' . $_GET['d']); $app->render('/a.php', array('d' => 1)); });`, "GET /a"},
		{"verb in an argument", `$app->map(['GET'], '/a', function ($res) { exec('ls ' . $_GET['d']); $res->render('/a.html', ['d' => 1]); });`, "GET /a"},
		{"word for a route", `Hub::route('/a', function () { exec('ls ' . $_GET['d']); Hub::render('/a.php', ['d' => 1]); });`, "ANY /a"},

		// Without a verb: a closure that reads from its objects is a handler.
		{"handler that reads its parameter beside a cookie path", `Gate::register('/login', function ($req, $res) { exec('ls ' . $req->d); $res->setCookie('sid', $req->sid, 0, '/', 'example.com'); });`, "ANY /login"},
		{"handler that hands its parameter on", `Gate::register('/a', function ($req, $res) { $res->render('/a.html', ['d' => 1]); exec('ls ' . read($req)); });`, "ANY /a"},
		{"handler that reads its parameter in an arrow function", `Gate::register('/a', function ($req, $res) { $res->render('/a.html', ['d' => 1]); array_map(fn ($k) => exec('ls ' . $req->d . $k), [1]); });`, "ANY /a"},
		{"handler whose inner closure takes its parameter over", `Gate::register('/a', function ($res) { $res->render('/a.html', ['d' => 1]); $later = function () use ($res) { exec('ls ' . $res->d); }; });`, "ANY /a"},
		{"handler that uses a result of the object of the call", `Gate::register('/a', function () { exec('ls ' . Gate::input('d')); Gate::render('/a.php', ['d' => 1]); });`, "ANY /a"},
		{"handler with a registration in a function inside", `Gate::register('/a', function ($r) { exec('ls ' . $r->d); $later = function () { Gate::connect('/p', ['target' => 'p']); }; });`, "ANY /a"},

		// Without a verb and with nothing read: the call itself is no registration.
		{"handler with a path alone", `Gate::register('/a', function ($res) { exec('ls ' . $_GET['d']); $res->redirect('/b', 301); });`, "ANY /a"},
		{"handler with two paths", `Gate::register('/a', function ($res) { exec('ls ' . $_GET['d']); $res->redirect('/b', '/c'); });`, "ANY /a"},
		{"handler with a variable after the path", `Gate::register('/a', function ($res) use ($data) { exec('ls ' . $_GET['d']); $res->render('/a.html', $data); });`, "ANY /a"},
		{"handler that returns the result", `Gate::register('/a', function ($res) { exec('ls ' . $_GET['d']); return $res->render('/a.html', ['d' => 1]); });`, "ANY /a"},
		{"handler with a path and a target on another object", `Gate::register('/a', function () use ($hub) { exec('ls ' . $_GET['d']); $hub->connect('/b', ['target' => 'b']); });`, "ANY /a"},
		{"handler whose arrow function gives the result", `Gate::register('/a', function ($res) { exec('ls ' . $_GET['d']); $send = fn () => $res->render('/a.html', ['d' => 1]); });`, "ANY /a"},

		// Group forms that need no rule of their own.
		{"group on $this", `class K { function boot() { $this->scope('/', function () { $this->connect('/x', ['target' => 'x']); }); } }`, ""},
		{"group closure in a variable", `$cb = function ($r) { $r->connect('/x', ['target' => 'x']); }; Gate::scope('/', $cb);`, ""},
		{"group with named arguments", `Gate::scope(path: '/', callback: function ($r) { $r->connect('/x', ['target' => 'x']); });`, ""},
		{"registration followed by a chain", `Gate::scope('/', function ($r) { $r->connect('/x', ['target' => 'x'])->setPass(['id']); });`, ""},
		{"group that only calls its parameter otherwise", `Gate::scope('/', function ($r) { $r->setExtensions(['json']); $r->connect('/x', 'X.show'); $r->fallbacks(); });`, ""},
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

// NO, LIMIT. What the group rule does not tell apart, each row with the result of today.
func TestGeneralRouteGroupBodyLimits(t *testing.T) {
	for _, tc := range []struct{ name, code, want string }{
		// Handlers that are taken for a group body: no verb, no word for a route, nothing
		// read from the closure's objects, and a call on them with a path and a target.
		{"handler that only calls its parameter", `Gate::register('/a', function ($res) { exec('ls ' . $_GET['d']); $res->render('/a.html', ['d' => 1]); });`, ""},
		{"handler that only calls the object of the call", `Gate::register('/a', function () { exec('ls ' . $_GET['d']); Gate::render('/a.php', ['d' => 1]); });`, ""},
		{"handler that only sets a cookie with a path and a domain", `Gate::register('/a', function ($res) { exec('ls ' . $_GET['d']); $res->setCookie('sid', 'x', 0, '/', 'example.com'); });`, ""},

		// Group bodies that stay the handler of a route.
		{"group in an arrow function", `Gate::scope('/', fn ($r) => $r->connect('/x', ['target' => 'x']));`, "ANY /"},
		{"group whose routes have no slash", `Gate::scope('/', function ($r) { $r->connect('articles', ['target' => 'x']); });`, "ANY /"},
		{"group whose paths are built", `Gate::scope('/', function ($r) { foreach (['a', 'b'] as $n) { $r->connect('/' . $n, ['target' => $n]); } });`, "ANY /"},
		{"group that keeps a result", `Gate::scope('/', function ($r) { $x = $r->connect('/x', ['target' => 'x']); });`, "ANY /"},
		{"group that hands its parameter on", `Gate::scope('/', function ($r) { $r->connect('/x', ['target' => 'x']); more_routes($r); });`, "ANY /"},
		{"group that reads from its parameter", `Gate::scope('/', function ($r) { if ($r->admin) { $r->connect('/x', ['target' => 'x']); } });`, "ANY /"},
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

// A group body is no route, but its own dangerous calls keep a record: under the function,
// as a closure handed to a call that was not read.
func TestGeneralRouteGroupBodyKeepsItsRecords(t *testing.T) {
	_, records := outsideEntries(t, map[string]string{"index.php": "<?php\nGate::scope('/', function ($routes) { $routes->connect('/a', ['target' => 'a']); exec('ls ' . $_GET['d']); });\n"})
	if want := "function (no name) (index.php:2)"; !slices.Contains(records, want) || slices.Contains(records, "ANY /") {
		t.Errorf("records under %q, want one under %q and none under a route", records, want)
	}
}
