package analysispacks

import (
	"slices"
	"strings"
	"testing"
)

func TestPythonPathCallLookup(t *testing.T) {
	for _, c := range []struct {
		name       string
		found, tar bool
	}{
		{"os.walk", true, false},
		{"tarfile.TarFile.open", true, true},
		{"gzip.open", true, false},
		{"tarfile.TarFile.extractall", false, false},
		{"tarfile.other", false, false},
		{"", false, false},
	} {
		var row PythonPathCall
		var ok bool
		allocs := testing.AllocsPerRun(1000, func() {
			row, ok = PythonPathCalls.Get(c.name)
		})
		if ok != c.found || row.TarReceiver != c.tar || allocs != 0 {
			t.Errorf("%q: found %t, tar %t, allocations %v, want %t, %t, 0", c.name, ok, row.TarReceiver, allocs, c.found, c.tar)
		}
	}
}

func TestPythonDestinationLookups(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		client, redirect, qualified bool
	}{
		{"xmlrpc.client.Server", true, false, true},
		{"xmlrpc.client.ServerProxy", true, false, false},
		{"flask.redirect", false, true, false},
		{"Server", false, false, false},
		{"flask.redirect_extra", false, false, false},
		{"", false, false, false},
	} {
		var row PythonNetworkClient
		var client, redirect bool
		allocs := testing.AllocsPerRun(1000, func() {
			row, client = PythonNetworkClients.Get(tc.name)
			_, redirect = PythonRedirects.Get(tc.name)
		})
		if allocs != 0 || client != tc.client || redirect != tc.redirect || row.QualifiedOnly != tc.qualified {
			t.Errorf("%q: client %t, redirect %t, qualified only %t, allocations %g", tc.name, client, redirect, row.QualifiedOnly, allocs)
		}
	}
}

func TestPythonPathTableLookups(t *testing.T) {
	for _, tc := range []struct {
		name                                 string
		transform, constructor, method, file bool
	}{
		{"pathlib.Path", true, true, false, false},
		{"os.path.abspath", true, false, false, false},
		{"resolve", false, false, true, false},
		{"write_bytes", false, false, false, true},
		{"open", false, false, false, true},
		{"pathlib.Path.open", false, false, false, false},
		{"", false, false, false, false},
	} {
		var row PythonPathTransform
		var transform, method, file bool
		allocs := testing.AllocsPerRun(1000, func() {
			row, transform = PythonPathTransforms.Get(tc.name)
			_, method = PythonPathMethods.Get(tc.name)
			_, file = PythonFileMethods.Get(tc.name)
		})
		if allocs != 0 {
			t.Errorf("%q allocated %g times per lookup group", tc.name, allocs)
		}
		if transform != tc.transform || row.Constructor != tc.constructor || method != tc.method || file != tc.file {
			t.Errorf("%q: transform %t, constructor %t, method %t, file %t, want %+v", tc.name, transform, row.Constructor, method, file, tc)
		}
	}
}

// Check the family boundaries separately from the combined index in the reader.
func TestPythonFinalNameLookups(t *testing.T) {
	checkPythonFinalNames(t, PythonCodeRoots, "eval exec compile Template from_string render_template_string")
	checkPythonFinalNames(t, PythonPathRoots,
		"remove copy copy2 copyfile move extractall save send_file send_from_directory FileResponse")
	checkPythonFinalNames(t, PythonDeserializationRoots,
		"load loads decode load_all unsafe_load unsafe_load_all full_load full_load_all")
	checkPythonFinalNames(t, PythonSQLRoots, "execute executemany executescript sql")
	checkPythonFinalNames(t, PythonPageRoots, "render render_template HTMLResponse HttpResponse Response")
	checkPythonFinalNames(t, PythonNetworkRoots, "urlopen")
}

