package langjs

import (
	"slices"
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

type disclosureModel struct {
	key        string // the definition, as modelKey names it
	id         string
	module     *sourceModule
	fields     *sitter.Node
	options    *sitter.Node
	serializer *sitter.Node
}

type disclosureRelation struct {
	target, alias string
	evidence      analysis.Evidence
}

func (s *moduleSet) disclosureModelFiles() []string {
	files := make([]string, 0, len(s.allowed))
	for file := range s.allowed {
		files = append(files, file)
	}
	sort.Strings(files)
	return files
}

func (s *moduleSet) sequelizeDisclosureModel(id string) *disclosureModel {
	if s.disclosureSequelize == nil {
		s.disclosureSequelize = map[string]*disclosureModel{}
	}
	if cached, ok := s.disclosureSequelize[id]; ok {
		return cached
	}
	parts := strings.SplitN(id, ":", 3)
	if len(parts) != 3 || parts[0] != "sequelize" {
		return nil
	}
	m, err := s.load(parts[1])
	if err != nil {
		return nil
	}
	info := &disclosureModel{id: id, module: m}
	if defs := s.modelEvidence[id]; len(defs) > 0 {
		for i := uint(0); i < m.tree.RootNode().NamedChildCount(); i++ {
			decl := m.tree.RootNode().NamedChild(i)
			if decl.Kind() == "export_statement" {
				decl = decl.ChildByFieldName("declaration")
			}
			if decl == nil || decl.StartByte() != uint(defs[0].Span.StartByte) {
				continue
			}
			info.serializer = disclosureMethod(decl.ChildByFieldName("body"), "toJSON", m.src)
		}
	}
	walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
		name, fields := modelInit(m, call)
		if name == parts[2] && fields != nil && info.fields == nil {
			info.fields = fields
			info.options = call.ChildByFieldName("arguments").NamedChild(1)
		}
	})
	s.disclosureSequelize[id] = info
	return info
}

func disclosureMethod(obj *sitter.Node, name string, src []byte) *sitter.Node {
	for i := uint(0); obj != nil && i < obj.NamedChildCount(); i++ {
		c := obj.NamedChild(i)
		if c.Kind() == "method_definition" && disclosureKey(c.ChildByFieldName("name"), src) == name {
			return c
		}
	}
	return nil
}

func (s *moduleSet) sequelizeDisclosureRelations(parent string) []disclosureRelation {
	if s.disclosureRelations == nil {
		s.disclosureRelations = map[string][]disclosureRelation{}
		for _, file := range s.disclosureModelFiles() {
			m, err := s.load(file)
			if err != nil {
				continue
			}
			walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
				fn := call.ChildByFieldName("function")
				if fn == nil || fn.Kind() != "member_expression" {
					return
				}
				method := memberName(m, fn)
				switch method {
				case "belongsTo", "hasOne", "hasMany", "belongsToMany":
				default:
					return
				}
				args := namedArgs(call.ChildByFieldName("arguments"))
				from := s.disclosureModelBinding(m, call, fn.ChildByFieldName("object"))
				if !strings.HasPrefix(from, "sequelize:") || len(args) == 0 {
					return
				}
				to := s.disclosureModelBinding(m, call, args[0])
				if !strings.HasPrefix(to, "sequelize:") {
					return
				}
				alias := ""
				if len(args) > 1 {
					if as := property(args[1], "as", m.src); as != nil {
						alias, _ = stringLiteral(as, m.src)
						if alias == "" {
							return
						}
					}
				}
				if alias == "" {
					alias = to[strings.LastIndex(to, ":")+1:]
					if method == "hasMany" || method == "belongsToMany" {
						alias += "s"
					}
				}
				s.disclosureRelations[from] = append(s.disclosureRelations[from], disclosureRelation{to, alias, m.evidence("model_association", call)})
			})
		}
	}
	return s.disclosureRelations[parent]
}

func (s *moduleSet) disclosureModelBinding(m *sourceModule, at, n *sitter.Node) string {
	n = unwrapTS(n)
	if n == nil || n.Kind() != "identifier" {
		return ""
	}
	name := n.Utf8Text(m.src)
	if shadowed(at, name, m.src) {
		return ""
	}
	return s.modelIdentity(m, name)
}

func (f *flow) disclosureFinder(call *sitter.Node, id string) []disclosureRow {
	if !f.useDisclosure() {
		return nil
	}
	opts := unwrapTS(firstArg(call.ChildByFieldName("arguments")))
	read := f.module.evidence("storage_query", call)
	if strings.HasPrefix(id, "sequelize:") {
		if opts != nil && opts.Kind() != "object" && memberName(f.module, call.ChildByFieldName("function")) == "findByPk" {
			opts = unwrapTS(call.ChildByFieldName("arguments").NamedChild(1))
		}
		return f.sequelizeDisclosureRows(id, read, opts, nil, false, 0)
	}
	var rows []disclosureRow
	for _, info := range f.mongooseDisclosureModels(call, id) {
		rows = joinDisclosureRows(rows, []disclosureRow{{model: info.id, read: read, query: mongooseHidden(info)}})
	}
	return rows
}

