package analysis

import (
	"fmt"
	"strconv"
)

// ReportHeader holds the version marks of a saved report: the marks that say
// which build's form the report has. A zero version is an absent one, and a
// nil SourceSchemaVersion is an absent key.
type ReportHeader struct {
	SchemaVersion, PresentationVersion int
	// SourceSchemaVersion is a mark that no build writes any more. Any value
	// is another version.
	SourceSchemaVersion *int
}

// OtherVersionError is the one message for a saved report of another version
// than this build writes. A reader never converts such a report: it names the
// version it found and asks for a rescan. Found and Want are the integer
// texts; an empty one is an absent mark.
type OtherVersionError struct{ Field, Found, Want string }

func (e *OtherVersionError) Error() string {
	found := "no " + e.Field
	if e.Found != "" {
		found = e.Field + " " + e.Found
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
		found int
		want  int
	}{
		{"schema_version", h.SchemaVersion, ReportSchemaVersion},
		{"presentation_version", h.PresentationVersion, savedPresentationVersion},
	} {
		if mark.found != mark.want {
			return &OtherVersionError{Field: mark.field, Found: versionText(mark.found), Want: versionText(mark.want)}
		}
	}
	if h.SourceSchemaVersion != nil {
		return &OtherVersionError{Field: "source_schema_version", Found: strconv.Itoa(*h.SourceSchemaVersion)}
	}
	return nil
}

func versionText(n int) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(n)
}
