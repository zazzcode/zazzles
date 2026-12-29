package langjs

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

type storageWrite struct {
	route string
	value value
	sink  analysis.Evidence
}

func (f *flow) storedProperty(n *sitter.Node) (value, bool) {
	obj, prop := n.ChildByFieldName("object"), n.ChildByFieldName("property")
	if obj == nil || prop == nil {
		return value{}, false
	}
	var v value
	if obj.Kind() == "identifier" || obj.Kind() == "this" && len(f.pageClasses) > 0 {
		v = f.env[obj.Utf8Text(f.module.src)]
	} else if obj.Kind() == "member_expression" || obj.Kind() == "subscript_expression" {
		v, _ = f.storedProperty(obj)
	}
	field := prop.Utf8Text(f.module.src)
	if selected, ok := v.fields[field]; ok {
		return selected, true
	}
	if v.model == "" || v.read == nil {
		return value{}, false
	}
	if field == "length" {
		return value{}, false
	}
	if field == "dataValues" {
		return v, true // Sequelize's plain row view has the same columns.
	}
	source := f.module.evidence("storage_read", n)
	reads := v.readAlternatives
	if len(reads) == 0 {
		reads = []analysis.Evidence{*v.read}
	}
	deps := []analysis.Dependency{}
	seen := map[analysis.Evidence]bool{}
	for _, read := range reads {
		if seen[read] {
			continue
		}
		seen[read] = true
		deps = append(deps, analysis.Dependency{StorageKey: v.model + "." + field, Source: source, Transfers: []analysis.Evidence{read}})
	}
	return value{deps: deps, disclosureRows: f.disclosureProperty(n, v.disclosureRows)}, true
}

func (f *flow) assignStoredField(left *sitter.Node, v value) {
	if left == nil || left.Kind() != "member_expression" {
		return
	}
	obj, prop := left.ChildByFieldName("object"), left.ChildByFieldName("property")
	if obj == nil || prop == nil || obj.Kind() != "identifier" {
		return
	}
	name := obj.Utf8Text(f.module.src)
	instance := f.env[name]
	if instance.model == "" {
		return
	}
	fields := map[string]value{}
	for key, old := range instance.fields {
		fields[key] = old
	}
	fields[prop.Utf8Text(f.module.src)] = v
	instance.fields = fields
	f.env[name] = instance
}

func (f *flow) xssConstructor(n *sitter.Node) (value, bool) {
	ctor, args := n.ChildByFieldName("constructor"), n.ChildByFieldName("arguments")
	if ctor == nil || args == nil || args.NamedChildCount() != 1 {
		return value{}, false
	}
	if ctor.Utf8Text(f.module.src) == "String" && !moduleBinds(f.module, "String") {
		return f.transfer(f.eval(args.NamedChild(0)), "string_conversion", n), true
	}
	model := f.set.modelIdentity(f.module, ctor.Utf8Text(f.module.src))
	if model == "" || shadowed(n, ctor.Utf8Text(f.module.src), f.module.src) {
		return value{}, false
	}
	v := f.eval(args.NamedChild(0))
	v.model = model
	return v, true
}

func (f *flow) modelCallValue(call, fn *sitter.Node, receiver value) (value, bool) {
	if fn.Kind() != "member_expression" {
		return value{}, false
	}
	obj, prop := fn.ChildByFieldName("object"), fn.ChildByFieldName("property")
	if obj == nil || prop == nil {
		return value{}, false
	}
	if v, ok := f.prismaModelCall(call, obj, prop); ok {
		if v.read != nil {
			v.disclosureRows = f.disclosurePrismaRead(call, v.model)
		}
		return v, true
	}
	if v, ok := f.pgliteModelCall(call, obj, prop); ok {
		return v, true
	}
	if obj.Kind() == "identifier" {
		if v, ok := f.env[obj.Utf8Text(f.module.src)]; ok && v.model != "" {
			receiver = v
		} else {
			if shadowed(call, obj.Utf8Text(f.module.src), f.module.src) {
				return value{}, false
			}
			receiver.model = f.set.modelIdentity(f.module, obj.Utf8Text(f.module.src))
		}
	}
	if receiver.model == "" {
		return value{}, false
	}
	f.context = append(f.context, f.set.modelEvidence[receiver.model]...)
	switch prop.Utf8Text(f.module.src) {
	case "find", "findOne", "findByPk", "findById", "findAll":
		e := f.module.evidence("storage_query", call)
		return value{model: receiver.model, read: &e, disclosureRows: f.disclosureFinder(call, receiver.model)}, true
	case "populate":
		if f.useDisclosure() && len(receiver.disclosureRows) > 0 && strings.HasPrefix(receiver.model, "mongoose:") {
			receiver.disclosureRows = f.disclosurePopulate(call, receiver)
			return receiver, true
		}
	case "toJSON":
		if f.useDisclosure() && len(receiver.disclosureRows) > 0 && len(namedArgs(call.ChildByFieldName("arguments"))) == 0 {
			return receiver, true
		}
	case "exec", "sort", "then", "forEach", "map", "save", "create", "update", "updateOne":
		return receiver, true
	}
	return value{}, false
}

