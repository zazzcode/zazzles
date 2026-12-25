package judge

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

type invocationProgram struct {
	name      string
	files     map[string]string
	pairs     []invocationPair
	unused    []string
	handlerAt map[int]int
}

type invocationPair struct {
	call, operation                               documentSpan
	callByte, operationByte, inputByte, inputLine int
	input, conversion, assignment                 string
	absent                                        bool
	required                                      []documentSpan
}

func (p invocationPair) label() string {
	return fmt.Sprintf("%s:%d %s -> %s:%d", p.call.File, p.call.Line, p.input, p.operation.File, p.operation.Line)
}

type invocationQuestion struct {
	Task       string           `json:"task"`
	Language   string           `json:"query_language"`
	Entry      string           `json:"entry"`
	Stored     []string         `json:"stored_values"`
	Statement  sqlTextStatement `json:"statement"`
	Call       documentSpan     `json:"call"`
	Values     []string         `json:"request_values"`
	Source     []sqlTextExcerpt `json:"source"`
	Invocation documentSpan     `json:"invocation"`
}

func invocationSources(t *testing.T, ext, name string) map[string]string {
	t.Helper()
	file, section := name[:1]+"-"+ext, name
	if name == "assignment" {
		file, section = "variants-A", "A1b-"+ext
	}
	if name == "reversed" {
		file, section = "A-"+ext, "A1b"
	}
	data, err := os.ReadFile("../../cli/testdata/language-modules/" + file + ".txt")
	if err != nil {
		t.Fatal(err)
	}
	header := "== " + section + "\n"
	_, body, ok := strings.Cut(string(data), header)
	if !ok || strings.Count(string(data), header) != 1 {
		t.Fatalf("missing or ambiguous %s", section)
	}
	body, _, _ = strings.Cut(body, "\n== ")
	files := map[string]string{}
	for _, piece := range strings.Split(body, "\n-- ")[1:] {
		path, source, ok := strings.Cut(piece, " --\n")
		if !ok || files[path] != "" || source == "" {
			t.Fatalf("invalid file %q", path)
		}
		files[path] = strings.TrimSuffix(source, "\n") + "\n"
	}
	if len(files) != 2 || files["app."+ext] == "" || files["store."+ext] == "" {
		t.Fatalf("unexpected files %v", files)
	}
	if name == "reversed" {
		path := "app." + ext
		lines := strings.Split(files[path], "\n")
		first := 5
		if ext == "py" {
			first++
		}
		lines[first], lines[first+1] = lines[first+1], lines[first]
		files[path] = strings.Join(lines, "\n")
	}
	return files
}

func invocationCases(t *testing.T) []invocationProgram {
	t.Helper()
	var programs []invocationProgram
	for _, name := range []string{"A1a", "A1b", "B2a", "B2b", "assignment", "reversed"} {
		for _, ext := range []string{"py", "js", "ts"} {
			programs = append(programs, invocationCase(t, ext, name))
		}
	}
	return programs
}

// Derive offsets from the final files. The descriptive rows above the files
// play no role in matching, including after the in-memory reversal.
func invocationAnchor(t *testing.T, file, source, pattern string) (documentSpan, int) {
	t.Helper()
	matches := regexp.MustCompile("(?m)"+pattern).FindAllStringIndex(source, -1)
	if len(matches) != 1 {
		t.Fatalf("%s: expected one %q, found %d", file, pattern, len(matches))
	}
	start, end := matches[0][0], matches[0][1]
	return documentSpan{file, strings.Count(source[:start], "\n") + 1, source[start:end]}, start
}

