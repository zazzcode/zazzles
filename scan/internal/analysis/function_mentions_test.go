package analysis

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestMaskComments(t *testing.T) {
	for _, tc := range []struct{ file, text, want string }{
		{"a.py", "run(x)  # only the operator calls this", "run(x)  "},
		{"a.py", "url = '#top'  # note", "url = '#top'  "},
		{"a.py", "n = total // 2", "n = total // 2"},
		{"a.js", "exec(cmd) // trusted\nnext()", "exec(cmd) \nnext()"},
		{"a.ts", "a(/* safe */ b)", "a(         b)"},
		{"a.js", "const u = 'http://x' // c", "const u = 'http://x' "},
		{"a.js", "const s = `a\n// not a comment\n`", "const s = `a\n// not a comment\n`"},
		{"a.php", "#[AsCommand(name: 'app:export')]\n# operator only\nexec($p); // ok", "#[AsCommand(name: 'app:export')]\n\nexec($p); "},
		{"a.php", "/* the\n operator */ exec($p);", "\n            exec($p);"},
		{"serverless.yml", "handler: jobs.export # cron only\ncolor: a#b", "handler: jobs.export \ncolor: a#b"},
		{"a.js", "no comment", "no comment"},
	} {
		got := MaskComments(tc.file, tc.text)
		if squeeze(got) != squeeze(tc.want) || len(got) != len(tc.text) || strings.Count(got, "\n") != strings.Count(tc.text, "\n") {
			t.Errorf("%s %q: %q, want %q", tc.file, tc.text, got, tc.want)
		}
	}
}

// squeeze drops the blanks, which keep the places of the masked bytes.
func squeeze(text string) string {
	var lines []string
	for line := range strings.SplitSeq(text, "\n") {
		lines = append(lines, strings.Join(strings.Fields(line), " "))
	}
	return strings.Join(lines, "\n")
}

