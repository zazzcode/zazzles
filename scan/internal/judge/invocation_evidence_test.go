package judge

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// The expectations in this file come from the fixture source, never from the
// scanner. A program has invocations (one call expression that passes one request
// value to a helper) and operations (one database call in that helper). A pair is
// one invocation reaching one operation. The comparator reads one decoded request
// the way a reviewer would, and says which pair it asks about.

// invRange is one exact piece of source, by byte offsets in its file.
type invRange struct {
	file       string
	start, end int
}

func (r invRange) holds(o invRange) bool {
	return r.file == o.file && r.start <= o.start && o.end <= r.end
}

func (r invRange) overlaps(o invRange) bool {
	return r.file == o.file && r.start < o.end && o.start < r.end
}

// invWant is what a person reads in a fixture about one invocation.
type invWant struct {
	route, input     string
	converted, bound bool   // int(...) or Number(...) wraps this input; a local holds it
	reach            []bool // for each operation, in source order
}

type invocation struct {
	invWant
	read, call, assign, convert, handler invRange // assign and convert are zero when absent
}

type invProgram struct {
	name, lang               string
	files                    map[string]string
	calls                    []invocation
	ops                      []invRange
	helper, receiver, driver invRange
	unused                   []string // functions added by the focus test
}

func (p *invProgram) text(r invRange) string { return p.files[r.file][r.start:r.end] }

func (p *invProgram) line(r invRange) int {
	return 1 + strings.Count(p.files[r.file][:r.start], "\n")
}

func (p *invProgram) at(r invRange) string { return fmt.Sprintf("%s:%d", r.file, p.line(r)) }

func (p *invProgram) pair(call, op int) string {
	return p.calls[call].input + " -> " + p.at(p.ops[op])
}

// invSyntax is how a language writes the anchors of these fixtures.
type invSyntax struct{ read, convert, operation, helper, receiver, driver, handler, blockEnd string }

var invJS = invSyntax{read: "req.query.%s", convert: "Number(", operation: "db.query(", helper: `(?m)^(?:export )?function (read|inventory)\(`,
	receiver: `(?m)^const db = .*$`, driver: `(?m)^.*'mysql'.*$`, handler: `(?m)^app\.get\('%s', .*=> (\{)$`, blockEnd: "\n}"}

var invLanguages = map[string]invSyntax{
	"py": {read: "request.args.get('%s')", convert: "int(", operation: "db.execute(", helper: `(?m)^def (read|inventory)\(`,
		receiver: `(?m)^db = .*$`, driver: `(?m)^import sqlite3$`, handler: `(?m)^@app\.get\('%s'\)\n(def )`},
	"js": invJS, "ts": invJS,
}

var invLanguageOrder = []string{"py", "js", "ts"}

// invBlockEnd is the end of the top-level block that starts at start: its closing
// brace, or in Python the last line before the next line that is not indented.
func invBlockEnd(src string, start int, closing string) int {
	if closing != "" {
		if i := strings.Index(src[start:], closing); i >= 0 {
			return start + i + len(closing)
		}
		return len(src)
	}
	end := start
	for i, line := range strings.SplitAfter(src[start:], "\n") {
		blank := strings.TrimSpace(line) == ""
		if i > 0 && !blank && line[0] != ' ' {
			break
		}
		end += len(line)
	}
	return start + len(strings.TrimRight(src[start:end], "\n "))
}

// invCallEnd is the end of the call whose opening parenthesis is the first one at
// or after start. The fixtures hold no parenthesis inside a string.
func invCallEnd(src string, start int) int {
	depth := 0
	for i := start; i < len(src); i++ {
		switch src[i] {
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				return i + 1
			}
		}
	}
	return len(src)
}

