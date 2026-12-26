package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// An ecosystem that Audit recognizes and does not audit keeps its run record, findings, reports and
// exit code. The expected text is what the build before the ecosystem table wrote; only the dates are
// those of this harness. One value behind the reports did change: the header's default manifest was
// package.json and is empty now. Neither printer shows it for these projects: digest.md names it above
// a table of actions and report.html beside a planned project, and an unsupported project has neither.
func TestUnsupportedProjectsUnchanged(t *testing.T) {
	const project = `"dir":".","name":".","language":"LANG","ecosystem":"ECO","workspaces":["."],"tool":{"name":"","version":""},` +
		`"status":"unsupported","reason":"unsupported ecosystem: ECO","inputs":[],` +
		`"counts":{"critical":0,"high":0,"moderate":0,"low":0,"info":0,"unknown":0,"libraries":0},"libraries":[]`
	const record = `[{"project":{` + project + `},"outcome":"unsupported","outcome_reason":"unsupported ecosystem: ECO","passes":[]}]`
	const finding = `[{` + project + `,"support":{"as_of":"2026-11-29","snapshot":"support-dates-harness","retrieved":"2026-11-29","reason":"lockfile_not_readable"}}]`
	const remediation = `{"projects":[{"dir":".","ecosystem":"ECO","copies":"unsupported","reasons":["ecosystem"]}]}`
	// Every line that names the ecosystem, and every section of the two Markdown files.
	reports := map[string][]string{
		"summary.md": {
			"`ECO` · generated `2026-11-29T12:00:00Z`",
			`## Verdict`,
			"Not audited: `unsupported ecosystem: ECO`. This is not a clean result.",
			`## Run conditions`,
			"- Project `.` (ECO): tool ``; copies not computed (no companion).",
			`## Left open`,
			"Not audited: `unsupported ecosystem: ECO`. This is not a clean result.",
			`## Coverage`,
			"- `.` (ECO): unsupported, `unsupported ecosystem: ECO`.",
			`## Run evidence`,
			`## Support dates`,
			"- `.` (ECO): Status on 2026-11-29, from dates read on or after 2026-11-29.",
		},
		"digest.md": {
			`## Verdict`,
			"Not audited: `unsupported ecosystem: ECO`. This is not a clean result.",
			`## Run conditions`,
			"- Project `.` (ECO): tool ``; copies not computed (no companion).",
			`## Support ends within twelve months or is unknown`,
			"- `.` (ECO): Status on 2026-11-29, from dates read on or after 2026-11-29.",
			`## Left open`,
			"Not audited: `unsupported ecosystem: ECO`. This is not a clean result.",
			`## Not shown`,
		},
		"report.html": {
			`<title>ECO · Dependency Audit</title>`,
			`<header><div class="logo"><b aria-hidden="true">Z</b>Zazzles</div><h1>ECO <small>Dependency Audit</small></h1>`,
			`<p>Not audited: <code>unsupported ecosystem: ECO</code>. This is not a clean result.</p>`,
			`<p>Not audited: <code>unsupported ecosystem: ECO</code>. This is not a clean result.</p><p>Publishers&#39; own advisories: not checked. An advisory that only a package&#39;s publisher lists would be missing here.</p>`,
			`<dl class="conditions"><dt>Scope</dt><dd><code>all</code>.</dd><dt>Project root (ECO)</dt><dd><span class="flag">Coverage gap</span> tool <code></code>; copies not computed (no companion).</dd><dt>Advisory sources</dt><dd><span class="flag">Coverage gap</span> <code>osv</code> not fetched, <code>nvd</code> not fetched, <code>kev</code> not fetched, <code>epss</code> not fetched.</dd><dt>Publisher advisories</dt><dd><span class="flag">Coverage gap</span> not checked (<code>--publisher-advisories</code> was not used).</dd><dt>Usage scan</dt><dd><span class="flag">Coverage gap</span> not assessed.</dd><dt>Vendored contents</dt><dd><span class="flag">Coverage gap</span> not inspected (<code>--inspect-artifacts</code> off).</dd><dt>Limits</dt><dd>none.</dd><dt>Other units, not used below</dt><dd>none counted; not every project was audited.</dd><dt>Advisory detail</dt><dd><span class="flag">Coverage gap</span> not fetched (offline).</dd></dl>`,
			`<p>Not audited: <code>unsupported ecosystem: ECO</code>. This is not a clean result.</p>`,
			`<h3>Repository overview</h3><p>Layout: single · Ecosystems: ECO · Scope: all</p>`,
			`<tbody><tr><td><a href="#project-0-ECO">.</a></td><td>.</td><td>LANG</td><td> </td><td>unsupported</td><td>—</td><td>—</td></tr></tbody></table></div>`,
			`<section class="dependency-group" id="project-0-ECO">`,
			`<h3>. <small>. · ECO</small></h3>`,
			`<p>Members: . · Status: unsupported · unsupported ecosystem: ECO</p>`,
			`<h3><code>.</code> <small>ECO</small></h3><p class="sub">Status on 2026-11-29, from dates read on or after 2026-11-29.</p><p>The installed versions could not be read from a lockfile or requirements file, so the dates are unknown.</p>`,
			`<h3>Project status</h3><ul><li>. · ECO · unsupported · unsupported ecosystem: ECO</li></ul>`,
			`<p><strong>ECO</strong> · <time>2026-11-29T12:00:00Z</time> · Scope: all</p>`,
		},
	}
	// A Gradle project needs an inventory of its build. The reports say so, and the saved values stay.
	const way = "The project's own build can write an inventory of its packages as CycloneDX JSON, also of those from a private repository. Audit reads the file with " +
		"`--java-inventory .=<file>`. See \"Java inventory from the build\" in `docs/audit/guides/running.md`."
	page := strings.NewReplacer("`--java-inventory .=<file>`", "<code>--java-inventory .=&lt;file&gt;</code>", "`docs/audit/guides/running.md`", "<code>docs/audit/guides/running.md</code>",
		"'", "&#39;", `"`, "&#34;").Replace(way)
	const dates, noDates = "Status on 2026-11-29, from dates read on or after 2026-11-29.", "Audit does not look up support dates for Gradle packages yet. Unknown does not mean supported."
	const publishers, archives = "not checked; Audit does not ask the publishers of Gradle packages yet.", "not inspected; Audit does not inspect the archives of Gradle packages yet."
	jvm := map[string]*strings.Replacer{
		"digest.md": strings.NewReplacer("`unsupported ecosystem: ECO`. This is not a clean result.", "`Audit does not read Gradle build files`. This is not a clean result. "+way,
			"(no companion)", "(the project was not audited)", dates, noDates),
		"report.html": strings.NewReplacer("<code>unsupported ecosystem: ECO</code>. This is not a clean result.", "<code>Audit does not read Gradle build files</code>. This is not a clean result. "+page,
			"<p>Members: . · Status: unsupported · unsupported ecosystem: ECO</p>\n", "", "unsupported ecosystem: ECO", "Audit does not read Gradle build files", "(no companion)", "(the project was not audited)",
			"<p>The installed versions could not be read from a lockfile or requirements file, so the dates are unknown.</p>", "", dates, noDates,
			"not checked (<code>--publisher-advisories</code> was not used).", publishers, "not inspected (<code>--inspect-artifacts</code> off).", archives,
			"advisories: not checked. ", "advisories: not checked. Audit does not ask the publishers of Gradle packages yet. "),
	}
	jvm["summary.md"] = strings.NewReplacer("`unsupported ecosystem: ECO`. This is not a clean result.", "`Audit does not read Gradle build files`. This is not a clean result. "+way,
		"`unsupported ecosystem: ECO`", "`Audit does not read Gradle build files`", "(no companion)", "(the project was not audited)", dates, noDates)
	for _, tc := range []struct{ file, data, ecosystem, language string }{
		{"build.gradle", "plugins { id 'java' }\n", "jvm", "JVM"},
		{"go.mod", "module example.com/a\n\ngo 1.25\n", "go", "Go"},
	} {
		t.Run(tc.ecosystem, func(t *testing.T) {
			target, out := filepath.Join(t.TempDir(), tc.ecosystem), filepath.Join(t.TempDir(), "out")
			put(t, filepath.Join(target, tc.file), []byte(tc.data))
			expect(t, 3, testEnv(), "run", "--target", target, "--out", out)
			var run, findings map[string]json.RawMessage
			for name, into := range map[string]*map[string]json.RawMessage{"raw/run.json": &run, "findings.json": &findings} {
				data, err := os.ReadFile(filepath.Join(out, name))
				if err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(data, into); err != nil {
					t.Fatal(err)
				}
			}
			words := strings.NewReplacer("ECO", tc.ecosystem, "LANG", tc.language)
			for _, check := range []struct {
				name string
				got  json.RawMessage
				want string
			}{{"run record", run["projects"], record}, {"findings", findings["projects"], finding}, {"remediation", findings["remediation"], remediation}} {
				var got, want bytes.Buffer
				if json.Compact(&got, check.got) != nil || json.Compact(&want, []byte(words.Replace(check.want))) != nil || got.String() != want.String() {
					t.Errorf("%s:\n got %s\nwant %s", check.name, got.String(), want.String())
				}
			}
			names := regexp.MustCompile(`\b` + tc.ecosystem + `\b|Not audited: `)
			for name, want := range reports {
				data, err := os.ReadFile(filepath.Join(out, name))
				if err != nil {
					t.Fatal(err)
				}
				var got []string
				for line := range strings.Lines(string(data)) {
					if names.MatchString(line) || strings.HasPrefix(line, "## ") {
						got = append(got, strings.TrimSuffix(line, "\n"))
					}
				}
				lines := strings.Join(want, "\n")
				if tc.ecosystem == "jvm" {
					lines = jvm[name].Replace(lines)
				}
				if want := words.Replace(lines); strings.Join(got, "\n") != want {
					t.Errorf("%s:\n got %s\nwant %s", name, strings.Join(got, "\n"), want)
				}
				if bytes.Contains(data, []byte("package.json")) {
					t.Errorf("%s names package.json for a project without one", name)
				}
			}
		})
	}
}
