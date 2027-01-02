package projectsettings

import (
	"os"
	"strings"
	"testing"
)

// The folder for Audit's plan has the rules of the one for Code Scan, and a file changes only the one that it names.
func TestPlansAuditFolder(t *testing.T) {
	dir := t.TempDir()
	if s, err := Load(dir); err != nil || s.Plans.AuditFolder != "" {
		t.Fatalf("without a file: %+v, %v", s.Plans, err)
	}
	if err := os.Mkdir(dir+"/.zazzles", 0700); err != nil {
		t.Fatal(err)
	}
	for value, ok := range map[string]bool{
		"docs/plans": true, "../plans": true, "/srv/plans": true, "~/plans": true, `""`: true,
		`"~"`: false, "~/": false, "~somebody/plans": false, `" plans"`: false, `"a\nb"`: false, "[plans]": false,
	} {
		if err := os.WriteFile(dir+"/.zazzles/settings.yaml", []byte("version: 1\nplans:\n  audit_folder: "+value+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		s, err := Load(dir)
		if (err == nil) != ok || ok && (s.Plans.AuditFolder != strings.Trim(value, `"`) || s.Plans.ScanFolder != "") {
			t.Errorf("audit_folder %s gives %+v, %v", value, s.Plans, err)
		}
		if err != nil && !strings.Contains(err.Error(), "plans.audit_folder must be a folder such as .zazzles/plans/audit, ~/plans or a full path") {
			t.Errorf("audit_folder %s: %v", value, err)
		}
	}
}
