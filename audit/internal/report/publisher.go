package report

import (
	"html/template"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// publisherMark marks an advisory that a package's own publisher lists, with a link to it.
type publisherMark struct {
	Mark, URL, Repository, Published string
	Entries                          []model.PublisherEntry
}

func newPublisherMark(a model.Advisory) *publisherMark {
	if a.PublisherMark() == "" || a.Publisher == nil {
		return nil
	}
	day, _, _ := strings.Cut(a.Publisher.Published, "T")
	return &publisherMark{Mark: a.PublisherMark(), URL: a.URL, Repository: a.Publisher.Repository, Published: day, Entries: a.Publisher.Entries}
}

// markOf is the mark of the first occurrence that a publisher lists.
func markOf(occurrences []occurrence) *publisherMark {
	for _, o := range occurrences {
		if m := newPublisherMark(o.advisory); m != nil {
			return m
		}
	}
	return nil
}

// publisherAdvice lists the blocks of a library's advisories that carry the mark.
func publisherAdvice(l model.Library, blocks map[string]*advisoryBlock) (out []*advisoryBlock) {
	for _, a := range l.Advisories {
		if b := blocks[a.ID()]; b != nil && a.Source == model.SourcePublisher && !slices.Contains(out, b) {
			out = append(out, b)
		}
	}
	return out
}

// publisherCheck is the check with the publishers as report.html shows it.
type publisherCheck struct {
	digest.PublisherText
	Verdict, Condition template.HTML
	Limits             []template.HTML
	// Short follows a sentence that would read as clean.
	Short string
}

func newPublisherCheck(f model.Findings) publisherCheck {
	text := digest.NewPublisherText(f)
	c := publisherCheck{PublisherText: text, Verdict: inline(text.Verdict), Condition: inline(text.Condition),
		Short: "The packages' own publishers were not asked. See"}
	if text.Asked {
		c.Short = "Not every package was checked with its own publisher. See"
	}
	for _, limit := range digest.PublisherLimits {
		c.Limits = append(c.Limits, inline(limit))
	}
	return c
}
