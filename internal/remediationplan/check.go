package remediationplan

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// The closed sets that a caller's words are checked against.
var (
	sources   = []string{SourceRows, SourcePlanActions, SourcePlanner, SourceNone}
	kinds     = []string{KindRemove, KindChange, KindRefresh}
	forcings  = []string{ForcedYes, ForcedNo, ForcedNotKnown}
	lines     = []string{LineInside, LineLeaves, LineNotStated, LineNoValue}
	forms     = []string{InstalledLockfile, InstalledPackageDigest}
	states    = []string{RuntimeMet, RuntimeNeeded, RuntimeNotVerified}
	changes   = []string{ChangeRaise, ChangeBuild}
	upgrades  = []string{"", UpgradeEnded, UpgradeWithinLimit, UpgradeNeededByStep}
	statuses  = []string{StatusSupported, StatusEnding, StatusEOL, StatusUnknown}
	countable = []string{OfAffectedCopies, OfPackages}
	bases     = []string{BasisEvaluated, BasisCredited, BasisNotKnown}
	checks    = []string{CheckInput, CheckRuntime, CheckUnits, CheckNeeds, CheckBalance}
	reasons   = []string{ReasonPackageManagerDecides, ReasonValueNotRead, ReasonLineNotStated, ReasonRuntimeNotStated,
		ReasonRuntimeRequirementUnknown, ReasonRuntimeRequirementNotSaved, ReasonRuntimeAboveTarget,
		ReasonPublisherNotRead, ReasonClearsUnconfirmed, ReasonCanBeRefused, ReasonJudgedWithWholePlan, ReasonRangeNotRead, ReasonListCut,
		ReasonBesideNotBalanced, ReasonRangeJudgedBeforePlan, ReasonCommandCoversMore, ReasonDeclarationCovers, ReasonCountNotWorkedOut}
	noPlanReasons = []string{NoPlanProjectNotAudited, NoPlanNothingAffected, NoPlanEvaluationUnsupported,
		NoPlanRecommendationsNotComputed, NoPlanDigestUnbalanced, NoPlanPinsWithoutOrder, NoPlanNoStepFound,
		NoPlanNotPlaced, NoPlanEvidenceIncomplete}
)

// failed is the reason of a project that a check refuses.
func failed(check, look string) *Open {
	return &Open{About: check, Reason: NoPlanNotPlaced, Look: look}
}

// label names a step with its source and the first file that it is known to edit.
func label(s Step) string {
	name := fmt.Sprintf("step %s of %s", s.ID, s.Source)
	if i := slices.IndexFunc(s.Edits, func(e Edit) bool { return e.File != "" }); i >= 0 {
		name += " (" + s.Edits[i].File + ")"
	}
	return name
}

// checkInput refuses facts that break the form of the record.
func checkInput(in ProjectInput) *Open {
	problem := factsProblem(in)
	switch {
	case problem != "":
	case in.NoPlan != nil:
		problem = noPlanProblem(in)
	case in.Source == SourceNone:
		problem = "the plan: its steps have no source"
	case len(in.Plan.Steps)+len(in.Runtimes) == 0:
		problem = "the plan: it has no step, and no reason says why"
	default:
		problem = planProblem(in, in.Plan)
		if problem == "" && in.OptionA != nil {
			problem = planProblem(in, *in.OptionA)
		}
	}
	if problem != "" {
		return failed(CheckInput, problem)
	}
	return nil
}

func factsProblem(in ProjectInput) string {
	if !slices.Contains(sources, in.Source) {
		return fmt.Sprintf("its source is %q", in.Source)
	}
	if problem := countProblem(in.Affected, in.Affected.Of); problem != "" {
		return "the affected count: " + problem
	}
	seen := map[string]bool{}
	for _, r := range in.Runtimes {
		problem := runtimeProblem(r)
		if seen[r.ID] {
			problem = "its ID is used twice"
		}
		if problem != "" {
			return fmt.Sprintf("runtime %s of %s: %s", r.ID, r.Source, problem)
		}
		seen[r.ID] = true
	}
	if problem := openProblem(in.Open); problem != "" {
		return problem
	}
	return ""
}

