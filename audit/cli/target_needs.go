package cli

import (
	"bytes"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	python "github.com/zazzcode/zazzles/audit/internal/parse/python"
	"github.com/zazzcode/zazzles/audit/internal/pythonset"
	"github.com/zazzcode/zazzles/audit/internal/run"
)

// attachTargetNeeds says which pins of a requirements file or Pipfile.lock exclude what a
// recommended release requires. It runs after every recommendation is made and changes none. A live
// run with remediation facts asks PyPI once for each recommended release; a replay uses the saved
// answers. A project of another lockfile gets nothing: its package manager resolves the versions.
func (b bundle) attachTargetNeeds(f *model.Findings) {
	for i := range f.Projects {
		f.Projects[i].RequiresMoves, f.Projects[i].PinSet = nil, nil
	}
	if b.candidates == nil || b.candidates.evaluator != recommendationEvaluator {
		return
	}
	tries := pythonset.Tries
	for i := range f.Projects {
		p := &f.Projects[i]
		if p.Ecosystem != "python" || p.Status == "excluded" || i >= len(b.Manifest.Projects) {
			continue
		}
		inputs := b.pinnedInputs(i)
		if len(inputs) == 0 {
			continue
		}
		installed, _ := b.installedPackages(i, f.Scope)
		public := func(name string) bool {
			found := false
			for _, row := range installed {
				if row.Name == name && !row.Public {
					return false
				}
				found = found || row.Name == name
			}
			return found
		}
		for _, l := range p.Libraries {
			var targets []string
			if l.Fix.Package == "" || l.Fix.Package == l.Name {
				targets = append(targets, l.Fix.Target)
			}
			targets = append(targets, strings.Split(l.PlanTarget, ", ")...)
			slices.Sort(targets)
			for _, target := range slices.Compact(targets) {
				if !model.IsPythonVersion(target) {
					continue
				}
				for _, in := range inputs {
					for _, pin := range in.pins {
						if pin.constraint != "" || recordKey("python", pin.name, pin.version) != recordKey("python", l.Name, l.Version) {
							continue
						}
						if on, known := model.PythonMarker(pin.marker, in.environment); known && !on {
							continue
						}
						answer, asked := b.targetRequirements(pin.name, target, public(pin.name))
						if !asked {
							continue
						}
						p.RequiresMoves = addTargetNeeds(p.RequiresMoves, in.needs(pin, target, answer))
					}
				}
			}
		}
		p.PinSet = b.pinSet(i, *p, inputs, &tries)
	}
}

// targetRequirements is the one place that asks for the requirements of a recommended release.
// asked is false for a bundle of an earlier build, which has no such answers.
func (b bundle) targetRequirements(name, target string, public bool) (answer freshness.TargetRequirements, asked bool) {
	s := b.candidates
	if s.live != nil {
		// A name that is not public creates no request; the empty list still marks a new bundle.
		if public {
			s.live.ReadTargetRequirements(s.ctx, name, target)
		} else {
			s.live.ReadTargetRequirements(s.ctx, "", "")
		}
		s.snapshot = s.live.Snapshot()
	}
	if s.snapshot.TargetRequirements == nil {
		return answer, false
	}
	if !public {
		return freshness.TargetRequirements{Reason: model.NeedsNotPublic}, true
	}
	answer, saved := s.snapshot.TargetRequirements[freshness.TargetKey(name, target)]
	if !saved {
		answer.Reason = "metadata_missing"
	}
	return answer, true
}

// addTargetNeeds adds the needs of one input, or its name to equal needs of another input.
func addTargetNeeds(list []model.TargetNeeds, n model.TargetNeeds) []model.TargetNeeds {
	for i := range list {
		same := n
		same.Inputs = list[i].Inputs
		if reflect.DeepEqual(same, list[i]) {
			if !slices.Contains(list[i].Inputs, n.Inputs[0]) {
				list[i].Inputs = append(list[i].Inputs, n.Inputs[0])
			}
			return list
		}
	}
	return append(list, n)
}

