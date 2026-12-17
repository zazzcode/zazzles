package langphp

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// functionRecords returns the names of the entries with a record of a kind, in the order
// of the report, and the records.
func functionRecords(t *testing.T, files map[string]string, kind string) ([]string, []analysis.CandidateUse, *analysis.AnalysisReport) {
	t.Helper()
	report := phpAnalyze(t, phpFixture(t, files), "")
	entry := map[string]string{}
	for _, e := range report.Entries {
		entry[e.ID] = e.Name
	}
	uses := phpUsesOfKind(report, kind)
	var names []string
	for _, u := range uses {
		names = append(names, entry[u.EntryID])
	}
	return names, uses, report
}

// Each root that reaches a dangerous call has its own record: a record of one caller says
// nothing about the values of another. Above recordsPerCall, a gap counts the rest.
func TestFunctionRootRecordPerRoot(t *testing.T) {
	t.Run("two callers, one casts", func(t *testing.T) {
		names, _, _ := functionRecords(t, map[string]string{
			"lib.php":   "<?php\nfunction run_cmd($c) { system('ls ' . $c); }\n",
			"src/A.php": "<?php\nclass A { public function a($x) { run_cmd((int)$x); } }\n",
			"src/B.php": "<?php\nclass B { public function b($x) { run_cmd($x); } }\n",
		}, "command_execution_candidate")
		if !slices.ContainsFunc(names, func(n string) bool { return strings.Contains(n, "B::b") }) {
			t.Errorf("no record under B::b: %q", names)
		}
	})
	t.Run("a page casts, a job does not", func(t *testing.T) {
		names, _, _ := functionRecords(t, map[string]string{
			"lib.php":     "<?php\nfunction run_cmd($c) { system($c); }\n",
			"page.php":    "<?php\nrequire_once 'lib.php';\nrun_cmd('ls -l /tmp/' . (int)$_GET['n']);\n",
			"src/Job.php": "<?php\nclass Job { public function handle($d) { run_cmd($d); } }\n",
		}, "command_execution_candidate")
		if !slices.ContainsFunc(names, func(n string) bool { return strings.Contains(n, "Job::handle") }) {
			t.Errorf("no record under Job::handle: %q", names)
		}
	})
	t.Run("more callers than records", func(t *testing.T) {
		code := "<?php\nfunction run($y) { exec($y); }\nclass A {\n"
		for i := range recordsPerCall + 2 {
			code += fmt.Sprintf("public function a%d($x) { run($x); }\n", i)
		}
		names, _, report := functionRecords(t, map[string]string{"a.php": code + "}\n"}, "command_execution_candidate")
		if len(names) != recordsPerCall {
			t.Fatalf("records under %q, want %d", names, recordsPerCall)
		}
		if !hasGap(report.Gaps, "work_limit") {
			t.Errorf("no gap work_limit in %v", report.Gaps)
		}
	})
}

// A function that a function of the language gets by its name is handed over: the
// language calls it with data that the flow did not read.
func TestFunctionRootNamedCallback(t *testing.T) {
	t.Run("method of the object in an array", func(t *testing.T) {
		names, _, _ := functionRecords(t, map[string]string{"src/Jobs/Export.php": "<?php\nnamespace App\\Jobs;\nclass Export {\n    public function handle(array $rows) { array_map([$this, 'one'], $rows); }\n    public function one($row) { system('convert ' . $row); }\n}\n"}, "command_execution_candidate")
		if len(names) == 0 || !strings.Contains(names[0], "Export::handle") {
			t.Errorf("records under %q, want App\\Jobs\\Export::handle", names)
		}
	})
	t.Run("function by its name in a page", func(t *testing.T) {
		names, _, _ := functionRecords(t, map[string]string{"page.php": "<?php\nfunction run_cmd($c) { system('ls ' . $c); }\nfunction each_row($v, $k) { exec('touch ' . $v); }\ncall_user_func('run_cmd', $_GET['x']);\narray_walk($_POST, 'each_row');\n"}, "command_execution_candidate")
		if len(names) != 2 {
			t.Errorf("records under %q, want one for each call", names)
		}
	})
	t.Run("is_callable hands nothing over", func(t *testing.T) {
		u := phpLanguageCallback("is_callable")
		if u {
			t.Error("is_callable is a callback of the language")
		}
	})
}

