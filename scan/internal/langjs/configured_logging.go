package langjs

import (
	"fmt"
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// configurationRead only resolves reads and immutable aliases. Evaluating an
// arbitrary default in this pass would also change unrelated analyzer paths.
func (f *flow) configurationRead(m *sourceModule, n *sitter.Node, depth int) parse.ConfigurationPaths {
	n = unwrapTS(n)
	if (f.configuredLogs == nil && f.entry.Kind != "http") || n == nil || depth > 4 {
		return nil
	}
	src := m.src
	switch n.Kind() {
	case "member_expression", "subscript_expression":
		probe := flow{module: m}
		if probe.environmentRead(n, n) && !bindingReassigned(m, "process") {
			// An unresolved key still reads the environment but can't be joined
			// with another read by name. Restrict this adapter to literal keys.
			if n.Kind() == "member_expression" || stringKey(n.ChildByFieldName("index"), src) != "" {
				return parse.ConfigurationRead(m.evidence("environment_read", n), f.context)
			}
		}
	case "call_expression":
		fn := n.ChildByFieldName("function")
		if fn != nil && fn.Kind() == "member_expression" && memberName(m, fn) == "get" {
			root := fn.ChildByFieldName("object")
			arg := firstArg(n.ChildByFieldName("arguments"))
			if imp, ok := configurationImport(m, n, root, "config"); ok && stringKey(arg, src) != "" {
				return parse.ConfigurationRead(m.evidence("configuration_read", n), f.context).
					Transfer(m.evidence("configuration_binding", imp.declaration), "")
			}
		}
	case "identifier", "shorthand_property_identifier":
		name := n.Utf8Text(src)
		if shadowed(n, name, src) || bindingReassigned(m, name) {
			return nil
		}
		target, key := m, name
		if imp, ok := m.imports[name]; ok {
			target, key = f.set.importModule(m, imp.module), imp.name
			if target == nil || !exportedName(target, key) || bindingReassigned(target, key) {
				return nil
			}
		}
		init := topConstInitializer(target, key)
		if init != nil {
			// A module constant is acquired once, independently of callers.
			module := *f
			module.context = nil
			return module.configurationRead(target, init, depth+1).Transfer(m.evidence("configuration_alias", n), "")
		}
	}
	return nil
}

func stringKey(n *sitter.Node, src []byte) string {
	key, _ := stringLiteral(n, src)
	return key
}

func configurationImport(m *sourceModule, at, receiver *sitter.Node, module string) (importBinding, bool) {
	if receiver == nil || receiver.Kind() != "identifier" {
		return importBinding{}, false
	}
	name := receiver.Utf8Text(m.src)
	imp, ok := m.imports[name]
	return imp, ok && imp.module == module && (imp.name == "default" || imp.name == "*") &&
		!shadowed(at, name, m.src) && !bindingReassigned(m, name)
}

func (f *flow) explicitUndefined(n *sitter.Node) bool {
	n = unwrapTS(n)
	return n != nil && n.Utf8Text(f.module.src) == "undefined" && !shadowed(n, "undefined", f.module.src) &&
		!moduleBinds(f.module, "undefined") && !bindingReassigned(f.module, "undefined")
}

func (f *flow) configurationProjection(n *sitter.Node, base value, field string) parse.ConfigurationPaths {
	if read := f.configurationRead(f.module, n, 0); len(read) > 0 {
		return read
	}
	if field == "[]" {
		field = stringKey(n.ChildByFieldName("index"), f.module.src)
	}
	e := f.module.evidence("configuration_projection", n)
	if selected, ok := base.fields[field]; ok {
		return selected.configuration.Transfer(e, "")
	}
	if base.pathObjectClosed && field != "" {
		return nil
	}
	state := analysis.ConfiguredUnknownContent
	switch {
	case field == "length":
		state = analysis.ConfiguredNonContent
	case base.configuredURL && (field == "host" || field == "hostname" || field == "origin" || field == "protocol" || field == "port"):
		state = analysis.ConfiguredURLMetadata
	case base.configuredURL && (field == "href" || field == "username" || field == "password" ||
		field == "pathname" || field == "search" || field == "hash"):
		state = analysis.ConfiguredContent
	}
	return base.configuration.Transfer(e, state)
}

func (f *flow) boundURL(n *sitter.Node) bool {
	m := f.module
	ctor, args := n.ChildByFieldName("constructor"), n.ChildByFieldName("arguments")
	if ctor == nil || ctor.Kind() != "identifier" || args == nil || args.NamedChildCount() != 1 {
		return false
	}
	name := ctor.Utf8Text(m.src)
	if shadowed(n, name, m.src) || bindingReassigned(m, name) {
		return false
	}
	if imp, ok := m.imports[name]; ok {
		return (imp.module == "url" || imp.module == "node:url") && imp.name == "URL"
	}
	return name == "URL" && !moduleBinds(m, name)
}

func (f *flow) configuredContentCall(n, fn *sitter.Node) bool {
	m := f.module
	if contentPreservingCall(n, m.src) {
		// The existing conversion table follows character content. Require
		// the actual global binding for its namespace or function forms.
		name := fn.Utf8Text(m.src)
		switch name {
		case "String", "JSON.stringify":
			root := strings.Split(name, ".")[0]
			return !moduleBinds(m, root) && !bindingReassigned(m, root)
		}
		return true
	}
	if fn.Kind() == "member_expression" {
		if _, ok := configurationImport(m, n, fn.ChildByFieldName("object"), "colors/safe"); ok {
			switch memberName(m, fn) {
			case "bold", "dim", "italic", "underline", "inverse", "hidden", "strikethrough",
				"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white", "gray", "grey":
				return true
			}
		}
	}
	return false
}

func (f *flow) configuredLogEmission(n *sitter.Node, binding analysis.Evidence, values []value) {
	args := n.ChildByFieldName("arguments")
	fn := n.ChildByFieldName("function")
	var paths parse.ConfigurationPaths
	// Winston's first argument in the multi-argument form is a level.
	level := len(values) > 1 && memberName(f.module, fn) == "log" && fn.ChildByFieldName("object").Utf8Text(f.module.src) != "console"
	for i, v := range values {
		if i == 0 && level {
			continue
		}
		if len(v.configuration) == 0 {
			continue
		}
		operand := f.module.evidence("log_argument", args.NamedChild(uint(i)))
		paths = parse.JoinConfiguration(paths, v.configuration.Transfer(operand, ""))
	}
	id := fmt.Sprintf("use:%s:%s:%d:configured-log", f.invocation.ID, f.module.file, n.StartByte())
	harmless := f.set == nil || !f.set.loggerGiven(f.module, fn.ChildByFieldName("object"), 0)
	for i := uint(0); i < args.NamedChildCount(); i++ {
		if a := args.NamedChild(i); a.Kind() != "comment" && !(i == 0 && level) {
			harmless = harmless && f.module.visiblyHarmless(a, paths, 0)
		}
	}
	if !harmless && !paths.WritesContent() {
		f.configuredLogs.UnknownContent(id)
	}
	sink := f.module.evidence("log_sink_candidate", n)
	f.configuredLogs.Emission(analysis.CandidateUse{
		ID:      id,
		EntryID: f.entry.ID, EntryKind: f.entry.Kind, InvocationContextID: f.invocation.ID,
		Kind: sink.Kind, Sink: sink, Context: append(append([]analysis.Evidence{}, f.context...), binding),
		Assessment: analysis.Assessment{Status: "not_run"},
	}, paths)
}

func (f *flow) configuredOutbound(call, args *sitter.Node, values []value, op string, dest int, destNode *sitter.Node, destValue value, binding []analysis.Evidence) {
	if f.configuredLogs == nil {
		return
	}
	m := f.module
	evidence := append(append([]analysis.Evidence{}, binding...), m.evidence("credential_role_operation", call))
	if destNode != nil && len(destValue.configuration) > 0 {
		f.configuredLogs.Role(destValue.configuration, analysis.ConfiguredDestination, m.evidence("credential_role_operand", destNode), evidence, f.context)
	}
	options := dest + 1
	switch op {
	case "axios.post", "axios.put", "axios.patch", "axios.postForm", "axios.putForm", "axios.patchForm":
		options++
	case "http.get", "http.request", "https.get", "https.request":
		if destNode != nil && destNode.Kind() == "object" {
			options = dest
		}
	}
	if options < 0 || options >= len(values) {
		return
	}
	for _, field := range configuredFieldNames(values[options].fields, "headers") {
		headers := values[options].fields[field]
		for _, key := range []string{"authorization", "proxy-authorization"} {
			for _, name := range configuredFieldNames(headers.fields, key) {
				header := headers.fields[name]
				if len(header.configuration) == 0 {
					continue
				}
				node := args.NamedChild(uint(options))
				if literal := property(property(node, field, m.src), name, m.src); literal != nil {
					node = literal
				}
				f.configuredLogs.Role(header.configuration, analysis.ConfiguredAuthorization, m.evidence("credential_role_operand", node), evidence, f.context)
			}
		}
	}
}

func (f *flow) configuredSigning(call, fn, args *sitter.Node, values []value) {
	if f.configuredLogs == nil || len(values) < 2 || len(values[1].configuration) == 0 ||
		fn.Kind() != "member_expression" || memberName(f.module, fn) != "sign" {
		return
	}
	m := f.module
	if imp, ok := configurationImport(m, call, fn.ChildByFieldName("object"), "jsonwebtoken"); ok {
		bindings := []analysis.Evidence{m.evidence("sink_binding", imp.declaration), m.evidence("credential_role_operation", call)}
		operand := m.evidence("credential_role_operand", args.NamedChild(1))
		f.configuredLogs.Role(values[1].configuration, analysis.ConfiguredSigningKey, operand, bindings, f.context)
	}
}

func unquoteConfigurationKey(name string) string { return strings.Trim(name, "`'\"") }

func configuredFieldNames(fields map[string]value, key string) []string {
	var names []string
	for name := range fields {
		if strings.EqualFold(unquoteConfigurationKey(name), key) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}
