package plansteps

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// randomFolders is how many folders are made at random, each with one project or two. Projects that
// somebody chose leave out what nobody thought of.
const randomFolders = 3000

// world is a made-up project as it is: every installed copy with its finding and with what becomes of
// it. The saved files are written from it, and leave out what Audit leaves out. The expected values are
// counted from the copies, one at a time, with no function of the adapter.
type world struct {
	*rand.Rand
	Source
	made     *project
	findings []FoundPackage
	copies   []*worldCopy
	lines    []worldLine
	rows     bool // the copies are known, so rows are the plan
	releases map[string]remediationplan.TargetRelease
	runtime  *remediationplan.JudgedOn
	support  []remediationplan.Support
	raised   bool // the plan raises the runtime
	pins     []remediationplan.Pin
	// peers and conflicts are what does not fit: in the actions, and in the steps after the plan.
	peers, conflicts []remediationplan.Note
	files            []RuntimeFile
	reached          map[string]bool
}

// worldCopy is an installed copy. finding is the place of its finding, or -1 when no finding is saved
// for it. line is the place of what leaves it open, or -1.
type worldCopy struct {
	facts.Copy
	finding, line int
}

// worldLine is what stays open for one reason. The first listed packages stand in the saved list.
type worldLine struct {
	source, code, text, action, name, target string
	listed                                   int
	group                                    bool
	// unnamed says that the row lacks an advisory that the finding has.
	unnamed bool
}

func (w *world) one(in int) bool { return w.IntN(in) == 0 }

func (w *world) reach(what string, is bool) bool {
	w.reached[what] = w.reached[what] || is
	return is
}

func oneOf[T any](w *world, from ...T) T { return from[w.IntN(len(from))] }

// find makes the findings: a few names in two versions, and some under an alias of the same package.
func (w *world) find() {
	for _, name := range []string{"oak", "elm", "alias-of-oak", "alias-of-elm"} {
		for _, version := range []string{"1.0.0", "2.0.0"} {
			if w.one(2) {
				continue
			}
			f := FoundPackage{Name: name, Version: version, Severity: oneOf(w, remediationplan.Severities...)}
			for _, i := range w.Perm(5)[:1+w.IntN(3)] {
				id := fmt.Sprint("A-", i)
				f.Advisories = append(f.Advisories, FoundAdvisory{remediationplan.Advisory{ID: id, URL: orNull("https://advisories.example/" + id)}, w.one(2)})
			}
			w.findings = append(w.findings, f)
		}
	}
	w.Shuffle(len(w.findings), func(i, j int) { w.findings[i], w.findings[j] = w.findings[j], w.findings[i] })
}

// install adds a copy of a finding, under the name that the package itself has.
func (w *world) install(finding int, status string) *worldCopy {
	c := &worldCopy{finding: finding, line: -1}
	key := facts.RecordKey{Name: "lost", Version: "1.0.0"} // a finding that is not saved
	if finding >= 0 {
		key = facts.RecordKey{Name: w.findings[finding].Name, Version: w.findings[finding].Version}
	}
	c.Copy = facts.Copy{Name: strings.TrimPrefix(key.Name, "alias-of-"), Version: key.Version, Status: status, Public: !w.one(5),
		Location: fmt.Sprintf("%s@place-%d", key.Version, len(w.copies))}
	if finding < 0 {
		c.Name = oneOf(w, "lost", "oak") // It can also have the name of a package with findings.
	}
	if c.Name != key.Name || w.one(2) {
		c.Record = &key
	}
	w.copies = append(w.copies, c)
	return c
}

func (w *world) severity(finding int) string {
	if finding < 0 {
		return remediationplan.SeverityUnknown
	}
	return w.findings[finding].Severity
}

func (w *world) worst(copies []*worldCopy) string {
	for _, severity := range remediationplan.Severities {
		if slices.ContainsFunc(copies, func(c *worldCopy) bool { return w.severity(c.finding) == severity }) {
			return severity
		}
	}
	return ""
}

// left are the affected copies that a line leaves open, and with -1 those that the plan clears.
func (w *world) left(line int) []*worldCopy {
	var out []*worldCopy
	for _, c := range w.copies {
		if c.Status == "affected" && c.line == line {
			out = append(out, c)
		}
	}
	return out
}

