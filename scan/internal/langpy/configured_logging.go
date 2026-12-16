package langpy

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func (f *pythonFlow) pythonConfigurationRead(n *sitter.Node) pythonValue {
	if f.configuredLogs == nil {
		return pythonValue{}
	}
	return pythonValue{configuration: parse.ConfigurationRead(f.module.evidence("environment_read", n), f.readConditions())}
}

func (f *pythonFlow) configuredLogEmission(n *sitter.Node, levelArgument bool, logger pythonValue, nodes []*sitter.Node, values []pythonValue, kwNodes []*sitter.Node, kwValues []pythonValue) {
	if f.configuredLogs == nil {
		return
	}
	m := f.module
	paths, content := logger.configuration, parse.ContentUnstated
	if logger.binding == pyPackageLogger {
		content = logger.content // what bind gave it; the name logging has no binding
	}
	for i, v := range values {
		if i == 0 && levelArgument {
			continue
		}
		content = max(content, v.content)
		if len(v.configuration) > 0 {
			paths = parse.JoinConfiguration(paths, v.configuration.Transfer(m.evidence("log_argument", nodes[i]), ""))
		}
	}
	if logger.binding == pyPackageLogger {
		for i, v := range pyLogFields(m, kwNodes, kwValues) {
			content = max(content, v.content)
			paths = parse.JoinConfiguration(paths, v.configuration.Transfer(m.evidence("log_argument", kwNodes[i]), ""))
		}
	} else {
		for i, v := range kwValues {
			switch pyText(m, kwNodes[i].Parent().ChildByFieldName("name")) {
			case "msg", "args", "sep", "end":
				content = max(content, v.content)
				paths = parse.JoinConfiguration(paths, v.configuration.Transfer(m.evidence("log_argument", kwNodes[i]), ""))
			}
		}
	}
	id := fmt.Sprintf("use:%s:%s:%d:configured-log", f.invocation.ID, m.file, n.StartByte())
	if content == parse.ContentUnknown || pyWritesTraceback(m, n) {
		f.configuredLogs.UnknownContent(id)
	}
	if len(paths) == 0 {
		return
	}
	sink := m.evidence("log_sink_candidate", n)
	f.configuredLimit(paths, sink.Span)
	f.configuredLogs.Emission(analysis.CandidateUse{
		ID:      id,
		EntryID: f.invocation.EntryID, InvocationContextID: f.invocation.ID, Kind: sink.Kind, Sink: sink,
		Context:    append(f.conditions(), m.evidence("logger_binding", n.ChildByFieldName("function"))),
		Assessment: analysis.Assessment{Status: "not_run"},
	}, paths)
}

// conditions is the context with the conditions that hold here, and no others. A
// configured value is logged only where the branch that sends it is not excluded,
// and a helper that has returned excludes nothing.
func (f *pythonFlow) conditions() []analysis.Evidence {
	out := slices.DeleteFunc(slices.Clone(f.context), func(e analysis.Evidence) bool {
		return (e.Kind == "branch_precondition" || e.Kind == "branch_false_precondition") && !slices.Contains(f.holds, e)
	})
	for _, e := range f.holds {
		if !slices.Contains(out, e) {
			out = append(out, e)
		}
	}
	return out
}

// readConditions is the context with the last conditions that hold where a
// configured value is read. A value carries them, and it has room for 48 items.
func (f *pythonFlow) readConditions() []analysis.Evidence {
	holds := f.holds[max(0, len(f.holds)-16):]
	return slices.DeleteFunc(slices.Clone(f.context), func(e analysis.Evidence) bool {
		return (e.Kind == "branch_precondition" || e.Kind == "branch_false_precondition") && !slices.Contains(holds, e)
	})
}

func pythonKeywordValue(m *pythonModule, call *sitter.Node, nodes []*sitter.Node, values []pythonValue, key string) (*sitter.Node, pythonValue) {
	operand := pyKeywordIn(m, call, key)
	for i, n := range nodes {
		if operand != nil && n != nil && n.Id() == operand.Id() {
			return n, values[i]
		}
	}
	return nil, pythonValue{}
}

// configuredLimit tells the entry that a limit left out a part of a
// configured value that is logged or sent.
func (f *pythonFlow) configuredLimit(paths parse.ConfigurationPaths, at analysis.Span) {
	if paths.Limited() {
		f.configuredLogs.Incomplete(analysis.Gap{Kind: "work_limit", Detail: "A configured value can be set in more than 32 ways or 48 steps; a log record of it can be missing", At: at})
	}
}

// configuredUnfollowed tells the entry that a configured value goes into a
// project function that is not read. A use of the value, or a log call, can be there.
func (f *pythonFlow) configuredUnfollowed(call *sitter.Node, values, named []pythonValue) {
	if slices.ContainsFunc(slices.Concat(values, named), func(v pythonValue) bool { return v.configuration.HasContent() }) {
		f.configuredLogs.Incomplete(analysis.Gap{Kind: "work_limit", Detail: "A configured value goes into a project function that is not followed; a log record of it can be missing", At: parse.Span(f.module.file, call)})
	}
}

// configuredRole records an operand that sends a configured value. Operands of
// late branches have their own places. The entry says when places are full.
func (f *pythonFlow) configuredRole(paths parse.ConfigurationPaths, slot string, operand *sitter.Node, binding []analysis.Evidence) {
	e := f.module.evidence("credential_role_operand", operand)
	f.configuredLimit(paths, e.Span)
	record := f.configuredLogs.Role
	if f.late {
		record = f.configuredLogs.LateRole
	}
	if !record(paths, slot, e, binding, f.conditions()) {
		f.configuredLogs.Incomplete(analysis.Gap{Kind: "work_limit", Detail: "One configured value is sent in more than 48 ways; a log record of it can be missing", At: e.Span})
	}
}

func (f *pythonFlow) configuredOutbound(call, fn, operand *sitter.Node, destination pythonValue, kwNodes []*sitter.Node, kwValues []pythonValue) {
	if f.configuredLogs == nil {
		return
	}
	m := f.module
	binding := []analysis.Evidence{m.evidence("sink_binding", fn), m.evidence("credential_role_operation", call)}
	if operand != nil && len(destination.configuration) > 0 {
		f.configuredRole(destination.configuration, analysis.ConfiguredDestination, operand, binding)
	}
	node, headers := pythonKeywordValue(m, call, kwNodes, kwValues, "headers")
	var keys []string
	for key, v := range headers.fields {
		if len(v.configuration) > 0 && (strings.EqualFold(key, "authorization") || strings.EqualFold(key, "proxy-authorization")) {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	for _, key := range keys {
		f.configuredRole(headers.fields[key].configuration, analysis.ConfiguredAuthorization, node, binding)
	}
}
