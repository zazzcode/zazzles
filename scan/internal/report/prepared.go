package report

import (
	"sync/atomic"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The ways a report is prepared for its outputs.
const (
	// PreparedFresh is a report of this run: Enrich ran once, in place.
	PreparedFresh = "fresh"
	// PreparedSaved is a native saved report, read as it was written; its
	// cards come from its saved index, or are computed for the view from a
	// report saved before the index.
	PreparedSaved = "saved"
	// PreparedRegenerated is an older or converted report, enriched on a
	// copy.
	PreparedRegenerated = "regenerated"
)

// Prepared is a report ready for every output: its records are final and
// its homes are built once. The page, the text, SARIF and the console line
// of one run read the same value.
type Prepared struct {
	Report *analysis.AnalysisReport
	// Homes is nil when the records cannot be joined; HomesErr says why.
	Homes    *analysis.Homes
	HomesErr error
	Mode     string
	// SourcePresentation is the presentation version the report was read
	// with, 0 for a report of this run.
	SourcePresentation int
}

// prepareCounts counts the work of preparing reports, for tests that prove
// that each output of a run reads one prepared value.
var prepareCounts struct{ enrich, fresh, saved atomic.Int64 }

// PrepareCounts returns how often Enrich ran, how often the homes of an
// enriched report were built, and how often those of a saved report were.
func PrepareCounts() (enrich, fresh, saved int64) {
	return prepareCounts.enrich.Load(), prepareCounts.fresh.Load(), prepareCounts.saved.Load()
}

// ResetPrepareCounts sets the counts of PrepareCounts to zero.
func ResetPrepareCounts() {
	prepareCounts.enrich.Store(0)
	prepareCounts.fresh.Store(0)
	prepareCounts.saved.Store(0)
}

// PrepareFresh enriches a report of this run in place, once, and builds its
// homes.
func PrepareFresh(r *analysis.AnalysisReport) *Prepared {
	Enrich(r)
	return newPrepared(r, PreparedFresh, r.PresentationVersion)
}

// PrepareSaved reads a native saved report without Enrich and builds its
// homes from its saved cards.
func PrepareSaved(r *analysis.AnalysisReport) (*Prepared, error) {
	p := newPrepared(r, PreparedSaved, r.PresentationVersion)
	return p, p.HomesErr
}

// PrepareRegenerated enriches a copy of an older or converted report and
// builds the copy's homes. The report itself is not changed.
func PrepareRegenerated(r *analysis.AnalysisReport) *Prepared {
	c := *r
	Enrich(&c)
	return newPrepared(&c, PreparedRegenerated, r.PresentationVersion)
}

func newPrepared(r *analysis.AnalysisReport, mode string, source int) *Prepared {
	if mode == PreparedSaved {
		prepareCounts.saved.Add(1)
	} else {
		prepareCounts.fresh.Add(1)
	}
	h, err := analysis.BuildHomes(r)
	return &Prepared{Report: r, Homes: h, HomesErr: err, Mode: mode, SourcePresentation: source}
}

// nativeSaved reports a saved report in this build's presentation: it is
// read as written.
func nativeSaved(r *analysis.AnalysisReport) bool {
	return r.SchemaVersion == analysis.ReportSchemaVersion && r.SourceSchemaVersion == 0 &&
		r.PresentationVersion == 7 && len(r.Uses) == len(r.Findings)
}

// prepareInPlace prepares a report for an output that, as before, enriches
// in place a report that is not native: a native saved report is read as
// written, a report of this schema without presentation is prepared fresh,
// and any other is regenerated in place.
func prepareInPlace(r *analysis.AnalysisReport) *Prepared {
	switch {
	case nativeSaved(r):
		p, _ := PrepareSaved(r)
		return p
	case r.SchemaVersion == analysis.ReportSchemaVersion && r.SourceSchemaVersion == 0 && r.PresentationVersion == 0:
		return PrepareFresh(r)
	}
	source := r.PresentationVersion
	Enrich(r)
	return newPrepared(r, PreparedRegenerated, source)
}
