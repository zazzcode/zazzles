package judge

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

const budgetMarkup = "page.add('<li><a href=\"/x\">one</a></li><li><b>two</b></li>')\n"
const containedCheckBody = "/^[0-9]+$/.test(v)"

// Extra markup inside functions on the path puts the same fixtures over
// the limit even when angle brackets take only one byte.
func containedCheckFiles(extra int) map[string]string {
	files := pathFiles(2, 3000, 8000+extra, budgetMarkup)
	files["check.js"] = "const page = require('./page')\nfunction clean(v) { return " + containedCheckBody + " }\n" + strings.Repeat(budgetMarkup, 170) + "module.exports = { clean }\n"
	files["f1.js"] = "const { clean } = require('./check')\n" + strings.Replace(files["f1.js"], "function f1(v) {\n", "function f1(v) {\n  if (!clean(v)) { return }\n", 1)
	return files
}

func largeExcerptFiles(extra int) map[string]string {
	files := pathFiles(3, 15500, 1000, budgetMarkup)
	// Grow only the middle function so the outer files keep large excerpts.
	files["f2.js"] = pathFiles(3, 15500, 6000+extra, budgetMarkup)["f2.js"]
	for i := 1; i <= 3; i++ {
		name, head := fmt.Sprintf("f%d.js", i), fmt.Sprintf("function f%d(v) {\n", i)
		files[name] = strings.Replace(files[name], head, fmt.Sprintf("function clean%d(v) { return /^[0-9]{%d}$/.test(v) }\n%s  if (!clean%d(v)) { return }\n", i, i, head, i), 1)
	}
	return files
}

// Both original SQL requests fit in full when markup travels as JSON text.
func TestRequestBudgetMarkup(t *testing.T) {
	c := offlineClient(t)
	for _, tc := range []struct {
		name   string
		files  map[string]string
		marker string
	}{
		{"contained check", containedCheckFiles(0), containedCheckBody},
		{"large excerpts", largeExcerptFiles(0), "{2}$/.test(v)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			use, _ := familyFixtureUse(t, tc.files, "sql_query_candidate")
			full, err := c.payloadForm(use, true)
			if err != nil {
				t.Fatal(err)
			}
			sent, omitted, err := c.budgetedPayload(use)
			t.Logf("full=%d sent=%d omitted=%d", len(full), len(sent), len(omitted))
			if err != nil || len(full) <= requestLimit || len(sent) >= requestLimit || len(omitted) != 0 {
				t.Fatalf("expected the full request to fit below %d bytes after encoding, err=%v", requestLimit, err)
			}
			if !reflect.DeepEqual(decodeBudgetRequest(t, c.provider, full), decodeBudgetRequest(t, c.provider, sent)) {
				t.Error("the encoded request changed the SQL input or questions")
			}
			if !bytes.Contains(sent, []byte(tc.marker)) || !bytes.Contains(sent, []byte("<li><b>two</b></li>")) {
				t.Error("missing helper check or markup")
			}
		})
	}
}
