package cli

import (
	"regexp"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/langjs"
	"github.com/zazzcode/zazzles/scan/internal/langphp"
	"github.com/zazzcode/zazzles/scan/internal/langpy"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Step 06, registered functions (.zazz/specifications/report-shared-code-middleware/
// 06-middleware.md): the collector of registration rows. The rows are only listed for now
// (ZAZZLES_DEBUG_REGISTRATIONS); no report carries them.

// registrationRunners run one language with the collector.
var registrationRunners = map[string]func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.Registrations, error){
	"js": func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.Registrations, error) {
		return langjs.RunWithRegistrations(inv, entry, nil, parse.Options{})
	},
	"py": func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.Registrations, error) {
		return langpy.RunWithRegistrations(inv, entry, nil)
	},
	"php": func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.Registrations, error) {
		return langphp.RunWithRegistrations(inv, entry, nil)
	},
}

// TestRegistrationCollectorNamesNothing is 06.8: the collector and the files of the
// collection name no framework, queue or library. The list is the one of
// TestValueUsesNameNothing (328 A.4): the packages that the fixtures of the readers import
// and the frameworks that the readers record.
func TestRegistrationCollectorNamesNothing(t *testing.T) {
	files := []string{"../internal/parse/registrations.go", "../internal/langjs/registrations.go", "../internal/langpy/registrations.go", "../internal/langphp/registrations.go",
		"../internal/parse/value_uses.go", "../internal/langjs/value_uses.go", "../internal/langpy/value_uses.go", "../internal/langphp/value_uses.go"}
	names := packageNamesOfFixtures(t)
	for name := range readerFrameworks(t) {
		names[name] = true
	}
	if len(names) < 20 {
		t.Fatalf("only %d names: the fixtures were not read", len(names))
	}
	word := regexp.MustCompile(`[A-Za-z][A-Za-z0-9_-]*`)
	for _, file := range files {
		for _, text := range textsAndComments(t, file) {
			for _, w := range word.FindAllString(text, -1) {
				if names[strings.ToLower(w)] {
					t.Errorf("%s names %q: %q", file, w, text)
				}
			}
		}
	}
}
