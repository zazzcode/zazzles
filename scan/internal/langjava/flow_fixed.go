package langjava

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// A fixed value is what a name holds on every run, worked out with the rules of
// the Java language alone. The kind is the declared type of the name. It stays
// when the value is not known, because the next assignment converts to it.
type fixed struct {
	kind  fixedKind
	known bool
	n     int64 // Of every kind but a string. True is 1.
	s     string
}

// The numbers stand in the order in which Java widens them.
type fixedKind uint8

const (
	notFixed fixedKind = iota
	fixedBoolean
	fixedByte
	fixedShort
	fixedChar
	fixedInt
	fixedLong
	fixedString
)

var fixedKinds = map[string]fixedKind{
	"boolean": fixedBoolean, "byte": fixedByte, "short": fixedShort, "char": fixedChar, "int": fixedInt, "long": fixedLong,
	"String": fixedString, "java.lang.String": fixedString,
}

// kindOf reads the type of a declared variable or parameter. Any other type, var
// and an array give none, and a name of such a type never has a fixed value.
func (s *source) kindOf(declared *sitter.Node) fixedKind {
	if declared.ChildByFieldName("dimensions") != nil {
		return notFixed
	}
	typ := declared.ChildByFieldName("type")
	if typ == nil {
		typ = declared.Parent().ChildByFieldName("type")
	}
	return fixedKinds[s.text(typ)]
}

func (c fixed) integral() bool { return c.known && c.kind >= fixedByte && c.kind <= fixedLong }

// either is what is known when one of two ways was taken.
func (c fixed) either(other fixed) fixed {
	switch {
	case c == other:
		return c
	case c.kind == other.kind:
		return fixed{kind: c.kind}
	}
	return fixed{}
}

// as is Java's conversion to a declared type or by a cast.
func (c fixed) as(kind fixedKind) fixed {
	unknown := fixed{kind: kind}
	if !c.known || kind == notFixed {
		return unknown
	}
	switch kind {
	case fixedBoolean, fixedString:
		if c.kind != kind {
			return unknown
		}
		return c
	}
	if !c.integral() {
		return unknown
	}
	return integer(kind, c.n)
}

// integer keeps the bits that the type has room for.
func integer(kind fixedKind, n int64) fixed {
	switch kind {
	case fixedByte:
		n = int64(int8(n))
	case fixedShort:
		n = int64(int16(n))
	case fixedChar:
		n = int64(uint16(n))
	case fixedInt:
		n = int64(int32(n))
	}
	return fixed{kind: kind, known: true, n: n}
}

func truth(b bool) fixed {
	c := fixed{kind: fixedBoolean, known: true}
	if b {
		c.n = 1
	}
	return c
}

func (c fixed) isTrue() bool  { return c == truth(true) }
func (c fixed) isFalse() bool { return c == truth(false) }

// constant gives the value of an expression that the language fixes: literals,
// names that hold a fixed value, and the operators of a constant expression on
// them. It changes nothing, so it can be asked anywhere. An expression with an
// effect, a call or a field has no fixed value.
func (f *flow) constant(n *sitter.Node) fixed {
	if n == nil || !f.spend(1) {
		return fixed{}
	}
	switch n.Kind() {
	case "identifier":
		if held := f.env[f.src.text(n)]; held != nil && held.fixed.known {
			return held.fixed
		}
	case "true", "false":
		return truth(n.Kind() == "true")
	case "decimal_integer_literal", "hex_integer_literal", "octal_integer_literal", "binary_integer_literal":
		return integerLiteral(f.src.text(n))
	case "character_literal":
		if text, ok := literalText(f.src.text(n)); ok && utf8.RuneCountInString(text) == 1 {
			unit, _ := utf8.DecodeRuneInString(text)
			return integer(fixedChar, int64(unit))
		}
	case "string_literal":
		if text, ok := literalText(f.src.text(n)); ok {
			return fixed{kind: fixedString, known: true, s: text}
		}
	case "parenthesized_expression":
		return f.constant(codeChildren(n)[0])
	case "cast_expression":
		return f.constant(n.ChildByFieldName("value")).as(fixedKinds[f.src.text(n.ChildByFieldName("type"))])
	case "unary_expression":
		return unary(f.src.text(n.ChildByFieldName("operator")), f.constant(n.ChildByFieldName("operand")))
	case "binary_expression":
		operator, left := f.src.text(n.ChildByFieldName("operator")), f.constant(n.ChildByFieldName("left"))
		// The right side does not run when the left one decides.
		if !left.known || operator == "&&" && left.isFalse() || operator == "||" && left.isTrue() {
			return left
		}
		return binary(operator, left, f.constant(n.ChildByFieldName("right")))
	case "ternary_expression":
		test := f.constant(n.ChildByFieldName("condition"))
		if !test.known {
			return test
		}
		chosen, other := f.constant(n.ChildByFieldName("consequence")), f.constant(n.ChildByFieldName("alternative"))
		if test.isFalse() {
			chosen, other = other, chosen
		}
		return conditional(chosen, other)
	}
	return fixed{}
}