// pinnedInput is a requirements file or Pipfile.lock with what it says about each package.
type pinnedInput struct {
	name, python string
	environment  map[string]string
	pins         []inputPin
	// incomplete marks a line whose package, version or condition is not certain, or an include
	// that was not read.
	incomplete bool
}

type inputPin struct {
	name, marker, constraint string
	// version is empty for a line without an exact version.
	version string
	extras  []string
}

// pinnedInputs reads the project's flat Python inputs. The conditions are decided on the
// project's own Python, not on the interpreter and platform that ran the audit.
func (b bundle) pinnedInputs(i int) []pinnedInput {
	var out []pinnedInput
	pr := b.Manifest.Projects[i]
	version, line := "", false
	if base := b.runtimeBaseline(i, "python"); base != nil && (base.CurrentBasis == "exact" || base.CurrentBasis == "line") {
		version, line = base.Current, base.CurrentBasis == "line" || strings.Count(base.Current, ".") < 2
	}
	for _, entry := range pr.Python {
		if entry.Snapshot == nil || run.PythonLock(entry.Source) && entry.Source != "Pipfile.lock" {
			continue
		}
		in := pinnedInput{name: entry.Source, python: version}
		read := func(name string, data []byte) python.ProjectionGraph {
			return python.CopyGraphForProjection(name, data, nil, nil, false, nil, entry.Scope)
		}
		snapshot := b.Raw[entry.Snapshot.Path]
		if entry.Source != "Pipfile.lock" {
			snapshot = plainPins(snapshot)
		}
		graph := read(entry.Source, snapshot)
		in.environment = graph.Environment
		// The baseline weighs the lockfile's own Python against the project's other declarations.
		delete(in.environment, "python_version")
		delete(in.environment, "python_full_version")
		switch {
		case version != "" && line:
			in.environment["python_version"], in.environment["python_full_version"] = version, model.LinePrefix+version
		case version != "":
			model.BindPythonVersion(in.environment, version)
		}
		in.add(graph, "")
		in.incomplete = in.incomplete || graph.Unread
		constraints := map[string]bool{}
		if entry.Source != "Pipfile.lock" {
			in.addUnread(snapshot, "")
			sources := map[string][]byte{}
			for _, source := range entry.Sources {
				sources[source.Source] = bytes.TrimPrefix(b.Raw[source.Raw.Path], []byte("\xef\xbb\xbf"))
			}
			installed := run.InstalledRequirements(entry.Source, sources)
			// A pin of a constraints file is not in the snapshot, and pip obeys it.
			for _, source := range entry.Sources {
				if installed[source.Source] {
					continue
				}
				constraints[source.Source] = true
				data := plainPins(sources[source.Source])
				in.add(read(source.Source, data), source.Source)
				in.addUnread(data, source.Source)
			}
		}
		for _, l := range entry.NotAudited {
			name := model.PythonPackage(l.Package)
			line := inputPin{name: name}
			if constraints[l.File] {
				line.constraint = l.File
			}
			if name != "" {
				in.pins = append(in.pins, line)
			}
			// The name of a line with a code host can be the repository's, not the package's.
			in.incomplete = in.incomplete || name == "" || l.Host != "" || l.Kind == model.LineInclude
		}
		out = append(out, in)
	}
	return out
}

func (in *pinnedInput) add(graph python.ProjectionGraph, constraint string) {
	for _, e := range slices.Concat(graph.Flat, graph.Unlisted) {
		if constraint != "" && slices.ContainsFunc(in.pins, func(p inputPin) bool {
			return p.name == e.Name && p.version == e.Version && p.marker == e.Marker
		}) {
			continue
		}
		var extras []string
		for _, name := range e.ExtraNames {
			extra := model.PythonExtra(name)
			extras, in.incomplete = append(extras, extra), in.incomplete || extra == ""
		}
		slices.Sort(extras)
		in.pins = append(in.pins, inputPin{name: e.Name, version: e.Version, marker: e.Marker, constraint: constraint, extras: slices.Compact(extras)})
	}
}

