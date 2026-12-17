package pipeline

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The pipeline fills the mentions from the files of the walk, for every language.
func TestPipelineAddsFunctionMentions(t *testing.T) {
	root := t.TempDir()
	for name, text := range map[string]string{
		"shop/management/commands/export.py": "class Command(BaseCommand):\n    def handle(self, *args, **options):\n        open(options['path'])\n",
		"shop/views.py":                      "def run(request):\n    call_command('export', path=request.GET['p'])\n",
	} {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	inv, err := readInventory(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	location := analysis.Evidence{Span: analysis.Span{File: "shop/management/commands/export.py", StartLine: 2, EndLine: 3}}
	r := &analysis.AnalysisReport{Entries: []analysis.EntryPoint{analysis.NewFunctionEntry("e:1", "app", "Command.handle", location, nil, nil)}}
	addFunctionMentions(r, inv)
	m := r.Entries[0].Function.Mentions
	if len(m) != 1 || m[0].Span.File != "shop/views.py" || !strings.Contains(m[0].Text, "call_command('export'") {
		t.Errorf("mentions %+v", m)
	}
}