// packages counts copies by name and version, in the order in which they come.
func packages(copies []*worldCopy) []digest.PackageCount {
	var out []digest.PackageCount
	for _, c := range copies {
		at := slices.IndexFunc(out, func(p digest.PackageCount) bool { return p.Name == c.Name && p.Version == c.Version })
		if at < 0 {
			at, out = len(out), append(out, digest.PackageCount{Name: c.Name, Version: c.Version})
		}
		out[at].Copies++
	}
	return out
}

// credit is what a row clears.
func (w *world) credit(copies []*worldCopy) *digest.Cleared {
	c := &digest.Cleared{Copies: len(copies), ByBand: map[string]int{}}
	for _, one := range copies {
		c.Refs = append(c.Refs, copyID(one.Location))
		c.ByBand[w.severity(one.finding)]++
	}
	return c
}

// route is what goes on with a line of the rows.
func (w *world) route(line *worldLine) digest.Route {
	class := oneOf(w, "bump", "major", "parent-led", "refresh-in-range", "override", "replace", "none", "none")
	line.action = map[string]string{"bump": "upgrade", "major": "upgrade", "parent-led": "upgrade", "refresh-in-range": "refresh", "override": "override", "replace": "replace", "none": "none"}[class]
	line.name, line.target = "next", oneOf(w, "", "9.0.0")
	if class == "none" && line.target != "" {
		line.action = "blocked"
	}
	return digest.Route{Class: class, Package: line.name, Target: line.target}
}

// writeRows shares the affected copies between rows, which clear them, and lines, which leave them open.
func (w *world) writeRows() {
	for i := range w.findings {
		for range w.IntN(4) {
			w.install(i, "affected")
		}
	}
	for range w.IntN(3) {
		w.install(-1, "affected")
	}
	if len(w.copies) == 0 {
		w.install(-1, "affected")
	}
	// Copies that count nowhere. Each has the name of a package that can have others.
	for range w.IntN(3) {
		if len(w.findings) > 0 {
			c := w.install(w.IntN(len(w.findings)), oneOf(w, "clear", "unknown"))
			if w.one(2) {
				c.Record = nil // Audit names a finding only for an affected copy.
			}
			if c.Status == "unknown" && w.one(3) {
				c.Version = ""
			}
		}
	}
	w.Shuffle(len(w.copies), func(i, j int) { w.copies[i], w.copies[j] = w.copies[j], w.copies[i] })

	names := []string{"oak", "elm", "fir"}[:1+w.IntN(3)]
	share := map[string][]*worldCopy{}
	open := make([][]*worldCopy, 1+w.IntN(4))
	for _, c := range w.copies {
		if c.Status != "affected" {
			continue
		}
		if at := w.IntN(2 * len(open)); at < len(open) {
			open[at] = append(open[at], c)
			continue
		}
		name := oneOf(w, names...)
		share[name] = append(share[name], c)
	}
	var groups []digest.Record
	causes := map[string][]digest.ResidualCause{}
	for _, copies := range open {
		if len(copies) == 0 {
			continue
		}
		at := len(w.lines)
		for _, c := range copies {
			c.line = at
		}
		all := packages(copies)
		line := worldLine{source: fmt.Sprint("line-", at), listed: len(all), group: w.one(2)}
		if w.reach(map[bool]string{true: "a cut list of a group", false: "a cut list of a row"}[line.group], w.one(3)) {
			line.listed = w.IntN(len(all))
		}
		list, more, route := all[:line.listed], len(all)-line.listed, w.route(&line)
		if line.group {
			why := []string{"range_excludes", "recommendation_limit", "selected_again"}[w.IntN(3):]
			byReason, words := map[string]int{}, []string{}
			for _, reason := range why {
				byReason[reason], words = 1, append(words, reasonWords[reason])
			}
			line.code, line.text = strings.Join(why, ", "), strings.Join(words, ", ")
			refs := w.advisories(copies)
			if line.unnamed = len(refs) > 0 && w.one(4); line.unnamed {
				refs = refs[1:]
			}
			cut := w.IntN(len(refs) + 1)
			groups = append(groups, digest.Record{Kind: digest.KindResidual, ID: line.source, Affected: digest.Counts{Copies: len(copies)},
				Advisories: &digest.AdvisoryRefs{IDs: refs[:cut], More: len(refs) - cut},
				Group:      &digest.GroupInfo{Packages: list, PackagesMore: more, WorstBand: w.worst(copies), Route: route, ByReason: byReason}})
		} else {
			line.code = oneOf(w, "no_clearing_release", "recommendation_limit")
			line.text = reasonWords[line.code]
			name := oneOf(w, names...)
			causes[name] = append(causes[name], digest.ResidualCause{ID: line.source, Reason: line.code, Copies: len(copies), WorstBand: w.worst(copies),
				Packages: list, PackagesMore: more, Route: route})
		}
		w.lines = append(w.lines, line)
		if w.one(2) { // The plan has the copies of the line too, with what blocks them.
			entry := facts.RecommendationCopy{Location: line.source, Name: "next"}
			for j := range w.IntN(3) {
				entry.NextSteps = append(entry.NextSteps, w.after(oneOf(w, "upgrade-blocked", "replace"), fmt.Sprint("next-", j)))
			}
			w.made.plan.Remaining = append(w.made.plan.Remaining, entry)
		}
	}
	if w.raised = w.one(3); w.raised {
		w.made.raise("", "")
	}
	for _, name := range names {
		r := row(name, digest.ClassBump, "1.0.1", "patch", func(r *digest.Record) {
			r.Clears, r.Residual, r.Target.Published = w.credit(share[name]), causes[name], oneOf(w, "", "2026-01-02T03:04:05Z")
			if w.reach("a declaration by an alias", w.one(4)) {
				r.Declared = "npm:elm@~1.0.0"
			}
		})
		release := remediationplan.TargetRelease{Package: name, Version: "1.0.1", Published: orNull(r.Target.Published)}
		if r.Declared != "~1.0.0" {
			release.Package = "elm"
		}
		w.act(upgrade(name, "1.0.1", "of "+name))
		w.made.add(r)
		w.releases[r.ID] = release
	}
	w.made.add(groups...)
	// The lines come in the order of the file, and a line knows its copies by its place.
	order := func(l worldLine) int {
		return slices.IndexFunc(w.made.records, func(r digest.Record) bool {
			return r.ID == l.source || slices.ContainsFunc(r.Residual, func(c digest.ResidualCause) bool { return c.ID == l.source })
		})
	}
	sorted := slices.Clone(w.lines)
	slices.SortStableFunc(sorted, func(a, b worldLine) int { return order(a) - order(b) })
	for _, c := range w.copies {
		if c.line >= 0 {
			c.line = slices.Index(sorted, w.lines[c.line])
		}
	}
	w.lines = sorted
}

