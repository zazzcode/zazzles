package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const fence = "```"

func block(content string) string {
	return "## Size\n\n" + fence + "pr-size\n" + content + "\n" + fence + "\n"
}

func TestParseBody(t *testing.T) {
	golden := `{"generated":[{"path":"pkg/testdata/golden/","command":"go test ./pkg -update","check":"TestGolden"}],
"exception":{"class":"atomic","reason":"schema and its only reader","verification":"both tests fail apart"}}`
	want := declaration{
		Generated: []Generated{{"pkg/testdata/golden/", "go test ./pkg -update", "TestGolden"}},
		Exception: &Exception{"atomic", "schema and its only reader", "both tests fail apart"},
	}
	example := "Format:\n\n" + fence + fence + "markdown\n" + fence + "pr-size\n{\"unknown\":1}\n" + fence + "\n" + fence + fence + "\n"
	accepted := map[string]struct {
		body string
		want declaration
	}{
		"no block":                  {"## Summary\n\nPlain text.\n", declaration{}},
		"empty body":                {"", declaration{}},
		"block":                     {block(golden), want},
		"block with CRLF":           {strings.ReplaceAll(block(golden), "\n", "\r\n"), want},
		"tilde fence":               {"~~~pr-size\n" + golden + "\n~~~\n", want},
		"example in another fence":  {example + block(golden), want},
		"other fenced code":         {fence + "bash\ngo test ./...\n" + fence + "\n", declaration{}},
		"inline code before block":  {fence + "go test" + fence + " runs the suite.\n\n" + block(golden), want},
		"tilde fence with backtick": {"~~~pr-size `v1`\n" + golden + "\n~~~\n", declaration{}},
	}
	for name, c := range accepted {
		t.Run(name, func(t *testing.T) {
			got, err := parseBody(c.body)
			if err != nil || !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %+v, %v", got, err)
			}
		})
	}
}

func TestRejectedDeclarations(t *testing.T) {
	generated := func(path, command, check string) string {
		data, _ := json.Marshal(declaration{Generated: []Generated{{path, command, check}}})
		return block(string(data))
	}
	exception := func(class, reason, verification string) string {
		data, _ := json.Marshal(declaration{Exception: &Exception{class, reason, verification}})
		return block(string(data))
	}
	two := `{"generated":[{"path":"a/","command":"c","check":"k"},{"path":%q,"command":"c","check":"k"}]}`
	rejected := map[string]string{
		"unknown field":         block(`{"generated":[],"estimate":40}`),
		"malformed JSON":        block(`{"generated":`),
		"content after object":  block("{}\n{}"),
		"two blocks":            block("{}") + block("{}"),
		"unterminated block":    fence + "pr-size\n{}\n",
		"empty path":            generated("", "c", "k"),
		"absolute path":         generated("/etc/out.json", "c", "k"),
		"unclean path":          generated("a/../b.json", "c", "k"),
		"path above the root":   generated("../b.json", "c", "k"),
		"empty command":         generated("a/out.json", " ", "k"),
		"empty check":           generated("a/out.json", "c", ""),
		"repeated path":         block(strings.Replace(two, "%q", `"a/"`, 1)),
		"path inside directory": block(strings.Replace(two, "%q", `"a/out.json"`, 1)),
		"unknown class":         exception("large", "r", "v"),
		"depth class":           exception("depth", "r", "v"),
		"empty reason":          exception("atomic", "", "v"),
		"empty verification":    exception("atomic", "r", "\t"),
	}
	for name, body := range rejected {
		t.Run(name, func(t *testing.T) {
			if got, err := parseBody(body); err == nil {
				t.Errorf("accepted %+v", got)
			}
		})
	}

	t.Run("against the diff and the settings", func(t *testing.T) {
		r, base := newRepo(t)
		r.write("src/new.go")
		r.write("go.sum")
		head := r.commit("change")
		for want, path := range map[string]string{"matches no changed path": "pkg/testdata/golden/", "is an excluded file": "go.sum"} {
			declared := declaration{Generated: []Generated{{path, "c", "k"}}}
			if _, err := count(r.dir, base, head, defaultSettings, declared); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("%s: %v", path, err)
			}
		}
	})
}