// integerLiteral reads an int, or a long with its suffix. Only a decimal literal
// after a minus sign can be one too large, and it wraps to the number that is meant.
func integerLiteral(text string) fixed {
	kind, bits := fixedInt, 32
	if digits := strings.TrimRight(text, "lL"); digits != text {
		kind, bits, text = fixedLong, 64, digits
	}
	v, err := strconv.ParseUint(strings.ReplaceAll(text, "_", ""), 0, bits)
	if err != nil {
		return fixed{}
	}
	return integer(kind, int64(v))
}

var literalEscapes = map[byte]byte{'b': '\b', 't': '\t', 'n': '\n', 'f': '\f', 'r': '\r', 's': ' ', '"': '"', '\'': '\'', '\\': '\\'}

// literalText gives the characters of a string or character literal. It does not
// read a text block, a Unicode escape, which Java replaces before it sees the
// literal, or a character that takes two units of 16 bits.
func literalText(raw string) (string, bool) {
	if strings.HasPrefix(raw, `"""`) {
		return "", false
	}
	raw = raw[1 : len(raw)-1]
	var text strings.Builder
	for i := 0; i < len(raw); {
		if raw[i] != '\\' {
			r, size := utf8.DecodeRuneInString(raw[i:])
			if r > 0xFFFF {
				return "", false
			}
			text.WriteRune(r)
			i += size
			continue
		}
		i++
		// An octal escape has up to three digits and ends at \377.
		digits := 0
		for digits < 3 && i+digits < len(raw) && raw[i+digits] >= '0' && raw[i+digits] <= '7' && (digits < 2 || raw[i] <= '3') {
			digits++
		}
		if digits > 0 {
			v, _ := strconv.ParseUint(raw[i:i+digits], 8, 8)
			text.WriteRune(rune(v))
			i += digits
			continue
		}
		if i == len(raw) || literalEscapes[raw[i]] == 0 {
			return "", false
		}
		text.WriteByte(literalEscapes[raw[i]])
		i++
	}
	return text.String(), true
}

// conditional gives the arm that runs in the type that both arms have together, so
// it needs the other one too: a long there makes the result a long. A character
// beside a smaller number than long can stay one or become an int, and its text
// tells the two apart.
func conditional(chosen, other fixed) fixed {
	switch {
	case !chosen.known || !other.known:
		return fixed{}
	case chosen.kind == other.kind:
		return chosen
	case !chosen.integral() || !other.integral():
		return fixed{}
	}
	kind := max(chosen.kind, other.kind)
	if kind != fixedLong && (chosen.kind == fixedChar || other.kind == fixedChar) {
		return fixed{}
	}
	return chosen.as(kind)
}

func unary(operator string, v fixed) fixed {
	if operator == "!" && v.known && v.kind == fixedBoolean {
		return truth(!v.isTrue())
	}
	if !v.integral() {
		return fixed{}
	}
	kind := max(v.kind, fixedInt)
	switch operator {
	case "+":
		return integer(kind, v.n)
	case "-":
		return integer(kind, -v.n)
	case "~":
		return integer(kind, ^v.n)
	}
	return fixed{}
}

func binary(operator string, a, b fixed) fixed {
	switch {
	case !a.known || !b.known:
		return fixed{}
	case a.kind == fixedString || b.kind == fixedString:
		// A comparison asks whether two strings are one object, which no value tells.
		left, leftRead := a.text()
		right, rightRead := b.text()
		if operator == "+" && leftRead && rightRead {
			return fixed{kind: fixedString, known: true, s: left + right}
		}
		return fixed{}
	case a.kind == fixedBoolean && b.kind == fixedBoolean:
		return logical(operator, a.isTrue(), b.isTrue())
	case a.kind == fixedBoolean || b.kind == fixedBoolean:
		return fixed{}
	}
	return arithmetic(operator, a, b)
}

func logical(operator string, a, b bool) fixed {
	switch operator {
	case "&", "&&":
		return truth(a && b)
	case "|", "||":
		return truth(a || b)
	case "^", "!=":
		return truth(a != b)
	case "==":
		return truth(a == b)
	}
	return fixed{}
}

