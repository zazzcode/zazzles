package projectsettings

import (
	"os"
	"strings"
	"testing"
)

func TestPlansScanFolder(t *testing.T) {
	dir := t.TempDir()
	if s, err := Load(dir); err != nil || s.Plans.ScanFolder != "" {
		t.Fatalf("without a file: %+v, %v", s.Plans, err)
	}
	if err := os.Mkdir(dir+"/.zazzles", 0700); err != nil {
		t.Fatal(err)
	}
	for value, ok := range map[string]bool{
		".zazzles/plans/scan": true,
		"plans/scan work":     true,
		"../plans":            true,
		"/srv/plans":          true,
		"~/plans":             true,
		`""`:                  true,
		`"~"`:                 false,
		"~/":                  false,
		"~somebody/plans":     false,
		`" plans"`:            false,
		`"a\nb"`:              false,
		"12":                  false,
		"[plans]":             false,
	} {
		if err := os.WriteFile(dir+"/.zazzles/settings.yaml", []byte("version: 1\nplans:\n  scan_folder: "+value+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		s, err := Load(dir)
		if (err == nil) != ok || ok && s.Plans.ScanFolder != strings.Trim(value, `"`) {
			t.Errorf("scan_folder %s gives %q, %v", value, s.Plans.ScanFolder, err)
		}
		if err != nil && !strings.Contains(err.Error(), "plans.scan_folder must be a folder such as .zazzles/plans/scan, ~/plans or a full path") {
			t.Errorf("scan_folder %s: unexpected error message: %v", value, err)
		}
	}
}