func noPlanProblem(in ProjectInput) string {
	if len(in.Plan.Steps) > 0 || in.OptionA != nil {
		return "the plan: it has steps beside a reason for no plan"
	}
	why := *in.NoPlan
	about := why.About == AboutPlan
	if why.Reason == NoPlanNotPlaced {
		about = slices.Contains(checks, why.About)
	}
	if !about || !slices.Contains(noPlanReasons, why.Reason) || why.Look == "" {
		return fmt.Sprintf("the plan: about %q, reason %q, look %q", why.About, why.Reason, why.Look)
	}
	return ""
}

func planProblem(in ProjectInput, p PlanInput) string {
	if problem := countProblem(p.Cleared, in.Affected.Of); problem != "" {
		return "the cleared count: " + problem
	}
	ids := map[string]bool{}
	for _, s := range p.Steps {
		problem := stepProblem(in, s)
		switch {
		case s.ID == "":
			problem = "it has no ID"
		case ids[s.ID]:
			problem = "its ID is used twice"
		}
		if problem != "" {
			return label(s) + ": " + problem
		}
		ids[s.ID] = true
	}
	// A common step has what either plan says of it, also about a step of one option.
	both := in.Plan.Steps
	if in.OptionA != nil {
		both = slices.Concat(both, in.OptionA.Steps)
	}
	for _, s := range p.Steps {
		for _, need := range s.Needs {
			if !ids[need] {
				return fmt.Sprintf("%s: it needs %q, which is no step of its plan", label(s), need)
			}
		}
		for _, id := range s.OrderUnknown {
			// Nothing stands on a forced version as a precaution, because each of those can be refused alone.
			ordinary := func(o Step) bool { return o.ID == id && !isForced(o) }
			if isForced(s) || id == s.ID || !slices.ContainsFunc(both, ordinary) {
				return fmt.Sprintf("%s: its order to %q is not known, and the two are no ordinary steps of the project", label(s), id)
			}
		}
	}
	return ""
}

func stepProblem(in ProjectInput, s Step) string {
	if problem := outside(
		word{"kind", s.Kind, kinds}, word{"forced", s.Forced, forcings}, word{"line", s.Line, lines},
		word{"installed_after.form", s.InstalledAfter.Form, forms}, word{"runtime.state", s.Runtime.State, states},
	); problem != "" {
		return problem
	}
	if s.Source == "" || s.Name == "" {
		return "it has no source or no name"
	}
	if len(s.Edits) == 0 {
		return "it has no edit"
	}
	if problem := removalProblem(s); problem != "" {
		return problem
	}
	var file, before, after, target, moves, moveLine bool
	for _, e := range s.Edits {
		if e.Value == "" || e.Absent && e.Before != "" {
			return fmt.Sprintf("its edit of %q names no value, or a text for a value that is not there", e.Value)
		}
		file = file || e.File == ""
		before = before || !e.Absent && e.Before == ""
		after = after || !e.Removes && e.After == ""
		target = target || !e.Removes && e.Target == ""
	}
	for _, m := range s.Moves {
		if m.Name == "" || !slices.Contains(lines, m.Line) {
			return fmt.Sprintf("its move of %q has line %q", m.Name, m.Line)
		}
		moves = moves || m.From == "" || m.To == ""
		moveLine = moveLine || m.Line == LineNotStated
	}
	waits := s.Runtime.State == RuntimeNeeded
	known := func(r Runtime) bool { return r.ID == s.Runtime.Runtime }
	if (waits || s.Runtime.Runtime != "") && !slices.ContainsFunc(in.Runtimes, known) {
		return fmt.Sprintf("it waits for runtime %q, which the project does not have", s.Runtime.Runtime)
	}
	if problem := countProblem(s.Clears, in.Affected.Of); problem != "" {
		return "its credit: " + problem
	}
	if problem := openProblem(s.Open); problem != "" {
		return problem
	}
	return unexplained(s.Open,
		missing{"forced", s.Forced == ForcedNotKnown},
		missing{"line", in.VersionsStateLines && s.Line == LineNotStated},
		missing{"edits.file", file}, missing{"edits.before", before},
		missing{"edits.after", after}, missing{"edits.target", target},
		missing{"moves", moves || len(s.Moves) == 0},
		missing{"moves.line", in.VersionsStateLines && moveLine},
		missing{"installed_after.file", s.InstalledAfter.Form == InstalledLockfile && s.InstalledAfter.File == ""},
		missing{"installed_after.digest", s.InstalledAfter.Digest == ""},
		missing{"runtime", s.Runtime.State == RuntimeNotVerified},
		missing{"runtime.requires", waits && s.Runtime.Requires == ""})
}

