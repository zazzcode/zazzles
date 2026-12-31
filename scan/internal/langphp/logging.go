package langphp

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func (f *phpFlow) phpLoggingMethod(n *sitter.Node, receiver phpValue, method string, nodes []*sitter.Node, values []phpValue) bool {
	switch strings.ToLower(receiver.class) {
	case `psr\log\loggerinterface`, `monolog\logger`:
	default:
		return false
	}
	var messageSlot uint
	switch strings.ToLower(method) {
	case "debug", "info", "notice", "warning", "error", "critical", "alert", "emergency":
	case "log":
		messageSlot = 1
	default:
		return false
	}

	messageNode, message := f.deserializationArgument(n, nodes, values, messageSlot, "message")
	contextNode, context := f.deserializationArgument(n, nodes, values, messageSlot+1, "context")
	if messageNode != nil {
		message = phpTransfer(message, f.module.evidence("log_argument", messageNode))
	}
	if contextNode != nil {
		context = phpTransfer(context, f.module.evidence("log_argument", contextNode))
	}
	f.phpLogUse(n, phpCombine(phpSlot(message, "message"), phpSlot(context, "context")), messageNode, contextNode)
	f.recordLoggingPrivacy(n, nodes, values, messageSlot == 0)
	return true
}

func (f *phpFlow) phpLoggingFunction(n *sitter.Node, name string, nodes []*sitter.Node, values []phpValue) bool {
	callee := phpCallee(n)
	// error_log($message) and syslog($priority, $message) write their message to a log.
	slot := uint(0)
	switch strings.ToLower(name) {
	case "error_log":
	case "syslog":
		slot = 1
	default:
		return false
	}
	if callee == nil || !f.set.phpDeserializationBuiltin(f.module, callee) {
		return false
	}
	if arg, message := f.deserializationArgument(n, nodes, values, slot, "message"); arg != nil {
		message = phpTransfer(message, f.module.evidence("log_argument", arg))
		f.phpLogUse(n, phpSlot(message, "message"), arg)
		f.recordLoggingPrivacy(n, nodes, values, slot == 0)
	}
	return true
}

// phpLogUse records a log call that writes value, made of the written expressions.
func (f *phpFlow) phpLogUse(n *sitter.Node, value phpValue, written ...*sitter.Node) {
	f.configuredLogEmission(n, value.configured, written)
	var claims []analysis.Gap
	var entries []string
	for _, d := range value.deps {
		container, key := phpLogOrigin(d)
		class, hint, entry := parse.LogDataClass(f.set.sensitiveFields, container, key)
		if container == "session" {
			class = "container"
		}
		if class == "" {
			continue
		}

		entries = parse.AddFieldEntry(entries, entry)
		kind, detail := "log_sensitive_field_hint", hint+" field hint: "+key
		switch {
		case d.protection == "non_content":
			kind, detail = "log_non_content_only", "only a derived non-content fact is emitted"
		case d.protection == "unknown":
			kind, detail = "log_transform_unresolved", "unmodeled content transformation"
		case class != "container" && f.logWrites.Between(d.dep, phpLogPlace(d)):
			kind, detail = parse.LogWrittenGap(key)
		case class == "protocol_credential":
			kind, detail = "log_protocol_credential", "HTTP credential content is emitted"
		case class == "container":
			kind, detail = "log_request_container", "whole request/session container may include sensitive data"
		}
		claims = append(claims, f.gap(kind, detail, n))
	}
	if len(claims) == 0 {
		return
	}

	u := f.addUse("log_sink_candidate", n, value)
	u.SensitiveFieldEntries = entries
	u.Context = append(u.Context, f.module.evidence("logger_binding", phpCallee(n)))
	u.Gaps = append(u.Gaps, claims...)
	u.Gaps = append(u.Gaps, f.gap("log_destination_unresolved", "logger handlers/formatters/retention are unresolved", n))
}

func phpLogOrigin(d phpDep) (string, string) {
	if _, field, stored := strings.Cut(d.dep.StorageKey, "."); stored {
		return "stored", field
	}
	container, key := strings.ToLower(d.container), d.key
	switch container {
	case "get":
		container = "query"
	case "post", "request", "input":
		container = "body"
	case "cookie":
		container = "cookies"
	case "_session":
		container = "session"
	case "server":
		if header, ok := strings.CutPrefix(key, "HTTP_"); ok {
			return "headers", strings.ReplaceAll(header, "_", "-")
		}
	}
	return container, key
}

func (f *phpFlow) recordLoggingPrivacy(n *sitter.Node, nodes []*sitter.Node, values []phpValue, messageFirst bool) {
	if !f.report.WantsLoggingOperation(f.entry, f.entry.Location.Span.File) {
		return
	}
	op := parse.LoggingOperation(n, nodes, f.module.evidence("logger_binding", phpCallee(n)), f.module.evidence, func(i int) []analysis.LoggingInput {
		var sources []analysis.LoggingInput
		if i < len(values) {
			for _, d := range values[i].deps {
				container, field := phpLogOrigin(d)
				if d.dep.Source.Kind == "input_source" && container != "" && field != "" && (d.protection == "" || d.protection == "raw") && len(d.dep.Transforms) == 0 && !f.logWrites.Between(d.dep, phpLogPlace(d)) {
					sources = append(sources, parse.LoggingInput(field, d.dep))
				}
			}
		}
		return sources
	})
	op.Direct = op.Direct && messageFirst && f.depth == 0 && f.include == 0 && phpWitnessPlainArguments(n, len(nodes))
	f.report.RecordLoggingOperation(f.invocation.ID, op)
}