func checkPythonFinalNames[T any](t *testing.T, table *Table[T], expected string) {
	t.Helper()
	want := strings.Fields(expected)
	slices.Sort(want)
	if got := table.Names(); !slices.Equal(got, want) {
		t.Errorf("names %v, want %v", got, want)
	}
	for _, name := range append(want, "NotAName", "") {
		var found bool
		allocs := testing.AllocsPerRun(1000, func() { _, found = table.Get(name) })
		if found != slices.Contains(want, name) || allocs != 0 {
			t.Errorf("%q found %t, allocations %v", name, found, allocs)
		}
	}
}

func TestPythonFrameworkLookups(t *testing.T) {
	checkPythonFinalNames(t, pythonFrameworkInputs, `
    flask.request.get_json
`)
	checkPythonFinalNames(t, pythonConnectionCalls, `
    sqlite3.connect
    psycopg.connect
    psycopg2.connect
    pymysql.connect
    mysql.connector.connect
`)
	checkPythonFinalNames(t, pythonFileResponses, `
    flask.send_file
    flask.send_from_directory
    starlette.responses.FileResponse
    fastapi.responses.FileResponse
`)
	checkPythonFinalNames(t, pythonTemplateSources, `
    jinja2.Environment
    jinja2.environment.Environment
    jinja2.sandbox.SandboxedEnvironment
    jinja2.Template
`)
	checkPythonFinalNames(t, pythonFrameworkOutputs, `
    flask.jsonify
    flask.render_template
    markupsafe.escape
    html.escape
    markupsafe.Markup
    django.utils.safestring.mark_safe
    django.utils.safestring.SafeString
    django.template.defaultfilters.safe
    fastapi.responses.HTMLResponse
    starlette.responses.HTMLResponse
    django.http.HttpResponse
    pyramid.response.Response
    aiohttp.web.Response
    fastapi.responses.JSONResponse
    starlette.responses.JSONResponse
`)
}

func TestDeclaredPythonExitLookup(t *testing.T) {
	checkPythonFinalNames(t, PythonExitCalls, "flask.abort werkzeug.exceptions.abort sys.exit fastapi.HTTPException")
	for _, name := range []string{"abort", "other.abort", "sys.Exit", "sys.exit_more", "fastapi.httpexception"} {
		if _, ok := PythonExitCalls.Get(name); ok {
			t.Errorf("unexpected exit call %q", name)
		}
	}
}

func TestDeclaredPythonCallbackLookup(t *testing.T) {
	checkPythonFinalNames(t, PythonCallbacks, `
 map filter sorted min max iter isinstance callable
 functools.reduce functools.cmp_to_key functools.wraps functools.update_wrapper
 itertools.groupby re.sub re.subn heapq.nlargest heapq.nsmallest
 threading.Thread threading.Timer multiprocessing.Process asyncio.to_thread
 atexit.register signal.signal
 `)
	checkPythonFinalNames(t, PythonCallbackMethods, "sort")
	for _, name := range []string{"sort", "items.sort", "Thread", "threading.thread", "Map"} {
		if _, ok := PythonCallbacks.Get(name); ok {
			t.Errorf("unexpected callback name %q", name)
		}
	}
	for _, name := range []string{"sorted", "map", "items.sort", "Sort"} {
		if _, ok := PythonCallbackMethods.Get(name); ok {
			t.Errorf("unexpected callback method %q", name)
		}
	}
}