// advisories are those of the findings of some copies, each once.
func (w *world) advisories(copies []*worldCopy) []string {
	var out []string
	for _, c := range copies {
		if c.finding < 0 {
			continue
		}
		for _, a := range w.findings[c.finding].Advisories {
			if !slices.Contains(out, a.ID) {
				out = append(out, a.ID)
			}
		}
	}
	return out
}

// writeActions makes a project whose copies are not known: a package counts once, and the plan covers it
// or leaves it open with the steps that Audit names.
func (w *world) writeActions() {
	if len(w.findings) == 0 {
		w.findings = []FoundPackage{found("oak", "1.0.0", "high", "A-1*")}
	}
	for i := range w.findings {
		c := w.install(i, "affected")
		if w.one(2) {
			location := c.Location
			w.act(refresh(c.Name, location, "9.0.0"))
			w.releases["child-refresh:"+location] = remediationplan.TargetRelease{Package: c.Name, Version: "9.0.0"}
			continue
		}
		if w.one(3) { // The entry names a finding that is not saved.
			c.finding, c.Record, c.Name, c.Version = -1, &facts.RecordKey{Name: "lost", Version: "1.0.0"}, "lost", "1.0.0"
		}
		c.line = len(w.lines)
		line := worldLine{source: c.Location, code: "affected_release", text: reasonWords["affected_release"], action: "none", listed: 1}
		entry := facts.RecommendationCopy{Location: c.Location, Name: c.Name, Version: c.Version, Record: c.Record, Reason: "affected_release"}
		actions := map[string]string{"refresh": "refresh", "override": "override", "owner-override": "override", "manifest-edit": "upgrade",
			"parent-upgrade": "upgrade", "owner-upgrade": "upgrade", "replace": "replace", "upgrade-blocked": "blocked"}
		words := []string{"refresh", "override", "owner-override", "manifest-edit", "parent-upgrade", "owner-upgrade", "replace", "upgrade-blocked"}
		for j := range w.IntN(4) {
			s := w.after(oneOf(w, words...), fmt.Sprint("next-", j))
			if j == 0 {
				line.action, line.name, line.target = actions[s.Action], s.Package, s.Target
				if (s.Action == "replace" || s.Action == "upgrade-blocked") && s.Reason != "" {
					code, detail, _ := strings.Cut(s.Reason, ":")
					line.code, line.text = code, reasonWords[code]+": "+detail
				}
			}
			w.reach("several next steps", j == 1)
			entry.NextSteps = append(entry.NextSteps, s)
		}
		if len(entry.NextSteps) == 0 && w.one(2) {
			entry.Hold, line.code, line.text = "consolidated_limit", "consolidated_limit", reasonWords["consolidated_limit"]
		}
		w.made.plan.Remaining, w.lines = append(w.made.plan.Remaining, entry), append(w.lines, line)
	}
	if w.one(3) {
		w.install(w.IntN(len(w.findings)), "unknown").Record = &facts.RecordKey{Name: w.findings[0].Name, Version: w.findings[0].Version}
		w.copies[len(w.copies)-1].finding = 0
	}
}

