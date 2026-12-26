package langphp

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func pageShown(u analysis.CandidateUse, kind string) string {
	var out []string
	for _, e := range u.Context {
		if e.Kind == kind {
			out = append(out, e.Span.File+" "+e.Text)
		}
	}
	return strings.Join(out, "\n")
}

// pageCallTexts are the page calls of a project: the code, the page, and the code that names it.
func pageCallTexts(t *testing.T, files map[string]string) (out []string, uses []analysis.CandidateUse) {
	t.Helper()
	for _, u := range phpAnalyze(t, phpFixture(t, files), "").Uses {
		if u.APIModel == nil || u.APIModel.ID != analysispacks.PageCallContract {
			continue
		}
		page, _, _ := strings.Cut(pageShown(u, analysis.TemplateSource), " ")
		out = append(out, strings.TrimSpace(u.Sink.Text+" | "+page+" | "+pageShown(u, parse.PageCallKind)))
		uses = append(uses, u)
	}
	return out, uses
}

// TestPageCallForms: each form gives one record, whatever the package is called.
func TestPageCallForms(t *testing.T) {
	for name, tt := range map[string]struct{ body, want string }{
		"a function":                  {"shown('list', ['q' => $_GET['q']]);", "shown('list', ['q' => $_GET['q']]) | web/list.tpl |"},
		"a method":                    {"$p = new Pages(); $p->fill('list.tpl', ['q' => $_GET['q']]);", "$p->fill('list.tpl', ['q' => $_GET['q']]) | web/list.tpl |"},
		"a static method":             {"Pages::fill('list', ['q' => $_GET['q']]);", "Pages::fill('list', ['q' => $_GET['q']]) | web/list.tpl |"},
		"values in a variable":        {"$d = ['q' => $_GET['q']]; shown('list', $d);", "shown('list', $d) | web/list.tpl |"},
		"compact":                     {"$q = $_GET['q']; $o = $_GET['o']; shown('list', compact('q', 'o'));", "shown('list', compact('q', 'o')) | web/list.tpl |"},
		"a value alone":               {"shown('list', $_GET);", "shown('list', $_GET) | web/list.tpl |"},
		"an array made by writing":    {"$d['q'] = $_GET['q']; $d['o'] = $_GET['o']; shown('list', $d);", "shown('list', $d) | web/list.tpl |"},
		"the object goes on":          {"$p = shown('list'); $p = $p->with('q', $_GET['q']);", "$p->with('q', $_GET['q']) | web/list.tpl | s.php shown('list')"},
		"a path by a dot":             {"shown(__DIR__ . '/web/list.tpl', ['q' => $_GET['q']]);", "shown(__DIR__ . '/web/list.tpl', ['q' => $_GET['q']]) | web/list.tpl |"},
		"a value named like the page": {"$p = new Pages(); $p->put('q', $_GET['q']); $p->put('list', $_GET['q']); $p->end('list.tpl');", "$p->end('list.tpl') | web/list.tpl |"},
		"a new object":                {"$p = new Pages(); $p->put('q', $_GET['q']); $p = new Pages(); $p->end('list.tpl');", ""},
		"values by themselves":        {"shown('list', $_GET['q'], $_GET['n']);", ""},
		"two pages of one object":     {"$p = new Pages(); $p->end('mail.tpl', ['q' => $_GET['q']]); $p->end('list.tpl', ['q' => 'fixed']);", "$p->end('mail.tpl', ['q' => $_GET['q']]) | web/mail.tpl |\n$p->end('list.tpl', ['q' => 'fixed']) | web/list.tpl |"},
		"an error page before":        {"$p = new Pages(); if ($_GET['a']) { $p->end('mail.tpl', ['q' => $_GET['q']]); exit; } $p->end('list.tpl', ['n' => 1]);", "$p->end('mail.tpl', ['q' => $_GET['q']]) | web/mail.tpl |\n$p->end('list.tpl', ['n' => 1]) | web/list.tpl |"},
		"one page shown two times":    {"$p = new Pages(); $p->end('list.tpl', ['q' => $_GET['q']]); $p->end('list.tpl');", "$p->end('list.tpl', ['q' => $_GET['q']]) | web/list.tpl |"},
		"set, then something fixed":   {"$p = shown('list'); $p->put('q', $_GET['q']); $p->cacheFor(60); $p->put('n', 'x'); return $p;", "$p->put('q', $_GET['q']) | web/list.tpl | s.php shown('list')"},
		"shown with a fixed value":    {"$p = shown('list'); $p->put('q', $_GET['q']); $out = $p->end('html');", "$p->end('html') | web/list.tpl | s.php shown('list')"},
		"an object that PHP gives":    {"$db = new \\PDO('x'); $st = $db->prepare('list'); $st->execute(['q' => $_GET['q']]);", ""},
		"set on a page, then shown":   {"$p = shown('list'); $p->put('q', $_GET['q']); $p->end();", "$p->end() | web/list.tpl | s.php shown('list')"},
		"set in a function":           {"function page() { $p = new Pages(); $p->assign('q', $_GET['q']); $p->end('list.tpl'); }", "$p->end('list.tpl') | web/list.tpl |"},
		"an object of PHP":            {"$bag = new \\ArrayObject(); $bag->offsetSet('list', ['q' => $_GET['q']]); (new \\ArrayObject())->offsetSet('list', ['q' => $_GET['q']]);", ""},
		"an object of PHP before":     {"$p = new \\ArrayObject(); $p = new Pages(); $p->end('list.tpl', ['q' => $_GET['q']]);", "$p->end('list.tpl', ['q' => $_GET['q']]) | web/list.tpl |"},
		"a class of PHP":              {"\\DateTime::createFromFormat('list', ['q' => $_GET['q']]);", ""},
		"a cache":                     {"Pages::put('list', $_GET['q']); $p = new Pages(); $p->put('list', $_GET['q']);", ""},
		"a key with a colon":          {"shown('user:list', ['q' => $_GET['q']]);", ""},
		"a page in the options":       {"shown(['page' => 'list', 'q' => $_GET['q']]);", "shown(['page' => 'list', 'q' => $_GET['q']]) | web/list.tpl |"},
		"values set first":            {"$p = new Pages(); $p->put('q', $_GET['q']); $p->put('n', 1); $p->end('list.tpl');", "$p->end('list.tpl') | web/list.tpl |"},
		"an array set first":          {"$p = new Pages(); $p->put(['q' => $_GET['q']]); $p->end('list.tpl');", "$p->end('list.tpl') | web/list.tpl |"},
		"set in a branch":             {"$p = new Pages(); if ($_GET['a']) { $p->put('q', $_GET['q']); } $p->end('list.tpl');", "$p->end('list.tpl') | web/list.tpl |"},
		"the page named first":        {"$p = shown('list'); $p->with(['q' => $_GET['q']]);", "$p->with(['q' => $_GET['q']]) | web/list.tpl | s.php shown('list')"},
		"a chain":                     {"shown('list')->with('n', 1)->with('q', $_GET['q']);", "shown('list')->with('n', 1)->with('q', $_GET['q']) | web/list.tpl | s.php shown('list')"},
		"two pages for one object":    {"$p = shown('list'); $p = shown('mail'); $p->with(['q' => $_GET['q']]);", ""},
		"set after the page":          {"$p = new Pages(); $p->end('list.tpl'); $p->put('q', $_GET['q']);", ""},
		"set on another object":       {"$p = new Pages(); $o = new Pages(); $o->put('q', $_GET['q']); $p->end('list.tpl');", ""},
		"a name the page never has":   {"shown('list', ['other' => $_GET['q']]);", ""},
		"no request value":            {"shown('list', ['q' => 'fixed']);", ""},
		"an address":                  {"shown('/list', ['q' => $_GET['q']]);", ""},
		"no page of the name":         {"shown('missing', ['q' => $_GET['q']]);", ""},
		"a function of PHP":           {"strpos($_GET['q'], 'list'); str_replace('list', '', $_GET['q']);", ""},
	} {
		for _, pkg := range []string{"Smarty", "Illuminate\\Support", "Made\\Up"} {
			t.Run(name+"/"+pkg, func(t *testing.T) {
				got, uses := pageCallTexts(t, map[string]string{"web/list.tpl": "<p>{$q} {$n}</p>", "web/mail.tpl": "<p>{$q}</p>", "s.php": "<?php\nuse " + pkg + "\\Pages;\nuse function " + pkg + "\\shown;\n" + tt.body + "\n"})
				if strings.Join(got, "\n") != tt.want {
					t.Fatalf("%q, want %q", got, tt.want)
				}
				if len(uses) == 0 {
					return
				}
				u := uses[0]
				if x := u.XSS; u.Sink.Kind != analysis.TemplateRender || x.ContentType != "unknown" || x.Protection != "unknown" || x.OutputContext != "unknown" {
					t.Errorf("%s %+v", u.Sink.Kind, x)
				}
				for _, d := range u.Dependencies {
					if d.Source.Text != "$_GET" && !strings.Contains(d.Source.Text, "'q'") {
						t.Errorf("a value under a name that the page never has: %s", d.Source.Text)
					}
				}
				if !slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == analysis.OperationFromName }) {
					t.Error("the record does not say that the operation is known by its name")
				}
				if !strings.Contains(pageShown(u, "package_import"), pkg) {
					t.Error("the import is not shown")
				}
			})
		}
	}
}

