package codescan

import (
	"os"
	"path/filepath"
	"testing"
)

// The settings file is shared: the settings of Audit do not stop the logging check, and a key that no
// tool knows does.
func TestLoggingCheckAcceptsTheSettingsOfAudit(t *testing.T) {
	for _, tc := range []struct {
		name, extra string
		ok          bool
	}{
		{"alone", "", true},
		{"with the settings of Audit", "reports: {default_view: split}\nruntime: {upgrade_months_before_eol: 3}\n", true},
		{"with an invalid setting of Audit", "runtime: {upgrade_months_before_eol: 0}\n", false},
		{"with an unknown key", "runtimes: {}\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for name, text := range map[string]string{
				".zazzles/settings.yaml": "version: 1\nlogging: {redaction_marker: \"[REDACTED]\"}\n" + tc.extra,
				"event.json":             `{"id":"logging-privacy:a","selector":{"kind":"http","method":"POST","path":"/a","registration_file":"app.js"},"fields":["password"],"template":"attempt value={{password}}"}`,
			} {
				name = filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := LoggingCheck(root, filepath.Join(root, "event.json")); (err == nil) != tc.ok {
				t.Errorf("got %v", err)
			}
		})
	}
}
