package langphp

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// namedRecords lists the records of a project without Symfony: "ssrf package-http-client-v1".
func namedRecords(t *testing.T, code string) (out []string, uses []analysis.CandidateUse) {
	t.Helper()
	r := phpAnalyze(t, phpFixture(t, map[string]string{"a.php": "<?php\n" + code + "\n"}), "")
	for _, u := range r.Uses {
		if u.Kind == "input_validation_candidate" {
			continue
		}
		text := strings.TrimSuffix(u.Kind, "_candidate")
		if u.APIModel != nil {
			text += " " + u.APIModel.ID
		}
		out, uses = append(out, text), append(uses, u)
	}
	return out, uses
}

// An operation of a package is known by its name. Each case is the body of a handler; $r is
// the request and the packages are not in the project.
func TestOperationsKnownByTheirName(t *testing.T) {
	for _, tc := range []struct{ code, want string }{
		{`Http::get($r->u);`, "ssrf package-http-client-v1"},
		{`Http::withToken('x')->timeout(3)->post('https://' . $r->host . '/a', []);`, "ssrf package-http-client-v1"},
		{`$c = new \GuzzleHttp\Client(); $c->request('POST', $r->u);`, "ssrf package-http-client-v1"},
		{`wp_remote_get($r->u);`, "ssrf package-http-client-v1"},
		{`return redirect($r->u);`, "open_redirect named-redirect-v1"},
		{`return redirect()->away($r->u);`, "open_redirect named-redirect-v1"},
		{`return new RedirectResponse($r->u);`, "open_redirect named-redirect-v1"},
		{`return $res->withHeader('Location', $r->u);`, "open_redirect named-redirect-v1"},
		{`return $res->withHeader('Location', '/' . $r->u);`, "open_redirect named-redirect-v1"},
		{`return response()->download('/data/' . $r->f);`, "path_traversal php-named-file-v1"},
		{`File::put($r->f, 'x');`, "path_traversal php-named-file-v1"},
		{`return new LazyOpenStream('/data/' . $r->f, 'r');`, "path_traversal php-named-file-v1"},
		{`return response('<b>' . $r->n . '</b>');`, "xss unknown-framework-html-v1"},
		{`$res->getBody()->write("<b>{$r->n}</b>"); return $res;`, "xss unknown-framework-html-v1"},
		{`$h = '<b>'; $h .= $r->n; return new HtmlResponse($h);`, "xss unknown-framework-html-v1"},
		{`return '<b>' . $r->n . '</b>';`, "xss unknown-framework-html-v1"},
		{`Log::info('password ' . $r->password);`, "log_sink"},
		{`User::whereRaw('a = ' . $r->a)->get();`, "sql_query sql-text-v1"},
		{`$q->select(DB::raw("count({$r->a})"));`, "sql_query sql-text-v1"},
		{`$q->where("a = '{$r->a}'");`, "sql_query sql-text-v1"},

		// What only looks alike.
		{`Cache::get($r->k); collect([])->get($r->k); $repo->get($r->k); $redis->get($r->k);`, ""},
		{`$c = new \Predis\Client(); $c->get($r->k);`, ""},
		{`Http::get('https://api.example.com/u/' . $r->id);`, ""},
		{`$client->get('users/' . $r->id);`, ""},
		{`redirect('/users/' . $r->id); redirect()->route('users', ['id' => $r->id]);`, ""},
		{`return $res->withHeader('X-Name', $r->n);`, ""},
		{`return $pdf->download($r->n . '.pdf');`, ""},
		{`stream_filter_remove($r->f); $this->cacheFile->remove($r->k);`, ""},
		{`return response()->json(['n' => '<b>' . $r->n]);`, ""},
		{`return response('<b>' . $r->n, 200, ['Content-Type' => 'text/plain']);`, ""},
		{`return response('<b>' . htmlspecialchars($r->n) . '</b>');`, ""},
		{`return 'Hello ' . $r->n;`, ""},
		{`Log::info('page ' . $r->page); login($r->password);`, ""},
		{`User::whereRaw('a = ?', [$r->a])->where('a', 'like', '%' . $r->a)->get();`, ""},
		{`$mailer->raw('Hello ' . $r->n, function ($m) {});`, ""},
	} {
		t.Run(tc.code, func(t *testing.T) {
			got, uses := namedRecords(t, `$app->get('/a', function ($r, $res) use ($q, $client) { `+tc.code+` });`)
			if strings.Join(got, ", ") != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
			if len(uses) == 1 && len(analysis.UnreadAround(uses[0])) == 0 {
				t.Errorf("the record does not say what was not read: %+v", uses[0].Gaps)
			}
		})
	}
}

