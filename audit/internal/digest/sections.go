package digest

import "strings"

// Sections are the parts of digest.md that summary.md and report.html repeat, written by the
// functions that write digest.md: the verdict, the run conditions, the order line, each
// project's heading and action table, and Left open, as Markdown and as structured rows that
// keep each record's own ID.
type Sections struct {
	Verdict, Conditions, Order, LeftOpen, MemberTables string
	// Found is the verdict without its lines about the plan and the recommendations.
	Found string
	// Publisher is the section on the publishers' own advisories, empty without the check.
	Publisher string
	// PublisherCollapsed is set when that section keeps its counts only.
	PublisherCollapsed bool
	Projects           []ProjectSection
	// Items are the run conditions as structured values.
	Items []Condition
	// Left are the Left open lines shown, in order.
	Left []SectionLine
	// Outcomes are the paragraphs that open Left open.
	Outcomes []Outcome
	// NotShown are digest.md's Not shown lines: the overflow rules it applied.
	NotShown []string
	// DigestHidden counts the rows and Left open lines digest.md's own overflow rules hid.
	DigestHidden int
	// OmittedDev, OmittedProd, OmittedUnknown and OmittedLines count what the summary's collapse
	// and cut hid beyond digest.md: development, production and unknown-scope rows and Left open
	// lines.
	OmittedDev, OmittedProd, OmittedUnknown, OmittedLines int
	OverCap                                               bool
}

// ProjectSection is one project's action table and its Commands and notes, each as digest.md
// writes it, and the shown rows.
type ProjectSection struct {
	Dir, Ecosystem string
	Table          string
	Commands       string
	Rows           []SectionRow
}

// SectionRow is one shown action-table row: the record's own ID, the sixteen cells as digest.md
// writes them and its Commands and notes entry.
type SectionRow struct {
	ID    string
	Cells []string
	Entry string
}

// SectionLine is one shown Left open line: its own ID, its project and its seven cells.
type SectionLine struct {
	ID, Dir string
	Cells   []string
}

// Summary collapse levels: digest.md's own overflow state, then overflow rules 1 and 2 for
// development rows, then development rows with commands.
const (
	CollapseDigest = iota
	CollapseDevelopment
	CollapseCommands
)

// Cut is a summary-only cut applied after the collapse level. KeepRows and KeepLines
// limit the action rows and Left open lines; a negative value keeps all. OmitMembers
// cuts workspace member rows from the end in digest order.
type Cut struct {
	Level               int
	KeepRows, KeepLines int
	OmitMembers         int
}

// RenderSections renders the shared sections. At CollapseDigest they are digest.md's own; the
// higher levels add summary.md's collapse.
func RenderSections(h Header, records []Record, level int) Sections {
	return RenderSectionsCut(h, records, Cut{Level: level, KeepRows: -1, KeepLines: -1})
}

// RenderSectionsCut renders the shared sections with a summary-only cut.
func RenderSectionsCut(h Header, records []Record, cut Cut) Sections {
	s := settle(h, records)
	c := s.c
	if cut.Level >= CollapseDevelopment {
		c.devNone, c.devNoCommand = true, true
	}
	if cut.Level >= CollapseCommands {
		c.devCommands = true
	}
	var out Sections
	var b strings.Builder
	writeVerdict(&b, h, s.views)
	out.Verdict = b.String()
	b.Reset()
	writeFound(&b, h, s.views)
	out.Found = b.String()
	b.Reset()
	writeConditions(&b, h, s.views)
	out.Conditions = b.String()
	out.Items = conditions(h, s.views)
	b.Reset()
	members := -1
	if cut.OmitMembers > 0 {
		members = max(0, h.MemberRows()-cut.OmitMembers)
	}
	writeMemberTables(&b, h, members)
	out.MemberTables = b.String()
	if !h.onlyNotBuilt {
		out.Order = orderLine() + "\n"
	}
	kept := 0
	for _, v := range s.views {
		order := orderOf(v)
		var rows []Record
		section := ProjectSection{Dir: v.header.Dir, Ecosystem: v.header.Ecosystem}
		for _, r := range v.rows {
			switch {
			case hiddenRow(r, s.c):
				out.DigestHidden++
			case hiddenRow(r, c):
				out.OmittedDev++
			case cut.KeepRows >= 0 && kept >= cut.KeepRows:
				// Rule: the summary-only cut takes rows from the end of the digest's order.
				switch r.Scope {
				case "dev":
					out.OmittedDev++
				case "prod":
					out.OmittedProd++
				default:
					out.OmittedUnknown++
				}
			default:
				kept++
				rows = append(rows, r)
				section.Rows = append(section.Rows, SectionRow{ID: r.ID, Cells: rowCells(r, v, order),
					Entry: entryText(r, v, order, s.c.devNotes && r.Scope != "prod")})
			}
		}
		b.Reset()
		writeTable(&b, v, rows)
		section.Table = b.String() + "\n"
		b.Reset()
		writeCommands(&b, v, s.c)
		section.Commands = strings.TrimPrefix(b.String(), "\n")
		out.Projects = append(out.Projects, section)
	}
	all := leftLines(s.views)
	shown := shownLeft(s.views, s.c)
	out.DigestHidden += len(all) - len(shown)
	if cut.KeepLines >= 0 && len(shown) > cut.KeepLines {
		out.OmittedLines = len(shown) - cut.KeepLines
		shown = shown[:cut.KeepLines]
	}
	for _, l := range shown {
		out.Left = append(out.Left, SectionLine{ID: l.id, Dir: l.dir, Cells: leftCells(l)})
	}
	b.Reset()
	out.Outcomes = outcomes(h, s.views)
	writeLeftTable(&b, shown, len(all), out.Outcomes)
	out.LeftOpen = b.String()
	b.Reset()
	out.PublisherCollapsed = h.Publisher.Asked && (c.publisher || cut.Level >= CollapseDevelopment)
	h.Publisher.write(&b, out.PublisherCollapsed)
	out.Publisher = b.String()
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
		case groupSelection:
			return "selected package with no kept action"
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
