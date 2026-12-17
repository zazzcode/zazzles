package langphp

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A function that the project does not call is an entry when a dangerous call in it, or
// below it, has no record yet.
func TestFunctionRoots(t *testing.T) {
	for _, tc := range []struct {
		name, code string
		want       []string
	}{
		{"closure in an array", `$q = new ObjectType(['resolve' => function ($root, $args) { exec('ls ' . $args['d']); }]);`, []string{"(no name)"}},
		{"method of a class with an interface", `class A implements FilesInterface { public function List($ctx, Req $in) { exec('ls ' . $in->getDir()); } }`, []string{"A::List"}},
		{"name in a text", `add_action('init', 'boot'); function boot($x) { exec($x); }`, []string{"boot"}},
		{"request without a parameter", `class A extends Controller { public function a() { exec($this->request->getGet('d')); } }`, []string{"A::a"}},
		{"request from a function", `class A { public function a() { exec(request('d')); } }`, []string{"A::a"}},
		{"superglobal", `class A { public function a() { exec($_POST['d']); } }`, []string{"A::a"}},
		{"below the nearest root", `class A { public function a($x) { $this->b($x); } private function b($y) { exec($y); } }`, []string{"A::a"}},
		{"a record for each of two callers", `class A { public function a($x) { run($x); } public function b($x) { run($x); } } function run($y) { exec($y); }`, []string{"A::a", "A::b"}},
		{"closure nearer than its method", `class A { public function a($x) { $x->each(function ($y) { exec($y); }); } }`, []string{"(no name)"}},
		{"field that the project sets", `class Job { public function __construct(private string $f) {} public function handle() { exec($this->f); } } queue(new Job($_POST['f']));`, []string{"Job::handle"}},
		{"message that holds an object", `class F { public string $path; } class Up { public function __construct(public F $file) {} } class L { public function handle(Up $e) { exec($e->file->path); } }`, []string{"L::handle"}},
		{"public field of a component", `class A extends Component { public string $d = ''; public function run() { exec($this->d); } }`, []string{"A::run"}},
		{"callback of the language over outside data", `class A { public function a($r) { array_map(function ($f) { exec($f); }, $r->files); } }`, []string{"A::a"}},
		{"private method that a text names", `class A { public function go($m) { $this->$m(1); } private function old($d) { exec($d); } } $x = ['old'];`, []string{"A::old"}},
		{"constructor takes the value", `class Job { private $d; public function __construct($d) { $this->d = $d; } public function handle() { exec($this->d); } }`, []string{"Job::handle"}},
		{"constructor with a promoted property", `class Job { public function __construct(public string $d) {} public function handle() { exec($this->d); } }`, []string{"Job::handle"}},
		{"constructor with a union and an object", `class Job { public function __construct(private LoggerInterface $l, private string|null $d = null) {} public function handle() { exec($this->d); } }`, []string{"Job::handle"}},
		{"constructor argument by name", `class Job { public function __construct(public int $n = 1, public string $d = '') {} public function handle() { exec($this->d); } } class A { public function a($x) { $x->later(new Job(d: $x->d)); } }`, []string{"Job::handle"}},
		{"object that the project makes and hands over", `class Job { public function __construct(public string $d) {} public function handle() { exec($this->d); } } class A { public function a($x) { dispatch(new Job($x->d)); } }`, []string{"Job::handle"}},
		{"object that the project makes and runs", `class Job { public function __construct(public string $d) {} public function handle() { exec($this->d); } } class A { public function a($x) { $j = new Job($x->d); $j->handle(); } }`, []string{"A::a"}},
		{"function that calls itself", `function walk($d) { exec($d); walk($d . '/a'); }`, []string{"walk"}},
		{"function that calls itself with a constant", `function walk($d) { exec($d); walk('/tmp'); }`, []string{"walk"}},
		{"closure that calls itself", `$x->each($run = function ($d) use (&$run) { exec($d); $run('/tmp'); });`, []string{"(no name)"}},
		{"two functions that only call each other", `function a($d) { exec($d); b('x'); } function b($e) { a('y'); }`, []string{"a"}},
		{"ring that does not start at the dangerous call", `function b($e) { a($e); } function a($d) { exec($d); b($d); }`, []string{"b"}},

		{"NO: object with a fixed value only", `class Job { public function __construct(public string $d) {} public function handle() { exec($this->d); } } dispatch(new Job('/tmp'));`, nil},
		{"NO: unused private method that calls itself", `class A { private function old($d) { exec($d); $this->old($d); } }`, nil},
		{"NO: ring of unused private methods", `class A { private function a($d) { exec($d); $this->b($d); } private function b($d) { $this->a($d); } }`, nil},
		{"NO: callback of the language over constants", `array_map(function ($x) { exec($x); }, ['a', 'b']);`, nil},
		{"NO: the project calls it with a constant", `run('/tmp'); function run($d) { exec($d); }`, nil},
		{"NO: closure that is only called", `$run = function ($d) { exec($d); }; $run('/tmp');`, nil},
		{"NO: unused private method", `class A { private function old($d) { exec($d); } }`, nil},
		{"NO: number", `class A { public function a(int $d) { return $d; } }`, nil},
		{"NO: value of a private service field", `class B {} class S { public function __construct(private B $b, private string $bin) {} public function run() { exec($this->bin); } } class A { public function a(S $s) { $s->run(); } }`, nil},
		{"NO: no outside data", `class A { public function a($x) { exec('ls'); } }`, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, records := outsideEntries(t, map[string]string{"a.php": "<?php\n" + tc.code})
			var got []string
			for _, r := range records {
				if name, ok := strings.CutPrefix(r, "function "); ok {
					got = append(got, strings.TrimSuffix(name, " (a.php:2)"))
				}
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("records under %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFunctionRootsLeaveTestsOut(t *testing.T) {
	names, _ := outsideEntries(t, map[string]string{"tests/ATest.php": `<?php class ATest { public function testA($d) { exec($d); } }`, "src/ATest.php": `<?php class BTest { public function testA($d) { exec($d); } }`})
	if len(names) > 0 {
		t.Errorf("entries in tests: %q", names)
	}
}

// The entry says what hands the function over, and each record has the limit.
func TestFunctionRootEntry(t *testing.T) {
	report := phpAnalyze(t, phpFixture(t, map[string]string{
		"a.php": "<?php\nuse Psr\\Bus\\{Bus, Other};\nuse Queue\\Mark as AsMessageHandler;\nuse Not\\Named;\n#[AsMessageHandler]\nclass H extends Base { public function run($m) { exec($m->d); } }\nfunction boot(Bus $bus) { $bus->on('x', [H::class, 'run']); }\n"}), "")
	i := slices.IndexFunc(report.Entries, func(e analysis.EntryPoint) bool { return e.Function != nil })
	if i < 0 {
		t.Fatal("no function entry")
	}
	e := report.Entries[i]
	var handed []string
	for _, h := range e.Function.HandedOver {
		handed = append(handed, h.Text)
	}
	if want := []string{"$bus->on('x', [H::class, 'run'])", "#[AsMessageHandler]", "extends Base", `use Psr\Bus\{Bus, Other};`, `use Queue\Mark as AsMessageHandler;`}; e.Kind != analysis.FunctionEntryKind || !slices.Equal(handed, want) {
		t.Errorf("kind %s, handed over %q, want %q", e.Kind, handed, want)
	}
	for _, u := range phpUsesOfKind(report, "command_execution_candidate") {
		if limits := analysis.UnreadAround(u); len(limits) != 1 || limits[0].Kind != analysis.FunctionOriginGap {
			t.Errorf("limits %v", limits)
		}
	}
}

// What a root stores does not change the records of the other entries.
func TestFunctionRootsKeepOtherRecords(t *testing.T) {
	page := map[string]string{"page.php": "<?php\necho $_SESSION['n'];\n"}
	before := phpUsesOfKind(phpAnalyze(t, phpFixture(t, page), ""), "xss_candidate")
	page["b.php"] = "<?php\nclass B { public function set($v) { $_SESSION['n'] = $v; exec($v); } }\n"
	after := phpUsesOfKind(phpAnalyze(t, phpFixture(t, page), ""), "xss_candidate")
	if len(before) != 1 || len(after) != 1 || len(before[0].Dependencies) != len(after[0].Dependencies) {
		t.Errorf("records before %v, after %v", before, after)
	}
}

// A scan of one file does not read the action of a Symfony route a second time.
func TestFunctionRootsWithAnEntryFilter(t *testing.T) {
	dir := phpFixture(t, map[string]string{
		"composer.json":        `{"require":{"symfony/framework-bundle":"7.0"},"autoload":{"psr-4":{"App\\":"src/"}}}`,
		"config/routes.yaml":   "controllers:\n  resource: ../src/Controller/\n  type: attribute\n",
		"src/Controller/A.php": "<?php\nnamespace App\\Controller;\nuse Symfony\\Component\\Routing\\Attribute\\Route;\nclass A { #[Route('/a/{d}')] public function a(string $d) { exec($d); } }\n",
	})
	for _, filter := range []string{"", "src/Controller/A.php"} {
		for _, e := range phpAnalyze(t, dir, filter).Entries {
			if e.Function != nil {
				t.Errorf("filter %q: entry %q", filter, e.Name)
			}
		}
	}
}
