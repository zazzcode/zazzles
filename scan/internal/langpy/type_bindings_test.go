package langpy

import "testing"

func TestPythonTypeBindings(t *testing.T) {
	for _, tc := range []struct {
		name, params, statement string
		binds                   bool
	}{
		{"alias", "", "    type card = str\n", true},
		{"generic alias", "", "    type card[T] = list[T]\n", true},
		{"function parameter", "[card]", "", true},
		{"bounded parameter", "[T, card: str]", "", true},
		{"variadic type", "[*card]", "", true},
		{"parameter specification", "[**card]", "", true},
		{"commented variadic", "[*  # parameter\n    card]", "", true},
		{"continued variadic", "[* \\\n    card]", "", true},
		{"alias variadic", "", "    type Label[*card] = tuple[*card]\n", false},
		{"type bound", "[T: card]", "", false},
		{"alias target", "", "    type Label = card\n", false},
		{"alias parameter", "", "    type Label[card] = list[card]\n", false},
		{"type argument", "", "    labels: list[card]\n", false},
		{"annotation", "", "    label: card\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := aroundFlask + aroundCard + "def publish" + tc.params + "():\n" + tc.statement + "    @app.get('/v0')\n    def v0():\n" + aroundPage
			want := "encoded"
			if tc.binds {
				want = "unknown"
			}
			r := checkEntries(t, source, "GET /v0 xss="+want)
			if tc.binds {
				checkEntries(t, source+"publish()\n", "GET /v0 xss=unknown")
			}
			uses := usesOf(r, "xss_candidate", "")
			if len(uses) != 1 || namesValue(uses[0], "card") != tc.binds {
				t.Errorf("expected gap for card = %t", tc.binds)
			}
		})
	}
}
