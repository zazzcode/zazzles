package digest

import "strings"

// Sections are the parts of digest.md that summary.md and report.html repeat, byte-equal to
// the file Render writes: the verdict, the run conditions, the order line, each project's
// heading and action table, and Left open.
type Sections struct {
	Verdict, Conditions, Order, LeftOpen string
	Projects                             []ProjectSection
	// NotShown are digest.md's Not shown lines: what its overflow rules collapsed.
	NotShown []string
	// Omitted counts the development rows summary.md's own collapse hid beyond digest.md's.
	Omitted int
	OverCap bool
}

// ProjectSection is one project's action table and its Commands and notes, each as digest.md
// writes it.
type ProjectSection struct {
	Dir, Ecosystem string
	Table          string
	Commands       string
}

// Summary collapse levels: digest.md's own overflow state, then overflow rules 1 and 2 for
// development rows, then development rows with commands.
const (
	CollapseDigest = iota
	CollapseDevelopment
	CollapseCommands
)

// RenderSections renders the shared sections. At CollapseDigest they are digest.md's own; the
// higher levels add summary.md's collapse.
func RenderSections(h Header, records []Record, level int) Sections {
	s := settle(h, records)
	c := s.c
	if level >= CollapseDevelopment {
		c.devNone, c.devNoCommand = true, true
	}
	if level >= CollapseCommands {
		c.devCommands = true
	}
	var out Sections
	var b strings.Builder
	writeVerdict(&b, h, s.views)
	out.Verdict = b.String()
	b.Reset()
	writeConditions(&b, h, s.views)
	out.Conditions = b.String()
	out.Order = orderLine() + "\n"
	for _, v := range s.views {
		b.Reset()
		writeActionTable(&b, v, c)
		table := b.String() + "\n"
		b.Reset()
		writeCommands(&b, v, c)
		out.Projects = append(out.Projects, ProjectSection{Dir: v.header.Dir, Ecosystem: v.header.Ecosystem, Table: table,
			Commands: strings.TrimPrefix(b.String(), "\n")})
		for _, r := range v.rows {
			if hiddenRow(r, c) && !hiddenRow(r, s.c) {
				out.Omitted++
			}
		}
	}
	b.Reset()
	writeLeftOpen(&b, s.views, s.c)
	out.LeftOpen = b.String()
	out.NotShown = s.applied
	out.OverCap = len(s.data) > DigestLimit
	return out
}

// CodeSpan writes text from package or advisory metadata as a Markdown code span, as digest.md
// does: a backtick becomes ' and control and invisible characters become spaces.
func CodeSpan(s string) string { return span(s) }

// CodeText is the text CodeSpan puts inside the span.
func CodeText(s string) string { return codeText(s) }

// Quantity words a count with its noun, as digest.md does.
func Quantity(n int, noun string) string { return quantity(n, noun) }

// LeftKind names the kind of a Left open line: a dependency's residual entry, or a residual
// group by shared package, vendored owner or unattributed.
func LeftKind(r Record) string {
	if r.Kind == KindResidual && r.Group != nil {
		switch r.Group.By {
		case groupShared:
			return "shared package"
		case groupVendored:
			return "vendored owner"
		case groupUnattributed:
			return "unattributed"
		}
		return r.Group.By
	}
	return "dependency residual"
}
