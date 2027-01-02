package digest

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// DigestLimit is the hard cap of digest.md in bytes.
const DigestLimit = 32 * 1024

// codeText makes text safe inside a code span: a backtick becomes ', and control characters,
// line breaks and other invisible runes become spaces. No HTML entity is produced.
func codeText(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '`':
			b.WriteByte('\'')
		case unicode.IsControl(r) || unicode.In(r, unicode.Zl, unicode.Zp, unicode.Cf) || r == 0x2028 || r == 0x2029:
			b.WriteByte(' ')
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// span writes a code span.
func span(s string) string { return "`" + codeText(s) + "`" }

// cell writes a code span for a table cell, where a pipe would end the cell.
func cell(s string) string { return strings.ReplaceAll(span(s), "|", "\\|") }

// collapse records which overflow rules apply. devCommands is summary.md's own rule and never
// applies to digest.md.
type collapse struct {
	devNone, devNoCommand, setLines, devLeft, devNotes bool
	devCommands, support                               bool
	publisher                                          bool
}

// view is the records of one project, indexed for rendering.
type view struct {
	header ProjectHeader
	// onPage is set when the steps of the project stand on the plan's page, so this digest has no plan for it.
	onPage       bool
	rows         []Record
	runtimeOrder map[string]int
	runtime      *Record
	packages     map[string]Record
	groups       []Record
}

// Render writes digest.md from the header and the records, applying the overflow rules in
// their order until the file fits. overCap is set when it still exceeds the cap.
func Render(h Header, records []Record) (data []byte, overCap bool) {
	s := settle(h, records)
	return s.data, len(s.data) > DigestLimit
}

// settled is digest.md as Render writes it: the views, how far they are collapsed and the file.
type settled struct {
	views []view
	c     collapse
	data  []byte
}

// settle applies the overflow rules in their order until the file fits or every rule applies.
func settle(h Header, records []Record) settled {
	views := buildViews(h, records)
	var c collapse
	data := render(h, views, c, nil)
	steps := []func(*collapse){
		func(c *collapse) { c.support = true },
		func(c *collapse) { c.publisher = true },
		func(c *collapse) { c.devNone = true }, func(c *collapse) { c.devNoCommand = true },
		func(c *collapse) { c.setLines = true }, func(c *collapse) { c.devLeft = true },
		func(c *collapse) { c.devNotes = true },
	}
	for _, step := range steps {
		if len(data) <= DigestLimit {
			break
		}
		step(&c)
		data = render(h, views, c, notShown(h, views, c))
	}
	return settled{views: views, c: c, data: data}
}

func buildViews(h Header, records []Record) []view {
	var views []view
	for _, ph := range h.Projects {
		if ph.State == stateNoCopies {
			continue
		}
		v := view{header: ph, onPage: h.Page.Has(ph.Dir, ph.Ecosystem), runtimeOrder: map[string]int{}, packages: map[string]Record{}}
		for _, r := range records {
			if r.Project.Dir != ph.Dir || r.Project.Ecosystem != ph.Ecosystem {
				continue
			}
			switch r.Kind {
			case KindPackage:
				v.packages[r.ID] = r
			case KindResidual:
				v.groups = append(v.groups, r)
			default:
				v.rows = append(v.rows, r)
				if r.Order != nil {
					v.runtimeOrder[r.ID] = *r.Order
				}
			}
		}
		for i := range v.rows {
			if v.rows[i].Kind == KindRuntime {
				v.runtime = &v.rows[i]
			}
		}
		views = append(views, v)
	}
	return views
}

// ownPlan are the views of the projects that the digest has the plan of.
func ownPlan(views []view) []view {
	return slices.DeleteFunc(slices.Clone(views), func(v view) bool { return v.onPage })
}

// hasOwnPlan reports whether the digest speaks of a plan of its own. Without a project on the page it always does.
func hasOwnPlan(h Header, views []view) bool {
	return len(h.onPage()) == 0 || len(ownPlan(views)) > 0
}

func render(h Header, views []view, c collapse, applied []string) []byte {
	var b strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }
	audit := span(h.AuditVersion)
	if h.Revision != "" {
		audit += " (" + span(h.Revision) + ")"
	}
	unit := ""
	if h.countsAdvisories() {
		unit = ", except where the text counts advisories and package versions"
	}
	w("# Dependency audit digest\n\n")
	w("%s · generated %s · audit %s · evaluator %s\n", span(FormatID), span(h.GeneratedAt), audit, span(h.Evaluator))
	if h.onlyNotBuilt {
		w("Unit: advisory and package version. Audit does not count installed copies for %s yet.\n", andList(h.notBuilt))
	} else {
		w("Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it%s.\n", unit)
		if hasOwnPlan(h, views) {
			w("%s\n", orderLine())
		}
	}
	w("Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.\n\n")
	writeVerdict(&b, h, views)
	writeChecks(&b, h, views)
	writeConditions(&b, h, views)
	writeMemberTables(&b, h, -1)
	writeSelectionCopies(&b, h, 24)
	writeSupport(&b, h, c)
	writeNeeds(&b, h.Needs, c.support)
	for _, v := range ownPlan(views) {
		writeActionTable(&b, v, c)
		writeCommands(&b, v, c)
	}
	writeSets(&b, views, c)
	writeLeftOpen(&b, h, views, c)
	h.Publisher.write(&b, c.publisher)
	w("## Not shown\n\n")
	if len(applied) == 0 {
		w("- Nothing collapsed by the overflow rules.\n")
	}
	for _, line := range applied {
		w("- %s\n", line)
	}
	return []byte(b.String())
}

