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