// TestPageCallThatHandsOn: a function of the project that hands the name and the value on to another
// call has the record of that call, and the value gets no second one.
func TestPageCallThatHandsOn(t *testing.T) {
	got, _ := pageCallTexts(t, map[string]string{"web/list.tpl": "<p>{$q}</p>", "s.php": "<?php\nuse function Made\\Up\\shown;\nfunction page($name, $q) { shown('list', ['q' => $q]); }\npage('list', $_GET['q']);\n"})
	if len(got) != 1 || !strings.HasPrefix(got[0], "shown(") {
		t.Errorf("%q", got)
	}
}

// TestPageCallOfOtherValues: a call that the reader records as another operation is no page call. A
// value from the database and the request as a whole are no request values of the page.
func TestPageCallOfOtherValues(t *testing.T) {
	for name, code := range map[string]string{
		"another operation": "$db = new PDO('x'); $db->query('SELECT ' . $_GET['q'], 'list');",
		"a stored value":    "$c = mysqli_connect('h', 'u', 'p', 'd'); $row = mysqli_fetch_assoc(mysqli_query($c, 'SELECT q FROM songs')); shown('list', ['q' => $row['q']]);",
		"the request":       "function run($request) { shown('list', $request); }",
	} {
		got, _ := pageCallTexts(t, map[string]string{"web/list.tpl": "<p>{$q}</p>", "s.php": "<?php\nuse function Made\\Up\\shown;\n" + code + "\n"})
		if len(got) > 0 {
			t.Errorf("%s: %q", name, got)
		}
	}
}

// TestPageCallByAttribute: an attribute names the page, and the handler returns the values.
func TestPageCallByAttribute(t *testing.T) {
	for _, pkg := range []string{"Symfony\\Bridge\\Twig\\Attribute", "Tempest\\View", "Made\\Up"} {
		got, uses := pageCallTexts(t, map[string]string{"web/list.html.twig": "<p>{{ q|raw }}</p>",
			"src/S.php": "<?php\nnamespace App;\nuse " + pkg + "\\Shown;\nclass S {\n  #[Shown('list.html.twig')]\n  public function s($request) { return ['q' => $request->query->get('q'), 'n' => 1]; }\n  public function d($request) { return ['q' => $request->query->get('q')]; }\n}\n"})
		if len(got) != 1 || !strings.HasPrefix(got[0], "['q' => $request->query->get('q'), 'n' => 1] | web/list.html.twig | src/S.php Shown(") || !strings.Contains(pageShown(uses[0], "package_import"), pkg) {
			t.Errorf("%s: %q", pkg, got)
		}
	}
}

// TestPageCallInACallbackOfAHandler: the callback of a query stands in the handler, and its rows are
// no request value.
func TestPageCallInACallbackOfAHandler(t *testing.T) {
	got, _ := pageCallTexts(t, map[string]string{"web/list.tpl": "<p>{$rows}</p>",
		"routes/web.php": "<?php\nuse Illuminate\\Support\\Facades\\Route;\nuse function Made\\Up\\shown;\nRoute::get('/s', function () { $db = new Made\\Up\\Db(); $db->each(function ($rows) { shown('list', ['rows' => $rows]); }); });\n",
	})
	if len(got) > 0 {
		t.Errorf("%q", got)
	}
}