// A constructor is a root when the project makes no object of its class: what the
// constructor does with its parameters runs with data from outside.
func TestFunctionRootConstructor(t *testing.T) {
	names, _, _ := functionRecords(t, map[string]string{"src/Exporter.php": "<?php\nnamespace App;\nclass Exporter {\n    public function __construct(string $dir) { system('tar czf /tmp/out.tgz ' . $dir); }\n}\n"}, "command_execution_candidate")
	if len(names) != 1 || !strings.Contains(names[0], "Exporter::__construct") {
		t.Errorf("records under %q, want App\\Exporter::__construct", names)
	}
	names, _, _ = functionRecords(t, map[string]string{"a.php": "<?php\nclass E { public function __construct(string $dir) { system('tar ' . $dir); } }\n$e = new E('/tmp');\n"}, "command_execution_candidate")
	if len(names) != 0 {
		t.Errorf("records under %q, want none: the project makes the object with a constant", names)
	}
}

// A closure that uses a value of an enclosing function, which the project does not call,
// holds data that the flow did not read: the record has a function-origin limit.
func TestFunctionRootEnclosedValues(t *testing.T) {
	for _, tc := range []struct{ name, code string }{
		{"file that returns a function", "<?php\nreturn function ($app, array $settings) {\n    $bin = $settings['convert_bin'];\n    $app->get('/thumb', function ($request, $response) use ($bin) { exec($bin . ' in.png out.png'); return $response; });\n};\n"},
		{"function that the project does not call", "<?php\nfunction register_routes($router, $tool) {\n    $router->post('/run', function ($request, $response) use ($tool) { system($tool . ' --run'); return $response; });\n}\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, uses, _ := functionRecords(t, map[string]string{"routes.php": tc.code}, "command_execution_candidate")
			if len(uses) == 0 {
				t.Fatal("no record")
			}
			for _, u := range uses {
				if !slices.ContainsFunc(analysis.UnreadAround(u), func(g analysis.Gap) bool { return g.Kind == analysis.FunctionOriginGap }) {
					t.Errorf("record without the limit %s: %v", analysis.FunctionOriginGap, u.Gaps)
				}
			}
		})
	}
}

// The roots of a scan share one bound of work, below the number of entries: here each root
// follows a chain of helpers of its own. A gap counts the roots that were left out.
func TestFunctionRootWorkBound(t *testing.T) {
	code := "<?php\n"
	for i := range 700 {
		code += fmt.Sprintf("function f%d($x) { g%d($x); }\nfunction g%d($x) { h%d($x); }\nfunction h%d($x) { k%d($x); }\nfunction k%d($x) { exec($x); }\n", i, i, i, i, i, i, i)
	}
	_, _, report := functionRecords(t, map[string]string{"a.php": code}, "command_execution_candidate")
	if !slices.ContainsFunc(report.Gaps, func(g analysis.Gap) bool {
		return g.Kind == "work_limit" && strings.Contains(g.Detail, "were not read")
	}) {
		t.Errorf("no gap for the roots that were left out in %v", report.Gaps)
	}
}

// A failure in one root is a gap of the report, and what the root had added is taken back.
func TestFunctionRootFailure(t *testing.T) {
	inv, err := testInventory(phpFixture(t, map[string]string{"a.php": "<?php\nfunction f($x) { exec($x); }\n"}))
	if err != nil {
		t.Fatal(err)
	}
	s, err := openPHPSet(inv)
	if err != nil {
		t.Fatal(err)
	}
	defer s.close()
	h := phpFunction{module: s.modules["a.php"], fn: s.functionUses().functions["a.php"][0]}
	s.uses.uses = nil // the root fails as it reads its uses
	scratch := &analysis.AnalysisReport{}
	pick := newRecordPicker(&analysis.AnalysisReport{})
	s.readSafely(scratch, h, 0, pick)
	if len(pick.failed) != 1 || pick.failed[0].Kind != "php_analysis_failed" || len(scratch.Entries) != 0 || len(pick.roots) != 0 {
		t.Errorf("failed %v, entries %d, roots %d", pick.failed, len(scratch.Entries), len(pick.roots))
	}
}