// modelCallback follows a storage callback and returns the values it returned.
func (f *flow) modelCallback(fn *sitter.Node, v value, method string) value {
	if f.depth >= 4 {
		f.gaps = append(f.gaps, f.gap("callback_limit", "storage callback nesting exceeds four levels", fn))
		return value{}
	}
	params, ok := functionParameters(fn, f.module.src)
	if !ok {
		// `.then(([rows]) => ...)`: a raw Sequelize query resolves to [rows, metadata].
		first := firstArrayParameter(fn, f.module.src)
		if first == nil {
			return value{}
		}
		params = []boundParam{*first}
	}
	child := *f
	child.env = copyValues(f.env)
	child.uses, child.returns = nil, nil
	child.depth++
	child.context = append(append([]analysis.Evidence{}, f.context...), f.module.evidence("storage_callback", fn))
	index := 1
	if strings.HasSuffix(method, ".then") || strings.HasSuffix(method, ".forEach") || strings.HasSuffix(method, ".map") {
		index = 0
	}
	for i, p := range params {
		child.env[p.name] = value{}
		if i == index {
			child.env[p.name] = v
		}
		if p.name == child.request {
			child.request = ""
		}
		if p.name == child.response {
			child.response = ""
		}
	}
	child.statements(fn.ChildByFieldName("body"))
	f.uses = append(f.uses, child.uses...)
	var out value
	for _, r := range child.returns {
		out = combine(out, r)
	}
	return out
}

func firstArrayParameter(fn *sitter.Node, src []byte) *boundParam {
	params := fn.ChildByFieldName("parameters")
	if params == nil || params.NamedChildCount() != 1 {
		return nil
	}
	p := params.NamedChild(0)
	if p.Kind() == "required_parameter" {
		p = p.ChildByFieldName("pattern")
	}
	if p == nil || p.Kind() != "array_pattern" || p.NamedChildCount() == 0 || p.NamedChild(0).Kind() != "identifier" {
		return nil
	}
	return &boundParam{name: p.NamedChild(0).Utf8Text(src), node: p.NamedChild(0)}
}

func (f *flow) recordStorageWrite(call, fn, args *sitter.Node, values []value, receiver value) {
	prop := fn.ChildByFieldName("property")
	if prop == nil {
		return
	}
	fields := receiver.fields
	if strings.HasPrefix(receiver.model, "sql:") {
		f.recordSQLInsert(call, receiver.model)
		return
	}
	if strings.HasPrefix(receiver.model, "prisma:") {
		// Prisma writes take { data: {...} }; upsert writes both create and update.
		if len(values) == 0 {
			return
		}
		switch prop.Utf8Text(f.module.src) {
		case "create", "update", "updateMany", "createMany":
			fields = values[0].fields["data"].fields
		case "upsert":
			fields = map[string]value{}
			for _, key := range []string{"create", "update"} {
				for k, v := range values[0].fields[key].fields {
					fields[k] = combine(fields[k], v)
				}
			}
		default:
			return
		}
		if f.set.storageWrites == nil {
			f.set.storageWrites = map[string][]storageWrite{}
		}
		for field, v := range fields {
			if len(v.deps) > 0 {
				key := receiver.model + "." + field
				f.set.storageWrites[key] = append(f.set.storageWrites[key], storageWrite{f.entry.ID, v, f.module.evidence("storage_write", call)})
			}
		}
		return
	}
	switch prop.Utf8Text(f.module.src) {
	case "save":
	case "create", "update", "updateOne":
		if len(values) == 0 {
			return
		}
		fields = values[0].fields
	default:
		return
	}
	if f.set.storageWrites == nil {
		f.set.storageWrites = map[string][]storageWrite{}
	}
	for field, v := range fields {
		if len(v.deps) == 0 {
			continue
		}
		key := receiver.model + "." + field
		v = f.applyModelSetter(receiver.model, field, v)
		f.set.storageWrites[key] = append(f.set.storageWrites[key], storageWrite{f.entry.ID, v, f.module.evidence("storage_write", call)})
	}
}

// modelIdentity is the identity of the database model that a name of a file stands for, or
// "". The name is followed to its definition like every other name of the project.
func (s *moduleSet) modelIdentity(m *sourceModule, name string) string {
	id, _ := s.modelDefinition(m, name)
	return id
}

