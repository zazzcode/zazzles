package langphp

import (
	"regexp"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

const (
	doctrineDBALDriver = "doctrine-dbal"
	doctrineORMDriver  = "doctrine-orm"
	doctrineConnection = analysispacks.PHPDoctrineConnectionClass
	doctrineManager    = analysispacks.PHPDoctrineManagerClass
)

// The class determines both the opaque handle and whether storage is
// available. An explicit binding can still select another SQL receiver.
func doctrineClass(class string) analysispacks.PHPDoctrineReceiver {
	if class == "" {
		return analysispacks.PHPDoctrineReceiver{}
	}
	row, _ := analysispacks.PHPDoctrineReceivers.Get(strings.ToLower(class))
	return row
}

// Keep the actual class and repository decision for this call only.
// A repository binding can exist on an unrelated class declaration.
type doctrineTarget struct {
	kind          string
	entityManager bool
	repository    *phpClassDecl
}

func (f *phpFlow) doctrineRepository(decl *phpClassDecl) bool {
	for steps := 0; decl != nil && steps <= phpClassDepth; steps++ {
		parent := firstNamedChild(firstChildOfKind(decl.node, "base_clause"))
		if parent == nil {
			return false
		}
		idx := f.set.classIndex()
		name := idx.qualify(decl.module, phpText(decl.module, parent), parent.StartByte())
		if _, ok := analysispacks.PHPDoctrineRepositoryBases.Get(strings.ToLower(name)); ok {
			return true
		}
		decl, _ = idx.parentOf(decl)
	}
	return false
}

func (f *phpFlow) doctrineProperty(n *sitter.Node, base phpValue, key string) (phpValue, bool) {
	if f.symfony == nil {
		return phpValue{}, false
	}
	if _, ok := analysispacks.PHPDoctrineManagerProperties.Get(key); ok && phpVarName(f.module, phpField(n, "object")) == "this" && f.doctrineRepository(base.classDecl) {
		return f.doctrineReceiver(n, doctrineManager), true
	}
	for decl, depth := base.classDecl, 0; decl != nil && depth <= phpClassDepth; depth++ {
		if property := symfonyProperties(decl)[key]; property != nil {
			typeNode := phpField(property, "type")
			if typeNode == nil {
				return phpValue{}, false
			}
			class := f.set.classIndex().qualify(decl.module, strings.TrimPrefix(phpText(decl.module, typeNode), "?"), typeNode.StartByte())
			if row := doctrineClass(class); row.Handle == "doctrine_connection" {
				v := f.doctrineBoundReceiver(n, class, row.Handle)
				v.evidence = append(v.evidence, decl.module.evidence("server_binding", property))
				return v, true
			}
			return phpValue{}, false
		}
		decl, _ = f.set.classIndex().parentOf(decl)
	}
	return phpValue{}, false
}

func (f *phpFlow) doctrineReceiver(n *sitter.Node, class string) phpValue {
	return f.doctrineBoundReceiver(n, class, doctrineClass(class).Handle)
}

func (f *phpFlow) doctrineBoundReceiver(n *sitter.Node, class, binding string) phpValue {
	return phpValue{binding: binding, class: class, evidence: []analysis.Evidence{f.module.evidence("sink_binding", n)}}
}

// Storage sees the original case first, even when the repository
// declares its own method. SQL folds only the remaining calls.
func (f *phpFlow) doctrineSQLCall(n *sitter.Node, receiver phpValue, method string, nodes []*sitter.Node, values []phpValue) (phpValue, bool) {
	if f.symfony == nil {
		return phpValue{}, false
	}
	row := doctrineClass(receiver.class)
	if row.EntityManager && f.doctrineStorageCall(n, method, values) {
		return phpValue{}, true
	}
	method = strings.ToLower(method)
	target := doctrineTarget{kind: receiver.binding, entityManager: row.EntityManager}
	if receiver.classDecl != nil && f.doctrineRepository(receiver.classDecl) {
		// An application override is dispatched through normal PHP method flow.
		if _, fn, _, _ := f.set.classIndex().method(receiver.classDecl, method); fn != nil {
			return phpValue{}, false
		}
		target.kind = "doctrine_repository"
		target.repository = receiver.classDecl
	} else if receiver.binding == "symfony_opaque" {
		target.kind = row.Handle
	}
	switch target.kind {
	case "doctrine_connection", "doctrine_statement", "doctrine_result":
		return f.doctrineDBALCall(n, receiver, target.kind, method, nodes, values)
	case "doctrine_manager", "doctrine_registry", "doctrine_repository", "doctrine_builder", "doctrine_query":
		return f.doctrineORMCall(n, receiver, target, method, nodes, values)
	}
	if receiver.class == "" && receiver.classDecl == nil && doctrineDBALConnectionOperation(doctrineDBALOperation(method)) {
		gap := f.gap("php_call_unresolved", "Doctrine-compatible operation has no resolved receiver", n)
		f.gaps = append(f.gaps, gap)
		v := phpTransfer(phpProtect(sliceFrom(values, 0), "unknown"), f.module.evidence("call_argument_dependency", n))
		v.gaps = append(v.gaps, gap)
		return v, true
	}
	return phpValue{}, false
}

// doctrineDBALOperation uses the zero operation for an unknown name.
func doctrineDBALOperation(method string) analysispacks.PHPDoctrineDBALOperation {
	row, _ := analysispacks.PHPDoctrineDBALMethods.Get(method)
	return row.Operation
}

func doctrineDBALConnectionOperation(op analysispacks.PHPDoctrineDBALOperation) bool {
	return op == analysispacks.PHPDBALQuery || op == analysispacks.PHPDBALStatement || doctrineDBALFetch(op)
}

func doctrineDBALFetch(op analysispacks.PHPDoctrineDBALOperation) bool {
	return op == analysispacks.PHPDBALFetch || op == analysispacks.PHPDBALFetchOne
}

func (f *phpFlow) doctrineDBALCall(n *sitter.Node, receiver phpValue, kind, method string, nodes []*sitter.Node, values []phpValue) (phpValue, bool) {
	switch kind {
	case "doctrine_connection":
		if len(values) == 0 {
			break
		}
		op := doctrineDBALOperation(method)
		if op == analysispacks.PHPDBALPrepare {
			return f.newDoctrineQuery(n, nodes[0], values[0], receiver, "doctrine_statement"), true
		}
		if doctrineDBALConnectionOperation(op) {
			query := f.newDoctrineQuery(n, nodes[0], values[0], receiver, "doctrine_statement")
			if len(values) > 1 {
				query = f.doctrineBind(n, query, values[1], false)
			}
			return f.doctrineDBALResult(n, f.runDoctrineQuery(n, query, doctrineDBALDriver), op), true
		}
	case "doctrine_statement":
		op := doctrineDBALOperation(method)
		switch op {
		case analysispacks.PHPDBALBind:
			if len(values) >= 2 {
				f.writeObject(f.doctrineBind(n, receiver, values[1], true))
				return phpValue{}, true
			}
		case analysispacks.PHPDBALQuery, analysispacks.PHPDBALStatement:
			if len(values) > 0 {
				receiver = f.doctrineBind(n, receiver, values[0], false)
			}
			return f.doctrineDBALResult(n, f.runDoctrineQuery(n, receiver, doctrineDBALDriver), op), true
		}
	case "doctrine_result":
		op := doctrineDBALOperation(method)
		if doctrineDBALFetch(op) {
			return f.doctrineDBALResult(n, receiver, op), true
		}
	}
	return phpValue{}, false
}

func (f *phpFlow) doctrineDBALResult(n *sitter.Node, value phpValue, op analysispacks.PHPDoctrineDBALOperation) phpValue {
	if doctrineDBALFetch(op) {
		v := f.sqlFetch(n, value)
		if op == analysispacks.PHPDBALFetchOne && len(v.columns) == 1 {
			return f.projectValue(v, v.columns[0], n)
		}
		return v
	}
	if op == analysispacks.PHPDBALStatement {
		return phpValue{}
	}
	value.binding = "doctrine_result"
	return value
}

// doctrineORMOperation returns zero for a miss. Finders, builder
// text and fluent methods can still handle the call.
func doctrineORMOperation(method string) analysispacks.PHPDoctrineORMOperation {
	row, _ := analysispacks.PHPDoctrineORMMethods.Get(method)
	return row.Operation
}

func (f *phpFlow) doctrineORMCall(n *sitter.Node, receiver phpValue, target doctrineTarget, method string, nodes []*sitter.Node, values []phpValue) (phpValue, bool) {
	op := doctrineORMOperation(method)
	switch target.kind {
	case "doctrine_registry":
		if op == analysispacks.PHPORMRegistryManager {
			return f.doctrineReceiver(n, doctrineManager), true
		}
	case "doctrine_repository":
		switch op {
		case analysispacks.PHPORMRepositoryManager:
			return f.doctrineReceiver(n, doctrineManager), true
		case analysispacks.PHPORMBuilder:
			if receiver.classDecl != nil {
				receiver.class = f.doctrineRepositoryEntity(receiver.classDecl)
			}
			return f.newDoctrineQuery(n, nil, phpValue{}, receiver, "doctrine_builder"), true
		}
		if finder := doctrineFinderName(method); finder.Operation != 0 {
			return f.doctrineFinder(n, receiver, target, method, finder, values)
		}
	case "doctrine_manager":
		switch {
		case op == analysispacks.PHPORMConnection:
			return f.doctrineReceiver(n, doctrineConnection), true
		case method == analysispacks.PHPDoctrineFind:
			return f.doctrineFinder(n, receiver, target, method, doctrineFinderName(method), values)
		case op == analysispacks.PHPORMRepository:
			if len(nodes) > 0 {
				return phpValue{binding: "doctrine_repository", class: f.doctrineClassArgument(nodes[0])}, true
			}
		case op == analysispacks.PHPORMBuilder:
			return f.newDoctrineQuery(n, nil, phpValue{}, receiver, "doctrine_builder"), true
		case op == analysispacks.PHPORMNewQuery:
			if len(values) > 0 {
				return f.newDoctrineQuery(n, nodes[0], values[0], receiver, "doctrine_query"), true
			}
		}
	case "doctrine_builder":
		if op == analysispacks.PHPORMBuilderQuery {
			receiver.binding = "doctrine_query"
			f.set.objects++
			receiver.objectID = f.set.objects
			return receiver, true
		}
		if first, end, root, ok := doctrineBuilderText(method, len(values)); ok {
			if root && len(nodes) > 0 {
				if class := f.doctrineClassArgument(nodes[0]); class != "" {
					receiver.class = class
				}
			}
			for i := first; i < end; i++ {
				if root && len(values[i].deps) == 0 {
					// An entity class constant or alias is not constructed text.
					continue
				}
				receiver = f.doctrineQueryText(receiver, nodes[i], values[i])
			}
			f.writeObject(receiver)
			return receiver, true
		}
		if q, ok := f.doctrineORMParameters(n, receiver, op, values); ok {
			return q, true
		}
		// A fluent setter that adds no query text returns the same builder.
		// Dropping it would lose the text the chain already carries.
		return receiver, doctrineFluent(method)
	case "doctrine_query":
		switch op {
		case analysispacks.PHPORMMany, analysispacks.PHPORMOne, analysispacks.PHPORMScalar:
			f.runDoctrineQuery(n, receiver, doctrineORMDriver)
			if op != analysispacks.PHPORMScalar && receiver.class != "" {
				return f.doctrineResultEntity(n, receiver.class, op == analysispacks.PHPORMMany), true
			}
			return phpValue{}, true
		case analysispacks.PHPORMText:
			if len(values) > 0 {
				receiver = f.doctrineQueryText(receiver, nodes[0], values[0])
				f.writeObject(receiver)
			}
			return receiver, true
		}
		if q, ok := f.doctrineORMParameters(n, receiver, op, values); ok {
			return q, true
		}
		return receiver, doctrineFluent(method)
	}
	return phpValue{}, false
}

// A suffix is a byte offset into the spelling at the call. Only a magic
// finder has one. For example, an exact By call uses array criteria.
type doctrineFinderMatch struct {
	analysispacks.PHPDoctrineFinder
	suffix int
}

// The caller has already folded case. Select the key form before reading
// its table so even a miss needs only one lookup.
func doctrineFinderName(method string) doctrineFinderMatch {
	const one, many = analysispacks.PHPDoctrineFindOneBy, analysispacks.PHPDoctrineFindBy
	switch {
	case len(method) > len(one) && strings.HasPrefix(method, one):
		return doctrineMagicFinder(one)
	case len(method) > len(many) && strings.HasPrefix(method, many):
		return doctrineMagicFinder(many)
	}
	row, _ := analysispacks.PHPDoctrineFinders.Get(method)
	return doctrineFinderMatch{PHPDoctrineFinder: row}
}

func doctrineMagicFinder(prefix string) doctrineFinderMatch {
	row, _ := analysispacks.PHPDoctrineMagicFinders.Get(prefix)
	return doctrineFinderMatch{PHPDoctrineFinder: analysispacks.PHPDoctrineFinder(row), suffix: len(prefix)}
}

func (f *phpFlow) doctrineClassArgument(node *sitter.Node) string {
	if node == nil || node.Kind() != "class_constant_access_expression" || node.NamedChildCount() != 2 ||
		!strings.EqualFold(phpText(f.module, node.NamedChild(1)), "class") {
		return ""
	}
	name := node.NamedChild(0)
	return f.set.classIndex().qualify(f.module, phpText(f.module, name), name.StartByte())
}

// doctrineBuilderText gives the half-open interval and whether the
// first node can name a root. A short join keeps its start at three.
func doctrineBuilderText(operation string, args int) (first, end int, root, ok bool) {
	row, ok := analysispacks.PHPDoctrineBuilderTexts.Get(operation)
	if !ok {
		return 0, 0, false, false
	}
	switch row.Range {
	case analysispacks.PHPDoctrinePart:
		return min(1, args), min(2, args), row.Root, true
	case analysispacks.PHPDoctrineCondition:
		return 3, min(4, args), row.Root, true
	}
	return 0, args, row.Root, true
}

// doctrineFluent lists QueryBuilder and Query setters that return the receiver
// and contribute neither query text nor a bound value.
// https://www.doctrine-project.org/projects/doctrine-orm/en/2.20/reference/query-builder.html
func doctrineFluent(method string) bool {
	_, ok := analysispacks.PHPDoctrineFluentSetters.Get(method)
	return ok
}

func (f *phpFlow) doctrineORMParameters(n *sitter.Node, q phpValue, op analysispacks.PHPDoctrineORMOperation, values []phpValue) (phpValue, bool) {
	index := 0
	switch op {
	case analysispacks.PHPORMParameter:
		index = 1
	case analysispacks.PHPORMParameters:
	default:
		return phpValue{}, false
	}
	if len(values) > index {
		q = f.doctrineBind(n, q, values[index], true)
		f.writeObject(q)
	}
	return q, true
}

func (f *phpFlow) newDoctrineQuery(n, operand *sitter.Node, text, receiver phpValue, kind string) phpValue {
	f.set.objects++
	q := phpValue{
		binding: kind, class: receiver.class, objectID: f.set.objects,
		evidence: append(append([]analysis.Evidence{}, receiver.evidence...), f.module.evidence("sink_binding", n)),
	}
	if operand != nil {
		q = f.doctrineQueryText(q, operand, text)
	}
	return q
}

func (f *phpFlow) doctrineQueryText(q phpValue, node *sitter.Node, text phpValue) phpValue {
	_, literal := phpSQLText(text)
	text.built = !literal
	evidence := []analysis.Evidence{f.module.evidence("query_text", node)}
	for _, dep := range text.deps {
		for _, transfer := range dep.dep.Transfers {
			switch transfer.Kind {
			case "string_construction", "string_interpolation":
				transfer.Kind = "query_text"
				evidence = append(evidence, transfer)
			}
		}
	}
	q.sqlTextEvidence = phpDedupeEvidence(append(append([]analysis.Evidence{}, q.sqlTextEvidence...), evidence...))
	if q.sqlText != nil {
		text = phpCombine(*q.sqlText, text)
	}
	q.sqlText = &text
	return q
}

var doctrinePlaceholder = regexp.MustCompile(`\?|(?:^|[^:]):[A-Za-z_][A-Za-z0-9_]*`)

func (f *phpFlow) doctrineBind(n *sitter.Node, q phpValue, value phpValue, explicit bool) phpValue {
	q.sqlParams = append(append([]phpValue{}, q.sqlParams...), value)
	knownPlaceholder := false
	if q.sqlText != nil {
		if text, ok := phpSQLText(*q.sqlText); ok {
			knownPlaceholder = doctrinePlaceholder.MatchString(text)
		}
	}
	if explicit || knownPlaceholder {
		q.bindingControls = append(append([]analysis.Evidence{}, q.bindingControls...), f.module.evidence("parameter_binding", n))
	}
	return q
}

func (f *phpFlow) runDoctrineQuery(n *sitter.Node, query phpValue, driver string) phpValue {
	if query.sqlText == nil {
		return phpValue{}
	}
	return f.sqlClaim(n, nil, query.sqlParams, *query.sqlText, driver, "execute", query.evidence, query.bindingControls, query.sqlTextEvidence)
}