// addUnread names the pins that the graph reader leaves out, such as one with a condition or a
// version that Audit cannot read.
func (in *pinnedInput) addUnread(data []byte, constraint string) {
	for _, line := range run.ConfigLines(data) {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' || line[0] == '-' || !strings.Contains(line, "==") {
			continue
		}
		r, ok := model.ParsePythonRequirement(line)
		if !ok {
			in.incomplete = true
		} else if version, exact := strings.CutPrefix(r.Specifier, "=="); exact && !slices.ContainsFunc(in.pins, func(p inputPin) bool {
			return p.name == r.Name && p.marker == r.Marker && p.version == strings.TrimSpace(version)
		}) {
			in.pins = append(in.pins, inputPin{name: r.Name, marker: r.Marker, constraint: constraint})
		}
	}
}

// pinEnd starts what a requirements line holds after the requirement: hashes, options or a
// comment. A file with a continued line is never proven public, so its pins are not compared.
var pinEnd = regexp.MustCompile(`[ \t]+(?:--|#).*`)

func plainPins(data []byte) []byte {
	lines := run.ConfigLines(data)
	for i := range lines {
		lines[i] = pinEnd.ReplaceAllString(strings.TrimSpace(lines[i]), "")
	}
	return []byte(strings.Join(lines, "\n"))
}

// needs compares what the release requires with the other pins of the input.
func (in pinnedInput) needs(pin inputPin, target string, answer freshness.TargetRequirements) model.TargetNeeds {
	out := model.TargetNeeds{Inputs: []string{in.name}, Package: pin.name, Version: pin.version, Extras: pin.extras, Target: target,
		Python: in.python, Status: model.NeedsKnown}
	if answer.Requirements == nil {
		out.Status, out.Reason = model.NeedsUnknown, answer.Reason
		return out
	}
	if in.incomplete {
		out.Status, out.Reason = model.NeedsPartial, model.NeedsInputIncomplete
	}
	var requirements []model.PythonRequirement
	for _, text := range *answer.Requirements {
		r, _ := model.ParsePythonRequirement(text)
		requirements = append(requirements, r)
	}
	// An extra can bundle others by naming its own package: all = ["app[redis]"]. possible also
	// has the extras of a bundle whose condition is not decided.
	bundled := func(undecided bool) []string {
		extras := slices.Clone(pin.extras)
		for n := -1; n != len(extras); {
			n = len(extras)
			for _, r := range requirements {
				on, known := model.PythonRequirementActive(r.Marker, in.environment, extras)
				if r.Name != pin.name || !on && (known || !undecided) {
					continue
				}
				for _, extra := range r.ExtraNames {
					if !slices.Contains(extras, extra) {
						extras = append(extras, extra)
					}
				}
			}
		}
		return extras
	}
	extras, possible := bundled(false), bundled(true)
	for _, r := range requirements {
		active, known := model.PythonRequirementActive(r.Marker, in.environment, extras)
		if known && !active {
			on, decided := model.PythonRequirementActive(r.Marker, in.environment, possible)
			known = decided && !on
		}
		if r.Name == pin.name || known && !active {
			continue
		}
		for _, other := range in.pins {
			if other.name != r.Name {
				continue
			}
			move := model.NeedsMove{Package: r.Name, Range: r.Specifier, Pinned: other.version, Constraint: other.constraint, Marker: r.Marker}
			on, decided := model.PythonMarker(other.marker, in.environment)
			fits, comparable := model.MatchPythonSpecifier(other.version, r.Specifier)
			switch {
			case decided && !on, comparable && fits, r.Specifier == "*":
				continue
			case other.version == "":
				move.Reason = model.MoveNoExactVersion
			case !comparable:
				move.Reason = model.MoveNotComparable
			case !known:
				move.Reason = model.MoveConditionUnknown
			case !decided:
				move.Reason = model.MovePinUnknown
			}
			if move.Reason != "" {
				out.Status = model.NeedsPartial
			}
			if !slices.Contains(out.Moves, move) {
				out.Moves = append(out.Moves, move)
			}
		}
	}
	return out
}