func invocationCase(t *testing.T, ext, name string) invocationProgram {
	t.Helper()
	p := invocationProgram{name: ext + "/" + name, files: invocationSources(t, ext, name)}
	app, store := "app."+ext, "store."+ext
	caller, helper := p.files[app], p.files[store]
	// In these fixtures shared setup precedes the first registration.
	// Every registration starts a new top-level handler through the next
	// registration or EOF. Index the literal source before looking at a use.
	p.handlerAt = make(map[int]int)
	start := 0
	for i, line := range strings.Split(caller, "\n") {
		if strings.HasPrefix(line, "app.get(") || strings.HasPrefix(line, "@app.get(") {
			start = i + 1
		}
		p.handlerAt[i+1] = start
	}
	inputs := []string{"name", "shelf"}
	method, operation := "read", "db.query"
	if ext == "py" {
		operation = "db.execute"
	}
	var operations []string
	switch name {
	case "assignment":
		inputs = []string{"rack", "title"}
		operations = []string{"books"}
	case "B2a", "B2b":
		inputs = []string{"aisle", "section"}
		method = "inventory"
		operations = []string{"items", "stock"}
	default:
		operations = []string{"items"}
	}
	for _, input := range inputs {
		base := invocationCaller(t, app, caller, input, method)
		if p.handlerAt[base.call.Line] == 0 {
			t.Fatalf("no handler range for %s", base.call.Text)
		}
		for _, table := range operations {
			pair := base
			pair.operation, pair.operationByte = invocationAnchor(t, store, helper, regexp.QuoteMeta(operation)+`\(.* FROM `+table+` .*\)`)
			pair.absent = name == "B2a" && input == "section" && table == "stock"
			if method == "inventory" {
				flag := input != "section" || name != "B2a"
				if !strings.HasSuffix(strings.ToLower(pair.call.Text), fmt.Sprintf(", %t)", flag)) {
					t.Fatalf("unexpected branch argument %s", pair.call.Text)
				}
			}
			pair.required = append(slices.Clone(base.required), invocationHelper(t, store, helper, method, pair.operation)...)
			p.pairs = append(p.pairs, pair)
		}
	}
	return p
}

func invocationCaller(t *testing.T, file, source, input, method string) invocationPair {
	t.Helper()
	var p invocationPair
	anchor := func(pattern string) documentSpan {
		span, _ := invocationAnchor(t, file, source, pattern)
		return span
	}
	p.input = "req.query." + input
	if strings.HasSuffix(file, ".py") {
		p.input = "request.args.get('" + input + "')"
	}
	p.inputByte = strings.Index(source, p.input)
	if p.inputByte < 0 {
		t.Fatalf("missing %s", p.input)
	}
	p.inputLine = 1 + strings.Count(source[:p.inputByte], "\n")
	p.call, p.callByte = invocationAnchor(t, file, source, method+`\(.*\b`+input+`\b.*\)`)
	binding := p.call
	if input == "rack" || input == "title" {
		binding = anchor(`^.*\b` + input + `\b.* = .*\b` + input + `\b.*$`)
		p.assignment = binding.Text
		if binding.Line >= p.call.Line || p.call.Text != "read("+input+")" {
			t.Fatalf("invalid assignment %s", binding.Text)
		}
	}
	if !strings.Contains(binding.Text, p.input) || strings.Count(source, p.input) != 1 {
		t.Fatalf("missing input %s in %s", p.input, binding.Text)
	}
	if input != "shelf" && input != "rack" && (strings.Contains(binding.Text, "int(") || strings.Contains(binding.Text, "Number(")) {
		t.Fatalf("unexpected conversion in %s", binding.Text)
	}
	if input == "shelf" || input == "rack" {
		conversion := "Number"
		if strings.HasSuffix(file, ".py") {
			conversion = "int"
		}
		p.conversion = anchor(conversion + `\(` + regexp.QuoteMeta(p.input) + `( as string)?\)`).Text
		if !strings.Contains(binding.Text, p.conversion) {
			t.Fatalf("conversion detached from %s", p.call.Text)
		}
	}
	route := "one"
	if input == "section" || input == "shelf" && strings.Contains(source, "'/two'") {
		route = "two"
	}
	header := anchor(`^.*app\.get\('/` + route + `'.*$`)
	registration := header
	if strings.HasSuffix(file, ".py") {
		header = anchor(`^def ` + route + `\(\):$`)
	}
	p.required = []documentSpan{anchor(`^.*\bstore\b.*$`), header, p.call}
	if strings.HasSuffix(file, ".py") {
		p.required = append(p.required, registration)
	}
	if p.assignment != "" {
		p.required = append(p.required, binding)
	}
	if header.Line >= p.call.Line || strings.Contains(source[strings.Index(source, header.Text)+len(header.Text):p.callByte], "app.get(") {
		t.Fatalf("wrong handler for %s", p.call.Text)
	}
	return p
}

