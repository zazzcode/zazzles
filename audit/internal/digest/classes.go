package digest

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// classify decides each row's class by the ladder, and builds the set rows.
func (b *projectBuilder) classify() {
	for _, set := range []string{setRefresh, setParent, setOverride} {
		var members []*row
		for _, id := range slices.Sorted(maps.Keys(b.packages)) {
			if p := b.packages[id]; p.set == set {
				p.class = setClass(set)
				members = append(members, p)
			}
		}
		if len(members) == 0 {
			continue
		}
		s := newRow(KindSet, setID(b.dir(), set), set+" set")
		s.set, s.class, s.members = set, setClass(set), members
		for _, m := range members {
			s.plan = s.plan || m.plan
			s.step = s.step || m.step
		}
		b.sets[set] = s
	}
	if b.runtime != nil {
		b.runtime.class = ClassRuntime
	}
	for _, id := range slices.Sorted(maps.Keys(b.deps)) {
		if !b.deps[id].removed {
			b.classifyDependency(b.deps[id])
		}
	}
}

func setClass(set string) string {
	switch set {
	case setRefresh:
		return ClassRefresh
	case setParent:
		return ClassParent
	}
	return ClassOverride
}

// classifyDependency applies the ladder: replace, then major, bump and parent-led for a
// dependency with an own action, then override, refresh-in-range and none.
func (b *projectBuilder) classifyDependency(r *row) {
	s := r.subject
	if r.own != nil {
		switch {
		case r.own.breaking:
			r.class = ClassMajor
		case b.affected[s.location] != nil:
			r.class = ClassBump
		default:
			r.class = ClassParent
		}
		return
	}
	if applies, replace := b.vendoredReplace(r); applies {
		if replace || b.noReleaseFound(r) && len(b.leftCopies(r)) > 0 {
			r.class = ClassReplace
			return
		}
	} else if b.isReplace(r) {
		r.class = ClassReplace
		return
	}
	cleared := map[string]bool{}
	for _, c := range b.reachable(r.id) {
		if c.cleared != nil && c.cleared.kind == KindPackage {
			cleared[c.cleared.set] = true
		}
	}
	anyCleared := slices.ContainsFunc(b.reachable(r.id), func(c *copyInfo) bool { return c.cleared != nil })
	onlySets := anyCleared && !slices.ContainsFunc(b.reachable(r.id), func(c *copyInfo) bool {
		return c.cleared != nil && (c.cleared.kind != KindPackage || c.cleared.set == setOverride)
	})
	switch {
	case cleared[setOverride]:
		r.class, r.via = ClassOverride, setID(b.dir(), setOverride)
	case onlySets:
		r.class = ClassRefresh
		r.via = setID(b.dir(), setParent)
		if cleared[setRefresh] {
			r.via = setID(b.dir(), setRefresh)
		}
	default:
		// clears.via of a none row is set by order once every copy has its final row
		// (noneVia).
		r.class, r.via = ClassNone, ""
	}
}

// noneVia sets clears.via of every kept none row from the rows that clear its copies at the end
// of order, after a joint combination's copies have moved to the member last in canonical order
// and removals have claimed theirs.
func (b *projectBuilder) noneVia() {
	for _, r := range b.deps {
		if r.class == ClassNone && !r.removed {
			r.via = b.clearingRow(r)
		}
	}
}

// clearingRow is the ID of the one other table row that clears every cleared copy the row
// reaches, such as the row of a declaration of the same location whose commands edit this one,
// or a parent-led row clearing a copy reached through a declared dependency that shares the
// child; "" when no copy is cleared, a set member clears one, or two rows share them.
//
// Rule: following the named row must leave no edit of this row's declaration unsaid. A row whose
// action edits this declaration is named only when its commands edit it too, or when it has no
// command at all: its action then lists the declaration in action.edits, so "cleared by row n"
// holds for the plan the row records. A row whose move clears the copies without an edit of
// this declaration (the parent of a shared child) is named whatever its commands.
func (b *projectBuilder) clearingRow(r *row) string {
	var by *row
	for _, c := range b.reachable(r.id) {
		switch {
		case c.cleared == nil:
		case by == nil:
			by = c.cleared
		case by != c.cleared:
			return ""
		}
	}
	if by == nil || by == r || by.kind == KindPackage {
		return ""
	}
	if by.own != nil && slices.Contains(by.own.allEdits(), r.id) {
		commands, _ := b.installCommands(b.commandContext(), by.subject, by.own)
		if len(commands) > 0 && !slices.Contains(by.own.edits, r.id) {
			return ""
		}
	}
	return by.id
}