// removalProblem says what a removing edit is: it takes away a value that is there, and writes no
// text and no release. A step of which every edit removes is a removal, and no other step is one.
func removalProblem(s Step) string {
	writes := false
	for _, e := range s.Edits {
		if e.Removes && (e.Absent || e.After != "" || e.Target != "") {
			return fmt.Sprintf("its edit removes %q, which is not there or gets a text or a release", e.Value)
		}
		writes = writes || !e.Removes
	}
	switch removal := s.Kind == KindRemove; {
	case removal == writes:
		return fmt.Sprintf("its kind is %q, and a step is a removal when every edit removes its value, and only then", s.Kind)
	case removal && s.Line != LineNoValue:
		return fmt.Sprintf("it is a removal, and its line is %q", s.Line)
	}
	return ""
}

func runtimeProblem(r Runtime) string {
	if problem := outside(word{"change", r.Change, changes}, word{"upgrade", r.Upgrade, upgrades}, word{"line_status", r.LineStatus, statuses},
		word{"publisher_status", r.PublisherStatus, statuses}); problem != "" {
		return problem
	}
	if r.ID == "" || r.Name == "" || r.Source == "" {
		return "it has no ID, no name or no source"
	}
	if r.StatedFile != "" && !InProject(r.StatedFile) {
		return fmt.Sprintf("stated_file is %q", r.StatedFile)
	}
	build := r.Change == ChangeBuild
	if build && r.TargetLine != r.Line {
		return "it changes the build and does not keep the line"
	}
	if problem := openProblem(r.Open); problem != "" {
		return problem
	}
	return unexplained(r.Open,
		missing{"line", r.Line == ""}, missing{"target_line", !build && r.TargetLine == ""},
		missing{"publisher", r.Publisher == ""}, missing{"target_publisher", build && r.TargetPublisher == ""})
}

// countProblem checks a count of a project that counts in of.
func countProblem(c Count, of string) string {
	if problem := outside(word{"of", c.Of, countable}, word{"basis", c.Basis, bases}); problem != "" {
		return problem
	}
	switch {
	case c.Of != of:
		return fmt.Sprintf("it counts %s in a project that counts %s", c.Of, of)
	case (c.Value == nil) != (c.Basis == BasisNotKnown) || c.Value != nil && *c.Value < 0:
		return "its value does not fit its basis " + c.Basis
	case (c.Value == nil) != (c.Open != nil):
		return "a value stands beside an open entry, or neither does"
	case c.Open != nil:
		return openProblem([]Open{*c.Open})
	}
	return ""
}

func openProblem(open []Open) string {
	for _, o := range open {
		if o.About == "" || o.Look == "" || !slices.Contains(reasons, o.Reason) {
			return fmt.Sprintf("an open entry about %q has reason %q and look %q", o.About, o.Reason, o.Look)
		}
	}
	return ""
}

// word is a value that must stand in a closed set.
type word struct {
	field, value string
	set          []string
}