func TestPythonLogMethodRows(t *testing.T) {
	standard := []string{"critical", "debug", "error", "exception", "info", "log", "warn", "warning"}
	keys := []string{"critical", "debug", "error", "exception", "fatal", "info", "log", "notice", "success", "trace", "warn", "warning"}
	shared := []string{PythonLogCritical, PythonLogDebug, PythonLogError, PythonLogException, PythonLogInfo, PythonLogAtLevel, PythonLogWarn, PythonLogWarning}
	if !slices.Equal(shared, standard) {
		t.Errorf("standard constants %q, want %q", shared, standard)
	}
	if PythonLoggingLog != "logging.log" || PythonLoggingException != "logging.exception" {
		t.Errorf("qualified comparisons %q and %q", PythonLoggingLog, PythonLoggingException)
	}
	if got := PythonLogMethods.Names(); !slices.Equal(got, keys) {
		t.Errorf("package methods %q, want %q", got, keys)
	}
	for _, name := range append(keys, "", "Info", "warn ", "bind", "logging.log", "logging.exception") {
		want := PythonLogMethod{Standard: slices.Contains(standard, name)}
		present := slices.Contains(keys, name)
		if got, ok := PythonLogMethods.Get(name); got != want || ok != present {
			t.Errorf("%q = %+v, %t, want %+v, %t", name, got, ok, want, present)
		}
		if n := testing.AllocsPerRun(100, func() { PythonLogMethods.Get(name) }); n != 0 {
			t.Errorf("%q lookup made %v allocations", name, n)
		}
	}
}

func TestPythonHTTPVerbs(t *testing.T) {
	want := map[string]PythonHTTPVerb{"GET": 0, "POST": 1, "PUT": 2, "PATCH": 3, "DELETE": 4, "HEAD": 5, "OPTIONS": 6}
	keys := []string{"DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"}
	if got := PythonHTTPVerbs.Names(); !slices.Equal(got, keys) {
		t.Errorf("verbs %q, want %q", got, keys)
	}
	for _, name := range append(keys, "", "get", "HeAd", "GET ", "DEL", "TRACE", "ALL", "on_get") {
		pos, present := want[name]
		if got, ok := PythonHTTPVerbs.Get(name); got != pos || ok != present {
			t.Errorf("%q = %d, %t, want %d, %t", name, got, ok, pos, present)
		}
		if n := testing.AllocsPerRun(100, func() { PythonHTTPVerbs.Get(name) }); n != 0 {
			t.Errorf("%q lookup made %v allocations", name, n)
		}
	}
}

func TestPythonRouteSelectors(t *testing.T) {
	checkPythonFinalNames(t, pythonRouteSelectors, "get post put patch delete options head route add_url_rule")
	for _, name := range []string{"GET", "Route", "head ", "my_get", "trace", "app.route", "add_url_rule_async"} {
		if _, ok := pythonRouteSelectors.Get(name); ok {
			t.Errorf("unexpected selector %q", name)
		}
	}
}

func TestPythonURLCalls(t *testing.T) {
	checkPythonFinalNames(t, PythonURLPatterns, "django.urls.path django.urls.re_path django.conf.urls.url")
	checkPythonFinalNames(t, PythonURLIncludes, "django.urls.include django.conf.urls.include")
	for _, name := range []string{"path", "django.urls.Path", "django.urls.url", "django.conf.urls.path", "django.urls.path.extra", "other.urls.include", "django.urls.Include"} {
		if _, ok := PythonURLPatterns.Get(name); ok {
			t.Errorf("unexpected pattern %q", name)
		}
		if _, ok := PythonURLIncludes.Get(name); ok {
			t.Errorf("unexpected include %q", name)
		}
	}
}

func TestPythonLogOptions(t *testing.T) {
	checkPythonFinalNames(t, PythonLogOptions, "exc_info stack_info stacklevel")
	for _, name := range []string{"EXC_INFO", "Stack_info", "stackLevel", "stacklevel2", "logging.exc_info", "file", "flush", "level", "extra"} {
		if _, ok := PythonLogOptions.Get(name); ok {
			t.Errorf("unexpected logging option %q", name)
		}
	}
}

func TestPythonClassNames(t *testing.T) {
	checkPythonFinalNames(t, PythonKeepingMarks, "classmethod staticmethod functools.cache functools.lru_cache functools.total_ordering")
	checkPythonFinalNames(t, PythonKeepingModules, "contextlib dataclasses typing abc")
	checkPythonFinalNames(t, PythonPlainBaseModules, "enum typing dataclasses abc")
	for _, key := range []string{"ClassMethod", "cache", "functools.cached_property", "functools", "abc"} {
		if _, ok := PythonKeepingMarks.Get(key); ok {
			t.Errorf("unexpected decorator %q", key)
		}
	}
	if _, ok := PythonKeepingModules.Get("enum"); ok {
		t.Error("enum accepted for decorators")
	}
	if _, ok := PythonPlainBaseModules.Get("contextlib"); ok {
		t.Error("contextlib accepted for bases")
	}
}