// isReplace is rule 2 in companion terms: the recommendation found no release and every trial
// found none or was ineligible, or every left copy the dependency alone controls has a replace
// step for the dependency's own package. A recommendation of status unknown never gives it, and
// neither does a dependency none of whose copies is left: another row already clears them.
func (b *projectBuilder) isReplace(r *row) bool {
	rec := r.subject.rec
	if rec != nil && rec.Status == "unknown" || len(b.leftCopies(r)) == 0 {
		return false
	}
	if b.noReleaseFound(r) {
		return true
	}
	sole := 0
	for _, c := range b.reachable(r.id) {
		if c.cleared != nil || len(c.subjects) != 1 {
			continue
		}
		if c.route.Class != ClassReplace || c.route.Package != r.subject.name {
			return false
		}
		sole++
	}
	return sole > 0
}

// noReleaseFound is rule 2's first form: the recommendation found no release and every trial
// found none or was ineligible. A left copy whose blocked step names a release has one, and what
// is in its way is not a reason to replace the package.
func (b *projectBuilder) noReleaseFound(r *row) bool {
	if slices.ContainsFunc(b.leftCopies(r), func(c *copyInfo) bool { return c.route.Class == ClassNone && c.route.Target != "" }) {
		return false
	}
	rec := r.subject.rec
	return rec != nil && rec.Status == "none-available" && !slices.ContainsFunc(rec.Evaluated, func(t trial) bool {
		return t.Status != "none-available" && t.Eligibility != "ineligible"
	})
}

// codeChange is the hint with the evidence it cites; u is the record's usage.
func (b *projectBuilder) codeChange(r *row, u *Usage) *CodeChange {
	s := r.subject
	if r.removed {
		cc := &CodeChange{Hint: hintUnlikely, Reasons: []string{"removal"}}
		if repo := b.repository(b.packageOf(s)); repo != "" {
			cc.Pointers = pointers(repo)
		}
		return cc
	}
	if r.own == nil {
		return nil
	}
	cc := &CodeChange{}
	switch {
	case !model.EcosystemOf(b.eco()).VersionLine:
		cc.Hint, cc.Reasons = hintUnknown, []string{"versioning_not_semantic"}
	case r.own.change == "" || r.own.change == changeUnknown:
		cc.Hint, cc.Reasons = hintUnknown, []string{"change_size_unknown"}
	case r.own.breaking:
		cc.Hint, cc.Reasons = hintLikely, []string{"crosses_breaking_boundary", usageReason(u)}
		cc.Crosses = crossedLines(s.installed, r.own.target)
	default:
		cc.Hint, cc.Reasons = hintUnlikely, []string{"within_line"}
	}
	if repo := b.repository(b.packageOf(s)); repo != "" {
		cc.Pointers = pointers(repo)
	}
	return cc
}

// crossedLines lists each major line strictly above the installed line up to the target's;
// within 0.x, each minor line.
func crossedLines(installed, target string) []string {
	from, fromOK := versionParts(installed)
	to, toOK := versionParts(target)
	if !fromOK || !toOK {
		return nil
	}
	var lines []string
	if from[0] == 0 && to[0] == 0 {
		for minor := from[1] + 1; minor <= to[1]; minor++ {
			lines = append(lines, "0."+strconv.Itoa(minor))
		}
		return lines
	}
	for major := from[0] + 1; major <= to[0]; major++ {
		lines = append(lines, strconv.Itoa(major))
	}
	return lines
}

func versionParts(v string) ([2]int, bool) {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	core, _, _ := strings.Cut(v, "-")
	core, _, _ = strings.Cut(core, "+")
	parts := strings.Split(core, ".")
	if len(parts) < 2 {
		return [2]int{}, false
	}
	major, err1 := strconv.Atoi(parts[0])
	minor, err2 := strconv.Atoi(parts[1])
	return [2]int{major, minor}, err1 == nil && err2 == nil
}

