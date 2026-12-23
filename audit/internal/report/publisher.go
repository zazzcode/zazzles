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
	// libraries are the anchors of the library rows whose advisory comes from the publisher. The
	// audit tool can report the same advisory for others.
	libraries []string
}

func newPublisherMark(a model.Advisory) *publisherMark {
	if a.PublisherMark() == "" || a.Publisher == nil {
		return nil
	}
	day, _, _ := strings.Cut(a.Publisher.Published, "T")
	return &publisherMark{Mark: a.PublisherMark(), URL: a.URL, Repository: a.Publisher.Repository, Published: day, Entries: a.Publisher.Entries}
}

// markOf is the mark of the first occurrence that a publisher lists, with the rows of all of them.
func markOf(occurrences []occurrence) (mark *publisherMark) {
	for _, o := range occurrences {
		if m := newPublisherMark(o.advisory); m != nil {
			if mark == nil {
				mark = m
			}
			mark.libraries = append(mark.libraries, libraryAnchor(o.project, o.library))
		}
	}
	return mark
}

// lists reports whether the publisher is the source of the advisory for a library row.
func (m *publisherMark) lists(library string) bool {
	return m != nil && slices.Contains(m.libraries, library)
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
}

// publisherNote follows a sentence that would read as clean. It is empty after a complete check.
func publisherNote(f model.Findings) string {
	switch c := f.PublisherAdvisories; {
	case c == nil:
		return "The packages' own publishers were not asked. See"
	case c.State != "done":
		return "The check with the packages' own publishers is not complete. See"
	}
	return ""
}

func newPublisherCheck(f model.Findings) publisherCheck {
	text := digest.NewPublisherText(f)
	c := publisherCheck{PublisherText: text, Verdict: inline(text.Verdict), Condition: inline(text.Condition)}
	for _, limit := range digest.PublisherLimits {
		c.Limits = append(c.Limits, inline(limit))
	}
	return c
}