// engine makes the runtime that Audit looked at. Its line has one number or two.
func (w *world) engine() *facts.RuntimeBaseline {
	if !w.raised && w.one(4) {
		return nil
	}
	today, next := "22", "26"
	if w.one(2) {
		today, next = "8.1", "8.6"
	}
	base := &facts.RuntimeBaseline{Runtime: "engine", Recommended: next + ".x"}
	w.runtime = &remediationplan.JudgedOn{Name: "engine", IsToday: "not_known"}
	whole := today + ".4.1"
	switch w.IntN(6) {
	case 0: // Today's version is not known.
		base.Evaluated, w.runtime.Line = next+".x", orNull(next+".x")
	case 1: // Nothing says on what the plan was judged.
		base.Current = whole
	case 2:
		base.Current, base.Evaluated = whole, whole
		w.runtime.Line, w.runtime.IsToday = orNull(today+".x"), "yes"
	case 3:
		base.Current, base.Evaluated = whole, today+".x"
		w.runtime.Line, w.runtime.IsToday = orNull(today+".x"), "yes"
	case 4:
		base.Current, base.Evaluated = today, today
		w.runtime.Line, w.runtime.IsToday = orNull(today), "yes"
	default:
		base.Current, base.Evaluated = oneOf(w, whole, today), next+".x"
		w.runtime.Line, w.runtime.IsToday = orNull(next+".x"), "no"
	}
	w.supported(base, today)
	w.reach("a runtime with a full version", base.Current == whole)
	w.reach("a runtime with a line only", base.Current == today)
	return base
}

func randomWorld(d *rand.Rand, ecosystem string) *world {
	w := &world{Rand: d, made: &project{}, releases: map[string]remediationplan.TargetRelease{}, reached: map[string]bool{}, rows: d.IntN(3) > 0}
	w.find()
	if w.rows {
		w.writeRows()
	} else {
		w.writeActions()
	}
	s := w.made.source()
	s.Ecosystem, s.CopiesComputed, s.Affected, s.Packages = ecosystem, w.rows, 0, w.findings
	s.ReleasePage, s.ExploitedRead = "https://registry.example/{name}/{version}", w.one(2)
	s.Candidates.Runtime = w.engine()
	s.RuntimeFiles = w.files
	for _, c := range w.copies {
		if c.Status == "affected" {
			s.Affected++
		}
		if w.rows || c.Status == "unknown" {
			s.Copies = append(s.Copies, c.Copy)
		}
	}
	if w.one(2) {
		for _, name := range []string{"oak", "elm", "oak"} {
			s.Candidates.Groups = append(s.Candidates.Groups, facts.CandidateGroup{Package: name, Current: "1.0.0", Target: "1.0.1"})
		}
		w.pins = []remediationplan.Pin{{Package: "oak", Today: "1.0.0", Fixed: "1.0.1"}, {Package: "elm", Today: "1.0.0", Fixed: "1.0.1"}}
	}
	w.Source = s
	w.shapes()
	return w
}

