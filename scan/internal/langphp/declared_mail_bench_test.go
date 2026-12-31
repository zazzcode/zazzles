package langphp

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	php "github.com/tree-sitter/tree-sitter-php/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Measure selection with the same lowercased key the caller already has.
func benchmarkMailList(name string) int {
	destination, _ := analysispacks.PHPMailMethods.Get(name)
	switch destination {
	case analysispacks.PHPMailRecipient:
		return 1
	case analysispacks.PHPMailContent:
		return 2
	default:
		return 0
	}
}

func BenchmarkMailArgumentLookup(b *testing.B) {
	for _, tc := range []struct {
		key  string
		want int
	}{
		{"to", 1}, {"addbcc", 1}, {"html", 2}, {"context", 2}, {"other", 0},
	} {
		b.Run(tc.key, func(b *testing.B) {
			b.ReportAllocs()
			var answer int
			for b.Loop() {
				answer = benchmarkMailList(tc.key)
			}
			if answer != tc.want {
				b.Fatal(answer)
			}
		})
	}
}

// Keep parsing and lazy source preparation out of the measurement.
// Restore both lists to the same empty capacity before every call.
func BenchmarkMailArgumentCall(b *testing.B) {
	for _, tc := range []struct {
		name, method, params string
		recipients, content  int
		missing              bool
	}{
		{"recipient", "to", "$a", 1, 0, false},
		{"content", "html", "$a", 0, 1, false},
		{"recipientPair", "addBcc", "$a,$b", 2, 0, false},
		{"contentPair", "Context", "$a,$b", 0, 2, false},
		{"miss", "other", "$a", 0, 0, false},
		{"empty", "to", "", 0, 0, false},
		{"missing", "to", "$a", 0, 0, true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			parser, err := parse.OpenParser(php.LanguagePHP())
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(parser.Close)
			src := []byte("<?php $m->" + tc.method + "(" + tc.params + ");")
			tree := parser.Parse(src, nil)
			b.Cleanup(tree.Close)
			m := &phpModule{file: "mail.php", src: src, tree: tree}
			f := newPHPWitnessFlow(&phpSet{}, m)
			var n *sitter.Node
			phpWalk(tree.RootNode(), func(node *sitter.Node) {
				if node.Kind() == "member_call_expression" {
					n = node
				}
			})
			if n == nil || phpText(m, phpField(n, "name")) != tc.method {
				b.Fatal("call")
			}
			args := make([]phpValue, len(phpArgs(n)))
			if len(args) != strings.Count(tc.params, "$") {
				b.Fatal("values")
			}
			receiver := phpValue{binding: "mime_email", objectID: 1}
			mail := &phpMail{recipients: make([]phpMailOperand, 0, 2), content: make([]phpMailOperand, 0, 2)}
			state := f.set.accountState()
			if !tc.missing {
				state.mails[1] = mail
			}
			m.evidence("mail_operand", n)
			b.ReportAllocs()
			var v phpValue
			var ok bool
			for b.Loop() {
				mail.recipients = mail.recipients[:0]
				mail.content = mail.content[:0]
				v, ok = f.mailerCall(n, receiver, tc.method, args)
			}
			if !ok || v.objectID != 1 || len(mail.recipients) != tc.recipients || len(mail.content) != tc.content {
				b.Fatal("changed call")
			}
		})
	}
}
