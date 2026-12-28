package main

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"example.test/resolver/maven"
	"example.test/resolver/mavenplan"
)

// view is one plan with what a reader needs beside it.
type view struct {
	file    string // the root file of the project, by its path in the directory
	gaps    string // what could not be read, or empty
	modules int
	result  mavenplan.Result
	// saved and read count the answers of Maven Central and OSV that came from the cache
	// directory and from the network.
	saved, read int
}

func renderFailure(file, reason string) []byte {
	return []byte("# Upgrade plan for " + code(file) + "\n\nThere is no plan. " + plain(reason) + "\n")
}

// size counts the steps of a part and the changes that they make.
func size(changes []mavenplan.Change) string {
	edits := 0
	for _, c := range changes {
		edits += len(c.Edits())
	}
	return fmt.Sprintf("%s (%s)", count(len(changes), "step"), count(edits, "change"))
}

// summary says in one line what the plan does.
func (v view) summary() string {
	r, c := v.result, v.result.Counts
	if c.Aims == 0 && len(r.Inside.Open) == 0 && len(r.Inside.Forced) == 0 {
		return "no vulnerable package" + v.unknownSummary()
	}
	total := c.Aims
	for _, o := range r.Inside.Open {
		if o.Reason == mavenplan.ReasonSourcesDisagree {
			total++ // marked, and no aim of the search
		}
	}
	text := fmt.Sprintf("%s, %d cleared inside the major line by %s", count(total, "vulnerable package"), c.Inside, size(r.Inside.Changes))
	if r.Across != nil {
		text += fmt.Sprintf(", %d more only with steps across a major line, in a second plan of %s that clears %d", c.OnlyAcross, size(r.Across.Changes), cleared(r.Across.Changes))
		if c.OnlyInside > 0 {
			text += fmt.Sprintf(" and leaves %d that the first clears", c.OnlyInside)
		}
	}
	last := v.last()
	left := len(last.Open)
	for _, o := range last.Open {
		if o.OtherPart > 0 {
			left--
		}
	}
	text += fmt.Sprintf(", %d left", left)
	if routes := forcedRoutes(last.Open); routes > 0 {
		text += fmt.Sprintf("; for %d of those left a change would clear it and is no step", routes)
	}
	for i, part := range v.parts() {
		if n := cleared(part.Forced); n > 0 {
			text += fmt.Sprintf("; %d more cleared by %s after the %s part, outside the rule of fit", n, count(len(part.Forced), "forced change"), []string{"first", "second"}[i])
		}
	}
	return text + v.unknownSummary()
}

func (v view) unknownSummary() string {
	if unknown := len(v.result.Unknown); unknown > 0 {
		return fmt.Sprintf(", %d without an answer about advisories", unknown)
	}
	return ""
}

// parts returns the parts that the plan has.
func (v view) parts() []mavenplan.Part {
	if v.result.Across == nil {
		return []mavenplan.Part{v.result.Inside}
	}
	return []mavenplan.Part{v.result.Inside, *v.result.Across}
}

// last is the part that says what is left by all of the plan.
func (v view) last() mavenplan.Part {
	parts := v.parts()
	return parts[len(parts)-1]
}

// cleared counts the vulnerable packages that changes clear. None is cleared twice, because a
// change that makes a clear package vulnerable is refused.
func cleared(changes []mavenplan.Change) int {
	n := 0
	for _, c := range changes {
		n += len(c.Clears)
	}
	return n
}

// forcedRoutes counts the copies that no part clears and that have a forced route.
func forcedRoutes(open []mavenplan.OpenCopy) int {
	n := 0
	for _, o := range open {
		if o.Forced != nil && o.OtherPart == 0 {
			n++
		}
	}
	return n
}