// orderLine names the canonical order and what holds only in it.
func orderLine() string {
	return "Order: canonical (" + strings.Join(ClassOrder, ", ") +
		"). `Clears` and `Open` hold only in this order; `Alone` holds in any order; `Leaves` is what stays open after every row."
}

func writeVerdict(b *strings.Builder, h Header, views []view) {
	b.WriteString("## Verdict\n\n")
	writeCounts(b, h, views, Outcome.Text)
	writePlanned(b, h, views)
	b.WriteString(h.Publisher.Verdict + "\n\n")
	writeSeverities(b, h, views)
}

// maxChecks bounds the lines of the section that writeChecks writes.
const maxChecks = 5

// writeChecks writes the warnings of the rows of the projects on the plan's page. The page does not have them,
// and these projects have no table here that would say them.
func writeChecks(b *strings.Builder, h Header, views []view) {
	var lines []string
	for _, v := range views {
		if !v.onPage {
			continue
		}
		for _, r := range v.warned() {
			text := sentences(installScriptText(r), undatedText(r))
			if text == "" {
				continue
			}
			subject := subjectCell(r)
			if len(h.Projects) > 1 {
				subject += ", " + projectNames([]ProjectHeader{v.header})
			}
			lines = append(lines, "- "+subject+": "+text)
		}
	}
	if len(lines) == 0 {
		return
	}
	if extra := len(lines) - maxChecks; extra > 0 {
		// The command has to print every kind that warned gives. Without --kind it leaves out the packages of a set.
		kinds := strings.Join([]string{KindDependency, KindPackage, KindRuntime, KindSet}, ",")
		lines = append(lines[:maxChecks], fmt.Sprintf("- and %d more: `audit query deps --kind %s --bundle <this folder>`", extra, kinds))
	}
	fmt.Fprintf(b, "## Check before you follow the page\n\n%s\n\n", strings.Join(lines, "\n"))
}

// warned are the rows with each set in the form of its packages that have a warning, because a set is no name that a reader of
// the page knows. A set stays when none of its packages has the warning.
func (v view) warned() []Record {
	var out []Record
	for _, r := range v.rows {
		var of []Record
		for _, id := range slices.Sorted(maps.Keys(v.packages)) {
			if p := v.packages[id]; r.Kind == KindSet && p.Package != nil && p.Package.SetID == r.ID && undatedText(p) != "" {
				p.Name = p.Package.Name
				of = append(of, p)
			}
		}
		if len(of) == 0 {
			of = append(of, r)
		}
		out = append(out, of...)
	}
	return out
}

// writeFound is the verdict for a reader of the findings alone: without the lines on the plan.
func writeFound(b *strings.Builder, h Header, views []view) {
	writeCounts(b, h, views, Outcome.Fact)
	b.WriteString(h.Publisher.Verdict + "\n\n")
	writeSeverities(b, h, views)
}

