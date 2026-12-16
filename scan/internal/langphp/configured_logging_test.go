package langphp

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestConfiguredSecretLogging(t *testing.T) {
	for _, tc := range []struct{ name, body, slot, role string }{
		{"destination before logger", `$x = getenv('INTEGRATION'); $h = curl_init($x); error_log("Dispatch to $x");`, analysis.ConfiguredContent, analysis.ConfiguredDestination},
		{"hostname only", `$x = $_ENV['INTEGRATION']; error_log(parse_url($x, PHP_URL_HOST)); $h = curl_init($x);`, analysis.ConfiguredURLMetadata, analysis.ConfiguredDestination},
		{"signing key", `$x = getenv('MATERIAL'); hash_hmac('sha256', 'body', $x); error_log($x);`, analysis.ConfiguredContent, analysis.ConfiguredSigningKey},
		{"driver password", `$x = getenv('MATERIAL'); mysqli_connect('localhost', 'robot', $x); error_log($x);`, analysis.ConfiguredContent, analysis.ConfiguredDriverPassword},
		{"unknown transform", `$x = getenv('INTEGRATION'); curl_init($x); error_log(unknown_mask($x));`, analysis.ConfiguredUnknownContent, analysis.ConfiguredDestination},
		{"unrelated config", `$x = getenv('PORT'); curl_init('https://api.example'); error_log($x);`, "", ""},
		{"stream with unproved scheme", `$x = getenv('REPORT_FILE'); file_get_contents($x); error_log($x);`, "", ""},
		{"opposing branches", `$x = getenv('INTEGRATION'); if ($_GET['flag']) { curl_init($x); } else { error_log($x); }`, "", ""},
		{"shadowed logger", `namespace Local; function error_log($v) {} $x = \getenv('INTEGRATION'); \curl_init($x); error_log($x);`, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := phpFixture(t, map[string]string{"index.php": "<?php\n" + tc.body})
			report, err := Analyze(root, "")
			if err != nil {
				t.Fatal(err)
			}
			slots := map[string]bool{}
			for _, u := range report.Uses {
				if analysis.ConfiguredLog(u) {
					for _, d := range u.Dependencies {
						slots[d.SinkSlot] = true
					}
				}
			}
			if tc.slot == "" && len(slots) != 0 || tc.slot != "" && (!slots[tc.slot] || !slots[tc.role]) {
				t.Fatalf("slots=%v, expected %q and %q", slots, tc.slot, tc.role)
			}
		})
	}
}

// A log call that also writes a configured value whose use is not known is never
// recorded as a log of derived facts only.
func TestLogOfAConfiguredValueWithoutAKnownUse(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		onlyFact   bool
	}{
		{"method", `$client->send($url); error_log($url . strlen($key));`, false},
		{"unknown client", `some_client_post($url); error_log("$url " . strlen($key));`, false},
		{"unknown call before the log", `some_client_post($url); error_log(json_encode($url) . strlen($key));`, false},
		{"length alone", `some_client_post($url); error_log(strlen($key));`, true},
		{"two lengths", `some_client_post($url); error_log(strlen($url) . strlen($key));`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := phpFixture(t, map[string]string{"index.php": `<?php
class Client { function send($u) { curl_init($u); } }
$client = load('client');
$url = getenv('HOOK_URL');
$key = getenv('API_KEY');
hash_hmac('sha256', 'body', $key);
` + tc.body})
			report, err := Analyze(root, "")
			if err != nil {
				t.Fatal(err)
			}
			found, fact := 0, true
			for _, u := range report.Uses {
				if !analysis.ConfiguredLog(u) {
					continue
				}
				found++
				for _, d := range u.Dependencies {
					fact = fact && d.SinkSlot != analysis.ConfiguredContent && d.SinkSlot != analysis.ConfiguredUnknownContent
				}
			}
			if found != 1 {
				t.Fatalf("expected one log record, got %d", found)
			}
			if fact != tc.onlyFact {
				t.Errorf("only a derived fact = %v, want %v", fact, tc.onlyFact)
			}
		})
	}
}

