package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/report"
)

// Full multi-framework reports can exceed the former 64 MiB input ceiling.
const maxSavedReportBytes = 512 << 20

// exportBuffer is the size of the buffer around an export's stdout. The
// page template writes many small parts; unbuffered, each part is a write
// call.
const exportBuffer = 1 << 20

// buffered runs export with stdout behind a buffer and flushes it on every
// return, an error included, so what export wrote reaches stdout as it did
// unbuffered. A failed flush is an error.
func buffered(stdout, stderr io.Writer, export func(io.Writer) int) int {
	w := bufio.NewWriterSize(stdout, exportBuffer)
	code := export(w)
	if err := w.Flush(); err != nil {
		fmt.Fprintf(stderr, "scan: %v\n", err)
		return exitError
	}
	return code
}

func runExportRunHTML(findingsPath, manifestPath string, stdout, stderr io.Writer) int {
	return buffered(stdout, stderr, func(out io.Writer) int {
		if err := report.HTMLRunPair(out, findingsPath, manifestPath); err != nil {
			fmt.Fprintf(stderr, "scan: %v\n", err)
			return exitError
		}
		return exitOK
	})
}

func runExportSARIF(path string, stdout, stderr io.Writer) int {
	return runExport(path, false, stdout, stderr)
}

func runExport(path string, asHTML bool, stdout, stderr io.Writer) int {
	return buffered(stdout, stderr, func(out io.Writer) int { return exportSaved(path, asHTML, out, stderr) })
}

func exportSaved(path string, asHTML bool, stdout, stderr io.Writer) int {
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
		// A report of another shared code rule is not shown: one message
		// names the rule and asks for a rescan.
		if err := analysis.CheckSharedCodeRule(saved); err != nil {
			fmt.Fprintf(stderr, "scan: %v\n", err)
			return exitError
		}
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
	// A native report is read as written; an older or converted one is
	// regenerated on a copy.
	if err := enc.Encode(report.SARIF(saved)); err != nil {
		fmt.Fprintf(stderr, "scan: %v\n", err)
		return exitError
	}
	return exitOK
}