func invocationHelper(t *testing.T, file, source, method string, op documentSpan) []documentSpan {
	t.Helper()
	anchor := func(pattern string) documentSpan {
		span, _ := invocationAnchor(t, file, source, pattern)
		return span
	}
	required := []documentSpan{anchor(`^.*(import|require).*(mysql|sqlite3).*$`), anchor(`^.*db = .*$`), anchor(`^.*(def|function) ` + method + `\(.*$`), op}
	if method == "inventory" && op.Line == 6 {
		required = append(required, anchor(`^.*if .*includeExtra.*$`))
	}
	return required
}

func TestInvocationEvidenceCases(t *testing.T) {
	programs := invocationCases(t)
	reachable, absent := 0, 0
	for _, program := range programs {
		seen := map[string]bool{}
		for _, pair := range program.pairs {
			if seen[pair.label()] {
				t.Fatalf("repeated %s %s", program.name, pair.label())
			}
			seen[pair.label()] = true
			if pair.absent {
				absent++
			} else {
				reachable++
			}
			t.Logf("%s %s at bytes %d,%d conversion=%q assignment=%q absent=%t", program.name, pair.label(), pair.callByte, pair.operationByte, pair.conversion, pair.assignment, pair.absent)
		}
	}
	if len(programs) != 18 || reachable != 45 || absent != 3 {
		t.Fatalf("got %d programs, %d reachable, %d absent", len(programs), reachable, absent)
	}
}

// An excerpt may start within a line. A fact must occur at its original
// location, with the complete expression, rather than anywhere in the prompt.
func (q invocationQuestion) supplies(fact documentSpan) bool {
	for _, block := range q.Source {
		if block.File != fact.File || fact.Line < block.StartLine {
			continue
		}
		lines := strings.Split(block.Text, "\n")
		i := fact.Line - block.StartLine
		if i >= len(lines) {
			continue
		}
		line := strings.TrimSpace(lines[i])
		for _, statement := range strings.Split(line, ";") {
			if strings.TrimPrefix(strings.TrimSpace(statement), "return ") == strings.TrimSuffix(strings.TrimSpace(fact.Text), ";") {
				return true
			}
		}
	}
	return false
}

func (q invocationQuestion) missing(pair invocationPair) []documentSpan {
	var omitted []documentSpan
	for _, fact := range pair.required {
		covered := q.supplies(fact)
		if strings.HasPrefix(strings.TrimSpace(fact.Text), "if ") {
			// The condition and the guarded operation must share a literal block.
			covered = slices.ContainsFunc(q.Source, func(block sqlTextExcerpt) bool {
				one := invocationQuestion{Source: []sqlTextExcerpt{block}}
				return one.supplies(fact) && one.supplies(pair.operation)
			})
		}
		if !covered {
			omitted = append(omitted, fact)
		}
	}
	return omitted
}

func (p invocationPair) accepts(input string) bool {
	return input == p.input || strings.HasSuffix(p.call.File, ".py") && input == "request.args"
}

// A source block can start in shared setup and extend into another
// handler. Check every nonblank line, even for an otherwise unique target.
func (q invocationQuestion) unrelatedCaller(p invocationProgram, pair invocationPair) int {
	selected := p.handlerAt[pair.call.Line]
	for _, block := range q.Source {
		if block.File != pair.call.File {
			continue
		}
		for i, text := range strings.Split(block.Text, "\n") {
			line := block.StartLine + i
			if owner := p.handlerAt[line]; owner != 0 && owner != selected && strings.TrimSpace(text) != "" {
				return line
			}
		}
	}
	return 0
}

