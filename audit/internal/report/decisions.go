package report

import (
	"fmt"
	"html/template"
	"slices"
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
	HasActions bool
	Verdict    []template.HTML
	Table      [][]template.HTML
	TableHead  []string
	Conditions []condition
	Members    []memberTable
	Selected   []selectedTable
	Order      template.HTML
	Projects   []actionProject
	Left       capped[leftRow]
	// Outcomes are the digest's paragraphs about the run, and LeftOutcomes those of them that open Left
	// open. setOutcomes sets both.
	Outcomes, LeftOutcomes []template.HTML
	// Uses are the places in the code and the release notes of the dependencies whose steps are on the plan page.
	Uses     capped[packageUse]
	NotShown []template.HTML
	Mismatch bool
	outcomes []digest.Outcome
	headers  map[projectKey]digest.ProjectHeader
}

// Source is the digest's text on where the packages of a project come from, "" when it has none.
func (s screen) Source(p model.Project) template.HTML {
	return inline(s.headers[projectKey{p.Dir, p.Ecosystem}].Source)
}

// Way says how the reader gets the packages of a project that Audit could not read, "" for another.
func (s screen) Way(p model.Project) template.HTML {
	return inline(s.headers[projectKey{p.Dir, p.Ecosystem}].Way)
}

// Provided is the build tool's own scope of a package that the server is expected to supply.
func (s screen) Provided(p model.Project, l model.Library) string {
	return s.headers[projectKey{p.Dir, p.Ecosystem}].Provided[l.Name+"@"+l.Version]
}

// FixReason is why a package has no fix target, or why its target leaves advisories open.
func (s screen) FixReason(p model.Project, l model.Library) string {
	header := s.headers[projectKey{p.Dir, p.Ecosystem}]
	return fixReason(p.Ecosystem, l, header.Releases, header.AgeState)
}

// Unmarked reports whether packages can have a scope that the page does not mark, because the saved inventory
// of their project was not there to read.
func (s screen) Unmarked(projects []model.Project) bool {
	return slices.ContainsFunc(projects, func(p model.Project) bool {
		return model.EcosystemOf(p.Ecosystem).Inventory && len(p.Libraries) > 0 && s.headers[projectKey{p.Dir, p.Ecosystem}].Provided == nil
	})
}

// setOutcomes words the digest's outcomes and verdict for the page. Rule: the page does not say
// that the report has no plan for a project whose package assessments it lists, or whose steps
// are on the plan page. Of those with steps it says what was found, and leaves what stays open and
// where the recommendations are to the record of the page.
func (s *screen) setOutcomes(plan *packagePlan, page *model.PlanPageView) {
	onThePage := func(p digest.ProjectHeader) bool { return page.Has(p.Dir, p.Ecosystem) }
	for _, o := range s.outcomes {
		text := o.Text()
		if text == "" {
			continue
		}
		if o.Counted {
			// Its copies are those of the record, and it says when their count is incomplete. In Left open the
			// record speaks for them.
			s.Outcomes = append(s.Outcomes, outcome(text))
			if !slices.ContainsFunc(o.Projects, onThePage) {
				s.LeftOutcomes = append(s.LeftOutcomes, outcome(text))
			}
			continue
		}
		var listed, rest []digest.ProjectHeader
		onPage := false
		for _, p := range o.Projects {
			switch {
			case onThePage(p):
				onPage = true
			case plan != nil && plan.listed[projectKey{p.Dir, p.Ecosystem}]:
				listed = append(listed, p)
			default:
				rest = append(rest, p)
			}
		}
		if len(listed) > 0 || onPage {
			var said []string
			if len(listed) > 0 {
				of := ""
				if len(rest) > 0 || onPage {
					of = " of " + digest.ProjectNames(listed)
				}
				said = append(said, "This page lists Audit's assessment of each package"+of+", without a count of installed copies.")
			}
			if len(rest) > 0 {
				has := "There is"
				if len(listed) > 0 {
					has = "It has"
				}
				said = append(said, has+" no plan for "+digest.ProjectNames(rest)+".")
			}
			o.NoPlan.Text = strings.Join(said, " ")
			if onPage {
				o.Where.Text = ""
			}
			for i, line := range s.Verdict {
				if line == outcome(text) {
					s.Verdict[i] = outcome(o.Text())
				}
			}
			text = o.Text()
		}
		s.Outcomes = append(s.Outcomes, outcome(text))
		if !onPage {
			s.LeftOutcomes = append(s.LeftOutcomes, outcome(text))
		}
	}
}

