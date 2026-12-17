package codescan

import (
	"regexp"
	"strings"
)

type ingressKey struct {
	Kind, Framework, Method, Route, Source, Surface string
	Operation, Type, Field, Package, Service        string
	Category, Target, Event                         string
}

func typedIngress(e entry) (ingressKey, bool) {
	key := ingressKey{Kind: e.Kind}
	switch e.Kind {
	case "http":
		h := e.HTTP
		if h == nil {
			return key, false
		}
		key.Framework, key.Source, key.Surface = h.Framework, h.SourcePath, h.Surface
		if methodToken.MatchString(h.Method) {
			key.Method = strings.ToUpper(h.Method)
		}
		if descriptorRoute(h.Path) {
			key.Route = h.Path
		}
		return key, key.Method != "" && key.Route != ""
	case "graphql":
		g := e.GraphQL
		if g == nil {
			return key, false
		}
		if oneOf(g.Operation, "query", "mutation", "subscription") {
			key.Operation = g.Operation
		}
		if simpleSymbol.MatchString(g.Type) {
			key.Type = g.Type
		}
		if simpleSymbol.MatchString(g.Field) {
			key.Field = g.Field
		}
		return key, key.Operation != "" && key.Type != "" && key.Field != ""
	case "grpc":
		g := e.GRPC
		if g == nil {
			return key, false
		}
		if qualifiedSymbol.MatchString(g.Service) {
			key.Service = g.Service
		}
		if simpleSymbol.MatchString(g.Method) {
			key.Method = g.Method
		}
		if qualifiedSymbol.MatchString(g.Package) {
			key.Package = g.Package
		}
		return key, key.Service != "" && key.Method != "" && (g.Package == "" || key.Package != "")
	case "browser":
		b := e.Browser
		if b != nil {
			key.Category, key.Event, key.Target, key.Framework = b.Category, b.Event, b.Target, b.Framework
			return key, b.Category == "event" && b.Event != "" && b.Target != ""
		}
	case "function":
		if f := e.Function; f != nil {
			key.Source = e.Location.Span.File
			if f.Name != noFunctionName && safeLabel(f.Name, 128) {
				key.Operation = f.Name
			}
			return key, key.Source != "" && key.Operation != ""
		}
	}
	return key, false
}

var (
	simpleSymbol     = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*$`)
	qualifiedSymbol  = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*(\.[A-Za-z_$][A-Za-z0-9_$]*)*$`)
	methodToken      = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9!#$%&'*+.^_|~-]*$`)
	pythonDefinition = regexp.MustCompile(`^(async )?def ([A-Za-z_][A-Za-z0-9_]*)[ \t]*\(`)
)

type operationKey struct {
	Kind, APIModel, Name, Contract, Context, Binding string
}

type identity struct {
	item            Item
	ingress         ingressKey
	ingressDigest   string
	caller          string
	callerFacts     *identityFact
	invocationProof *invocationProof
	useReceiver     *identityFact
	instance        []string
	language        string
	claim, check    string
	component       string
	operation       operationKey
	roles           string
	callerAvailable bool
	complete        bool
	review          RelationshipEndpoint
	cited           claimCitations
	inputs          map[string]string
}

func identities(side boundCapture, b *budget) ([]identity, error) {
	return captureIdentities(side, b, newFactPool())
}

func captureIdentities(side boundCapture, b *budget, pool *identityFactPool) ([]identity, error) {
	return buildIdentities(side, newIdentityBuilder(side.index, b, pool))
}

func buildIdentities(side boundCapture, builder *identityBuilder) ([]identity, error) {
	if err := builder.budget.add(len(side.items) + len(side.manifest.Claims)); err != nil {
		return nil, err
	}
	inputs, inventoried, err := inputDigests(side.manifest, builder.budget)
	if err != nil {
		return nil, err
	}
	builder.inputs, builder.inventoried = inputs, inventoried
	if err := builder.indexCheckMatches(side.report.CheckMatches); err != nil {
		return nil, err
	}
	descriptors := make(map[string]scanDescriptor, len(side.manifest.Claims))
	for _, claim := range side.manifest.Claims {
		descriptors[claim.FindingID] = claim.Descriptor
	}
	out := make([]identity, 0, len(side.items))
	for _, item := range side.items {
		identity, err := builder.makeIdentity(item, descriptors[item.FindingID])
		if err != nil {
			return nil, err
		}
		out = append(out, identity)
	}
	return out, nil
}