// shapes notes which of the shapes that a join can get wrong the project has.
func (w *world) shapes() {
	for i, a := range w.copies {
		w.reach("a copy of unknown status", a.Status == "unknown")
		w.reach("a copy that is clear", a.Status == "clear")
		w.reach("an affected copy without a finding", a.finding < 0)
		w.reach("a copy without a version", a.Version == "")
		for _, b := range w.copies[:i] {
			w.reach("one package in two versions", a.Name == b.Name && a.Version != b.Version)
			w.reach("one version in two places", a.finding == b.finding)
			w.reach("two findings under one name", a.Name == b.Name && a.Version == b.Version && a.finding != b.finding && a.Status == b.Status)
		}
	}
	for i, f := range w.findings {
		w.reach("an alias", strings.HasPrefix(f.Name, "alias"))
		w.reach("a finding without a copy", !slices.ContainsFunc(w.copies, func(c *worldCopy) bool { return c.finding == i }))
	}
	lost := 0
	for _, line := range w.lines {
		if !w.rows && slices.ContainsFunc(w.made.plan.Remaining, func(c facts.RecommendationCopy) bool { return c.Location == line.source && c.Name == "lost" }) {
			lost++
		}
	}
	w.reach("two open entries of one lost package", lost > 1)
}

// only gives the finding of a package that a saved list names, when its affected copies have just one.
func (w *world) only(p remediationplan.PackageCount, line int) int {
	finding := -2
	for _, c := range w.copies {
		if c.Status != "affected" || c.Name != p.Name || c.Version != p.Version || !w.rows && c.line != line {
			continue
		}
		if finding != -2 && finding != c.finding {
			return -1
		}
		finding = c.finding
	}
	return max(finding, -1)
}