// These fixtures have no comments to mask. Every block must be a literal
// range of the stated file, including indentation and interior line breaks.
func (q invocationQuestion) faithful(p invocationProgram) bool {
	for _, block := range q.Source {
		src := p.files[block.File]
		if block.StartLine < 1 || block.Text == "" {
			return false
		}
		for n := 1; n < block.StartLine; n++ {
			_, rest, ok := strings.Cut(src, "\n")
			if !ok {
				return false
			}
			src = rest
		}
		i := strings.Index(src, block.Text)
		if i < 0 || strings.Contains(src[:i], "\n") {
			return false
		}
	}
	return true
}

// The panel uses one hole and two literal forms. Read the SQL projection
// from the operation itself, independently of the scanner's statement reader.
func (pair invocationPair) statement() sqlTextStatement {
	_, tail, _ := strings.Cut(pair.operation.Text, "SELECT ")
	prefix, value, _ := strings.Cut(tail, " = ")
	prefix = "SELECT " + prefix + " = "
	if strings.HasPrefix(value, "'\"") {
		return sqlTextStatement{prefix + "'{1}'", []string{"{1}: inside a single-quoted literal"}}
	}
	return sqlTextStatement{prefix + "{1}", []string{"{1}: outside quotes"}}
}

func (q invocationQuestion) candidates(program invocationProgram) []int {
	if !q.faithful(program) {
		return nil
	}
	var matches []int
	for i, pair := range program.pairs {
		want := pair.statement()
		if q.Statement.Text != want.Text || !slices.Equal(q.Statement.Parts, want.Parts) {
			continue
		}
		if q.Call != pair.operation || !q.supplies(pair.call) || len(q.Values) != 1 || !pair.accepts(q.Values[0]) {
			continue
		}
		if q.Invocation != (documentSpan{}) && q.Invocation != pair.call {
			continue
		}
		matches = append(matches, i)
	}
	return matches
}

type invocationMatches map[int]int

func (seen invocationMatches) add(program invocationProgram, q invocationQuestion) (int, string) {
	return seen.assign(program, q, q.candidates(program))
}

func (seen invocationMatches) assign(program invocationProgram, q invocationQuestion, indices []int) (int, string) {
	switch len(indices) {
	case 0:
		return -1, fmt.Sprintf("no match for %v %v %v", q.Call, q.Values, q.Invocation)
	case 1:
		seen[indices[0]]++
		return indices[0], ""
	default:
		var targets []string
		for _, i := range indices {
			targets = append(targets, program.pairs[i].label())
		}
		return -1, "ambiguous " + strings.Join(targets, " or ")
	}
}

func matchesInvocations(program invocationProgram, questions []invocationQuestion) bool {
	seen := invocationMatches{}
	for _, q := range questions {
		i, _ := seen.add(program, q)
		if i < 0 || seen[i] > 1 || program.pairs[i].absent || len(q.missing(program.pairs[i])) != 0 {
			return false
		}
	}
	for i, pair := range program.pairs {
		if !pair.absent && seen[i] == 0 {
			return false
		}
	}
	return true
}

func invocationExamples(program invocationProgram) []invocationQuestion {
	var questions []invocationQuestion
	for _, pair := range program.pairs {
		if pair.absent {
			continue
		}
		q := invocationQuestion{Call: pair.operation, Statement: pair.statement(), Values: []string{pair.input}, Invocation: pair.call}
		for _, file := range []string{pair.call.File, pair.operation.File} {
			q.Source = append(q.Source, sqlTextExcerpt{file, 1, program.files[file]})
		}
		questions = append(questions, q)
	}
	return questions
}

