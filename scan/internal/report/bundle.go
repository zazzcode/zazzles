package report

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// WriteBundle creates a fresh private run folder under base, never replacing an earlier run.
// The directory name is operational metadata; artifact contents remain deterministic.
// It prepares the report as a report of this run, in place.
func WriteBundle(base string, r *analysis.AnalysisReport) (string, error) {
	return writeBundle(base, PrepareFresh(r), nil)
}

// WritePreparedBundle writes the bundle of a prepared report of this run.
func WritePreparedBundle(base string, p *Prepared) (string, error) {
	return writeBundle(base, p, nil)
}

func writeBundle(base string, p *Prepared, publication *runPublication) (string, error) {
	r := p.Report
	base, err := filepath.Abs(base)
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(base, 0700); err != nil {
		return "", err
	}
	name := strings.Map(func(ch rune) rune {
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) || ch == '-' || ch == '_' {
			return ch
		}
		return '-'
	}, filepath.Base(filepath.Clean(r.Root)))
	if strings.Trim(name, "-") == "" {
		name = "target"
	}
	repoDir := filepath.Join(base, name)
	if err := os.MkdirAll(repoDir, 0700); err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(repoDir, "run-")
	if err != nil {
		return "", err
	}
	// The validated HTML view of a published run uses the report decoded
	// after the encoded stream closes.
	var prepared preparedRun
	outputs := []struct {
		name  string
		write func(io.Writer) error
	}{
		{"findings.json", func(w io.Writer) error { return WriteIndentedJSON(w, r) }},
		{"findings.html", func(w io.Writer) error {
			if publication != nil {
				return HTMLSaved(w, prepared.pair.saved, &prepared.pair.manifest)
			}
			return HTMLPrepared(w, p, nil)
		}},
		{"findings.sarif", func(w io.Writer) error { return WriteIndentedJSON(w, SARIFPrepared(p)) }},
	}
	// Each output is written under a hidden partial name and renamed to its
	// own name only once it is complete and closed, so an output that fails
	// or is interrupted part way never appears under its name.
	for _, output := range outputs {
		path := filepath.Join(dir, output.name)
		partial := filepath.Join(dir, "."+output.name+".partial")
		f, err := os.OpenFile(partial, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return dir, err
		}
		// Renderers emit many small writes; buffer them so each is not a syscall.
		w := bufio.NewWriterSize(f, 1<<20)
		var writer io.Writer = w
		if publication != nil && output.name == analysis.RunFindingsName {
			writer = publication.findingsWriter(w)
		}
		err = writeBundleFile(output.name, output.write, writer, w, f, publication)
		if err == nil {
			err = os.Rename(partial, path)
		}
		if err != nil {
			os.Remove(partial)
			return dir, fmt.Errorf("write %s: %w", path, err)
		}
		if publication != nil && output.name == analysis.RunFindingsName {
			prepared, err = publication.prepare(dir)
			if err != nil {
				return dir, err
			}
			defer prepared.files.root.Close()
		}
		if output.name == "findings.html" {
			prepared.pair = validatedRun{}
		}
	}
	if publication != nil {
		return dir, publication.publishMarker(prepared.files, prepared.marker, prepared.findings)
	}
	return dir, nil
}

func writeBundleFile(name string, render func(io.Writer) error, writer io.Writer, buffer *bufio.Writer, file *os.File, publication *runPublication) error {
	err := publication.check("write", name)
	if err == nil {
		err = render(writer)
	}
	if err == nil {
		err = publication.check("flush", name)
	}
	if err == nil {
		err = buffer.Flush()
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return publication.check("close", name)
}
