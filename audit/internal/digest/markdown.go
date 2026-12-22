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
	devCommands                                        bool
}

// view is the records of one project, indexed for rendering.
type view struct {
	header       ProjectHeader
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

// settled is digest.md as Render writes it: the views, the overflow rules applied and the file.
type settled struct {
	views   []view
	c       collapse
	applied []string
	data    []byte
}

// settle applies the overflow rules in their order until the file fits or every rule applies.
func settle(h Header, records []Record) settled {
	views := buildViews(h, records)
	var c collapse
	data := render(h, views, c, nil)
	steps := []func(*collapse){
		func(c *collapse) { c.devNone = true }, func(c *collapse) { c.devNoCommand = true },
		func(c *collapse) { c.setLines = true }, func(c *collapse) { c.devLeft = true },
		func(c *collapse) { c.devNotes = true },
	}
	var applied []string
	for _, step := range steps {
		if len(data) <= DigestLimit {
			break
		}
		step(&c)
		applied = notShown(views, c)
		data = render(h, views, c, applied)
	}
	return settled{views: views, c: c, applied: applied, data: data}
}

func buildViews(h Header, records []Record) []view {
	var views []view
	for _, ph := range h.Projects {
		if ph.State == stateNoCopies {
			continue
		}
		v := view{header: ph, runtimeOrder: map[string]int{}, packages: map[string]Record{}}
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

func render(h Header, views []view, c collapse, applied []string) []byte {
	var b strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }
	audit := span(h.AuditVersion)
	if h.Revision != "" {
		audit += " (" + span(h.Revision) + ")"
	}
	w("# Dependency audit digest\n\n")
	w("%s · generated %s · audit %s · evaluator %s\n", span(FormatID), span(h.GeneratedAt), audit, span(h.Evaluator))
	w("Unit: **affected copy**, one installed instance of a package version that an advisory affects. Every count uses it.\n")
	w("%s\n", orderLine())
	w("Detail: `dependencies.jsonl`, one record per ID. Evidence: `audit query <subcommand> --bundle <this folder>`.\n\n")
	writeVerdict(&b, h, views)
	writeConditions(&b, h, views)
	writeMemberTables(&b, h, -1)
	writeSelectionCopies(&b, h, 24)
	for _, v := range views {
		writeActionTable(&b, v, c)
		writeCommands(&b, v, c)
	}
	writeSets(&b, views, c)
	writeLeftOpen(&b, views, c)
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
	w := func(format string, args ...any) { fmt.Fprintf(b, format, args...) }
	total, computed := 0, 0
	scopes := map[string]int{}
	table := map[string]map[string]int{}
	for _, v := range views {
		computed++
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
	w("## Verdict\n\n")
	for _, p := range h.Projects {
		if p.Selection != nil && p.Selection.Counts != nil {
			selected, scopes, _ := p.decisionCounts()
			w("Selection for %s (%s): **%s** (%d production, %d development). Whole project: **%s** (%d production, %d development), %d outside selection.\n",
				span(p.Dir), codeText(p.Ecosystem), quantity(selected, "affected copy"), scopes["prod"], scopes["dev"], quantity(p.Affected, "affected copy"), p.ByScope["prod"], p.ByScope["dev"], p.Selection.Outside)
		}
	}
	split := fmt.Sprintf("%d production, %d development", scopes["prod"], scopes["dev"])
	if scopes["unknown"] > 0 {
		split += fmt.Sprintf(", %d of unknown scope", scopes["unknown"])
	}
	if clauses := h.notComputed(); clauses != "" {
		w("%s in computed projects (%s); %s.\n", quantity(total, "affected copy"), split, clauses)
	} else {
		w("%s in %s: %s.\n", quantity(total, "affected copy"), quantity(computed, "project"), split)
	}
	planned, rows, likely, lines := 0, 0, 0, 0
	var decision []string
	var groups []string
	for _, v := range views {
		var numbers []string
		for _, r := range v.rows {
			if r.Clears != nil && r.Clears.Copies > 0 {
				planned += r.Clears.Copies
				rows++
			}
			if r.CodeChange != nil && r.CodeChange.Hint == hintLikely {
				likely++
			}
			lines += len(r.Residual)
			if InDecisionSet(r, v.runtimeOrder, v.runtime) && r.Order != nil {
				numbers = append(numbers, strconv.Itoa(*r.Order))
			}
		}
		lines += len(v.groups)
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
	w("Planned: %d cleared by %s. Left: %d in %s. Code change likely: %s.\n", planned, quantity(rows, "row"),
		total-planned, quantity(lines, "line"), quantity(likely, "row"))
	var clauses []string
	if len(decision) > 0 {
		clauses = append(clauses, "rows "+strings.Join(decision, "; "))
	}
	if len(groups) > 0 {
		clauses = append(clauses, "left-open groups "+strings.Join(groups, ", "))
	}
	if len(clauses) == 0 {
		w("Decision set: none.\n\n")
	} else {
		w("Decision set: %s. Open their records; every other row is complete here.\n\n", strings.Join(clauses, "; "))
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
		if scope == "unknown" && scopes["unknown"] == 0 {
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

// Condition is one run condition as digest.md writes it: "- " + Term + Sep + Text. Plain is the
// text without the project's release-age sentence, for a reader that states release age apart.
type Condition struct {
	Term, Sep, Text, Plain string
	// Project is the index of the project line's header in Header.Projects, else -1.
	Project int
}

// conditions lists the run conditions in digest.md's order.
func conditions(h Header, views []view) []Condition {
	scope := span(h.Scope) + "."
	if h.TargetRevision != "" {
		scope += " Target revision " + span(shortRevision(h.TargetRevision)) + "."
	}
	out := []Condition{{Term: "Scope", Sep: " ", Text: scope, Plain: scope, Project: -1}}
	for i, p := range h.Projects {
		head := "tool " + span(p.Tool)
		if p.Lockfile != "" {
			head += ", lockfile " + span(p.Lockfile)
			if p.LockDigest != "" {
				head += " " + span(p.LockDigest)
			}
		}
		var before, after string
		switch {
		case p.State == stateNoCopies:
			before = head + "; copies not computed (" + codeText(p.Reason) + ")."
			if p.Runtime != "" {
				after = " Runtime: " + p.Runtime
			}
		default:
			before = head + ". Candidate evaluation: " + p.Candidates + "."
			if len(p.Partial) > 0 {
				before += " Copies: partial (" + codeText(strings.Join(p.Partial, ", ")) + ")."
			}
			if p.Unknown > 0 {
				before += " Copies of unknown status: " + strconv.Itoa(p.Unknown) + "."
			}
			if p.Commands != "" {
				before += " Commands: " + p.Commands + "."
			}
			if p.Runtime != "" {
				after += " Runtime: " + p.Runtime
			}
			if p.Dropped > 0 {
				after += " Dropped contradicting steps: " + strconv.Itoa(p.Dropped) + "."
			}
			if p.Withheld > 0 {
				after += " Commands withheld because they would change a copy an earlier row moves: " + strconv.Itoa(p.Withheld) + "."
			}
		}
		if p.Selection != nil {
			after += " Selection: " + strings.Join(spans(p.Selection.Members), ", ") +
				". Closure: " + strings.Join(spans(p.Selection.Closure), ", ") + "."
		}

		if p.MemberReason != "" {
			after += " Member attribution unavailable: " + span(p.MemberReason) + "."
		}
		age := ""
		if p.ReleaseAge != "" {
			age = " " + p.ReleaseAge
		}
		out = append(out, Condition{Term: "Project " + span(p.Dir) + " (" + codeText(p.Ecosystem) + ")", Sep: ": ",
			Text: before + age + after, Plain: before + after, Project: i})
	}
	sources := "none selected."
	if len(h.Sources) > 0 {
		sources = strings.Join(h.Sources, ", ") + "."
	}
	vendored := "not inspected (`--inspect-artifacts` off)."
	if h.Inspect {
		vendored = "inspected, " + quantity(h.Archives, "archive") + " (`--inspect-artifacts`)."
	}
	limits := "none."
	if len(h.Limits) > 0 {
		var items []string
		for _, l := range h.Limits {
			items = append(items, span(l))
		}
		limits = strings.Join(items, "; ") + "."
	}
	units := quantity(h.Records, "affected package version") + "; " + quantity(h.Advisories, "advisory") + "; " +
		quantity(h.AdvisorySets, "advisory ID set") + "; " + quantity(h.Occurrences, "occurrence") + "."
	for _, c := range []Condition{{Term: "Advisory sources", Text: sources}, {Term: "Usage scan", Text: usageConditions(views) + "."},
		{Term: "Vendored contents", Text: vendored}, {Term: "Limits", Text: limits}, {Term: "Other units, not used below", Text: units}} {
		c.Sep, c.Plain, c.Project = ": ", c.Text, -1
		out = append(out, c)
	}
	return out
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
	return strconv.Itoa(r.Clears.Copies)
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
	gap := newCommandGap(r, v.packages)
	switch {
	case a != nil && len(whole) > 0:
		var commands []string
		for _, command := range whole {
			commands = append(commands, span(command))
		}
		parts = append(parts, strings.Join(commands, ", then ")+".")
		if gap != nil {
			parts = append(parts, gap.text(span))
		}
	case a != nil && a.CommandReason == commandNoClass:
		parts = append(parts, "No package-manager command.")
	case gap != nil:
		parts = append(parts, gap.text(span))
	case a != nil:
		parts = append(parts, "No command ("+span(a.CommandReason)+").")
	}
	if a != nil && len(whole) == 0 && len(a.Edits) > 0 {
		parts = append(parts, "Also edit "+strings.Join(spans(a.Edits), ", ")+".")
	}
	if r.Kind == KindSet && r.Set != nil && len(whole) == 0 && (gap == nil || gap.withheld()) {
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
		if rt.Fallback != "" {
			fallback := "Fallback " + span(rt.Fallback)
			if rt.FallbackEOL != "" {
				fallback += " (supported until " + span(rt.FallbackEOL) + ")"
			}
			parts = append(parts, fallback+", only for a recorded reason.")
		}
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

// CommandGap names the packages of a set row that have no command, by reason: those its printed
// commands leave out, or all of them when the set has no command and the reasons differ.
type CommandGap struct {
	// Packages is how many packages the row has, Without how many of them have no command.
	Packages, Without int
	// Reasons lists the packages without a command, sorted by reason and then by name.
	Reasons []CommandGapReason
	// none: the set itself has no command.
	none bool
	// replaces: each package's command replaces what the one before it wrote (pnpm overrides).
	replaces bool
}

// CommandGapReason is one command_reason and the packages that carry it.
type CommandGapReason struct {
	Reason string
	Names  []string
}

// SetCommandGap is the gap of a set row among a digest's records, or nil when the row is not a
// set, every member has its own commands, or no member has any for one reason, or the set lacks one
// for a reason of its own (command_reason).
func SetCommandGap(r Record, records []Record) *CommandGap {
	if r.Kind != KindSet {
		return nil
	}
	packages := map[string]Record{}
	for _, p := range records {
		if p.Kind == KindPackage && p.Project == r.Project {
			packages[p.ID] = p
		}
	}
	return newCommandGap(r, packages)
}

func newCommandGap(r Record, packages map[string]Record) *CommandGap {
	if r.Kind != KindSet || r.Action == nil {
		return nil
	}
	gap := &CommandGap{}
	names := map[string][]string{}
	for _, p := range packages {
		if p.Package == nil || p.Package.SetID != r.ID {
			continue
		}
		gap.Packages++
		if p.Action != nil && len(p.Action.Commands) > 0 && strings.HasPrefix(p.Action.Commands[0], pnpmOverridePrefix) {
			gap.replaces = true
		}
		if p.Action != nil && len(p.Action.Commands) == 0 {
			gap.Without++
			names[p.Action.CommandReason] = append(names[p.Action.CommandReason], p.Package.Name)
		}
	}
	if gap.Without == 0 {
		return nil
	}
	for _, reason := range slices.Sorted(maps.Keys(names)) {
		slices.Sort(names[reason])
		gap.Reasons = append(gap.Reasons, CommandGapReason{Reason: reason, Names: names[reason]})
	}
	// A list cut to nothing still has its commands in digest.md (wholeCommands).
	gap.none = len(r.Action.Commands)+r.Action.CommandsMore == 0
	if gap.none && gap.Without == gap.Packages && len(gap.Reasons) < 2 {
		return nil
	}
	if gap.withheld() && len(names[commandUnverified]) == 0 {
		return nil
	}
	return gap
}

// String is the gap as plain text.
func (g *CommandGap) String() string { return g.text(func(s string) string { return s }) }

func (g *CommandGap) text(code func(string) string) string {
	var reasons []string
	for _, r := range g.Reasons {
		names := make([]string, len(r.Names))
		for i, name := range r.Names {
			names[i] = code(name)
		}
		reasons = append(reasons, strings.Join(names, ", ")+" ("+code(r.Reason)+")")
	}
	if g.withheld() {
		return g.withheldText(code)
	}
	if g.none {
		return fmt.Sprintf("No command for any of its %d packages: %s.", g.Packages, strings.Join(reasons, "; "))
	}
	return fmt.Sprintf("Partial: these commands do not clear the whole row. No command for %d of its %d packages: %s.",
		g.Without, g.Packages, strings.Join(reasons, "; "))
}

// withheld reports a set that has no command although some of its packages do: settleCommands
// withheld it with one of the others.
func (g *CommandGap) withheld() bool { return g.none && g.Without < g.Packages }

// withheldText names the package the set was withheld for. settleCommands gives
// template_unverified; a package that had that reason before is not told apart from it.
func (g *CommandGap) withheldText(code func(string) string) string {
	cause, others := "", ""
	for _, r := range g.Reasons {
		names := make([]string, len(r.Names))
		for i, name := range r.Names {
			names[i] = code(name)
		}
		list, reason := strings.Join(names, ", "), " ("+code(r.Reason)+")"
		switch {
		case r.Reason != commandUnverified:
			others += " No command either for " + list + reason + "."
		case len(names) > 1:
			cause = "at least one of " + list + " was withheld" + reason
		default:
			cause = list + " was withheld" + reason
		}
	}
	text := "No command for the set, because the command of " + cause + "." + others +
		" Its other packages keep their own commands in their records."
	if g.replaces {
		text += " Do not run those one after another: each replaces the whole overrides map, so only the last one's key stays."
	}
	return text
}

// wholeCommands is a row's whole command sequence. A set record whose list was cut to fit
// its cap (commands_more) is reassembled from its member package records in file order: one
// update naming every member for a refresh or parent set, every member's pkg set and the
// closing lockfile command for an override set; pnpm's members' override maps join into one
// config set line.
func wholeCommands(r Record, v view) []string {
	if r.Action == nil {
		return nil
	}
	if r.Kind != KindSet || r.Action.CommandsMore == 0 {
		return r.Action.Commands
	}
	var members []Record
	for _, id := range slices.Sorted(maps.Keys(v.packages)) {
		if p := v.packages[id]; p.Package != nil && p.Package.SetID == r.ID && p.Action != nil && len(p.Action.Commands) > 0 {
			members = append(members, p)
		}
	}
	if len(members) == 0 {
		return r.Action.Commands
	}
	if strings.HasSuffix(r.ID, ":"+setOverride) {
		var out []string
		closing := ""
		for _, m := range members {
			commands := m.Action.Commands
			out = append(out, commands[:len(commands)-1]...)
			closing = commands[len(commands)-1]
		}
		if kept := r.Action.Commands; len(kept) > 0 {
			closing = kept[len(kept)-1]
		}
		if len(out) > 0 && strings.HasPrefix(out[0], pnpmOverridePrefix) {
			line, ok := mergePnpmOverrides(out)
			if !ok {
				return r.Action.Commands
			}
			out = []string{line}
		}
		return append(out, closing)
	}
	prefix := ""
	var names []string
	for _, m := range members {
		// Yarn 4's template single-quotes each name; the quotes stay.
		for _, name := range []string{m.Package.Name, "'" + m.Package.Name + "'"} {
			if p, ok := strings.CutSuffix(m.Action.Commands[0], " "+name); ok {
				prefix = p
				names = append(names, name)
			}
		}
	}
	if prefix == "" {
		return r.Action.Commands
	}
	slices.Sort(names)
	return []string{prefix + " " + strings.Join(slices.Compact(names), " ")}
}