// TestPageCallEvidence: the function of the project that gets the name, the setting that switches
// escaping off, the filter that the page uses and the type of the object are in the record.
func TestPageCallEvidence(t *testing.T) {
	got, uses := pageCallTexts(t, map[string]string{"web/list.phtml": "<?php echo mark($q) ?><p>",
		"lib.php": "<?php\nfunction page($name, $data) { extract($data); include __DIR__ . \"/web/$name.phtml\"; }\nfunction mark($v) { return '<b>' . $v . '</b>'; }\nfunction other($v) { return $v; }\n",
		"s.php":   "<?php\nrequire 'lib.php';\npage('list', ['q' => $_GET['q']]);\n"})
	if len(got) != 1 {
		t.Fatalf("%q", got)
	}
	if code := pageShown(uses[0], "helper_definition"); !strings.Contains(code, "extract($data)") || !strings.Contains(code, "function mark") || strings.Contains(code, "function other") {
		t.Errorf("helpers: %s", code)
	}
	got, uses = pageCallTexts(t, map[string]string{"web/list.html": "<p>{{ q|loud }}</p>",
		"setup.php":       "<?php\n$e = new Made\\Up\\Engine($loader, ['autoescape' => false]);\n$e->addFilter(new Made\\Up\\Filter('loud', fn ($v) => '<b>' . $v . '</b>'));\n$e->addFilter(new Made\\Up\\Filter('quiet', fn ($v) => $v));\n",
		"tests/setup.php": "<?php\n$e = new Made\\Up\\Engine($loader, ['autoescape' => 'html']);\n",
		"src/S.php":       "<?php\nnamespace App;\nuse Made\\Up\\Engine;\nclass S {\n  public function __construct(private Engine $pages) {}\n  public function s($request) { return $this->pages->fill('list.html', ['q' => $request->query->get('q')]); }\n}\n"})
	if len(got) != 1 {
		t.Fatalf("%q", got)
	}
	if s := pageShown(uses[0], analysis.TemplateSetting); !strings.Contains(s, "'autoescape' => false") || strings.Contains(s, "tests/") {
		t.Errorf("settings: %s", s)
	}
	if s := pageShown(uses[0], "helper_definition"); !strings.Contains(s, "'loud'") || strings.Contains(s, "'quiet'") {
		t.Errorf("filters: %s", s)
	}
	if s := pageShown(uses[0], "package_import"); !strings.Contains(s, "Made\\Up\\Engine") {
		t.Errorf("import: %s", s)
	}
	for _, declared := range []string{"private Engine $pages;", "private $pages; function __construct() { $this->pages = new Engine(); }"} {
		_, uses = pageCallTexts(t, map[string]string{"web/list.html": "<p>{{ q }}</p>",
			"src/S.php": "<?php\nnamespace App;\nuse Made\\Up\\Engine;\nuse Made\\Up\\Other;\nclass S {\n  " + declared + "\n  public function s($request) { return $this->pages->fill('list.html', ['q' => $request->query->get('q')]); }\n}\n"})
		if len(uses) != 1 || !strings.Contains(pageShown(uses[0], "package_import"), "Up\\Engine") || strings.Contains(pageShown(uses[0], "package_import"), "Up\\Other") {
			t.Errorf("%s: %+v", declared, uses)
		}
	}
}

// TestPageCallSetupLimits: a helper with two definitions is not shown, and a record says when a
// limit left out settings or helpers, because the answer could depend on them.
func TestPageCallSetupLimits(t *testing.T) {
	var settings, helpers, names strings.Builder
	for i := range maxPageHelpers + 1 {
		fmt.Fprintf(&settings, "$e%d = new Made\\Up\\Engine(['autoescape' => false]);\n", i)
		fmt.Fprintf(&helpers, "function mark%d($v) { return $v; }\n", i)
		fmt.Fprintf(&names, "<?= mark%d($q) ?>", i)
	}
	for name, tt := range map[string]struct {
		page, code string
		cut        bool
		want       int // helpers shown
	}{
		"all is shown":    {"<p><?= mark0($q) ?></p>", "<?php\nfunction mark0($v) { return $v; }\n", false, 1},
		"two definitions": {"<p><?= mark0($q) ?></p>", "<?php\nfunction mark0($v) { return $v; }\nif (1) { function mark0($v) { return ''; } }\n", false, 0},
		"many settings":   {"<p><?= $q ?></p>", "<?php\n" + settings.String(), true, 0},
		"many helpers":    {"<p>" + names.String() + "</p>", "<?php\n" + helpers.String(), true, maxPageHelpers},
	} {
		got, uses := pageCallTexts(t, map[string]string{"web/list.phtml": tt.page, "lib.php": tt.code, "s.php": "<?php\nuse function Made\\Up\\shown;\nshown('list', ['q' => $_GET['q']]);\n"})
		if len(got) != 1 {
			t.Errorf("%s: %q", name, got)
			continue
		}
		if cut := slices.ContainsFunc(uses[0].Gaps, func(g analysis.Gap) bool { return g.Kind == analysis.PageSetupCut }); cut != tt.cut || strings.Count(pageShown(uses[0], "helper_definition"), "function mark") != tt.want {
			t.Errorf("%s: cut %v, helpers %s", name, cut, pageShown(uses[0], "helper_definition"))
		}
	}
}

// TestPageCallOfAKnownRender: a render that the reader knows gets a record for a request value that
// no read output writes, and none for the result of a call or for what the database gives.
func TestPageCallOfAKnownRender(t *testing.T) {
	for values, want := range map[string]int{"'q' => $request->query->get('q')": 1, "'q' => $songs->find($request->query->get('q'))": 0, "'q' => $row['name']": 0, "'q' => 'fixed'": 0} {
		r := phpAnalyze(t, phpFixture(t, map[string]string{
			"composer.json":            `{"require":{"symfony/framework-bundle":"^7.0","symfony/twig-bundle":"^7.0"},"autoload":{"psr-4":{"App\\\\":"src/"}}}`,
			"templates/list.html.twig": "<p>{% include 'part.html.twig' with {t: q} only %}</p>", "templates/part.html.twig": "<b>static</b>",
			"src/Controller/S.php": "<?php\nnamespace App\\Controller;\nuse Symfony\\Bundle\\FrameworkBundle\\Controller\\AbstractController;\nuse Symfony\\Component\\HttpFoundation\\{Request, Response};\nuse Symfony\\Component\\Routing\\Attribute\\Route;\nclass S extends AbstractController {\n  #[Route('/s')]\n  public function s(Request $request, \\PDO $db, \\Made\\Up\\Songs $songs): Response { $st = $db->query('SELECT name FROM song'); $row = $st->fetch(); return $this->render('list.html.twig', [" + values + "]); }\n}\n"}), "")
		n := 0
		for _, u := range r.Uses {
			if u.Sink.Kind == analysis.TemplateRender {
				if n++; u.APIModel.ID != "twig-html-output-v1" || u.XSS.ContentType != "text/html" {
					t.Errorf("%s: a known render is asked as an unknown one", values)
				}
			}
		}
		if n != want {
			t.Errorf("%s: %d records, want %d: %+v", values, n, want, r.Gaps)
		}
	}
}

// TestPageCallInAnOutput: the result of the call is what the response writes. The output has the one
// record of the value, with the page and the call that names it.
func TestPageCallInAnOutput(t *testing.T) {
	for body, want := range map[string]string{
		"echo shown('list', ['q' => $_GET['q']]);":              "web/list.tpl",
		"$out = shown('list', ['q' => $_GET['q']]); echo $out;": "web/list.tpl",
	} {
		uses := phpAnalyze(t, phpFixture(t, map[string]string{"web/list.tpl": "<p>{$q}</p>", "s.php": "<?php\nuse function Made\\Up\\shown;\n" + body + "\n"}), "").Uses
		uses = slices.DeleteFunc(uses, func(u analysis.CandidateUse) bool { return u.Kind != "xss_candidate" })
		if len(uses) != 1 || uses[0].Sink.Kind == analysis.TemplateRender {
			t.Errorf("%s: %+v", body, uses)
			continue
		}
		page, _, _ := strings.Cut(pageShown(uses[0], analysis.TemplateSource), " ")
		if page != want || !strings.Contains(pageShown(uses[0], parse.PageCallKind), "shown('list'") {
			t.Errorf("%s: page %q, want %q", body, page, want)
		}
	}
}

