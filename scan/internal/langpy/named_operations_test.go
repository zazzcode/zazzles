package langpy

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// An operation of a package is known by its name. Each case is the body of a function that
// the project does not call; a is its parameter.
func TestOperationsKnownByTheirName(t *testing.T) {
	for source, kind := range map[string]string{
		"import httpx\nclass Job:\n    def __init__(self):\n        self.web = httpx.Client()\n    def run(self, a):\n        self.web.get(a)": "ssrf",
		"import requests\nweb = requests.Session()\ndef job(a):\n    web.post(a)":                                                              "ssrf",
		"import httpx\nasync def job(a):\n    async with httpx.AsyncClient() as web:\n        await web.get(a)":                                "ssrf",
		"import aiohttp\nasync def job(a, web: aiohttp.ClientSession):\n    await web.get(a)":                                                  "ssrf",
		"import urllib3\ndef job(a):\n    urllib3.PoolManager().request('GET', a)":                                                             "ssrf",
		"import httpx\ndef job(a):\n    httpx.Client(base_url=a)":                                                                              "ssrf",
		"from kit import redirect\ndef job(a):\n    return redirect(a)":                                                                        "open_redirect",
		"import kit\nclass Page(kit.Handler):\n    def get(self, a):\n        self.redirect(a)":                                                "open_redirect",
		"import kit\n@kit.get('/a')\ndef page(a):\n    return '<b>' + a + '</b>'":                                                              "xss",
		"import kit\n@kit.get('/a')\ndef page(a):\n    return kit.html(a)":                                                                     "xss",
		"import requests\ndef job(a):\n    requests.Session().get('https://b.example/', params={'q': a})":                                      "",
		"import requests\ndef job(a):\n    web = requests.Session()\n    web.headers.get(a)":                                                   "",
		"import redis\ndef job(a):\n    redis.Redis().get(a)":                                                                                  "",
		"import http.cookies\ndef job(a):\n    http.cookies.SimpleCookie().get(a)":                                                             "",
		// A name that only looks like the operation is left to the question about the operation.
		"from kit import is_redirect\ndef job(a):\n    is_redirect(a)":                                      "open_redirect",
		"import requests\nCACHE = requests.structures.CaseInsensitiveDict()\ndef job(a):\n    CACHE.get(a)": "ssrf",
		// The standard library keeps its meaning: its own clients are clients, other names are not.
		"import urllib.request\ndef job(a):\n    urllib.request.urlretrieve(a, 'f')":    "ssrf",
		"import urllib.request\ndef job(a):\n    urllib.request.build_opener().open(a)": "ssrf",
		"import contextlib\ndef job(a):\n    contextlib.redirect_stdout(a)":             "",
		"from contextlib import redirect_stderr\ndef job(a):\n    redirect_stderr(a)":   "",
		"import urllib.parse\ndef job(a):\n    urllib.parse.urlparse(a).get(a)":         "",
		// What a request returns is a response, not a client.
		"import requests\ndef job(a):\n    requests.get('https://b.example/').json().get(a)":                         "",
		"import requests\ndef job(a):\n    data = requests.get('https://b.example/').json()\n    return data.get(a)": "",
		"import requests\ndef job(a):\n    r = requests.Session().get('https://b.example/')\n    return r.get(a)":    "",
		// Markup is a tag in a string literal; a dictionary is sent as JSON.
		"import kit\n@kit.get('/a')\ndef page(a):\n    return a if len(a)<limit else 'x'":         "",
		"import kit\n@kit.get('/a')\ndef page(a):\n    return {'html': '<b>' + a + '</b>'}":       "",
		"import kit\n@kit.get('/a')\ndef page(a):\n    body = \"<p>\" + a\n    return body":       "xss",
		"def redirect(a):\n    return [a]\ndef job(a):\n    return redirect(a)":                   "",
		"import kit\n@kit.get('/a')\ndef page(a):\n    return a":                                  "",
		"import kit, json\n@kit.get('/a')\ndef page(a):\n    return json.dumps({'b': '<b>' + a})": "",
	} {
		t.Run(source, func(t *testing.T) {
			r := pythonReport(t, map[string]string{"main.py": source + "\n"})
			got := slices.DeleteFunc(slices.Clone(r.Uses), func(u analysis.CandidateUse) bool { return u.Kind == "input_validation_candidate" })
			if kind == "" {
				if len(got) > 0 {
					t.Errorf("a record of kind %s, want none", got[0].Kind)
				}
				return
			}
			if len(got) != 1 || got[0].Kind != kind+"_candidate" {
				t.Fatalf("%d records, want one of kind %s", len(got), kind)
			}
			if kind != "xss" && !gapKind(got[0].Gaps, "operation_from_name") || len(analysis.UnreadAround(got[0])) == 0 {
				t.Errorf("the record does not say what was not read: %v", got[0].Gaps)
			}
		})
	}
}

// The line that makes the client tells the model what the object is.
func TestARequestShowsWhatMadeItsClient(t *testing.T) {
	r := pythonReport(t, map[string]string{
		"net.py":  "import requests\nweb = requests.Session()\n",
		"main.py": "from net import web\ndef job(a):\n    web.get(a)\n",
	})
	if len(r.Uses) != 1 || !slices.ContainsFunc(r.Uses[0].Context, func(e analysis.Evidence) bool {
		return e.Kind == "sink_binding" && e.Span.File == "net.py" && strings.Contains(e.Text, "requests.Session()")
	}) {
		t.Errorf("no record with the line requests.Session(): %+v", r.Uses)
	}
}
