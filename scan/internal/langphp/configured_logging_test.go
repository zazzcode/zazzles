package langphp

import (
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
