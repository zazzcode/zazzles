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