// deriveProgram finds every anchor in the final input. An anchor that is missing
// or occurs twice is an error: a guess would make the expectation worthless.
func deriveProgram(name, lang string, files map[string]string, operations int, wants []invWant) (*invProgram, error) {
	p, syntax := &invProgram{name: name, lang: lang, files: files}, invLanguages[lang]
	app, store := "app."+lang, "store."+lang
	var errs []error
	one := func(file, pattern string) (whole, group invRange) {
		found := regexp.MustCompile(pattern).FindAllStringSubmatchIndex(files[file], -1)
		if len(found) != 1 {
			errs = append(errs, fmt.Errorf("%s %s: %d matches of %s", name, file, len(found), pattern))
			return invRange{file: file}, invRange{file: file}
		}
		whole = invRange{file, found[0][0], found[0][1]}
		if len(found[0]) > 2 {
			group = invRange{file, found[0][2], found[0][3]}
		}
		return whole, group
	}
	var helper invRange
	p.helper, helper = one(store, syntax.helper)
	p.receiver, _ = one(store, syntax.receiver)
	p.driver, _ = one(store, syntax.driver)
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	p.helper.end = invBlockEnd(files[store], p.helper.start, syntax.blockEnd)
	for _, m := range regexp.MustCompile(regexp.QuoteMeta(syntax.operation)).FindAllStringIndex(files[store], -1) {
		p.ops = append(p.ops, invRange{store, m[0], invCallEnd(files[store], m[0])})
	}
	if len(p.ops) != operations {
		return nil, fmt.Errorf("%s: %d operations, want %d", name, len(p.ops), operations)
	}
	helperName := regexp.QuoteMeta(p.text(helper))
	for _, want := range wants {
		c := invocation{invWant: want}
		_, c.handler = one(app, fmt.Sprintf(syntax.handler, want.route))
		read := regexp.QuoteMeta(fmt.Sprintf(syntax.read, want.input))
		c.read, _ = one(app, read)
		if want.bound {
			c.assign, _ = one(app, `(?m)\b`+want.input+`(?:: \w+)? = .*$`)
			c.call, _ = one(app, `\b`+helperName+`\(`+want.input+`\)`)
		} else {
			c.call, _ = one(app, `\b`+helperName+`\((?:`+regexp.QuoteMeta(syntax.convert)+`)?`+read)
			c.call.end = invCallEnd(files[app], c.call.start)
		}
		if len(errs) > 0 {
			return nil, errors.Join(errs...)
		}
		c.handler.end = invBlockEnd(files[app], c.handler.start, syntax.blockEnd)
		if before := c.read.start - len(syntax.convert); files[app][before:c.read.start] == syntax.convert {
			c.convert = invRange{app, before, invCallEnd(files[app], before)}
		}
		flow := c.call
		if want.bound {
			flow = c.assign
		}
		if !flow.holds(c.read) || !c.handler.holds(c.call) || want.converted != (c.convert.file != "") {
			return nil, fmt.Errorf("%s: the source does not show %+v", name, want)
		}
		p.calls = append(p.calls, c)
	}
	return p, nil
}

// readInvocationFixture returns the files and the relationship rows of one section.
func readInvocationFixture(t *testing.T, archive, id string) (map[string]string, [][]string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "cli", "testdata", "language-modules", archive+".txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range strings.Split("\n"+string(raw), "\n== ")[1:] {
		sections := strings.Split(part, "\n-- ")
		header := strings.Split(sections[0], "\n")
		if header[0] != id {
			continue
		}
		files, rows := map[string]string{}, [][]string{}
		for _, section := range sections[1:] {
			file, src, ok := strings.Cut(section, " --\n")
			if !ok || files[file] != "" {
				t.Fatalf("%s/%s: invalid file %q", archive, id, file)
			}
			files[file] = strings.TrimSuffix(src, "\n") + "\n"
		}
		for _, row := range header[1:] {
			rows = append(rows, strings.Fields(row))
		}
		return files, rows
	}
	t.Fatalf("%s: no section %s", archive, id)
	return nil, nil
}

var (
	invTwoHandlers = []invWant{{route: "/one", input: "name", reach: []bool{true}}, {route: "/two", input: "shelf", converted: true, reach: []bool{true}}}
	invOneHandler  = []invWant{{route: "/one", input: "name", reach: []bool{true}}, {route: "/one", input: "shelf", converted: true, reach: []bool{true}}}
	invAssigned    = []invWant{{route: "/one", input: "rack", converted: true, bound: true, reach: []bool{true}}, {route: "/one", input: "title", bound: true, reach: []bool{true}}}
	invBranchFalse = []invWant{{route: "/one", input: "aisle", reach: []bool{true, true}}, {route: "/two", input: "section", reach: []bool{true, false}}}
	invBranchTrue  = []invWant{{route: "/one", input: "aisle", reach: []bool{true, true}}, {route: "/two", input: "section", reach: []bool{true, true}}}
)

