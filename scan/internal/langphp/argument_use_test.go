package langphp

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func TestArgumentUseContainment(t *testing.T) {
	const file = "app.php"
	const source = `<?php
function keep($x) { return $x; }
function configure($bus, $options) {
    $bus->attach(handler: fn($x) => $x, backup: [keep(...)], label: 'ready');
    $bus->attach(...$options);
}
`
	spanAt := func(start int, text string) analysis.Span {
		line := 1 + strings.Count(source[:start], "\n")
		return analysis.Span{File: file, StartLine: line, EndLine: line, StartByte: start, EndByte: start + len(text)}
	}
	span := func(text string) analysis.Span {
		return spanAt(strings.LastIndex(source, text), text)
	}
	const receiver = "$bus"
	binding := spanAt(strings.Index(source, receiver), receiver)
	got := valueUsesOf(t, map[string]string{file: source})
	if len(got.Uses) != 2 || len(got.Values) != 1 {
		t.Fatalf("expected two held uses and one unresolved argument, got %+v", got)
	}
	call := span("$bus->attach(handler: fn($x) => $x, backup: [keep(...)], label: 'ready')")
	for i, want := range []analysis.Span{span("keep(...)"), span("fn($x) => $x")} {
		use := got.Uses[i]
		if use.Value != want || use.Line != call || use.HandedTo != parse.HandedCall || len(use.Limits) != 0 ||
			use.Receiver != receiver || use.ReceiverAt == nil || *use.ReceiverAt != binding {
			t.Errorf("held argument %d: %+v, binding %+v, want span %+v and binding %+v", i, use, use.ReceiverAt, want, binding)
		}
	}
	value := got.Values[0]
	if value.Kind != parse.CallValueUnresolved || value.Value != span("...$options") || value.Line != span("$bus->attach(...$options)") ||
		value.Receiver != receiver || value.ReceiverAt == nil || *value.ReceiverAt != binding || value.Object != nil {
		t.Errorf("unresolved argument: %+v, binding %+v", value, value.ReceiverAt)
	}
}