func TestPythonRegexFlagRows(t *testing.T) {
	checkPythonFinalNames(t, PythonRegexFlags, "re.I re.X re.A re.S re.M re.IGNORECASE re.VERBOSE re.ASCII re.DOTALL re.MULTILINE")
	for _, tc := range []struct {
		name, want string
	}{
		{"re.I", "i"}, {"re.X", "x"}, {"re.A", "a"}, {"re.S", "s"}, {"re.M", "m"},
		{"re.IGNORECASE", "i"}, {"re.VERBOSE", "x"}, {"re.ASCII", "a"}, {"re.DOTALL", "s"}, {"re.MULTILINE", "m"},
		{"I", ""}, {"re.i", ""}, {"re.I2", ""}, {"rx.I", ""}, {" re.I", ""}, {"re.S|re.M", ""},
	} {
		got, ok := PythonRegexFlags.Get(tc.name)
		if string(got) != tc.want || ok != (tc.want != "") {
			t.Errorf("%q returned %q, %t, want %q, %t", tc.name, string(got), ok, tc.want, tc.want != "")
		}
	}
}

func TestPythonClientModules(t *testing.T) {
	checkPythonFinalNames(t, PythonClientModules, "requests httpx urllib urllib3")
	for _, name := range []string{"Requests", "httpx2", "urllib.request", "kit.urllib", "os", "open"} {
		if _, ok := PythonClientModules.Get(name); ok {
			t.Errorf("accepted %q as a client module root", name)
		}
	}
}

func TestPythonReceiverWriteLookup(t *testing.T) {
	checkPythonFinalNames(t, PythonReceiverWrites, "add update append extend insert pop remove discard clear setdefault")
	for _, name := range []string{"push", "list.append", "Append", "reverse", "sort", "get"} {
		if _, ok := PythonReceiverWrites.Get(name); ok {
			t.Errorf("unexpected collection method %q", name)
		}
	}
}

func TestPythonStoredArguments(t *testing.T) {
	checkPythonFinalNames(t, PythonStoredArguments, "append extend insert")
	for _, tc := range []struct {
		name  string
		index int
		found bool
	}{
		{"append", 0, true}, {"extend", 0, true}, {"insert", 1, true},
		{"add", 0, false}, {"pop", 0, false}, {"Append", 0, false}, {"list.append", 0, false},
	} {
		got, ok := PythonStoredArguments.Get(tc.name)
		if ok != tc.found || got.Index != tc.index {
			t.Errorf("%q got index %d, found %t, want %d, %t", tc.name, got.Index, ok, tc.index, tc.found)
		}
	}
}

func TestPythonDecodeCallLookup(t *testing.T) {
	checkPythonFinalNames(t, PythonDecodeCalls, `
        urllib.parse.unquote urllib.parse.unquote_plus urllib.parse.unquote_to_bytes
        urllib.parse.parse_qs urllib.parse.parse_qsl
    `)
	for _, name := range []string{"unquote", "urllib.parse.Unquote", "urllib.parse.quote", "urllib.parse.parse_qslx", "other.parse_qs"} {
		if _, ok := PythonDecodeCalls.Get(name); ok {
			t.Errorf("unexpected decoder %q", name)
		}
	}
}

func TestPythonLanguageRoots(t *testing.T) {
	checkPythonFinalNames(t, PythonLanguageRoots, "os io shutil pathlib posixpath glob subprocess re functools threading logging tempfile open print")
	for _, name := range strings.Fields("requests httpx urllib urllib3 sys os.path IO Open printout") {
		if _, ok := PythonLanguageRoots.Get(name); ok {
			t.Errorf("unexpected language root %q", name)
		}
	}
}
