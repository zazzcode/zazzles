package python

import "testing"

// The settings of uv and of pip-tools can name the index of private packages.
func TestPublicIndexOnly(t *testing.T) {
	for _, tc := range []struct {
		text string
		want bool
	}{
		{"[project]\nname = \"app\"\n", true},
		{"[tool.uv.pip]\nindex-url = \"https://python.example.com/simple\"\n", false},
		{"[tool.pip-tools]\nindex-url = \"https://python.example.com/simple\"\n", false},
		{"[tool.pip-tools]\nindex_url = \"https://python.example.com/simple\"\n", false},
		{"[tool.pip-tools]\nindex-url = \"https://pypi.org/simple\"\ngenerate-hashes = true\n", true},
		{"[tool.pip-tools.compile]\nextra-index-url = [\"https://python.example.com/simple\"]\n", false},
		{"[tool.pip-tools.sync]\nfind-links = [\"wheels\"]\n", false},
		{"[tool.pip-tools]\npip-args = \"--index-url https://python.example.com/simple\"\n", false},
		{"[tool.pip-tools]\nindex-url = 1\n", false},
		{"[tool.pip-tools", false},
	} {
		if got := PublicIndexOnly([]byte(tc.text)); got != tc.want {
			t.Errorf("%q: %v, want %v", tc.text, got, tc.want)
		}
	}
}
