package cli

import (
	"bytes"
	"cmp"
	"maps"
	"slices"
	"strings"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/pythonset"
	"github.com/zazzcode/zazzles/audit/internal/run"
)

// pinSet looks for one set of versions for the project's requirements files. It is nil when no pin has
// a fix, for a Pipfile.lock, and for a bundle whose run did not search. A live run reads what it needs
// from PyPI; a replay searches again in the saved facts.
func (b bundle) pinSet(i int, p model.Project, inputs []pinnedInput) *model.PinSet {
	pr := b.Manifest.Projects[i]
	if slices.ContainsFunc(pr.Python, func(e pythonRun) bool { return run.PythonLock(e.Source) }) {
		return nil
	}
	files := readPinSets(b, pr, inputs[0].environment, p.Libraries)
	// A line that could not be read may be the pin with the fix.
	if !files.fixed && (files.unread.Reason == "" || !slices.ContainsFunc(p.Libraries, hasFix)) {
		return nil
	}
	if live := b.candidates.live; live != nil {
		live.StartPythonSet()
		b.candidates.snapshot = live.Snapshot()
	}
	if b.candidates.snapshot.PythonSet == nil {
		return nil
	}
	out := model.PinSet{Python: inputs[0].python, Status: model.PinSetNotKnown,
		Changes: []model.PinChange{}, LeftOut: []model.PinLeftOut{}, NotChecked: []model.PinNotChecked{}}
	var declarations pythonDeclarations
	if ref := pr.PythonDeclarations; ref != nil {
		declarations, _ = loadPythonDeclarations(b.Raw[ref.Path])
	}
	switch {
	case files.unread.Reason != "":
		out.Reason, out.Package, out.File, out.Line = files.unread.Reason, files.unread.Package, files.unread.File, files.unread.Line
	case !declarations.PublicDefaults || slices.ContainsFunc(pr.Python, func(e pythonRun) bool { return !b.pinsPublic(e) }):
		out.Reason = model.NeedsNotPublic
	case out.Python == "":
		out.Reason = model.PinPythonUnknown
	default:
		out = b.findPinSet(i, p, files, out.Python)
	}
	for _, in := range inputs {
		out.Inputs = append(out.Inputs, in.name)
	}
	return &out
}

// findPinSet searches on the project's Python. When that one has no set and an upgrade to a newer line
// is due, it searches once more there. The lines that were not checked are those that count on the Python
// of the set.
func (b bundle) findPinSet(i int, p model.Project, today pinSets, python string) model.PinSet {
	find := func(files pinSets, python string) (out model.PinSet) {
		for k := range files.problems {
			files.problems[k].Python, files.problems[k].MinAge, files.problems[k].Now = python, b.candidates.floor, b.assessedTime()
		}
		out = pythonset.FindApart(files.problems, pinFacts{b, p.Libraries}, pythonset.Share)
		out.Python, out.Apart = python, files.apart
		return out
	}
	out := find(today, python)
	base := b.runtimeBaseline(i, "python")
	if out.Status != model.PinSetNone || base.Upgrade == "" || base.Recommended == "" {
		return out
	}
	line := strings.TrimSuffix(base.Recommended, ".x")
	files := readPinSets(b, b.Manifest.Projects[i], lineEnvironment(today.problems[0].Environment, line), p.Libraries)
	if files.unread.Reason != "" {
		return out // What the project installs there is not known.
	}
	if next := find(files, line); next.Status == model.PinSetFound {
		return next
	}
	return out
}

// pinFacts reads PyPI's facts for the search, or the saved ones on a replay.
type pinFacts struct {
	bundle    bundle
	libraries []model.Library
}

func (f pinFacts) Release(name, version string) model.PythonRelease {
	c := f.bundle.candidates
	if c.live != nil {
		c.live.ReadPythonRelease(c.ctx, name, version)
	}
	release, saved := c.snapshot.PythonSet.Releases[freshness.TargetKey(name, version)]
	if !saved {
		release.Reason = "metadata_missing"
	}
	return release
}

func (f pinFacts) Index(name string, advisories bool) pythonset.Index {
	c := f.bundle.candidates
	if c.live != nil {
		c.live.ReadPythonIndex(c.ctx, name, advisories)
	}
	index, saved := c.snapshot.PythonSet.Indexes[name]
	switch {
	case !saved:
		index.Reason = "metadata_missing"
	case advisories && !index.AdvisoriesChecked && index.Reason == "":
		return pythonset.Index{Reason: cmp.Or(index.AdvisoryReason, model.PinAdvisories)}
	}
	return pythonset.Index{Releases: index.Releases, Reason: index.Reason, Affected: func(version string) (affected, known bool) {
		return f.compare(name, version, index.Advisories)
	}}
}

