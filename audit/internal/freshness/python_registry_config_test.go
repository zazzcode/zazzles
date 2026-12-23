package freshness

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPyprojectNamesNoIndex(t *testing.T) {
	for _, tc := range []struct {
		file, content string
		want          bool
	}{
		{"app/pyproject.toml", "[project]\nname = 'app'\n[tool.uv]\nindex-strategy = 'first-index'\nindex-url = 'https://pypi.org/simple'\n", true},
		{"app/pyproject.toml", "[tool.uv]\nextra-index-url = ['https://pypi.example.com/simple']\n", false},
		{"app/pyproject.toml", "[tool.uv.pip]\nindex-url = 'https://pypi.example.com/simple'\n", false},
		{"app/pyproject.toml", "[tool.pip-tools.compile]\nfind-links = ['https://example.com']\n", false},
		{"pyproject.toml", "[[tool.uv.index]]\nurl = 'https://pypi.example.com/simple'\n", false},
		{"pyproject.toml", "[[tool.poetry.source]]\nname = 'own'\n", false},
		{"app/pyproject.toml", "[tool", false},
	} {
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, "app"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, tc.file), []byte(tc.content), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := PyprojectNamesNoIndex(filepath.Join(root, "app")); got != tc.want {
			t.Errorf("%s %q: %v", tc.file, tc.content, got)
		}
	}
}