// condition is one run condition: its term, its text and whether it limits trust.
type condition struct {
	Term   template.HTML
	Text   template.HTML
	Limits bool
}

type memberTable struct {
	Dir, Ecosystem string
	Note           string
	Rows           []memberRow
	YarnScope      bool
}

type selectedTable struct {
	Dir, Ecosystem string
	Copies         []digest.SelectedCopy
	YarnScope      bool
}

type memberRow struct {
	Dir, Prod, Dev string
	Exclusive      int
}

type actionProject struct {
	Heading   template.HTML
	Rows      capped[tableRow]
	Hidden    int
	YarnScope bool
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

// packageUse is where the code refers to a dependency, and the release notes that were found for it. Both are
// facts, so they stay in the report when the steps are on the plan page.
type packageUse struct {
	Dir, Name, Version string
	Usage              []string
	Pointers           []adviceLink
}

// withUse adds a use. Several records can have the same version of a package, and it stands once.
func withUse(uses []packageUse, u packageUse) []packageUse {
	i := slices.IndexFunc(uses, func(o packageUse) bool { return o.Dir == u.Dir && o.Name == u.Name && o.Version == u.Version })
	if i < 0 {
		return append(uses, u)
	}
	uses[i].Usage, uses[i].Pointers = withNew(uses[i].Usage, u.Usage), withNew(uses[i].Pointers, u.Pointers)
	return uses
}

func withNew[T comparable](list, more []T) []T {
	list = slices.Clone(list)
	for _, x := range more {
		if !slices.Contains(list, x) {
			list = append(list, x)
		}
	}
	return list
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

// memberTables adds each project's selected copies and workspace member totals.
func memberTables(s *screen, scope string, projects []digest.ProjectHeader, scoped map[projectKey]bool) {
	for _, project := range projects {
		yarnScope := scoped[projectKey{project.Dir, project.Ecosystem}]
		if len(project.SelectedCopies) > 0 {
			s.Selected = append(s.Selected, selectedTable{project.Dir, project.Ecosystem, project.SelectedCopies, yarnScope})
		}
		if len(project.Members) == 0 {
			continue
		}
		table := memberTable{Dir: project.Dir, Ecosystem: project.Ecosystem, Note: digest.MemberScopeNote(scope), YarnScope: yarnScope}
		for _, member := range project.Members {
			table.Rows = append(table.Rows, memberRow{member.Dir, digest.MemberBandCell(member.Prod),
				digest.MemberBandCell(member.Dev), member.Exclusive})
		}
		s.Members = append(s.Members, table)
	}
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
	s.headers = map[projectKey]digest.ProjectHeader{}
	for _, p := range d.Header.Projects {
		s.headers[projectKey{p.Dir, p.Ecosystem}] = p
	}
	verdictLines(&s, sections.Verdict, f.PlanPage != nil && len(f.PlanPage.Steps) > 0)
	s.Conditions = conditions(f, d.Header, sections)
	scoped := yarnScoped(f)
	memberTables(&s, d.Header.Scope, d.Header.Projects, scoped)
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
	var uses []packageUse
	// Rule: rows and lines carry the records' own IDs from the digest's writers; the rendered
	// cells are shown, never parsed back to find a record.
	for _, p := range sections.Projects {
		onPage := f.PlanPage.Has(p.Dir, p.Ecosystem)
		heading, _, _ := strings.Cut(p.Table, "\n")
		project := actionProject{Heading: inline(strings.TrimPrefix(heading, "## ")), YarnScope: scoped[projectKey{p.Dir, p.Ecosystem}]}
		var rows []tableRow
		for _, sr := range p.Rows {
			key := p.Dir + "\x00" + sr.ID
			r := byID[key]
			row := tableRow{ID: digest.CodeText(sr.ID), Anchor: shortAnchor("d-", key), Scope: r.Scope, Class: plain(sr.Cells[8]),
				Entry: inline(sr.Entry), Kind: r.Kind, Name: r.Name, Dir: r.Project.Dir, Ecosystem: r.Project.Ecosystem, Flags: plain(sr.Cells[15])}
			for _, c := range sr.Cells {
				row.Cells = append(row.Cells, plain(c))
			}
			rowDetail(&row, r, cleared[key], d.Mismatch)
			if onPage {
				if len(row.Usage)+len(row.Pointers) > 0 {
					uses = withUse(uses, packageUse{Dir: row.Dir, Name: row.Name, Version: r.Installed, Usage: row.Usage, Pointers: row.Pointers})
				}
				continue
			}
			for _, cause := range r.Residual {
				row.Leaves = append(row.Leaves, lineLink{ID: digest.CodeText(cause.ID), Anchor: shortAnchor("l-", p.Dir+"\x00"+cause.ID)})
			}
			if r.Leaves != nil {
				for _, g := range r.Leaves.Groups {
					row.Leaves = append(row.Leaves, lineLink{ID: digest.CodeText(g), Anchor: shortAnchor("l-", p.Dir+"\x00"+g)})
				}
			}
			rows = append(rows, row)
		}
		if onPage {
			continue
		}
		project.Rows = capList(rows)
		s.HasActions = s.HasActions || len(rows) > 0
		for i := range project.Rows.Rest {
			project.Rows.Rest[i].More = true
		}
		s.Projects = append(s.Projects, project)
	}
	s.Uses = capList(uses)
	var rows []leftRow
	for _, l := range sections.Left {
		key := l.Dir + "\x00" + l.ID
		row := leftRow{ID: digest.CodeText(l.ID), Anchor: shortAnchor("l-", key), Kind: lineKind(d.Records, l.Dir, l.ID)}
		row.Count, _ = strconv.Atoi(l.Cells[3])
		for _, c := range l.Cells {
			row.Cells = append(row.Cells, plain(c))
		}
		// Rule: a line whose copies the placement does not hold falls back to the record's list,
		// never a count over an empty list.
		if d.Mismatch || len(left[key]) != row.Count {
			row.Fallback = lineFallback(d.Records, l.Dir, l.ID)
		} else {
			var lines []copyLine
			for _, c := range left[key] {
				var m markup
				m.text(c.Name + " " + c.Version + " · " + installPath(c.Location))
				writeSelectionLabel(&m, c.Selection)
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
	s.outcomes = sections.Outcomes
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

// verdictLines splits the digest's verdict into its sentences and its table. onPage says that the plan page
// has steps: the two lines about the rows of the digest then stay in the digest.
func verdictLines(s *screen, verdict string, onPage bool) {
	for _, line := range strings.Split(verdict, "\n") {
		switch {
		case onPage && (strings.HasPrefix(line, "Planned: ") || strings.HasPrefix(line, "Decision set: ")):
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
			s.Verdict = append(s.Verdict, outcome(line))
		}
	}
}

// conditions turns the digest's run-condition bullets into terms and texts, without each
// project's release-age sentence, which the release-age block of the same section states, and
// marks those that limit trust.
func conditions(f model.Findings, h digest.Header, sections digest.Sections) []condition {
	var out []condition
	for _, c := range sections.Items {
		// Rule: the project's release-age sentence is left to the release-age block of the same
		// section; the term and text come from the digest's structured conditions.
		limits := c.Term == "Advisory sources" && sourcesLimitTrust(h) || c.Term == digest.PublisherTerm && !h.Publisher.Complete || c.Project >= 0 && projectLimitsTrust(h.Projects[c.Project]) ||
			c.Project < 0 && limitsTrust(c.Term, c.Plain)
		term, text := c.Term, c.Plain
		if c.Project >= 0 {
			p := h.Projects[c.Project]
			if p.Dir == "." {
				term = strings.Replace(term, "Project `.`", "Project root", 1)
			}
			text = projectCondition(p, text)
		}
		out = append(out, condition{Term: inline(term), Text: inline(text), Limits: limits})
	}
	if f.AdvisoryDetails == "offline" {
		out = append(out, condition{Term: "Advisory detail", Text: "not fetched (offline).", Limits: true})
	}
	if sections.OverCap {
		out = append(out, condition{Term: "Digest", Text: inline("over its 32 KB cap after every overflow rule; `raw/run.json` records `over_cap`."), Limits: true})
	}
	return out
}

// Only expand known digest clauses. Keep the original text for unfamiliar evidence.
func projectCondition(p digest.ProjectHeader, text string) string {
	switch p.Reason {
	case "not_requested":
		if p.Tool == "" && p.Lockfile == "" && p.Runtime.State == "" {
			return "This project was outside the requested scope."
		}
	case "unsupported: ecosystem":
		text = strings.Replace(text, "; copies not computed (unsupported: ecosystem).", ". Audit can report package versions for this ecosystem, but cannot count individual installations or predict how many a change would clear.", 1)
	}
	if p.Runtime.State != "" {
		before, runtime, ok := strings.Cut(text, " Runtime: ")
		if ok {
			for id, label := range map[string]string{"python": "Python", "node": "Node.js", "php": "PHP"} {
				if tail, found := strings.CutPrefix(runtime, "`"+id+"` not bound by the project"); found {
					tail = strings.Replace(tail, "; images declare ", ". Declared container images include ", 1)
					tail = strings.Replace(tail, "; targets assume ", ". Recommendations assume "+label+" ", 1)
					return before + " The project does not specify a " + label + " version" + tail + " Verify the deployed version before applying changes."
				}
			}
		}
	}
	return text
}

// Rule: a project's condition limits trust when its copies are not computed, partial or of
// unknown status, or candidate evaluation is off or limited.
func projectLimitsTrust(p digest.ProjectHeader) bool {
	return !p.CopiesComputed && p.Reason != "not_requested" || len(p.Partial) > 0 || p.Unknown > 0 ||
		p.CopiesComputed && p.Candidates != "on"
}

// Rule: the usage scan limits trust when incomplete, vendored contents when not inspected and
// the limits line when a limit was hit.
func limitsTrust(term, text string) bool {
	switch term {
	case "Usage scan":
		return !strings.HasPrefix(text, "complete")
	case "Vendored contents":
		return strings.HasPrefix(text, "not inspected")
	case "Limits":
		return text != "none."
	}
	return false
}

// answeredStatus lists the source statuses that are answers: the lookup returned a record, a
// cached record, a definite "not found", did not apply, or had no advisory to look up.
var answeredStatus = map[string]bool{"fetched": true, "cached": true, "not_applicable": true, "unavailable (not_found)": true,
	"none to look up: no advisories found": true}

// Rule: the advisory sources limit trust when none was selected or any lookup of any source
// ended in another status: skipped, failed, not fetched, unavailable or no captured lookups.
func sourcesLimitTrust(h digest.Header) bool {
	if len(h.SourceStates) == 0 {
		return true
	}
	for _, s := range h.SourceStates {
		for _, status := range s.Statuses {
			if !answeredStatus[strings.TrimSpace(status)] {
				return true
			}
		}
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
		m.text(". Per-copy lines withheld: the stored records differ from this build's placement; ").code("audit query dep " + digest.CodeText(r.ID))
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
		writeSelectionLabel(&m, c.Selection)
		lines = append(lines, copyLine{ID: c.ID, Text: m.html()})
	}
	row.Cleared = capList(lines)
}

// replayHint follows the query in a fallback line: audit query refuses a bundle whose records
// disagree with the placement until it is replayed.
func writeSelectionLabel(m *markup, selection *digest.SelectedCopy) {
	if selection == nil {
		return
	}
	m.text(" · " + selection.Disposition)
	if len(selection.OtherMembers) > 0 {
		m.text(" · also reached by ")
		for i, member := range selection.OtherMembers {
			if i > 0 {
				m.text(", ")
			}
			m.code(member)
		}
	}
}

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
	m.text(". Per-copy lines withheld: the stored records differ from this build's placement; ").code("audit query dep " + digest.CodeText(query))
	replayHint(&m)
	return m.html()
}

// Mismatched reports whether the in-memory build disagrees with the stored records on what the
// first screen shows from the placement: each row's cleared and left copies, and each Left open
// line's ID with its copies.
func Mismatched(stored, built []digest.Record) bool {
	return !slices.Equal(placementKeys(stored), placementKeys(built))
}

// placementKeys lists, in a fixed order, each row's clears and leaves and each Left open line
// with its copy count and capped copy list.
func placementKeys(records []digest.Record) []string {
	refs := func(list []string, more int) string { return strings.Join(list, ",") + "+" + strconv.Itoa(more) }
	var keys []string
	for _, r := range records {
		dir := r.Project.Dir + "\x00"
		if r.Order != nil {
			k := dir + "row " + r.ID
			if c := r.Clears; c != nil {
				k += " clears " + strconv.Itoa(c.Copies) + " " + refs(c.Refs, c.More)
			}
			if l := r.Leaves; l != nil {
				k += " leaves " + strconv.Itoa(l.Copies) + " " + refs(l.Refs, l.More)
			}
			keys = append(keys, k)
		}
		for _, cause := range r.Residual {
			keys = append(keys, dir+"line "+cause.ID+" "+strconv.Itoa(cause.Copies)+" "+refs(cause.Refs, cause.More))
		}
		if r.Kind == digest.KindResidual && r.Group != nil {
			keys = append(keys, dir+"line "+r.ID+" "+strconv.Itoa(r.Affected.Copies)+" "+refs(r.Group.Refs, r.Group.More))
		}
	}
	slices.Sort(keys)
	return keys
}