// Affected compares a release with the advisories that the evaluation read for its package. Without them
// it asks as the search does for a pin that has to move.
func (f pinFacts) Affected(name, version string) (affected bool, reason string) {
	c := f.bundle.candidates
	read := c.snapshot.Registries[freshness.RegistryCandidateKey("python", name)]
	if !read.AdvisoriesChecked && read.AdvisoryReason == "" {
		if c.live != nil {
			c.live.ReadPythonIndex(c.ctx, name, true)
		}
		index := c.snapshot.PythonSet.Indexes[name]
		read.Advisories, read.AdvisoriesChecked, read.AdvisoryReason = index.Advisories, index.AdvisoriesChecked, cmp.Or(index.AdvisoryReason, index.Reason)
	}
	if !read.AdvisoriesChecked {
		return false, cmp.Or(read.AdvisoryReason, model.PinAdvisories)
	}
	affected, known := f.compare(name, version, read.Advisories)
	if !known {
		return false, model.PinAdvisoryRange
	}
	return affected, ""
}

// compare says whether one of the published advisories names a release, and whether that could be decided.
func (f pinFacts) compare(name, version string, read []freshness.CandidateAdvisory) (affected, known bool) {
	var published []facts.PackageAdvisory
	for _, a := range read {
		published = append(published, facts.PackageAdvisory{ID: a.ID, Affected: a.Affected})
	}
	affected, known = facts.PythonAffected(versionPolicy("python"), published, version)
	// The audit tool can know a range or an advisory that OSV does not have.
	for _, l := range f.libraries {
		if l.Name != name {
			continue
		}
		for _, a := range l.Advisories {
			if a.PythonFix != nil && a.PythonFix.Holds(version) {
				return true, true
			}
			if slices.ContainsFunc(a.IDs, func(id string) bool { return slices.Contains(l.Fix.Unresolved, id) }) &&
				!slices.ContainsFunc(read, func(o freshness.CandidateAdvisory) bool { return slices.Contains(a.IDs, o.ID) }) {
				known = known && affected // No source names a release that fixes it.
			}
		}
	}
	return affected, known
}

// pinSets is what the requirements files of a project say: one problem for the search, or one for each file
// that no other one includes, and in apart the packages because of which.
type pinSets struct {
	problems []pythonset.Problem
	apart    []model.PinApart
	fixed    bool // a pin has a fix
	unread   model.PinSet
}

// readPinSets reads the files as one environment. Files that state two versions of one package cannot be one:
// pip refuses them together. Then each file that no other one includes is an environment of its own, with its
// includes and constraints. A file that another one names only with -c is installed by itself too. No name of a
// file decides this.
func readPinSets(b bundle, pr projectRun, environment map[string]string, libraries []model.Library) pinSets {
	all := readPinFiles(b, pr, environment)
	out := pinSets{fixed: all.addFixes(libraries), unread: all.unread, problems: []pythonset.Problem{all.problem}}
	first := firstInputs(pr.Python, func(a, b pythonRun) bool { return all.installed[a.Source][b.Source] })
	if all.unread.Reason != model.PinTwoVersions || len(first) < 2 {
		return out
	}
	out = pinSets{}
	for _, entry := range first {
		one := pr
		one.Python = []pythonRun{entry}
		files := readPinFiles(b, one, environment)
		out.fixed = files.addFixes(libraries) || out.fixed
		if out.unread.Reason == "" {
			out.unread = files.unread
		}
		out.problems = append(out.problems, files.problem)
	}
	out.apart = apart(first, out.problems)
	return out
}