// The gaps of the set that a kept root met are gaps of the report: here a class that two
// files declare.
func TestFunctionRootSetGaps(t *testing.T) {
	names, _, report := functionRecords(t, map[string]string{
		"d1.php": "<?php\nclass Dup {}\n", "d2.php": "<?php\nclass Dup {}\n",
		"a.php": "<?php\nclass A { public function a($x) { $d = new Dup(); exec($x); } }\n",
	}, "command_execution_candidate")
	if len(names) != 1 || !hasGap(report.Gaps, "php_class_unresolved") {
		t.Errorf("records under %q, gaps %v", names, report.Gaps)
	}
}

// A root whose flow stops at a call, past the limit of functions that it follows, did not
// read what the called function does with its value. The called function is read as a root
// of its own, also when a page has read it with a constant. Its record stands for the path
// past the stop, so the stop is no gap.
func TestFunctionRootStoppedCall(t *testing.T) {
	code := "<?php\nfunction exec_tool($c) { passthru('tool ' . $c); }\nfunction step($c) { $c = strtolower($c); if ($c) { exec_tool($c); } }\nfunction outer_step($c) { $c = ltrim($c); if ($c) { step($c); } }\n"
	body := ""
	for i := range phpRootHelperWork + 6 {
		code += fmt.Sprintf("function clean%d($v) { $w = strtoupper($v); if (strlen($w) > %d) { $w = $w . '_'; } note($w); return $w; }\n", i, i)
		body += fmt.Sprintf("        $name = clean%d($name);\n", i)
	}
	code += "function note($m) { error_log($m); }\nclass SyncTask {\n    public function perform($name) {\n" + body + "        outer_step($name);\n    }\n}\n"
	names, _, report := functionRecords(t, map[string]string{
		"src/lib.php": code,
		"index.php":   "<?php\nrequire __DIR__ . '/src/lib.php';\n$mode = $_GET['m'] > 0 ? 'a' : 'b';\nouter_step($mode);\n",
	}, "command_execution_candidate")
	if !slices.ContainsFunc(names, func(n string) bool { return strings.Contains(n, "function ") }) {
		t.Errorf("no record under a function at the call that the stopped flow leads to: %q", names)
	}
	if slices.ContainsFunc(report.Gaps, func(g analysis.Gap) bool { return strings.Contains(g.Detail, "stopped") }) {
		t.Errorf("a gap for a stop whose function was read as a root of its own: %v", report.Gaps)
	}
}

// The flow of a page stops too: here at the fifth method of a chain, past the depth. Another
// page calls that method with a constant, so no flow has read it with data from outside. It
// is read as a root of its own, and its record stands for the page's path past the stop.
func TestFunctionRootStoppedPage(t *testing.T) {
	names, _, report := functionRecords(t, stoppedPageFiles(), "command_execution_candidate")
	if !slices.ContainsFunc(names, func(n string) bool { return strings.HasPrefix(n, "function Svc::s") }) {
		t.Errorf("no record under a method past the stop of the page: %q, gaps %v", names, report.Gaps)
	}
}

// A function that the flow of an entry stopped at and that is not read as a root, here
// because the scan reads one entry file, is one gap at that function with the number of
// calls.
func TestFunctionRootStoppedUnread(t *testing.T) {
	report := phpAnalyze(t, phpFixture(t, stoppedPageFiles()), "index.php")
	var stops []analysis.Gap
	for _, g := range report.Gaps {
		if g.Kind == "work_limit" && strings.Contains(g.Detail, "stopped") {
			stops = append(stops, g)
		}
	}
	if len(stops) != 1 || stops[0].At.File != "src/Svc.php" || stops[0].At.StartLine != 7 || !strings.Contains(stops[0].Detail, "stopped at 1 calls") {
		t.Errorf("gaps for the stopped calls %v", stops)
	}
}