// invocationPrograms are the eighteen programs, Python first.
func invocationPrograms(t *testing.T) []*invProgram {
	t.Helper()
	var out []*invProgram
	for _, lang := range invLanguageOrder {
		for _, c := range []struct {
			name, archive, id string
			operations        int
			wants             []invWant
		}{
			{"A1a", "A-" + lang, "A1a", 1, invTwoHandlers},
			{"A1b", "A-" + lang, "A1b", 1, invOneHandler},
			{"A1b-reversed", "A-" + lang, "A1b", 1, invOneHandler},
			{"A1b-variant", "variants-A", "A1b-" + lang, 1, invAssigned},
			{"B2a", "B-" + lang, "B2a", 2, invBranchFalse},
			{"B2b", "B-" + lang, "B2b", 2, invBranchTrue},
		} {
			files, rows := readInvocationFixture(t, c.archive, c.id)
			p, err := deriveProgram(c.name+"-"+lang, lang, files, c.operations, c.wants)
			if err != nil {
				t.Fatal(err)
			}
			checkFixtureRows(t, p, rows)
			if c.name == "A1b-reversed" {
				if p, err = deriveProgram(p.name, lang, reverseCalls(p), c.operations, c.wants); err != nil {
					t.Fatal(err)
				}
				if p.calls[0].call.start < p.calls[1].call.start {
					t.Fatalf("%s: the calls are not reversed", p.name)
				}
			}
			out = append(out, p)
		}
	}
	return out
}

// reverseCalls exchanges the two calls of a handler, which stand on their own lines.
func reverseCalls(p *invProgram) map[string]string {
	a, b := p.calls[0].call, p.calls[1].call
	src := p.files[a.file]
	swapped := src[:a.start] + p.text(b) + src[a.end:b.start] + p.text(a) + src[b.end:]
	return map[string]string{a.file: swapped, p.helper.file: p.files[p.helper.file]}
}

// checkFixtureRows compares the derived spans with the rows a person wrote.
func checkFixtureRows(t *testing.T, p *invProgram, rows [][]string) {
	t.Helper()
	var derived [][]string
	for _, c := range p.calls {
		for i, op := range p.ops {
			row := []string{c.route, p.at(c.call), p.at(p.helper), p.at(op), "-", "-", "absent"}
			if c.reach[i] {
				row[4], row[6] = c.input, "reach"
				if c.converted {
					row[5] = p.at(c.convert)
				}
			}
			derived = append(derived, row)
		}
	}
	for i, r := range rows {
		if got := []string{r[0], r[2], r[4], r[5], r[6], r[7], r[8]}; i >= len(derived) || !slices.Equal(got, derived[i]) {
			t.Errorf("%s: fixture row %v, derived %v", p.name, got, derived)
		}
	}
	if len(rows) != len(derived) {
		t.Errorf("%s: %d fixture rows, derived %d", p.name, len(rows), len(derived))
	}
}

// invExcerpt and invQuestion are one decoded request. fields is everything the
// request says about its target; prose is the task and the question text.
type invExcerpt struct {
	File      string `json:"file"`
	StartLine int    `json:"start_line"`
	Text      string `json:"text"`
}

type invQuestion struct {
	body   string
	fields map[string]any
	prose  string
	source []invExcerpt
}

func decodeInvocationQuestion(body []byte) (invQuestion, error) {
	var envelope struct {
		Input     string `json:"input"`
		Questions any    `json:"questions"`
	}
	q := invQuestion{body: string(body)}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return q, err
	}
	if err := json.Unmarshal([]byte(envelope.Input), &q.fields); err != nil {
		return q, err
	}
	var source struct {
		Source []invExcerpt `json:"source"`
	}
	if err := json.Unmarshal([]byte(envelope.Input), &source); err != nil {
		return q, err
	}
	q.source = source.Source
	q.prose = requestText(q.fields["task"]) + requestText(envelope.Questions)
	return q, nil
}

type invVerdict struct {
	status   string // identified, ambiguous, conflicting, unsupported or no operation
	call, op int    // valid when identified
	detail   string
	omitted  []string
}