// apart names each package with different versions, and the files that state one of them.
func apart(files []pythonRun, problems []pythonset.Problem) (out []model.PinApart) {
	stated, versions := map[string][]string{}, map[string]map[string]bool{}
	for i, p := range problems {
		for _, pin := range p.Pins {
			if versions[pin.Name] == nil {
				versions[pin.Name] = map[string]bool{}
			}
			versions[pin.Name][model.PythonVersionKey(pin.Version)] = true
			stated[pin.Name] = append(stated[pin.Name], files[i].Source)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(versions)) {
		if len(versions[name]) > 1 {
			out = append(out, model.PinApart{Package: name, Files: stated[name]})
		}
	}
	return out
}

// firstInputs are the inputs that no other one includes. Of inputs that include each other it takes the first.
func firstInputs(inputs []pythonRun, installs func(a, b pythonRun) bool) (out []pythonRun) {
	includes := func(a, b pythonRun) bool { return a.Source != b.Source && installs(a, b) }
	for i, entry := range inputs {
		included := false
		for k, other := range inputs {
			included = included || includes(other, entry) && (k < i || !includes(entry, other))
		}
		if !included {
			out = append(out, entry)
		}
	}
	return out
}

// pinFiles is what files that are installed together say, as a problem for the search.
type pinFiles struct {
	problem pythonset.Problem
	// unread is the first line or file that keeps Audit from knowing what the project installs.
	unread model.PinSet
	// installed has, for each input, the files whose lines it installs. The others are its constraints.
	installed map[string]map[string]bool
}

// readPinFiles reads every line of the files with its number. A condition is decided in environment. A file that
// one of the inputs installs is a constraint for none of them: its lines hold for all in any case.
func readPinFiles(b bundle, pr projectRun, environment map[string]string) pinFiles {
	out := pinFiles{problem: pythonset.Problem{Environment: environment}, installed: map[string]map[string]bool{}}
	sources, installed, seen := map[string][]byte{}, map[string]bool{}, map[string]bool{}
	for _, entry := range pr.Python {
		for _, source := range entry.Sources {
			sources[source.Source] = bytes.TrimPrefix(b.Raw[source.Raw.Path], []byte("\xef\xbb\xbf"))
		}
		out.installed[entry.Source] = run.InstalledRequirements(entry.Source, sources)
		for name, is := range out.installed[entry.Source] {
			installed[name] = installed[name] || is
		}
	}
	var unread []string
	for _, entry := range pr.Python {
		// An input whose audit failed still has its text.
		switch {
		case entry.Snapshot == nil && entry.Status == "failed":
			unread = append(unread, entry.Source)
		case entry.Snapshot == nil:
			out.problem.NotChecked = append(out.problem.NotChecked, model.PinNotChecked{File: entry.Source, Reason: model.PinNoPins})
		}
		for _, source := range entry.Sources {
			if seen[source.Source] {
				continue
			}
			seen[source.Source] = true
			for n, text := range strings.Split(string(run.LF(sources[source.Source])), "\n") {
				text = strings.TrimSpace(text)
				line := pinLine{file: source.Source, number: n + 1, constraint: !installed[source.Source], hashes: strings.Contains(text, "--hash"), text: pinEnd.ReplaceAllString(text, "")}
				k := slices.IndexFunc(entry.NotAudited, func(l model.UnauditedLine) bool { return l.File == line.file && l.Line == line.number })
				switch {
				case text == "" || text[0] == '#':
				case strings.HasSuffix(text, "\\"):
					out.stop(model.PinLineContinued, "", line.file, line.number)
				case k >= 0:
					out.addUnaudited(line, entry.NotAudited[k])
				case text[0] != '-':
					out.addPin(line)
				}
			}
		}
	}
	if len(unread) > 0 {
		out.stop(model.PinInputUnread, "", unread[0], 0) // A line that names the file says more.
	}
	return out
}

type pinLine struct {
	file, text string
	number     int
	constraint bool
	hashes     bool
}

func (f *pinFiles) stop(reason, name, file string, line int) {
	if f.unread.Reason == "" {
		f.unread = model.PinSet{Reason: reason, Package: name, File: file, Line: line}
	}
}

// requirement reads the line. applies is false when its condition is false on the project's Python.
func (f *pinFiles) requirement(line pinLine) (r model.PythonRequirement, condition string, applies bool) {
	r, ok := model.ParsePythonRequirement(line.text)
	if !ok || r.Extras && len(r.ExtraNames) == 0 {
		f.stop(model.PinLineUnread, "", line.file, line.number)
		return r, "", false
	}
	condition, applies = f.applies(r.Marker)
	return r, condition, applies
}

// applies decides the condition of a line on the project's Python. One that cannot be decided counts as
// true, and is returned.
func (f *pinFiles) applies(marker string) (condition string, applies bool) {
	on, known := model.PythonMarker(marker, f.problem.Environment)
	if !known {
		condition = marker
	}
	return condition, on || !known
}

func (f *pinFiles) addUnaudited(line pinLine, l model.UnauditedLine) {
	name := model.PythonPackage(l.Package)
	switch l.Kind {
	case model.LineInclude:
		f.stop(model.PinIncludeUnread, "", line.file, line.number)
	case model.LineVCS, model.LineURL, model.LinePath:
		// A semicolon inside the address leaves no condition that can be decided.
		_, marker, _ := strings.Cut(line.text, ";")
		if _, applies := f.applies(strings.TrimSpace(marker)); !applies {
			return
		}
		if name != "" {
			f.problem.Elsewhere = append(f.problem.Elsewhere, name)
		}
		f.problem.NotChecked = append(f.problem.NotChecked, model.PinNotChecked{Package: name, File: line.file, Line: line.number, Reason: model.PinAddress})
	case model.LineUnpinned, model.LineConstraint:
		r, condition, applies := f.requirement(line)
		if r.Name != name {
			f.stop(model.PinLineUnread, name, line.file, line.number)
		} else if applies {
			f.problem.Lines = append(f.problem.Lines, pythonset.Line{Name: name, Range: r.Specifier, Extras: r.ExtraNames,
				Constraint: line.constraint, Condition: condition, File: line.file, Number: line.number})
		}
	default:
		f.stop(model.PinLineUnread, name, line.file, line.number)
	}
}

// addPin adds a line with an exact version, or its extras to the pin that another line has.
func (f *pinFiles) addPin(line pinLine) {
	r, condition, applies := f.requirement(line)
	if !applies {
		return
	}
	version := strings.TrimSpace(strings.TrimPrefix(r.Specifier, "=="))
	if !model.IsPythonVersion(version) {
		f.stop(model.PinLineUnread, r.Name, line.file, line.number)
		return
	}
	if line.constraint {
		r.ExtraNames = nil // pip ignores them.
	}
	pins, at := f.problem.Pins, model.PinLine{File: line.file, Line: line.number, Hashes: line.hashes}
	k := slices.IndexFunc(pins, func(p pythonset.Pin) bool { return p.Name == r.Name })
	if k < 0 {
		f.problem.Pins = append(pins, pythonset.Pin{Name: r.Name, Version: version, Extras: r.ExtraNames, Constraint: line.constraint, Condition: condition, At: []model.PinLine{at}})
		return
	}
	if same, known := model.ComparePythonVersions(pins[k].Version, version); !known || same != 0 {
		f.stop(model.PinTwoVersions, r.Name, line.file, line.number)
		return
	}
	pins[k].Extras, pins[k].At = append(pins[k].Extras, r.ExtraNames...), append(pins[k].At, at)
	if !line.constraint {
		if pins[k].Constraint || condition == "" {
			pins[k].Condition = condition
		}
	}
	pins[k].Constraint = pins[k].Constraint && line.constraint
}

// hasFix reports whether Audit names a release of the package itself for its advisories.
func hasFix(l model.Library) bool {
	return (l.Fix.Package == "" || l.Fix.Package == l.Name) && model.IsPythonVersion(l.Fix.Target)
}

// addFixes marks each pin with an advisory, and gives it the release that Audit names for that. It reports
// whether one has such a release.
func (f *pinFiles) addFixes(libraries []model.Library) bool {
	any := false
	for _, l := range libraries {
		for k := range f.problem.Pins {
			pin := &f.problem.Pins[k]
			if recordKey("python", pin.Name, pin.Version) != recordKey("python", l.Name, l.Version) {
				continue
			}
			if pin.Affected = pin.Affected || len(l.Advisories) > 0; pin.Constraint || !hasFix(l) {
				continue
			}
			any, pin.Fix, pin.Rank = true, l.Fix.Target, len(depdigest.Bands)
			for _, a := range l.Advisories {
				pin.Rank = min(pin.Rank, depdigest.BandRank(depdigest.NormalBand(cmp.Or(model.AdvisoryBand(a), a.Severity))))
			}
		}
	}
	return any
}

// lineEnvironment is the environment of a release line in the place of the project's own Python.
func lineEnvironment(environment map[string]string, line string) map[string]string {
	out := map[string]string{"python_version": line, "python_full_version": model.LinePrefix + line}
	for key, value := range environment {
		if _, set := out[key]; !set {
			out[key] = value
		}
	}
	return out
}
