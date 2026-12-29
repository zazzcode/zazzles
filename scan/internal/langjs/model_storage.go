package langjs

import (
	"maps"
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

// takeModel gives v the model of another value, with its place and the row that was read.
func (v *value) takeModel(from value) {
	v.model, v.modelAt, v.read, v.opened = from.model, from.modelAt, from.read, from.opened
}

// rowState says what a stored row can hold beside its columns.
type rowState int

const (
	asStored  rowState = iota
	metObject          // it can also be another object, which does not name the field that is read
	wasSet             // a field that was not read was set on it, or it can be a value that was not read
)

// metBy is the state of a row that can also be the other value.
func metBy(row, other value) rowState {
	switch {
	case row.read == nil || other.read != nil || withoutOrigin(other):
		return asStored
	case other.allFields:
		return metObject
	}
	return wasSet
}

// rowField is a field of a stored row that no write in this function names.
func (f *flow) rowField(v value, name string, at *sitter.Node) value {
	stored, other := f.storedField(v, name, at), originsOf(v)
	switch v.opened {
	case asStored:
		return stored
	case metObject:
		other = f.notEstablished(other, at)
	default:
		if p, _ := f.xssProtection(other, "html_text", false); p != "sanitized" {
			return other // the stored value adds nothing to one that is not protected
		}
	}
	return f.either(stored, other, at)
}

// open reports an object that can have a field which was not read, as in create(req.body) or
// after row[key] = x. A row as it was read is not open: its other fields are the stored ones.
func (v value) open() bool { return !v.allFields && (v.read == nil || v.opened != asStored) }

// unreadWritesTo lists the writes that can set the field of a key, although this analysis does
// not say that they do: a write of an open object that does not name the field, and a write
// through another definition of the same label, when it is not protected in the context. Two
// definitions can belong to two services, or to one database.
func (s *moduleSet) unreadWritesTo(key, context string) (out []analysis.Evidence) {
	dot := strings.LastIndex(key, ".")
	model, field := key[:dot], key[dot+1:]
	open := func(key string) {
		for _, w := range s.writesTo(key) {
			if _, named := w.value.fields[field]; !named {
				unread := w.sink
				unread.Kind = "unresolved_source"
				out = append(out, unread)
			}
		}
	}
	open(model + "." + anyField)
	for _, stores := range s.modelStores {
		if !slices.Contains(stores, model) {
			continue
		}
		for _, other := range stores {
			if other == model {
				continue
			}
			open(other + "." + anyField)
			for _, w := range s.storageWrites[other+"."+field] {
				if p, _ := (&flow{set: s}).xssProtection(w.value, context, false); p != "sanitized" && p != "encoded" {
					unread := w.sink
					unread.Kind = "unresolved_source"
					out = append(out, unread)
				}
			}
		}
	}
	return out
}

// overlay is an object after the fields of another one were set on it. A field that both can
// give is the later one when that is known, and otherwise either of them.
func (f *flow) overlay(base, over value, at *sitter.Node) value {
	out := combine(base, over)
	out.takeModel(base)
	out.opened = base.opened
	if !over.allFields && !withoutOrigin(over) {
		out.opened = wasSet
	}
	out.fields = map[string]value{}
	for name, v := range base.fields {
		out.fields[name] = v
		if !over.allFields {
			out.fields[name] = f.either(v, originsOf(over), at)
		}
	}
	for name, v := range over.fields {
		out.fields[name] = v
	}
	out.allFields = base.allFields && over.allFields
	out.pathObjectClosed = base.pathObjectClosed
	return out
}

// withKey is an object after one key was set. A key that is not known can be any field.
func (f *flow) withKey(base value, key string, v value, at *sitter.Node) value {
	if key != "" {
		fields := maps.Clone(base.fields)
		if fields == nil {
			fields = map[string]value{}
		}
		fields[key] = v
		base.fields = fields
		return base
	}
	return f.overlay(base, originsOf(v), at)
}

// writtenKey is the key that a member or subscript expression names, or "".
func writtenKey(n *sitter.Node, src []byte) string {
	if n.Kind() == "member_expression" {
		return n.ChildByFieldName("property").Utf8Text(src)
	}
	key, _ := stringLiteral(n.ChildByFieldName("index"), src)
	if key == "__proto__" || strings.Contains(key, "\\") {
		return ""
	}
	return key
}

// storedResult is the result of a write: the record with the written fields set on it. Its
// schema can also change a value.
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
	fields := make(map[string]value, len(written.fields))
	for name, v := range written.fields {
		if !withoutOrigin(v) {
			v = f.applyModelSetter(record.model, name, v)
		}
		fields[name] = v
	}
	written.fields = fields
	if record.read == nil && record.fields == nil && withoutOrigin(record) {
		record.allFields = true // the model itself, not yet a record
	}
	out := f.overlay(record, written, call)
	if record.read != nil && written.allFields {
		out.deps, out.gaps = record.deps, record.gaps // the row as a whole is still the stored one
		return out
	}
	for _, v := range values[1:] {
		out = combine(out, v)
	}
	out.allFields = record.allFields && written.allFields
	if len(out.deps) == 0 {
		return out
	}
	out.gaps = append(slices.Clone(out.gaps), f.gap("unknown_transfer", "call may transform or discard its arguments: "+fn.Utf8Text(f.module.src), call))
	out = f.transfer(out, "call_argument_dependency", call)
	out.disclosureRows = nil
	return out
}

// setFields notes a call that sets the fields of one object on another that has a name:
// Object.assign(object, source) and record.set(source).
func (f *flow) setFields(call, fn, args *sitter.Node, values []value) {
	var target *sitter.Node
	switch {
	case fn.Kind() != "member_expression" || len(values) == 0:
		return
	case fn.Utf8Text(f.module.src) == "Object.assign" && !shadowed(call, "Object", f.module.src) && !moduleBinds(f.module, "Object"):
		target, values = args.NamedChild(0), values[1:]
	case memberName(f.module, fn) == "set":
		target, values = fn.ChildByFieldName("object"), values[:1]
	}
	if target == nil || target.Kind() != "identifier" {
		return
	}
	name := target.Utf8Text(f.module.src)
	object, known := f.env[name]
	if !known || object.fields == nil && object.model == "" || memberName(f.module, fn) == "set" && object.model == "" {
		return
	}
	set := object
	for _, v := range values {
		set = f.overlay(set, v, call)
	}
	if object.model == "" {
		// An object of the program: its own fields can change, and a new one makes it open.
		all := set.allFields && len(set.fields) == len(object.fields)
		for field := range set.fields {
			if _, own := object.fields[field]; !own {
				delete(set.fields, field)
			}
		}
		object.fields, object.allFields = set.fields, all
		set = object
	}
	f.env[name] = set
}
