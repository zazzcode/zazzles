package langjs

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func TestArgumentUseContainment(t *testing.T) {
	for _, tc := range []struct {
		name, ext, arrow, wrapped, unknown string
	}{
		{"JS", ".js", "x => x", "[x => x]", "absent"},
		{"TS", ".ts", "(x: number) => x", "((x: number) => x) as Handler", "other as unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The first arguments occupy identical byte ranges in different files.
			const binding = "bus = make()"
			const header = "const " + binding + ";\n"
			const prefix = header + "bus.use("
			held, other := "held"+tc.ext, "other"+tc.ext
			call := prefix + tc.arrow + ", " + tc.wrapped + ", 42)"
			unknownCall := "bus.use(" + tc.unknown + ", y => y, 42)"
			unresolved := header + unknownCall
			uses := valueUsesOf(t, map[string]string{held: call, other: unresolved})
			span := func(file string, line, start int, text string) analysis.Span {
				return analysis.Span{File: file, StartLine: line, EndLine: line, StartByte: start, EndByte: start + len(text)}
			}
			if len(uses.Uses) != 3 {
				t.Fatalf("uses: %+v, want three", uses.Uses)
			}
			for i, want := range []analysis.Span{
				span(held, 2, len(prefix), tc.arrow),
				span(held, 2, strings.LastIndex(call, tc.arrow), tc.arrow),
				span(other, 2, strings.Index(unresolved, "y => y"), "y => y"),
			} {
				use := uses.Uses[i]
				receiver := span(want.File, 1, len("const "), binding)
				if use.Value != want || use.HandedTo != parse.HandedCall || use.ReceiverAt == nil || *use.ReceiverAt != receiver || use.Receiver != "bus" {
					t.Errorf("use %d: %+v, want value %v and receiver %v", i, use, want, receiver)
				}
			}
			receiver := span(other, 1, len("const "), binding)
			if len(uses.Values) != 1 {
				t.Fatalf("values: %+v, want only the unresolved argument", uses.Values)
			}
			value := uses.Values[0]
			if value.Kind != parse.CallValueUnresolved || value.Value != span(other, 2, len(prefix), tc.unknown) ||
				value.Line != span(other, 2, len(header), unknownCall) || value.Receiver != "bus" ||
				value.ReceiverAt == nil || *value.ReceiverAt != receiver {
				t.Errorf("unexpected unresolved value: %+v", value)
			}
		})
	}
}