// invTally counts separate dimensions. They may overlap and are never added up.
type invTally struct {
	verdicts                                                        []invVerdict
	missing                                                         [][2]int
	matched, ambiguous, misattributed, incomplete, duplicate, extra int
}

func (a invTally) clean() bool {
	return len(a.missing)+a.ambiguous+a.misattributed+a.incomplete+a.duplicate+a.extra == 0
}

// reconcileInvocations matches each question to at most one pair. A pair that a
// question asks about without its required source is incomplete, not matched.
func reconcileInvocations(p *invProgram, questions []invQuestion) invTally {
	var a invTally
	asked, bodies := map[[2]int]bool{}, map[string]bool{}
	for _, q := range questions {
		v := identifyInvocation(p, q)
		a.verdicts = append(a.verdicts, v)
		pair := [2]int{v.call, v.op}
		known := v.status == "identified"
		repeated := bodies[q.body] || known && asked[pair]
		bodies[q.body] = true
		if repeated {
			a.duplicate++
		}
		switch {
		case v.status == "conflicting":
			a.misattributed++
		case v.status == "unsupported":
			a.incomplete++
		case !known:
			a.ambiguous++
		case !p.calls[v.call].reach[v.op]:
			a.extra++
		case repeated:
		case len(v.omitted) > 0:
			a.incomplete++
		default:
			a.matched++
		}
		if known {
			asked[pair] = true
		}
	}
	for i, c := range p.calls {
		for op := range p.ops {
			if c.reach[op] && !asked[[2]int{i, op}] {
				a.missing = append(a.missing, [2]int{i, op})
			}
		}
	}
	return a
}

// invReader reads one question against the source that the question supplies.
type invReader struct {
	p          *invProgram
	supplied   []invRange
	calls, ops []int  // still possible; nil until something names one
	conflict   string // two fields name different targets
	absent     string // a field names code that the source does not hold
}

// invElsewhere stands for request code that belongs to no expected invocation.
const invElsewhere = -1

func identifyInvocation(p *invProgram, q invQuestion) invVerdict {
	r := &invReader{p: p}
	v := invVerdict{}
	for _, e := range q.source {
		if at, ok := placeExcerpt(p, e); ok {
			r.supplied = append(r.supplied, at)
		} else {
			v.omitted = append(v.omitted, fmt.Sprintf("the excerpt at %s:%d is not the source of the program", e.File, e.StartLine))
		}
	}
	for _, key := range slices.Sorted(maps.Keys(q.fields)) {
		switch key {
		case "task", "query_language", "entry", "statement", "source": // general text, or context that names no target
		default:
			r.walk(q.fields[key], key == "request_values" || key == "stored_values")
		}
	}
	r.prose(q.prose)
	switch {
	case r.absent != "":
		v.status, v.detail = "unsupported", r.absent
	case r.conflict != "":
		v.status, v.detail = "conflicting", r.conflict
	case len(r.ops) != 1:
		v.status, v.detail = "no operation", fmt.Sprintf("%d operations fit the question", len(r.ops))
	case len(r.calls) != 1 || r.calls[0] == invElsewhere:
		v.status, v.detail = "ambiguous", "the question names no invocation"
		if len(r.calls) > 0 {
			v.detail = "the question fits " + strings.Join(r.inputs(r.calls), " and ")
		}
	default:
		v.status, v.call, v.op = "identified", r.calls[0], r.ops[0]
		v.omitted = append(v.omitted, r.omitted(v.call, v.op)...)
	}
	return v
}

func (r *invReader) inputs(calls []int) []string {
	var out []string
	for _, i := range calls {
		if i == invElsewhere {
			out = append(out, "other request code")
		} else {
			out = append(out, r.p.calls[i].input)
		}
	}
	return out
}

// walk reads the target fields: an object with a file is a location, and a value
// is an expression. Both must exist in the supplied source.
func (r *invReader) walk(value any, isValue bool) {
	switch v := value.(type) {
	case map[string]any:
		file, located := v["file"].(string)
		if !located {
			for _, key := range slices.Sorted(maps.Keys(v)) {
				r.walk(v[key], false)
			}
			return
		}
		text, _ := v["text"].(string)
		line, _ := v["line"].(float64)
		start, exact := v["start_byte"].(float64)
		if !exact {
			start = -1
		}
		r.claim(text, file, int(line), int(start), true)
	case []any:
		for _, inner := range v {
			r.walk(inner, isValue)
		}
	case string:
		r.claim(v, "", 0, -1, isValue)
	}
}