// TestStaticPageCallInAnOutput: the reader takes the result of a static call for its arguments. The
// output keeps the protection that this gives it, and the page has a record of its own.
func TestStaticPageCallInAnOutput(t *testing.T) {
	for body, protection := range map[string]string{
		"echo Made\\Up\\Pages::shown('list', ['q' => $_GET['q']]);":                   "raw",
		"$out = Made\\Up\\Pages::shown('list', ['q' => $_GET['q']]); echo $out;":      "raw",
		"echo Made\\Up\\Pages::shown('list', ['q' => htmlspecialchars($_GET['q'])]);": "encoded",
	} {
		got := map[string]string{}
		for _, u := range phpAnalyze(t, phpFixture(t, map[string]string{"web/list.tpl": "<p>{$q}</p>", "s.php": "<?php\n" + body + "\n"}), "").Uses {
			if u.Kind == "xss_candidate" {
				got[u.Sink.Kind] = u.XSS.Protection
			}
		}
		page := got[analysis.TemplateRender]
		delete(got, analysis.TemplateRender)
		if len(got) != 1 || page != "unknown" {
			t.Errorf("%s: %v, page %q", body, got, page)
		}
		for _, p := range got {
			if p != protection {
				t.Errorf("%s: the output is %s, want %s", body, p, protection)
			}
		}
	}
}

// TestPageFunctionsAreReadLast: many functions that only name a page do not take the place of one
// with a dangerous call.
func TestPageFunctionsAreReadLast(t *testing.T) {
	var many strings.Builder
	for i := range analysis.MaxFunctionEntries + 3 {
		fmt.Fprintf(&many, "function a%d($p, $q) { return $p->fill('list.tpl', ['q' => $q]); }\nfunction b%d($p) { return $p->fill('list.tpl'); }\n", i, i)
	}
	r := phpAnalyze(t, phpFixture(t, map[string]string{"web/list.tpl": "<p>{$q}</p>", "a.php": "<?php\n" + many.String(),
		"z.php": "<?php\nfunction find($db, $id) { return $db->whereRaw('id = ' . $id); }\nfunction run($c) { system($c); }\n"}), "")
	kinds := map[string]bool{}
	for _, u := range r.Uses {
		kinds[u.Kind] = true
	}
	if !kinds["sql_query_candidate"] || !kinds["command_execution_candidate"] || !hasGap(r.Gaps, "work_limit") {
		t.Errorf("%v", kinds)
	}
}

// TestPageCallOfAKnownCall: a call that the reader knows and that is no render, such as a redirect to
// a route with the name of a page, has no page.
func TestPageCallOfAKnownCall(t *testing.T) {
	for _, call := range []string{"$this->redirectToRoute('list', ['q' => $q])", "$this->json(['list', 'q' => $q])", "$this->redirect('list?q=' . $q)"} {
		r := phpAnalyze(t, phpFixture(t, map[string]string{
			"composer.json":            `{"require":{"symfony/framework-bundle":"^7.0","symfony/twig-bundle":"^7.0"},"autoload":{"psr-4":{"App\\\\":"src/"}}}`,
			"templates/list.html.twig": "<p>{{ q|raw }}</p>",
			"src/Controller/S.php":     "<?php\nnamespace App\\Controller;\nuse Symfony\\Bundle\\FrameworkBundle\\Controller\\AbstractController;\nuse Symfony\\Component\\HttpFoundation\\{Request, Response};\nuse Symfony\\Component\\Routing\\Attribute\\Route;\nclass S extends AbstractController {\n  #[Route('/s')]\n  public function s(Request $request): Response { $q = $request->query->get('q'); return " + call + "; }\n}\n"}), "")
		for _, u := range r.Uses {
			if u.Kind == "xss_candidate" {
				t.Errorf("%s: %s", call, u.Sink.Text)
			}
		}
	}
}

// TestValueNamedLikeAPage: a value can have the name of a page. The page that is shown later reaches it
// by that name: user and name are a record each. What another call hands to a page of its own stays there. The function
// has no route.
func TestValueNamedLikeAPage(t *testing.T) {
	for body, want := range map[string]string{
		"$v->put('user', ['name' => $a]); $v->show('profile.tpl');":                                    "$v->show('profile.tpl') | web/profile.tpl |\n$v->show('profile.tpl') | web/profile.tpl |",
		"$v->put('user', $a); $v->show('profile.tpl');":                                                "$v->show('profile.tpl') | web/profile.tpl |",
		"$v->put('q', $a); $v->show('list.tpl');":                                                      "$v->show('list.tpl') | web/list.tpl |",
		"if (!$a) { $v->show('error', ['message' => $b]); return; } $v->show('list.tpl', ['q' => 1]);": "$v->show('error', ['message' => $b]) | web/error.tpl |\n$v->show('list.tpl', ['q' => 1]) | web/list.tpl |", // the second one stays in Review
		"return Made\\view('profile')->with('user', ['name' => $a]);":                                  "Made\\view('profile')->with('user', ['name' => $a]) | web/profile.tpl | s.php Made\\view('profile')",
		"return Made\\view('profile')->with('user.tpl', ['name' => $a]);":                              "Made\\view('profile')->with('user.tpl', ['name' => $a]) | web/user.tpl |",
	} {
		got, _ := pageCallTexts(t, map[string]string{"web/user.tpl": "<p>{$name}</p>", "web/profile.tpl": "<p>{$user.name}</p>", "web/list.tpl": "<p>{$q} {$message}</p>", "web/error.tpl": "<p>{$message}</p>",
			"s.php": "<?php\nfunction run($a, $b) { $v = new Made\\Up\\Pages(); " + body + " }\n"})
		got = slices.DeleteFunc(got, func(g string) bool { return strings.HasPrefix(g, "$v->put(") })
		if strings.Join(got, "\n") != want {
			t.Errorf("%s: %q, want %q", body, got, want)
		}
	}
}

