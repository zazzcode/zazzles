package digest

import (
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// reasonIntroducesAffected is the alternative reason of a projected release that introduces
// affected package versions.
const reasonIntroducesAffected = "introduces_affected"

// projectionOf returns the projection a recommendation's target rests on, when the target is
// the row's.
func projectionOf(rec *facts.Recommendation, target string) *facts.RecommendationProjection {
	if rec == nil || rec.Projection == nil || rec.Projection.Target != target {
		return nil
	}
	return rec.Projection
}

func intp(n int) *int    { return &n }
func boolp(v bool) *bool { return &v }

func (b *projectBuilder) projectRef(manifest string) ProjectRef {
	ref := ProjectRef{Dir: b.dir(), Ecosystem: b.eco(), Manifest: manifest}
	if b.project.Tool.Name != "" {
		ref.Tool = b.project.Tool.Name
		if v := b.project.Tool.Version; v != "" && v != "unknown" {
			ref.Tool += " " + v
		}
	}
	return ref
}

// records returns the project's records in file order: table rows by order, then package
// records by ID, then residual groups by ID.
func (b *projectBuilder) records() ([]Record, string) {
	runtimeOrder := map[string]int{}
	var runtimeRecord *Record
	var out []Record
	for _, r := range b.rows {
		rec := b.rowRecord(r)
		rec.OtherMembers = r.outsideMembers
		addDoubts(&rec, append([]*row{r}, r.members...)...)
		addUndated(&rec, append([]*row{r}, r.members...)...)
		runtimeOrder[r.id] = r.position
		out = append(out, rec)
	}
	for i := range out {
		if out[i].Kind == KindRuntime {
			runtimeRecord = &out[i]
		}
	}
	for i := range out {
		rec := &out[i]
		if rec.Kind != KindDependency {
			continue
		}
		r := b.deps[rec.ID]
		if !r.removed && (InDecisionSet(*rec, runtimeOrder, runtimeRecord) || len(b.higher[r.id]) > 0) {
			alternatives, notes := b.alternatives(r)
			rec.Alternatives = alternatives
			rec.Notes = appendUnique(rec.Notes, notes...)
			// The note names a listed alternative that introduces affected versions.
			if slices.ContainsFunc(alternatives, func(a Alternative) bool { return a.Reason == reasonIntroducesAffected }) {
				rec.Notes = appendUnique(rec.Notes, NoteIntroducesAffected)
			}
		}
		rec.Notes = sortedNotes(rec.Notes)
	}
	for _, id := range slices.Sorted(maps.Keys(b.packages)) {
		rec := b.packageRecord(b.packages[id])
		rec.OtherMembers = b.packages[id].outsideMembers
		addDoubts(&rec, b.packages[id])
		addUndated(&rec, b.packages[id])
		out = append(out, rec)
	}
	for _, id := range slices.Sorted(maps.Keys(b.groups)) {
		out = append(out, b.groupRecord(b.groups[id]))
	}
	if b.dropped > 0 && len(out) > 0 {
		out[0].Notes = sortedNotes(appendUnique(out[0].Notes, NoteStepsDropped))
	}
	b.addSupport(out)
	for i := range out {
		if !fitRecord(&out[i]) {
			return nil, "record " + out[i].ID + " exceeds the dependency record size limits after every cap"
		}
	}
	return out, ""
}

// addSupport adds the support dates to the finished dependency records, so they decide nothing.
func (b *projectBuilder) addSupport(records []Record) {
	if b.in.Support == nil {
		return
	}
	for i := range records {
		rec := &records[i]
		if rec.Kind != KindDependency {
			continue
		}
		s := b.deps[rec.ID].subject
		lookup := func(version string) *model.Support {
			found := b.in.Support(b.index, s.location, version)
			return &found
		}
		rec.Support = &RecordSupport{Installed: lookup("")}
		if rec.Target != nil {
			rec.Support.Target = lookup(rec.Target.Version)
		}
		for n := range rec.Alternatives {
			rec.Alternatives[n].Support = lookup(rec.Alternatives[n].Target)
		}
	}
}

var noteOrder = []string{NotePartialReplace, NoteUsageInconclusive, NoteToolingOnly, NoteInstallScriptUnknown, NoteNoWithinLineCandidate,
	NoteNoWithinLineEvaluated, NoteAlternativeLeaves, NoteStepsDropped, NoteProjectedTree, NoteIntroducesAffected,
	NoteJointClearsHere, NoteJointClearsAtLast, NoteVendoredNoLater, NoteVendoredKept, NoteClearsUnconfirmed, NoteDependencyUndated}

func sortedNotes(notes []string) []string {
	slices.SortFunc(notes, func(x, y string) int { return slices.Index(noteOrder, x) - slices.Index(noteOrder, y) })
	return notes
}

func (b *projectBuilder) rowRecord(r *row) Record {
	switch r.kind {
	case KindRuntime:
		return b.runtimeRecord(r)
	case KindSet:
		return b.setRecord(r)
	}
	return b.dependencyRecord(r)
}

func (b *projectBuilder) cleared(r *row, copies []*copyInfo) *Cleared {
	refs, more := copyRefs(copies)
	return &Cleared{Members: copyMembers(copies), Copies: len(copies), ByBand: byBand(copies), Via: r.via, Refs: refs, More: more}
}

func (b *projectBuilder) left(copies []*copyInfo) *Left {
	refs, more := copyRefs(copies)
	var groups []string
	for _, c := range copies {
		if c.group != "" {
			groups = appendUnique(groups, c.group)
		}
	}
	slices.Sort(groups)
	groups, groupsMore := capList(groups, capGroups)
	return &Left{Members: copyMembers(copies), Copies: len(copies), ByBand: byBand(copies), ByReason: reasonCounts(copies), Groups: groups,
		GroupsMore: groupsMore, Refs: refs, More: more}
}

func (b *projectBuilder) dependencyRecord(r *row) Record {
	s := r.subject
	reachable := b.reachable(r.id)
	rec := Record{
		Schema: Schema, Kind: KindDependency, ID: r.id, Order: intp(r.position), Project: b.projectRef(s.manifest),
		Name: s.name, DeclaredIn: s.section, Installed: s.installed, Opaque: s.opaque, Scope: r.scope,
		OwnCopyAffected: boolp(b.affected[s.location] != nil), Usage: b.usageRecord(s),
		Affected: counts(reachable, s), Advisories: b.advisories(reachable), StandaloneClears: intp(r.standalone),
		Clears: b.cleared(r, r.claimed), Leaves: b.left(b.leftCopies(r)), OpenAfter: intp(r.openAfter),
		Residual: b.residualCauses(r),
	}
	if s.opaque == nil {
		rec.Declared = s.declared
	}
	if s.rec != nil && s.rec.InstalledDeprecated != nil {
		rec.InstalledDeprecated = boolp(*s.rec.InstalledDeprecated)
	}
	cc := b.commandContext()
	action := &Action{Class: r.class, Cwd: b.dir(), Requires: slices.Clone(r.orderRequires)}
	switch {
	case r.removed:
		action.ManifestEdit = true
		action.Commands, action.CommandReason = cc.removeCommand(s, b.dir())
		rec.CodeChange = b.codeChange(r, rec.Usage)
		rec.Basis = basisUsage
		rec.Fallback = b.fallbackAction(r)
	case r.own != nil:
		action.Target, action.Change, action.ManifestEdit = r.own.target, r.own.change, true
		action.Commands, action.CommandReason = b.installCommands(cc, s, r.own)
		action.Edits, action.EditsMore = capList(r.own.allEdits(), capEdits)
		if len(r.own.recommendations) > 0 {
			action.Recommendation = r.own.recommendations[0]
		}
		rec.Target = b.targetFacts(r)
		if r.own.projected {
			rec.Target.RuntimeStatus = runtimeNeeds
		}
		if rec.Target.RuntimeStatus == runtimeNeeds && b.runtime != nil {
			action.Requires = append(action.Requires, b.runtime.id)
		}
		rec.CodeChange = b.codeChange(r, rec.Usage)
		rec.Basis = basisPlan
		if !r.own.fromPlan {
			rec.Basis = basisStep
		}
		// Rule: a row whose target rests on a projected tree is plan only when the projection
		// has no unmet peer and complete advisory coverage; a selected projection always has
		// complete coverage.
		if p := projectionOf(s.rec, r.own.target); p != nil {
			rec.Notes = append(rec.Notes, NoteProjectedTree)
			if len(p.UnmetPeers) > 0 {
				rec.Basis = basisStep
			}
		}
	default:
		action.ManifestEdit = r.class == ClassOverride
		action.CommandReason = commandNoClass
		rec.Basis = basisPlan
		if !b.evaluated {
			rec.Basis = basisStep
		}
	}
	rec.Action = action
	b.jointFields(r, &rec)
	rec.Notes = append(rec.Notes, usageNotes(rec.Usage)...)
	if r.own != nil && slices.ContainsFunc(rec.Residual, func(c ResidualCause) bool { return c.Route.Class == ClassReplace }) {
		rec.Notes = append(rec.Notes, NotePartialReplace)
	}
	if names := b.resolved[r.id]; len(names) > 0 {
		sorted := slices.Sorted(slices.Values(names))
		list, more := capList(sorted, capDetail)
		rec.EcosystemDetail = map[string]any{"resolved_afresh": list}
		if more > 0 {
			rec.EcosystemDetail["resolved_afresh_more"] = more
		}
	}
	if !r.removed {
		b.vendoredFields(r, &rec)
	}
	return rec
}

func (b *projectBuilder) runtimeRecord(r *row) Record {
	rt := r.runtime
	move := &RuntimeMove{Name: r.name, CurrentStatus: runtimeUnknown}
	if rt != nil {
		move.Current, move.Recommended, move.RecommendedEOL = rt.Current, rt.Recommended, rt.RecommendedEOL
		move.RecommendedReason = rt.RecommendedReason
		if rt.Fallback != nil {
			move.Fallback, move.FallbackEOL = rt.Fallback.Line, rt.Fallback.End
		}
		switch rt.CurrentStatus {
		case "supported", "ending", "eol":
			move.CurrentStatus = rt.CurrentStatus
		}
		var impact []string
		for _, i := range rt.Impact {
			impact = appendUnique(impact, i.Package)
		}
		slices.Sort(impact)
		move.Impact, move.ImpactMore = capList(impact, capImpact)
	}
	target := r.rtTarget
	if target == "" {
		target = move.Recommended
	}
	return Record{
		Schema: Schema, Kind: KindRuntime, ID: r.id, Order: intp(r.position), Project: b.projectRef(""), Scope: "prod",
		Affected:         Counts{ByBand: map[string]int{}},
		Action:           &Action{Class: ClassRuntime, Target: target, Change: changeUnknown, CommandReason: commandNoClass, Cwd: b.dir()},
		StandaloneClears: intp(0), Clears: &Cleared{ByBand: map[string]int{}}, Leaves: emptyLeft(),
		OpenAfter: intp(r.openAfter), Basis: basisPlan, Runtime: move,
	}
}

func emptyLeft() *Left { return &Left{ByBand: map[string]int{}, ByReason: map[string]int{}} }

func (b *projectBuilder) setRecord(r *row) Record {
	copies := b.subjectCopies(r)
	cc := b.commandContext()
	action := &Action{Class: r.class, Cwd: b.dir(), ManifestEdit: r.set == setOverride}
	var names []string
	locations := 0
	var members []string
	for _, m := range r.members {
		if len(m.commands) > 0 {
			names = append(names, m.name)
		}
		locations += len(m.locations)
		members = append(members, m.id)
	}
	action.Commands, action.CommandReason = r.commands, r.commandReason
	if len(action.Commands) > 0 {
		action.CommandReason = ""
	}
	info := &SetInfo{Packages: len(r.members), Locations: locations}
	info.Members, info.MembersMore = capList(members, capMembers)
	basis := basisPlan
	if r.step {
		basis = basisStep
	}
	rec := Record{
		Schema: Schema, Kind: KindSet, ID: r.id, Order: intp(r.position), Project: b.projectRef(""), Scope: r.scope,
		Affected: counts(copies, nil), Advisories: b.advisories(copies), Action: action,
		StandaloneClears: intp(r.standalone), Clears: b.cleared(r, r.claimed), Leaves: emptyLeft(),
		OpenAfter: intp(r.openAfter), Basis: basis, Set: info,
	}
	fitCommands(&rec, r.set == setOverride, cc, names)
	return rec
}

// refreshChunk is how many names one refresh command holds when the set's single command
// does not fit its record.
const refreshChunk = 20

// fitCommands cuts a set record's commands so the encoded record fits RecordLimit. Only when
// it would not fit: a refresh command is first split into commands of at most 20 names in
// member order; then commands are dropped from the end, keeping an override set's closing
// lockfile command last, and the number dropped is commands_more. Every member package record
// carries its own commands, so the whole sequence stays recoverable.
func fitCommands(rec *Record, override bool, cc commandContext, names []string) {
	fits := func() bool {
		return recordFits(*rec)
	}
	a := rec.Action
	if len(a.Commands) == 0 || fits() {
		return
	}
	total := len(a.Commands)
	if !override {
		var chunks []string
		var valid []string
		for _, name := range names {
			if validName(name) && !slices.Contains(valid, name) {
				valid = append(valid, name)
			}
		}
		for start := 0; start < len(valid); start += refreshChunk {
			chunk, _ := cc.refreshCommand(valid[start:min(start+refreshChunk, len(valid))])
			chunks = append(chunks, chunk...)
		}
		a.Commands, total = chunks, len(chunks)
	}
	var closing []string
	if override && total > 1 {
		closing = a.Commands[total-1:]
		a.Commands = slices.Clone(a.Commands[:total-1])
		total--
	}
	keep := len(a.Commands)
	for keep > 0 {
		a.Commands = append(slices.Clone(a.Commands[:keep]), closing...)
		a.CommandsMore = total - keep
		if fits() {
			return
		}
		keep--
	}
	a.Commands = slices.Clone(closing)
	a.CommandsMore = total
}

func (b *projectBuilder) packageRecord(p *row) Record {
	var copies []*copyInfo
	var controllers []string
	for _, c := range b.ordered {
		if p.clearSet[c.c.Location] {
			copies = append(copies, c)
			controllers = appendUnique(controllers, c.subjects...)
		}
	}
	slices.Sort(controllers)
	controllers, controllersMore := capList(controllers, capControllers)
	if controllers == nil {
		controllers = []string{}
	}
	from := slices.SortedFunc(maps.Keys(p.from), b.compare)
	if from == nil {
		from = []string{}
	}
	groups := b.moveGroups(p)
	change := ""
	for _, g := range groups {
		change = largerChange(change, b.changeSize(g.From, g.To))
	}
	if change == "" {
		change = changeUnknown
	}
	target := uniformTarget(p)
	action := &Action{Class: p.class, Target: target, Change: change, Cwd: b.dir(), ManifestEdit: p.set == setOverride,
		Commands: p.commands, CommandReason: p.commandReason}
	if len(action.Commands) > 0 {
		action.CommandReason = ""
	}
	if len(p.recs) > 0 {
		action.Recommendation = p.recs[0]
	}
	predicted := p.predicted
	if predicted == "" {
		predicted = predictedClears
	}
	basis := basisPlan
	if p.step {
		basis = basisStep
	}
	locations := slices.Sorted(maps.Keys(p.locations))
	list, more := capList(locations, capDetail)
	detail := map[string]any{"locations": list}
	if more > 0 {
		detail["locations_more"] = more
	}
	return Record{
		Schema: Schema, Kind: KindPackage, ID: p.id, Project: b.projectRef(""), Scope: scopeOf(copies),
		Affected: counts(copies, nil), Advisories: b.advisories(copies), Action: action,
		Clears: b.cleared(p, b.packageClaimed(p)), Basis: basis,
		Package:         b.packageMove(p, from, target, groups, predicted, controllers, controllersMore),
		EcosystemDetail: detail,
	}
}

// packageMove carries the one target when every location has it, else the capped moves.
func (b *projectBuilder) packageMove(p *row, from []string, target string, groups []Move, predicted string, controllers []string, more int) *PackageMove {
	pm := &PackageMove{Name: p.name, From: from, To: target, Locations: len(p.locations), PredictedStatus: predicted,
		Controllers: controllers, ControllersMore: more, SetID: setID(b.dir(), p.set), Releases: b.releaseNeeds(p.name, target, groups)}
	if target == "" {
		pm.Moves = groups
		if len(groups) > capMoves {
			pm.Moves, pm.MovesMore = slices.Clone(groups[:capMoves]), len(groups)-capMoves
		}
	}
	return pm
}

// releaseNeeds says for each different target release of a package what it needs of the runtime, from
// the saved candidate inputs.
func (b *projectBuilder) releaseNeeds(name, target string, groups []Move) []PackageRelease {
	targets := []string{target}
	for _, g := range groups {
		targets = appendUnique(targets, g.To)
	}
	slices.SortFunc(targets, b.compare)
	var out []PackageRelease
	for _, version := range targets {
		release := b.in.Packages[name].Releases[version]
		if release.Engines == nil {
			continue
		}
		need := PackageRelease{Version: version, RuntimeStatus: b.runtimeStatus(release.Engines)}
		if len(release.Engines) > 0 {
			need.Runtime = maps.Clone(release.Engines)
		}
		out = append(out, need)
	}
	return out
}

func largerChange(a, b string) string {
	rank := func(c string) int {
		switch c {
		case "patch":
			return 1
		case "minor":
			return 2
		case "major":
			return 3
		case "unknown":
			return 4
		}
		return 0
	}
	if rank(b) > rank(a) {
		return b
	}
	return a
}
