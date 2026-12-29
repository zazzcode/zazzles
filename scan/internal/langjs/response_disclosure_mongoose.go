package langjs

import (
	"fmt"
	"path"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func (s *moduleSet) disclosureMongooseModels() map[string][]*disclosureModel {
	if s.disclosureMongoose != nil {
		return s.disclosureMongoose
	}
	models := map[string][]*disclosureModel{}
	for _, file := range s.disclosureModelFiles() {
		m, err := s.load(file)
		if err != nil {
			continue
		}
		for _, d := range mongooseDefinitions(m) {
			id, call := d.id, d.def.n
			name := boundName(d.def)
			args := namedArgs(call.ChildByFieldName("arguments"))
			if len(args) != 2 {
				continue
			}
			schema := unwrapTS(args[1])
			if schema != nil && schema.Kind() == "identifier" && !bindingReassigned(m, schema.Utf8Text(m.src)) {
				schema = unwrapTS(topVariable(m, schema.Utf8Text(m.src)))
			}
			if schema == nil || schema.Kind() != "new_expression" {
				continue
			}
			ctor := schema.ChildByFieldName("constructor")
			if ctor == nil || !disclosureMongooseSchema(m, schema, ctor) {
				continue
			}
			schemaArgs := namedArgs(schema.ChildByFieldName("arguments"))
			if len(schemaArgs) == 0 || schemaArgs[0].Kind() != "object" {
				continue
			}
			info := &disclosureModel{id: id + ":" + file + ":" + name, key: modelKey(id, d.def), module: m, call: call, fields: schemaArgs[0]}
			if len(schemaArgs) > 1 {
				info.options = schemaArgs[1]
			}
			models[id] = append(models[id], info)
		}
	}
	s.disclosureMongoose = models
	return models
}

func disclosureMongooseSchema(m *sourceModule, at, ctor *sitter.Node) bool {
	if ctor.Kind() == "identifier" {
		name := ctor.Utf8Text(m.src)
		imp, ok := m.imports[name]
		return ok && imp.module == "mongoose" && imp.name == "Schema" && !shadowed(at, name, m.src) && !bindingReassigned(m, name)
	}
	_, ok := configurationImport(m, at, ctor.ChildByFieldName("object"), "mongoose")
	return ok && memberName(m, ctor) == "Schema"
}

// mongooseDisclosureModels returns the models that a query on a name or on a label works with:
// the definition that the name leads to, or every definition of the label.
func (f *flow) mongooseDisclosureModels(call *sitter.Node, id string) []*disclosureModel {
	models := f.set.disclosureMongooseModels()[id]
	object := call.ChildByFieldName("function").ChildByFieldName("object")
	if object == nil || object.Kind() != "identifier" || shadowed(call, object.Utf8Text(f.module.src), f.module.src) {
		return models
	}
	own, def := f.set.modelDefinition(f.module, object.Utf8Text(f.module.src))
	if own != id || modelKey(id, def) == id {
		return models
	}
	for _, info := range models {
		if info.key == modelKey(id, def) {
			return []*disclosureModel{info}
		}
	}
	return nil
}

func mongooseHidden(info *disclosureModel) []disclosureProjection {
	var out []disclosureProjection
	for _, attr := range objectAttributes(info.module, info.fields) {
		config := attr.node.ChildByFieldName("value")
		if p := property(config, "select", info.module.src); p != nil && p.Kind() == "false" {
			out = append(out, disclosureProjection{omit: []string{attr.name}, evidence: info.module.evidence("query_projection", p)})
		}
	}
	return out
}

func mongooseSerializer(row *disclosureRow, info *disclosureModel) {
	m := info.module
	opt := property(info.options, "toJSON", m.src)
	transform := property(opt, "transform", m.src)
	if transform == nil {
		transform = disclosureMethod(opt, "transform", m.src)
	}
	if transform == nil || transform.Kind() == "false" {
		return
	}
	e := m.evidence("model_serializer", transform)
	params := transform.ChildByFieldName("parameters")
	if params != nil && params.NamedChildCount() >= 2 {
		record := params.NamedChild(1)
		if record.Kind() == "required_parameter" {
			record = record.ChildByFieldName("pattern")
		}
		if record != nil && record.Kind() == "identifier" {
			if p, ok := disclosureReturnedProjection(m, transform, record.Utf8Text(m.src), e); ok {
				row.serialization = append(row.serialization, p)
				row.evidence = append(row.evidence, e)
				return
			}
		}
	}
	row.unresolved = append(row.unresolved, e)
}

func (f *flow) disclosurePopulate(call *sitter.Node, receiver value) []disclosureRow {
	m := f.module
	args := namedArgs(call.ChildByFieldName("arguments"))
	if len(args) == 0 || receiver.read == nil {
		return receiver.disclosureRows
	}
	pathNode, selection := args[0], (*sitter.Node)(nil)
	if args[0].Kind() == "object" {
		pathNode, selection = property(args[0], "path", m.src), property(args[0], "select", m.src)
	} else if len(args) > 1 {
		selection = args[1]
	}
	path, ok := stringLiteral(pathNode, m.src)
	if !ok {
		return receiver.disclosureRows
	}
	rows := receiver.disclosureRows
	models := f.set.disclosureMongooseModels()
	for _, info := range models[receiver.model] {
		if !slices.ContainsFunc(receiver.disclosureRows, func(r disclosureRow) bool { return r.model == info.id }) {
			continue // the query is on another definition of the label
		}
		field := property(info.fields, path, info.module.src)
		if field != nil && field.Kind() == "array" && field.NamedChildCount() == 1 {
			field = field.NamedChild(0)
		}
		ref := property(field, "ref", info.module.src)
		label, ok := stringLiteral(ref, info.module.src)
		if !ok {
			continue
		}
		targets := slices.Clone(models["mongoose:"+label])
		slices.SortStableFunc(targets, func(a, b *disclosureModel) int {
			return sharedFolders(b.module.file, info.module.file) - sharedFolders(a.module.file, info.module.file)
		})
		for i, target := range targets {
			row := disclosureRow{model: target.id, associated: true, read: *receiver.read, path: []string{path}, query: mongooseHidden(target),
				evidence: []analysis.Evidence{info.module.evidence("model_association", ref), m.evidence("association_include", call)}}
			if len(targets) > 1 {
				row.labelled = fmt.Sprintf("%s:%d:%s", m.file, call.StartByte(), info.key)
				for _, other := range slices.Delete(slices.Clone(targets), i, i+1) {
					row.evidence = append(row.evidence, other.module.evidence("other_model_definition", other.call))
				}
			}
			mongooseSerializer(&row, target)
			row.selectFields(m, selection)
			rows = joinDisclosureRows(rows, []disclosureRow{row})
		}
	}
	return rows
}

// sharedFolders counts the folders that two files have in common from the root.
func sharedFolders(a, b string) int {
	x, y, n := strings.Split(path.Dir(a), "/"), strings.Split(path.Dir(b), "/"), 0
	for n < min(len(x), len(y)) && x[n] == y[n] {
		n++
	}
	return n
}

// selectFields applies the field selection of a populate call.
func (row *disclosureRow) selectFields(m *sourceModule, selection *sitter.Node) {
	if selection == nil {
		return
	}
	p := disclosureProjection{evidence: m.evidence("query_projection", selection)}
	text, known := stringLiteral(selection, m.src)
	if !known {
		row.unresolved = append(row.unresolved, p.evidence)
		return
	}
	for _, field := range strings.Fields(text) {
		switch {
		case strings.HasPrefix(field, "-"):
			p.omit = append(p.omit, strings.TrimPrefix(field, "-"))
		case strings.HasPrefix(field, "+"):
			name := strings.TrimPrefix(field, "+")
			row.query = slices.DeleteFunc(row.query, func(rule disclosureProjection) bool { return slices.Contains(rule.omit, name) })
		default:
			p.only = append(p.only, field)
		}
	}
	row.query = append(row.query, p)
	row.evidence = append(row.evidence, p.evidence)
}