// recordTexts are the records of page calls: sure, held, or the name of the one value that an earlier line gave. q@error stands
// beside the text error. A star says that the code of the record does not go from the value to the page call.
func recordTexts(uses []analysis.CandidateUse) string {
	var out []string
	for _, u := range uses {
		name, _, earlier := analysis.EarlierValue(u)
		given, code := "", ""
		for _, e := range u.Context {
			switch e.Kind {
			case analysis.PageValueInside:
				name += "@" + e.Text
			case analysis.PageValueGiven:
				given = e.Text
			case analysis.PageValueCode:
				code = e.Text
			}
		}
		if earlier && (given == "" || !strings.HasPrefix(code, given) || !strings.HasSuffix(code, u.Sink.Text)) {
			name += "*"
		}
		switch {
		case earlier:
			out = append(out, name)
		case slices.ContainsFunc(u.Gaps, analysis.NothingToAsk):
			out = append(out, "held")
		default:
			out = append(out, "sure")
		}
	}
	return strings.Join(out, " ")
}

// TestValueSetEarlier: each value that an earlier line gave the object of a page has its own record. Where
// the request cannot show what happens to it, it is held.
func TestValueSetEarlier(t *testing.T) {
	for body, want := range map[string]string{
		"$v->show('list.tpl', ['q' => $a]);":                                                                    "sure",
		"$v->put('n', 1); $v->show('list.tpl', ['q' => $a]);":                                                   "sure",
		"$v->put('other', $a); $v->show('list.tpl', ['q' => $a]);":                                              "sure",
		"$v->put('q', $a); $v->show('list.tpl');":                                                               "q",
		"$v->put('q', $a); $v->put(['q' => 'all', 'n' => $b]); $v->show('list.tpl');":                           "q n",
		"$p = Made\\view('list'); $p->put('q', $a); return $p;":                                                 "held",
		"$p = Made\\view('list'); $p->put('q', $a); $p->put('n', 1); return $p;":                                "held",
		"$p = Made\\view('list'); $p->put('q', $a); $p->put('q', 'all'); return $p;":                            "held",
		"$d['q'] = $a; $v->show('list.tpl', $d);":                                                               "held",
		"$d['q'] = 'all'; $d['q'] = $a; $v->show('list.tpl', $d);":                                              "held",
		"$d['q'] = $a; $d['q'] = 'all'; $v->show('list.tpl', $d);":                                              "held",
		"$d = []; $d['q'] = $a; $d['q'] = 'all'; $v->show('list.tpl', $d);":                                     "held",
		"$d = ['q' => $a]; $d['q'] = 'all'; $v->show('list.tpl', $d);":                                          "held",
		"$d = ['q' => $a]; unset($d['q']); $v->show('list.tpl', $d);":                                           "held",
		"$v->show('list.tpl', [...$_GET, 'n' => 'all']);":                                                       "held",
		"return Made\\view('list')->put('q', $a)->put('q', 'all');":                                             "held",
		"return Made\\view('list')->put('q', $a)->put(['q' => 'all']);":                                         "held",
		"return Made\\view('list')->put('q', $a)->put('n', 'all');":                                             "held",
		"return Made\\view('list')->put('q', 'all')->put('q', $a);":                                             "sure",
		"$d = ['q' => $a]; $v->show('list.tpl', [...$d, 'q' => 'all']);":                                        "held",
		"$d = ['q' => 'x', 'n' => $b]; $d['q'] = 'all'; $v->show('list.tpl', $d);":                              "held",
		"$d = ['q' => $a]; $d['other'] = 'all'; $v->show('list.tpl', $d);":                                      "held",
		"$d['q'] = 'all'; $d = ['q' => $a]; $v->show('list.tpl', $d);":                                          "held",
		"$v->put('q', $a); $v->put('n', $b); $v->put('q', 'all'); $v->show('list.tpl');":                        "q n",
		"$v->q = $a; $v->show('list.tpl');":                                                                     "q",
		"$v->data->q = $a; $v->data->q = 'all'; $v->show('list.tpl');":                                          "q",
		"$v->data['q'] = $a; $v->data = []; $v->show('list.tpl');":                                              "q",
		"$v->data = ['q' => $a]; $v->show('list.tpl');":                                                         "held",
		"$v->$b = $a; $v->show('list.tpl');":                                                                    "",
		"$v->put('user', ['q' => $a]); $v->show('list.tpl');":                                                   "user held",
		"$v->log->q = $a; $v->data->show('list.tpl');":                                                          "",
		"$v->data->q = $a; $v->data->show('list.tpl');":                                                         "q",
		"$v->put('q', $a); prepare($v); $v->show('list.tpl');":                                                  "held",
		"$v->put('q', $a); prepare($a); $v->show('list.tpl');":                                                  "q",
		"$w = $v; $v->put('q', $a); $w->put('q', 'all'); $v->show('list.tpl');":                                 "q",
		"$v->put('q', $a); $this->fix($v); $v->show('list.tpl');":                                               "held",
		"$fix = function () use ($v) { $v->clear(); }; $v->put('q', $a); $fix(); $v->show('list.tpl');":         "q",
		"$v->put('q', $a)->put('q', 'all'); $v->show('list.tpl');":                                              "q",
		"$v->put('q', $a); if ($b) { $v->put('q', 'all'); } $v->show('list.tpl');":                              "q",
		"$v->view->put('q', $a); if ($b) { $v = new Made\\Up\\Pages(); } $v->view->show('list.tpl');":           "q",
		"$v->put('q', $a); $v = new Made\\Up\\Pages(); $v->show('list.tpl');":                                   "",
		"$v->put('q', $a); $v->vars = ['q' => 'all']; $v->show('list.tpl');":                                    "q",
		"$v->put('q', $a); $v->put('q', $b); $v->show('list.tpl');":                                             "q q",
		"$v->put('q', $a); $v->clear('q'); $v->show('list.tpl');":                                               "q",
		"$v->put('q', $a); $v->show('list.tpl', ['q' => 'all']);":                                               "q",
		"$this->v->put('q', $a); $this->v->show('list.tpl');":                                                   "q",
		"$this->log->put('q', $a); $this->v->show('list.tpl');":                                                 "",
		"$this->v->put('q', $a); $this->v->put('q', 'all'); $this->v->show('list.tpl');":                        "q",
		"$log = function () { $this->log(1); }; $this->v->put('q', $a); $log(); $this->v->show('list.tpl');":    "q",
		"$log = function () { $this->v->log(1); }; $this->v->put('q', $a); $log(); $this->v->show('list.tpl');": "q",
		"$v->put('error', ['q' => $a]); $v->show('list.tpl');":                                                  "sure q@error",
		"$w = &$v; $v->put('q', $a); $w->put('q', 'all'); $v->show('list.tpl');":                                "q",
		"$c = ['v' => $v]; $v->put('q', $a); $c['v']->put('q', 'all'); $v->show('list.tpl');":                   "q",
		"$w = $v->put('q', $a); $w->put('q', 'all'); $v->show('list.tpl');":                                     "q",
		"prepare($v); $v->put('q', $a); $v->show('list.tpl');":                                                  "q",
		"$v->data->q .= $a; $v->show('list.tpl');":                                                              "q",
		"$v->put('q', $a); extract($b); $v->show('list.tpl');":                                                  "q",
		"$this->all['v']->put('q', $a); $this->all['v']->show('list.tpl');":                                     "q",
		"$this->app()->view->put('q', $a); $this->app()->view->show('list.tpl');":                               "held",
		"$this->app()->put('q', $a); $this->app()->show('list.tpl');":                                           "held",
		"$this->app()->view->put('q', $a); $this->app($b)->view->show('list.tpl');":                             "",
		"$v->put('q', $a); prepare([$v]); $v->show('list.tpl');":                                                "held",
		"$v->put('q', $a); $w = $v; $v->show('list.tpl');":                                                      "held",

		"if ($b) { $n = $a; include 'web/part.php'; } $v->put('q', $a); $v->show('part.php');": "q",

		// A line of a part that has ended before the page call cannot reach it.
		"if ($b) { $v->put('q', $a); return; } $v->show('list.tpl');":                                                         "held",
		"if ($b) { $v->put('q', $a); exit; } $v->show('list.tpl');":                                                           "held",
		"if ($b) { $v->put('q', $a); } else { $v->show('list.tpl'); }":                                                        "held",
		"if ($b) { $v->put('q', $a); } elseif ($a) { $v->show('list.tpl'); }":                                                 "held",
		"switch ($b) { case 1: $v->put('q', $a); break; default: $v->show('list.tpl'); }":                                     "held",
		"switch ($b) { case 1: $v->put('q', $a); default: $v->show('list.tpl'); }":                                            "q",
		"while (true) { switch ($b) { case 1: $v->put('q', $a); break 2; } return; } $v->show('list.tpl');":                   "q",
		"while ($b) { if ($b->x) { $v->put('q', $a); } else { $v->show('list.tpl'); } }":                                      "q",
		"switch ($b) { case 1: $v->put('q', $a); break; } $v->show('list.tpl');":                                              "q",
		"foreach ($b as $x) { if ($x) { $v->put('q', $a); } else { $v->show('list.tpl'); } }":                                 "q",
		"for (;;) { if ($b) { $v->put('q', $a); } else { $v->show('list.tpl'); } }":                                           "q",
		"do { if ($b) { $v->put('q', $a); } else { $v->show('list.tpl'); } } while ($b);":                                     "q",
		"try { $v->put('q', $a); return b(); } catch (E $e) { $v->show('list.tpl'); }":                                        "q",
		"if ($b) { b(); } elseif ($v->put('q', $a)) { b(); } else { $v->show('list.tpl'); }":                                  "q",
		"if ($b) { $this->v->put('q', $a); return; } $this->v->show('list.tpl');":                                             "held",
		"switch ($b) { case 1: try { $v->put('q', $a); b(); } catch (E $e) { b($e); } break; case 2: $v->show('list.tpl'); }": "held",
		"if ($b) { if ($a) { b(); } elseif ($v->put('q', $a)) { b(); } return; } $v->show('list.tpl');":                       "held",
		"foreach ($b as $x) { $v->put('q', $a); if ($x) { break; } return; } $v->show('list.tpl');":                           "q",
		"switch ($b) { case 1: $v->put('q', $a); if ($a) { continue; } return; } $v->show('list.tpl');":                       "q",
		"if ($b) { $v->put('q', $a); throw new E(); } $v->show('list.tpl');":                                                  "held",
		"if ($b) { $v->put('q', $a); $a ?? throw new E(); } $v->show('list.tpl');":                                            "q",
		"if ($b): $v->put('q', $a); return; endif; $v->show('list.tpl');":                                                     "held",
		"if ($b): $v->put('q', $a); elseif ($a): $v->show('list.tpl'); endif;":                                                "held",
		"try { b(); } catch (E $e) { $v->put('q', $a); return; } $v->show('list.tpl');":                                       "held",
		"if ($b) { $v->put('q', $a); goto end; return; } end: $v->show('list.tpl');":                                          "q",
		"for (;;) { if ($b) { $v->put('q', $a); return; } $v->show('list.tpl'); }":                                            "held",
		"while ($b) { if ($b->x) { $v->put('q', $a); return; } $v->show('list.tpl'); }":                                       "held",
		"do { if ($b) { $v->put('q', $a); return; } $v->show('list.tpl'); } while ($b);":                                      "held",
		"foreach ($b as $x) { if ($x) { $v->put('q', $a); return; } $v->show('list.tpl'); }":                                  "held",
		"if ($b) { try { $v->put('q', $a); return; } finally { b(); } } $v->show('list.tpl');":                                "held",
		"if ($b) { $v->put('q', $a); die('x'); } $v->show('list.tpl');":                                                       "held",
		"if ($b) { $v->put('q', $a); $v->show('error.tpl'); return; } $v->show('list.tpl');":                                  "q held",
		"if ($b) { $v->put('q', $a); Die; } $v->show('list.tpl');":                                                            "held",
		"$v->put('q', $a); try { } catch (E $e) { return; } $v->show('list.tpl');":                                            "q",
		// A function inside another one can run again. The next run has the object only when it comes from outside.
		"array_map(function ($x) use ($v, $a) { if (!$x) { $v->put('q', $a); return; } $v->show('list.tpl'); }, $b);":                         "q",
		"array_map(function ($x) use ($a) { if (!$x) { $this->v->put('q', $a); return; } $this->v->show('list.tpl'); }, $b);":                 "q",
		"array_map(function ($x) use ($a) { $w = new Made\\Up\\Pages(); if (!$x) { $w->put('q', $a); return; } $w->show('list.tpl'); }, $b);": "held",
	} {
		_, uses := pageCallTexts(t, map[string]string{"web/list.tpl": "<p>{$q} {$n} {$user}</p>", "web/part.php": "<p><?= $n ?> <?= $q ?></p>", "web/error.tpl": "<p>{$q}</p>",
			"s.php": "<?php\nfunction run($a, $b) { $v = new Made\\Up\\Pages(); " + body + " }\n"})
		if got := recordTexts(uses); got != want {
			t.Errorf("%s: %s, want %s", body, got, want)
		}
	}
}