// A function of the project is read and never taken for a package.
func TestNamesOfTheProjectAreNotPackages(t *testing.T) {
	const own = `class Http { public static function get($u) { return 1; } }
class Log { public static function info($t) { return 1; } }
class RedirectResponse { public function __construct($u) {} }
function redirect($u) { return [$u]; }
`
	for _, code := range []string{`Http::get($r->u);`, `Log::info($r->password);`, `new RedirectResponse($r->u);`, `return redirect($r->u);`} {
		if got, _ := namedRecords(t, own+`$app->get('/a', function ($r) { `+code+` });`); len(got) > 0 {
			t.Errorf("%s: got %q, want no record", code, got)
		}
	}
}

// The functions of PHP itself are found without a framework. They need no name limit.
func TestURLFunctionsOutsideSymfony(t *testing.T) {
	for code, want := range map[string]int{
		`file_get_contents($_GET['u']);`:                                        1,
		`fopen($_GET['u'], 'r');`:                                               1,
		`$c = curl_init($_GET['u']);`:                                           1,
		`$c = curl_init(); curl_setopt($c, CURLOPT_URL, $_GET['u']);`:           1,
		`$c = curl_init(); curl_setopt_array($c, [CURLOPT_URL => $_GET['u']]);`: 1,
		`file_get_contents('http://' . $_GET['h'] . '/a');`:                     1,
		`function load($url) { return file_get_contents($url); }`:               1,
		`function ask($x) { return curl_init($x); }`:                            1,

		`function load($path) { return file_get_contents($path); }`: 0, // the record of the path asks
		`fopen($_GET['u'], 'w');`:                                   0,
		`file_get_contents('/data/' . $_GET['u']);`:                 0,
		`curl_init('https://api.example.com/' . $_GET['u']);`:       0,
		`curl_setopt($c, CURLOPT_POSTFIELDS, $_GET['u']);`:          0,
	} {
		got, uses := namedRecords(t, code)
		n := 0
		for i, r := range got {
			if strings.HasPrefix(r, "ssrf") {
				n++
				if slices.ContainsFunc(uses[i].Gaps, func(g analysis.Gap) bool { return g.Kind == "operation_from_name" }) {
					t.Errorf("%s: a function of PHP is known, not guessed", code)
				}
			}
		}
		if n != want {
			t.Errorf("%s: %d records, want %d: %v", code, n, want, got)
		}
	}
}

// The model sees the lines that say which package the object comes from.
func TestARequestShowsItsPackage(t *testing.T) {
	_, uses := namedRecords(t, `use GuzzleHttp\Client;
$app->get('/a', function ($r) { $c = new Client(); $c->get($r->u); });`)
	if len(uses) != 1 {
		t.Fatalf("%d records, want 1", len(uses))
	}
	if lines := fmt.Sprintf("%+v", uses[0].Completeness.Evidence["sink_binding"]); !strings.Contains(lines, `GuzzleHttp\Client`) {
		t.Errorf("no line that names the package: %s", lines)
	}
}