func (m *identityBuilder) makeIdentity(item Item, desc scanDescriptor) (identity, error) {
	obs, err := m.observation(item)
	if err != nil {
		return identity{}, err
	}
	cited, err := m.citations(item, desc)
	if err != nil {
		return identity{}, err
	}
	u := m.index.uses[item.UseID]
	references := len(u.Context) + len(desc.Operands)
	for _, operand := range desc.Operands {
		references += len(operand.Roles)
	}
	if err := m.budget.add(references); err != nil {
		return identity{}, err
	}
	caller, useReceiver := m.caller(obs.caller, u.Context)
	callerHash := ""
	if caller != nil {
		callerHash = caller.hash
	}
	op := desc.Operation
	operation := operationKey{str(op.Kind), str(op.APIModelID), str(op.Name), str(op.ContractID), str(op.Context), operationBinding(u)}
	var pack string
	if desc.ComponentPack != nil {
		pack = desc.ComponentPack.ID
	}
	claim := str(desc.Kind)
	roles := comparisonValue(desc.Operands)
	completed := obs.ingress.ok && caller != nil && len(desc.Unknowns) == 0 && desc.Version == descriptorVersion &&
		claim != "" && pack != "" && operation.Kind != "" && len(desc.Operands) != 0
	id := identity{
		item: item, ingress: obs.ingress.key, ingressDigest: obs.ingress.digest, caller: callerHash, callerFacts: caller,
		instance: obs.caller.parts, invocationProof: obs.proof, useReceiver: useReceiver,
		language: obs.c.Language, claim: claim, check: str(desc.CheckID),
		component: pack, operation: operation, roles: roles, callerAvailable: caller != nil, complete: completed,
		cited: cited, inputs: m.inputs,
	}
	id.review = RelationshipEndpoint{
		EntryID: item.EntryID, InvocationID: obs.inv.ID, DispatchID: obs.d.ID, RegistrationID: obs.r.ID, CallableID: obs.c.ID,
		Language: obs.c.Language, EntryKind: obs.entry.Kind, ClaimKind: claim, CheckID: desc.CheckID,
		OperationKind: operation.Kind, APIModelID: op.APIModelID, OperationName: op.Name, OperationContract: op.ContractID,
		OperationContext: op.Context, Operands: desc.Operands,
	}
	return id, nil
}

func comparisonSymbol(s string) bool {
	normalized := strings.ReplaceAll(s, "::", ".")
	normalized = strings.ReplaceAll(strings.TrimPrefix(normalized, "\\"), "\\", ".")
	return len(s) <= 512 && qualifiedSymbol.MatchString(normalized)
}

func operationBinding(u scanUse) string {
	var symbols []string
	for _, proof := range u.Context {
		if proof.Kind == "sink_binding" && sourceBacked(proof) && comparisonSymbol(proof.Text) {
			symbols = append(symbols, proof.Text)
		}
	}
	if len(symbols) == 0 {
		return ""
	}
	return framedDigest(canonicalSet(symbols)...)
}

func sameCaller(a, b identity) bool {
	return a.caller == b.caller && compareFacts(a.callerFacts, b.callerFacts) == 0
}

func sameOperation(a, b identity) bool {
	return a.language == b.language && a.claim == b.claim && a.check == b.check &&
		a.component == b.component && a.operation == b.operation
}

func sqlRoleTransition(a, b identity) bool {
	return a.claim == "injection" && a.operation.Kind == "sql_query_candidate" &&
		len(a.review.Operands) == 1 && len(b.review.Operands) == 1 &&
		singleRole(a.review.Operands[0], "sql_text", "sql_parameters") &&
		singleRole(b.review.Operands[0], "sql_text", "sql_parameters") && a.roles != b.roles
}

func singleRole(operand descriptorOperand, first, second string) bool {
	return operand.DependencyIndex == 0 && len(operand.Roles) == 1 && oneOf(operand.Roles[0], first, second)
}
