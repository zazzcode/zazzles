// Package planpage draws the page of a remediation plan from its record and from nothing else.
package planpage

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"errors"
	"fmt"
	"html/template"
	"io"
	"slices"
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

// Write draws the page of a record. It refuses a record that the rules of the plan did not make, and
// one with a word that the page has no sentence for. It writes nothing then.
func Write(w io.Writer, r remediationplan.Record) error { return write(w, r, nil, nil) }

// WriteAgain draws the page of a record again and keeps what the list of its older page says of the pull requests.
func WriteAgain(w io.Writer, r remediationplan.Record, old remediationplan.Work) error {
	return write(w, r, nil, &old)
}

// Titled gives the work on a plan with the title of each pull request as the page of that plan has it. A word that the page does
// not know leaves a hole in a title, and a later page shows no more of that plan than the titles. One without a title has its ID. Another build can have made
// the plan, so Check cannot ask whether it holds. What the page stumbles over, such as a step that is gone, is damage.
func Titled(r remediationplan.Record, work remediationplan.Work) (titled remediationplan.Work, err error) {
	defer func() {
		if recover() != nil {
			err = errors.New(partsDoNotFit)
		}
	}()
	if !r.ParentsFirst() { // the page would follow a circle without end
		return work, errors.New(partsDoNotFit)
	}
	v, _ := view(r, nil)
	work.Projects = slices.Clone(work.Projects)
	for i, p := range work.Projects {
		requests := slices.Clone(p.Requests)
		for _, of := range v.List.projects {
			for _, named := range of.Requests {
				for j := range requests {
					if of.Dir == p.Dir && of.Ecosystem == p.Ecosystem && named.Unit == requests[j].Unit {
						requests[j].Title = cmp.Or(named.Title, named.Unit)
					}
				}
			}
		}
		work.Projects[i].Requests = requests
	}
	return work, nil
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
		once := work.Once()
		work = &once
	}
	v, err := view(r, work)
	if err != nil {
		return err
	}
	words := &words{}
	v.Earlier = words.earlierOf(cmp.Or(work, old))
	if err := cmp.Or(words.err, v.List.fill(r, work, old)); err != nil {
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