// writeCounts writes the selection, the outcomes and the number of affected copies.
func writeCounts(b *strings.Builder, h Header, views []view, text func(Outcome) string) {
	w := func(format string, args ...any) { fmt.Fprintf(b, format, args...) }
	for _, p := range h.Projects {
		if p.Selection != nil && p.Selection.Counts != nil {
			selected, scopes, _ := p.decisionCounts()
			w("Selection for %s (%s): **%s** (%s). Whole project: **%s** (%s), %d outside selection.\n",
				span(p.Dir), codeText(p.Ecosystem), quantity(selected, "affected copy"), ScopeSplit(h.Scope, scopes), quantity(p.Affected, "affected copy"), ScopeSplit(h.Scope, p.ByScope), p.Selection.Outside)
		}
	}
	// Rule: the sentences and the table of copy counts are written only when copies were counted,
	// and only for the requested scope, so a zero there is always a count.
	writeOutcomes(b, outcomes(h, views), true, text)
	total, scopes, _ := copyCounts(views)
	split := ScopeSplit(h.Scope, scopes)
	if clauses := h.notComputed(); clauses != "" && total > 0 {
		w("%s in computed projects (%s); %s.\n", quantity(total, "affected copy"), split, clauses)
	} else if total > 0 {
		w("%s in %s: %s.\n", quantity(total, "affected copy"), quantity(len(views), "project"), split)
	}
}

// copyCounts sums the affected copies of the projects, by scope and by scope and band.
func copyCounts(views []view) (total int, scopes map[string]int, table map[string]map[string]int) {
	scopes, table = map[string]int{}, map[string]map[string]int{}
	for _, v := range views {
		affected, byScope, byBand := v.header.decisionCounts()
		total += affected
		for scope, n := range byScope {
			scopes[scope] += n
		}
		for scope, bands := range byBand {
			if table[scope] == nil {
				table[scope] = map[string]int{}
			}
			for band, n := range bands {
				table[scope][band] += n
			}
		}
	}
	return total, scopes, table
}

// writePlanned writes what the rows of the plan clear and leave, where the steps are, and the rows that
// need a decision.
func writePlanned(b *strings.Builder, h Header, views []view) {
	w := func(format string, args ...any) { fmt.Fprintf(b, format, args...) }
	total, _, _ := copyCounts(views)
	planned, rows, likely, lines := 0, 0, 0, 0
	for _, v := range views {
		for _, r := range v.rows {
			if r.Clears != nil && r.Clears.Copies > 0 {
				planned += r.Clears.Copies
				rows++
			}
			if r.CodeChange != nil && r.CodeChange.Hint == hintLikely {
				likely++
			}
			lines += len(r.Residual)
		}
		lines += len(v.groups)
	}
	if total > 0 {
		w("Planned: %d cleared by %s. Left: %d in %s. Code change likely: %s.\n", planned, quantity(rows, "row"),
			total-planned, quantity(lines, "line"), quantity(likely, "row"))
	}
	steps, decision := planSentence(h), decisionSet(views)
	if steps != "" {
		w("%s\n", steps)
	}
	if decision != "" {
		w("%s\n", decision)
	}
	if steps != "" || decision != "" {
		w("\n")
	}
}

// decisionSet names the rows and groups of the digest's own plan whose records a reader has to open.
func decisionSet(views []view) string {
	var decision, groups []string
	own, hasRows := ownPlan(views), false
	for _, v := range own {
		var numbers []string
		hasRows = hasRows || len(v.rows) > 0
		for _, r := range v.rows {
			if InDecisionSet(r, v.runtimeOrder, v.runtime) && r.Order != nil {
				numbers = append(numbers, strconv.Itoa(*r.Order))
			}
		}
		for _, g := range v.groups {
			if InDecisionSet(g, v.runtimeOrder, v.runtime) {
				groups = append(groups, span(g.ID))
			}
		}
		if len(numbers) > 0 {
			if len(views) > 1 {
				decision = append(decision, span(v.header.Dir)+" "+strings.Join(numbers, ", "))
			} else {
				decision = append(decision, strings.Join(numbers, ", "))
			}
		}
	}
	var clauses []string
	if len(decision) > 0 {
		clauses = append(clauses, "rows "+strings.Join(decision, "; "))
	}
	if len(groups) > 0 {
		clauses = append(clauses, "left-open groups "+strings.Join(groups, ", "))
	}
	if len(clauses) > 0 {
		return "Decision set: " + strings.Join(clauses, "; ") + ". Open their records; every other row is complete here."
	}
	if total, _, _ := copyCounts(own); total > 0 || hasRows {
		return "Decision set: none."
	}
	return ""
}

