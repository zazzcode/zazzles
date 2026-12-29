package parse

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestPathMethodNames(t *testing.T) {
	for _, tc := range []struct{ text, want string }{
		{"path.resolve(base, part)", analysis.PathTransformResolve},
		{"other.resolve(base, part)", ""},
		{"path.resolveExtra(base, part)", ""},
	} {
		if got := TransformKind(analysis.Evidence{Kind: "path_call", Text: tc.text}); got != tc.want {
			t.Errorf("%s gave %q, want %q", tc.text, got, tc.want)
		}
	}
	const original = `\.\s*(?:relative|relpath|is_relative_to|relative_to)\s*\(`
	if got := relativeCall.String(); got != original {
		t.Errorf("relative method pattern %q, want %q", got, original)
	}
}

func TestPathRelativeMethodNames(t *testing.T) {
	for _, tc := range []struct {
		expr     string
		polarity GuardPolarity
		want     string
	}{
		{"p.is_relative_to(base)", GuardEnforcesWhenTrue, analysis.PathGuardRelative},
		{"p.is_relative_to(base)", guardRejectsWhenTrue, analysis.PathGuardInverted},
		{"p.relative_to(base)", GuardEnforcesWhenTrue, analysis.PathGuardUnclassified},
	} {
		file := relevantFile(t, tc.expr)
		call := NodeAt(file.Root, 0, len(tc.expr))
		if call == nil || call.Kind() != "call" {
			t.Fatalf("expected a call in %s", tc.expr)
		}
		got, _ := ClassifyPathGuardAST(call, file.Src, tc.polarity, []string{"p"}, nil, nil, nil, nil)
		if got != tc.want {
			t.Errorf("%s with polarity %v gave %q, want %q", tc.expr, tc.polarity, got, tc.want)
		}
	}
}
