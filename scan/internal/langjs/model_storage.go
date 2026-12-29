package langjs

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// modelPlace goes with the model of a value: the evidence for its definition, and the name of
// its storage when that is not the identity of the model.
type modelPlace struct {
	evidence []analysis.Evidence
	store    string
}

// anyField stands for the fields of a write whose fields are not all known, as in create(req.body).
const anyField = "*"

// placeOf is the place of a model. The identity of a Mongoose model is a label. Two services of
// one repository can use the same label, and what one stores does not reach the other. So each
// definition has a storage of its own when the label has several.
func (s *moduleSet) placeOf(id string, def originRef) modelPlace {
	p := modelPlace{evidence: modelBinding(def)}
	if def.n == nil {
		return p
	}
	key := modelKey(id, def)
	if key == id || !slices.ContainsFunc(s.labelDefinitions()[id], func(d originRef) bool { return modelKey(id, d) != key }) {
		return p
	}
	p.store = key
	if !slices.Contains(s.modelStores[id], key) {
		if s.modelStores == nil {
			s.modelStores = map[string][]string{}
		}
		s.modelStores[id] = append(s.modelStores[id], key)
		slices.Sort(s.modelStores[id])
	}
	return p
}

// labelDefinitions lists the definitions of each Mongoose label in the project.
func (s *moduleSet) labelDefinitions() map[string][]originRef {
	if s.labelDefs == nil {
		s.labelDefs = map[string][]originRef{}
		for _, file := range s.disclosureModelFiles() {
			if m, err := s.load(file); err == nil {
				for _, d := range mongooseDefinitions(m) {
					s.labelDefs[d.id] = append(s.labelDefs[d.id], d.def)
				}
			}
		}
	}
	return s.labelDefs
}

// storageKey names a field in the storage of the model of a value.
func (v value) storageKey(field string) string {
	if v.modelAt.store != "" {
		return v.modelAt.store + "." + field
	}
	return v.model + "." + field
}

// writesTo lists the writes that a read of a stored field can return. A definition has its own
// writes and those that name only the label. The label stands for every definition of it.
func (s *moduleSet) writesTo(key string) []storageWrite {
	writes := slices.Clone(s.storageWrites[key])
	dot := strings.LastIndex(key, ".")
	if dot < 0 {
		return writes
	}
	model, field := key[:dot], key[dot:]
	for _, store := range s.modelStores[model] {
		writes = append(writes, s.storageWrites[store+field]...)
	}
	for label, stores := range s.modelStores {
		if slices.Contains(stores, model) {
			writes = append(writes, s.storageWrites[label+field]...)
		}
	}
	return writes
}

// wholeWritesTo lists the writes that can set the field of a key although they do not name it.
func (s *moduleSet) wholeWritesTo(key string) []storageWrite {
	return s.writesTo(key[:strings.LastIndex(key, ".")+1] + anyField)
}

// storedResult is the result of a write: the stored record, with what was written to it. Its
// schema can also change the value. When the fields of the write are all known, a record that
// was read before keeps its other fields. Otherwise any field can be the written value.
func (f *flow) storedResult(call, fn *sitter.Node, values []value, record value) value {
	if len(values) == 0 || !strings.HasPrefix(record.model, "mongoose:") && !strings.HasPrefix(record.model, "sequelize:") {
		return record
	}
	switch memberName(f.module, fn) {
	case "create", "insertMany", "update", "updateOne":
	default:
		return record
	}
	written := values[0]
	for _, v := range values[1:] {
		written = combine(written, v)
	}
	if len(written.deps) == 0 {
		return record
	}
	fields := map[string]value{}
	for name, v := range values[0].fields {
		if len(v.deps) > 0 {
			v = f.applyModelSetter(record.model, name, v)
		}
		fields[name] = v
	}
	if record.read != nil && values[0].pathObjectClosed {
		for name, v := range record.fields {
			if _, ok := fields[name]; !ok {
				fields[name] = v
			}
		}
		record.fields = fields
		return record
	}
	written.gaps = append(slices.Clone(written.gaps), f.gap("unknown_transfer", "call may transform or discard its arguments: "+fn.Utf8Text(f.module.src), call))
	written = f.transfer(written, "call_argument_dependency", call)
	if values[0].fields != nil {
		written.fields = fields
	}
	written.disclosureRows = nil
	written.model, written.modelAt, written.read = record.model, record.modelAt, nil
	return written
}
