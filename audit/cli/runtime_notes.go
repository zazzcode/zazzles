package cli

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/publisher"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// maxNotedPackages bounds the packages a note names; the rest is counted.
const maxNotedPackages = 5

// digestNotes lists what the saved evidence says about a project beside its plan: fixes that are
// too new to install, native Python packages without a wheel for the target Python, and packages
// that need a newer Node or Python than the project declares. Notes are warnings. They are text of
// digest.md and change no recommendation. report.html has those that do not speak of the plan.
func (b bundle) digestNotes(f model.Findings, candidates []facts.ProjectCandidates) []depdigest.Note {
	var notes []depdigest.Note
	for i, p := range f.Projects {
		if i >= len(b.Manifest.Projects) {
			break
		}
		say := func(term, text, fact string) {
			if text != "" {
				notes = append(notes, depdigest.Note{Term: term, Dir: p.Dir, Ecosystem: p.Ecosystem, Statement: depdigest.Statement{Text: text, Fact: fact}})
			}
		}
		add := func(term, text string) { say(term, text, text) }
		if model.EcosystemOf(p.Ecosystem).ReaderFix {
			tooNew, unknown := fixAgeNotes(p)
			add(tooNewTerm, tooNew)
			add("Fix targets of unknown age", unknown)
		}
		at := slices.IndexFunc(candidates, func(c facts.ProjectCandidates) bool { return c.Dir == p.Dir && c.Ecosystem == p.Ecosystem })
		if at < 0 {
			continue
		}
		entry := &candidates[at]
		// These releases are next steps of the plan, not fixes that the findings record.
		say(tooNewTerm, tooNewNote(entry, b.minimumAge(i, p, entry)), "")
		base := entry.Runtime
		if base != nil && p.PinSet != nil && p.PinSet.Status == model.PinSetFound {
			// The set gives the order that the older plan did not have.
			beside := *base
			beside.Upgrade = cmp.Or(base.Upgrade, upgradeBesideSet(p.PinSet, base, b.assessedTime(), b.upgradeMonths()))
			beside.Limits = slices.DeleteFunc(slices.Clone(base.Limits), func(l string) bool { return l == limitUpgradeWithoutOrder })
			base = &beside
		}
		ends, planned := endOfLifeNote(base, b.upgradeMonths())
		say("Runtime support", ends+planned, ends)
		switch {
		case p.Ecosystem == "python":
			installed, _ := b.installedPackages(i, f.Scope)
			say("Python wheels", b.wheelNote(entry, installed), "")
			add("Python floor", b.pythonFloorNote(i, entry, installed))
		case model.NodeEcosystem(p.Ecosystem):
			add("Node floor", b.nodeFloorNote(i, p, entry))
		}
	}
	return notes
}

// runtimeDue reports whether the upgrade of the runtime stands beside the set of versions for the pins.
func (b bundle) runtimeDue(p model.Project, base *facts.RuntimeBaseline) bool {
	return upgradeBesideSet(p.PinSet, base, b.assessedTime(), b.upgradeMonths()) != ""
}

// endOfLifeNote says when the support of a runtime's line ends, and then whether the plan has its upgrade
// or why not. It is silent about a line that is supported for more than a year and needs no upgrade.
func endOfLifeNote(base *facts.RuntimeBaseline, months int) (ends, planned string) {
	if base == nil || base.Current == "" || base.CurrentEOL == "" {
		return "", ""
	}
	name := runtimeLabels[base.Runtime] + " " + freshness.LineKey(base.Runtime, base.Current)
	fixes := name + " gets security fixes until " + base.CurrentEOL + "."
	if base.CurrentStatus == "eol" {
		fixes = name + " has had no security fixes since " + base.CurrentEOL + "."
	}
	switch {
	case base.Upgrade == facts.UpgradeEnded, base.Upgrade == facts.UpgradeWithinLimit:
		return fixes, " The plan has the upgrade to " + base.Recommended + "."
	case base.Upgrade != "":
		return "", ""
	case slices.Contains(base.Limits, limitUpgradeWithoutOrder):
		return fixes, " The plan has no step for the upgrade to " + base.Recommended + ", because Audit found no order for the updates of this project."
	case slices.Contains(base.Limits, freshness.LimitNoLongerSupport), slices.Contains(base.Limits, freshness.LimitNoMaintainedLine):
		return fixes, " " + remediationplan.NoLongerSupport
	case base.CurrentStatus == "ending":
		return fixes, " The plan has no upgrade yet. Audit adds it " + plural(months, "month") + " before that " + base.CurrentEndPrecision + "."
	}
	return "", ""
}