// TestValueSetEarlierForKnownRender: a render that the reader knows gets such a value too.
func TestValueSetEarlierForKnownRender(t *testing.T) {
	for body, want := range map[string]string{
		"$this->q = $request->query->get('q'); return $this->render('list.html.twig');":                                     "q",
		"$this->put('q', $request->query->get('q')); return $this->render('list.html.twig');":                               "q",
		"$this->q = $request->query->get('q'); return $this->render('list.html.twig', ['n' => $request->query->get('n')]);": "q",
		"$a = $request->query->get('q'); $this->put('q', $a); return $this->render('list.html.twig', ['n' => $a]);":         "q",
		"$a = $request->query->get('q'); $this->put('q', $a); return $this->render('list.html.twig', ['q' => $a]);":         "",
		"$this->put('q', made_up($request->query->get('q'))); return $this->render('list.html.twig');":                      "q",
	} {
		var uses []analysis.CandidateUse
		for _, u := range phpAnalyze(t, phpFixture(t, map[string]string{"templates/list.html.twig": "<p>{{ q|raw }} {{ n|raw }}</p>",
			"composer.json": `{"require":{"symfony/framework-bundle":"^7.0","symfony/twig-bundle":"^7.0"},"autoload":{"psr-4":{"App\\\\":"src/"}}}`,
			"src/C.php":     "<?php\nnamespace App;\nuse Symfony\\Bundle\\FrameworkBundle\\Controller\\AbstractController;\nuse Symfony\\Component\\Routing\\Attribute\\Route;\nuse Symfony\\Component\\HttpFoundation\\Request;\nclass C extends AbstractController {\n#[Route('/s')]\npublic function s(Request $request) { " + body + " } }\n"}), "").Uses {
			if _, _, earlier := analysis.EarlierValue(u); earlier {
				if u.APIModel.ID != analysispacks.PageCallContract || u.XSS.ContentType != "unknown" {
					t.Errorf("%s: the question depends on who shows the page", body)
				}
				uses = append(uses, u)
			}
		}
		if got := recordTexts(uses); got != want {
			t.Errorf("%s: %s, want %s", body, got, want)
		}
	}
}

