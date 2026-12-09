package report

import (
	"fmt"
	"html/template"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Digest is what the renderers read from the digest: its header, the records (stored, or built
// for a bundle without them), the copy states of the in-memory placement build without trials,
// and whether that build's clears differ from the records.
type Digest struct {
	Header   digest.Header
	Records  []digest.Record
	Copies   []digest.CopyState
	Mismatch bool
}

// screen is the first screen of report.html: the verdict, the run conditions, the action tables
// and Left open, rendered from the digest's own sections.
type screen struct {
	Present    bool
	Verdict    []template.HTML
	Table      [][]template.HTML
	TableHead  []string
	Conditions []condition
	Order      template.HTML
	Projects   []actionProject
	Left       capped[leftRow]
	LeftNone   bool
	NotShown   []template.HTML
	Mismatch   bool
}

// condition is one run condition: its term, its text and whether it limits trust.
type condition struct {
	Term   template.HTML
	Text   template.HTML
	Limits bool
}

type actionProject struct {
	Heading template.HTML
	Rows    capped[tableRow]
	Hidden  int
}

// tableRow is one row of an action table: the digest's sixteen cells and the row's detail.
type tableRow struct {
	ID, Anchor, Scope, Class, Flags string
	Kind, Name, Dir, Ecosystem      string
	More                            bool
	// Cells are the digest's cells as plain text, which the template escapes; the table is set
	// in a monospace font in place of code spans.
	Cells        []string
	Entry        template.HTML
	Usage        []string
	Pointers     []adviceLink
	Alternatives []template.HTML
	Cleared      capped[copyLine]
	Leaves       []lineLink
	Fallback     template.HTML
}

// copyLine is one copy in a row's or a Left open line's detail.
type copyLine struct {
	ID   string
	Text template.HTML
}

type lineLink struct{ ID, Anchor string }

// leftRow is one Left open line: the digest's seven cells, its kind and its left copies.
type leftRow struct {
	ID, Anchor, Kind string
	More             bool
	Cells            []string
	Copies           capped[copyLine]
	Count            int
	Fallback         template.HTML
}

// Rule: the first screen renders digest.md's own sections, so its rows, order, classes,
// targets and counts equal the digest's; per-copy lines come from the in-memory placement and
// give way to the record's capped list when the placement's clears differ from the records.
func newScreen(f model.Findings, d *Digest) screen {
	if d == nil {
		return screen{}
	}
	sections := digest.RenderSections(d.Header, d.Records, digest.CollapseDigest)
	s := screen{Present: true, Order: inline(strings.TrimSpace(sections.Order)), Mismatch: d.Mismatch}
	verdictLines(&s, sections.Verdict)
	s.Conditions = conditions(f, d.Header, sections)
	byID := map[string]digest.Record{}
	for _, r := range d.Records {
		byID[r.Project.Dir+"\x00"+r.ID] = r
	}
	cleared := map[string][]digest.CopyState{}
	left := map[string][]digest.CopyState{}
	for _, c := range d.Copies {
		if c.ClearedBy != "" {
			cleared[c.Dir+"\x00"+c.ClearedBy] = append(cleared[c.Dir+"\x00"+c.ClearedBy], c)
		} else {
			left[c.Dir+"\x00"+c.Line] = append(left[c.Dir+"\x00"+c.Line], c)
		}
	}
	lineDirs := map[string]string{}
	for _, p := range sections.Projects {
		heading, rest, _ := strings.Cut(p.Table, "\n")
		entries := entryTexts(p.Commands)
		project := actionProject{Heading: inline(strings.TrimPrefix(heading, "## "))}
		var rows []tableRow
		for _, cells := range tableRows(rest) {
			if len(cells) != 16 {
				continue
			}
			id := plain(cells[1])
			r := byID[p.Dir+"\x00"+id]
			row := tableRow{ID: id, Anchor: shortAnchor("d-", p.Dir+"\x00"+id), Scope: plain(cells[5]), Class: plain(cells[8]),
				Entry: inline(entries[id]), Kind: r.Kind, Name: r.Name, Dir: r.Project.Dir, Ecosystem: r.Project.Ecosystem}
			for _, c := range cells {
				row.Cells = append(row.Cells, plain(c))
			}
			row.Flags = plain(cells[15])
			rowDetail(&row, r, cleared[p.Dir+"\x00"+id], d.Mismatch)
			for _, cause := range r.Residual {
				row.Leaves = append(row.Leaves, lineLink{ID: cause.ID, Anchor: shortAnchor("l-", p.Dir+"\x00"+cause.ID)})
				lineDirs[cause.ID] = p.Dir
			}
			if r.Leaves != nil {
				for _, g := range r.Leaves.Groups {
					row.Leaves = append(row.Leaves, lineLink{ID: g, Anchor: shortAnchor("l-", p.Dir+"\x00"+g)})
				}
			}
			rows = append(rows, row)
		}
		project.Rows = capList(rows)
		for i := range project.Rows.Rest {
			project.Rows.Rest[i].More = true
		}
		s.Projects = append(s.Projects, project)
	}
	dirOf := func(id string) string {
		if dir, ok := lineDirs[id]; ok {
			return dir
		}
		for _, r := range d.Records {
			if r.ID == id {
				return r.Project.Dir
			}
		}
		return ""
	}
	var rows []leftRow
	for _, cells := range tableRows(sections.LeftOpen) {
		if len(cells) != 7 {
			continue
		}
		id := plain(cells[0])
		dir := dirOf(id)
		row := leftRow{ID: id, Anchor: shortAnchor("l-", dir+"\x00"+id), Kind: lineKind(d.Records, dir, id)}
		row.Count, _ = strconv.Atoi(plain(cells[3]))
		for _, c := range cells {
			row.Cells = append(row.Cells, plain(c))
		}
		if d.Mismatch {
			row.Fallback = lineFallback(d.Records, dir, id)
		} else {
			var lines []copyLine
			for _, c := range left[dir+"\x00"+id] {
				var m markup
				m.text(c.Name + " " + c.Version + " · " + installPath(c.Location))
				lines = append(lines, copyLine{ID: c.ID, Text: m.html()})
			}
			row.Copies = capList(lines)
		}
		rows = append(rows, row)
	}
	s.Left = capList(rows)
	for i := range s.Left.Rest {
		s.Left.Rest[i].More = true
	}
	s.LeftNone = strings.Contains(sections.LeftOpen, "Nothing is left open.")
	for _, line := range sections.NotShown {
		s.NotShown = append(s.NotShown, inline(line))
	}
	return s
}

// installPath words an install location compactly: an npm location's node_modules/ segments
// become " › " separators (node_modules/a/node_modules/b is a › b); other locators are kept.
func installPath(location string) string {
	if !strings.HasPrefix(location, "node_modules/") {
		return location
	}
	var parts []string
	for _, part := range strings.Split(location, "node_modules/")[1:] {
		parts = append(parts, strings.TrimSuffix(part, "/"))
	}
	return strings.Join(parts, " › ")
}

// verdictLines splits the digest's verdict into its sentences and its table.
func verdictLines(s *screen, verdict string) {
	for _, line := range strings.Split(verdict, "\n") {
		switch {
		case line == "" || strings.HasPrefix(line, "## ") || strings.HasPrefix(line, "| ---"):
		case strings.HasPrefix(line, "| Scope"):
			s.TableHead = tableCells(line)
		case strings.HasPrefix(line, "| "):
			var row []template.HTML
			for _, c := range tableCells(line) {
				row = append(row, inline(c))
			}
			s.Table = append(s.Table, row)
		default:
			s.Verdict = append(s.Verdict, inline(line))
		}
	}
}

// conditions turns the digest's run-condition bullets into terms and texts, without each
// project's release-age sentence, which the release-age block of the same section states, and
// marks those that limit trust.
func conditions(f model.Findings, h digest.Header, sections digest.Sections) []condition {
	var out []condition
	for _, line := range strings.Split(sections.Conditions, "\n") {
		item, ok := strings.CutPrefix(line, "- ")
		if !ok {
			continue
		}
		var term, text string
		switch {
		case strings.HasPrefix(item, "Project "):
			term, text, _ = strings.Cut(item, "): ")
			term += ")"
			for _, p := range h.Projects {
				if p.ReleaseAge != "" {
					text = strings.Replace(text, " "+p.ReleaseAge, "", 1)
				}
			}
		case strings.HasPrefix(item, "Scope "):
			term, text = "Scope", strings.TrimPrefix(item, "Scope ")
		default:
			var found bool
			term, text, found = strings.Cut(item, ": ")
			if !found {
				term, text = item, ""
			}
		}
		out = append(out, condition{Term: inline(term), Text: inline(text), Limits: limitsTrust(term, text)})
	}
	if f.AdvisoryDetails == "offline" {
		out = append(out, condition{Term: "Advisory detail", Text: "not fetched (offline).", Limits: true})
	}
	if sections.OverCap {
		out = append(out, condition{Term: "Digest", Text: inline("over its 32 KB cap after every overflow rule; `raw/run.json` records `over_cap`."), Limits: true})
	}
	return out
}

// Rule: a condition limits trust when coverage is incomplete, a source was skipped or failed,
// the usage scan is incomplete, vendored contents were not inspected or a limit was hit.
func limitsTrust(term, text string) bool {
	switch {
	case strings.HasPrefix(term, "Project "):
		for _, mark := range []string{"copies not computed", "Copies: partial", "Candidate evaluation: off", "Candidate evaluation: limited", "Copies of unknown status"} {
			if strings.Contains(text, mark) {
				return true
			}
		}
	case term == "Advisory sources":
		for _, word := range strings.Fields(plain(text)) {
			word = strings.Trim(word, ",.;")
			if word == "skipped" || word == "failed" || word == "none" || word == "offline" {
				return true
			}
		}
	case term == "Usage scan":
		return !strings.HasPrefix(text, "complete")
	case term == "Vendored contents":
		return strings.HasPrefix(text, "not inspected")
	case term == "Limits":
		return text != "none."
	}
	return false
}

// entryTexts maps each row ID to its Commands and notes entry.
func entryTexts(commands string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(commands, "\n") {
		_, rest, ok := strings.Cut(line, ". `")
		if !ok {
			continue
		}
		id, text, ok := strings.Cut(rest, "`: ")
		if ok {
			out[id] = text
		}
	}
	return out
}

// rowDetail fills a row's expandable detail from its record and the copies it clears.
func rowDetail(row *tableRow, r digest.Record, cleared []digest.CopyState, mismatch bool) {
	if u := r.Usage; u != nil {
		for _, name := range []string{"code", "scripts", "ci", "config", "markup", "other"} {
			if s, ok := u.Surfaces[name]; ok {
				for _, where := range s.Where {
					row.Usage = append(row.Usage, where)
				}
			}
		}
		row.Usage = append(row.Usage, u.Mentions...)
	}
	if cc := r.CodeChange; cc != nil {
		for _, p := range cc.Pointers {
			row.Pointers = append(row.Pointers, adviceLink{Label: statusLabel(p.Kind), URL: p.URL})
		}
	}
	for _, a := range r.Alternatives {
		var m markup
		m.text(a.Kind + " ").code(a.Target).text(fmt.Sprintf(" (%s): clears %d", a.Change, a.Clears))
		if a.Leaves != nil {
			m.text(fmt.Sprintf(", leaves %d", *a.Leaves))
		}
		m.text(" · " + statusLabel(a.Status))
		row.Alternatives = append(row.Alternatives, m.html())
	}
	if mismatch {
		var m markup
		refList(&m, "Clears", r.Clears)
		m.text(". Per-copy lines withheld: the stored records differ from this build's placement; ").code("audit query dep " + r.ID)
		replayHint(&m)
		row.Fallback = m.html()
		return
	}
	var lines []copyLine
	for _, c := range cleared {
		var m markup
		m.text(c.Name + " " + c.Version + " · " + installPath(c.Location))
		if c.Target != "" {
			m.text(" → " + c.Target)
		}
		lines = append(lines, copyLine{ID: c.ID, Text: m.html()})
	}
	row.Cleared = capList(lines)
}

// replayHint follows the query in a fallback line: audit query refuses a bundle whose records
// disagree with the placement until it is replayed.
func replayHint(m *markup) {
	m.text(" after the bundle is replayed with ").code("audit ingest --raw").text(".")
}

// lineKind names a Left open line's kind from its record.
func lineKind(records []digest.Record, dir, id string) string {
	for _, r := range records {
		if r.Project.Dir == dir && r.ID == id {
			return digest.LeftKind(r)
		}
	}
	return digest.LeftKind(digest.Record{})
}

// lineFallback is a Left open line's record list and query when the placement disagrees.
func lineFallback(records []digest.Record, dir, id string) template.HTML {
	var refs []string
	more := 0
	query := id
	for _, r := range records {
		if r.Project.Dir != dir {
			continue
		}
		if r.ID == id && r.Group != nil {
			refs, more = r.Group.Refs, r.Group.More
		}
		for _, cause := range r.Residual {
			if cause.ID == id {
				refs, more, query = cause.Refs, cause.More, r.ID
			}
		}
	}
	var m markup
	m.text("Left copies: ")
	codes(&m, refs)
	if more > 0 {
		m.text(" and " + strconv.Itoa(more) + " more")
	}
	m.text(". Per-copy lines withheld: the stored records differ from this build's placement; ").code("audit query dep " + query)
	replayHint(&m)
	return m.html()
}

// Mismatched reports whether the in-memory build's clears differ from the stored records.
func Mismatched(stored, built []digest.Record) bool {
	counts := func(records []digest.Record) map[string]int {
		out := map[string]int{}
		for _, r := range records {
			if r.Order != nil && r.Clears != nil {
				out[r.Project.Dir+"\x00"+r.ID] = r.Clears.Copies
			}
		}
		return out
	}
	a, b := counts(stored), counts(built)
	if len(a) != len(b) {
		return true
	}
	for id, n := range a {
		if v, ok := b[id]; !ok || v != n {
			return true
		}
	}
	return false
}
