package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/report"
)

// Full multi-framework reports can exceed the former 64 MiB input ceiling.
const maxSavedReportBytes = 512 << 20

func runExportRunHTML(findingsPath, manifestPath string, stdout, stderr io.Writer) int {
	if err := report.HTMLRunPair(stdout, findingsPath, manifestPath); err != nil {
		fmt.Fprintf(stderr, "scan: %v\n", err)
		return exitError
	}
	return exitOK
}

func runExportSARIF(path string, stdout, stderr io.Writer) int {
	return runExport(path, false, stdout, stderr)
}

func runExport(path string, asHTML bool, stdout, stderr io.Writer) int {
	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintf(stderr, "scan: %v\n", err)
		return exitError
	}
	defer f.Close()
	if info, err := f.Stat(); err == nil && info.Mode().IsRegular() && info.Size() > maxSavedReportBytes {
		fmt.Fprintln(stderr, "scan: saved report read failed or exceeds 512 MiB")
		return exitError
	}
	data, err := io.ReadAll(io.LimitReader(f, maxSavedReportBytes+1))
	if err != nil || len(data) > maxSavedReportBytes {
		fmt.Fprintln(stderr, "scan: saved report read failed or exceeds 512 MiB")
		return exitError
	}
	saved, err := analysis.ReadSaved(data)
	if err != nil {
		fmt.Fprintf(stderr, "scan: %v\n", err)
		return exitError
	}
	if saved.SchemaVersion == analysis.ReportSchemaVersion && saved.PresentationVersion == 7 && saved.SourceSchemaVersion == 0 {
		if err := report.ValidateSavedGroups(saved); err != nil {
			fmt.Fprintf(stderr, "scan: %v\n", err)
			return exitError
		}
	}
	if asHTML {
		if err := report.HTMLStandaloneSaved(stdout, saved); err != nil {
			fmt.Fprintf(stderr, "scan: %v\n", err)
			return exitError
		}
		return exitOK
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(report.SARIF(saved)); err != nil {
		fmt.Fprintf(stderr, "scan: %v\n", err)
		return exitError
	}
	return exitOK
}