var runtimeLabels = map[string]string{"node": "Node", "php": "PHP", "python": "Python"}

// tooNewTerm heads the list that the remediation framework's cooldown guide names.
const tooNewTerm = "Fixes too new to install"

// fixAgeNotes are the notes of a project whose fix targets come from the reader and not from a plan.
func fixAgeNotes(p model.Project) (tooNew, unknown string) {
	var young, undated []string
	for _, l := range p.Libraries {
		young = append(young, model.TooNewRows(l)...)
		switch {
		case l.Fix.AgeReason == "":
		case l.Fix.Target != "":
			undated = append(undated, quoted(l.Name+" "+l.Fix.Target))
		default:
			undated = append(undated, "a release of "+quoted(l.Name)+", which has no fix target")
		}
	}
	if len(young) > 0 {
		tooNew = "each of these releases clears advisories, but it is younger than the minimum release age. " + noted(young) + "."
	}
	if len(undated) > 0 {
		unknown = "the publish time of each of these is not known, because Audit could not read it or had already asked for ten releases of the package. So it can be younger than the minimum release age. " + noted(undated) + "."
	}
	return tooNew, unknown
}

// noted joins package lines, bounded, with a count of the rest.
func noted(rows []string) string {
	slices.Sort(rows)
	rows = slices.Compact(rows)
	if len(rows) > maxNotedPackages {
		return strings.Join(rows[:maxNotedPackages], "; ") + fmt.Sprintf("; and %d more", len(rows)-maxNotedPackages)
	}
	return strings.Join(rows, "; ")
}

func quoted(s string) string { return "`" + strings.ReplaceAll(model.CleanText(s), "`", "'") + "`" }

// minimumAge is the saved minimum release age with the exclusions that shorten it for a package,
// which the companion does not state.
func (b bundle) minimumAge(i int, p model.Project, entry *facts.ProjectCandidates) *facts.ReleaseAgeRecord {
	var captured facts.ProjectCandidates
	b.attachReleaseAge(i, p, &captured)
	if captured.ReleaseAge != nil && entry.ReleaseAge != nil && captured.ReleaseAge.Minutes == entry.ReleaseAge.Minutes {
		return captured.ReleaseAge
	}
	return entry.ReleaseAge
}

func tooNewNote(entry *facts.ProjectCandidates, age *facts.ReleaseAgeRecord) string {
	if age == nil {
		return ""
	}
	var remaining []facts.RecommendationCopy
	if entry.Plan != nil {
		remaining = entry.Plan.Remaining
	} else if entry.Recommendations != nil {
		for _, r := range *entry.Recommendations {
			remaining = append(remaining, r.Remaining...)
		}
	}
	var rows []string
	for _, c := range remaining {
		for _, step := range c.NextSteps {
			if step.Action != "upgrade-blocked" {
				continue
			}
			// The release that has to wait: the fix itself, or a new package that it needs.
			name, version, row := step.Package, step.Target, quoted(step.Package+" "+step.Target)
			published, ok := strings.CutPrefix(step.Reason, "release_too_new:")
			if !ok {
				dependency, needs := strings.CutPrefix(step.Reason, "dependency_too_new:")
				fields := strings.Fields(dependency)
				if !needs || len(fields) != 3 {
					continue
				}
				name, version, published = fields[0], fields[1], fields[2]
				row += " needs " + quoted(name+" "+version) + ", which"
			}
			row += " was published " + quoted(published)
			if end := facts.InstallableAt(published, age.MinutesFor(name, version)); end != "" {
				row += " and can be installed from " + quoted(end)
			}
			rows = append(rows, row)
		}
	}
	if len(rows) == 0 {
		return ""
	}
	return "each of these releases clears advisories that stay open, but it, or a new package that it needs, is younger than the minimum release age. " + noted(rows) + "."
}

