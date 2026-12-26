package report

import (
	"bytes"
	"html/template"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestNotShownLine: the line that names what an excerpt of a file leaves out has no
// source text. The page prints it as a note, never as an empty block of code, on a card
// (js), on an entry row, and among the controls of a record (python). Another line
// at the same place is not "shown above". SARIF gives the line as the message.
func TestNotShownLine(t *testing.T) {
	for _, capture := range []string{"shared-code-capture/rule3/js", "strategy-capture", "strategy-capture/python"} {
		t.Run(capture, func(t *testing.T) {
			raw, err := os.ReadFile("../../cli/testdata/" + capture + "/findings.json")
			if err != nil {
				t.Fatal(err)
			}
			saved, err := analysis.ReadSaved(raw)
			if err != nil {
				t.Fatal(err)
			}
			lines := map[string]bool{}
			for i := range saved.Uses {
				for j, e := range saved.Uses[i].Context {
					if e.Kind != analysis.SourceExcerptKind || e.Text != "" {
						continue
					}
					if capture == "shared-code-capture/rule3/js" && e.Span.File == "server.js" {
						// Three records with their own names at one place.
						e.Span.StartByte, e.Span.EndByte, e.Span.StartLine, e.Span.EndLine = 1, 1, 1, 1
						e.ModelText = strings.Replace(e.ModelText, ": ", ": <"+saved.Uses[i].EntryID[len(saved.Uses[i].EntryID)-6:]+">, ", 1)
						saved.Uses[i].Context[j] = e
					}
					lines[e.ModelText] = true
				}
			}
			if len(lines) == 0 {
				t.Fatal("the capture has no line of names")
			}
			p, err := PrepareSaved(saved)
			if err != nil {
				t.Fatal(err)
			}
			var page bytes.Buffer
			if err := HTMLPrepared(&page, p, nil); err != nil {
				t.Fatal(err)
			}
			for line := range lines {
				if !regexp.MustCompile(`<p class="where"[^>]* data-not-shown>` + regexp.QuoteMeta(template.HTMLEscapeString(line)) + `</p>`).MatchString(page.String()) {
					t.Errorf("the page does not show %q as a note", line)
				}
			}
			if at := regexp.MustCompile(`source_excerpt[^<]*</summary><pre[^>]*></pre>|class="location">[^<]*</p><pre[^>]*></pre>`).FindString(page.String()); at != "" {
				t.Errorf("an empty excerpt: %s", at)
			}
			given := map[string]bool{}
			for _, result := range SARIFPrepared(p)["runs"].([]any)[0].(map[string]any)["results"].([]any) {
				related, _ := result.(map[string]any)["relatedLocations"].([]any)
				for _, loc := range related {
					given[loc.(map[string]any)["message"].(map[string]string)["text"]] = true
				}
			}
			found := 0
			for line := range lines {
				if given[line] {
					found++
				}
			}
			if found == 0 {
				t.Errorf("SARIF names none of the lines %v", lines)
			}
		})
	}
}
