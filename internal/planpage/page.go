// Package planpage draws the page of a remediation plan from its record and from nothing else.
package planpage

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"fmt"
	"html/template"
	"io"
	"unicode"

	"github.com/zazzcode/zazzles/internal/remediationplan"
	"github.com/zazzcode/zazzles/internal/reportview"
)

//go:embed page.html
var pageSource string

//go:embed page.css
var pageStyles string

// workStyles are for a page after the work only, so the page of a plan has none of them.
//
//go:embed work.css
var workStyles string

// listScript fills the boxes from the list of pull requests. The policy of the page allows it by its hash, and no other
// script. It has no value of a plan and no words of its own: those stand in page.html.
//
//go:embed list.js
var listScript string

func hashOfScript() string {
	sum := sha256.Sum256([]byte(listScript))
	return base64.StdEncoding.EncodeToString(sum[:])
}

var page = template.Must(template.New("page").Funcs(template.FuncMap{
	"styles": func() template.CSS { return reportview.Styles() + template.CSS(pageStyles) },
	"script": func() template.JS { return template.JS(listScript) },
	"hash":   hashOfScript,
	"add":    func(a, b int) int { return a + b },
	"spans":  spans,
}).Parse(pageSource + reportview.Header))

// Styles returns the shared stylesheet used by remediation plan pages.
func Styles() template.CSS { return reportview.Styles() + template.CSS(pageStyles) }

// WorkStyles returns the stylesheet added to remediation plan pages after work starts.
func WorkStyles() template.CSS { return template.CSS(workStyles) }

// SanitizeHTML drops non-printable and bidi-control runes while normalizing spaces,
// keeping line breaks intact.
func SanitizeHTML(data []byte) []byte { return bytes.Map(printable, data) }

// Write draws the page of a record. It refuses a record that the rules of the plan did not make, and
// one with a word that the page has no sentence for. It writes nothing then.
func Write(w io.Writer, r remediationplan.Record) error { return write(w, r, nil, nil) }

// WriteAgain draws the page of a record again and keeps what the list of its older page says of the pull requests.
func WriteAgain(w io.Writer, r remediationplan.Record, old remediationplan.Work) error {
	return write(w, r, nil, &old)
}

// WriteWork draws the page of a record again after the work, with what became of each planned pull request. It refuses
// work that does not fit the record. Whether the work is about the file of this record is asked by who has its bytes.
func WriteWork(w io.Writer, r remediationplan.Record, work remediationplan.Work) error {
	return write(w, r, &work, nil)
}

func write(w io.Writer, r remediationplan.Record, work, old *remediationplan.Work) error {
	if err := r.Check(); err != nil {
		return fmt.Errorf(recordDoesNotHold, err)
	}
	if work != nil {
		if err := work.Check(r); err != nil {
			return fmt.Errorf(workDoesNotFit, err)
		}
	}
	v, err := view(r, work)
	if err != nil {
		return err
	}
	if err := v.List.fill(r, work, old); err != nil {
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