// sameLine reports whether a move stays inside the installed release line: the same major,
// or the same minor within 0.x.
func sameLine(installed, target string) bool {
	from, fromOK := versionParts(installed)
	to, toOK := versionParts(target)
	if !fromOK || !toOK {
		return false
	}
	if from[0] == 0 {
		return to[0] == 0 && to[1] == from[1]
	}
	return to[0] == from[0]
}

// Flags derives a record's flags from its fields alone; runtimeOrder maps the project's table
// row IDs to their row numbers (the prerequisite a needs flag names, the members a joint flag
// names).
func Flags(r Record, runtimeOrder map[string]int) []string {
	var flags []string
	if r.CodeChange != nil && r.CodeChange.Hint == hintLikely {
		flags = append(flags, "code-change")
	}
	if r.Target != nil && r.Target.Deprecated != nil && *r.Target.Deprecated {
		flags = append(flags, "deprecated-target")
	}
	if r.InstalledDeprecated != nil && *r.InstalledDeprecated {
		flags = append(flags, "deprecated-installed")
	}
	if r.Basis == basisStep && ownsAction(r) {
		flags = append(flags, "step")
	}
	if flag := jointFlag(r, runtimeOrder); flag != "" {
		flags = append(flags, flag)
	}
	if r.Action != nil {
		for _, id := range r.Action.Requires {
			if n, ok := runtimeOrder[id]; ok {
				flags = append(flags, "needs:#"+strconv.Itoa(n))
			}
		}
	}
	if r.Target != nil && len(r.Target.Compatibility) > 0 {
		flags = append(flags, "peers")
	}
	if r.Opaque != nil {
		flags = append(flags, "opaque")
	}
	if r.Usage != nil && r.Usage.Status == "inconclusive" {
		flags = append(flags, "usage?")
	}
	if r.Advisories != nil && r.Advisories.KEV > 0 {
		flags = append(flags, "exploited")
	}
	return flags
}

// ownsAction reports whether a record's action is its own: a set row, or a dependency row
// with a target. A row whose copies a set clears never inherits the set's step flag.
func ownsAction(r Record) bool {
	if r.Kind == KindSet || r.Kind == KindPackage {
		return true
	}
	return r.Kind == KindDependency && r.Action != nil && r.Action.Target != ""
}

// InDecisionSet applies the decision-set rule to a table row from its record fields.
// runtime is the project's runtime record, when there is one. A dependency carries
// alternatives only when the builder placed it in the set, which covers the clause for the
// dependency a higher_step_available step names.
func InDecisionSet(r Record, runtimeOrder map[string]int, runtime *Record) bool {
	if r.Kind == KindResidual {
		return r.Group != nil && groupInSet(r.Group.Route.Class, r.Group.WorstBand)
	}
	if r.Action == nil {
		return false
	}
	switch r.Action.Class {
	case ClassMajor, ClassReplace, ClassNone, ClassOverride:
		if r.Kind == KindDependency {
			return true
		}
	case ClassRuntime:
		if r.Kind == KindRuntime {
			runtime = &r
		}
		if runtime != nil && runtime.Runtime != nil && len(runtime.Runtime.Impact) > 0 {
			return true
		}
	}
	for _, flag := range Flags(r, runtimeOrder) {
		if flag == "code-change" || flag == "step" || flag == "peers" || flag == "opaque" || flag == "usage?" {
			return true
		}
	}
	if len(r.Alternatives) > 0 || slices.ContainsFunc(r.Notes, func(n string) bool {
		return n == NoteNoWithinLineCandidate || n == NoteNoWithinLineEvaluated || n == NoteAlternativeLeaves
	}) {
		return true
	}
	for _, cause := range r.Residual {
		if groupInSet(cause.Route.Class, cause.WorstBand) {
			return true
		}
	}
	return false
}

func groupInSet(class, worst string) bool {
	return class == ClassReplace || class == ClassNone || worst == "critical" || worst == "high"
}
