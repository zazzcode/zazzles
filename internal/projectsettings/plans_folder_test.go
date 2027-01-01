package projectsettings

import (
	"os"
	"strings"
	"testing"
)

// Each tool has a folder for its plan without a file, and a file changes only the one that it names.
func TestPlansFolders(t *testing.T) {
	dir := t.TempDir()
	if s, err := Load(dir); err != nil || s.Plans.AuditFolder != ".zazzles/plans/audit" || s.Plans.ScanFolder != ".zazzles/plans/scan" {
		t.Fatalf("without a file: %+v, %v", s.Plans, err)
	}
	if err := os.Mkdir(dir+"/.zazzles", 0700); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"audit_folder", "scan_folder"} {
		for value, ok := range map[string]bool{
			"docs/plans": true, "../plans": true, "/srv/plans": true, "~/plans": true,
			`""`: false, `"~"`: false, "~/": false, "~somebody/plans": false, `" plans"`: false, `"a\nb"`: false, "[plans]": false,
		} {
			if err := os.WriteFile(dir+"/.zazzles/settings.yaml", []byte("version: 1\nplans:\n  "+key+": "+value+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			s, err := Load(dir)
			if !ok {
				if err == nil || !strings.Contains(err.Error(), "plans.audit_folder and plans.scan_folder must each be a folder") {
					t.Errorf("%s: %s gives %+v, %v", key, value, s.Plans, err)
				}
				continue
			}
			named, other, standard := s.Plans.AuditFolder, s.Plans.ScanFolder, DefaultScanPlans
			if key == "scan_folder" {
				named, other, standard = s.Plans.ScanFolder, s.Plans.AuditFolder, DefaultAuditPlans
			}
			if err != nil || named != value || other != standard {
				t.Errorf("%s: %s gives %+v, %v", key, value, s.Plans, err)
			}
		}
	}
}
