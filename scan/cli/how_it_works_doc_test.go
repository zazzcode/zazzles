package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

// howItWorksPages explain how Code Scan finds entries. Each of their examples
// is scanned here, so a page cannot promise what the scanner does not do.
var howItWorksPages = []string{
	"../../docs/scan/how-it-works.md",
	"../../docs/scan/how-it-works/entries.md",
	"../../docs/scan/how-it-works/other-entries.md",
	"../../docs/scan/how-it-works/following-values.md",
}

// command is the record of the weakness that most examples share.
const command = "command_execution_candidate"

// howItWorksWant is what the report shows for each example of the pages: the
// record at its dangerous call and the gaps that mark code around it that was
// not read (analysis.AroundHandler). The key is the section and the entry that
// the first comment line of the example names.
var howItWorksWant = map[string]struct {
	record string
	gaps   []string
}{
	"One finding from start to end: GET /files":                     {command, nil},
	"The function that nobody calls: function resize (worker.js:4)": {command, []string{"function_origin_unread"}},
	"Express: GET /v1/files":                                        {command, nil},
	"Next.js: GET /api/files":                                       {command, nil},
	"Fastify: GET /files":                                           {command, nil},
	"Hapi: GET /files":                                              {command, nil},
	"Koa: GET /v1/files":                                            {command, []string{"framework_unknown"}},
	"Hono: GET /files":                                              {command, []string{"framework_unknown"}},
	"Restify: GET /files":                                           {command, []string{"framework_unknown"}},
	"NestJS: GET /files/list":                                       {command, []string{"framework_unknown"}},
	"Flask: GET /v1/files":                                          {command, nil},
	"FastAPI: GET /files":                                           {command, nil},
	"Django: ALL /files/":                                           {command, []string{"framework_unknown"}},
	"Symfony: GET /files":                                           {command, nil},
	"Laravel: GET /files":                                           {command, []string{"framework_unknown"}},
	"Slim: GET /files":                                              {command, []string{"framework_unknown"}},
	"A framework that nobody knows: GET /files":                     {command, []string{"framework_unknown"}},
	"GraphQL: function Query.files (schema.py:7)":                   {command, []string{"function_origin_unread"}},
	"GraphQL: Query.files":                                          {command, nil},
	"gRPC: function Files.List (service.py:5)":                      {command, []string{"function_origin_unread"}},
	"gRPC: files.Files/List":                                        {command, nil},
	"Messages and jobs: function ResizeHandler::__invoke (src/ResizeHandler.php:6)": {command, []string{"function_origin_unread"}},
	"Messages and jobs: function resize (tasks.py:6)":                               {command, []string{"function_origin_unread"}},
	"Tools for AI models: function files (tools.py:6)":                              {command, []string{"function_origin_unread"}},
	"Tools for AI models: function files (tools.js:6)":                              {command, []string{"function_origin_unread"}},
	"Operations known by their name: GET /fetch":                                    {"ssrf_candidate", []string{"operation_from_name"}},
	"Operations known by their name: GET /fetch (PHP)":                              {"ssrf_candidate", []string{"framework_unknown", "operation_from_name"}},
}

// pageExample is one example of a page: the files of one small application.
type pageExample struct {
	key   string // section and entry, as in howItWorksWant
	entry string
	files map[string]string
}

// exampleLabel is the first comment line of a block: its file, and after a
// colon the entry of a new example. A block that names only a file belongs to
// the example before it, such as a views.py beside urls.py.
var exampleLabel = regexp.MustCompile(`^(?://|#) (\S+\.\w+)(?:: (.+))?$`)

// howItWorksExamples reads the examples of one page. Blocks of shell or plain
// text are no example. JSON has no comments, so its label line is not written.
func howItWorksExamples(t *testing.T, page string) []pageExample {
	t.Helper()
	data, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	var out []pageExample
	var section, lang string
	var block []string
	inBlock := false
	for line := range strings.SplitSeq(string(data), "\n") {
		switch {
		case !inBlock && strings.HasPrefix(line, "```"):
			inBlock, lang, block = true, strings.TrimPrefix(line, "```"), nil
		case inBlock && line == "```":
			inBlock = false
			if slices.Contains([]string{"text", "sh", "bash", "console"}, lang) {
				continue
			}
			out = addBlock(t, out, section, lang, block)
		case inBlock:
			block = append(block, line)
		case strings.HasPrefix(line, "## ") || strings.HasPrefix(line, "### "):
			section = strings.TrimLeft(line, "# ")
		}
	}
	return out
}

func addBlock(t *testing.T, out []pageExample, section, lang string, block []string) []pageExample {
	t.Helper()
	at := slices.IndexFunc(block, func(l string) bool { return strings.HasPrefix(l, "//") || strings.HasPrefix(l, "#") })
	if at < 0 || !exampleLabel.MatchString(block[at]) {
		t.Errorf("%s: a %s block names no file in its first comment line", section, lang)
		return out
	}
	m := exampleLabel.FindStringSubmatch(block[at])
	if lang == "json" || lang == "jsonc" {
		block = slices.Delete(slices.Clone(block), at, at+1)
	}
	if m[2] != "" {
		key := section + ": " + m[2]
		for _, e := range out {
			if e.key == key {
				key += " (" + strings.ToUpper(lang) + ")"
			}
		}
		out = append(out, pageExample{key: key, entry: m[2], files: map[string]string{}})
	} else if len(out) == 0 || !strings.HasPrefix(out[len(out)-1].key, section+": ") {
		t.Errorf("%s: %s names no entry and follows no example", section, m[1])
		return out
	}
	out[len(out)-1].files[m[1]] = strings.Join(block, "\n") + "\n"
	return out
}

// TestHowItWorksExamples scans each example of the pages as its own application:
// the named entry has the expected record, with the gaps that the page names.
func TestHowItWorksExamples(t *testing.T) {
	var examples []pageExample
	for _, page := range howItWorksPages {
		examples = append(examples, howItWorksExamples(t, page)...)
	}
	seen := map[string]bool{}
	for _, ex := range examples {
		want, ok := howItWorksWant[ex.key]
		if !ok {
			t.Errorf("%s: a page has an example that the table does not know", ex.key)
			continue
		}
		seen[ex.key] = true
		t.Run(ex.key, func(t *testing.T) {
			root := t.TempDir()
			for name, text := range ex.files {
				path := filepath.Join(root, filepath.FromSlash(name))
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			r, err := pipeline.Analyze(root, "")
			if err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, e := range r.Entries {
				names = append(names, e.Name)
				if e.Name != ex.entry {
					continue
				}
				for _, u := range r.Uses {
					if u.EntryID != e.ID || u.Kind != want.record {
						continue
					}
					var gaps []string
					for _, g := range analysis.UnreadAround(u) {
						gaps = append(gaps, g.Kind)
					}
					slices.Sort(gaps)
					if !slices.Equal(gaps, want.gaps) {
						t.Errorf("%s at %s has the gaps %q, the page says %q", u.Kind, ex.entry, gaps, want.gaps)
					}
					return
				}
				t.Fatalf("entry %s has no %s record", ex.entry, want.record)
			}
			t.Fatalf("no entry %q; the report has %q", ex.entry, names)
		})
	}
	for key := range howItWorksWant {
		if !seen[key] {
			t.Errorf("the pages lost the example %s", key)
		}
	}
}