// A log call of a derived fact that also writes a value that is not known is never
// recorded as a log of derived facts only, and the record says why.
func TestLogOfAnUnknownValueBesideAFact(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		onlyFact   bool
	}{
		{"variable without a value", `error_log($made . strlen($key));`, false},
		{"constant of another file", `error_log(OTHER . strlen($key));`, false},
		{"table entry", `error_log($made['a'] . strlen($key));`, false},
		{"property", `error_log(S::$url . $made->url . strlen($key));`, false},
		{"exception", `try { load(); } catch (Exception $e) { error_log($e->getMessage() . strlen($key)); }`, false},
		{"exception with a name that had a value", `$e = 1; try { load(); } catch (Exception $e) { error_log($e . strlen($key)); }`, false},
		{"result of an unknown function", `error_log(load('x') . strlen($key));`, false},
		{"result of an unknown method", `error_log($made->get('x') . strlen($key));`, false},
		{"result of a project function", `error_log(stored() . strlen($key));`, false},
		{"content of a file", `error_log(file_get_contents('/x') . strlen($key));`, false},
		{"local variable", `$x = $made; error_log($x . strlen($key));`, false},
		{"loop variable with a name that had a value", `$x = 1; foreach ($made as $x) { error_log($x . strlen($key)); }`, false},
		{"list with a name that had a value", `$x = 1; [$x, $y] = $made; error_log($x . strlen($key));`, false},
		{"array that gets the value", `$x = []; array_push($x, $made); error_log(implode(',', $x) . strlen($key));`, false},
		{"array that gets the value in one branch", `$x = []; if ($_GET['q']) { array_push($x, $made); } error_log(implode(',', $x) . strlen($key));`, false},
		{"array key", `error_log(json_encode([$made => 1]) . strlen($key));`, false},
		{"text with a variable", `$n = strlen($key); error_log("$made $n");`, false},
		{"text with a variable that one branch sets", `$x = 'a'; if ($_GET['q']) { $x = $made; } error_log("$x " . strlen($key));`, false},
		{"result of an unknown class method", `error_log(Other::get('x') . strlen($key));`, false},
		{"format", `error_log(sprintf('%s %d', $made, strlen($key)));`, false},
		{"two runs of one log line", `note(strlen($key)); note($made);`, false},
		{"configured value stored deep in an array", `$x = ['http' => []]; $x['http']['header'] = getenv('HOOK'); error_log(json_encode($x) . strlen($key));`, false},
		{"configured value added to a list in an array", `$x = ['h' => []]; $x['h'][] = getenv('HOOK'); error_log(json_encode($x) . strlen($key));`, false},
		{"property of an object", `$x = (object) ['a' => 1]; $x->hook = getenv('HOOK'); error_log(json_encode($x) . strlen($key));`, false},
		{"list in foreach", `$x = 'a'; foreach (load() as [$k, $x]) { error_log($x . strlen($key)); }`, false},
		{"list with a key in foreach", `$x = 'a'; foreach (load() as $k => ['t' => $x]) { error_log($x . strlen($key)); }`, false},
		{"entry as the target of foreach", `$x = ['h' => null]; foreach (load() as $x['h']) { } error_log(json_encode($x) . strlen($key));`, false},
		{"second name", `$x = 'a'; $y = &$x; $y = load(); error_log($x . strlen($key));`, false},
		{"argument by reference", `$x = 'a'; fill($x); error_log($x . strlen($key));`, false},
		{"closure that gets the name by reference", `$x = 'a'; $f = function () use (&$x) { $x = load(); }; $f(); error_log($x . strlen($key));`, false},
		{"later round of a loop", `$x = 'a'; while (load()) { error_log($x . strlen($key)); $x = $made; }`, false},
		{"GLOBALS", `$x = 'a'; $GLOBALS['x'] = load(); error_log($x . strlen($key));`, false},
		{"function that sets a variable of the script", `$x = 'a'; change(); error_log($x . strlen($key));`, false},
		{"method that sets a variable of the script", `$z = 'a'; (new S)->change(); error_log($z . strlen($key));`, false},
		{"variable that a try sets before it fails", `$x = 'a'; try { $x = load(); load(); } catch (Exception $e) { error_log($x . strlen($key)); }`, false},
		{"extract", `$x = 'a'; extract(load()); error_log($x . strlen($key));`, false},
		{"name in a variable", `$x = 'a'; $n = 'x'; $$n = load(); error_log($x . strlen($key));`, false},
		{"constant with two values", `error_log(HOOK . strlen($key));`, false},
		{"request field without a record", `error_log($_GET['id'] . strlen($key));`, false},
		{"address of the request", `error_log($_SERVER['REQUEST_URI'] . strlen($key));`, false},

		{"length alone", `error_log(strlen($key));`, true},
		{"length of an unknown value", `error_log(strlen($made) . count($made) . strlen($key));`, true},
		{"boolean of an unknown value", `error_log(isset($made) . ($made === 'a') . (!$made) . ((bool) $made) . strlen($key));`, true},
		{"choice by an unknown value", `error_log(($made ? 'a' : 'b') . strlen($key));`, true},
		{"options of the call", `error_log('a' . strlen($key), 3, $made);`, true},
		{"constants of PHP", `error_log('a' . strlen($key) . PHP_EOL . PHP_VERSION . __LINE__);`, true},

		{"foreach by reference with a key", `$x = [['a' => 1]]; foreach ($x as $k => &$r) { $r['token'] = $key; } error_log(json_encode($x) . strlen($key));`, false},
		{"name that finally sets", `$x = 'a'; try { load(); } finally { $x = load(); } error_log($x . strlen($key));`, false},
		{"own function with the name of a builtin", `error_log(\App\strlen($made) . strlen($key));`, false},

		{"host of an address", `error_log(parse_url(getenv('HOOK'), PHP_URL_HOST) . strlen($key));`, true},
		{"format of known parts", `error_log(sprintf('%d of %s', strlen($key), 'a'));`, true},
		{"hash of the key", `error_log('a' . hash('sha256', $key));`, true},

		// Harmless, but the line does not show it. These lines stay in Review.
		{"literal and constant", `error_log('a' . VERSION . 5 . strlen($key));`, false},
		{"text with known parts", `$n = strlen($key); $v = 'b'; error_log("a $v $n");`, false},
		{"project function with a constant result", `error_log(fixed() . strlen($key));`, false},
		{"array and json", `error_log(json_encode(['n' => strlen($key), 'v' => VERSION]));`, false},
		{"counter of a loop", `for ($i = 0; $i < 3; $i++) { error_log($i . strlen($key)); }`, false},
		{"key of a known list", `foreach (['a', 'b'] as $i => $v) { error_log($i . $v . strlen($key)); }`, false},
		{"repeated text", `error_log(str_repeat('*', strlen($key)));`, false},
		{"date", `error_log(date('c') . strlen($key));`, false},
		{"array that gets known values", `$x = ['a' => []]; $x['a']['n'] = strlen($key); error_log(json_encode($x) . strlen($key));`, false},
		{"array that changes after the line", `$x = ['a' => []]; error_log(json_encode($x) . strlen($key)); $x['a']['n'] = load();`, false},
		{"text that a function gets", `$x = 'a'; note2($x); error_log($x . strlen($key));`, false},
		{"request field", `error_log($_POST['email'] . $_SERVER['REQUEST_METHOD'] . strlen($key));`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := phpFixture(t, map[string]string{"index.php": `<?php
define('VERSION', '1.2');
class S { public static $url; function change() { global $z; $z = load(); } }
function stored() { return load(); }
function fixed() { return 'x'; }
function note($v) { error_log($v); }
function note2($v) { return strlen($v); }
function fill(&$v) { $v = load(); }
function change() { global $x; $x = load(); }
if (load()) { define('HOOK', 'a'); } else { define('HOOK', getenv('HOOK')); }
$key = getenv('API_KEY');
hash_hmac('sha256', 'body', $key);
` + tc.body})
			report, err := Analyze(root, "")
			if err != nil {
				t.Fatal(err)
			}
			found := 0
			for _, u := range report.Uses {
				if !analysis.ConfiguredLog(u) {
					continue
				}
				found++
				fact, noted := true, false
				for _, d := range u.Dependencies {
					fact = fact && d.SinkSlot != analysis.ConfiguredContent && d.SinkSlot != analysis.ConfiguredUnknownContent
				}
				for _, g := range u.Gaps {
					noted = noted || strings.Contains(g.Detail, "a value that is not known")
				}
				if fact != tc.onlyFact || noted == tc.onlyFact {
					t.Errorf("only a derived fact = %v, gap of the value that is not known = %v, want %v and %v", fact, noted, tc.onlyFact, !tc.onlyFact)
				}
			}
			if found != 1 {
				t.Errorf("%d log records of the key, want 1", found)
			}
		})
	}
}

