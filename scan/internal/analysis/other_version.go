package analysis

import (
	"fmt"
	"strconv"
)

// ReportHeader holds the version marks of a saved report: the marks that say
// which build's form the report has. A nil mark is an absent key.
type ReportHeader struct {
	SchemaVersion, PresentationVersion *int
	// HasSourceSchemaVersion says that the report has source_schema_version,
	// a mark that no build writes any more. The key is the mark: any value,
	// null or a string included, is another version. SourceSchemaVersion is
	// its value when that is an integer, and nil otherwise.
	HasSourceSchemaVersion bool
	SourceSchemaVersion    *int
}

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

// OtherVersionError is the one message for a saved report of another version
// than this build writes. A reader never converts such a report: it names the
// version it found and asks for a rescan. Found and Want are integer texts,
// never other text of the file. An empty Want means that this build reads
// reports without the mark; an empty Found is then a mark whose value is not
// an integer, and otherwise an absent mark.
type OtherVersionError struct{ Field, Found, Want string }

func (e *OtherVersionError) Error() string {
	found := "no " + e.Field
	switch {
	case e.Found != "":
		found = e.Field + " " + e.Found
	case e.Want == "":
		found = e.Field
	}
	want := "reports without " + e.Field
	if e.Want != "" {
		want = e.Field + " " + e.Want
	}
	return fmt.Sprintf("this report has %s; this build reads %s: rescan the application with this build", found, want)
}

// CheckReportVersion returns an OtherVersionError for a report whose version
// marks differ from the ones this build writes, and nil otherwise. Readers
// call it on the header before any other check, so an older report is never
// refused for a detail that hides the reason.
func CheckReportVersion(h ReportHeader) error {
	for _, mark := range []struct {
		field string
		found *int
		want  int
	}{
		{"schema_version", h.SchemaVersion, ReportSchemaVersion},
		{"presentation_version", h.PresentationVersion, savedPresentationVersion},
	} {
		if mark.found == nil || *mark.found != mark.want {
			return &OtherVersionError{Field: mark.field, Found: markText(mark.found), Want: strconv.Itoa(mark.want)}
		}
	}
	if h.HasSourceSchemaVersion {
		return &OtherVersionError{Field: "source_schema_version", Found: markText(h.SourceSchemaVersion)}
	}
	return nil
}

func markText(n *int) string {
	if n == nil {
		return ""
	}
	return strconv.Itoa(*n)
}