// Past the bound of work, a function that a flow stopped at and that was not read is a gap
// at that function with the number of calls, and the gap of the functions that were left
// out counts them all.
func TestFunctionRootStoppedPastTheBound(t *testing.T) {
	code := "<?php\n"
	for i := range 700 {
		for j, name := range []string{"f", "g", "h", "k", "l"} {
			code += fmt.Sprintf("function %s%d($x) { $x = ltrim($x); if ($x) { %s%d($x); } }\n", name, i, "ghkln"[j:j+1], i)
		}
		code += fmt.Sprintf("function n%d($x) { $x = strtolower($x); if ($x) { exec('tool ' . $x); } }\n", i)
	}
	_, _, report := functionRecords(t, map[string]string{"a.php": code}, "command_execution_candidate")
	var bound *analysis.Gap
	at := map[int]bool{}
	for i, g := range report.Gaps {
		switch {
		case g.Kind != "work_limit":
		case strings.Contains(g.Detail, "were not read"):
			bound = &report.Gaps[i]
		case strings.Contains(g.Detail, "stopped at 1 calls") && strings.Contains(g.Detail, "limit of"):
			if g.At.File != "a.php" || at[g.At.StartLine] {
				t.Fatalf("a gap of a stopped call out of place: %v", g)
			}
			at[g.At.StartLine] = true
		}
	}
	if bound == nil || !strings.Contains(bound.Detail, fmt.Sprintf("Among them, %d functions lead to a dangerous call from %d calls where the flow of an entry stopped", len(at), len(at))) || len(at) == 0 {
		t.Errorf("%d gaps at the stopped functions past the bound; the gap of the bound: %v", len(at), bound)
	}
}

func stoppedPageFiles() map[string]string {
	methods := "<?php\nclass Svc {\n"
	for i := 1; i <= 6; i++ {
		next := fmt.Sprintf("$this->s%d($v);", i+1)
		if i == 6 {
			next = "system('ls ' . $v);"
		}
		methods += fmt.Sprintf("  public function s%d($v) { $v = trim($v); %s }\n", i, next)
	}
	return map[string]string{
		"src/Svc.php": methods + "}\n",
		"index.php":   "<?php\nrequire_once 'src/Svc.php';\n$s = new Svc();\n$s->s1($_GET['c']);\n",
		"other.php":   "<?php\nrequire_once 'src/Svc.php';\n$s = new Svc();\n$s->s5('x');\n",
	}
}

// A record stands for another only where each value of the other starts at, or passes
// through, a place where one of its values starts: for a function, its parameter. F::go
// hands its value to T::run through a property, not through the parameter of T::run, so
// the record of T::run, which a hook calls, does not stand for it.
func TestFunctionRootCoveredOnlyThroughAStart(t *testing.T) {
	names, _, _ := functionRecords(t, map[string]string{
		"src/T.php": "<?php\nclass T {\n  public $cmd = 'ls';\n  public function run($arg) { system($this->cmd . ' ' . escapeshellarg($arg)); }\n}\n",
		"src/F.php": "<?php\nclass F {\n  public function go($input) { $t = new T(); $t->cmd = $input; $t->run('x'); }\n}\n",
		"src/H.php": "<?php\nclass H {\n  public function boot() { add_action('x', [new T(), 'run']); }\n}\n",
	}, "command_execution_candidate")
	if !slices.ContainsFunc(names, func(n string) bool { return strings.HasPrefix(n, "function F::go") }) || !slices.ContainsFunc(names, func(n string) bool { return strings.HasPrefix(n, "function T::run") }) {
		t.Errorf("records under %q, want F::go and T::run", names)
	}
	// Through the parameter, the record of T::run stands for F::go's.
	names, _, _ = functionRecords(t, map[string]string{
		"src/T.php": "<?php\nclass T {\n  public function run($arg) { system('ls ' . $arg); }\n}\n",
		"src/F.php": "<?php\nclass F {\n  public function go($input) { $t = new T(); $t->run(strtolower($input)); }\n}\n",
		"src/H.php": "<?php\nclass H {\n  public function boot() { add_action('x', [new T(), 'run']); }\n}\n",
	}, "command_execution_candidate")
	if len(names) != 1 || !strings.HasPrefix(names[0], "function T::run") {
		t.Errorf("records under %q, want T::run alone", names)
	}
	// Here the record of A::run starts at the parameter of its constructor, where the
	// argument that fills it is a step too. B::go's value passes that parameter and takes
	// the same steps after it: the record of A::run stands for it.
	names, _, _ = functionRecords(t, map[string]string{
		"src/A.php": "<?php\nclass A {\n  protected $out;\n  public function __construct($out = null) {\n    $this->out = $out;\n  }\n  public function run() { readfile($this->out); }\n}\n",
		"src/B.php": "<?php\nclass B extends A {\n  public function __construct($o = null, $v = false) {\n    parent::__construct($o);\n  }\n  public function go() { $this->run(); }\n}\n",
		"src/H.php": "<?php\nclass H { public function boot() { add_action('x', [new A(), 'run']); } }\n",
	}, "path_traversal_candidate")
	if len(names) != 1 || !strings.HasPrefix(names[0], "function A::run") {
		t.Errorf("records under %q, want A::run alone", names)
	}
}