// claim narrows the question to what one location or expression can mean.
func (r *invReader) claim(text, file string, line, start int, strict bool) {
	var calls, ops []int
	found := false
	for _, at := range r.occurrences(text, file, line, start) {
		found = true
		if op := slices.Index(r.p.ops, at); op >= 0 {
			ops = append(ops, op)
			continue
		}
		used := false
		for i, c := range r.p.calls {
			if at.overlaps(c.call) || at.overlaps(c.assign) {
				calls, used = append(calls, i), true
			}
		}
		if !used && !at.overlaps(r.p.helper) && !at.overlaps(r.p.receiver) && !at.overlaps(r.p.driver) {
			calls = append(calls, invElsewhere)
		}
	}
	if !found && strict {
		r.absent = fmt.Sprintf("the supplied source does not hold %q at %s:%d", text, file, line)
	}
	what := fmt.Sprintf("%q contradicts the rest of the question", text)
	r.narrow(&r.calls, calls, what)
	r.narrow(&r.ops, ops, what)
}

func (r *invReader) narrow(possible *[]int, named []int, what string) {
	if len(named) == 0 {
		return
	}
	slices.Sort(named)
	named = slices.Compact(named)
	if *possible != nil {
		named = slices.DeleteFunc(named, func(i int) bool { return !slices.Contains(*possible, i) })
		if len(named) == 0 {
			r.conflict = what
			return
		}
	}
	*possible = named
}

// prose accepts a target that the question text spells out in full.
func (r *invReader) prose(text string) {
	var calls, ops []int
	for i, c := range r.p.calls {
		if strings.Contains(text, r.p.text(c.call)) {
			calls = append(calls, i)
		}
	}
	for i, op := range r.p.ops {
		if strings.Contains(text, r.p.text(op)) {
			ops = append(ops, i)
		}
	}
	r.narrow(&r.calls, calls, "the question text contradicts its fields")
	r.narrow(&r.ops, ops, "the question text contradicts its fields")
}

// occurrences finds an expression in the supplied source. With no text, a line
// means every invocation and operation that starts on it.
func (r *invReader) occurrences(text, file string, line, start int) []invRange {
	var candidates []invRange
	if text == "" {
		for _, c := range r.p.calls {
			candidates = append(candidates, c.call)
		}
		candidates = append(candidates, r.p.ops...)
	} else {
		for name, src := range r.p.files {
			for from := 0; ; {
				i := strings.Index(src[from:], text)
				if i < 0 {
					break
				}
				at := invRange{name, from + i, from + i + len(text)}
				if !invWordByte(src, at.start-1) && !invWordByte(src, at.end) || !invWordByte(text, 0) {
					candidates = append(candidates, at)
				}
				from = at.start + 1
			}
		}
	}
	return slices.DeleteFunc(candidates, func(at invRange) bool {
		return file != "" && at.file != file || line > 0 && r.p.line(at) != line || start >= 0 && at.start != start ||
			!slices.ContainsFunc(r.supplied, func(s invRange) bool { return s.holds(at) })
	})
}

func invWordByte(s string, i int) bool {
	return i >= 0 && i < len(s) && (s[i] == '_' || s[i] >= '0' && s[i] <= '9' || s[i] >= 'A' && s[i] <= 'Z' || s[i] >= 'a' && s[i] <= 'z')
}

// placeExcerpt finds the excerpt in the program: its text must stand at its line.
// The mark at its end is no source: it says that a body was left out there.
func placeExcerpt(p *invProgram, e invExcerpt) (invRange, bool) {
	src := p.files[e.File]
	e.Text = strings.TrimSuffix(e.Text, " "+parse.SQLTextBodyLeftOut)
	for from := 0; e.Text != "" && from < len(src); {
		i := strings.Index(src[from:], e.Text)
		if i < 0 {
			break
		}
		at := invRange{e.File, from + i, from + i + len(e.Text)}
		if p.line(at) == e.StartLine {
			return at, true
		}
		from = at.start + 1
	}
	return invRange{}, false
}

