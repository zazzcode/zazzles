package langjava

import (
	"fmt"
	"strings"
)

// A genWriter writes Java and keeps the place of each call.
type genWriter struct {
	strings.Builder
	starts  map[int]int // From a place to the ID of its call.
	witness string      // The name that it has in this method.
}

func (w *genWriter) all(format string, parts ...*genNode) {
	for i, text := range strings.Split(format, "$") {
		w.WriteString(text)
		if i < len(parts) {
			w.node(parts[i])
		}
	}
}

func (w *genWriter) mark(n *genNode) {
	w.starts[w.Len()] = n.id
	if n.flag {
		w.all(`port.mark("SELECT * FROM t WHERE x = " + $`, n.parts[0])
	} else {
		w.all(`port.mark("SELECT * FROM t WHERE x = ?", $`, n.parts[0])
	}
	for _, p := range n.parts[1:] {
		w.all(", $", p)
	}
	w.WriteString(", " + w.witness + ")")
}

func (w *genWriter) node(n *genNode) {
	jump := n.kind == "break" || n.kind == "continue"
	if n.label != "" && !jump {
		w.WriteString(n.label + ": ")
	}
	switch n.kind {
	case "name":
		w.WriteString(n.name)
	case "literal":
		w.WriteString(`"z"`)
	case "+":
		w.all("($ + $)", n.parts...)
	case "?":
		w.all("($ ? $ : $)", n.parts...)
	case "=":
		w.all("($ = $)", n.parts...)
	case "= null":
		w.all("($ = $) != null", n.parts...)
	case "trim":
		w.all("($).trim()", n.parts...)
	case "&&", "||":
		w.all("($ "+n.kind+" $)", n.parts...)
	case "!":
		w.all("!($)", n.parts...)
	case "instanceof":
		w.all("$ instanceof String "+n.name, n.parts...)
	case "test":
		w.WriteString("port.test()")
	case "invoke":
		w.starts[w.Len()] = n.id
		w.all(n.name+"($, $, "+w.witness, n.parts...)
		if n.count != nil {
			w.all(", $", n.count)
		}
		w.WriteString(")")
	case "drop value":
		w.all("$; ", n.parts...)
	case "assert":
		w.all("assert $", n.parts[0])
		if len(n.parts) > 1 {
			w.all(" : $", n.parts[1])
		}
		w.WriteString("; ")
	case "set compare":
		w.all("("+genNumbers[n.slot]+" = $) "+n.name+" $", n.parts...)
	case "use":
		w.all("port.use($ ? ", n.parts[0])
		w.mark(n.parts[1])
		w.WriteString(" : null)")
	case "updates":
		for i, p := range n.parts {
			w.WriteString(map[bool]string{true: ", "}[i > 0])
			w.node(p)
		}
	case "mark":
		w.mark(n)
		w.WriteString("; ")
	case "integer":
		w.WriteString(n.name)
	case "number":
		w.WriteString(genNumbers[n.slot])
	case "unknown number":
		w.WriteString("port.number()")
	case "compute":
		w.all("($ "+n.name+" $)", n.parts...)
	case "compare":
		w.all("$ "+n.name+" $", n.parts...)
	case "declare number":
		w.all("int "+genNumbers[n.slot]+" = $; ", n.parts...)
	case "change":
		if n.sign != "" {
			w.WriteString("port.use(" + n.sign + genNumbers[n.slot] + n.name + "); ")
			break
		}
		w.WriteString(genNumbers[n.slot])
		w.all(" "+n.name+strings.Repeat(" $", len(n.parts))+"; ", n.parts...)
	case "declare":
		w.all("String "+n.name+" = $; ", n.parts...)
	case "assign":
		if n.flag {
			w.all("$ += $; ", n.parts...)
		} else {
			w.all("$ = $; ", n.parts...)
		}
	case "drop":
		// The conditional expression is itself dropped, as an operand of a test.
		w.all("if ($ == null) { } ", n.parts...)
	case "block":
		w.WriteString("{ ")
		for _, p := range n.parts {
			w.node(p)
		}
		w.WriteString("} ")
	case "if":
		w.all("if ($) $", n.parts[0], n.parts[1])
		if n.parts[2] != nil {
			w.all("else $", n.parts[2])
		}
	case "while":
		w.all("while ($) $", n.parts[1], n.parts[0])
	case "do":
		w.all("do $while ($); ", n.parts[0], n.parts[1])
	case "each":
		w.all("for (String "+n.name+" : new String[]{$, $}) $", n.parts[2].parts[0], n.parts[2].parts[1], n.parts[0])
	case "for":
		w.WriteString("for (")
		if n.parts[2] != nil {
			w.node(n.parts[2])
		} else {
			w.WriteString("; ")
		}
		w.all("$; ", n.parts[1])
		if n.parts[3] != nil {
			w.node(n.parts[3])
		}
		w.all(") $", n.parts[0])
	case "empty":
		w.WriteString("; ")
	case "try":
		w.all("try $", n.parts[0])
		if n.parts[1] != nil {
			w.all("catch (Exception e) $", n.parts[1])
		}
		if n.parts[2] != nil {
			w.all("finally $", n.parts[2])
		}
	case "switch":
		if n.selector != nil {
			w.all("switch ($ & 3) { ", n.selector)
		} else {
			w.WriteString("switch (port.pick()) { ")
		}
		for i, group := range n.parts {
			label := fmt.Sprintf("case %d", i)
			if group.flag {
				label = group.name
			}
			w.WriteString(label + map[bool]string{true: " -> ", false: ": "}[n.flag])
			for _, p := range group.parts {
				w.node(p)
			}
		}
		w.WriteString("} ")
	case "return":
		if len(n.parts) == 1 {
			w.all("return $; ", n.parts...)
		} else {
			w.WriteString("return; ")
		}
	case "yield":
		w.all("yield $; ", n.parts...)
	case "throw":
		w.WriteString("throw new Error(); ")
	default:
		w.WriteString(strings.TrimSpace(n.kind+" "+n.label) + "; ")
	}
}

func genSource(methods []*genMethod) (string, map[int]int) {
	w := &genWriter{starts: map[int]int{}}
	w.WriteString(httpImports + "@RestController class C {\n private String " + strings.Join(genNames, ", ") + ";\n")
	for _, m := range methods {
		counter := ""
		if m.recursive {
			counter = ", int " + genNumbers[genCounter]
		}
		w.witness = "w"
		if m.name == "" {
			w.witness = "c"
			w.WriteString(` @GetMapping("/a") public void show(@RequestParam("a") String a, @RequestParam("b") String b, @RequestParam("c") String c) `)
		} else if m.overridable {
			w.WriteString(" String " + m.name + "(String x, String y, String w" + counter + ") ")
		} else {
			w.WriteString(" private String " + m.name + "(String x, String y, String w" + counter + ") ")
		}
		w.node(m.body)
		w.WriteString("\n")
	}
	w.WriteString("}")
	return w.String(), w.starts
}
