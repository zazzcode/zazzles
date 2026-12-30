package projectsettings

import (
	"os"
	"strings"
	"testing"
)

// The folder is a path, inside the project or outside of it. Everything else stops the audit.
func TestAuditFolder(t *testing.T) {
	dir := t.TempDir()
	if s, err := Load(dir); err != nil || s.Reports.AuditFolder != "" {
		t.Fatalf("without a file: %q, %v", s.Reports.AuditFolder, err)
	}
	if err := os.Mkdir(dir+"/.zazzles", 0700); err != nil {
		t.Fatal(err)
	}
	for value, ok := range map[string]bool{
		".zazzles/runs": true, "build/audit reports": true, "../audits": true, "/srv/audits": true, "~/audits": true, `""`: true,
		`"~"`: false, "~/": false, "~somebody/audits": false, `" audits"`: false, `"a\nb"`: false, "12": false, "[audits]": false,
	} {
		if err := os.WriteFile(dir+"/.zazzles/settings.yaml", []byte("version: 1\nreports:\n  audit_folder: "+value+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		s, err := Load(dir)
		if (err == nil) != ok || ok && s.Reports.AuditFolder != strings.Trim(value, `"`) {
			t.Errorf("%s gives %q, %v", value, s.Reports.AuditFolder, err)
		}
		if err != nil && !strings.Contains(err.Error(), "reports.audit_folder must be a folder such as .zazzles/runs, ~/audits or a full path") {
			t.Errorf("%s: the message does not say what is allowed: %v", value, err)
		}
	}
}