func TestOwnFunctionWithTheNameOfABuiltinIsNoFact(t *testing.T) {
	root := phpFixture(t, map[string]string{"index.php": `<?php
namespace App;
function strlen($x) { return $x; }
$key = getenv('API_KEY');
hash_hmac('sha256', 'body', $key);
error_log(strlen($key));`})
	report, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, u := range report.Uses {
		if !analysis.ConfiguredLog(u) {
			continue
		}
		found++
		unknown := false
		for _, d := range u.Dependencies {
			unknown = unknown || d.SinkSlot == analysis.ConfiguredUnknownContent || d.SinkSlot == analysis.ConfiguredContent
		}
		if !unknown {
			t.Error("the result of an own strlen counts as a fact")
		}
	}
	if found != 1 {
		t.Errorf("%d log records of the key, want 1", found)
	}
}

// How a logger object was made is not read, so a line of one is not known to be harmless.
func TestLineOfALoggerObjectIsNotKnown(t *testing.T) {
	for _, call := range []string{
		`$this->logger->info("n " . strlen($key));`,
		`$l = new Logger(getenv("HOOK")); $l->info("n " . strlen($key));`,
	} {
		report, err := Analyze(phpFixture(t, map[string]string{
			"composer.json": `{"require":{"symfony/framework-bundle":"7","monolog/monolog":"3","psr/log":"3"}}`,
			"src/Controller/A.php": `<?php
namespace App\Controller;
use Psr\Log\LoggerInterface; use Monolog\Logger; use Symfony\Component\Routing\Attribute\Route; use Symfony\Component\HttpFoundation\Response;
class A {
  public function __construct(private LoggerInterface $logger) {}
  #[Route('/a', methods: ['POST'])]
  public function a(): Response {
    $key = getenv('API_KEY'); hash_hmac('sha256', 'b', $key);
    ` + call + `
    return new Response('ok');
  }
}
`}), "")
		if err != nil {
			t.Fatal(err)
		}
		found, noted := 0, 0
		for _, u := range report.Uses {
			if !analysis.ConfiguredLog(u) {
				continue
			}
			found++
			if slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return strings.Contains(g.Detail, "a value that is not known") }) {
				noted++
			}
		}
		if found != 1 || noted != 1 {
			t.Errorf("%s: %d records, %d with a gap, want 1 and 1", call, found, noted)
		}
	}
}
