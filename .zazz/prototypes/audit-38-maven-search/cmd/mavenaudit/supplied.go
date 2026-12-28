package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"example.test/resolver/cyclonedx"
)

// runSupplied writes what run writes for a project, from the document that its build wrote. The
// output has the name of the file and not its directory.
func runSupplied(file, out string, stdout io.Writer) error {
	name := filepath.Base(file)
	data, err := readBounded(file)
	if err != nil {
		return err
	}
	i, report, err := cyclonedx.Read(data)
	summary := fmt.Sprintf("supplied inventory: %s\n  SHA-256: %s\n", name, report.SHA256)
	if err != nil {
		var refused *cyclonedx.Refused
		if !errors.As(err, &refused) {
			return err
		}
		return writeSummary(out, summary+"  outcome: failed, no libraries: "+refused.Error()+"\n", stdout)
	}
	if err := writeInventory(filepath.Join(out, "1"), i); err != nil {
		return err
	}
	direct := 0
	for _, p := range i.Modules[0].Packages {
		if p.Direct {
			direct++
		}
	}
	summary += fmt.Sprintf("  outcome: read, CycloneDX %s\n  project: %s %s\n  components: %d, %d merged into another one, %d left out\n  direct: %d\n  edges: %d, %d dropped with a component, %d to an unknown reference\n  packages without a path: %d\n",
		report.SpecVersion, i.Modules[0].Name, i.Modules[0].Version, report.Components, report.Merged, len(report.LeftOut),
		direct, len(i.Modules[0].Edges), report.Dropped, report.Unknown, report.NoPath)
	for _, l := range report.LeftOut {
		summary += fmt.Sprintf("    left out: %s: %s\n", l.Name, l.Reason)
	}
	return writeSummary(out, summary+contents(i), stdout)
}

// readBounded reads one byte more than the reader takes, which then refuses the document.
func readBounded(file string) ([]byte, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, cyclonedx.MaxSize+1))
}
