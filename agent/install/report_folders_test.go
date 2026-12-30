package main

import (
	"testing"

	"github.com/zazzcode/zazzles/internal/projectsettings"
)

// A new install names a folder for each tool, below the one that its Git rules leave out.
func TestDefaultReportFolders(t *testing.T) {
	source, target := fixtureSource(t), fixtureTarget(t)
	invoke(t, source, target, "install", "--detected")
	s, err := projectsettings.Load(target)
	if err != nil {
		t.Fatal(err)
	}
	if s.Reports.AuditFolder != runsDir+"/audit" || s.Reports.ScanFolder != runsDir+"/scan" {
		t.Errorf("%+v", s.Reports)
	}
}
