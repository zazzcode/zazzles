package langphp

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func (f *phpFlow) phpConfigurationRead(n *sitter.Node) phpValue {
	return phpValue{configured: parse.ConfigurationRead(f.module.evidence("environment_read", n), f.context)}
}

func (f *phpFlow) phpConfigurationCall(call *sitter.Node, name string, nodes []*sitter.Node, values []phpValue) (phpValue, bool) {
	if f.configuredLogs == nil || len(values) == 0 || !f.set.phpDeserializationBuiltin(f.module, phpCallee(call)) {
		return phpValue{}, false
	}
	switch name {
	case "getenv":
		key, ok := phpStringLiteral(f.module, nodes[0])
		if ok && key != "" {
			return f.phpConfigurationRead(call), true
		}
	case "parse_url":
		if len(values) == 2 && phpText(f.module, nodes[1]) == "PHP_URL_HOST" && len(values[0].configured) > 0 {
			e := f.module.evidence("configuration_projection", call)
			return phpValue{configured: values[0].configured.Transfer(e, analysis.ConfiguredURLMetadata)}, true
		}
	case analysispacks.PHPHashHMAC:
		if node, key := f.deserializationArgument(call, nodes, values, 2, "key"); node != nil {
			f.phpConfiguredRole(call, node, key.configured, analysis.ConfiguredSigningKey)
		}
	case analysispacks.PHPMySQLiConnect:
		if node, key := f.deserializationArgument(call, nodes, values, 2, "password"); node != nil {
			f.phpConfiguredRole(call, node, key.configured, analysis.ConfiguredDriverPassword)
		}
	}
	return phpValue{}, false
}

func (f *phpFlow) plainConfiguredOutbound(call *sitter.Node, name string, nodes []*sitter.Node, values []phpValue) {
	if f.configuredLogs == nil || len(values) == 0 || !f.set.phpDeserializationBuiltin(f.module, phpCallee(call)) {
		return
	}
	switch name {
	case "curl_init":
		f.phpConfiguredRole(call, nodes[0], values[0].configured, analysis.ConfiguredDestination)
	case analysispacks.PHPFileGetContents, analysispacks.PHPFOpen, analysispacks.PHPReadFile,
		analysispacks.PHPFile, "copy":
		if phpConfiguredHTTPStream(values[0]) {
			f.phpConfiguredRole(call, nodes[0], values[0].configured, analysis.ConfiguredDestination)
		}
	case "curl_setopt":
		if len(values) >= 3 && phpCurlURLKey(f.module, nodes[1]) {
			f.phpConfiguredRole(call, nodes[2], values[2].configured, analysis.ConfiguredDestination)
		}
	}
}

func phpConfiguredHTTPStream(v phpValue) bool {
	return strings.HasPrefix(v.prefix, "https://") || strings.HasPrefix(v.prefix, "http://")
}

func (f *phpFlow) phpConfiguredRole(call, operand *sitter.Node, paths parse.ConfigurationPaths, role string) {
	if f.configuredLogs == nil || len(paths) == 0 {
		return
	}
	m := f.module
	binding := []analysis.Evidence{m.evidence("sink_binding", phpCallee(call)), m.evidence("credential_role_operation", call)}
	f.configuredLogs.Role(paths, role, m.evidence("credential_role_operand", operand), binding, f.context)
}

func (f *phpFlow) phpConfiguredAuthorization(call, operand *sitter.Node, headers phpValue) {
	var keys []string
	for key, v := range headers.fields {
		if len(v.configured) != 0 && (strings.EqualFold(key, "authorization") || strings.EqualFold(key, "proxy-authorization")) {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	for _, key := range keys {
		f.phpConfiguredRole(call, operand, headers.fields[key].configured, analysis.ConfiguredAuthorization)
	}
}

func (f *phpFlow) configuredLogEmission(n *sitter.Node, paths parse.ConfigurationPaths, written []*sitter.Node) {
	if f.configuredLogs == nil || len(paths) == 0 {
		return
	}
	m := f.module
	id := fmt.Sprintf("use:%s:%s:%d:configured-log", f.invocation.ID, m.file, n.StartByte())
	// A logger is always a variable, and how it was made is not read.
	builtin := n.Kind() == "function_call_expression" && f.set.phpDeserializationBuiltin(m, phpCallee(n))
	if !paths.WritesContent() && (!builtin || slices.ContainsFunc(written, func(w *sitter.Node) bool { return w != nil && !f.visiblyHarmless(w, paths) })) {
		f.configuredLogs.UnknownContent(id)
	}
	sink := m.evidence("log_sink_candidate", n)
	f.configuredLogs.Emission(analysis.CandidateUse{
		ID:      id,
		EntryID: f.entry.ID, InvocationContextID: f.invocation.ID, Kind: sink.Kind, Sink: sink,
		Context:    append(phpDedupeEvidence(f.context), m.evidence("logger_binding", phpCallee(n))),
		Assessment: analysis.Assessment{Status: "not_run"},
	}, paths)
}
