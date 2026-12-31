package langphp

import (
	"reflect"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Examples name both destinations independently of the registered keys.
// Each method also runs with its lower and upper case spelling.
var mailExamples = []struct{ method, list string }{
	{"To", "recipient"}, {"addTo", "recipient"}, {"Cc", "recipient"},
	{"addCc", "recipient"}, {"Bcc", "recipient"}, {"addBcc", "recipient"},
	{"Html", "content"}, {"Text", "content"}, {"Subject", "content"}, {"Context", "content"},
	{"ToString", ""}, {"addBccs", ""}, {"plainText", ""}, {"setSubject", ""}, {"Send", ""},
}

func argumentCalls(t *testing.T, source string) (*phpFlow, []*sitter.Node, []phpValue) {
	t.Helper()
	s, m, _, fn, args := phpWitnessHarness(t, "function f($a,$b){"+source+"}")
	var calls []*sitter.Node
	phpWalk(fn.fn, func(n *sitter.Node) {
		if n.Kind() == "member_call_expression" {
			calls = append(calls, n)
		}
	})
	if len(calls) == 0 || len(args) != 2 || depKey(args[0].deps[0]) == depKey(args[1].deps[0]) {
		t.Fatal("missing call or distinct values")
	}
	return newPHPWitnessFlow(s, m), calls, args
}

func TestMailArguments(t *testing.T) {
	for _, ex := range mailExamples {
		for _, name := range []string{strings.ToLower(ex.method), ex.method, strings.ToUpper(ex.method)} {
			t.Run(name, func(t *testing.T) {
				f, calls, args := argumentCalls(t, "$mail->"+name+"($a,$b);")
				n := calls[0]
				nodes := phpArgs(n)
				if len(nodes) != 2 || phpText(f.module, nodes[0]) != "$a" || phpText(f.module, nodes[1]) != "$b" {
					t.Fatal("wrong nodes")
				}
				receiver := phpValue{binding: "mime_email", objectID: 4, class: "Local", unknown: true}
				prior := phpMailOperand{method: "earlier", value: phpValue{objectID: 31}}
				for i, size := range []string{"empty", "one", "two"} {
					t.Run(size, func(t *testing.T) {
						mail := &phpMail{recipients: []phpMailOperand{prior}, content: []phpMailOperand{prior}}
						f.set.accountState().mails[4] = mail
						f.module.commentsReady = false
						inputs := make([]phpValue, i)
						for j, arg := range args[:i] {
							inputs[j] = arg
							inputs[j].deps = append([]phpDep(nil), arg.deps...)
						}
						got, ok := f.mailerCall(n, receiver, name, inputs)
						if !ok || !reflect.DeepEqual(got, receiver) || f.module.commentsReady != (i > 0) {
							t.Fatal("changed receiver, handling or evidence work")
						}
						want := &phpMail{recipients: []phpMailOperand{prior}, content: []phpMailOperand{prior}}
						for j, v := range args[:i] {
							op := phpMailOperand{method: name, value: v, at: f.module.evidence("mail_operand", nodes[j])}
							switch ex.list {
							case "recipient":
								want.recipients = append(want.recipients, op)
							case "content":
								want.content = append(want.content, op)
							}
						}
						if !reflect.DeepEqual(mail, want) || len(f.set.account.sends) != 0 {
							t.Errorf("%s with %d values changed an operand or sent mail", name, i)
						}
					})
				}
			})
		}
	}
}

// More values than argument nodes use the call for the missing positions.
// The bound object, even through an alias, owns both lists.
func TestMailArgumentOrder(t *testing.T) {
	f, n, args := argumentCalls(t, "$mail->aDdCc($a);$alias->text();$alias->tO($a,$b);")
	receiver := phpValue{binding: "mime_email", objectID: 7}
	alias := receiver
	alias.class = "AnotherName"
	state := f.set.accountState()
	state.mails[7], state.mails[8] = &phpMail{}, &phpMail{}
	args[1].fields = map[string]phpValue{"item": {objectID: 22}}
	checks := []struct {
		name   string
		v      phpValue
		values []phpValue
	}{
		{"aDdCc", receiver, args}, {"text", alias, args}, {"tO", alias, args[:1]},
	}
	for i, c := range checks {
		got, ok := f.mailerCall(n[i], c.v, c.name, c.values)
		if !ok || !reflect.DeepEqual(got, c.v) {
			t.Fatal("wrong alias", i)
		}
	}
	at := func(node *sitter.Node) analysis.Evidence { return f.module.evidence("mail_operand", node) }
	want := phpMail{
		recipients: []phpMailOperand{
			{"aDdCc", args[0], at(phpArgs(n[0])[0])}, {"aDdCc", args[1], at(n[0])}, {"tO", args[0], at(phpArgs(n[2])[0])},
		},
		content: []phpMailOperand{{"text", args[0], at(n[1])}, {"text", args[1], at(n[1])}},
	}
	if !reflect.DeepEqual(*state.mails[7], want) || !reflect.DeepEqual(*state.mails[8], phpMail{}) {
		t.Error("changed argument choice, order, fallback span or target object")
	}
}

func TestMailArgumentDispatch(t *testing.T) {
	f, n, args := argumentCalls(t, "$m->send($other);$m->getConnection();$m->aDdBcC($a,$b);")
	v := phpValue{binding: "mime_email", class: mailerInterfaceClass, objectID: 5}
	f.set.account = nil
	got, ok := f.mailerCall(n[2], v, "aDdBcC", args)
	if !ok || !reflect.DeepEqual(got, v) || f.set.account == nil || len(f.set.account.mails) != 0 {
		t.Fatal("missing state should consume the call without inventing a message")
	}
	other := phpValue{binding: "mime_email", objectID: 6}
	state := f.set.accountState()
	state.mails[5], state.mails[6] = &phpMail{}, &phpMail{}
	plain := phpValue{class: mimeEmailClass, objectID: 5}
	if got, ok := f.mailerCall(n[2], plain, "aDdBcC", args); ok || !reflect.DeepEqual(got, phpValue{}) {
		t.Fatal("a class and ID alone cannot bind the receiver")
	}
	f.env["m"], f.env["other"] = v, other
	f.env["a"], f.env["b"] = args[0], args[1]
	for _, call := range n {
		got := f.call(call)
		if got.binding != v.binding || got.objectID != 5 || got.class != v.class {
			t.Fatal("lost message at", phpText(f.module, call))
		}
	}
	rec := state.mails[5].recipients
	if len(state.sends) != 0 || !reflect.DeepEqual(*state.mails[6], phpMail{}) ||
		len(rec) != 2 || len(state.mails[5].content) != 0 {
		t.Fatal("wrong dispatch")
	}
	for i, r := range rec {
		if r.method != "aDdBcC" || len(r.value.deps) != 1 ||
			depKey(r.value.deps[0]) != depKey(args[i].deps[0]) || r.at.Text != []string{"$a", "$b"}[i] {
			t.Error("wrong argument", i)
		}
	}
}

func TestMailArgumentSend(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input bool
		pos   int
	}{
		{"first", false, 0}, {"firstWithInput", true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, n, args := argumentCalls(t, `$m->To($fixed,$a,$b);
    $copy->Context($intro,$body,$tail);
    $transport->send($m);
    $copy->addCc($extra);
    $m->subject($title);
    $transport->send($copy);`)
			f.entry.Name = "job"
			v := phpValue{binding: "mime_email", objectID: 1}
			state := f.set.accountState()
			state.mails[1] = &phpMail{}
			to := []phpValue{{}, {}, {}}
			if tc.input {
				to[1], to[2] = args[0], args[1]
			}
			a, b := args[0].deps[0].dep.Source, args[1].deps[0].dep.Source
			body := []phpValue{
				{},
				{fields: map[string]phpValue{"part": {secret: &phpSecret{source: a, bits: 24}}}},
				{secret: &phpSecret{source: b, bits: 32}},
			}
			send := phpValue{class: transportInterface}
			call := func(i int, receiver phpValue, values ...phpValue) {
				t.Helper()
				method := phpText(f.module, phpField(n[i], "name"))
				if _, ok := f.mailerCall(n[i], receiver, method, values); !ok {
					t.Fatal("not handled", method)
				}
			}
			call(0, v, to...)
			alias := v
			alias.class = "Alias"
			call(1, alias, body...)
			call(2, send, v)
			call(3, alias, args[1])
			call(4, v, body[2])
			call(5, send, alias)
			if len(state.sends) != 2 || len(f.report.Uses) != 2 {
				t.Fatal("want two sends and two observations")
			}
			for i, s := range state.sends {
				if s.entry != "job" || s.contract != "api.symfony-mailer-v1" || len(s.recipients) != 3+i || len(s.content) != 3+i {
					t.Fatal("send snapshot changed", i)
				}
				rec := f.module.evidence("mail_operand", phpArgs(n[0])[tc.pos])
				if !tc.input && i == 1 {
					rec = f.module.evidence("mail_operand", phpArgs(n[3])[0])
				}
				content := f.module.evidence("mail_operand", phpArgs(n[1])[1])
				u := f.report.Uses[i]
				sink := f.module.evidence(analysis.RecoveryDeliveryKind, n[2+3*i])
				if u.Recovery == nil || !reflect.DeepEqual(u.Recovery.Recipient, rec) ||
					!reflect.DeepEqual(u.Recovery.Content, content) ||
					!reflect.DeepEqual(u.Recovery.SecretSource, a) ||
					!reflect.DeepEqual(u.Sink, sink) || !reflect.DeepEqual(s.at, sink) {
					t.Error("changed source or operand evidence", i)
				}
			}
		})
	}
}
