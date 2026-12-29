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