// expected counts what stands beside a plan from the copies.
func (w *world) expected(p remediationplan.Project) (remediationplan.Beside, []remediationplan.Open) {
	want := remediationplan.Beside{StaysOpen: []remediationplan.StaysOpen{}, Pins: []remediationplan.Pin{}, Targets: []remediationplan.TargetRelease{}, JudgedOn: w.runtime,
		Fit: notes(slices.Concat(w.peers, w.conflicts)...), Support: append([]remediationplan.Support{}, w.support...)}
	if w.raised {
		want.Support[0].Runtime = &p.Runtimes[0].ID
	}
	planned := len(p.Steps) > 0
	at := []string{}
	if planned {
		at = []string{"common"}
	}
	today, end := remediationplan.SeverityRow{At: "today"}, remediationplan.SeverityRow{At: "common"}
	count := func(r *remediationplan.SeverityRow, severity string) {
		switch severity {
		case "critical":
			r.Critical++
		case "high":
			r.High++
		case "moderate":
			r.Moderate++
		case "low":
			r.Low++
		default:
			r.Unknown++
		}
	}
	for _, c := range w.copies {
		if c.Status != "affected" {
			continue
		}
		if w.rows {
			count(&today, w.severity(c.finding))
		}
		if c.line >= 0 {
			count(&end, w.severity(c.finding))
		}
	}
	if !w.rows {
		for _, f := range w.findings { // Each is a package that counts once.
			count(&today, f.Severity)
		}
	}
	want.Severity = []remediationplan.SeverityRow{today}
	open := []remediationplan.Open{}
	openly, whole := map[int]bool{}, true
	if planned {
		want.Severity = append(want.Severity, end)
		say := func(look string) {
			whole = false
			o := remediationplan.Open{About: "beside.stays_open", Reason: "list_cut", Look: look}
			if !slices.Contains(open, o) {
				open = append(open, o)
			}
		}
		for i, line := range w.lines {
			copies := w.left(i)
			all := packages(copies)
			e := remediationplan.StaysOpen{Source: line.source, Packages: []remediationplan.PackageCount{}, PackagesMore: len(all) - line.listed, Count: len(copies),
				Severity: w.worst(copies), Advisories: []remediationplan.Advisory{}, Reason: remediationplan.Note{Code: line.code, Text: line.text},
				Way: remediationplan.Way{Action: line.action, Package: orNull(line.name), Target: orNull(line.target), Text: line.way()}, OpenAt: at}
			for _, listed := range all[:line.listed] {
				one := remediationplan.PackageCount{Name: listed.Name, Version: listed.Version, Count: listed.Copies}
				e.Packages = append(e.Packages, one)
				f := w.only(one, i)
				if f < 0 {
					say("findings.json, project app: no single finding for " + one.Name + " " + one.Version)
					continue
				}
				openly[f] = true
				for _, a := range w.findings[f].Advisories {
					if !slices.ContainsFunc(e.Advisories, func(o remediationplan.Advisory) bool { return o.ID == a.ID }) {
						e.Advisories = append(e.Advisories, a.Advisory)
					}
				}
			}
			if line.group {
				if e.AdvisoriesMore = len(w.advisories(copies)) - len(e.Advisories); line.unnamed {
					e.AdvisoriesMore--
				}
				w.reach("a row that names fewer advisories than its findings", e.AdvisoriesMore < 0)
				e.AdvisoriesMore = max(0, e.AdvisoriesMore)
			}
			if e.PackagesMore > 0 && !line.group {
				say(fmt.Sprintf("dependencies.jsonl, %s: %d packages more", line.source, e.PackagesMore))
			}
			whole = whole && e.PackagesMore == 0
			want.StaysOpen = append(want.StaysOpen, e)
		}
	} else if len(w.pins) > 0 {
		want.Pins = w.pins
	}
	want.Exploited = remediationplan.Exploited{List: map[bool]string{true: "read", false: "not_read"}[w.ExploitedRead], Entries: []remediationplan.ExploitedEntry{}}
	for i, f := range w.findings {
		state := "not_known"
		if openly[i] {
			state = "open"
		} else if whole && w.surelyGone(i) {
			state = "cleared"
		}
		for _, a := range f.Advisories {
			if !a.Exploited {
				continue
			}
			e := remediationplan.ExploitedEntry{ID: a.ID, URL: a.URL, Package: f.Name, Version: f.Version, At: []remediationplan.StateAt{}}
			for _, place := range at {
				e.At = append(e.At, remediationplan.StateAt{Place: place, State: state})
			}
			want.Exploited.Entries = append(want.Exploited.Entries, e)
		}
	}
	for _, s := range p.Steps {
		release := w.releases[s.ID]
		release.Place, release.Step = s.Place, s.ID
		public, private := false, false
		for _, c := range w.Copies {
			public, private = public || c.Name == release.Package && c.Public, private || c.Name == release.Package && !c.Public
		}
		if public && !private {
			release.URL = orNull("https://registry.example/" + release.Package + "/" + release.Version)
		}
		want.Targets = append(want.Targets, release)
	}
	return want, open
}

// surelyGone says whether a finding has a copy today that counts, and no copy that could be of it and
// that nobody judged. It is asked where everything that stays open is known and the finding is not in it.
func (w *world) surelyGone(finding int) bool {
	f := w.findings[finding]
	counted := !w.rows
	for _, c := range w.copies {
		counted = counted || c.finding == finding && c.Status == "affected"
	}
	for _, doubt := range w.copies {
		if doubt.Status != "unknown" {
			continue
		}
		if doubt.Record != nil && doubt.Record.Name == f.Name && doubt.Record.Version == f.Version {
			return false
		}
		could := func(name, version string) bool {
			return doubt.Name == name && (doubt.Version == version || doubt.Version == "")
		}
		if could(f.Name, f.Version) {
			return false
		}
		for _, c := range w.Copies {
			if c.Record != nil && c.Record.Name == f.Name && c.Record.Version == f.Version && could(c.Name, c.Version) {
				return false
			}
		}
	}
	return counted
}