func TestInvocationEvidenceMutations(t *testing.T) {
	p := invocationCase(t, "py", "A1b")
	for _, tc := range []struct {
		name   string
		change func([]invocationQuestion)
	}{
		{"swapped_input", func(q []invocationQuestion) { q[0].Values, q[1].Values = q[1].Values, q[0].Values }},
		{"duplicate_body", func(q []invocationQuestion) { q[1] = q[0] }},
		{"changed_call", func(q []invocationQuestion) { q[0].Invocation = q[1].Invocation }},
		{"ambiguous_handler", func(q []invocationQuestion) {
			for i := range q {
				q[i].Invocation = documentSpan{}
				q[i].Values = []string{"request.args"}
			}
		}},
		{"partial_input", func(q []invocationQuestion) { q[0].Values = []string{"request.arg"} }},
		{"wrapped_input", func(q []invocationQuestion) {
			q[0].Source[0].Text = strings.Replace(q[0].Source[0].Text, p.pairs[0].input, "int("+p.pairs[0].input+")", 1)
		}},
		{"missing_conversion", func(q []invocationQuestion) {
			q[1].Source[0].Text = strings.Replace(q[1].Source[0].Text, p.pairs[1].conversion, p.pairs[1].input, 1)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actual := invocationExamples(p)
			tc.change(actual)
			if matchesInvocations(p, actual) {
				t.Fatal("accepted changed evidence")
			}
		})
	}
	actual := invocationExamples(p)
	extra := invocationExamples(p)
	extra[0].Source[0].Text = strings.TrimSuffix(extra[0].Source[0].Text, "\n")
	if matchesInvocations(p, append(actual, extra[0])) {
		t.Error("accepted a second, different question for the same target")
	}
	if matchesInvocations(p, actual[:1]) {
		t.Error("accepted missing second call")
	}
	slices.Reverse(actual)
	if !matchesInvocations(p, actual) {
		t.Error("rejected reordered questions")
	}
	for i := range actual {
		actual[i].Invocation = documentSpan{}
	}
	if !matchesInvocations(p, actual) {
		t.Error("rejected exact inputs linked to distinct calls")
	}
	b := invocationCase(t, "js", "B2b")
	ops := invocationExamples(b)
	ops[0].Statement = ops[1].Statement
	if matchesInvocations(b, ops) {
		t.Fatal("accepted neighboring statement with the original operation")
	}
	ops = invocationExamples(b)
	ops[0].Call = ops[1].Call
	if matchesInvocations(b, ops) {
		t.Error("accepted changed target with both operations in the block")
	}
	guarded := invocationCase(t, "py", "B2a")
	moved := invocationExamples(guarded)
	store := &moved[1].Source[1]
	store.Text = strings.Replace(store.Text, "        db.execute(", "    db.execute(", 1)
	if matchesInvocations(guarded, moved) {
		t.Error("accepted a dedented operation outside its guard")
	}
	testInvocationContext(t)
	testGuardSource(t)
	testSameLineInvocations(t, p)
}

// Split at source boundaries so the only change is the omitted line.
func (q *invocationQuestion) omitLine(p invocationProgram, fact documentSpan) {
	var kept []sqlTextExcerpt
	for _, block := range q.Source {
		if block.File != fact.File {
			kept = append(kept, block)
			continue
		}
		lines := strings.Split(p.files[fact.File], "\n")
		if fact.Line > 1 {
			kept = append(kept, sqlTextExcerpt{fact.File, 1, strings.Join(lines[:fact.Line-1], "\n")})
		}
		if rest := strings.Join(lines[fact.Line:], "\n"); rest != "" {
			kept = append(kept, sqlTextExcerpt{fact.File, fact.Line + 1, rest})
		}
	}
	q.Source = kept
}

