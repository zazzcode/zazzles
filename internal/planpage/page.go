// Package planpage draws the page of a remediation plan from its record and from nothing else.
package planpage

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"strings"
	"unicode"

	"github.com/zazzcode/zazzles/internal/remediationplan"
	"github.com/zazzcode/zazzles/internal/reportview"
)

//go:embed page.html
var pageSource string

//go:embed page.css
var pageStyles string

var page = template.Must(template.New("page").Funcs(template.FuncMap{
	"styles": func() template.CSS { return reportview.Styles() + template.CSS(pageStyles) },
	"add":    func(a, b int) int { return a + b },
	"join":   strings.Join,
	// A place to look can end with the folder ".", which ends the sentence too.
	"sentence": func(text string) string { return strings.TrimSuffix(text, ".") + "." },
}).Parse(pageSource + reportview.Header))

// Write draws the page of a record. It refuses a record that the rules of the plan did not make, and
// one with a word that the page has no sentence for. It writes nothing then.
func Write(w io.Writer, r remediationplan.Record) error {
	if err := r.Check(); err != nil {
		return fmt.Errorf("the record does not hold: %w", err)
	}
	v, err := view(r)
	if err != nil {
		return err
	}
	var out bytes.Buffer
	if err := page.Execute(&out, v); err != nil {
		return err
	}
	_, err = w.Write(bytes.Map(printable, out.Bytes()))
	return err
}

// printable drops the characters that do not print, such as those that reverse a text. It is asked of
// the whole page, so no value of the record can be forgotten. Other spaces become a plain one.
func printable(r rune) rune {
	switch {
	case r == '\n':
		return r
	case unicode.IsSpace(r):
		return ' '
	case !unicode.IsPrint(r) || unicode.In(r, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector):
		return -1
	}
	return r
}