// truthful compares the states with what becomes of the copies, of which the saved lists can be cut.
func (w *world) truthful(t *testing.T, name string, b remediationplan.Beside) {
	t.Helper()
	for _, e := range b.Exploited.Entries {
		at := slices.IndexFunc(w.findings, func(f FoundPackage) bool { return f.Name == e.Package && f.Version == e.Version })
		opened := slices.ContainsFunc(w.copies, func(c *worldCopy) bool { return c.finding == at && c.Status == "affected" && c.line >= 0 })
		unsure := slices.ContainsFunc(w.copies, func(c *worldCopy) bool { return c.finding == at && c.Status == "unknown" })
		for _, s := range e.At {
			w.reach("the state "+s.State, true)
			if s.State == "cleared" && (opened || unsure) || s.State == "open" && !opened {
				t.Errorf("%s: %s %s is %s; a copy stays open %v, one was not judged %v", name, e.Package, e.Version, s.State, opened, unsure)
			}
		}
	}
}

// Every value that is counted or joined is the one that the copies give, one at a time.
func TestRandomProjectsAreCountedTwice(t *testing.T) {
	reached := map[string]int{}
	for number := range uint64(randomFolders) {
		d := rand.New(rand.NewPCG(number, 32))
		worlds := []*world{randomWorld(d, "two")}
		if d.IntN(3) == 0 {
			worlds = append(worlds, randomWorld(d, "one")) // The record has the projects in another order.
			reached["two ecosystems in one folder"]++
		}
		var in remediationplan.Input
		var sources []Source
		for _, w := range worlds {
			in.Projects, sources = append(in.Projects, Project(w.Source)), append(sources, w.Source)
		}
		r, err := remediationplan.Build(in)
		if err != nil {
			t.Fatal(err)
		}
		before := r.Projects
		r = WithBeside(r, remediationplan.Run{}, sources)
		for i, p := range r.Projects {
			w := worlds[len(worlds)-1-i]
			name := fmt.Sprintf("folder %d, %s", number, p.Ecosystem)
			if p.Ecosystem != w.Ecosystem || p.Beside == nil {
				t.Fatalf("%s: nothing stands beside the plan: %+v, no plan %+v", name, p.Open, p.NoPlan)
			}
			got := *p.Beside
			want, open := w.expected(before[i])
			same(t, name+": severity", got.Severity, want.Severity)
			same(t, name+": stays open", got.StaysOpen, want.StaysOpen)
			same(t, name+": exploited", got.Exploited, want.Exploited)
			same(t, name+": judged on", got.JudgedOn, want.JudgedOn)
			same(t, name+": support", got.Support, want.Support)
			same(t, name+": fit", got.Fit, want.Fit)
			same(t, name+": pins", got.Pins, want.Pins)
			same(t, name+": targets", got.Targets, want.Targets)
			same(t, name+": open", p.Open[len(before[i].Open):], open)
			w.truthful(t, name, got)
			for _, e := range got.StaysOpen {
				w.reach("the way "+e.Way.Action, true)
			}
			w.reach("a raise of the runtime", w.raised)
			w.reach("several conflicts", len(notes(w.conflicts...)) > 1)
			w.reach("several unmet peers", len(notes(w.peers...)) > 1)
			w.reach("pins", len(got.Pins) > 0)
			w.reach("rows", w.rows && len(p.Steps) > 0)
			w.reach("plan actions", !w.rows && len(p.Steps) > 0)
			for what, is := range w.reached {
				if is {
					reached[what]++
				}
			}
			if t.Failed() {
				t.FailNow() // The first project says enough.
			}
		}
	}
	for _, what := range []string{"one package in two versions", "one version in two places", "an alias", "two findings under one name", "a copy of unknown status",
		"a copy that is clear", "a copy without a version", "a cut list of a row", "a cut list of a group", "two ecosystems in one folder", "several next steps",
		"a runtime with a full version", "a runtime with a line only", "an affected copy without a finding", "a finding without a copy", "two open entries of one lost package",
		"a declaration by an alias", "no fallback", "both lines end together", "the end of the fallback is not known", "the suggested line ends first", "a raise of the runtime",
		"several conflicts", "several unmet peers", "a row that names fewer advisories than its findings", "the way upgrade", "the way refresh", "the way override",
		"the way replace", "the way blocked", "the way none", "pins", "rows", "plan actions", "the state cleared", "the state open", "the state not_known"} {
		if reached[what] < 40 {
			t.Errorf("%s: only %d projects have it", what, reached[what])
		}
	}
	t.Logf("%v", reached)
}
