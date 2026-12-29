package langjs

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func (s *moduleSet) addDisclosureCredential(model, field string, evidence []analysis.Evidence) {
	if s.disclosureCredentials == nil {
		s.disclosureCredentials = map[string]map[string][]analysis.Evidence{}
	}
	if s.disclosureCredentials[model] == nil {
		s.disclosureCredentials[model] = map[string][]analysis.Evidence{}
	}
	if len(s.disclosureCredentials[model][field]) == 0 {
		s.disclosureCredentials[model][field] = evidence
	}
}

func (s *moduleSet) noteDisclosureDigest(op digestOp, site digestSite) {
	if site.detail == nil || site.attr == "" {
		return
	}
	m := site.module
	basis := []analysis.Evidence{m.evidence("credential_setter", site.detail), op.module.evidence("credential_digest", op.node)}
	for n := site.detail.Parent(); n != nil; n = n.Parent() {
		if n.Kind() != "call_expression" {
			continue
		}
		name, fields := modelInit(m, n)
		if fields == nil || name == "" || shadowed(n, name, m.src) {
			continue
		}
		id := s.modelIdentity(m, name)
		if !strings.HasPrefix(id, "sequelize:") {
			continue
		}
		field := property(fields, site.attr, m.src)
		setter := disclosureMethod(field, "set", m.src)
		callee := site.detail.ChildByFieldName("function")
		if setter != nil && containsDisclosureNode(setter, site.detail) && callee != nil &&
			textNode(callee.ChildByFieldName("object"), m.src) == "this" {
			s.addDisclosureCredential(id, site.attr, append(basis, m.evidence("credential_field", field)))
		}
		return
	}
	if site.detail.Kind() != "pair" {
		return
	}
	for _, models := range s.disclosureMongooseModels() {
		for _, info := range models {
			if info.module != m {
				continue
			}
			field := property(info.fields, site.attr, m.src)
			if field != nil && containsDisclosureNode(field, site.detail) {
				s.addDisclosureCredential(info.id, site.attr, append(basis, m.evidence("credential_field", field)))
			}
		}
	}
}

func containsDisclosureNode(outer, inner *sitter.Node) bool {
	return outer != nil && inner != nil && outer.StartByte() <= inner.StartByte() && inner.EndByte() <= outer.EndByte()
}

// A bound password comparison establishes the purpose of the exact stored
// field passed in the verifier slot, including Prisma models without setters.
func (f *flow) noteDisclosureVerifier(call, fn *sitter.Node, values []value) bool {
	if !f.useDisclosure() || len(values) == 0 {
		return false
	}
	m := f.module
	name := fn.Utf8Text(m.src)
	method := ""
	if fn.Kind() == "member_expression" {
		name = textNode(fn.ChildByFieldName("object"), m.src)
		method = memberName(m, fn)
	}
	imp, ok := m.imports[name]
	if !ok || shadowed(call, name, m.src) || bindingReassigned(m, name) {
		return false
	}
	if fn.Kind() == "identifier" {
		method = imp.name
	} else if imp.name != "default" && imp.name != "*" {
		return false
	}

	var fields value
	switch imp.module {
	case "bcrypt", "bcryptjs":
		if method != "compare" && method != "compareSync" || len(values) < 2 {
			return false
		}
		fields = values[1]
	case "otplib":
		if method != "verify" && method != "verifySync" {
			return false
		}
		fields = values[0].fields["secret"]
	default:
		return false
	}
	for _, row := range fields.disclosureRows {
		if row.field != "" && len(row.path) == 0 && len(row.unresolved) == 0 {
			f.set.addDisclosureCredential(row.model, row.field, []analysis.Evidence{
				m.evidence("credential_verifier_binding", imp.declaration),
				m.evidence("credential_verifier", call), row.read,
			})
		}
	}
	return true
}