// A read of the request that a page and a function share is no parameter of either: the
// page's record does not stand for the function's. Here the page and a job, past the stop
// of its flow at b5, reach the read inside readit: each keeps its own record.
func TestFunctionRootSameStartAsAPage(t *testing.T) {
	chain := ""
	for i := 1; i <= 6; i++ {
		next := fmt.Sprintf("b%d($v);", i+1)
		if i == 6 {
			next = "readit_wrap($v);"
		}
		chain += fmt.Sprintf("function b%d($v) { $v = trim($v); %s }\n", i, next)
	}
	names, _, _ := functionRecords(t, map[string]string{
		"lib.php":   "<?php\nfunction readit() { system('ls ' . $_GET['q']); }\n" + chain + "function readit_wrap($v) { readit(); }\n",
		"src/J.php": "<?php\nclass J { public function handle($d) { b1($d); } }\n",
		"page.php":  "<?php\nrequire_once 'lib.php';\nb5('x');\n",
	}, "command_execution_candidate")
	if len(names) != 2 || names[0] != "FILE /page.php" || !strings.HasPrefix(names[1], "function b5 ") {
		t.Errorf("records under %q, want the page and b5", names)
	}
}

// A shared read of the request covers a record only where the way from it to the call is
// the same. Here the read is in a helper that two callers use, each with its own code before
// the call: the record of one caller does not stand for the other's.
func TestFunctionRootSharedStartOtherWay(t *testing.T) {
	helper := "<?php\nfunction input($k) { return $_GET[$k]; }\nfunction q($sql) { global $db; return mysqli_query($db, $sql); }\n"
	for _, c := range []struct {
		name  string
		files map[string]string
		kind  string
		want  []string
	}{
		{"a page casts, a function does not", map[string]string{
			"lib.php":         helper,
			"page.php":        "<?php\nrequire_once 'lib.php';\nq('SELECT * FROM u WHERE id=' . (int)input('id'));\n",
			"src/Account.php": "<?php\nclass Account { public function find() { return q(\"SELECT * FROM u WHERE name='\" . input('name') . \"'\"); } }\n",
		}, "sql_query_candidate", []string{"FILE /page.php", "function Account::find"}},
		{"one function casts, another does not", map[string]string{
			"lib.php":   helper,
			"src/A.php": "<?php\nclass A { public function a() { return q('SELECT * FROM u WHERE id=' . intval(input('id'))); } }\n",
			"src/B.php": "<?php\nclass B { public function b() { return q(\"SELECT * FROM u WHERE n='\" . input('n') . \"'\"); } }\n",
		}, "sql_query_candidate", []string{"function A::a", "function B::b"}},
		{"a command from the body of the request", map[string]string{
			"lib.php":   "<?php\nfunction body() { return json_decode(file_get_contents('php://input'), true); }\nfunction run($c) { return shell_exec($c); }\n",
			"src/A.php": "<?php\nclass A { public function a() { $b = body(); return run('ls ' . escapeshellarg($b['d'])); } }\n",
			"src/B.php": "<?php\nclass B { public function b() { $b = body(); return run('ls ' . $b['d']); } }\n",
		}, "command_execution_candidate", []string{"function A::a", "function B::b"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			names, _, _ := functionRecords(t, c.files, c.kind)
			for _, want := range c.want {
				if !slices.ContainsFunc(names, func(n string) bool { return strings.HasPrefix(n, want) }) {
					t.Errorf("no record under %s: %q", want, names)
				}
			}
		})
	}
}