// TestCertainValues: the forms in which the value that the page gets is certain, and forms in which another line can
// have replaced it. The model is asked about the first ones only. The second list can never be complete: a form
// that the rule does not know has to stay in Review too.
func TestCertainValues(t *testing.T) {
	const functions = "<?php function build($q) { return ['q' => $q]; }\nfunction late($q) { $d = ['q' => $q]; $d['q'] = 'x'; return $d; }\n"
	for asked, bodies := range map[bool][]string{
		true: {
			`$user=['q'=>$q]; echo Made\show('user.tpl',compact('user'));`,
			`echo Made\show('user.tpl',['user'=>$_POST]);`,
			`$d=['q'=>$q]; echo Made\show('list.tpl',$d);`,
			`echo Made\show('list.tpl',compact('q'));`,
			`$t=trim($q); track($t); echo Made\show('list.tpl',['q'=>$t]);`,
			`$u=['q'=>$q]; echo Made\show('user.tpl',['user'=>$u]);`,
		},
		false: {
			// The value arrives here, and the rule does not see it: a finding in Review.
			`$d=['q'=>$q]; function put(&$d) { $d['n']='x'; } echo Made\show('list.tpl',$d);`,
			`$d=['q'=>$q]; function other() { $d=['q'=>'x']; $d['q']='y'; } echo Made\show('list.tpl',$d);`,
			`echo Made\show('list.tpl',build($q));`,
			`$d=[]; $d['q']=$q; echo Made\show('list.tpl',$d);`,
			`$d['q']=$q; $d['title']='x'; echo Made\show('list.tpl',$d);`,
			`$d=['q'=>$q]; echo Made\show('list.tpl',array_merge($d,['title'=>'x']));`,
			`$d=['q'=>$q]; $d['title']=count($d); echo Made\show('list.tpl',[...$d,'n'=>1]);`,
			`$d['q']='<b>'; $d['q'].=$q; echo Made\show('list.tpl',$d);`,
			`$rows=[]; $rows[]=$q; echo Made\show('list.tpl',['q'=>$rows]);`,
			`$v=Made\view('list.tpl'); $v->with('q',$q); echo $v;`,
			`$v=Made\view('list.tpl')->with('q',$q)->with('n',1); echo $v;`,
			// Another line replaces the value, or can.
			`$user=['q'=>$q]; clean($user); echo Made\show('user.tpl',compact('user'));`,
			`echo Made\show('list.tpl',array_merge($_POST,['q'=>'x']));`,
			`echo Made\show('list.tpl',['q'=>'x']+$_POST);`,
			`$t=$q; function reset_() { global $t; $t='x'; } array_map('reset_', [1]); echo Made\show('list.tpl',['q'=>$t]);`,
			`$d=['q'=>$q]; function reset_() { global $d; $d['q']='x'; } array_map('reset_', [1]); echo Made\show('list.tpl',$d);`,
			`$d=['q'=>$q]; function reset_() { global $d; $d=['q'=>'x']; } array_map('reset_', [1]); echo Made\show('list.tpl',$d);`,
			`$v=Made\view('list.tpl'); $v->with('q',$q); $v->with('q','x'); echo $v;`,
			`$v=Made\view('list.tpl'); $a=fn() => $v->with('q','x'); $v->with('q',$q); $a(); echo $v;`,
			`echo Made\show('list.tpl',late($q));`,
			`$d=['q'=>$q]; $e=&$d; $e['q']='x'; echo Made\show('list.tpl',$d);`,
			`$d=['q'=>$q]; clean($d); echo Made\show('list.tpl',$d);`,
			`$d=['q'=>$q]; unset($d['q']); echo Made\show('list.tpl',$d);`,
			`$d=['q'=>$q]; $k='q'; $d[$k]='x'; echo Made\show('list.tpl',$d);`,
			`$d=['q'=>$q]; [$d['q']]=['x']; echo Made\show('list.tpl',$d);`,
			`$d=['q'=>$q]; foreach($d as &$x){$x='x';} echo Made\show('list.tpl',$d);`,
			`$d=['q'=>$q]; $f=function() use (&$d){$d['q']='x';}; $f(); echo Made\show('list.tpl',$d);`,
			`$d=['q'=>$q]; array_walk($d,'clean'); echo Made\show('list.tpl',$d);`,
			`$d=['q'=>$q]; echo Made\show('list.tpl',array_merge($d,['q'=>'x']));`,
			`$d=['q'=>$q]; $d=array_merge($d,['q'=>'x']); echo Made\show('list.tpl',$d);`,
			`$d=['q'=>$q]; array_pop($d); echo Made\show('list.tpl',$d);`,
			`$u=['q'=>$q]; $u['q']='x'; echo Made\show('user.tpl',['user'=>$u]);`,
			`$v=new Made\Bag(); $v->set('q',$q); $v->set('q','x'); echo Made\show('list.tpl',$v);`,
			`$v=Made\view('list.tpl')->with('q',$q); $v->with('q','x'); echo $v;`,
			`$v=Made\view('list.tpl')->with('q',$q); $w=$v; $w->with('q','x'); echo $v;`,
			`$v=Made\view('list.tpl')->with('q',$q); $v->with(['q'=>'x']); echo $v;`,
			`$v=Made\view('list.tpl')->with('q',$q); $v->q='x'; echo $v;`,
			`$v=Made\view('list.tpl')->with('q',$q); $v->reset(); echo $v;`,
		},
	} {
		for _, body := range bodies {
			shown := false // with its page: an output that is asked without one is no page call
			for _, u := range phpAnalyze(t, phpFixture(t, map[string]string{"composer.json": "{}", "v/list.tpl": "<p>{$q}</p>", "v/user.tpl": "<p>{$user.q}</p>", "lib.php": functions, "s.php": "<?php $q = $_GET['q']; " + body}), "").Uses {
				shown = shown || slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return e.Kind == analysis.TemplateSource }) && !slices.ContainsFunc(u.Gaps, analysis.NothingToAsk)
			}
			if shown != asked {
				t.Errorf("%s: asked %v, want %v", body, shown, asked)
			}
		}
	}
}

