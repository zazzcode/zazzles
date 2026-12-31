package projectsettings

import (
	"os"
	"strings"
	"testing"
)

// Each folder is a path, inside the project or outside of it. Everything else stops the tool.
func TestReportFolder(t *testing.T) {
	dir := t.TempDir()
	if s, err := Load(dir); err != nil || s.Reports.AuditFolder != "" || s.Reports.ScanFolder != "" {
		t.Fatalf("without a file: %+v, %v", s.Reports, err)
	}
	if err := os.Mkdir(dir+"/.zazzles", 0700); err != nil {
		t.Fatal(err)
	}
	for key, folder := range map[string]func(Settings) string{
		"audit_folder": func(s Settings) string { return s.Reports.AuditFolder },
		"scan_folder":  func(s Settings) string { return s.Reports.ScanFolder },
	} {
		for value, ok := range map[string]bool{
			".zazzles/runs": true, "build/audit reports": true, "../audits": true, "/srv/audits": true, "~/audits": true, `""`: true,
			`"~"`: false, "~/": false, "~somebody/audits": false, `" audits"`: false, `"a\nb"`: false, "12": false, "[audits]": false,
		} {
			if err := os.WriteFile(dir+"/.zazzles/settings.yaml", []byte("version: 1\nreports:\n  "+key+": "+value+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			s, err := Load(dir)
			if (err == nil) != ok || ok && folder(s) != strings.Trim(value, `"`) {
				t.Errorf("%s: %s gives %q, %v", key, value, folder(s), err)
			}
			if err != nil && !strings.Contains(err.Error(), "reports.audit_folder and reports.scan_folder must each be a folder such as .zazzles/runs, ~/audits or a full path") {
				t.Errorf("%s: %s: the message does not say what is allowed: %v", key, value, err)
			}
		}
	}
}
