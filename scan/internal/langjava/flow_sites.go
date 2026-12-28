package langjava

import (
	"cmp"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// A site is an assignment, ++ or -- on a plain name. The name changes at its end.
type site struct {
	name       string
	start, end uint
	order      int // Among the sites of the name, by end.
}

// assignmentSites are the sites in the text of one method, by start.
type assignmentSites struct {
	all    []site
	byName map[string][]int // By end.
}

// assignments lists the sites once for a method, so that every later question is
// one of position.
func (m *method) assignments() *assignmentSites {
	if m.sites != nil {
		return m.sites
	}
	found := &assignmentSites{byName: map[string][]int{}}
	var visit func(n *sitter.Node)
	visit = func(n *sitter.Node) {
		if name := m.class.src.assignedName(n); name != "" {
			found.all = append(found.all, site{name: name, start: n.StartByte(), end: n.EndByte()})
		}
		for _, child := range codeChildren(n) {
			visit(child)
		}
	}
	visit(m.body)
	for i, s := range found.all {
		found.byName[s.name] = append(found.byName[s.name], i)
	}
	for _, of := range found.byName {
		slices.SortStableFunc(of, func(a, b int) int { return cmp.Compare(found.all[a].end, found.all[b].end) })
		for order, i := range of {
			found.all[i].order = order
		}
	}
	m.sites = found
	return found
}

// assignedName is the plain name that an expression assigns, if it assigns one.
func (s *source) assignedName(n *sitter.Node) string {
	switch n.Kind() {
	case "assignment_expression":
		return s.variable(n.ChildByFieldName("left"))
	case "update_expression":
		return s.variable(codeChildren(n)[0])
	}
	return ""
}

// variable is the name that an assignment changes. Another target has none: it is
// a field or an element.
func (s *source) variable(target *sitter.Node) string {
	for target.Kind() == "parenthesized_expression" {
		target = codeChildren(target)[0]
	}
	if target.Kind() != "identifier" {
		return ""
	}
	return s.text(target)
}

// in gives the sites of a piece of code as a range of positions in the list.
func (a *assignmentSites) in(n *sitter.Node) (first, last int) {
	at := func(place uint) int {
		i, _ := slices.BinarySearchFunc(a.all, place, func(s site, place uint) int { return cmp.Compare(s.start, place) })
		return i
	}
	return at(n.StartByte()), at(n.EndByte())
}

// An account is what one walk of a method knows of its sites. One is covered when
// the walk evaluated it, or left it out because no way led there. Any other site is
// in code that the walk does not read, whatever that code is.
type account struct {
	*assignmentSites
	covered []bool
	next    map[string]int // The first site of a name that is not covered, by end.
}

func newAccount(m *method) *account {
	sites := m.assignments()
	return &account{assignmentSites: sites, covered: make([]bool, len(sites.all)), next: map[string]int{}}
}

func (a *account) cover(n *sitter.Node) {
	first, last := a.in(n)
	for i := first; i < last; i++ {
		a.covered[i] = true
	}
}

func (a *account) reopen(i int) {
	a.covered[i] = false
	s := a.all[i]
	a.next[s.name] = min(a.next[s.name], s.order)
}

// evaluated covers the one site that an expression is, and none inside it.
func (a *account) evaluated(n *sitter.Node) {
	if first, last := a.in(n); first < last && a.all[first].start == n.StartByte() {
		a.covered[first] = true
	}
}

// trusts reports that every assignment of a name that ends before a place is
// covered. Without that, what the walk holds for the name can be out of date.
func (a *account) trusts(name string, place uint) bool {
	of, next := a.byName[name], a.next[name]
	for next < len(of) && a.covered[of[next]] {
		next++
	}
	a.next[name] = next
	return next == len(of) || a.all[of[next]].end > place
}

// discarded walks code whose changes are dropped after it. Its sites count inside
// it alone.
func (a *account) discarded(n *sitter.Node, walk func()) {
	walk()
	first, last := a.in(n)
	for i := first; i < last; i++ {
		a.reopen(i)
	}
}

// repeated is for code that is walked once for each way into it. A way does not
// answer for another one, so a site stays covered only when each walk covers it.
type repeated struct {
	*account
	first  int
	missed []bool
}

func (a *account) repeat(n *sitter.Node) *repeated {
	first, last := a.in(n)
	return &repeated{a, first, make([]bool, last-first)}
}

func (r *repeated) walk(walk func()) {
	for i := range r.missed {
		r.reopen(r.first + i)
	}
	walk()
	for i := range r.missed {
		r.missed[i] = r.missed[i] || !r.covered[r.first+i]
	}
}

func (r *repeated) end() {
	for i, missed := range r.missed {
		if missed {
			r.reopen(r.first + i)
		}
	}
}