func outside(words ...word) string {
	for _, w := range words {
		if !slices.Contains(w.set, w.value) {
			return fmt.Sprintf("%s is %q", w.field, w.value)
		}
	}
	return ""
}

// missing says whether a field has no value.
type missing struct {
	about string
	is    bool
}

// unexplained names the first field that has neither a value nor an open entry.
func unexplained(open []Open, fields ...missing) string {
	for _, f := range fields {
		if f.is && !slices.ContainsFunc(open, func(o Open) bool { return o.About == f.about }) {
			return f.about + " is open and no entry says why"
		}
	}
	return ""
}

// checkCredits compares the count of a plan with the credits of its steps, when
// the count is a sum of credits and every credit is known.
func checkCredits(p PlanInput) *Open {
	sum := sumOf(p.Steps, p.Cleared.Of, "clears")
	if p.Cleared.Basis != BasisCredited || sum.Value == nil || *sum.Value == *p.Cleared.Value {
		return nil
	}
	return failed(CheckBalance, fmt.Sprintf("the steps are credited with %d and the plan with %d", *sum.Value, *p.Cleared.Value))
}

// checkUnits refuses units that lose or repeat a step, or in which a step
// stands without something that it needs below it.
func checkUnits(steps []Step, units []Unit) *Open {
	g := newGraph(steps)
	type spot struct{ unit, position int }
	at := make([]spot, len(steps))
	for i := range at {
		at[i].unit = -1
	}
	index := map[string]int{}
	parent := make([]int, len(units))
	for u, unit := range units {
		parent[u] = -1
		if p, ok := index[unit.Parent]; ok {
			parent[u] = p
		}
		index[unit.ID] = u
		for position, id := range unit.Steps {
			i, ok := g.index[stepKey{unit.Place, id}]
			if !ok || at[i].unit >= 0 {
				return failed(CheckBalance, fmt.Sprintf("step %s of unit %s is in no plan or stands twice", id, unit.ID))
			}
			at[i] = spot{u, position}
		}
	}
	var all []int
	for i, s := range steps {
		if at[i].unit < 0 {
			return failed(CheckBalance, label(s)+" stands in no unit")
		}
		all = append(all, i)
	}
	// The steps that a step needs are asked first, so the one that is named is the
	// one whose own need is not met.
	for _, i := range g.order(all) {
		for need, needs := range g.all[i] {
			if !needs {
				continue
			}
			above, below := at[i], at[need]
			holds := above.unit == below.unit && (below.position < above.position || g.all[need][i])
			for u := parent[above.unit]; u >= 0 && !holds; u = parent[u] {
				holds = u == below.unit
			}
			if !holds {
				return failed(CheckNeeds, fmt.Sprintf("%s: %s, which it needs, is not below it", label(steps[i]), label(steps[need])))
			}
		}
	}
	return nil
}

// readWhole reads a saved object of which every key is always written, apart from those that the types
// leave out when they are empty. A key that the types do not have is refused, and so is a value that is
// missing, null where the types have no null, or written although the types would leave it out.
func readWhole(data []byte, into any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(into); err != nil {
		return err
	}
	encoded, err := json.Marshal(into)
	if err != nil {
		return err
	}
	var saved, whole any
	if err := cmp.Or(json.Unmarshal(data, &saved), json.Unmarshal(encoded, &whole)); err != nil {
		return err
	}
	if at := lacking(saved, whole, ""); at != "" {
		return fmt.Errorf("%s has no value", strings.TrimPrefix(at, "/"))
	}
	return nil
}

// lacking names the first place at which a saved value lacks what the types write there.
func lacking(saved, whole any, at string) string {
	switch whole := whole.(type) {
	case map[string]any:
		object, _ := saved.(map[string]any)
		for _, key := range slices.Sorted(maps.Keys(whole)) {
			value, there := object[key]
			if !there {
				return at + "/" + key
			}
			if found := lacking(value, whole[key], at+"/"+key); found != "" {
				return found
			}
		}
		for _, key := range slices.Sorted(maps.Keys(object)) {
			if _, there := whole[key]; !there {
				return at + "/" + key
			}
		}
	case []any:
		items, _ := saved.([]any)
		for i := range min(len(items), len(whole)) {
			if found := lacking(items[i], whole[i], at+"/"+strconv.Itoa(i)); found != "" {
				return found
			}
		}
	case nil:
		return ""
	}
	if saved == nil {
		return at
	}
	return ""
}

