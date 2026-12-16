package parse

import (
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// ConfigurationPaths carry configured values separately from request or
// storage dependencies. An acquisition is identified by its source and call
// sites, not by a configuration key that another expression might read again.
type ConfigurationPaths []configurationPath

type configurationPath struct {
	dependency  analysis.Dependency
	acquisition []analysis.Span
	// The initial flow context proves whether this read can occur. Later
	// conditions on transfers can select the value at an outbound operand.
	readContextEnd int
	// limited tells that a limit left out a path or a step of this value.
	limited bool
	// late marks a path that only code with limits of its own added.
	late bool
}

// Late marks all paths of a value that such code sets. A full list drops them first.
func (p ConfigurationPaths) Late() ConfigurationPaths {
	out := slices.Clone(p)
	for i := range out {
		out[i].late = true
	}
	return out
}

// Limited reports whether a limit left out a part of the value, so that a log
// record of it can be missing.
func (p ConfigurationPaths) Limited() bool {
	return slices.ContainsFunc(p, func(path configurationPath) bool { return path.limited })
}

func ConfigurationRead(source analysis.Evidence, context []analysis.Evidence) ConfigurationPaths {
	read := source
	source.Kind = analysis.ConfigurationSource
	path := configurationPath{dependency: analysis.Dependency{Source: source, SinkSlot: analysis.ConfiguredContent, Transfers: []analysis.Evidence{read}}}
	for _, e := range context {
		switch e.Kind {
		case "helper_call", "call_binding", "call_site":
			path.acquisition = append(path.acquisition, e.Span)
		case "branch_true_precondition", "branch_precondition", "branch_false_precondition":
			path.dependency.Transfers = append(path.dependency.Transfers, e)
		}
	}
	path.readContextEnd = len(path.dependency.Transfers)
	return ConfigurationPaths{path}
}

// DestinationOrigins projects the same configuration acquisition and transfer
// evidence used by logging. It keeps the underlying source distinct from a
// parameter default and from a condition that merely surrounds the read.
func (p ConfigurationPaths) DestinationOrigins() (paths []analysis.DestinationPath, unresolvedTransform bool) {
	for _, path := range p {
		d := path.dependency
		read := d.Transfers[0]
		origin := analysis.DestinationEnvironment
		if read.Kind == "configuration_read" {
			origin = analysis.DestinationConfiguration
		}
		paths = append(paths, analysis.DestinationPath{
			Origin: origin, Source: read,
			Transfers: slices.Clone(d.Transfers[path.readContextEnd:]),
		})
		unresolvedTransform = unresolvedTransform || d.SinkSlot == analysis.ConfiguredUnknownContent
	}
	return paths, unresolvedTransform
}

func (p ConfigurationPaths) Transfer(e analysis.Evidence, content string) ConfigurationPaths {
	out := slices.Clone(p)
	for i := range out {
		d := &out[i].dependency
		if d.SinkSlot != analysis.ConfiguredNonContent && content != "" &&
			(d.SinkSlot == analysis.ConfiguredContent || content == analysis.ConfiguredUnknownContent || content == analysis.ConfiguredNonContent) {
			d.SinkSlot = content
		}
		if len(d.Transfers) < 48 {
			d.Transfers = append(slices.Clone(d.Transfers), e)
		} else {
			d.SinkSlot = analysis.ConfiguredUnknownContent
			out[i].limited = true
		}
	}
	return out
}

func (p ConfigurationPaths) ClassifyTransform(effect string) ConfigurationPaths {
	var state string
	switch effect {
	case "non_content":
		state = analysis.ConfiguredNonContent
	case "unknown":
		state = analysis.ConfiguredUnknownContent
	default:
		return p
	}
	out := slices.Clone(p)
	for i := range out {
		if out[i].dependency.SinkSlot != analysis.ConfiguredNonContent {
			out[i].dependency.SinkSlot = state
		}
	}
	return out
}

func JoinConfiguration(a, b ConfigurationPaths) ConfigurationPaths {
	if len(a) == 0 || len(b) == 0 {
		if len(a) == 0 {
			return b
		}
		return a
	}
	out := slices.Clone(a)
	for _, p := range b {
		samePath := func(q configurationPath) bool {
			return sameAcquisition(p, q) && p.dependency.SinkSlot == q.dependency.SinkSlot &&
				slices.Equal(p.dependency.Transfers, q.dependency.Transfers)
		}
		limited := p.limited
		if at := slices.IndexFunc(out, samePath); at >= 0 {
			out[at].late = out[at].late && p.late
		} else if len(out) < 32 {
			out = append(out, p)
		} else {
			limited = true
			if at := slices.IndexFunc(out, func(q configurationPath) bool { return q.late }); at >= 0 && !p.late {
				out = append(slices.Delete(out, at, at+1), p)
			}
		}
		if limited {
			out[0].limited = true
		}
	}
	return out
}

func sameAcquisition(a, b configurationPath) bool {
	return a.dependency.Source == b.dependency.Source && slices.Equal(a.acquisition, b.acquisition)
}

// HasContent reports whether the value can still hold the configured content, and
// not only a fact such as its length.
func (p ConfigurationPaths) HasContent() bool {
	return slices.ContainsFunc(p, func(path configurationPath) bool {
		return path.dependency.SinkSlot != analysis.ConfiguredNonContent
	})
}

// WritesContent reports whether the value can hold the configured text itself, and
// not only its length or the host of an address.
func (p ConfigurationPaths) WritesContent() bool {
	return slices.ContainsFunc(p, func(path configurationPath) bool {
		slot := path.dependency.SinkSlot
		return slot == analysis.ConfiguredContent || slot == analysis.ConfiguredUnknownContent
	})
}

// FactAt reports whether the expression at this place gives only a fact of the
// configured value, as an adapter recorded it: its length, or the host of an
// address. A part of any other object is no fact, also when the object was made
// with a length of the value.
func (p ConfigurationPaths) FactAt(at analysis.Span) bool {
	return slices.ContainsFunc(p, func(path configurationPath) bool {
		slot := path.dependency.SinkSlot
		return slices.ContainsFunc(path.dependency.Transfers, func(e analysis.Evidence) bool {
			return e.Span == at && (slot == analysis.ConfiguredURLMetadata && e.Kind == "configuration_projection" ||
				slot == analysis.ConfiguredNonContent && e.Kind == "non_content")
		})
	})
}

// ConfiguredLogging joins external roles and emissions in one invocation.
// Adapters give it verified operations and operands in either encounter order.
type ConfiguredLogging struct {
	roles map[analysis.Span][]configuredRole
	logs  []configuredEmission
	// gaps name the limits that left out a path or a send of a value.
	gaps []analysis.Gap
	// unknown holds the IDs of the log calls that also write a value that is not visibly harmless.
	unknown map[string]bool
}

type configuredRole struct {
	path                 configurationPath
	slot                 string
	operand              analysis.Evidence
	bindings, conditions []analysis.Evidence
	late                 bool
}

type configuredEmission struct {
	use   analysis.CandidateUse
	paths ConfigurationPaths
}

// Incomplete records that a limit left out a path or a send of a value in this
// invocation. Then no log record of it claims that only a derived fact is logged:
// the content itself can be on the missing part.
func (l *ConfiguredLogging) Incomplete(gap analysis.Gap) {
	if l != nil {
		l.gaps = append(l.gaps, gap)
	}
}

// Gaps returns the gaps of Incomplete when a configured value is logged at all.
func (l *ConfiguredLogging) Gaps() []analysis.Gap {
	if l == nil || len(l.logs) == 0 {
		return nil
	}
	return l.gaps
}

// Role records an operand. It reports whether all paths of the value had a place.
func (l *ConfiguredLogging) Role(paths ConfigurationPaths, slot string, operand analysis.Evidence, bindings, context []analysis.Evidence) bool {
	return l.role(false, paths, slot, operand, bindings, context)
}

// LateRole is Role for a branch that an adapter reads with limits of its own. Its
// operands take no place from other code. It reports whether all had a place.
func (l *ConfiguredLogging) LateRole(paths ConfigurationPaths, slot string, operand analysis.Evidence, bindings, context []analysis.Evidence) bool {
	return l.role(true, paths, slot, operand, bindings, context)
}

func (l *ConfiguredLogging) role(late bool, paths ConfigurationPaths, slot string, operand analysis.Evidence, bindings, context []analysis.Evidence) bool {
	if l == nil || len(paths) == 0 || len(bindings) == 0 {
		return true
	}
	complete := true
	if l.roles == nil {
		l.roles = make(map[analysis.Span][]configuredRole)
	}
	for _, p := range paths {
		if p.dependency.SinkSlot != analysis.ConfiguredContent {
			continue
		}
		span := p.dependency.Source.Span
		role := configuredRole{p, slot, operand, bindings, configurationConditions(context, p), late}
		roles, used := l.roles[span], 0
		for _, prior := range roles {
			if prior.late == late {
				used++
			}
		}
		if slices.ContainsFunc(roles, func(prior configuredRole) bool {
			return prior.slot == slot && prior.operand == operand && sameAcquisition(p, prior.path) &&
				slices.Equal(prior.path.dependency.Transfers, p.dependency.Transfers) && slices.Equal(prior.conditions, role.conditions)
		}) {
			continue
		}
		if used < 48 {
			l.roles[span] = append(roles, role)
		} else {
			complete = false
		}
	}
	return complete
}

// UnknownContent records that a log call also writes a value that is not visibly
// harmless. The use is the one that Emission gets.
func (l *ConfiguredLogging) UnknownContent(use string) {
	if l == nil {
		return
	}
	if l.unknown == nil {
		l.unknown = make(map[string]bool)
	}
	l.unknown[use] = true
}

func (l *ConfiguredLogging) Emission(use analysis.CandidateUse, paths ConfigurationPaths) {
	if l != nil && len(paths) > 0 {
		l.logs = append(l.logs, configuredEmission{use, paths})
	}
}

// rolesOf returns the recorded uses of a logged path that can run with the log call.
func (l *ConfiguredLogging) rolesOf(log configuredEmission, path configurationPath) []configuredRole {
	conditions := configurationConditions(log.use.Context, path)
	var out []configuredRole
	for _, role := range l.roles[path.dependency.Source.Span] {
		if sameAcquisition(path, role.path) && !oppositeConfigurationConditions(conditions, role.conditions) {
			out = append(out, role)
		}
	}
	return out
}

func (l *ConfiguredLogging) Uses() []analysis.CandidateUse {
	if l == nil {
		return nil
	}
	// unused holds the log calls that can also write the content of a configured
	// value whose use is not known. That value can be a credential too, so their
	// record never claims that only a derived fact is logged.
	unused := make(map[string]bool)
	for _, log := range l.logs {
		for _, path := range log.paths {
			slot := path.dependency.SinkSlot
			if (slot == analysis.ConfiguredContent || slot == analysis.ConfiguredUnknownContent) && len(l.rolesOf(log, path)) == 0 {
				unused[log.use.ID] = true
			}
		}
	}
	var out []analysis.CandidateUse
	index := make(map[string]int)
	for _, log := range l.logs {
		for _, path := range log.paths {
			derived := path.dependency.SinkSlot != analysis.ConfiguredContent
			if derived && (len(l.gaps) > 0 || unused[log.use.ID] || l.unknown[log.use.ID]) {
				path.dependency.SinkSlot = analysis.ConfiguredUnknownContent
			}
			for _, role := range l.rolesOf(log, path) {
				i, exists := index[log.use.ID]
				if !exists {
					i = len(out)
					index[log.use.ID] = i
					out = append(out, log.use)
					out[i].Gaps = append(slices.Clone(log.use.Gaps), analysis.Gap{Kind: analysis.ConfiguredLoggingEvidence, Detail: "Configured value reaches both a verified credential-relevant operand and the logger", At: log.use.Sink.Span})
				}
				u := &out[i]
				for _, also := range []struct {
					written bool
					what    string
				}{{unused[log.use.ID], "a configured value without a known use"}, {l.unknown[log.use.ID], "a value that is not known"}} {
					note := analysis.Gap{Kind: analysis.ConfiguredLoggingEvidence, Detail: "The same call also writes " + also.what + ", which can be a credential too", At: log.use.Sink.Span}
					if derived && also.written && !slices.Contains(u.Gaps, note) {
						u.Gaps = append(u.Gaps, note)
					}
				}
				addConfiguredDependency(u, path.dependency)
				d := role.path.dependency
				d.SinkSlot = role.slot
				d.Transfers = append(slices.Clone(d.Transfers), role.operand)
				addConfiguredDependency(u, d)
				for _, e := range append(slices.Clone(role.bindings), role.conditions...) {
					if !slices.Contains(u.Context, e) {
						u.Context = append(slices.Clone(u.Context), e)
					}
				}
			}
		}
	}
	return out
}

func addConfiguredDependency(u *analysis.CandidateUse, d analysis.Dependency) {
	if !slices.ContainsFunc(u.Dependencies, func(x analysis.Dependency) bool {
		return x.Source == d.Source && x.SinkSlot == d.SinkSlot && slices.Equal(x.Transfers, d.Transfers)
	}) {
		u.Dependencies = append(u.Dependencies, d)
	}
}

func configurationConditions(context []analysis.Evidence, p configurationPath) []analysis.Evidence {
	var out []analysis.Evidence
	for _, list := range [][]analysis.Evidence{context, p.dependency.Transfers} {
		for _, e := range list {
			switch e.Kind {
			case "branch_true_precondition", "branch_precondition", "branch_false_precondition":
				if !slices.Contains(out, e) {
					out = append(out, e)
				}
			}
		}
	}
	return out
}

func oppositeConfigurationConditions(a, b []analysis.Evidence) bool {
	for _, x := range a {
		for _, y := range b {
			if x.Span == y.Span && (x.Kind == "branch_false_precondition") != (y.Kind == "branch_false_precondition") {
				return true
			}
		}
	}
	return false
}