func (v view) render() []byte {
	var b strings.Builder
	r := v.result
	fmt.Fprintf(&b, "# Upgrade plan for %s\n\n", code(v.file))
	fmt.Fprintf(&b, "**Result:** %s.", v.summary())
	if v.modules > 1 {
		fmt.Fprintf(&b, " The project has %d modules, and a package counts once in each module that has it.", v.modules)
	}
	b.WriteString("\n")
	if v.gaps != "" {
		fmt.Fprintf(&b, "\n**Not everything could be read:** %s\n", plain(v.gaps))
	}
	fmt.Fprintf(&b, "\n**What this plan says, and what it does not:** %s\n", plain(cmpOr(r.Claim, mavenplan.Claim)))
	b.WriteString("\n**How to use it:**\n\n")
	b.WriteString("- **First part, inside the major line.** No step of it leaves the major version of a value that it writes. Make the steps in their order. Each was tried on top of those before it, and all of them together. You can stop after any step: none needs a later one, and none needs the second part.\n")
	if r.Across != nil {
		b.WriteString("- **Second part, across a major line.** It is a plan of its own for the project as it is now, not for the project with the first part. It begins with the steps that cross a major line, and those can need changes of the code. Make it as a whole, in its order. The table of the first part says, for each of its steps, what the second part does with it. On a project that has the first part already: take back the steps that the second part does not need, then make the rows of the second part.\n")
	} else if len(r.Inside.Open) > 0 {
		b.WriteString("- **There is no second part.** The search across the major line found no step that is not in the first part")
		if r.Spent.Stopped != "" {
			b.WriteString(", or it ended before the second part was whole")
		}
		b.WriteString(".\n")
	}
	fmt.Fprintf(&b, "\n**Fit:** %s where a library does not get the version it asks for before the plan, %d with the first part",
		count(r.Inside.Misfits.Start, "place"), r.Inside.Misfits.End)
	if r.Across != nil {
		fmt.Fprintf(&b, ", %d with the second", r.Across.Misfits.End)
	}
	b.WriteString(". A step adds no such place.\n")
	if r.NotAimed > 0 {
		fmt.Fprintf(&b, "\n**Not planned for:** %s that the advisories name and the plan was not asked about.\n", count(r.NotAimed, "vulnerable package"))
	}
	v.changes(&b, "First part: inside the major line", r.Inside, r.Across != nil)
	v.forced(&b, r.Inside)
	if r.Across != nil {
		v.changes(&b, "Second part: across a major line", *r.Across, false)
		v.forced(&b, *r.Across)
	}
	v.advisories(&b)
	v.open(&b)
	v.unknown(&b)
	v.cost(&b)
	return []byte(b.String())
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func (v view) changes(b *strings.Builder, title string, part mavenplan.Part, standing bool) {
	b.WriteString("\n## " + title + "\n\n")
	if len(part.Changes) == 0 {
		b.WriteString("No change is proposed.\n")
		return
	}
	fmt.Fprintf(b, "%s. Applied to the project as it is, they clear %s. A step is made whole: its change, and the changes that complete it.\n\n",
		size(part.Changes), count(cleared(part.Changes), "vulnerable package"))
	head := []string{"#", "File", "Section", "Change", "Clears", "What else moves"}
	if standing {
		head = append(head, "In the second part")
	}
	row(b, head...)
	b.WriteString("|---:|" + strings.Repeat("---|", len(head)-1) + "\n")
	for i, c := range part.Changes {
		cells := []string{fmt.Sprint(i + 1), code(c.Manifest), section(c.Edit), v.change(c), v.clears(c), v.moves(c)}
		if standing {
			cells = append(cells, v.standing(c.Second))
		}
		row(b, cells...)
	}
}

// standing says what the second part does with a step of the first.
func (v view) standing(s *mavenplan.Standing) string {
	if s == nil {
		return ""
	}
	text := "Not needed there: take it back before the second part"
	switch s.Fate {
	case mavenplan.StandsWithOtherText:
		text = fmt.Sprintf("Step %d writes %s there", s.Step, code(s.To))
	case mavenplan.StandsSame:
		text = fmt.Sprintf("The same, in step %d", s.Step)
	}
	if len(s.Left) > 0 {
		var names []string
		for _, c := range s.Left {
			names = append(names, v.copied(c))
		}
		text += "<br>**The second part leaves open:** " + strings.Join(names, ", ")
	}
	return text
}

// forced writes the forced changes of a part: those that clear and are no step.
func (v view) forced(b *strings.Builder, part mavenplan.Part) {
	if len(part.Forced) == 0 {
		return
	}
	b.WriteString("\n### Forced changes after this part\n\nThese clear vulnerable packages and are no steps: each leaves a library with another version than it asks for, or needs more changes than a step may have. They were tried after the steps above, each on top of the last.\n\n")
	b.WriteString("| # | File | Section | Change | Clears | Does not fit |\n|---:|---|---|---|---|---|\n")
	for i, c := range part.Forced {
		row(b, fmt.Sprint(i+1), code(c.Manifest), section(c.Edit), v.change(c), v.clears(c), cmpOr(misfits(c.Misfits), "Nothing"))
	}
}

// misfits lists the edges that do not fit, at most five by name.
func misfits(list []mavenplan.Misfit) string {
	var texts []string
	for i, m := range list {
		if i == 5 {
			texts = append(texts, fmt.Sprintf("and %d more", len(list)-5))
			break
		}
		from := "the module itself"
		if m.From != "" {
			from = code(m.From)
		}
		texts = append(texts, fmt.Sprintf("%s at %s where %s asks for %s", code(m.To), code(m.Gets), from, code(m.Asked)))
	}
	return strings.Join(texts, "<br>")
}

// companions are the words for why a change completes a step.
var companions = map[string]string{
	mavenplan.CompanionLostVersion: "the raise takes its managed version away, so it gets the version it had",
	mavenplan.CompanionHeldBelow:   "a library now asks for this version",
	mavenplan.CompanionApart:       "it is released together with a package that moved",
}

func row(b *strings.Builder, cells ...string) {
	b.WriteString("| " + strings.Join(cells, " | ") + " |\n")
}

func section(c mavenplan.Edit) string {
	text := map[string]string{maven.SectionDependencies: "dependency", maven.SectionManagement: "managed dependency",
		maven.SectionParent: "parent", maven.SectionProperties: "property"}[c.Section]
	if c.Profile != "" {
		text += " in profile " + code(c.Profile)
	}
	return text
}

func (v view) change(c mavenplan.Change) string {
	text := fmt.Sprintf("%s: change %s to %s", code(c.Name), code(c.From), code(c.To))
	if c.Action == mavenplan.Pin {
		text = fmt.Sprintf("Add %s with %s", code(c.Name), code(c.To))
		if c.InUse != "" {
			text += " (now " + code(c.InUse) + ")"
		}
	}
	if c.Size == "unknown" {
		text += "<br>**The size of this step cannot be told**"
	}
	for _, x := range c.Crosses {
		text += fmt.Sprintf("<br>**Crosses a major line:** %s %s → %s", code(x.Package), code(x.From), code(x.To))
	}
	for _, e := range c.Companions {
		how := fmt.Sprintf("change %s to %s", code(e.From), code(e.To))
		if e.From == "" {
			how = "write " + code(e.To)
		}
		text += fmt.Sprintf("<br>**With it:** %s %s in %s: %s, because %s", section(e), code(e.Name), code(e.Manifest), how, companions[e.Companion])
	}
	for _, worse := range c.AddsAdvisories {
		text += fmt.Sprintf("<br>**Still vulnerable after it, with new advisories:** %s: %s", v.copied(worse.Copy), plain(strings.Join(worse.Advisories, ", ")))
	}
	if a := c.Alternatives; a != nil {
		text += alternative("Inside the major line", a.WithinLine) + alternative("Across the major line", a.FullCoverage)
	}
	return text
}

// alternative names the release of a value on the other side of the major line.
func alternative(side string, a *mavenplan.Alternative) string {
	if a == nil {
		return ""
	}
	text := fmt.Sprintf("<br>**%s:** %s clears %d", side, code(a.To), a.Clears)
	if words, ok := reasons[a.Refused]; ok {
		text += "; no step: " + words
	}
	return text
}

func (v view) clears(c mavenplan.Change) string {
	list := []string{fmt.Sprintf("**%d**", len(c.Clears))}
	for _, k := range c.Clears {
		list = append(list, v.step(k.Copy, k.From, k.To))
	}
	return strings.Join(list, "<br>")
}

// step names a copy and its versions before and after.
func (v view) step(c mavenplan.Copy, from, to []string) string {
	text := v.copied(c) + " " + versions(from)
	if len(to) == 0 {
		return text + ", no longer brought in"
	}
	return text + " → " + versions(to)
}

// copied names a package, and its module when there are several.
func (v view) copied(c mavenplan.Copy) string {
	if v.modules > 1 {
		return code(c.Package) + " in " + code(c.Module)
	}
	return code(c.Package)
}

func versions(list []string) string {
	var texts []string
	for _, version := range list {
		texts = append(texts, code(version))
	}
	return strings.Join(texts, ", ")
}

func (v view) moves(c mavenplan.Change) string {
	m := c.Moves
	var list []string
	if m.Moved+m.Added+m.Removed > 0 {
		list = append(list, fmt.Sprintf("%s to another version, %d new, %d gone", count(m.Moved, "package"), m.Added, m.Removed))
	}
	for _, group := range []struct {
		title string
		moves []mavenplan.Move
	}{{"To another major version", m.Breaking}, {"To a lower version", m.Down}} {
		var names []string
		for _, move := range group.moves {
			names = append(names, v.step(move.Copy, move.From, move.To))
		}
		if names != nil {
			list = append(list, "**"+group.title+":** "+strings.Join(names, "; "))
		}
	}
	var scopes []string
	for _, move := range m.Scopes {
		scopes = append(scopes, fmt.Sprintf("%s %s → %s", v.copied(move.Copy), code(move.FromScope), code(move.ToScope)))
	}
	if scopes != nil {
		list = append(list, "**To another scope:** "+strings.Join(scopes, "; "))
	}
	if c.Scope != "" || len(c.Exclusions) > 0 {
		var kept []string
		if c.Scope != "" {
			kept = append(kept, "the scope "+code(c.Scope))
		}
		for _, name := range c.Exclusions {
			kept = append(kept, "the exclusion "+code(name))
		}
		list = append(list, "**The new entry also states, as the inherited one does:** "+strings.Join(kept, "; "))
	}
	if list == nil {
		return "Nothing"
	}
	return strings.Join(list, "<br>")
}

func (v view) advisories(b *strings.Builder) {
	parts := v.parts()
	if cleared(parts[0].Changes)+cleared(parts[len(parts)-1].Changes) == 0 {
		return
	}
	b.WriteString("\n## Advisories that the steps clear\n\n| Part | Step | Package | Advisories |\n|---|---:|---|---|\n")
	for i, part := range parts {
		for j, c := range part.Changes {
			for _, k := range c.Clears {
				row(b, []string{"First", "Second"}[i], fmt.Sprint(j+1), v.copied(k.Copy), plain(strings.Join(k.Advisories, ", ")))
			}
		}
	}
}

// reasons are the words for why a vulnerable package is left.
var reasons = map[string]string{
	mavenplan.ReasonTrialLimit:         "The search ended before this package was decided",
	mavenplan.ReasonNoClearRelease:     "No higher release is free of known advisories",
	mavenplan.ReasonOtherQualifier:     "The releases without advisories are pre-releases or another variant of the package",
	mavenplan.ReasonPublishedBefore:    "The higher release numbers without advisories are older than the installed release",
	mavenplan.ReasonTooNew:             "The releases without advisories are too new",
	mavenplan.ReasonTimeUnknown:        "The time of a release is not known, so its age cannot be checked",
	mavenplan.ReasonAdvisoriesUnknown:  "The advisories of the releases could not be read",
	mavenplan.ReasonRegistryUnreadable: "Maven Central could not be read",
	mavenplan.ReasonNoValue:            "No file of the project can set its version",
	mavenplan.ReasonBringsAffected:     "The change that would help brings in another vulnerable package",
	mavenplan.ReasonBringsIneligible:   "The change that would help brings in a pre-release or a release that is too new",
	mavenplan.ReasonIncomplete:         "With the change that would help, not all dependencies can be read",
	mavenplan.ReasonFailed:             "With the change that would help, the project does not resolve",
	mavenplan.ReasonLowers:             "The change that would help lowers the version in another module",
	mavenplan.ReasonNotCleared:         "No change that was tried moves it to a release without advisories",
	mavenplan.ReasonNotConfirmed:       "All changes together did not give what they gave one by one, so none is proposed",
	mavenplan.ReasonDoesNotFit:         "The change that would help leaves a library with another version than it asks for",
	mavenplan.ReasonFixDoesNotFit:      "A change clears it, and leaves a library with another version than it asks for",
	mavenplan.ReasonManyCompanions:     "The change that would help needs more changes beside it than a step may have",
	mavenplan.ReasonFixManyCompanions:  "A change clears it, and needs more changes beside it than a step may have",
	mavenplan.ReasonSourcesDisagree:    "The scanner marks it, and the advisories name none for its version",
	mavenplan.ReasonLosesVersion:       "The change that would help takes the version of a declaration away, and it could not be given back",
}

// open writes what the plan leaves: the copies that no part clears, with the reason of the last
// part, and then the copies that only one part clears.
func (v view) open(b *strings.Builder) {
	b.WriteString("\n## Left open\n\n")
	last := v.last()
	var both, firstOnly []mavenplan.OpenCopy
	for _, o := range last.Open {
		if o.OtherPart == 0 {
			both = append(both, o)
		} else {
			firstOnly = append(firstOnly, o)
		}
	}
	if len(both) == 0 {
		b.WriteString("Nothing.\n")
	} else {
		if v.result.Across != nil {
			b.WriteString("Neither part clears these. The reasons are those of the second part.\n\n")
		}
		v.openTable(b, both)
	}
	if v.result.Across == nil {
		return
	}
	var names []string
	for _, o := range v.result.Inside.Open {
		if o.OtherPart > 0 {
			names = append(names, fmt.Sprintf("%s (step %d)", v.copied(o.Copy), o.OtherPart))
		}
	}
	if names != nil {
		fmt.Fprintf(b, "\n**The first part alone also leaves %s that the second part clears:** %s.\n", count(len(names), "package"), strings.Join(names, ", "))
	}
	if firstOnly != nil {
		fmt.Fprintf(b, "\n**The second part leaves %s that the first part clears.** A step that fits the project as it is does not fit it after a step across a major line:\n\n", count(len(firstOnly), "package"))
		v.openTable(b, firstOnly)
	}
}

func (v view) openTable(b *strings.Builder, open []mavenplan.OpenCopy) {
	b.WriteString("| Package | Version | Advisories | Why | Lowest release without advisories |\n|---|---|---|---|---|\n")
	for _, o := range open {
		version := versions(o.Planned)
		if !slices.Equal(o.Installed, o.Planned) {
			version = versions(o.Installed) + ", with the plan " + version
			if len(o.Installed) == 0 {
				version = "new with the plan: " + versions(o.Planned)
			}
		}
		why := plain(o.Reason)
		if text, ok := reasons[o.Reason]; ok {
			why = text
		}
		switch {
		case o.Forced != nil:
			why += ": " + v.route(o.Forced)
		case o.Detail != "":
			why += ": " + plain(o.Detail)
		}
		if o.Published != nil {
			why += "<br>Released " + o.Published.UTC().Format("2006-01-02 15:04") + " UTC"
		}
		if len(o.NewAdvisories) > 0 {
			why += "<br>**New with the plan:** " + plain(strings.Join(o.NewAdvisories, ", "))
		}
		release := "none was found"
		switch {
		case o.Release != "":
			release = code(o.Release)
		case o.Reason == mavenplan.ReasonTrialLimit || o.Reason == mavenplan.ReasonNotConfirmed:
			release = "not looked for"
		}
		row(b, v.copied(o.Copy), version, plain(strings.Join(o.Advisories, ", ")), why, release)
	}
}

// route writes a forced route: the changes, what they clear, what does not fit, and how far the
// search for another release went.
func (v view) route(f *mavenplan.ForcedRoute) string {
	var edits []string
	for _, c := range f.Changes {
		edits = append(edits, code(c.Value.Name)+" to "+code(c.To))
	}
	text := strings.Join(edits, ", ")
	if len(f.Clears) > 0 {
		var names []string
		for _, c := range f.Clears {
			names = append(names, v.copied(c))
		}
		text += "<br>**It clears:** " + strings.Join(names, ", ")
	}
	if len(f.Misfits) > 0 {
		text += "<br>**Does not fit:** " + misfits(f.Misfits)
	}
	if l := f.Looked; l.Tried > 0 {
		text += fmt.Sprintf("<br>**How far the search looked:** of %s on this side of the major line, %d tried, from %s down to %s", count(l.Releases, "higher release"), l.Tried, code(l.Newest), code(l.Lowest))
		if l.RuledOut > 0 {
			text += fmt.Sprintf("; %d ruled out without a trial, by an advisory or by the time of the release", l.RuledOut)
		}
		if rest := l.Releases - l.Tried - l.RuledOut; rest > 0 {
			text += fmt.Sprintf("; %d not looked at", rest)
		}
		text += "."
	}
	return text
}

func (v view) unknown(b *strings.Builder) {
	if len(v.result.Unknown) == 0 {
		return
	}
	b.WriteString("\n## Not known\n\nThe advisories of these packages could not be read. They can be vulnerable:\n\n")
	for _, c := range v.result.Unknown {
		b.WriteString("- " + v.copied(c) + "\n")
	}
}

func (v view) cost(b *strings.Builder) {
	s := v.result.Spent
	fmt.Fprintf(b, "\n## Cost\n\n- Trials, each a resolution of the project after a change: %d\n- Documents read from Maven Central: %d\n- Seconds: %.1f\n",
		s.Trials, s.Documents, s.Time.Seconds())
	if v.saved > 0 {
		fmt.Fprintf(b, "- Of the answers of Maven Central and OSV, %d came from the cache directory of an earlier run and %d from the network. The seconds are those of this run: a run without saved answers takes longer.\n", v.saved, v.read)
	}
	b.WriteString("\n")
	switch s.Stopped {
	case "":
		b.WriteString("The search ended by itself, within its limits.\n")
	case mavenplan.StoppedByTrials:
		fmt.Fprintf(b, "**The search stopped at its limit of %s,** in the %s. A higher limit can find more.\n", count(v.result.Asked.Budget.Trials, "trial"), s.StoppedIn)
	case mavenplan.StoppedByDocuments:
		fmt.Fprintf(b, "**The search stopped at its limit of %s,** in the %s. A higher limit can find more.\n", count(v.result.Asked.Budget.Documents, "document"), s.StoppedIn)
	default:
		fmt.Fprintf(b, "**The search stopped at its limit of %.0f seconds,** in the %s. A higher limit can find more, and two runs that end by time can differ.\n", v.result.Asked.Budget.Time.Seconds(), s.StoppedIn)
	}
}

func count(n int, thing string) string {
	if n == 1 {
		return "1 " + thing
	}
	return fmt.Sprintf("%d %ss", n, thing)
}

// plain writes a text from a file or a host so that Markdown reads it as text in one line.
func plain(text string) string {
	var b strings.Builder
	for _, r := range oneLine(text) {
		if strings.ContainsRune("\\`*_[]<>|&#~!", r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// code writes a name or a version as code. A backquote or a bar cannot stand there.
func code(text string) string {
	text = strings.NewReplacer("`", "'", "|", "/").Replace(oneLine(text))
	if text == "" {
		return "(empty)"
	}
	return "`" + text + "`"
}

func oneLine(text string) string {
	text = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return ' '
		}
		return r
	}, text)
	return strings.Join(strings.Fields(text), " ")
}