// pypiRecord is the saved PyPI record of a package, when a build that reads wheels captured it.
func (b bundle) pypiRecord(name string) (freshness.CandidatePackage, bool) {
	if b.candidates == nil {
		return freshness.CandidatePackage{}, false
	}
	record, ok := b.candidates.snapshot.Registries[freshness.RegistryCandidateKey("python", name)]
	return record, ok && record.Reason == ""
}

// servesPython reports whether a release has a wheel for a Python line, and whether that is
// known: a release without any wheel is built from source on every Python.
func servesPython(release freshness.CandidateRelease, line string) (serves, known bool) {
	return model.PythonWheelServes(release.Wheels, line), len(release.Wheels) > 0
}

// wheelNote names the affected packages without a wheel for the Python line that Audit proposes,
// at the version the plan or a next step moves it to, else at the installed one. Audit reads the
// PyPI records of affected packages only.
func (b bundle) wheelNote(entry *facts.ProjectCandidates, installed []publisher.Installed) string {
	if entry.Runtime == nil || len(entry.Runtime.Projections) == 0 {
		return ""
	}
	line := strings.TrimSuffix(entry.Runtime.Recommended, ".x")
	if line == "" {
		return ""
	}
	planned := map[string]string{}
	if entry.Plan != nil {
		for _, action := range entry.Plan.Actions {
			if action.Action != "runtime-upgrade" && action.Target != "" {
				planned[action.Package+"@"+action.Current] = action.Target
			}
		}
		// Release files for several Pythons keep a native package out of the plan's actions, so its
		// target stands in a next step.
		for _, c := range entry.Plan.Remaining {
			for _, step := range c.NextSteps {
				if key := c.Name + "@" + c.Version; step.Package == c.Name && step.Location == c.Location && step.Target != "" && planned[key] == "" {
					planned[key] = cmp.Or(step.ResolvesTo, step.Target)
				}
			}
		}
	}
	var rows []string
	checked, unchecked := map[string]bool{}, map[string]bool{}
	for _, pkg := range installed {
		version := cmp.Or(planned[pkg.Name+"@"+pkg.Version], pkg.Version)
		key := pkg.Name + " " + version
		record, ok := b.pypiRecord(pkg.Name)
		if !ok || !record.WheelsRead {
			unchecked[key] = true
			continue
		}
		serves, known := servesPython(record.Releases[version], line)
		if !known {
			unchecked[key] = true
			continue
		}
		checked[key] = true
		if serves {
			continue
		}
		row := quoted(key)
		if first := firstWithWheel(record, version, line); first != "" {
			row += " (first stable release with one: " + quoted(first) + ")"
		} else if record.Complete {
			row += " (no later stable release has one)"
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return ""
	}
	return fmt.Sprintf("no wheel for Python %s: %s. Without a wheel, pip builds the package from source, which needs a compiler and can fail. Checked %s; not known for %d other.",
		line, noted(rows), plural(len(checked), "package"), len(unchecked))
}

// firstWithWheel is the lowest stable release above version that has a wheel for the line.
func firstWithWheel(record freshness.CandidatePackage, version, line string) string {
	first := ""
	for candidate, release := range record.Releases {
		if release.Ineligible != "" || !model.StablePythonVersion(candidate) {
			continue
		}
		if n, ok := model.ComparePythonVersions(candidate, version); !ok || n <= 0 {
			continue
		}
		if serves, _ := servesPython(release, line); !serves {
			continue
		}
		if n, _ := model.ComparePythonVersions(candidate, first); first == "" || n < 0 {
			first = candidate
		}
	}
	return first
}

var pythonLineStart = regexp.MustCompile(`^(?:>=|==)([0-9.]+)`)

// lowestPython is the lowest release that the project's requires-python admits: 3.8.1 for
// ">=3.8.1,<4.0", where pythonFloor gives the line. It is "" without a readable requires-python.
func (b bundle) lowestPython(i int) string {
	floor := b.pythonFloor(i)
	if strings.Count(floor, ".") != 1 {
		return floor
	}
	_, admitted := model.PythonSpecifierOnLine(b.requiresPython(i), floor)
	if start := pythonLineStart.FindStringSubmatch(admitted); start != nil {
		return start[1]
	}
	return floor
}

// pythonFloorNote names the locked production packages that do not run on the lowest Python the
// project declares. PyPI records exist for affected packages only.
func (b bundle) pythonFloorNote(i int, entry *facts.ProjectCandidates, installed []publisher.Installed) string {
	floor, line := b.lowestPython(i), ""
	if floor == "" && entry.Runtime != nil {
		switch pin, _ := b.declaredPython(i); pin.basis {
		case "exact":
			floor = pin.current
		case "line":
			// A line is installed at its newest patch, so only a package that no release of the
			// line satisfies stands above it.
			floor, line = pin.current, pin.current
		}
	}
	if !model.StablePythonVersion(floor) {
		return ""
	}
	full := floor
	for strings.Count(full, ".") < 2 {
		full += ".0"
	}
	var rows []string
	checked, unchecked := map[string]bool{}, map[string]bool{}
	for _, pkg := range installed {
		if pkg.Scope != "prod" {
			continue
		}
		key := pkg.Name + " " + pkg.Version
		record, _ := b.pypiRecord(pkg.Name)
		requires := record.Releases[pkg.Version].Engines["python_full_version"]
		admits, known := model.MatchPythonSpecifier(full, requires)
		if line != "" && known {
			on, _ := model.PythonSpecifierOnLine(requires, line)
			admits, known = on != model.LineNone, on != model.LineUnknown
		}
		if requires == "" || !known {
			unchecked[key] = true
			continue
		}
		checked[key] = true
		if !admits {
			rows = append(rows, quoted(key)+" needs "+quoted(requires))
		}
	}
	if len(rows) == 0 {
		return ""
	}
	return fmt.Sprintf("the project declares Python %s, but locked production packages do not support it: %s. Checked %s; not known for %d other.",
		quoted(floor), noted(rows), plural(len(checked), "package"), len(unchecked))
}

// nodeFloorNote names the locked production packages that do not run on the Node version the
// project declares, also when another place states the version it uses. yarn.lock records no Node
// requirement, so a Yarn project has no note.
func (b bundle) nodeFloorNote(i int, p model.Project, entry *facts.ProjectCandidates) string {
	declared, lock := b.declaredNode(i), b.Manifest.Projects[i].Lock
	if entry.Runtime == nil || lock == nil || declared.basis != "floor" && declared.basis != "exact" || !model.IsVersion(declared.current) {
		return ""
	}
	requirements, readable := nodeLockRequirements(b.Raw[lock.Path], p.Ecosystem)
	graph, _ := b.lockGraph(i, p)
	if !readable || graph == nil {
		return ""
	}
	prod := map[string]bool{}
	for _, node := range graph.Nodes {
		if node.Scope == "prod" {
			prod[node.Name+" "+node.Version] = true
		}
	}
	var rows []string
	for _, r := range requirements {
		key := r.Package + " " + r.Version
		if admits, known := npm.MatchRange(declared.current, r.Requires); prod[key] && known && !admits {
			rows = append(rows, quoted(key)+" needs "+quoted(r.Requires))
		}
	}
	if len(rows) == 0 {
		return ""
	}
	return "the project declares Node " + quoted(declared.current) + ", but locked production packages do not support it: " + noted(rows) + "."
}