// These source lines are independent of the comparator's required
// facts. Each row names the caller import, route, handler, assignment
// (when present) and call, then the driver, receiver, helper and operation.
func invocationProbeLines(p invocationProgram, i int) []documentSpan {
	app := [][]int{{2, 5, 6, 7}, {2, 10, 11, 12}}
	store := []int{1, 2, 4, 5}
	if p.name == "py/assignment" {
		app = [][]int{{2, 4, 5, 6, 7}, {2, 4, 5, 8, 9}}
		store = []int{1, 2, 3, 4}
	}
	var facts []documentSpan
	for _, file := range []string{"app.py", "store.py"} {
		rows := app[i]
		if file == "store.py" {
			rows = store
		}
		lines := strings.Split(p.files[file], "\n")
		for _, line := range rows {
			value := lines[line-1]
			if line == rows[len(rows)-1] {
				value = strings.TrimPrefix(strings.TrimSpace(value), "return ")
			}
			facts = append(facts, documentSpan{file, line, value})
		}
	}
	return facts
}

func testInvocationContext(t *testing.T) {
	t.Helper()
	for _, name := range []string{"A1a", "assignment"} {
		p := invocationCase(t, "py", name)
		for i, pair := range p.pairs {
			for _, fact := range invocationProbeLines(p, i) {
				actual := invocationExamples(p)
				q := &actual[i]
				q.omitLine(p, fact)
				if !q.faithful(p) || !slices.Equal(q.missing(pair), []documentSpan{fact}) {
					t.Errorf("did not isolate omission of %q", fact.Text)
				}
				if fact != pair.call && !slices.Equal(q.candidates(p), []int{i}) {
					t.Errorf("omitting %q changed the target", fact.Text)
				}
				if matchesInvocations(p, actual) {
					t.Errorf("accepted shorter question missing %q", fact.Text)
				}
			}
		}
	}
}

// Read the controlling line and its two neighbors directly from each
// source. The mutation must still work if the oracle forgets the guard.
func testGuardSource(t *testing.T) {
	t.Helper()
	for _, ext := range []string{"py", "js", "ts"} {
		p := invocationCase(t, ext, "B2a")
		file := "store." + ext
		lines := strings.Split(p.files[file], "\n")
		if !strings.Contains(lines[4], "includeExtra") || !strings.Contains(lines[5], "FROM stock") {
			t.Fatalf("unexpected %s guarded block", file)
		}
		guard := documentSpan{file, 5, lines[4]}
		for _, split := range []bool{false, true} {
			qs := invocationExamples(p)
			if !matchesInvocations(p, qs) {
				t.Fatal("intact B2a rejected")
			}
			q := &qs[1]
			q.omitLine(p, guard)
			if split {
				q.Source = append(q.Source, sqlTextExcerpt{file, 5, guard.Text})
			}
			if !q.faithful(p) || !slices.Equal(q.candidates(p), []int{1}) || !slices.Equal(q.missing(p.pairs[1]), []documentSpan{guard}) || matchesInvocations(p, qs) {
				t.Errorf("%s: missed separated or absent stock guard, split=%v", ext, split)
			}
		}
	}
}

func testSameLineInvocations(t *testing.T, p invocationProgram) {
	t.Helper()
	first, second := p.pairs[0].call, p.pairs[1].call
	source := p.files[first.File]
	source = strings.Replace(source, first.Text+"\n    "+second.Text, first.Text+"; "+second.Text, 1)
	p.files[first.File] = source
	p.pairs[1].call.Line = first.Line
	p.pairs[1].inputLine = first.Line
	p.pairs[1].callByte = strings.Index(source, second.Text)
	p.pairs[1].inputByte = strings.Index(source, p.pairs[1].input)
	p.pairs[1].required[2] = p.pairs[1].call
	actual := invocationExamples(p)
	if !matchesInvocations(p, actual) {
		t.Fatal("distinct expressions on one line should match")
	}
	for i := range actual {
		actual[i].Invocation.Text = ""
		actual[i].Values = []string{"request.args"}
	}
	if matchesInvocations(p, actual) {
		t.Fatal("line alone identified two different calls")
	}
}