// missingList names the first list in a value that is nil, which would be written as null. A list that is
// left out when it is empty can be nil.
func missingList(value any) string {
	var walk func(v reflect.Value, at string) string
	walk = func(v reflect.Value, at string) string {
		switch v.Kind() {
		case reflect.Pointer:
			if !v.IsNil() {
				return walk(v.Elem(), at)
			}
		case reflect.Slice:
			if v.IsNil() {
				return at
			}
			for i := range v.Len() {
				if found := walk(v.Index(i), at+"/"+strconv.Itoa(i)); found != "" {
					return found
				}
			}
		case reflect.Struct:
			for i := range v.NumField() {
				key, option, _ := strings.Cut(v.Type().Field(i).Tag.Get("json"), ",")
				if option == "omitempty" && v.Field(i).IsZero() {
					continue
				}
				if found := walk(v.Field(i), at+"/"+key); found != "" {
					return found
				}
			}
		}
		return ""
	}
	return walk(reflect.ValueOf(value), "")
}

// Check refuses a record that Build did not make: it takes every plan apart into its facts and steps,
// builds it again and compares. What stands beside a plan is asked the questions of WithBeside. The
// number of the algorithm is asked by Decode.
func (r Record) Check() error {
	if r.Schema != Schema {
		return errors.New("the record has another schema than " + Schema)
	}
	if r.Run != nil {
		if problem := r.Run.problem(); problem != "" {
			return fmt.Errorf("run: %s", problem)
		}
	}
	in := Input{Identity: r.Identity}
	for _, p := range r.Projects {
		in.Projects = append(in.Projects, p.input())
	}
	again, err := Build(in)
	if err != nil {
		return err
	}
	for i, p := range r.Projects {
		if err := p.checkAgainst(again.Projects[i]); err != nil {
			return err
		}
	}
	return nil
}

func (p Project) checkAgainst(again Project) error {
	if p.Beside != nil {
		if beside := p.WithBeside(*p.Beside); beside.Beside == nil {
			return errors.New(beside.Open[len(beside.Open)-1].Look)
		}
	}
	p.Beside = nil
	saved, err := json.Marshal(p)
	if err != nil {
		return err
	}
	built, err := json.Marshal(again)
	switch {
	case err != nil:
		return err
	case bytes.Equal(saved, built):
		return nil
	case p.NoPlan == nil && again.NoPlan != nil:
		return errors.New(again.NoPlan.Look)
	}
	return fmt.Errorf("project %s, its places, units or counts are not those that its steps give", p.Dir)
}

// input gives what Build made the project from: its facts and its steps, without places and units.
func (p Project) input() ProjectInput {
	in := ProjectInput{Dir: p.Dir, Ecosystem: p.Ecosystem, Source: p.Source, VersionsStateLines: p.VersionsStateLines,
		NoPlan: p.NoPlan, Affected: p.Affected, Runtimes: p.Runtimes, Open: p.Open}
	var a PlanInput
	for _, s := range p.Steps {
		place := s.Place
		s.Place = ""
		if place != PlaceOptionA {
			in.Plan.Steps = append(in.Plan.Steps, s)
		}
		if place != PlaceOptionB {
			a.Steps = append(a.Steps, s)
		}
	}
	if len(p.Ends) > 0 {
		in.Plan.Cleared = p.Ends[len(p.Ends)-1].Cleared
		if p.OptionA == OptionAEvaluated {
			a.Cleared, in.OptionA = p.Ends[0].Cleared, &a
		}
	}
	return in
}