func (f *flow) sequelizeDisclosureRows(id string, read analysis.Evidence, opts *sitter.Node, route []string, unscoped bool, depth int) []disclosureRow {
	m := f.module
	info := f.set.sequelizeDisclosureModel(id)
	row := disclosureRow{model: id, read: read, path: route, associated: depth > 0}
	if info != nil {
		if !unscoped {
			if scope := property(info.options, "defaultScope", info.module.src); scope != nil {
				disclosureAttributes(&row, info.module, property(scope, "attributes", info.module.src))
			}
		}
		if info.serializer != nil {
			disclosureSerializer(&row, info.module, info.serializer)
		}
	}
	disclosureAttributes(&row, m, property(opts, "attributes", m.src))
	if opts != nil && opts.Kind() != "object" {
		row.unresolved = append(row.unresolved, m.evidence("unresolved_query_projection", opts))
	}
	out := []disclosureRow{row}
	include := property(opts, "include", m.src)
	if include == nil || depth >= 2 {
		return out
	}
	includes := []*sitter.Node{include}
	if include.Kind() == "array" {
		includes = nil
		for i := uint(0); i < include.NamedChildCount(); i++ {
			includes = append(includes, include.NamedChild(i))
		}
	}
	for _, item := range includes {
		model, opts, alias := item, (*sitter.Node)(nil), ""
		if item.Kind() == "object" {
			opts = item
			model = property(item, "model", m.src)
			alias, _ = stringLiteral(property(item, "as", m.src), m.src)
		}
		unscoped := false
		if model != nil && model.Kind() == "call_expression" {
			fn := model.ChildByFieldName("function")
			if fn == nil || fn.Kind() != "member_expression" || memberName(m, fn) != "unscoped" || len(namedArgs(model.ChildByFieldName("arguments"))) != 0 {
				continue
			}
			model, unscoped = fn.ChildByFieldName("object"), true
		}
		target := f.set.disclosureModelBinding(m, item, model)
		if target == "" {
			continue
		}
		var matches []disclosureRelation
		for _, relation := range f.set.sequelizeDisclosureRelations(id) {
			if relation.target == target && (alias == "" || relation.alias == alias) {
				matches = append(matches, relation)
			}
		}
		if len(matches) != 1 {
			continue
		}
		relation := matches[0]
		path := append(slices.Clone(route), relation.alias)
		children := f.sequelizeDisclosureRows(target, read, opts, path, unscoped, depth+1)
		for i := range children {
			if !disclosureKeeps(row.serialization, relation.alias) {
				children[i].hiddenByParent = append(children[i].hiddenByParent, len(route))
			}
			children[i].evidence = append(children[i].evidence, relation.evidence, m.evidence("association_include", item))
			children[i].unresolved = append(children[i].unresolved, row.unresolved...)
		}
		out = joinDisclosureRows(out, children)
	}
	return out
}

func disclosureKeeps(projections []disclosureProjection, field string) bool {
	for _, p := range projections {
		if p.only != nil && !slices.Contains(p.only, field) || slices.Contains(p.omit, field) {
			return false
		}
	}
	return true
}

func disclosureAttributes(row *disclosureRow, m *sourceModule, attrs *sitter.Node) {
	if attrs == nil {
		return
	}
	p := disclosureProjection{evidence: m.evidence("query_projection", attrs)}
	var ok bool
	switch attrs.Kind() {
	case "array":
		p.only, ok = disclosureStrings(m, attrs)
	case "object":
		exclude := property(attrs, "exclude", m.src)
		if exclude != nil {
			p.omit, ok = disclosureStrings(m, exclude)
		}
	}
	if !ok {
		row.unresolved = append(row.unresolved, p.evidence)
		return
	}
	row.query = append(row.query, p)
	row.evidence = append(row.evidence, p.evidence)
}

func disclosureStrings(m *sourceModule, array *sitter.Node) ([]string, bool) {
	if array == nil || array.Kind() != "array" {
		return nil, false
	}
	out := []string{}
	for i := uint(0); i < array.NamedChildCount(); i++ {
		if array.NamedChild(i).Kind() == "comment" {
			continue
		}
		str, ok := stringLiteral(array.NamedChild(i), m.src)
		if !ok {
			return nil, false
		}
		out = append(out, str)
	}
	return out, true
}

func disclosureSerializer(row *disclosureRow, m *sourceModule, method *sitter.Node) {
	e := m.evidence("model_serializer", method)
	p, ok := disclosureReturnedProjection(m, method, "this", e)
	if !ok {
		row.unresolved = append(row.unresolved, e)
		return
	}
	row.serialization = append(row.serialization, p)
	row.evidence = append(row.evidence, e)
}

func disclosureReturnedProjection(m *sourceModule, fn *sitter.Node, source string, evidence analysis.Evidence) (disclosureProjection, bool) {
	p := disclosureProjection{only: []string{}, evidence: evidence}
	body := fn.ChildByFieldName("body")
	if body != nil && body.Kind() == "statement_block" {
		if body.NamedChildCount() != 1 || body.NamedChild(0).Kind() != "return_statement" {
			return p, false
		}
		body = body.NamedChild(0).NamedChild(0)
	}
	record := unwrapTS(body)
	if record == nil || record.Kind() != "object" {
		return p, false
	}
	for i := uint(0); i < record.NamedChildCount(); i++ {
		c := record.NamedChild(i)
		if c.Kind() == "comment" {
			continue
		}
		v := c.ChildByFieldName("value")
		if v != nil && v.Kind() == "member_expression" && textNode(v.ChildByFieldName("object"), m.src) == source {
			name := memberName(m, v)
			// A renamed serializer member needs its own emitted-path mapping.
			if name != "" && name == disclosureKey(c.ChildByFieldName("key"), m.src) {
				p.only = append(p.only, name)
				continue
			}
		}
		if v == nil || !isLiteralNode(v) {
			return p, false
		}
	}
	return p, true
}