// A check before a shared read of the request protects the way that runs it only. Across
// entries, a record stands for another only from a parameter of its own function, never from
// a shared read: each way here keeps its record.
func TestFunctionRootCheckBeforeSharedRead(t *testing.T) {
	for _, c := range []struct {
		name  string
		files map[string]string
		kind  string
		want  []string
	}{
		{"a page checks, then a helper reads the request", map[string]string{
			"lib.php":     "<?php\nfunction handle() { $c = $_GET['c']; system('ls ' . $c); }\n",
			"index.php":   "<?php\nrequire_once 'lib.php';\nif (!ctype_alnum($_GET['c'] ?? '')) { exit; }\nhandle();\n",
			"src/Job.php": "<?php\nclass Job { public function run() { handle(); } }\n",
		}, "command_execution_candidate", []string{"FILE /index.php", "function Job::run"}},
		{"two hooks, one checks", map[string]string{
			"plugin.php": "<?php\nadd_action('wp_ajax_one', 'rows_one');\nadd_action('wp_ajax_nopriv_all', 'rows_all');\nfunction rows_one() { if (!is_numeric($_POST['id'] ?? '')) { wp_die(); } echo rows_get(); }\nfunction rows_all() { echo rows_get(); }\nfunction rows_get() { global $wpdb; return $wpdb->get_var('SELECT name FROM t WHERE id = ' . $_POST['id']); }\n",
		}, "sql_query_candidate", []string{"function rows_one", "function rows_all"}},
		{"a flag decides the check", map[string]string{
			"lib.php":     "<?php\nfunction handle2($strict) { $d = $_GET['d']; if ($strict && !ctype_digit($d)) { exit; } system('cat ' . $d); }\n",
			"flag.php":    "<?php\nrequire_once 'lib.php';\nhandle2(true);\n",
			"src/Job.php": "<?php\nclass Job { public function run() { handle2(false); } }\n",
		}, "command_execution_candidate", []string{"FILE /flag.php", "function Job::run"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			names, _, _ := functionRecords(t, c.files, c.kind)
			for _, want := range c.want {
				if !slices.ContainsFunc(names, func(n string) bool { return strings.HasPrefix(n, want) }) {
					t.Errorf("no record under %s: %q", want, names)
				}
			}
		})
	}
}

// A closure inside a root has parameters of its own. The record of the root, whose values
// come only from the root's parameters, does not stand for the closure's record: the values
// of the closure start in its own code, not in the root's.
func TestFunctionRootClosureInsideRoot(t *testing.T) {
	_, uses, report := functionRecords(t, map[string]string{"src/Plugin.php": "<?php\nnamespace Lib;\nclass Plugin {\n    public function register($bus, array $config) {\n        $tool = $config['tool'];\n        $bus->listen('import', function ($path) use ($tool) {\n            exec($tool . ' ' . $path);\n        });\n    }\n}\n"}, "command_execution_candidate")
	closure := ""
	for _, e := range report.Entries {
		if e.Function != nil && strings.Contains(e.Name, "(no name)") {
			closure = e.ID
		}
	}
	if !slices.ContainsFunc(uses, func(u analysis.CandidateUse) bool {
		return u.EntryID == closure && slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool { return d.Source.Span.StartLine == 6 })
	}) {
		t.Errorf("no record of the closure with the value of its parameter: %d records", len(uses))
	}
}

