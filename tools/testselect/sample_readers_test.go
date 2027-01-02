package main

import (
	"slices"
	"testing"
)

// A folder review lets the guard accept a dynamic sample path. It must
// never narrow the tests selected for the report or its optional manifest.
func TestSamplePlanReaders(t *testing.T) {
	const folder = "docs/samples"
	pkgs, err := scanDocLanePackages("../..")
	if err != nil {
		t.Fatal(err)
	}
	var readers []*pkg
	for _, p := range pkgs {
		if !slices.Contains(p.Reads, folder) {
			continue
		}
		if !slices.Contains(sampleFolderReaders[p.Dir], folder) {
			t.Errorf("%s needs a review for %s", p.Dir, folder)
		}
		readers = append(readers, p)
	}
	if len(readers) == 0 {
		t.Fatal("no tests read the published sample folder")
	}

	for _, file := range []string{"docs/samples/ThreatByte/findings.json", "docs/samples/ThreatByte/scan-run.json"} {
		if unreadData(file) {
			t.Errorf("%s must stay on the Go lane", file)
		}
		s := choose(&module{Pkgs: pkgs}, []string{file})
		selected := s.selected()
		for _, p := range readers {
			if !slices.Contains(selected, p) || !slices.Contains(s.reads[p.Path], folder) || len(s.narrow[p.Path]) != 0 {
				t.Errorf("%s must select all of %s through %s", file, p.Dir, folder)
			}
		}
	}
}
