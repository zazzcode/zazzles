package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/cli"
)

func TestLoggingCheck(t *testing.T) {
	const policy = "version: 1\ncredentials: [password, loginProof]\nidentifiers: [username]\ntax_ids: [ssn, tax_id]\n"
	const settings = "version: 1\nlogging:\n  redaction_marker: \"[REDACTED]\"\n"
	const req = `{"id":"logging-privacy:login","selector":{"kind":"http","method":"POST","path":"/login","registration_file":"app.js"},"fields":["username","password"],"template":"attempt user={{username}} proof={{password}}"}`
	const event = "attempt user=[REDACTED] proof=[REDACTED]"
	for _, tc := range []struct{ name, config, keys, request, want string }{
		{"fixed", settings, policy, req, event},
		{"preferred", settings, policy, strings.ReplaceAll(req, "password", "loginProof"), event},
		{"invalid preferred", settings, "version: 1\nunknown: [hidden]\n", req, ""},
		{"omitted", settings, policy, strings.Replace(req, " user={{username}} proof={{password}}", "", 1), "attempt"},
		{"opaque", settings, policy, strings.ReplaceAll(req, "password", "loginProof"), event},
		{"tax", settings, policy, strings.NewReplacer("password", "tax_id", "username", "ssn").Replace(req), event},
		{"custom", strings.ReplaceAll(settings, "[REDACTED]", "VALUE REDACTED ****"), policy, req, strings.ReplaceAll(event, "[REDACTED]", "VALUE REDACTED ****")},
		{"unreviewed", settings, policy, strings.ReplaceAll(req, "password", "other"), ""},
		{"undeclared", settings, policy, strings.Replace(req, "{{username}}", "{{ssn}}", 1), ""},
		{"bad syntax", settings, policy, strings.Replace(req, "{{username}}", "{username}", 1), ""},
		{"duplicate", settings, policy, strings.Replace(req, "username", "password", 1), ""},
		{"ambiguous", settings, strings.Replace(policy, "ssn", "username", 1), req, ""},
		{"alias", settings, strings.Replace(policy, "[username]", "&keys [username]", 1), req, ""},
		{"merge", settings + "<<: {other: hidden}\n", policy, req, ""},
		{"version", strings.Replace(settings, "1", "2", 1), policy, req, ""},
		{"multi", settings + "---\n" + settings, policy, req, ""},
		{"duplicate key", settings + "version: 1\n", policy, req, ""},
		{"missing settings", "", policy, req, ""},
		{"foundation list", settings, "", req, event},
		{"star", settings, strings.Replace(policy, "password", "'*word'", 1), req, event},
		{"star without quotes", settings, strings.Replace(policy, "password", "*word", 1), req, ""},
		{"other case", settings, strings.Replace(policy, "password", "PassWord", 1), req, event},
		{"unreviewed name of the foundation list", settings, "version: 1\ncredentials: [password]\n", req, ""},
		{"typo", settings + "typo: hidden\n", policy, req, ""},
		{"unsafe", strings.Replace(settings, "[REDACTED]", "{{hidden}}", 1), policy, req, ""},
		{"unknown member", settings, policy, strings.Replace(req, "{", `{"hidden":"hidden",`, 1), ""},
		{"bad route", settings, policy, strings.Replace(req, "app.js", "../app.js", 1), ""},
		{"symlink", settings, policy, req, ""},
		{"request symlink", settings, policy, req, ""},
		{"alias key", settings, policy, strings.Replace(req, "template", "Template", 1), ""},
		{"oversized request", settings, policy, req + strings.Repeat(" ", 65536), ""},
		{"escaped size", settings, policy, strings.Replace(req, "app.js", strings.Repeat("&", 11000)+".js", 1), ""},
		{"stale marker", strings.ReplaceAll(settings, "[REDACTED]", "VALUE REDACTED ****"), policy, strings.Replace(req, "{{username}}", "[REDACTED]", 1), ""},
		{"literal suffix", settings, policy, strings.Replace(req, "{{username}}", "{{username}}hidden", 1), ""},
		{"custom omitted", strings.ReplaceAll(settings, "[REDACTED]", "VALUE REDACTED ****"), policy, strings.Replace(req, " user={{username}} proof={{password}}", "", 1), "attempt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			file := func(name, text string) string {
				p := filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
					t.Fatal(err)
				}
				if text != "" {
					if err := os.WriteFile(p, []byte(text), 0600); err != nil {
						t.Fatal(err)
					}
				}
				return p
			}
			const config = ".zazzles/settings.yaml"
			if tc.name == "symlink" {
				file("settings", tc.config)
				if err := os.Symlink("../settings", file(config, "")); err != nil {
					t.Fatal(err)
				}
			} else {
				file(config, tc.config)
			}
			if tc.name == "preferred" || tc.name == "invalid preferred" {
				file(".zazzles/policies/pii-redacted-fields.yaml", strings.Replace(policy, ", loginProof", "", 1))
				file(".zazzles/policies/sensitive-data-fields.yaml", tc.keys)
			} else {
				file(".zazzles/policies/pii-redacted-fields.yaml", tc.keys)
			}
			request := file("request.json", tc.request)
			if tc.name == "request symlink" {
				link := filepath.Join(root, "link.json")
				if err := os.Symlink(request, link); err != nil {
					t.Fatal(err)
				}
				request = link
			}
			var previous string
			for n := range 2 {
				var out, diag bytes.Buffer
				code := cli.Run([]string{"logging-check", root, request}, strings.NewReader(""), &out, &diag)
				if tc.want == "" {
					if code != 1 || out.Len() != 0 || diag.Len() == 0 || strings.Contains(diag.String(), "hidden") {
						t.Fatal("invalid policy or request did not fail privately")
					}
					return
				}
				if code != 0 || diag.Len() != 0 {
					t.Fatalf("expected approved check, exit %d: %.80s", code, diag.String())
				}
				var checks []struct {
					Kind, ID string
					Fields   []string
					Policy   struct {
						Event string `json:"approved_event"`
					} `json:"logging_privacy"`
				}
				if err := json.Unmarshal(out.Bytes(), &checks); err != nil || len(checks) != 1 || checks[0].ID != "logging-privacy:login" || checks[0].Kind != "logging_privacy" || len(checks[0].Fields) != 2 || checks[0].Policy.Event != tc.want {
					t.Fatal("wrong declaration")
				}
				if n > 0 && out.String() != previous {
					t.Fatal("unstable encoding")
				}
				previous = out.String()
			}
		})
	}
}
