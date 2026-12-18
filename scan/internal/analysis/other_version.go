package analysis

import "github.com/zazzcode/zazzles/internal/reportversion"

// ReportHeader holds the version marks of a saved report. The Agent's reader
// reads the same marks with the same rule (internal/reportversion).
type ReportHeader = reportversion.Header

// OtherVersionError is the one message for a saved report of another version
// than this build writes. The Agent's reader gives the same text: both use
// internal/reportversion, which owns it.
type OtherVersionError = reportversion.OtherVersionError

// Header returns the version marks of a report in memory as its writer
// saves them: schema_version always, presentation_version only when it is
// not zero.
func (r *AnalysisReport) Header() ReportHeader {
	h := ReportHeader{SchemaVersion: &r.SchemaVersion}
	if r.PresentationVersion != 0 {
		h.PresentationVersion = &r.PresentationVersion
	}
	return h
}

// CheckReportVersion returns an OtherVersionError for a report whose version
// marks differ from the ones this build writes, and nil otherwise. Readers
// call it on the header before any other check, so an older report is never
// refused for a detail that hides the reason.
func CheckReportVersion(h ReportHeader) error {
	return reportversion.Check(h, ReportSchemaVersion, savedPresentationVersion)
}
