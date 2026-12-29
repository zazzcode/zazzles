package langjs

import (
	"slices"
	"sort"
	"strconv"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// A row tracks which model its fields come from and where that row sits in
// the emitted value. Query and serialization projections are kept separate:
// selecting one member explicitly can bypass the model's serializer.
type disclosureRow struct {
	model                string
	read                 analysis.Evidence
	path                 []string
	field                string
	associated           bool
	labelled             string // the populate call that named the model by its label, or ""
	hiddenByParent       []int
	query, serialization []disclosureProjection
	evidence             []analysis.Evidence
	unresolved           []analysis.Evidence
}

type disclosureProjection struct {
	only, omit []string
	evidence   analysis.Evidence
}

type disclosureEmission struct {
	entry, invocation      string
	sink, operand, binding analysis.Evidence
	rows                   []disclosureRow
	context                []analysis.Evidence
}

func (f *flow) useDisclosure() bool {
	return f.set != nil && f.client == nil && f.entry.Kind == "http"
}

func disclosureKey(n *sitter.Node, src []byte) string {
	if n == nil {
		return ""
	}
	if value, ok := stringLiteral(n, src); ok {
		return value
	}
	switch n.Kind() {
	case "property_identifier", "shorthand_property_identifier", "identifier", "number":
		return n.Utf8Text(src)
	}
	return ""
}

func joinDisclosureRows(a, b []disclosureRow) []disclosureRow {
	if len(a) == 0 {
		return b
	}
	take := min(len(b), max(0, 64-len(a)))
	return append(slices.Clone(a), b[:take]...)
}

func prefixDisclosureRows(rows []disclosureRow, key string) []disclosureRow {
	out := slices.Clone(rows)
	for i := range out {
		if key == "" {
			key = "*"
		}
		out[i].path = append([]string{key}, out[i].path...)
		out[i].hiddenByParent = slices.Clone(out[i].hiddenByParent)
		for j := range out[i].hiddenByParent {
			out[i].hiddenByParent[j]++
		}
	}
	return out
}

func unresolvedDisclosureRows(rows []disclosureRow, at analysis.Evidence) []disclosureRow {
	out := slices.Clone(rows)
	for i := range out {
		out[i].unresolved = append(slices.Clone(out[i].unresolved), at)
	}
	return out
}

func (f *flow) disclosureProperty(n *sitter.Node, rows []disclosureRow) []disclosureRow {
	if len(rows) == 0 {
		return nil
	}
	var key string
	if n.Kind() == "subscript_expression" {
		index := n.ChildByFieldName("index")
		if index != nil && index.Kind() == "number" {
			return rows
		}
		key, _ = stringLiteral(index, f.module.src)
	} else {
		key = disclosureKey(n.ChildByFieldName("property"), f.module.src)
	}
	if key == "" {
		return unresolvedDisclosureRows(rows, f.module.evidence("unresolved_response_projection", n))
	}
	if key == "length" {
		return nil
	}
	var out []disclosureRow
	for _, row := range rows {
		if len(row.path) > 0 {
			if row.path[0] == key {
				row.path = row.path[1:]
				var remaining []int
				for _, hidden := range row.hiddenByParent {
					if hidden > 0 {
						remaining = append(remaining, hidden-1)
					}
				}
				row.hiddenByParent = remaining
				out = append(out, row)
			}
		} else if row.field == "" {
			row.field = key
			row.serialization = nil
			out = append(out, row)
		}
	}
	return out
}

func (f *flow) noteDisclosureEmission(call, operand *sitter.Node, v value, binding analysis.Evidence) {
	if !f.useDisclosure() || len(v.disclosureRows) == 0 {
		return
	}
	f.set.disclosurePending = append(f.set.disclosurePending, disclosureEmission{
		entry: f.entry.ID, invocation: f.invocation.ID,
		sink:    f.module.evidence(analysis.AuthorizationKind, call),
		operand: f.module.evidence("response_emission", operand), binding: binding,
		rows: v.disclosureRows, context: slices.Clone(f.context),
	})
}

func (s *moduleSet) finishResponseDisclosures(out *analysis.AnalysisReport) {
	entries := make(map[string]analysis.EntryPoint, len(out.Entries))
	for _, entry := range out.Entries {
		entries[entry.ID] = entry
	}
	seen, labels := map[string]bool{}, map[string]bool{}
	for _, pending := range s.disclosurePending {
		entry := entries[pending.entry]
		if entry.HTTP == nil || entry.Access != nil && entry.Access.RejectsAll {
			continue
		}
		for _, row := range pending.rows {
			if !row.associated || len(row.hiddenByParent) > 0 {
				continue
			}
			fields, paths, evidence := s.disclosureFields(row)
			if len(fields) == 0 {
				continue
			}
			// The definitions of a label stand for one model, so the first that shows a
			// field gives the record. The rows start with the definition nearest to the reference.
			if row.labelled != "" {
				label := pending.invocation + ":" + strconv.Itoa(pending.operand.Span.StartByte) + ":" + pending.sink.Span.File + ":" + strconv.Itoa(pending.sink.Span.StartByte) +
					":" + row.labelled + ":" + strings.Join(row.path, ".") + ":" + row.field
				if labels[label] {
					continue
				}
				labels[label] = true
			}
			key := pending.invocation + ":" + pending.sink.Span.File + ":" + strconv.Itoa(pending.sink.Span.StartByte) +
				":" + row.model + ":" + row.read.Span.File + ":" + strconv.Itoa(row.read.Span.StartByte) +
				":" + strings.Join(row.path, ".") + ":" + row.field
			for _, field := range fields {
				key += "|" + field.StorageKey
			}
			for _, e := range row.unresolved {
				key += "|" + e.Span.File + ":" + strconv.Itoa(e.Span.StartByte)
			}
			if seen[key] {
				continue
			}
			seen[key] = true
			var blockers []analysis.Gap
			for _, unknown := range row.unresolved {
				blockers = append(blockers, analysis.Gap{Kind: analysis.SecurityFieldsUnresolved,
					Detail: "The response projection or serializer may change which credential fields are emitted", At: unknown.Span})
			}
			access := []analysis.Evidence{entry.Location}
			if entry.Access != nil {
				access = append(access, entry.Access.Sources...)
			}
			safe := "no"
			switch entry.HTTP.Method {
			case "GET", "HEAD", "OPTIONS":
				safe = "yes"
			}
			control := []analysis.Evidence{pending.sink}
			var guards []analysis.AuthorizationGuard
			for _, e := range pending.context {
				switch e.Kind {
				case branchTruePrecondition, branchFalsePrecondition:
					control = append(control, e)
					// The branch is real, but whether it enforces access is
					// a separate judgment from what the body contains.
					guards = append(guards, analysis.AuthorizationGuard{Kind: analysis.GuardUnclassified, Form: "response_branch", Evidence: e})
				}
			}
			out.Uses = append(out.Uses, analysis.CandidateUse{
				ID: "disclosure:" + key, EntryID: pending.entry, InvocationContextID: pending.invocation,
				Kind: analysis.AuthorizationKind, EntryKind: entry.Kind, Sink: pending.sink, Context: evidence, Gaps: blockers,
				Authorization: &analysis.AuthorizationFacts{
					Facets: []string{analysis.FacetDataExposure}, SubjectClass: row.model,
					SubjectProvenance: analysis.SubjectEnumerated,
					Operation:         analysis.StateChange{StorageKey: row.model, Operation: "read", Span: row.read.Span},
					SecurityFields:    fields, ResponseFields: paths, Guards: guards, MethodSafe: safe,
				},
				APIModel:   analysispacks.AuthorizationContract(analysispacks.NodeAuthorizationOperation),
				Assessment: analysis.Assessment{Status: "not_run"},
				Completeness: &analysis.Completeness{
					ClaimKind: "authorization", Required: append(analysispacks.AuthorizationRoles(), "response_emission", "response_binding", "credential_role"),
					Scope: "Credential-bearing fields emitted by one HTTP response from a verified record read.",
					Evidence: map[string][]analysis.Evidence{
						"subject_selection": {row.read}, "protected_operation": {pending.sink},
						"entry_access": access, "control_flow": control,
						"response_emission": {pending.operand}, "response_binding": {pending.binding},
						"sink_binding":    {asEvidenceKind(pending.binding, "sink_binding")},
						"credential_role": evidence,
					}, Blockers: blockers,
				},
			})
		}
	}
}

func (s *moduleSet) disclosureFields(row disclosureRow) ([]analysis.SecurityFieldFact, []analysis.DisclosedField, []analysis.Evidence) {
	credentials := s.disclosureCredentials[row.model]
	names := make([]string, 0, len(credentials))
	for field := range credentials {
		if row.field == "" || row.field == field {
			names = append(names, field)
		}
	}
	sort.Strings(names)
	var fields []analysis.SecurityFieldFact
	var paths []analysis.DisclosedField
	evidence := append(slices.Clone(row.evidence), row.unresolved...)
	for _, field := range names {
		if !disclosureKeeps(row.query, field) || !disclosureKeeps(row.serialization, field) {
			continue
		}
		key := row.model + "." + field
		basis := credentials[field]
		fields = append(fields, analysis.SecurityFieldFact{StorageKey: key, Roles: []string{analysis.RoleCredential}, Evidence: basis})
		path := slices.Clone(row.path)
		if row.field == "" {
			path = append(path, field)
		} else if len(path) == 0 {
			path = []string{"$"}
		}
		paths = append(paths, analysis.DisclosedField{StorageKey: key, Path: path})
		evidence = append(evidence, basis...)
	}
	return fields, paths, evidence
}