// A text without a slash before a path with one is the prefix of the path.
func TestGeneralRoutePrefixText(t *testing.T) {
	names, _ := outsideEntries(t, map[string]string{"plugin.php": "<?php\nadd_action('init', function () {\n    register_rest_route('myplugin/v1', '/author/(?P<id>\\d+)', array('methods' => 'GET', 'callback' => 'my_author'));\n});\nfunction my_author($request) { exec('ls ' . $request['id']); }\n"})
	if !slices.Contains(names, `GET /myplugin/v1/author/(?P<id>\d+)`) {
		t.Errorf("entries %q", names)
	}
	names, _ = outsideEntries(t, map[string]string{"routes.php": "<?php\n$routes->add('blog_list', '/blog')->controller([B::class, 'list']);\nclass B { public function list($r) { exec('ls ' . $r->d); } }\n"})
	if slices.ContainsFunc(names, func(n string) bool { return strings.Contains(n, "blog_list") }) {
		t.Errorf("a route name is a prefix: %q", names)
	}
}

// Outside Symfony, an argument of a constructor that nothing gives has a neutral gap; in a
// Symfony project the gap keeps its Symfony kind.
func TestUnresolvedArgumentGapOutsideSymfony(t *testing.T) {
	for _, tc := range []struct {
		symfony bool
		want    string
	}{{false, "php_argument_unresolved"}, {true, "symfony_argument_unresolved"}} {
		inv, err := testInventory(phpFixture(t, map[string]string{"a.php": "<?php\nclass S { public function __construct(string $bin) {} }\n"}))
		if err != nil {
			t.Fatal(err)
		}
		s, err := openPHPSet(inv)
		if err != nil {
			t.Fatal(err)
		}
		m := s.modules["a.php"]
		f := &phpFlow{set: s, module: m}
		if tc.symfony {
			f.symfony = &symfonyProject{}
		}
		var param *sitter.Node
		phpWalk(m.tree.RootNode(), func(n *sitter.Node) {
			if param == nil && n.Kind() == "simple_parameter" {
				param = n
			}
		})
		v := f.symfonyParameter("", param, false)
		if len(v.gaps) != 1 || v.gaps[0].Kind != tc.want {
			t.Errorf("symfony %v: gaps %v, want %s", tc.symfony, v.gaps, tc.want)
		}
		s.close()
	}
}

// phpFunctionEntry reports an entry of a function that the project does not call.
func phpFunctionEntry(r *analysis.AnalysisReport, id string) bool {
	return slices.ContainsFunc(r.Entries, func(e analysis.EntryPoint) bool { return e.ID == id && e.Function != nil })
}

// phpUsesOfKindOutsideRoots returns the records of a kind that the entries of routes and
// pages have: a root has a record of its own at the same call.
func phpUsesOfKindOutsideRoots(r *analysis.AnalysisReport, kind string) []analysis.CandidateUse {
	return slices.DeleteFunc(phpUsesOfKind(r, kind), func(u analysis.CandidateUse) bool { return phpFunctionEntry(r, u.EntryID) })
}