// modelDefinition returns the identity of a model and the expression or class that
// defines it. A name with more than one definition has none.
func (s *moduleSet) modelDefinition(m *sourceModule, name string) (string, originRef) {
	if name == "" || strings.Contains(name, ".") || bindingReassigned(m, name) {
		return "", originRef{}
	}
	var refs []originRef
	if imp, ok := m.imports[name]; ok {
		if !strings.HasPrefix(imp.module, ".") {
			return "", originRef{}
		}
		for _, r := range s.importRefs(m, imp.module, imp.name, nil) {
			refs = append(refs, s.resolveRefs(r.m, r.n, r.fields, 0)...)
		}
	} else if v := topVariable(m, name); v != nil {
		refs = s.resolveRefs(m, v, nil, 0)
	} else {
		for _, c := range m.topLevel().classes[name] {
			refs = append(refs, originRef{m: m, n: c})
		}
	}
	if len(refs) != 1 {
		return "", originRef{}
	}
	def := refs[0]
	var key string
	var evidence []analysis.Evidence
	switch def.n.Kind() {
	case "call_expression":
		key, evidence = mongooseModel(def.m, def.n)
	case "class_declaration", "abstract_class_declaration", "class":
		key, evidence = sequelizeModel(def.m, def.n)
	}
	if key == "" {
		return "", originRef{}
	}
	s.rememberModel(key, evidence)
	return key, def
}

// mongooseModel reads mongoose.model('Label', ...) or model('Label', ...) with the
// function of the package.
func mongooseModel(m *sourceModule, call *sitter.Node) (string, []analysis.Evidence) {
	fn, args := call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
	if fn == nil || args == nil || args.NamedChildCount() == 0 {
		return "", nil
	}
	var imp importBinding
	switch fn.Kind() {
	case "identifier":
		if imp = m.imports[fn.Utf8Text(m.src)]; imp.name != "model" {
			return "", nil
		}
	case "member_expression":
		if memberName(m, fn) != "model" {
			return "", nil
		}
		imp = m.imports[fn.ChildByFieldName("object").Utf8Text(m.src)]
	}
	label, ok := stringLiteral(args.NamedChild(0), m.src)
	if imp.module != "mongoose" || !ok {
		return "", nil
	}
	return "mongoose:" + label, []analysis.Evidence{m.evidence("storage_model_binding", call), m.evidence("storage_library_binding", imp.declaration)}
}

// sequelizeModel reads a class that extends the Model of the package.
func sequelizeModel(m *sourceModule, class *sitter.Node) (string, []analysis.Evidence) {
	name := class.ChildByFieldName("name")
	if name == nil {
		return "", nil
	}
	for j := uint(0); j < class.NamedChildCount(); j++ {
		heritage := class.NamedChild(j)
		if heritage.Kind() != "class_heritage" {
			continue
		}
		base := strings.TrimSpace(heritage.Utf8Text(m.src))
		for local, imp := range m.imports {
			if imp.module == "sequelize" && imp.name == "Model" && (base == "extends "+local || strings.HasPrefix(base, "extends "+local+"<")) {
				return "sequelize:" + m.file + ":" + name.Utf8Text(m.src), []analysis.Evidence{m.evidence("storage_model_binding", class), m.evidence("storage_library_binding", imp.declaration)}
			}
		}
	}
	return "", nil
}

func (s *moduleSet) rememberModel(key string, evidence []analysis.Evidence) {
	if s.modelEvidence == nil {
		s.modelEvidence = map[string][]analysis.Evidence{}
	}
	s.modelEvidence[key] = evidence
}

// prismaModelCall models `client.<model>.<method>(...)` on a verified Prisma
// Client as storage: find* reads return a row of the model (its columns are
// storage reads), and create/update/upsert writes record the data fields they
// store. The model key is the client accessor, the same on both sides.
func (f *flow) prismaModelCall(call, obj, prop *sitter.Node) (value, bool) {
	if f.set == nil || obj.Kind() != "member_expression" {
		return value{}, false
	}
	client, accessor := obj.ChildByFieldName("object"), obj.ChildByFieldName("property")
	if client == nil || accessor == nil || client.Kind() != "identifier" || shadowed(call, client.Utf8Text(f.module.src), f.module.src) {
		return value{}, false
	}
	method := prop.Utf8Text(f.module.src)
	read := false
	switch method {
	case "findMany", "findUnique", "findFirst", "findUniqueOrThrow", "findFirstOrThrow":
		read = true
	case "create", "update", "upsert", "updateMany", "createMany":
	default:
		return value{}, false
	}
	binding := f.set.prismaClient(f.module, client.Utf8Text(f.module.src), 0)
	if len(binding) == 0 {
		return value{}, false
	}
	model := "prisma:" + accessor.Utf8Text(f.module.src)
	if read {
		e := f.module.evidence("storage_query", call)
		return value{model: model, read: &e}, true
	}
	return value{model: model}, true
}