// omitted names the required source that the question does not supply. The
// handler is required from its opening to the call, because a check or an
// assignment before the call can decide the answer.
func (r *invReader) omitted(call, op int) []string {
	c := r.p.calls[call]
	var out []string
	for _, need := range []struct {
		what string
		at   invRange
	}{
		{"handler", invRange{c.handler.file, c.handler.start, c.call.end}},
		{"call", c.call}, {"assignment", c.assign}, {"conversion", c.convert},
		{"helper", r.p.helper}, {"receiver", r.p.receiver}, {"driver import", r.p.driver}, {"operation", r.p.ops[op]},
	} {
		if need.at.file != "" && !slices.ContainsFunc(r.supplied, func(s invRange) bool { return s.holds(need.at) }) {
			out = append(out, need.what)
		}
	}
	return out
}

// idealQuestion is a request that names its invocation and its operation and
// holds the smallest complete source.
func idealQuestion(t *testing.T, p *invProgram, call, op int) invQuestion {
	t.Helper()
	c := p.calls[call]
	located := func(r invRange) map[string]any {
		return map[string]any{"file": r.file, "line": p.line(r), "text": p.text(r)}
	}
	excerpt := func(r invRange) invExcerpt { return invExcerpt{r.file, p.line(r), p.text(r)} }
	return encodeQuestion(t, map[string]any{
		"task": "Decide what one call does.", "call": located(p.ops[op]), "invocation": located(c.call),
		"request_values": []string{p.text(c.read)},
		"source":         []invExcerpt{excerpt(c.handler), excerpt(p.driver), excerpt(p.receiver), excerpt(p.helper)},
	})
}

func encodeQuestion(t *testing.T, fields map[string]any) invQuestion {
	t.Helper()
	input, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]any{"input": string(input)})
	if err != nil {
		t.Fatal(err)
	}
	q, err := decodeInvocationQuestion(body)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func idealQuestions(t *testing.T, p *invProgram) []invQuestion {
	t.Helper()
	var out []invQuestion
	for i, c := range p.calls {
		for op := range p.ops {
			if c.reach[op] {
				out = append(out, idealQuestion(t, p, i, op))
			}
		}
	}
	return out
}

// changed returns the question with one field replaced.
func (q invQuestion) changed(t *testing.T, key string, value any) invQuestion {
	t.Helper()
	fields := maps.Clone(q.fields)
	fields[key] = value
	return encodeQuestion(t, fields)
}