// TestHeldNextToAsked: a value that was set earlier has a record of its own next to the one that the call hands over.
func TestHeldNextToAsked(t *testing.T) {
	_, uses := pageCallTexts(t, map[string]string{"web/list.tpl": "<p>{$q} {$n}</p>",
		"s.php": "<?php\nfunction run($a, $b) { $v = new Made\\Up\\Pages(); $v->put('n', $b); $v->show('list.tpl', ['q' => $a]); }\n"})
	held := func(u analysis.CandidateUse) bool { return slices.ContainsFunc(u.Gaps, analysis.NothingToAsk) }
	if len(uses) != 2 || recordTexts(uses) != "sure n" || uses[0].ID == uses[1].ID || uses[0].Dependencies[0].Source.Span == uses[1].Dependencies[0].Source.Span {
		t.Errorf("%d records: %+v", len(uses), uses)
	} // Two values that start with the same part of the request: the one that is certain does not take the place of the other.
	_, uses = pageCallTexts(t, map[string]string{"web/list.tpl": "<p>{$q} {$rows}</p>",
		"s.php": "<?php\nfunction run($a) { $rows = ['n' => $a]; fill($rows); Made\\show('list.tpl', ['q' => $a, 'rows' => $rows]); }\n"})
	if len(uses) != 2 || held(uses[0]) == held(uses[1]) {
		t.Errorf("one source: %d records: %+v", len(uses), uses)
	}

}

// TestEveryChange puts each way to replace a value together with each way to hand it over. No pair may be asked about.
func TestEveryChange(t *testing.T) {
	changes := []string{"$d['q']='x'", "$d[$k]='x'", "unset($d['q'])", "$d=['q'=>'x']", "$d=[...$d,'q'=>'x']", "$d=array_merge($d,['q'=>'x'])", "$d+=['q'=>'x']", "$e=&$d; $e['q']='x'", "[$d['q']]=['x']", "clean($d)", "Made\\clean($d)", "array_pop($d)", "foreach ($d as &$n) { $n='x'; }", "$f=function() use (&$d) { $d['q']='x'; }; $f()", "extract(['d'=>[]]); unset($d['q'])"}
	maps := []string{"['q'=>$q]", "['q'=>$q,'name'=>$name]", "compact('q','name')", "[...Made\\more(),'q'=>$q,'name'=>$name]"}
	hands := []string{"$d", "[...$d]", "array_merge($d,['n'=>1])", "$d+['n'=>1]", "['q'=>$d['q'],'name'=>$name]"}
	outs := []string{"echo Made\\show('list.tpl',%s)", "Made\\show('list.tpl',%s)", "$html=Made\\show('list.tpl',%s); echo $html", "echo Made\\open('list.tpl')->fill(%s)", "$v=Made\\open('list.tpl'); echo $v->fill(%s)"}
	files := map[string]string{"composer.json": "{}", "v/list.tpl": "<p>{$q} {$name} {$rows}</p>"}
	code := map[string]string{}
	add := func(line string) {
		name := fmt.Sprintf("s%d.php", len(code))
		code[name] = line
		start := "$q=$_GET['q']; $name=$_GET['name']; $k='q'; "
		if strings.Contains(line, "$_GET") {
			start = ""
		}
		files[name] = "<?php " + start + line
	}
	for _, m := range maps {
		for _, hand := range hands {
			for o, out := range outs {
				if o > 0 && hand != hands[0] {
					continue // each change with each hand-over, and with each output
				}
				show := fmt.Sprintf(out, hand)
				for _, change := range changes {
					add("$d=" + m + "; " + change + "; " + show + ";")
				}
				add("$d=" + m + "; foreach ([1,2] as $i) { " + show + "; $d['q']='x'; }")
				if hand == "$d" && !strings.HasPrefix(m, "compact") { // the control: the same code without a change is asked about
					add("$d=" + m + "; " + show + "; // weak")
				}
			}
		}
	}
	for _, change := range []string{"$v->with('q','x')", "$v->with(['q'=>'x'])", "$v->reset()", "$v->data=[]", "$w=$v; $w->with('q','x')", "clean($v)"} {
		add("$v=Made\\open('list.tpl',['q'=>$q,'name'=>$name]); " + change + "; echo $v;")
		add("$v=Made\\open('list.tpl')->with(['q'=>$q,'name'=>$name]); " + change + "; echo $v;")
	}
	add("echo Made\\open('list.tpl',['q'=>$q,'name'=>$name])->with('q','x');")
	add("$o->v=Made\\open('list.tpl',['q'=>$q,'name'=>$name]); $o->v->with('q','x'); echo $o->v;")
	for _, change := range []string{"unset($_GET['q'])", "$_GET['q']='x'", "$_GET=array_map('strip_tags',$_GET)", "clean($_GET)", "foreach ($_GET as &$n) { $n='x'; }"} {
		for _, out := range []string{"echo Made\\show('list.tpl',%s);", "$f=function() { echo Made\\show('list.tpl',%s); }; $f();", "$f=fn() => Made\\show('list.tpl',%s); echo $f();", "function page() { echo Made\\show('list.tpl',%s); } page();"} {
			add(change + "; " + fmt.Sprintf(out, "$_GET"))
			add(change + "; " + fmt.Sprintf(out, "[...$_GET]"))
			add(change + "; " + fmt.Sprintf(out, "['rows'=>$_GET]"))
		}
	}
	add("function page() { echo Made\\show('list.tpl',$_GET); } page(); // weak")
	// Two calls for one output: the certain one does not bring the held value of the other one back.
	add("echo Made\\open('list.tpl')->with('q',$q)->with('q','x')->with('name',$name);")
	add("$d=['q'=>$q]; $d['q']='x'; echo Made\\show('list.tpl',$d) . Made\\show('list.tpl',['name'=>$name]);")
	asked := map[string]bool{}
	for _, u := range phpAnalyze(t, phpFixture(t, files), "").Uses {
		if slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return e.Kind == analysis.TemplateSource }) && !slices.ContainsFunc(u.Gaps, analysis.NothingToAsk) && slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool { return !strings.Contains(d.Source.Text, "'name'") }) {
			asked[u.Sink.Span.File] = true
		}
	}
	for name, line := range code {
		if want := strings.HasSuffix(line, "// weak"); asked[name] != want {
			t.Errorf("%s: asked %v, want %v", line, asked[name], want)
		}
	}
}
