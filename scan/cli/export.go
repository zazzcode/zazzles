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
	// ReadSaved returns only a report of this build, so every report read
	// gets the group check too.
	if err := report.ValidateSavedGroups(saved); err != nil {
		fmt.Fprintf(stderr, "scan: %v\n", err)
		return exitError
	}
	if asHTML {
		if err := report.HTMLSaved(stdout, saved, nil); err != nil {
			fmt.Fprintf(stderr, "scan: %v\n", err)
			return exitError
		}
		return exitOK
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	// A saved report is read as written, without Enrich, as for the page.
	// A report without homes is not dropped: SARIFPrepared gives its reason
	// as the log's error notification, as SARIF did.
	prepared, _ := report.PrepareSaved(saved)
	if err := enc.Encode(report.SARIFPrepared(prepared)); err != nil {
		fmt.Fprintf(stderr, "scan: %v\n", err)
		return exitError
	}
	return exitOK
}
