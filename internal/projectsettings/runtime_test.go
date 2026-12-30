package projectsettings

import (
	"os"
	"strings"
	"testing"
)

// The setting is one whole number from 1 to 24. Everything else stops the audit, and the message names
// the key and the range and no value.
func TestUpgradeMonths(t *testing.T) {
	dir := t.TempDir()
	if s, err := Load(dir); err != nil || s.Runtime.UpgradeMonths != 6 {
		t.Fatalf("without a file: %d, %v", s.Runtime.UpgradeMonths, err)
	}
	if err := os.Mkdir(dir+"/.zazzles", 0700); err != nil {
		t.Fatal(err)
	}
	const key = "runtime:\n  upgrade_months_before_eol: "
	for _, tc := range []struct {
		yaml string
		want int
	}{
		{"", 6}, {"runtime: {}", 6}, {"reports: {default_view: cards}", 6}, {"logging: {redaction_marker: '***'}", 6},
		{key + "1", 1}, {key + "6", 6}, {key + "24", 24}, {key + "3 # soon", 3},
		{key + "0", 0}, {key + "25", 0}, {key + "-1", 0}, {key + "+3", 0}, {key + "'6'", 0}, {key + `"6"`, 0}, {key + "6.5", 0}, {key + "6.0", 0},
		{key + "0x6", 0}, {key + "06", 0}, {key + "1_2", 0}, {key + "six", 0}, {key + "true", 0}, {key + "null", 0}, {key, 0}, {key + "[6]", 0},
		{key + "99999999999999999999", 0}, {"runtime: 6", 0}, {"runtime: null", 0}, {"runtime: {months: 6}", 0},
		{"runtime: {upgrade_months_before_eol: 6, upgrade_months_before_eol: 7}", 0}, {"runtimes: {upgrade_months_before_eol: 6}", 0},
		// No other setting takes a number.
		{"logging: {redaction_marker: 12345}", 0}, {"reports: {default_view: 1}", 0},
	} {
		if err := os.WriteFile(dir+"/.zazzles/settings.yaml", []byte("version: 1\n"+tc.yaml+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		s, err := Load(dir)
		if s.Runtime.UpgradeMonths != tc.want || (err != nil) != (tc.want == 0) {
			t.Errorf("%q gives %d, %v", tc.yaml, s.Runtime.UpgradeMonths, err)
		}
		if err != nil && !strings.Contains(err.Error(), "runtime.upgrade_months_before_eol must be a whole number from 1 to 24") {
			t.Errorf("%q: the message does not say what is allowed: %v", tc.yaml, err)
		}
	}
}