// A command that the project starts by its name, with a value of the request, shows up
// beside the command, whatever the language. The search is bounded and leaves out the
// function itself, lines that are already listed, comments and other languages.
func TestFunctionMentions(t *testing.T) {
	files := map[string]string{
		"shop/management/commands/export.py":     "class Command(BaseCommand):\n    def handle(self, *args, **options):\n        open(options['path'])\n",
		"shop/views.py":                          "def run(request):\n    # call_command('export') in a comment\n    call_command('export', path=request.GET['p'])\n",
		"shop/tasks.py":                          "@app.task\ndef resize(name):\n    os.system('convert ' + name)\n\ndef later():\n    resize.delay(name)\n",
		"shop/api.py":                            "def upload(request):\n    resize.apply_async([request.GET['x']])\n",
		"web/app.js":                             "export function resize() {}\n",
		"app/Console/Commands/ExportCommand.php": "<?php\nclass ExportCommand extends Command {\n  public function handle() { exec($this->option('path')); }\n}\n",
		"app/Http/Controllers/A.php":             "<?php\nArtisan::call('export', ['--path' => $r->input('p')]);\n$x = 'exported';\n",
		"serverless.yml":                         "functions:\n  resize:\n    handler: shop/tasks.resize\n",
		"other/tasks2.py":                        "def resize(name):\n    pass\n",
	}
	var paths []string
	for p := range files {
		paths = append(paths, p)
	}
	slices.Sort(paths)
	reads := 0
	read := func(p string) ([]byte, error) {
		reads++
		if text, ok := files[p]; ok {
			return []byte(text), nil
		}
		return nil, errors.New("missing")
	}
	at := func(file string, from, to int) Evidence {
		return Evidence{Text: "x", Span: Span{File: file, StartLine: from, EndLine: to}}
	}
	entries := []EntryPoint{
		NewFunctionEntry("e:1", "app", "Command.handle", at("shop/management/commands/export.py", 2, 3), nil, nil),
		// other/tasks2.py declares another resize in the same form: no mention.
		NewFunctionEntry("e:2", "app", "resize", Evidence{Text: "def resize(name):\n    os.system('convert ' + name)", Span: Span{File: "shop/tasks.py", StartLine: 2, EndLine: 3}}, nil, []Evidence{at("shop/tasks.py", 6, 6)}),
		NewFunctionEntry("e:3", "app", `App\Console\Commands\ExportCommand::handle`, at("app/Console/Commands/ExportCommand.php", 3, 3), nil, nil),
		{ID: "e:4", Kind: "http"},
	}
	AddFunctionMentions(entries, paths, read)
	lines := func(e EntryPoint) []string {
		var out []string
		for _, m := range e.Function.Mentions {
			out = append(out, m.Span.File+":"+strings.TrimSpace(m.Text))
			if m.Kind != FunctionMentionKind || len(m.SHA256) != 64 || m.Span.StartLine != m.Span.EndLine || files[m.Span.File][m.Span.StartByte:m.Span.EndByte] != m.Text {
				t.Errorf("mention %+v", m)
			}
		}
		return out
	}
	for i, want := range [][]string{
		{"shop/views.py:call_command('export', path=request.GET['p'])"},
		{"serverless.yml:resize:", "serverless.yml:handler: shop/tasks.resize", "shop/api.py:resize.apply_async([request.GET['x']])"},
		{"app/Http/Controllers/A.php:Artisan::call('export', ['--path' => $r->input('p')]);"},
	} {
		if got := lines(entries[i]); !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", entries[i].Function.Name, got, want)
		}
	}
	if err := validateEntryEvidence(entries[1].Function.Mentions); err != nil {
		t.Error(err)
	}
	if reads != len(paths) {
		t.Errorf("%d reads for %d files", reads, len(paths))
	}
	reads = 0
	AddFunctionMentions([]EntryPoint{{ID: "e:4", Kind: "http"}}, paths, read)
	if reads != 0 {
		t.Error("a scan without a function entry reads the files again")
	}
	many := make([]string, 0, 20)
	for range 20 {
		many = append(many, strings.Repeat("y", 500)+" resize()")
	}
	files["shop/many.py"] = strings.Join(many, "\n")
	paths = append(paths, "shop/many.py")
	e := []EntryPoint{NewFunctionEntry("e:2", "app", "resize", at("shop/tasks.py", 1, 3), nil, nil)}
	AddFunctionMentions(e, paths, read)
	if n := len(e[0].Function.Mentions); n != maxFunctionLines {
		t.Errorf("%d mentions", n)
	}
	for _, m := range e[0].Function.Mentions {
		if len(m.Text) > maxMentionBytes {
			t.Errorf("a mention of %d bytes", len(m.Text))
		}
	}
}

// TestFindFullNames is step 06's lookup of a full name in a file that is no program: the
// whole token must equal the name; an equal word inside another name, or no full name,
// finds nothing; a program is left to its reader.
func TestFindFullNames(t *testing.T) {
	files := map[string]string{
		"settings.yaml": "middleware:\n  - accounts.middleware.Trace\n  - accounts.middleware.TraceAll\n  - Trace\n# accounts.middleware.Trace in a comment\n",
		"config.json":   `{"pipe": ["App\\Http\\Guard", "\\App\\Http\\Guard::handle"], "other": "xApp\\Http\\Guard"}` + "\n",
		"notes.txt":     "Uses accounts.middleware.Trace.\n",
		"app.py":        "MIDDLEWARE = ['accounts.middleware.Trace']\n",
	}
	paths := []string{"settings.yaml", "config.json", "notes.txt", "app.py"}
	names := []string{"accounts.middleware.Trace", `App\Http\Guard`, `App\Http\Guard::handle`}
	got := FindFullNames(names, paths, func(p string) ([]byte, error) { return []byte(files[p]), nil })
	var lines []string
	for _, l := range got {
		lines = append(lines, l.Name+" "+l.Line.File+":"+strconv.Itoa(l.Line.StartLine))
	}
	want := []string{"accounts.middleware.Trace settings.yaml:2", `App\Http\Guard config.json:1`, `App\Http\Guard::handle config.json:1`, "accounts.middleware.Trace notes.txt:1"}
	if !slices.Equal(lines, want) {
		t.Fatalf("got  %q\nwant %q", lines, want)
	}
	if got := FindFullNames(nil, paths, func(string) ([]byte, error) { t.Fatal("read with no names"); return nil, nil }); got != nil {
		t.Fatalf("no names: %v", got)
	}
}