// arithmetic works with int, or with long when an operand is one. A result wraps.
func arithmetic(operator string, a, b fixed) fixed {
	kind := max(a.kind, b.kind, fixedInt)
	x, y := a.n, b.n
	switch operator {
	case "+":
		return integer(kind, x+y)
	case "-":
		return integer(kind, x-y)
	case "*":
		return integer(kind, x*y)
	case "/", "%":
		if y == 0 {
			return fixed{}
		}
		if operator == "/" {
			return integer(kind, x/y)
		}
		return integer(kind, x%y)
	case "&":
		return integer(kind, x&y)
	case "|":
		return integer(kind, x|y)
	case "^":
		return integer(kind, x^y)
	case "<<", ">>", ">>>":
		return shift(operator, a, y)
	case "<":
		return truth(x < y)
	case ">":
		return truth(x > y)
	case "<=":
		return truth(x <= y)
	case ">=":
		return truth(x >= y)
	case "==":
		return truth(x == y)
	case "!=":
		return truth(x != y)
	}
	return fixed{}
}

// The left operand alone gives the type of a shift, and the type says how many
// bits of the count are used.
func shift(operator string, a fixed, count int64) fixed {
	kind := max(a.kind, fixedInt)
	width := int64(32)
	if kind == fixedLong {
		width = 64
	}
	count &= width - 1
	switch {
	case operator == "<<":
		return integer(kind, a.n<<count)
	case operator == ">>":
		return integer(kind, a.n>>count)
	case kind == fixedLong:
		return integer(kind, int64(uint64(a.n)>>count))
	}
	return integer(kind, int64(uint32(a.n)>>count))
}

// text is Java's string conversion. Half of a surrogate pair is no text here.
func (c fixed) text() (string, bool) {
	switch c.kind {
	case fixedString:
		return c.s, true
	case fixedBoolean:
		return strconv.FormatBool(c.isTrue()), true
	case fixedChar:
		return string(rune(c.n)), utf8.ValidRune(rune(c.n))
	}
	return strconv.FormatInt(c.n, 10), true
}

// settle ends the state of the answer that a test cannot give.
func (f *flow) settle(test *sitter.Node, yes, no *flow) {
	if f.ended {
		return
	}
	switch answer := f.constant(test); {
	case answer.isTrue():
		no.ended = true
	case answer.isFalse():
		yes.ended = true
	default:
		return
	}
	f.noteSettled(test)
}

// noteSettled leaves a note where code is not walked because it cannot run. It is no
// limit of a record: the code that runs is read as before.
func (f *flow) noteSettled(test *sitter.Node) {
	f.gap("java_branch_not_walked", test, "Java test has a fixed answer in the source. The branch that cannot run is not walked.")
}

// forget drops what is known of every name that the parts of a loop assign. The
// one walk of the loop stands for all its rounds. Java changes a local variable in
// no other way: it has no address, and a lambda or an inner class can read it only
// when nothing assigns it again.
func (f *flow) forget(part *sitter.Node) {
	if part == nil || !f.spend(1) {
		return
	}
	name := ""
	switch part.Kind() {
	case "assignment_expression":
		name = f.variable(part.ChildByFieldName("left"))
	case "update_expression":
		name = f.variable(codeChildren(part)[0])
	}
	if held := f.env[name]; held != nil && held.fixed.known {
		v := *held
		v.fixed = fixed{kind: held.fixed.kind}
		f.env[name] = &v
	}
	for _, child := range codeChildren(part) {
		f.forget(child)
	}
}

// variable is the name that an assignment changes. Another target has none: it is
// a field or an element.
func (f *flow) variable(target *sitter.Node) string {
	for target.Kind() == "parenthesized_expression" {
		target = codeChildren(target)[0]
	}
	if target.Kind() != "identifier" {
		return ""
	}
	return f.src.text(target)
}

// entries says which groups the selector of a switch can enter directly, and
// whether a way leads past all of them. Java lets a value stand in one label only,
// so an equal label ends the search. Without one, the default arm and each label
// whose value is not known stay open.
func (f *flow) entries(selector *sitter.Node, groups []*sitter.Node) (direct []bool, past bool) {
	direct, past = make([]bool, len(groups)), true
	chosen := f.constant(selector)
	equal := -1
	for i, group := range groups {
		for _, label := range codeChildren(group) {
			if label.Kind() != "switch_label" {
				continue
			}
			if f.defaultLabel(label) {
				direct[i], past = true, false
			}
			for _, part := range codeChildren(label) {
				value := f.constant(part)
				if !chosen.known || !value.known {
					direct[i] = true
				} else if equal < 0 && chosen.equals(value) {
					equal = i
				}
			}
		}
	}
	closed := equal >= 0 && past
	if equal >= 0 {
		direct, past = make([]bool, len(groups)), false
		direct[equal] = true
	}
	if closed || slices.Contains(direct, false) {
		for selector.Kind() == "parenthesized_expression" {
			selector = codeChildren(selector)[0]
		}
		f.noteSettled(selector)
	}
	return direct, past
}

// equals compares a selector with a label, which can be of a narrower type.
func (c fixed) equals(label fixed) bool {
	return c.n == label.n && c.s == label.s && (c.kind == label.kind || c.integral() && label.integral())
}