func TestRun(t *testing.T) {
	r, base := newRepo(t)
	r.write("src/new.go")
	r.write("pkg/testdata/golden/out.json")
	r.write("pkg/testdata/in.json")
	r.write("docs/line\nbreak.md")
	head := r.commit("change")
	body := filepath.Join(t.TempDir(), "body.md")
	declared := block(`{"generated":[{"path":"pkg/testdata/golden/out.json","command":"go test ./pkg -update","check":"TestGolden"}],
"exception":{"class":"generated","reason":"golden refresh\nover cap: forged","verification":"rerun"}}`)
	if err := os.WriteFile(body, []byte(declared), 0o644); err != nil {
		t.Fatal(err)
	}
	invalid := filepath.Join(t.TempDir(), "invalid.md")
	if err := os.WriteFile(invalid, []byte(block(`{"estimate":1}`)), 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (int, string, string) {
		var stdout, stderr bytes.Buffer
		code := run(r.dir, args, &stdout, &stderr)
		return code, stdout.String(), stderr.String()
	}

	t.Run("text", func(t *testing.T) {
		code, out, _ := run("-base", base, "-head", head, "-body", body)
		want := "prsize: 2 counted (normal), 1 fixtures, 1 generated, 0 mirrors, 0 renames, 0 excluded; base " + base + " head " + head + "\n" +
			"settings: warn at 50, max 75, fixture warning at 150; .zazz/settings.yaml at " + base + "\n" +
			`exception: generated; reason "golden refresh\nover cap: forged"; verification "rerun"` + "\n" +
			"counted (2):\n  \"docs/line\\nbreak.md\"\n  src/new.go\n" +
			"fixtures (1):\n  pkg/testdata/in.json\n" +
			"generated (1):\n  pkg/testdata/golden/out.json\n"
		if code != 0 || out != want {
			t.Errorf("exit %d\n got %q\nwant %q", code, out, want)
		}
	})

	t.Run("JSON", func(t *testing.T) {
		code, out, _ := run("-base", base, "-json")
		var report Report
		if err := json.Unmarshal([]byte(out), &report); code != 0 || err != nil {
			t.Fatalf("exit %d: %v", code, err)
		}
		if report.Base != base || report.Head != head || report.Counted != 2 || report.Fixtures != 2 ||
			report.Settings.File != defaultSettings || report.Settings.Commit != base || report.Settings.MaxFiles != 75 {
			t.Errorf("report %+v", report)
		}
		for _, field := range []string{`"generated": []`, `"mirrors": []`, `"renames": []`, `"excluded": []`, `"signals": []`, `"over_cap": false`} {
			if !strings.Contains(out, field) {
				t.Errorf("JSON lacks %s", field)
			}
		}
	})

	t.Run("exit status", func(t *testing.T) {
		for name, c := range map[string]struct {
			args []string
			code int
		}{
			"help":                {[]string{"-h"}, 0},
			"missing base":        {nil, 2},
			"extra argument":      {[]string{"-base", base, "extra"}, 2},
			"unknown flag":        {[]string{"-base", base, "-hold"}, 2},
			"unknown commit":      {[]string{"-base", "missing-ref"}, 2},
			"option-like commit":  {[]string{"-base", "--output=owned"}, 2},
			"base ahead of head":  {[]string{"-base", head, "-head", base}, 2},
			"missing body file":   {[]string{"-base", base, "-body", "absent.md"}, 2},
			"missing settings":    {[]string{"-base", base, "-settings", "config/size.yaml"}, 2},
			"unclean settings":    {[]string{"-base", base, "-settings", "../settings.yaml"}, 2},
			"invalid declaration": {[]string{"-base", base, "-body", invalid}, 2},
		} {
			if code, out, _ := run(c.args...); code != c.code || (code != 0 && out != "") {
				t.Errorf("%s: exit %d with output %q, want %d", name, code, out, c.code)
			}
		}
		if _, err := os.Stat(filepath.Join(r.dir, "owned")); err == nil {
			t.Error("a commit argument was read as a git option")
		}
	})

	t.Run("over the cap", func(t *testing.T) {
		r.files("src/large", 73)
		large := r.commit("75 counted files")
		code, out, _ := run("-base", base, "-head", large)
		if want := "over cap: size_exceeds 75 (limit 75); split the pull request or declare an exception\n"; code != 1 || !strings.Contains(out, want) {
			t.Errorf("exit %d\n%s", code, out)
		}
		if code, out, _ := run("-base", base, "-head", large, "-json"); code != 1 || !strings.Contains(out, `"over_cap": true`) {
			t.Errorf("JSON exit %d\n%s", code, out)
		}
		code, out, _ = run("-base", base, "-head", large, "-body", body)
		if code != 0 || !strings.Contains(out, "excepted: size_exceeds 75 (limit 75)\n") || strings.Contains(out, "\nover cap: ") {
			t.Errorf("with an exception: exit %d\n%s", code, out)
		}
		r.git("reset", "-q", "--hard", head)
	})

	t.Run("oversized body", func(t *testing.T) {
		large := filepath.Join(t.TempDir(), "large.md")
		if err := os.WriteFile(large, bytes.Repeat([]byte("a"), bodyLimit+1), 0o644); err != nil {
			t.Fatal(err)
		}
		if code, _, stderr := run("-base", base, "-body", large); code != 2 || !strings.Contains(stderr, "exceeds") {
			t.Errorf("exit %d: %s", code, stderr)
		}
	})
}