func TestInvocationEvidenceCases(t *testing.T) {
	programs := invocationPrograms(t)
	pairs, absent := 0, 0
	groups := map[string]int{}
	for _, p := range programs {
		group := "published"
		if strings.Contains(p.name, "reversed") || strings.Contains(p.name, "variant") {
			group = strings.Split(p.name, "-")[1]
		}
		groups[group]++
		for i, c := range p.calls {
			for op := range p.ops {
				if c.reach[op] {
					pairs++
					continue
				}
				absent++
				if p.name != "B2a-"+p.lang || i != 1 || p.line(p.ops[op]) != 6 {
					t.Errorf("%s: unexpected absence %s", p.name, p.pair(i, op))
				}
			}
			t.Logf("%s: %s passes %q to %s with %s", p.name, p.at(c.call), c.input, p.at(p.helper), p.text(c.call))
		}
		// The comparator accepts a request that names the pair and holds the source.
		if a := reconcileInvocations(p, idealQuestions(t, p)); !a.clean() {
			t.Errorf("%s: rejected correct questions: %+v", p.name, a)
		}
	}
	if len(programs) != 18 || pairs != 45 || absent != 3 {
		t.Errorf("%d programs, %d pairs, %d absences; want 18, 45, 3", len(programs), pairs, absent)
	}
	if groups["published"] != 12 || groups["variant"] != 3 || groups["reversed"] != 3 {
		t.Errorf("program groups %v", groups)
	}
	p := programs[0]
	app := p.calls[0].call.file
	for name, src := range map[string]string{
		"missing anchor":   strings.Replace(p.files[app], p.text(p.calls[0].read), "None", 1),
		"ambiguous anchor": p.files[app] + "\n" + p.text(p.calls[0].call) + "\n",
	} {
		files := map[string]string{app: src, p.helper.file: p.files[p.helper.file]}
		if _, err := deriveProgram(name, p.lang, files, 1, invTwoHandlers); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestInvocationEvidenceMutations(t *testing.T) {
	programs := map[string]*invProgram{}
	for _, p := range invocationPrograms(t) {
		programs[p.name] = p
	}
	// each runs one mutation of the correct questions in every language and
	// compares the counts that the mutation must change.
	each := func(name, program string, mutate func(*testing.T, *invProgram, []invQuestion) []invQuestion, want string) {
		t.Run(name, func(t *testing.T) {
			for _, lang := range invLanguageOrder {
				p := programs[program+"-"+lang]
				a := reconcileInvocations(p, mutate(t, p, idealQuestions(t, p)))
				got := fmt.Sprintf("matched %d missing %d ambiguous %d misattributed %d incomplete %d duplicate %d extra %d",
					a.matched, len(a.missing), a.ambiguous, a.misattributed, a.incomplete, a.duplicate, a.extra)
				if got != want {
					t.Errorf("%s:\n got %s\nwant %s\n%+v", p.name, got, want, a.verdicts)
				}
			}
		})
	}
	swap := func(key string) func(*testing.T, *invProgram, []invQuestion) []invQuestion {
		return func(t *testing.T, _ *invProgram, q []invQuestion) []invQuestion {
			return []invQuestion{q[0].changed(t, key, q[1].fields[key]), q[1].changed(t, key, q[0].fields[key])}
		}
	}
	// edit changes the source text of the first question.
	edit := func(change func(p *invProgram, e invExcerpt) string) func(*testing.T, *invProgram, []invQuestion) []invQuestion {
		return func(t *testing.T, p *invProgram, q []invQuestion) []invQuestion {
			var source []invExcerpt
			for _, e := range q[0].source {
				if e.Text = change(p, e); e.Text != "" {
					source = append(source, e)
				}
			}
			q[0] = q[0].changed(t, "source", source)
			return q
		}
	}
	drop := func(what func(*invProgram) invRange) func(*testing.T, *invProgram, []invQuestion) []invQuestion {
		return edit(func(p *invProgram, e invExcerpt) string {
			if e.Text == p.text(what(p)) {
				return ""
			}
			return e.Text
		})
	}
	each("swapped_input", "A1b", swap("request_values"), "matched 0 missing 2 ambiguous 0 misattributed 2 incomplete 0 duplicate 0 extra 0")
	each("swapped_conversion", "A1b", edit(func(p *invProgram, e invExcerpt) string {
		name, shelf := p.calls[0], p.calls[1]
		convert := invLanguages[p.lang].convert
		text := strings.Replace(e.Text, p.text(shelf.convert), p.text(shelf.read), 1)
		return strings.Replace(text, p.text(name.read), convert+p.text(name.read)+")", 1)
	}), "matched 1 missing 1 ambiguous 0 misattributed 0 incomplete 1 duplicate 0 extra 0")
	each("missing_second_call", "A1b", func(_ *testing.T, _ *invProgram, q []invQuestion) []invQuestion { return q[:1] },
		"matched 1 missing 1 ambiguous 0 misattributed 0 incomplete 0 duplicate 0 extra 0")
	each("repeated_first_body", "A1b", func(_ *testing.T, _ *invProgram, q []invQuestion) []invQuestion { return []invQuestion{q[0], q[0]} },
		"matched 1 missing 1 ambiguous 0 misattributed 0 incomplete 0 duplicate 1 extra 0")
	incomplete := "matched 1 missing 0 ambiguous 0 misattributed 0 incomplete 1 duplicate 0 extra 0"
	each("absent_receiver", "A1b", drop(func(p *invProgram) invRange { return p.receiver }), incomplete)
	each("absent_driver_import", "A1b", drop(func(p *invProgram) invRange { return p.driver }), incomplete)
	each("absent_helper", "A1b", drop(func(p *invProgram) invRange { return p.helper }), // the operation goes with it
		"matched 1 missing 1 ambiguous 0 misattributed 0 incomplete 1 duplicate 0 extra 0")
	each("helper_cut_to_operation", "A1b", func(t *testing.T, p *invProgram, q []invQuestion) []invQuestion {
		source := slices.Clone(q[0].source)
		source[len(source)-1] = invExcerpt{p.ops[0].file, p.line(p.ops[0]), p.text(p.ops[0])}
		q[0] = q[0].changed(t, "source", source)
		return q
	}, incomplete)
	each("absent_assignment", "A1b-variant", func(t *testing.T, p *invProgram, q []invQuestion) []invQuestion {
		var out []invQuestion
		for i, c := range p.calls {
			source := append([]invExcerpt{{c.call.file, p.line(c.call), p.text(c.call)}}, q[i].source[1:]...)
			out = append(out, q[i].changed(t, "source", source).changed(t, "request_values", []string{c.input}))
		}
		return out
	}, "matched 0 missing 0 ambiguous 0 misattributed 0 incomplete 2 duplicate 0 extra 0")
	each("changed_call_target", "A1b", func(t *testing.T, p *invProgram, q []invQuestion) []invQuestion {
		c := p.calls[0].call
		q[0] = q[0].changed(t, "invocation", map[string]any{"file": c.file, "line": p.line(c), "text": "write" + strings.TrimPrefix(p.text(c), "read")})
		return q
	}, "matched 1 missing 1 ambiguous 0 misattributed 0 incomplete 1 duplicate 0 extra 0")
	each("swapped_operation_absent", "B2a", func(t *testing.T, _ *invProgram, q []invQuestion) []invQuestion {
		q[2] = q[2].changed(t, "call", q[1].fields["call"])
		return q
	}, "matched 2 missing 1 ambiguous 0 misattributed 0 incomplete 0 duplicate 0 extra 1")
	each("swapped_operation_reached", "B2b", func(t *testing.T, _ *invProgram, q []invQuestion) []invQuestion {
		q[2] = q[2].changed(t, "call", q[1].fields["call"])
		return q
	}, "matched 3 missing 1 ambiguous 0 misattributed 0 incomplete 0 duplicate 1 extra 0")
	each("handler_without_target", "A1b", func(t *testing.T, p *invProgram, q []invQuestion) []invQuestion {
		for i := range q {
			q[i] = q[i].changed(t, "invocation", nil).changed(t, "request_values", nil)
		}
		return q
	}, "matched 0 missing 2 ambiguous 2 misattributed 0 incomplete 0 duplicate 1 extra 0")
	each("enumeration_order", "B2b", func(_ *testing.T, _ *invProgram, q []invQuestion) []invQuestion {
		slices.Reverse(q)
		return q
	}, "matched 4 missing 0 ambiguous 0 misattributed 0 incomplete 0 duplicate 0 extra 0")
	t.Run("two_calls_on_one_line", func(t *testing.T) { testCallsOnOneLine(t, programs) })
}

// testCallsOnOneLine shows that a line identifies neither of two calls on it,
// while the expression or the byte offset does.
func testCallsOnOneLine(t *testing.T, programs map[string]*invProgram) {
	for _, lang := range invLanguageOrder {
		p := programs["A1b-"+lang]
		a, b := p.calls[0].call, p.calls[1].call
		src := p.files[a.file]
		files := map[string]string{a.file: src[:a.end] + "; " + src[b.start:], p.helper.file: p.files[p.helper.file]}
		p, err := deriveProgram("one-line-"+lang, lang, files, 1, invOneHandler)
		if err != nil {
			t.Fatal(err)
		}
		if p.line(p.calls[0].call) != p.line(p.calls[1].call) {
			t.Fatalf("%s: the calls are on two lines", p.name)
		}
		for form, want := range map[string]int{"line": 0, "text": 2, "start_byte": 2} {
			var questions []invQuestion
			for i, q := range idealQuestions(t, p) {
				c := p.calls[i].call
				at := map[string]any{"file": c.file, "line": p.line(c)}
				if form == "text" {
					at["text"] = p.text(c)
				} else if form == "start_byte" {
					at["start_byte"] = c.start
				}
				questions = append(questions, q.changed(t, "invocation", at).changed(t, "request_values", nil))
			}
			if a := reconcileInvocations(p, questions); a.matched != want || a.ambiguous != 2-want || len(a.missing) != 2-want {
				t.Errorf("%s by %s: %+v", p.name, form, a)
			}
		}
	}
}
