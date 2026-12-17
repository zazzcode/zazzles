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
	} {
		t.Run(op, func(t *testing.T) {
			report := phpAnalyze(t, phpFixture(t, map[string]string{"a.php": "<?php\nclass A { public function a($x, $db, $pdo, $wpdb, $twig) { " + op + " } }\n"}), "")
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