// Review 1 of the PHP slice: each form is the body of a handler of a framework that is not
// known, as above.
func TestNamedOperationsReview1(t *testing.T) {
	for _, tc := range []struct{ code, want string }{
		// A Location header needs a call that says header, headers, response or redirect.
		{`User::where('location', $r->city)->get();`, ""},
		{`$u->update(['location' => $r->x]);`, ""},
		{`session()->put('location', $r->x);`, ""},
		{`return response()->json(['location' => $r->x]);`, ""},
		{`$u->setLocation($r->x);`, ""},
		{`$res->headers->set('Location', $r->u); return $res;`, "open_redirect named-redirect-v1"},
		{`return response('', 302, ['Location' => $r->u]);`, "open_redirect named-redirect-v1"},
		{`return $res->withHeaders(['Location' => $r->u]);`, "open_redirect named-redirect-v1"},
		{`return $response->withLocation($r->u);`, "open_redirect named-redirect-v1"},

		// A fixed first argument of a call that was not read chooses the destination.
		{`return redirect(route('posts.show', $r->id));`, ""},
		{`return redirect()->to(route('x', ['id' => $r->id]));`, ""},
		{`$u = URL::route('a', ['id' => $r->id]); return redirect($u);`, ""},
		{`return redirect()->to($r->u);`, "open_redirect named-redirect-v1"},
		{`$u = $r->flag ? route('a', $r->id) : $r->next; return redirect($u);`, "open_redirect named-redirect-v1"},
		{`return redirect(make_url($r->u));`, "open_redirect named-redirect-v1"},

		// What a request returned is no client; an array is no URL.
		{`return Http::get('https://api.example.com/x')->collect()->get($r->k);`, ""},
		{`return Http::get('https://api.example.com/x')->object()->get($r->k);`, ""},
		{`return $client->get(['index' => 'users', 'id' => $r->id]);`, ""},
		{`return $container->get('http_client')->request('GET', $r->u);`, "ssrf package-http-client-v1"},

		// The words are those of PHP code: a list of requests is no client.
		{`return $requests->get($r->id);`, ""},
	} {
		t.Run(tc.code, func(t *testing.T) {
			got, _ := namedRecords(t, `$app->get('/a', function ($r, $res) use ($u, $client, $response, $container, $requests) { `+tc.code+` });`)
			if strings.Join(got, ", ") != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// A function or class of PHP itself keeps its own meaning and is not read by its name.
func TestBuiltinsAreNotReadByTheirName(t *testing.T) {
	for code, want := range map[string]string{
		`syslog(LOG_INFO, 'password ' . $_GET['password']);`:              "log_sink",
		`$f = new SplFileObject('/data/' . $_GET['f']);`:                  "",
		`$f = new \SplFileObject('/data/' . $_GET['f']);`:                 "",
		`$f = new SplFileInfo('/data/' . $_GET['f']); $f->openFile('r');`: "",
		`$c = new SoapClient(null, []); $c->__setLocation($_GET['u']);`:   "",
	} {
		got, uses := namedRecords(t, code)
		if strings.Join(got, ", ") != want {
			t.Errorf("%s: got %q, want %q", code, got, want)
		}
		for _, u := range uses {
			if slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == "operation_from_name" }) {
				t.Errorf("%s: a function of PHP is read by its name", code)
			}
		}
	}
}

// HTML is read by name wherever the reader of a framework does not record the call itself: a
// plain PHP file and a Symfony controller get a record for a response class of another package;
// Symfony's own Response keeps its own record only.
func TestNamedHTMLWhereNoReaderRecordsTheCall(t *testing.T) {
	for code, want := range map[string]string{
		`$res = new Laminas\Diactoros\Response(); $res->getBody()->write('<b>' . $_GET['n'] . '</b>');`:                     "xss unknown-framework-html-v1",
		`$res = new Laminas\Diactoros\Response\HtmlResponse('<b>' . $_GET['n'] . '</b>'); (new SapiEmitter())->emit($res);`: "xss unknown-framework-html-v1",
		`$res = new Symfony\Component\HttpFoundation\Response('<p>' . $_GET['n'] . '</p>'); $res->send();`:                  "xss unknown-framework-html-v1",
		`$res = new Symfony\Component\HttpFoundation\Response(htmlspecialchars($_GET['n'])); $res->send();`:                 "",
	} {
		if got, _ := namedRecords(t, code); strings.Join(got, ", ") != want {
			t.Errorf("plain PHP %s: got %q, want %q", code, got, want)
		}
	}
	r := phpAnalyze(t, phpFixture(t, map[string]string{
		"composer.json": `{"require":{"symfony/framework-bundle":"7"}}`,
		"src/Controller/A.php": `<?php
namespace App\Controller;
use Symfony\Component\HttpFoundation\Request;
use Symfony\Component\HttpFoundation\Response;
use Symfony\Component\Routing\Attribute\Route;
use Laminas\Diactoros\Response\HtmlResponse;
class A {
    #[Route('/a')]
    public function f(Request $request) { return new HtmlResponse('<b>' . $request->query->get('n') . '</b>'); }
    #[Route('/b')]
    public function g(Request $request) { return new Response('<b>' . $request->query->get('n') . '</b>'); }
}
`}), "")
	got := map[string]int{}
	for _, u := range r.Uses {
		if u.APIModel != nil && u.Kind == "xss_candidate" {
			got[u.APIModel.ID+" "+strings.Fields(u.Sink.Text)[1]]++
		}
	}
	if want := map[string]int{"unknown-framework-html-v1 HtmlResponse('<b>'": 1, "symfony-response-v1 Response('<b>'": 1}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("Symfony: got %v, want %v", got, want)
	}
}

// Review 2 of the PHP slice: each form is the body of a handler of a framework that is not
// known, as above.
func TestNamedOperationsReview2(t *testing.T) {
	const redirect, ssrf = "open_redirect named-redirect-v1", "ssrf package-http-client-v1"
	for _, tc := range []struct{ code, want string }{
		// A function of PHP keeps its meaning: it is never "chosen by a fixed name".
		{`return redirect(vsprintf('%s', [$r->u]));`, redirect},
		{`return redirect(iconv('UTF-8', 'ASCII//TRANSLIT', $r->u));`, redirect},
		{`return redirect(call_user_func('base64_decode', $r->u));`, redirect},
		{`return redirect(preg_split('/,/', $r->u)[0]);`, redirect},
		{`return redirect(array_map('trim', $r->urls)[0]);`, redirect},
		{`return Http::get(vsprintf('%s', [$r->u]));`, ssrf},

		// A call that was not read can return a later argument, unless its name says that it
		// makes a route, a URL or an action.
		{`return redirect(session('url.intended', $r->u));`, redirect},
		{`return redirect(old('next', $r->u));`, redirect},
		{`return redirect(config('app.home', $r->u));`, redirect},
		{`return redirect(Cache::get('next', $r->u));`, redirect},
		{`return redirect(env('HOME_URL', $r->u));`, redirect},
		{`return redirect(Str::replace('http:', 'https:', $r->u));`, redirect},
		{`return redirect(route('posts.show', $r->id));`, ""},
		{`return redirect(to_route('posts.show', ['post' => $r->id]));`, ""},
		{`return redirect(action('PostController@show', ['id' => $r->id]));`, ""},
		{`return redirect($urls->generate('post', ['id' => $r->id]));`, ""},
		{`return redirect(URL::signedRoute('unsubscribe', ['user' => $r->id]));`, ""},

		// A headers array held in a variable.
		{`$h = ['Location' => $r->u]; return response('', 302, $h);`, redirect},
		{`$headers = []; $headers['Location'] = $r->u; return new Response('', 302, $headers);`, redirect},
		{`$d = ['location' => $r->city]; return response()->json($d);`, ""},
		{`$d = ['location' => $r->city]; return response($d);`, ""},
		{`$d = ['location' => $r->city]; $u->update($d);`, ""},

		// A word that starts with redirect; location() of a response; a Refresh header with url=.
		{`return $redirector->to($r->u);`, redirect},
		{`return $this->redirector->away($r->u);`, redirect},
		{`$response->location($r->u); return $response;`, redirect},
		{`return $res->withHeader('Refresh', '0; url=' . $r->u);`, redirect},
		{`return response('', 200, ['Refresh' => "0;URL={$r->u}"]);`, redirect},
		{`return $res->withHeader('Refresh', $r->n);`, ""},
		{`return $res->withHeader('Refresh', '5; url=/home?next=' . $r->u);`, ""},
		{`return $place->location($r->x);`, ""},
		{`return User::where('location', $r->city)->get();`, ""},
		{`$redirects->get($r->id);`, ""},
	} {
		t.Run(tc.code, func(t *testing.T) {
			got, _ := namedRecords(t, `$app->get('/a', function ($r, $res) use ($u, $urls, $redirector, $response, $place, $redirects) { `+tc.code+` });`)
			if strings.Join(got, ", ") != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
	// A Redirector given to a method by its type.
	r := phpAnalyze(t, phpFixture(t, map[string]string{
		"routes/web.php": `<?php
use Illuminate\Support\Facades\Route;
Route::get('/a', [App\Http\Controllers\Go::class, 'a']);
`,
		"app/Http/Controllers/Go.php": `<?php
namespace App\Http\Controllers;
use Illuminate\Http\Request;
use Illuminate\Routing\Redirector;
class Go {
    public function a(Request $request, Redirector $r) { return $r->to($request->input('u')); }
}
`}), "")
	if !slices.ContainsFunc(r.Uses, func(u analysis.CandidateUse) bool { return u.Kind == "open_redirect_candidate" }) {
		t.Error("Redirector $r; $r->to($u): no record")
	}
}

// The fixed text before the first value of a header() operand names the header, in every form
// of a text; a Refresh header with url= redirects too.
func TestHeaderPrefixOfEveryText(t *testing.T) {
	for code, want := range map[string]string{
		`$u = $_GET['u']; header("Location: $u");`:             "open_redirect php-header-redirect-v1",
		`$u = $_GET['u']; header("Location: {$u}");`:           "open_redirect php-header-redirect-v1",
		`header(sprintf('Location: %s', $_GET['u']));`:         "open_redirect php-header-redirect-v1",
		`$to = 'Location: ' . $_GET['u']; header($to);`:        "open_redirect php-header-redirect-v1",
		`header('Refresh: 0; url=' . $_GET['u']);`:             "open_redirect php-header-redirect-v1",
		`$u = $_GET['u']; header("X-Next: $u");`:               "",
		`header(sprintf('Content-Location: %s', $_GET['u']));`: "",
		`header('Refresh: ' . $_GET['n']);`:                    "",
	} {
		if got, _ := namedRecords(t, code); strings.Join(got, ", ") != want {
			t.Errorf("%s: got %q, want %q", code, got, want)
		}
	}
}

// A function of PHP that opens files and URLs, in a function that nobody calls, asks SSRF when
// the first value of its operand names an address. A later value does not decide.
func TestURLOpenFirstValueDecides(t *testing.T) {
	for code, want := range map[string]int{
		// CodeIgniter's output cache: the URI is hashed into the name of the file.
		`function show($CFG, $URI) { $cache_path = $CFG->item('cache_path'); $uri = $CFG->item('base_url') . $URI->uri_string; $filepath = $cache_path . md5($uri); return fopen($filepath, 'rb'); }`: 0,
		`function show($dir, $url) { return file_get_contents($dir . md5($url)); }`: 0,
		`function load($url) { return file_get_contents($url); }`:                   1,
		`function load($url) { return file_get_contents($url . '?a=1'); }`:          1,
		`function load($feed, $page) { return file_get_contents($feed . $page); }`:  1,
		`fopen($_GET['u'], 'r');`:                                 1,
		`fopen($base . $_GET['u'], 'r');`:                         0, // the value in front chooses the host, as before
		`$base = getenv('BASE'); fopen($base . $_GET['u'], 'r');`: 0, // a configured prefix chooses the host
	} {
		got, _ := namedRecords(t, code)
		n := 0
		for _, r := range got {
			if strings.HasPrefix(r, "ssrf") {
				n++
			}
		}
		if n != want {
			t.Errorf("%s: %d SSRF records, want %d: %v", code, n, want, got)
		}
	}
}
