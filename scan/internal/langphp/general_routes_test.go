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

// A group body is no route, but its own dangerous calls keep a record: under the function,
// as a closure handed to a call that was not read.
func TestGeneralRouteGroupBodyKeepsItsRecords(t *testing.T) {
	_, records := outsideEntries(t, map[string]string{"index.php": "<?php\nGate::scope('/', function ($routes) { $routes->connect('/a', ['target' => 'a']); exec('ls ' . $routes->d); });\n"})
	if want := []string{"function (no name) (index.php:2)"}; !slices.Equal(records, want) {
		t.Errorf("records under %q, want %q", records, want)
	}
}