// writeSeverities writes the table of the affected copies by scope and severity.
func writeSeverities(b *strings.Builder, h Header, views []view) {
	w := func(format string, args ...any) { fmt.Fprintf(b, format, args...) }
	total, scopes, table := copyCounts(views)
	if total == 0 {
		return
	}
	unknownBand := false
	for _, bands := range table {
		unknownBand = unknownBand || bands["unknown"] > 0
	}
	header := "| Scope | Critical | High | Moderate | Low |"
	align := "| --- | ---: | ---: | ---: | ---: |"
	if unknownBand {
		header += " Unknown |"
		align += " ---: |"
	}
	w("%s Total |\n%s ---: |\n", header, align)
	for _, scope := range []string{"prod", "dev", "unknown"} {
		if !scopeRequested(h.Scope, scope, scopes[scope]) {
			continue
		}
		bands := table[scope]
		w("| %s | %d | %d | %d | %d |", scope, bands["critical"], bands["high"], bands["moderate"], bands["low"])
		if unknownBand {
			w(" %d |", bands["unknown"])
		}
		w(" %d |\n", scopes[scope])
	}
	w("\n")
}

// pluralWas is n with the singular or plural phrase.
func pluralWas(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

func quantity(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	if strings.HasSuffix(noun, "y") {
		return strconv.Itoa(n) + " " + strings.TrimSuffix(noun, "y") + "ies"
	}
	return strconv.Itoa(n) + " " + noun + "s"
}

// Condition is one run condition as digest.md writes it: "- " + Term + Sep + Text. Fact is
// for report.html, which states release age apart: the text without the project's release-age
// sentence and without what speaks of the plan. A condition of the plan alone has none.
type Condition struct {
	Term, Sep, Text, Fact string
	// Project is the index of the project line's header in Header.Projects, else -1.
	Project int
}

// conditions lists the run conditions in digest.md's order.
func conditions(h Header, views []view) []Condition {
	scope := span(h.Scope) + "."
	if h.TargetRevision != "" {
		scope += " Target revision " + span(shortRevision(h.TargetRevision)) + "."
	}
	out := []Condition{{Term: "Scope", Sep: " ", Text: scope, Fact: scope, Project: -1}}
	for i := range h.Projects {
		out = append(out, conditionOf(h.Projects[i], i))
	}
	for _, n := range h.Notes {
		c := Condition{Term: n.Term, Sep: ", ", Project: -1}
		project := span(n.Dir) + " (" + codeText(n.Ecosystem) + "): "
		c.Text = project + n.Text
		if n.Fact != "" {
			c.Fact = project + n.Fact
		}
		out = append(out, c)
	}
	sources := "none selected."
	if len(h.Sources) > 0 {
		sources = strings.Join(h.Sources, ", ") + "."
	}
	vendored := "not inspected (`--inspect-artifacts` off)."
	if h.Inspect {
		vendored = "inspected, " + quantity(h.Archives, "archive") + " (`--inspect-artifacts`)."
	}
	if notInspected := "Audit does not inspect the archives of " + andList(h.notBuilt) + " packages yet"; h.onlyNotBuilt {
		vendored = "not inspected; " + notInspected + "."
	} else if len(h.notBuilt) > 0 {
		vendored += " " + notInspected + ", with or without it."
	}
	limits := "none."
	if len(h.Limits) > 0 {
		var items []string
		for _, l := range h.Limits {
			items = append(items, span(l))
		}
		limits = strings.Join(items, "; ") + "."
	}
	otherUnits := "Other units, not used below"
	if h.countsAdvisories() {
		otherUnits = "Other units"
	}
	units := quantity(h.Records, "affected package version") + "; " + quantity(h.Advisories, "advisory") + "; " +
		quantity(h.AdvisorySets, "advisory ID set") + "; " + quantity(h.Occurrences, "occurrence") + "."
	if h.incomplete() {
		if h.Records == 0 && h.Advisories == 0 {
			units = "none counted; not every project was audited."
		} else {
			units += " Not every project was audited."
		}
	}
	for _, c := range []Condition{{Term: "Advisory sources", Text: sources}, {Term: PublisherTerm, Text: h.Publisher.Condition}, {Term: "Usage scan", Text: usageConditions(views) + "."},
		{Term: "Vendored contents", Text: vendored}, {Term: "Limits", Text: limits}, {Term: "Names behind the limits", Text: h.limitNames()}, {Term: otherUnits, Text: units}} {
		if c.Text == "" {
			continue
		}
		c.Sep, c.Fact, c.Project = ": ", c.Text, -1
		out = append(out, c)
	}
	return out
}

// conditionOf is the run condition of the project at index i of the header.
func conditionOf(p ProjectHeader, i int) Condition {
	head := "tool " + span(p.Tool)
	if p.Lockfile != "" {
		head += ", lockfile " + span(p.Lockfile)
		if p.LockDigest != "" {
			head += " " + span(p.LockDigest)
		}
	}
	if p.Source != "" {
		head += ", " + p.Source
	}
	var text, fact strings.Builder
	both := func(s string) {
		text.WriteString(s)
		fact.WriteString(s)
	}
	both(head)
	switch {
	case p.State == stateNoCopies && p.Reason == "unsupported: ecosystem":
		text.WriteString("; copies not computed (" + p.noCopies() + ").")
		fact.WriteString(". Audit can report package versions for this ecosystem, but cannot count individual installations.")
	case p.State == stateNoCopies:
		both("; copies not computed (" + p.noCopies() + ").")
	default:
		both(". Candidate evaluation: " + p.Candidates + ".")
		if len(p.Partial) > 0 {
			both(" Copies: partial (" + codeText(strings.Join(p.Partial, ", ")) + ").")
		}
		if p.Unknown > 0 {
			both(" Copies of unknown status: " + strconv.Itoa(p.Unknown) + ".")
		}
		if p.Commands != "" {
			text.WriteString(" Commands: " + p.Commands + ".")
			fact.WriteString(" Yarn line: " + p.YarnLine + ".")
		}
	}
	if p.ReleaseAge != "" {
		text.WriteString(" " + p.ReleaseAge)
	}
	text.WriteString(p.Runtime.text())
	fact.WriteString(p.Runtime.fact())
	if p.State != stateNoCopies && p.Dropped > 0 {
		text.WriteString(" Dropped contradicting steps: " + strconv.Itoa(p.Dropped) + ".")
	}
	if p.State != stateNoCopies && p.Withheld > 0 {
		text.WriteString(" Commands withheld because they would change a copy an earlier row moves: " + strconv.Itoa(p.Withheld) + ".")
	}
	if p.Selection != nil {
		both(" Selection: " + strings.Join(spans(p.Selection.Members), ", ") +
			". Closure: " + strings.Join(spans(p.Selection.Closure), ", ") + ".")
	}
	if p.MemberReason != "" {
		both(" Member attribution unavailable: " + span(p.MemberReason) + ".")
	}
	if p.Way != "" && p.outcome.status == "audited" {
		both(" A package from a repository that Audit does not read can be missing. " + p.Way)
	}
	return Condition{Term: "Project " + span(p.Dir) + " (" + codeText(p.Ecosystem) + ")", Sep: ": ",
		Text: text.String(), Fact: fact.String(), Project: i}
}

// limitNames says where the reader finds the packages and files that the limits of projects with an inventory
// count. It is "" when the run conditions show no limit of such a project.
func (h Header) limitNames() string {
	var places, texts []string
	vulnerable := false
	for _, p := range h.Projects {
		if !slices.ContainsFunc(h.Limits, func(l string) bool { return strings.HasPrefix(l, p.Dir+" ("+p.Ecosystem+"): ") }) {
			continue
		}
		vulnerable = vulnerable || ofInventory(p.Ecosystem) && len(p.outcome.versions) > 0
		if p.limitNames != "" {
			places = append(places, span(p.limitNames))
		}
	}
	if extra := len(places) - maxOutcomeProjects; extra > 0 {
		places = append(places[:maxOutcomeProjects], quantity(extra, "more file"))
	}
	if len(places) > 0 {
		texts = append(texts, andList(places)+", in `limits[].subjects`.")
	}
	if vulnerable {
		texts = append(texts, "The packages behind the counts of fix targets are in `findings.json`.")
	}
	return strings.Join(texts, " ")
}

func writeConditions(b *strings.Builder, h Header, views []view) {
	b.WriteString("## Run conditions\n\n")
	for _, c := range conditions(h, views) {
		b.WriteString("- " + c.Term + c.Sep + c.Text + "\n")
	}
	b.WriteString("\n")
}

func shortRevision(r string) string {
	if len(r) > 8 {
		return r[:8]
	}
	return r
}

// hiddenRow reports whether the overflow rules collapse a row.
func hiddenRow(r Record, c collapse) bool {
	if r.Scope == "prod" || r.Action == nil || r.Kind != KindDependency {
		return false
	}
	if len(r.Action.Commands) > 0 {
		return c.devCommands
	}
	switch r.Action.Class {
	case ClassNone:
		return c.devNone
	case ClassRefresh, ClassOverride:
		return c.devNoCommand
	}
	return false
}

// orderOf maps each table row's ID to its position.
func orderOf(v view) map[string]int {
	out := map[string]int{}
	for _, r := range v.rows {
		if r.Order != nil {
			out[r.ID] = *r.Order
		}
	}
	return out
}

// writeActionTable writes a project's heading and action table.
func writeActionTable(b *strings.Builder, v view, c collapse) {
	var rows []Record
	for _, r := range v.rows {
		if !hiddenRow(r, c) {
			rows = append(rows, r)
		}
	}
	writeTable(b, v, rows)
}

// writeTable writes a project's heading and the action table of the rows given.
func writeTable(b *strings.Builder, v view, rows []Record) {
	w := func(format string, args ...any) { fmt.Fprintf(b, format, args...) }
	w("## Actions in order: %s (%s, %s)\n\n", span(v.header.Dir), codeText(v.header.Ecosystem), span(v.header.Manifest))
	w("| # | ID | Subject | Declared | Installed | Scope | Used | Affected C/H/M/L/U | Action | Target | Alone | Clears | Leaves | Open | Runtime | Flags |\n")
	w("| ---: | --- | --- | --- | --- | --- | --- | --- | --- | --- | ---: | ---: | ---: | ---: | --- | --- |\n")
	order := orderOf(v)
	for _, r := range rows {
		w("| %s |\n", strings.Join(rowCells(r, v, order), " | "))
	}
}

// rowCells are a row's sixteen action-table cells as digest.md writes them.
func rowCells(r Record, v view, order map[string]int) []string {
	return []string{strconv.Itoa(deref(r.Order)), cell(r.ID), subjectCell(r), dashCell(r.Declared), dashCell(r.Installed), r.Scope, usedCell(r),
		bandCell(r.Affected.ByBand), actionClass(r), dashCell(actionTarget(r)), strconv.Itoa(deref(r.StandaloneClears)),
		clearsCell(r, order), strconv.Itoa(leavesCount(r)), strconv.Itoa(deref(r.OpenAfter)), runtimeCell(r, v), flagsCell(r, v)}
}

// writeCommands writes a project's Commands and notes.
func writeCommands(b *strings.Builder, v view, c collapse) {
	w := func(format string, args ...any) { fmt.Fprintf(b, format, args...) }
	order := orderOf(v)
	w("\n### Commands and notes\n\n")
	for _, r := range v.rows {
		if hiddenRow(r, c) {
			continue
		}
		w("%d. %s: %s\n", deref(r.Order), span(r.ID), entryText(r, v, order, c.devNotes && r.Scope != "prod"))
	}
	w("\n")
}

func deref(n *int) int {
	if n == nil {
		return 0
	}
	return *n
}

func subjectCell(r Record) string {
	switch r.Kind {
	case KindSet:
		return r.ID[strings.LastIndexByte(r.ID, ':')+1:] + " set"
	case KindRuntime:
		if r.Runtime != nil {
			return cell(r.Runtime.Name)
		}
	}
	return cell(r.Name)
}

func dashCell(s string) string {
	if s == "" {
		return "`-`"
	}
	return cell(s)
}

func usedCell(r Record) string {
	if r.Usage == nil {
		return "n/a"
	}
	switch r.Usage.Status {
	case "not-found":
		return "no"
	case "inconclusive":
		return "?"
	case "referenced":
		for _, surface := range []string{"code", "scripts", "ci", "config", "markup", "other"} {
			if _, ok := r.Usage.Surfaces[surface]; ok {
				return strings.TrimSuffix(surface, "s")
			}
		}
	}
	return "n/a"
}

func bandCell(bands map[string]int) string {
	var parts []string
	for _, band := range Bands {
		parts = append(parts, strconv.Itoa(bands[band]))
	}
	return strings.Join(parts, "/")
}

func actionClass(r Record) string {
	if r.Action == nil {
		return "-"
	}
	return r.Action.Class
}

func actionTarget(r Record) string {
	if r.Action == nil {
		return ""
	}
	return r.Action.Target
}

func clearsCell(r Record, orderOf map[string]int) string {
	if r.Clears == nil {
		return "0"
	}
	if r.Clears.Copies == 0 && r.Clears.Via != "" {
		if n, ok := orderOf[r.Clears.Via]; ok {
			return "in #" + strconv.Itoa(n)
		}
	}
	return CountText(r.Clears)
}

func leavesCount(r Record) int {
	if r.Leaves == nil {
		return 0
	}
	return r.Leaves.Copies
}

func runtimeName(v view) string {
	if v.runtime != nil && v.runtime.Runtime != nil {
		return v.runtime.Runtime.Name
	}
	return "node"
}

func runtimeCell(r Record, v view) string {
	if r.Target == nil || len(r.Target.Runtime) == 0 {
		return "`-`"
	}
	name := runtimeName(v)
	if value, ok := r.Target.Runtime[name]; ok {
		return cell(name + " " + value)
	}
	return "`-`"
}

func flagsCell(r Record, v view) string {
	var out []string
	for _, f := range Flags(r, v.runtimeOrder) {
		out = append(out, span(f))
	}
	return strings.Join(out, " ")
}

// entryText is a row's Commands and notes entry: the commands or why there is none, then the
// notes a work item needs.
func entryText(r Record, v view, orderOf map[string]int, commandOnly bool) string {
	var parts []string
	a := r.Action
	whole := wholeCommands(r, v)
	switch {
	case a != nil && len(whole) > 0:
		var commands []string
		for _, command := range whole {
			commands = append(commands, span(command))
		}
		parts = append(parts, strings.Join(commands, ", then ")+".")
		if text := checksText(r, v); text != "" {
			parts = append(parts, text)
		}
	case a != nil && a.CommandReason == commandNoClass:
		parts = append(parts, "No package-manager command.")
	case a != nil:
		parts = append(parts, "No command ("+span(a.CommandReason)+").")
	}
	if a != nil && len(whole) == 0 && len(a.Edits) > 0 {
		more := ""
		if a.EditsMore > 0 {
			more = " and " + strconv.Itoa(a.EditsMore) + " more"
		}
		parts = append(parts, "Also edit "+strings.Join(spans(a.Edits), ", ")+more+".")
	}
	if r.Kind == KindSet && r.Set != nil && len(whole) == 0 {
		var names []string
		for _, id := range r.Set.Members {
			if p, ok := v.packages[id]; ok && p.Package != nil {
				names = append(names, span(p.Package.Name))
			}
		}
		line := "Packages: " + strings.Join(names, ", ")
		if r.Set.MembersMore > 0 {
			line += fmt.Sprintf(" and %d more in the record", r.Set.MembersMore)
		}
		parts = append(parts, line+".")
	}
	if r.Kind == KindSet && r.Set != nil {
		parts = append(parts, overrideTexts(r.Set.Members, v)...)
	}
	if r.Clears != nil && len(r.Clears.Unconfirmed) > 0 {
		parts = append(parts, doubtText(r.Clears))
	}
	if text := undatedText(r); text != "" {
		parts = append(parts, text)
	}
	if commandOnly {
		return strings.Join(parts, " ")
	}
	if len(r.OtherMembers) > 0 {
		parts = append(parts, "Also reaches members outside the selection: "+strings.Join(spans(r.OtherMembers), ", ")+".")
	}
	parts = append(parts, usageText(r)...)
	if r.Clears != nil && r.Clears.Copies == 0 && r.Clears.Via != "" {
		if n, ok := orderOf[r.Clears.Via]; ok {
			// A row that also leaves copies says which of its copies the named row clears.
			copies := "Its copies"
			if r.Leaves != nil && r.Leaves.Copies > 0 {
				copies = "Its copies not left open"
			}
			parts = append(parts, fmt.Sprintf("%s are cleared by row %d (%s).", copies, n, span(r.Clears.Via)))
		}
	}
	if r.Kind == KindRuntime && r.Runtime != nil {
		rt := r.Runtime
		line := "Bind the runtime to " + span(actionTarget(r))
		if rt.RecommendedEOL != "" {
			line += " (supported until " + span(rt.RecommendedEOL) + ")"
		}
		if rt.RecommendedReason != "" {
			line += ", the target: " + span(rt.RecommendedReason)
		}
		parts = append(parts, line+".")
		if len(rt.Impact) == 0 {
			parts = append(parts, "No installed package's declared runtime range excludes it.")
		} else {
			var names []string
			for _, name := range rt.Impact {
				names = append(names, span(name))
			}
			parts = append(parts, fmt.Sprintf("Declared runtime ranges that exclude it: %s%s.", strings.Join(names, ", "), more(rt.ImpactMore)))
		}
	}
	if cc := r.CodeChange; cc != nil {
		switch cc.Hint {
		case hintLikely:
			line := "Code change likely: crosses a breaking boundary"
			if len(cc.Crosses) > 0 {
				line += " (lines " + strings.Join(spans(cc.Crosses), ", ") + ")"
			}
			parts = append(parts, line+"; "+likelyUsage(cc.Reasons)+".")
		case hintUnlikely:
			if !slices.Contains(cc.Reasons, "removal") {
				parts = append(parts, "Code change unlikely: within the installed line.")
			}
		default:
			parts = append(parts, "Code change unknown: "+strings.Join(cc.Reasons, ", ")+".")
		}
		for _, p := range cc.Pointers {
			if p.Kind == "releases" {
				parts = append(parts, "Releases: "+span(p.URL)+".")
			}
		}
		if len(cc.Pointers) == 1 {
			parts = append(parts, "Repository: "+span(cc.Pointers[0].URL)+".")
		}
	}
	if r.Leaves != nil && r.Leaves.Copies > 0 {
		parts = append(parts, fmt.Sprintf("Leaves %d (see Left open).", r.Leaves.Copies))
	}
	if len(r.Notes) > 0 {
		parts = append(parts, "Notes: "+strings.Join(spans(r.Notes), ", ")+".")
	}
	return strings.Join(parts, " ")
}

// overrideTexts says which packages of an override set the project declares itself: which of its own dependencies move,
// which declarations are written too, and which cannot be written. It also says why a package of the set has no command.
func overrideTexts(members []string, v view) []string {
	var own, raised, left, out []string
	for _, id := range members {
		p, ok := v.packages[id]
		if !ok || p.Package == nil || p.Action == nil {
			continue
		}
		for _, m := range p.Package.OwnMoves {
			own = append(own, span(p.Package.Name)+" from "+span(m.From)+" to "+span(m.To)+" ("+m.Change+")")
		}
		if n := p.Package.OwnMovesMore; n > 0 {
			own = append(own, fmt.Sprintf("%d more of %s", n, span(p.Package.Name)))
		}
		switch d := p.Action.Declaration; {
		case d == nil:
		case d.After != "":
			raised = append(raised, span(p.Package.Name)+" to "+span(d.After))
		default:
			left = append(left, span(p.Package.Name))
		}
	}
	if len(own) > 0 {
		out = append(out, "This also upgrades the project's own dependency: "+strings.Join(own, ", ")+".")
	}
	if len(raised) > 0 {
		out = append(out, "The project's own declaration is raised too, "+strings.Join(raised, ", ")+": the package manager refuses to force a version on copies that the declaration covers.")
	}
	if len(left) > 0 {
		out = append(out, "No command for "+strings.Join(left, ", ")+" ("+span(CommandDeclared)+"): the package manager refuses to force a version on copies that the project's own declaration covers, and Audit does not write that declaration. Change it by hand, so that it no longer covers the old version.")
	}
	return out
}

func spans(list []string) []string {
	out := make([]string, len(list))
	for i, s := range list {
		out[i] = span(s)
	}
	return out
}

func more(n int) string {
	if n == 0 {
		return ""
	}
	return fmt.Sprintf(" and %d more", n)
}

// commandedMembers are the package records of a set that have commands, in file order. The set record can name fewer.
func commandedMembers(r Record, v view) (members []Record) {
	for _, id := range slices.Sorted(maps.Keys(v.packages)) {
		if p := v.packages[id]; p.Package != nil && p.Package.SetID == r.ID && p.Action != nil && len(p.Action.Commands) > 0 {
			members = append(members, p)
		}
	}
	return members
}

// wholeCommands is a row's whole command sequence. A set record whose list was cut to fit
// its cap (commands_more) is reassembled from its member package records in file order: one
// update naming every member for a refresh or parent set, every member's pkg set and the
// closing lockfile command for an override set.
func wholeCommands(r Record, v view) []string {
	if r.Action == nil {
		return nil
	}
	if r.Kind != KindSet || r.Action.CommandsMore == 0 {
		return r.Action.Commands
	}
	members := commandedMembers(r, v)
	if len(members) == 0 {
		return r.Action.Commands
	}
	if strings.HasSuffix(r.ID, ":"+setOverride) {
		var out []string
		closing := ""
		for _, m := range members {
			commands, _ := splitCheck(m.Action.Commands)
			out = append(out, commands[:len(commands)-1]...)
			closing = commands[len(commands)-1]
		}
		if kept := r.Action.Commands; len(kept) > 0 {
			closing = kept[len(kept)-1]
		}
		return append(out, closing)
	}
	prefix := ""
	var names []string
	for _, m := range members {
		command := m.Action.Commands[0]
		if p, ok := strings.CutSuffix(command, " "+m.Package.Name); ok {
			prefix = p
			names = append(names, m.Package.Name)
		}
	}
	if prefix == "" {
		return r.Action.Commands
	}
	slices.Sort(names)
	return []string{prefix + " " + strings.Join(slices.Compact(names), " ")}
}
