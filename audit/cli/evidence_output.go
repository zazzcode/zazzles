package cli

import (
	"errors"
	"io"
	"path/filepath"

	"github.com/zazzcode/zazzles/audit/internal/evidence"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/report"
	"github.com/zazzcode/zazzles/internal/projectsettings"
)

// evidenceFitted is the evidence the writing commands publish: rebuilt from the bundle and cut
// to the file cap, with its encoding.
func (q *queryBundle) evidenceFitted(project string) (evidence.Evidence, []byte, error) {
	e, err := q.evidence(project)
	if err != nil {
		return evidence.Evidence{}, nil, err
	}
	return evidence.Fit(e)
}

// evidenceBytes is evidence.json as the writing commands publish it.
func (q *queryBundle) evidenceBytes(project string) ([]byte, error) {
	_, data, err := q.evidenceFitted(project)
	return data, err
}

// writeEvidence builds evidence.json from the bundle at source, exactly as audit query
// evidence rebuilds it, writes it into dir and returns the struct it encodes, which the
// reports render. A bundle the query reader refuses gets no evidence.json, which validation
// treats as absent, so no command's exit code depends on it; the evidence is then nil.
// Evidence over its file cap after every cut is not written either; the views then get a
// stand-in that names evidence_limit.
func writeEvidence(source, dir string) (*evidence.Evidence, error) {
	q, err := openQuery(source)
	if err != nil {
		return nil, nil
	}
	defer q.close()
	e, data, err := q.evidenceFitted("")
	if errors.Is(err, evidence.ErrLimit) {
		return &evidence.Evidence{Unwritten: evidence.ErrLimit.Error()}, nil
	} else if err != nil {
		return nil, nil
	}
	if err := writeArtifact(filepath.Join(dir, evidenceName), func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	}); err != nil {
		return nil, err
	}
	return &e, nil
}

// stageEvidence writes the staged bundle's run.json with the timings so far, then builds and
// writes evidence.json from the staged bundle. The caller renders the reports from the result
// and writes run.json again with the final timings, which the evidence does not read.
func stageEvidence(stage string, m *manifest, rc *runContext) (*evidence.Evidence, error) {
	m.Timings, m.Cache = rc.record()
	if err := writeRunManifest(stage, *m); err != nil {
		return nil, err
	}
	return writeEvidence(stage, stage)
}

// renderAt writes, when the folder has the record of a plan, its page, and then report.html and summary.md.
// saved is the folder whose plan files stay as they are, "" when the command writes them or takes them away.
// d holds the digest records and the copy states of the in-memory placement; nil when the bundle has
// no digest. e is the evidence written beside them, nil when none was built; both reports show its
// values and compute none. said gets the notice about a page that could not be drawn, and m the hash of a digest
// that names the page; m is nil when the command writes no manifest.
func renderAt(dir, saved string, f model.Findings, sourceURL string, d *report.Digest, e *evidence.Evidence, view projectsettings.View, said *digestSummary, m *manifest) error {
	notice, err := writePlanPage(dir)
	said.withoutPage(notice)
	if err != nil {
		return err
	}
	f.PlanPage = planPageBeside(f, dir, saved)
	if err := drawDigestBeside(f.PlanPage, dir, d, m); err != nil {
		return err
	}
	if err := writeArtifact(filepath.Join(dir, "report.html"), func(w io.Writer) error {
		return report.WriteHTMLEvidence(w, f, sourceURL, d, e, view)
	}); err != nil {
		return err
	}
	return writeArtifact(filepath.Join(dir, "summary.md"), func(w io.Writer) error { return report.WriteSummaryEvidence(w, f, d, e) })
}
