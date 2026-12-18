package report

import (
	"sync/atomic"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The ways a report is prepared for its outputs.
const (
	// PreparedFresh is a report of this run: Enrich ran once, in place.
	PreparedFresh = "fresh"
	// PreparedSaved is a saved report of this build, read as it was written;
	// its cards come from its saved index, or from its records when it
	// records no shared code.
	PreparedSaved = "saved"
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
	return newPrepared(r, PreparedFresh)
}

// PrepareSaved reads a saved report of this build without Enrich and builds
// its homes from its saved cards.
func PrepareSaved(r *analysis.AnalysisReport) (*Prepared, error) {
	p := newPrepared(r, PreparedSaved)
	return p, p.HomesErr
}

func newPrepared(r *analysis.AnalysisReport, mode string) *Prepared {
	if mode == PreparedSaved {
		prepareCounts.saved.Add(1)
	} else {
		prepareCounts.fresh.Add(1)
	}
	h, err := analysis.BuildHomes(r)
	return &Prepared{Report: r, Homes: h, HomesErr: err, Mode: mode}
}

// prepareInPlace prepares a report by its presentation: a report without
// one is a report of this run and is prepared fresh, in place; any other is
// read as saved. The schema version decides nothing here: a saved report of
// another version never reaches a view (analysis.ReadSaved).
func prepareInPlace(r *analysis.AnalysisReport) *Prepared {
	if r.PresentationVersion == 0 {
		return PrepareFresh(r)
	}
	p, _ := PrepareSaved(r)
	return p
}
