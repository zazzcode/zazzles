package langjs

import (
	"fmt"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// call adds the storage and token facts of a call to its ordinary value flow.
func (f *flow) call(n *sitter.Node) value {
	fn, args := n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
	if f.setterValue != nil && fn != nil && args != nil && fn.Utf8Text(f.module.src) == "this.setDataValue" && args.NamedChildCount() == 2 {
		*f.setterValue = combine(*f.setterValue, f.eval(args.NamedChild(1)))
		return value{}
	}
	v := f.evalCall(n)
	if fn == nil || args == nil || f.client != nil {
		return v
	}
	if input, ok := f.generalRequestCall(fn); ok {
		at := parse.Span(f.module.file, n)
		v.gaps = slices.DeleteFunc(slices.Clone(v.gaps), func(g analysis.Gap) bool { return g.Kind == "unknown_transfer" && g.At == at })
		if len(v.deps) == 0 {
			v = combine(v, f.transfer(input, "request_call", n))
		}
	}
	f.noteTokenSigning(fn, args)
	f.sqlWrite(n, fn, args)
	if model, read, ok := f.sqlRead(n, fn, args); ok {
		v.model, v.read = model, read
	}
	return v
}

func (f *flow) evalCall(n *sitter.Node) value {
	if v, ok := f.pathImmediate(n); ok {
		return v
	}
	fn := n.ChildByFieldName("function")
	args := n.ChildByFieldName("arguments")
	if fn == nil {
		return value{}
	}
	name, recorded := fn.Utf8Text(f.module.src), len(f.uses)
	f.interpreterCall(n, fn, args)
	if f.pageEffect(n, fn, args) {
		return value{}
	}
	if input, evidence := nativeHashHex(f.module, n); input != nil {
		v := f.eval(input)
		for _, e := range evidence {
			f.context = append(f.context, e)
			if e.Kind == "native_hash_hex" {
				v = f.transfer(v, e.Kind, n)
			}
		}
		return v
	}
	if f.client != nil {
		if v, handled := f.reactCall(n, fn, args); handled {
			return v
		}
		if v, handled := f.clientCall(n, fn, args); handled {
			return v
		}
	}
	// Recording a filesystem candidate is additive and precedes the template-file
	// read model, which otherwise consumes fs.readFile calls whole.
	if f.client == nil {
		f.pathCall(n, fn, args)
	}
	if modeled, handled := f.templateCall(n, fn, args); handled {
		f.handedByName(n, fn, args)
		return modeled
	}
	if inner := jsonRoundTrip(f.module, n); inner != nil {
		return f.transfer(f.eval(inner), "json_copy", n)
	}
	// An outer chained call must still visit its receiver, including a query call.
	// Its result is kept so a.b().c() still depends on what a.b() depended on.
	var chained value
	if fn.Kind() == "member_expression" {
		obj := fn.ChildByFieldName("object")
		if obj != nil && (obj.Kind() == "call_expression" || obj.Kind() == "new_expression") {
			chained = f.eval(obj)
		}
	}
	modelValue, modelCall := f.modelCallValue(n, fn, chained)
	var values []value
	var mapped *value
	var handed []int
	if args != nil {
		for i := uint(0); i < args.NamedChildCount(); i++ {
			arg := args.NamedChild(i)
			if f.outside != nil && !f.outside.all && (arg.Kind() == "identifier" || arg.Kind() == "member_expression") && f.set.languageCallback(f.module, n, arg) && len(f.outside.functionsAt(f.module, arg)) > 0 {
				handed = append(handed, len(values)) // read after the other arguments
				values = append(values, f.eval(arg))
			} else if isFunction(arg) && f.outside != nil && !f.outside.all && f.set.languageCallback(f.module, n, arg) {
				// Written in place, it gets the same values as one handed by its name.
				handed = append(handed, len(values))
				values = append(values, value{})
			} else if isFunction(arg) && f.outside != nil {
				from := chained
				if fn.Kind() == "member_expression" && len(chained.deps) == 0 {
					from = f.eval(fn.ChildByFieldName("object"))
				}
				f.enterClosure(arg, from)
				values = append(values, value{})
			} else if isFunction(arg) && modelCall {
				result := f.modelCallback(arg, modelValue, name)
				if strings.HasSuffix(name, ".map") {
					mapped = &result
				}
				values = append(values, value{})
			} else if isFunction(arg) && f.client == nil && (continuationCall(fn, f.module.src) || f.respondsInCallback(arg) || f.showsPageIn(arg)) {
				f.enterContinuation(arg)
				values = append(values, value{})
			} else {
				values = append(values, f.eval(arg))
			}
		}
	}
	if len(handed) > 0 {
		f.enterHandedArguments(n, fn, args, chained, values, handed)
	}
	if mapped != nil {
		return f.transfer(*mapped, "collection_map", n)
	}
	if f.client == nil {
		f.setFields(n, fn, args, values)
	}
	defer f.pageCall(n, fn, args, slices.Clone(values), recorded)
	disclosureVerifier := f.noteDisclosureVerifier(n, fn, values)
	f.configuredSigning(n, fn, args, values)
	f.pollutionCall(n, fn, args, values)
	f.deserializationCall(n, fn, args, values)
	if f.responseCall(n, fn, args, values) {
		return value{}
	}
	if f.nextJSONResponse(n, fn, values) {
		return value{gaps: []analysis.Gap{f.gap("unknown_call_result", "response object is not modeled", n)}}
	}
	// Recording a process candidate is additive: the call is then handled exactly as
	// before, so existing candidates, gaps and identities are unchanged.
	f.commandCall(n, fn, args)
	f.prismaRawStorage(n, args)
	if modelCall {
		f.recordStorageWrite(n, fn, args, values, modelValue)
		if f.web != nil && f.web.surface == "server_action" && modelValue.read == nil && len(values) > 0 {
			f.noteNextBoundary("action_write", n, values[0])
		}
		// A Prisma write resolves to the stored row, which echoes its data fields.
		if strings.HasPrefix(modelValue.model, "prisma:") && modelValue.read == nil && len(values) > 0 {
			data := values[0].fields["data"]
			echoed := combine(modelValue, data)
			echoed.fields = data.fields
			modelValue = echoed
		}
	}
	// A verified logger is an emission sink, not a validator of its arguments.
	if binding, ok := f.logSink(n, fn); ok {
		f.recordLogSink(n, binding, values)
		f.recordLoggingPrivacy(n, binding, args, values)
		return value{gaps: []analysis.Gap{f.gap("unknown_call_result", "logger return value is not modeled", n)}}
	}
	kind := queryKind(name, args, f.module.src, values)
	if kind == "" && modelCall && strings.HasPrefix(modelValue.model, "mongoose:") && requestDeps(values) {
		if prop := fn.ChildByFieldName("property"); prop != nil {
			switch prop.Utf8Text(f.module.src) {
			case "find", "findOne", "findById", "update", "updateOne", "deleteOne":
				kind = "nosql_query_candidate"
			}
		}
	}
	if kind == "" && f.set != nil && len(values) > 0 {
		if _, _, ok := f.set.prismaFilterCall(f.module, n); ok && f.set.unvalidatedBody(values[0].fields["where"]) {
			kind = "nosql_query_candidate"
		}
	}
	if kind == "" && collectionWrite(name) && requestDeps(values) && f.set != nil {
		probe := analysis.CandidateUse{Sink: f.module.evidence("nosql_query_candidate", n)}
		if len(f.set.collectionBinding(probe)) > 0 {
			kind = "nosql_query_candidate"
		}
	}
	if kind == "" && f.client == nil && len(values) > 0 && len(values[0].deps) > 0 {
		// Only request data in the SQL text slot is a claim; a bound values array is not.
		if _, ok := sqlJSCall(f.module, fn); ok {
			kind = "sql_query_candidate"
		} else if f.set != nil {
			if _, _, _, ok := f.set.sqlLibraryCall(f.module, n); ok {
				kind = "sql_query_candidate"
			}
		}
	}
	var outbound *analysis.OutboundFacts
	var outboundBinding []analysis.Evidence
	op, contract, binding, dest, verified := f.outboundOperation(n, fn, args)
	// Name-shaped clients (fetch/axios/http/https.*) stay outbound observations even when
	// the binding is shadowed; never treat every unrelated `.get` / `.request` as outbound.
	isNamedClient := name == "fetch" || name == "axios" || strings.HasPrefix(name, "axios.") ||
		strings.HasPrefix(name, "http.") || strings.HasPrefix(name, "https.")
	if verified || isNamedClient {
		kind = "outbound_http_candidate"
		var destNode *sitter.Node
		destValue := value{}
		if args != nil && args.NamedChildCount() > 0 && len(values) > 0 {
			destNode, destValue = args.NamedChild(0), values[0]
			if dest > 0 && dest < len(values) {
				destNode, destValue = args.NamedChild(uint(dest)), values[dest]
			}
		}
		if verified && (strings.HasPrefix(op, "http.") || strings.HasPrefix(op, "https.")) && destNode != nil && destNode.Kind() == "object" {
			destValue = f.httpOptionsDestination(destNode, destValue)
		}
		if verified {
			f.configuredOutbound(n, args, values, op, dest, destNode, destValue, binding)
		}
		outbound = f.outboundDestination(destNode, destValue, op, contract, binding)
		internalPath := false
		if verified && outbound.DestinationOrigin == analysis.DestinationRequest && (f.web != nil || f.outside != nil) && f.fixedOriginRequestPath(destNode) {
			// A fixed (constant or configured) origin with a request-derived path is
			// a request into the app's own or a fixed service: a path observation
			// (request_path_in_internal_url), never forgery of an attacker-chosen host.
			internalPath = true
			g := f.gap("request_path_in_internal_url", "a request-derived value is inserted into the path of a fixed-origin server request; ../ or %2F may redirect it to another internal endpoint", destNode)
			for i := range values {
				if i == dest || (dest <= 0 && i == 0) {
					values[i].gaps = append(append([]analysis.Gap{}, values[i].gaps...), g)
				}
			}
		}
		if verified && outbound.DestinationOrigin == analysis.DestinationRequest && !internalPath {
			// A verified client with a request-derived destination is an SSRF claim
			// over that operand only; other arguments are data, not destination control.
			kind = "ssrf_candidate"
			if !hasAlternativeDestination(outbound.Provenance) {
				outbound.Provenance = nil
			}
			outbound.Operation, outbound.ContractID = op, contract
			outboundBinding = binding
			values = []value{destValue}
		}
	}
	if kind != "" {
		v := value{}
		for i, a := range values {
			if kind == "sql_query_candidate" {
				a.deps = append([]analysis.Dependency{}, a.deps...)
				slot := "sql_options"
				if i == 0 {
					slot = "sql_text"
					if sequelizeFinderName(name) {
						// A finder's where object holds bound values, not SQL text.
						slot = "finder_value"
					}
				}
				for j := range a.deps {
					a.deps[j].SinkSlot = slot
				}
			}
			if kind == "ssrf_candidate" {
				a.deps = append([]analysis.Dependency{}, a.deps...)
				for j := range a.deps {
					a.deps[j].SinkSlot = analysis.OutboundSlotDestination
				}
			}
			v = combine(v, a)
		}
		if len(v.deps) > 0 || len(v.gaps) > 0 || kind == "outbound_http_candidate" {
			gaps := append(append([]analysis.Gap{}, f.gaps...), v.gaps...)
			gaps = append(gaps, f.structureGaps(kind, args, values, n)...)
			if kind != "ssrf_candidate" && !(kind == "outbound_http_candidate" && verified) {
				gaps = append(gaps, f.gap("sink_binding_unverified", "candidate API shape; library binding/argument roles require review", n))
			}
			if kind == "outbound_http_candidate" || kind == "ssrf_candidate" {
				gaps = append(gaps, f.gap("external_response_unresolved", "remote response and asynchronous continuation are not modeled", n))
			}
			context := append([]analysis.Evidence{}, f.context...)
			use := analysis.CandidateUse{ID: fmt.Sprintf("use:%s:%s:%d", f.invocation.ID, f.module.file, n.StartByte()), EntryID: f.entry.ID, InvocationContextID: f.invocation.ID, Kind: kind, Sink: f.module.evidence(kind, n), Dependencies: v.deps, Context: context, Gaps: gaps, Assessment: analysis.Assessment{Status: "not_run"}}
			if kind == "ssrf_candidate" {
				use.Context = append(use.Context, outboundBinding...)
				for i := range v.deps {
					outbound.Paths = append(outbound.Paths, analysis.CommandPath{Dependency: i, Operand: analysis.OutboundSlotDestination})
				}
			}
			if outbound != nil {
				use.Outbound = outbound
			}
			f.addUse(use)
			if kind == "sql_query_candidate" {
				f.sqlTextTwin(n, fn, args, values, use.ID)
			}
		}
		// Response values are new external sources, never aliases of request arguments.
		if modelCall {
			return f.storedResult(n, fn, values, modelValue)
		}
		if kind == "ssrf_candidate" && f.web != nil {
			// The body of a request-chosen URL is attacker-controlled content.
			fetched := f.module.evidence("fetched_content", n)
			return value{web: "fetchedResponse", deps: []analysis.Dependency{{Source: fetched, Transfers: []analysis.Evidence{}}}}
		}
		return value{gaps: []analysis.Gap{f.gap("unknown_call_result", "sink/transport return value is not modeled", n)}}
	}
	if modelCall {
		return f.storedResult(n, fn, values, modelValue)
	}
	f.storeCall(n, args, values)
	f.storeMethodCall(n, fn, values)
	if v, ok := f.validationHelperCall(n, values); ok {
		return v
	}
	if v, ok := f.directZodParse(n, values); ok {
		return v
	}
	if f.set != nil && f.set.pgliteFactory(f.module, n) {
		return value{} // a verified database client; its setup is not request flow
	}
	ret, entered, precise := f.enterHelper(n, name, values)
	if _, ok := f.pageCallee(n); ok && !entered {
		f.notePageLimit(n)
	}
	// A call that only the shared module lookup follows is entered so that the
	// operations in its helper are recorded; its value stays the one a call that
	// is not followed gets, plus the dependencies the followed result adds.
	lookupOnly := entered && f.set != nil && f.set.lookupOnlyCall(f.module, n)
	unfollowed := !entered || lookupOnly
	if unfollowed {
		f.sqlTextRecord(n, fn, args, values)
	}
	if v, ok := f.ownAPIHelperCall(n, values, ret, entered && precise && !lookupOnly); ok {
		return v
	}
	if entered && precise && !lookupOnly {
		return ret
	}
	if f.client == nil {
		f.setFields(n, fn, args, values)
	}
	// A helper that contains the sink is not a validator of its arguments.
	if unfollowed {
		if f.entry.Kind == "graphql" || f.entry.Kind == "grpc" {
			for _, v := range values {
				if len(v.deps) > 0 && !nativeStringOperation(f.module, n) {
					origin := "resolver-derived"
					if f.entry.Kind == "grpc" {
						origin = "gRPC request-derived"
					}
					f.gaps = append(f.gaps, f.gap("input_helper_unresolved", "Unresolved call receives a "+origin+" value before this operation: "+name, n))
				}
				if v.grpcInput != nil {
					f.gaps = append(f.gaps, f.gap("grpc_argument_escape", "Call/request object reaches unresolved call: "+name, n))
				}
				if v.graphqlArgs != nil {
					f.gaps = append(f.gaps, f.gap("graphql_argument_escape", "Argument object reaches an unresolved call: "+name, n))
				}
			}
		}
		f.noteInputTouch(values, name)
	}
	// An in-repository callee that inline expansion did not resolve: a closed
	// summary with inert arguments gives the empty result.
	if f.set != nil && f.helpers != nil {
		if hm, helper := f.set.resolveCallBase(f.module, n); helper != nil && f.closedSummaryCall(n, hm, helper, values) {
			return value{}
		}
	}
	parts := slices.Clone(values)
	// Method results may depend on their receiver (for example input.trim()).
	if fn.Kind() == "member_expression" {
		obj := fn.ChildByFieldName("object")
		if f.namespaceCallee(n, fn) {
			// A function exported by a scanned module and called through a namespace
			// import is a known callee, not a method of a value.
		} else if obj != nil && obj.Kind() != "call_expression" {
			parts = append(parts, f.eval(obj))
		} else if obj != nil {
			parts = append(parts, chained)
		}
	}
	copies := (name == "Object.assign" || name == "Object.freeze") && !shadowed(n, "Object", f.module.src) && !moduleBinds(f.module, "Object")
	var here []bool
	if copies {
		parts = values
		for i := uint(0); i < args.NamedChildCount(); i++ {
			here = append(here, writtenHere(args.NamedChild(i)))
		}
	}
	v := f.anyArgument(parts, here, n)
	if len(v.deps) > 0 {
		v.gaps = append(v.gaps, f.gap("unknown_transfer", "call may transform or discard its arguments: "+name, n))
		// enterHelper already recorded the definition when the body was analyzed.
		if !entered {
			if hm, helper := f.set.resolveBase(f.module, name); hm != nil && helper != nil && !shadowed(n, name, f.module.src) {
				f.context = append(f.context, hm.evidence("helper_definition", helper))
			}
		}
	}
	if len(v.deps) == 0 && !f.independentCall(n) {
		v.gaps = append(v.gaps, f.gap("unknown_call_result", "call result is not modeled: "+name, n))
	}
	v = f.transfer(v, "call_argument_dependency", n)
	if disclosureVerifier {
		v.disclosureRows = nil
	} else if len(v.disclosureRows) > 0 && !(name == "JSON.stringify" && !shadowed(n, "JSON", f.module.src) && !moduleBinds(f.module, "JSON") && len(values) == 1) {
		v.disclosureRows = unresolvedDisclosureRows(v.disclosureRows, f.module.evidence("unresolved_serializer", n))
	}
	if len(v.configuration) > 0 && !f.configuredContentCall(n, fn) && !nonContentNode(n, f.module.src) {
		v.configuration = v.configuration.Transfer(f.module.evidence("configuration_transform", n), analysis.ConfiguredUnknownContent)
	}
	v.configuration = parse.JoinConfiguration(v.configuration, f.configurationRead(f.module, n, 0))
	if lookupOnly && precise {
		v.deps = addNewSources(v.deps, ret.deps)
	}
	return v
}

// anyArgument is the result of a call that was not read: any of the values it got. A field of
// it is known only when every value with an origin names that field. Otherwise the call can have
// put another value there, and a read of the field gets the whole result, with its limits.
// A function that only copies fields does not do that. here reports, for such a function, the
// arguments that are written in the call.
func (f *flow) anyArgument(values []value, here []bool, call *sitter.Node) value {
	v := f.anyOf(values, call)
	if here != nil { // the loop below leaves out the fields that an argument can have beside its own
		v = f.anyOf(values[:min(1, len(values))], call)
		for _, next := range values[min(1, len(values)):] {
			v = f.join(v, next, true, true, call, 0)
		}
	}
	fields := map[string]value{}
	for name, field := range v.fields {
		known := true
		for i, a := range values {
			_, named := a.fields[name]
			known = known && (named || withoutOrigin(a) || a.allFields && i < len(here) && here[i])
		}
		if known {
			fields[name] = field
		}
	}
	if v.fields != nil {
		v.fields = fields
	}
	v.allFields = false
	return v
}

func continuationCall(fn *sitter.Node, src []byte) bool {
	if fn.Kind() != "member_expression" {
		return false
	}
	prop := fn.ChildByFieldName("property")
	if prop == nil {
		return false
	}
	switch prop.Utf8Text(src) {
	case "then", "catch", "finally":
		return true
	}
	return false
}

// enterContinuation follows a promise continuation with the handler's request,
// response and closure bindings. Its parameters are external results, not request
// data; scheduling and rejection ordering remain unmodeled.
func (f *flow) enterContinuation(fn *sitter.Node) {
	if f.depth >= 3 {
		f.gaps = append(f.gaps, f.gap("unsupported_callback", "promise continuation depth limit reached", fn))
		return
	}
	child := *f
	child.env = copyValues(f.env)
	child.context = append(append([]analysis.Evidence{}, f.context...), f.module.evidence("async_continuation", fn))
	child.gaps = append(append([]analysis.Gap{}, f.gaps...), f.gap("async_continuation", "promise continuation traversed; scheduling and rejection paths are not modeled", fn))
	child.uses, child.returns = nil, nil
	child.depth = f.depth + 1
	if params, ok := functionParameters(fn, f.module.src); ok {
		for _, p := range params {
			child.env[p.name] = value{gaps: []analysis.Gap{{Kind: "async_result_unresolved", Detail: "continuation argument is an external result: " + p.name, At: parse.Span(f.module.file, p.node)}}}
			if p.name == child.request {
				child.request = ""
			}
			if p.name == child.response {
				child.response = ""
			}
		}
	}
	child.statements(fn.ChildByFieldName("body"))
	f.uses = append(f.uses, child.uses...)
	for _, g := range child.gaps[len(f.gaps)+1:] {
		switch g.Kind {
		case "work_limit", "helper_call_limit", "recursive_helper":
			f.gaps = append(f.gaps, g)
		}
	}
	f.work = child.work
}

// awaited applies await semantics to the value of an awaited expression n (an
// await_expression, or a generic call whose await keyword was blanked).
func (f *flow) awaited(n *sitter.Node, v value) value {
	if f.client != nil && v.apiPath != "" || f.client == nil && v.apiPath != "" && f.set != nil && f.set.ownAPIValue(v) {
		// A verified client HTTP call, or a server helper returning its own
		// API's JSON body, resolves to its response data.
		return f.transfer(v, "await_response", n)
	}
	inner := n
	if n.Kind() == "await_expression" && n.NamedChildCount() == 1 {
		inner = unwrapTS(n.NamedChild(0))
	}
	if strings.HasPrefix(v.model, "prisma:") {
		return f.transfer(v, "await_database_row", n)
	}
	if f.web != nil && inner.Kind() == "call_expression" && f.webAwaitable(inner) {
		return f.transfer(v, "await_request_read", n)
	}
	v.gaps = append(v.gaps, f.gap("async_response_unresolved", "await response/continuation semantics not modeled", n))
	return f.transfer(v, "await", n)
}