// Each operation that an analyzer records outside Symfony is found in a function that the
// project does not call: functionRoots starts at the functions that hold one
// (phpDangerousNames). The operations of Symfony and of the named operations have their
// own tests where they are recorded.
func TestEachOperationOfAFunctionThatNobodyCalls(t *testing.T) {
	for _, op := range []string{
		`exec('ls ' . $x);`, `system('ls ' . $x);`, `passthru('ls ' . $x);`, `shell_exec('ls ' . $x);`,
		`popen('ls ' . $x, 'r');`, `proc_open('ls ' . $x, [], $p);`, "echo `ls $x`;",
		`echo file_get_contents($x);`, `$h = fopen($x, 'r');`, `readfile($x);`, `file_put_contents($x, 'a');`, `unlink($x);`,
		`include $x;`, `require $x . '.php';`,
		`echo $x;`, `header('Location: ' . $x);`,
		`unserialize($x);`,
		`mysqli_query($db, "SELECT * FROM t WHERE a = '" . $x . "'");`, `$pdo->query("SELECT * FROM t WHERE a = '" . $x . "'");`,
		`$pdo->exec("DELETE FROM t WHERE a = '" . $x . "'");`, `$wpdb->get_results("SELECT * FROM t WHERE a = " . $x);`,
		`eval($x);`,
		`\Symfony\Component\Yaml\Yaml::parse($x, \Symfony\Component\Yaml\Yaml::PARSE_OBJECT);`,
		// Calls known by their words (phpNamedWords): a redirect, a request, a file, HTML, a part
		// of SQL and a log.
		`return $this->response->withLocation($x);`, `return $response->withHeader('Location', $x);`, `$r = new Redirector(); return $r->to($x);`,
		`return Http::get($x);`, `return wp_remote_get($x);`,
		`return response()->download('/data/' . $x);`, `return File::get('/data/' . $x);`, `return new LazyOpenStream('/data/' . $x, 'r');`,
		`return new HtmlResponse('<b>' . $x . '</b>');`, `return response('<b>' . $x . '</b>');`,
		`return User::whereRaw('a = ' . $x)->get();`, `return DB::raw('count(' . $x . ') as n');`,
		`Log::info('pw ' . $x['password']);`,
		// The forms of review 3 of PR 285, each a class of its own.
		`class C1 extends Controller { function show(Request $request) { return redirect($request->input('next')); } }`,
		`class C3 { function show(Redirector $r, $u) { return $r->to($u); } }`,
		`class C4 extends Controller { function show($f) { return response()->download('/data/' . $f); } }`,
		`class C5 extends Controller { function show($u) { return Http::get($u); } }`,
		`class C6 extends Controller { function show($n) { return new HtmlResponse('<b>' . $n . '</b>'); } }`,
		`class C7 extends Controller { function show($f) { return File::get('/data/' . $f); } }`,
		`class C10 extends Controller { function show($x) { return User::whereRaw('a = ' . $x)->get(); } }`,
		`class C10b extends Controller { function show($x) { return User::orderByRaw($x . ' desc')->get(); } }`,
		`class C10c extends Controller { function show($x) { return User::select(DB::raw('count(' . $x . ') as n'))->get(); } }`,
		`class C12 extends Controller { function show($p) { Log::info('pw ' . $p['password']); } }`,
		`class J1 implements ShouldQueue { function __construct(private string $url) {} function handle(\GuzzleHttp\Client $c) { $c->post($this->url); } }`,
		`class C14 extends Controller { function show($u) { return $this->response->withLocation($u); } }`,
		`class C15 extends Controller { function show($u) { return $response->withHeader('Location', $u); } }`,
		`class C16 extends Controller { function show($n) { return response('<b>' . $n . '</b>'); } }`,
		`class C17 extends Controller { function show($u) { return wp_remote_get($u); } }`,
		`class C18 extends Controller { function show($f) { return new LazyOpenStream('/data/' . $f, 'r'); } }`,
		`class C19 extends Controller { function show($u) { return redirect()->away($u); } }`,
		`class C20 extends Controller { function show($u) { return redirect()->to($u); } }`,
	} {
		t.Run(op, func(t *testing.T) {
			source := "<?php\nclass A { public function a($x, $db, $pdo, $wpdb, $twig) { " + op + " } }\n"
			if strings.HasPrefix(op, "class ") {
				source = "<?php\n" + op + "\n"
			}
			report := phpAnalyze(t, phpFixture(t, map[string]string{"a.php": source}), "")
			roots := map[string]bool{}
			for _, e := range report.Entries {
				roots[e.ID] = e.Function != nil
			}
			if !slices.ContainsFunc(report.Uses, func(u analysis.CandidateUse) bool {
				return roots[u.EntryID] && u.Kind != "input_validation_candidate"
			}) {
				t.Errorf("no record under a function")
			}
		})
	}
}
