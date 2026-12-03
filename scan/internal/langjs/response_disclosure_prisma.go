package langjs

import (
	"path"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

type disclosureSchema struct {
	file   string
	models map[string]map[string]disclosureRelation
}

func prismaAccessor(model string) string {
	if model == "" {
		return ""
	}
	return strings.ToLower(model[:1]) + model[1:]
}

func (s *moduleSet) prismaDisclosureSchema(file string) *disclosureSchema {
	if s.disclosurePrisma == nil {
		s.disclosurePrisma = map[string]*disclosureSchema{}
	}
	start := path.Dir(file)
	if known, ok := s.disclosurePrisma[start]; ok {
		return known
	}
	for dir := start; ; dir = path.Dir(dir) {
		if known, ok := s.disclosurePrisma[dir]; ok {
			s.disclosurePrisma[start] = known
			return known
		}
		schema, ok := s.readBounded(joinDir(dir, "prisma/schema.prisma"), 2<<20)
		if ok {
			result := &disclosureSchema{file: schema.Span.File, models: map[string]map[string]disclosureRelation{}}
			blocks := prismaModelBlock.FindAllStringSubmatchIndex(schema.Text, -1)
			for _, b := range blocks {
				result.models[prismaAccessor(schema.Text[b[2]:b[3]])] = map[string]disclosureRelation{}
			}
			for _, b := range blocks {
				model := result.models[prismaAccessor(schema.Text[b[2]:b[3]])]
				offset := b[4]
				for _, line := range strings.Split(schema.Text[b[4]:b[5]], "\n") {
					parts := strings.Fields(line)
					if len(parts) >= 2 && !strings.HasPrefix(parts[0], "//") {
						target := prismaAccessor(strings.TrimRight(parts[1], "?[]"))
						if _, found := result.models[target]; found {
							evidence := schema
							evidence.Kind, evidence.Text, evidence.ModelText = "schema_association", line, line
							evidence.Span.StartByte, evidence.Span.EndByte = offset, offset+len(line)
							evidence.Span.StartLine = 1 + strings.Count(schema.Text[:offset], "\n")
							evidence.Span.EndLine = evidence.Span.StartLine
							model[parts[0]] = disclosureRelation{target, parts[0], evidence}
						}
					}
					offset += len(line) + 1
				}
			}
			s.disclosurePrisma[dir], s.disclosurePrisma[start] = result, result
			return result
		}
		if dir == "." || dir == "" {
			break
		}
	}
	s.disclosurePrisma[start] = nil
	return nil
}

func (f *flow) disclosurePrismaRead(call *sitter.Node, id string) []disclosureRow {
	if !f.useDisclosure() {
		return nil
	}
	schema := f.set.prismaDisclosureSchema(f.module.file)
	if schema == nil {
		return nil
	}
	model := strings.TrimPrefix(id, "prisma:")
	return f.prismaDisclosureRows(schema, model, f.module.evidence("storage_query", call),
		unwrapTS(firstArg(call.ChildByFieldName("arguments"))), nil, 0)
}

func (f *flow) prismaDisclosureRows(schema *disclosureSchema, model string, read analysis.Evidence, opts *sitter.Node, route []string, depth int) []disclosureRow {
	relations, ok := schema.models[model]
	if !ok {
		return nil
	}
	m := f.module
	row := disclosureRow{model: "prisma:" + schema.file + ":" + model, read: read, path: route, associated: depth > 0}
	if opts != nil && opts.Kind() != "object" && opts.Kind() != "true" {
		row.unresolved = append(row.unresolved, m.evidence("unresolved_query_projection", opts))
	}
	selectFields := property(opts, "select", m.src)
	if selectFields != nil {
		p := disclosureProjection{only: []string{}, evidence: m.evidence("query_projection", selectFields)}
		valid := selectFields.Kind() == "object"
		for i := uint(0); valid && i < selectFields.NamedChildCount(); i++ {
			pair := selectFields.NamedChild(i)
			if pair.Kind() == "comment" {
				continue
			}
			key, v := disclosureKey(pair.ChildByFieldName("key"), m.src), pair.ChildByFieldName("value")
			valid = key != "" && v != nil && (v.Kind() == "true" || v.Kind() == "false" || v.Kind() == "object")
			if valid && v.Kind() != "false" {
				p.only = append(p.only, key)
			}
		}
		if valid {
			row.query, row.evidence = append(row.query, p), append(row.evidence, p.evidence)
		} else {
			row.unresolved = append(row.unresolved, p.evidence)
		}
	}
	out := []disclosureRow{row}
	if depth >= 2 {
		return out
	}
	for _, group := range []*sitter.Node{property(opts, "include", m.src), selectFields} {
		for i := uint(0); group != nil && group.Kind() == "object" && i < group.NamedChildCount(); i++ {
			pair := group.NamedChild(i)
			key, v := disclosureKey(pair.ChildByFieldName("key"), m.src), pair.ChildByFieldName("value")
			relation, exists := relations[key]
			if !exists || v == nil || v.Kind() == "false" {
				continue
			}
			path := append(slices.Clone(route), relation.alias)
			children := f.prismaDisclosureRows(schema, relation.target, read, v, path, depth+1)
			for i := range children {
				children[i].evidence = append(children[i].evidence, relation.evidence, m.evidence("association_include", pair))
				children[i].unresolved = append(children[i].unresolved, row.unresolved...)
			}
			out = joinDisclosureRows(out, children)
		}
	}
	return out
}
