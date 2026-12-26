package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/maveninv"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// A library of two advisories: the first is fixed in 2.0 in one entry and in 1.40 in another entry
// that also holds the version, the second ends at the last affected version 1.33. Advisory detail
// takes the lowest fix; for Maven the reader's target stays. The target is above 1.33, so the second
// advisory is settled, with the reader's fix kept beside it.
func TestMavenDetailKeepsTheFix(t *testing.T) {
	parallel(t)
	entry := func(end, version string) map[string]any {
		return map[string]any{"package": map[string]any{"ecosystem": "Maven", "name": "org.yaml:snakeyaml"},
			"ranges": []any{map[string]any{"type": "ECOSYSTEM", "events": []any{map[string]any{"introduced": "0"}, map[string]any{end: version}}}}}
	}
	records := map[string]any{
		"GHSA-2222-2222-2222": map[string]any{"id": "GHSA-2222-2222-2222", "modified": "2026-01-01T00:00:00Z", "affected": []any{entry("fixed", "1.40"), entry("fixed", "2.0")}},
		"GHSA-3333-3333-3333": map[string]any{"id": "GHSA-3333-3333-3333", "modified": "2026-01-01T00:00:00Z", "affected": []any{entry("last_affected", "1.33")}},
	}
	var scan map[string]any
	if err := json.Unmarshal(probeScan(t), &scan); err != nil {
		t.Fatal(err)
	}
	for _, p := range scan["results"].([]any)[0].(map[string]any)["packages"].([]any) {
		row := p.(map[string]any)
		if row["package"].(map[string]any)["name"] == "org.yaml:snakeyaml" {
			row["vulnerabilities"], row["groups"] = []any{records["GHSA-2222-2222-2222"], records["GHSA-3333-3333-3333"]}, []any{}
		}
	}
	raw, err := json.Marshal(scan)
	if err != nil {
		t.Fatal(err)
	}
	target, out := mavenTarget(t), filepath.Join(t.TempDir(), "out")
	mavenScanner(t, raw, 1)
	env := mavenCentral(t, nil)
	asked := 0
	env.advisoryTransport = adviceTransport(func(r *http.Request) (*http.Response, error) {
		record, ok := records[path.Base(r.URL.Path)]
		if !ok {
			return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody}, nil
		}
		asked++
		data, err := json.Marshal(record)
		if err != nil {
			return nil, err
		}
		return releaseReply(data)
	})
	env.fetchWorkers = 1
	expect(t, 0, env, "run", "--target", target, "--out", out, "--sources", "osv")
	p := mavenProjectOf(t, findings(t, out))
	l := p.Libraries[slices.IndexFunc(p.Libraries, func(l model.Library) bool { return l.Name == "org.yaml:snakeyaml" })]
	if l.Fix.Target != "2.0" || len(l.Fix.Unresolved) != 0 ||
		!slices.Equal(l.Fix.AboveLastAffected, []model.LastAffected{{ID: "GHSA-3333-3333-3333", Version: "1.33"}}) ||
		l.ToolFix == nil || l.ToolFix.Target != "2.0" || !slices.Equal(l.ToolFix.Unresolved, []string{"GHSA-3333-3333-3333"}) {
		t.Errorf("fix %+v", l.Fix)
	}
	if asked != 2 || l.Advisories[0].Enrichment == nil || l.Advisories[0].Enrichment.OSV == nil {
		t.Errorf("%d requests, advisory detail %+v", asked, l.Advisories[0].Enrichment)
	}
	sameRun(t, out, replayed(t, 0, out))
}

func TestMavenSBOM(t *testing.T) {
	parallel(t)
	_, out, _ := runProbe(t)
	var document struct {
		BOMFormat, SpecVersion string
		Components             []struct{ Type, Group, Name, Version, PURL, Scope string }
	}
	data := get(t, filepath.Join(out, "sbom.cdx.json"))
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, p := range maveninv.Packages(savedInventory(t, out), "all") {
		want["pkg:maven/"+strings.Replace(p.Name, ":", "/", 1)+"@"+p.Version] = true
	}
	for _, c := range document.Components {
		if !want[c.PURL] || c.Type != "library" || c.PURL != "pkg:maven/"+c.Group+"/"+c.Name+"@"+c.Version {
			t.Errorf("component %+v is no package of the inventory, or is there twice", c)
		}
		delete(want, c.PURL)
	}
	if document.BOMFormat != "CycloneDX" || len(document.Components) != 32 || len(want) != 0 {
		t.Errorf("%s %s, %d components, without %v", document.BOMFormat, document.SpecVersion, len(document.Components), want)
	}
}

// The saved run names raw/pom.xml as a file of the target. It is no file of the run.
func TestMavenModuleNamedRaw(t *testing.T) {
	parallel(t)
	target, out := mavenTarget(t), filepath.Join(t.TempDir(), "out")
	if err := os.Rename(filepath.Join(target, "lib"), filepath.Join(target, "raw")); err != nil {
		t.Fatal(err)
	}
	editText(t, filepath.Join(target, "pom.xml"), "<module>lib</module>", "<module>raw</module>")
	mavenScanner(t, probeScan(t), 1)
	expect(t, 0, mavenCentral(t, nil), "run", "--target", target, "--out", out)
	if p := mavenProjectOf(t, findings(t, out)); !slices.Equal(p.Workspaces, []string{".", "app", "raw"}) {
		t.Fatalf("members %q", p.Workspaces)
	}
	if m := savedInventory(t, out).Modules[2]; m.Manifest != "raw/pom.xml" {
		t.Fatalf("module %+v", m)
	}
	if _, err := schema.ValidateBundle(out, recommendationEvaluator); err != nil {
		t.Error(err)
	}
	sameRun(t, out, replayed(t, 0, out))
}

// The run saves the osv-scanner.toml that the scanner used, as a run of a Python lockfile does, and a
// limit names it.
func TestMavenScannerConfigIsSaved(t *testing.T) {
	parallel(t)
	config := []byte("[[IgnoredVulns]]\nid = \"GHSA-0000-0000-0000\"\n")
	saved := func(out string) []pythonSource {
		m, err := readManifest(get(t, filepath.Join(out, "raw", "run.json")))
		if err != nil {
			t.Fatal(err)
		}
		return m.Projects[0].Sources
	}
	if _, out, _ := runProbe(t); saved(out) != nil {
		t.Errorf("without the file: %+v", saved(out))
	}
	want := []pythonSource{{"osv-scanner.toml", model.Input{Path: "raw/projects/1/source-1", SHA256: digest(config), Scope: "source"}}}
	for _, c := range []struct {
		raw    []byte
		code   int
		reason string
	}{{probeScan(t), 0, ""}, {osvWithout(t, probeScan(t), "org.slf4j:slf4j-api", "2.0.9"), 3,
		"OSV-Scanner did not examine 1 packages of the inventory; osv-scanner.toml may exclude them"}} {
		target, out := mavenTarget(t), filepath.Join(t.TempDir(), "out")
		put(t, filepath.Join(target, "osv-scanner.toml"), config)
		setenv(t, "PATH", t.TempDir())
		fakeAuditTool(t, fakeTool{tool: "osv-scanner", version: "2.7.1", help: osvYarnHelp, raw: c.raw, exit: 1, lock: "bom.cdx.json", requireConfig: true})
		expect(t, c.code, mavenCentral(t, nil), "run", "--target", target, "--out", out)
		f := findings(t, out)
		p := mavenProjectOf(t, f)
		if limits := projectLimits(f, p); p.Reason != c.reason || !slices.Contains(limits, mavenConfigLimit) || !strings.Contains(mavenConfigLimit, "pom.xml") {
			t.Errorf("reason %q, limits %q", p.Reason, limits)
		}
		replay := replayed(t, c.code, out)
		for _, dir := range []string{out, replay} {
			if got := saved(dir); !slices.Equal(got, want) || !bytes.Equal(get(t, filepath.Join(dir, "raw", "projects", "1", "source-1")), config) {
				t.Errorf("sources %+v", got)
			}
		}
		if _, err := schema.ValidateBundle(out, recommendationEvaluator); err != nil {
			t.Error(err)
		}
		sameRun(t, out, replay)
	}
}

func TestMavenInIngest(t *testing.T) {
	parallel(t)
	target, out := yarnTarget(t, "v1-basic"), filepath.Join(t.TempDir(), "out")
	copyTree(t, filepath.Join(mavenProbe, "project"), filepath.Join(target, "java"))
	setenv(t, "PATH", t.TempDir())
	saved := filepath.Join(t.TempDir(), "all.json")
	put(t, saved, fixture(t, "yarn/v1-basic", "all.json"))
	env := testEnv()
	env.packageTransport = failingTransport(t)
	expect(t, 3, env, "ingest", "--target", target, "--out", out, "--osv-yarn", ".="+saved, "--tool-version", "osv-scanner=2.7.1")
	f := findings(t, out)
	if p := yarnProject(t, f); p.Status != "audited" || len(p.Libraries) == 0 {
		t.Errorf("Yarn: %s %s", p.Status, p.Reason)
	}
	if p := mavenProjectOf(t, f); p.Dir != "java" || p.Status != "failed" || p.Reason != "a Maven project is audited by audit run; no evidence can be supplied for it" {
		t.Errorf("Maven: %s %s", p.Status, p.Reason)
	}
	sameRun(t, out, replayed(t, 3, out))
}

func TestMavenTools(t *testing.T) {
	parallel(t)
	for _, c := range []struct{ version, help, want string }{
		{"", "", "osv-scanner was not found on a trusted absolute PATH"},
		{"2.0.0", osvHelp, "osv-scanner audit flag support is unverified for a Maven project, which needs --all-packages"},
	} {
		setenv(t, "PATH", t.TempDir())
		yarn := yarnTarget(t, "v1-basic")
		target := mavenTarget(t)
		if c.version != "" {
			fakeAuditTool(t, fakeTool{tool: "osv-scanner", version: c.version, help: c.help, raw: []byte("{}"), exit: 0})
		}
		reasons := map[string]string{}
		for name, dir := range map[string]string{"yarn": yarn, "maven": target} {
			env := testEnv()
			env.packageTransport = failingTransport(t) // Nothing is resolved without the scanner.
			out := filepath.Join(t.TempDir(), "out")
			expect(t, 3, env, "run", "--target", dir, "--out", out)
			reasons[name] = findings(t, out).Projects[0].Reason
		}
		if maven := reasons["maven"]; !strings.Contains(maven, c.want) || maven != strings.ReplaceAll(reasons["yarn"], "a Yarn project", "a Maven project") {
			t.Errorf("%q", reasons)
		}
	}
}

// The options of a run that ask more of a project than its findings.
func TestMavenRunOptions(t *testing.T) {
	parallel(t)
	refuse := adviceTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody}, nil
	})
	target, out := mavenTarget(t), filepath.Join(t.TempDir(), "out")
	mavenScanner(t, probeScan(t), 1)
	env := mavenCentral(t, nil)
	env.advisoryTransport = refuse
	expect(t, 0, env, "run", "--target", target, "--out", out, "--sources", "osv", "--package-freshness", "--publisher-advisories",
		"--remediation-facts", "--evaluation-trace")
	f := findings(t, out)
	if p := mavenProjectOf(t, f); p.Status != "audited" || len(p.Libraries) != 10 {
		t.Fatalf("%s %s", p.Status, p.Reason)
	}
	if _, err := schema.ValidateBundle(out, recommendationEvaluator); err != nil {
		t.Error(err)
	}
	namesMaven(t, out)
	expect(t, 0, testEnv(), "report", "--out", out)
	before := get(t, filepath.Join(out, "findings.json"))
	expect(t, 0, testEnv(), "report", "--out", out)
	if !bytes.Equal(before, get(t, filepath.Join(out, "findings.json"))) {
		t.Error("audit report changed the findings")
	}
	expect(t, 0, testEnv(), compareArgs(out, out, "--format", "jsonl")...)
}

// The advisory database gives the records that OSV-Scanner read, so no source disagrees. Candidates
// are asked for, and none is evaluated for Maven: Maven Central gets no request beside those of a
// run without them (mavenCentral refuses others).
func TestMavenSourcesAgree(t *testing.T) {
	parallel(t)
	var scan struct {
		Results []struct {
			Packages []struct{ Vulnerabilities []json.RawMessage }
		}
	}
	if err := json.Unmarshal(probeScan(t), &scan); err != nil {
		t.Fatal(err)
	}
	records := map[string][]byte{}
	for _, p := range scan.Results[0].Packages {
		for _, raw := range p.Vulnerabilities {
			var v struct{ ID string }
			if err := json.Unmarshal(raw, &v); err != nil {
				t.Fatal(err)
			}
			records[v.ID] = raw
		}
	}
	target, out := mavenTarget(t), filepath.Join(t.TempDir(), "out")
	mavenScanner(t, probeScan(t), 1)
	env := mavenCentral(t, nil)
	env.advisoryTransport = adviceTransport(func(r *http.Request) (*http.Response, error) {
		if data := records[path.Base(r.URL.Path)]; data != nil {
			return releaseReply(data)
		}
		return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody}, nil
	})
	expect(t, 0, env, "run", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts")
	p := mavenProjectOf(t, findings(t, out))
	for _, l := range p.Libraries {
		for _, a := range l.Advisories {
			if a.Enrichment == nil || a.Enrichment.OSV == nil {
				t.Errorf("%s of %s has no advisory detail", a.IDs[0], l.Name)
			}
		}
	}
	var e struct {
		Disagreements []json.RawMessage `json:"disagreements"`
	}
	data := get(t, filepath.Join(out, "evidence.json"))
	if err := json.Unmarshal(data, &e); err != nil || !bytes.Contains(data, []byte(`"disagreements"`)) || len(e.Disagreements) != 0 {
		t.Errorf("%d disagreements, %v, first %s", len(e.Disagreements), err, slices.Concat(e.Disagreements...)[:min(400, len(slices.Concat(e.Disagreements...)))])
	}
	if versionPolicy(model.EcosystemMaven).Known() {
		t.Error("Maven has a policy for candidates")
	}
	var f struct {
		Remediation struct {
			Projects []struct{ Candidates string }
		}
	}
	if err := json.Unmarshal(get(t, filepath.Join(out, "findings.json")), &f); err != nil || len(f.Remediation.Projects) != 1 || f.Remediation.Projects[0].Candidates != "unsupported" {
		t.Errorf("candidates %+v %v", f.Remediation, err)
	}
	if records := digestRecords(t, out); len(records) != 0 {
		t.Errorf("%d recommendations", len(records))
	}
	sameRun(t, out, replayed(t, 0, out))
}

// targetCounts adds the counts of the limits that say what a vulnerable package has for a target.
func targetCounts(limits []string) int {
	sum := 0
	for _, limit := range limits {
		count, text, _ := strings.Cut(limit, " ")
		if strings.HasPrefix(text, "fix target") || strings.HasPrefix(text, "vulnerable package") {
			n, _ := strconv.Atoi(count)
			sum += n
		}
	}
	return sum
}

// A target is a release that Maven Central holds. The lists are in the inventory for the replay.
func TestMavenTargetsArePublished(t *testing.T) {
	parallel(t)
	target, out := mavenTarget(t), filepath.Join(t.TempDir(), "out")
	// commons-io has a last affected version in the place of its fixed one.
	scan := bytes.ReplaceAll(probeScan(t), []byte(`"fixed": "2.14.0"`), []byte(`"last_affected": "2.13.0"`))
	mavenScanner(t, scan, 1)
	env := mavenCentral(t, map[string]*string{
		releaseList("org.yaml:snakeyaml"):                    releaseListText("1.33", "2.0-rc1", "2.2"),
		releaseList("commons-fileupload:commons-fileupload"): nil,
	})
	expect(t, 0, env, "run", "--target", target, "--out", out)
	f := findings(t, out)
	p := mavenProjectOf(t, f)
	fixes := map[string]model.Fix{}
	for _, l := range p.Libraries {
		fixes[l.Name] = l.Fix
	}
	if fix := fixes["org.yaml:snakeyaml"]; fix.Target != "2.2" || !fix.Available || len(fix.Unresolved) != 0 {
		t.Errorf("snakeyaml %+v", fix)
	}
	if fix := fixes["commons-fileupload:commons-fileupload"]; fix.Target != "" || fix.Available || len(fix.Unresolved) == 0 {
		t.Errorf("commons-fileupload %+v", fix)
	}
	if fix := fixes["com.google.guava:guava"]; !strings.HasSuffix(fix.Target, "-jre") {
		t.Errorf("guava %+v", fix)
	}
	if fix := fixes["commons-io:commons-io"]; fix.Target != "" || len(fix.Unresolved) != 1 {
		t.Errorf("commons-io %+v", fix)
	}
	limits := projectLimits(f, p)
	for _, limit := range []string{
		"1 vulnerable package has no fix target: an advisory names a fixed version, and Maven Central lists no later stable release of the installed version's kind that clears all such advisories",
		"1 vulnerable package has no fix target: its advisories name no fixed version in the range that holds the installed version, though one can name a fix for a later range of versions",
	} {
		if !slices.Contains(limits, limit) {
			t.Errorf("limits %q", limits)
		}
	}
	if n := targetCounts(limits); n != len(p.Libraries) {
		t.Errorf("the limits count %d of %d packages: %q", n, len(p.Libraries), limits)
	}
	lists := savedInventory(t, out).Releases
	if len(lists) != len(p.Libraries) {
		t.Errorf("%d release lists for %d vulnerable packages", len(lists), len(p.Libraries))
	}
	sameRun(t, out, replayed(t, 0, out))
}

// An inventory that was changed after the run, and is still well formed, is refused.
func TestMavenQueryValidate(t *testing.T) {
	parallel(t)
	_, out, _ := runProbe(t)
	expect(t, 0, testEnv(), "query", "validate", "--bundle", out)
	editText(t, filepath.Join(out, "raw", "projects", "1", inventoryName), `"2.0",`, `"2.0.1",`)
	savedInventory(t, out)
	got := expect(t, exitNotClean, testEnv(), "query", "validate", "--bundle", out)
	if !strings.Contains(got.stdout+got.stderr, "does not match the digest") {
		t.Errorf("%+v", got)
	}
}

// namesMaven checks every project and package that the saved files name with an ecosystem. An empty
// name would be read as npm.
func namesMaven(t *testing.T, out string) {
	t.Helper()
	named := 0
	var walk func(file string, value any)
	walk = func(file string, value any) {
		switch value := value.(type) {
		case []any:
			for _, v := range value {
				walk(file, v)
			}
		case map[string]any:
			ecosystem, has := value["ecosystem"].(string)
			_, project := value["workspaces"]
			if (has || project) && !strings.EqualFold(ecosystem, model.EcosystemMaven) {
				t.Errorf("%s: the ecosystem %q of %v", file, ecosystem, value["dir"])
			}
			if has {
				named++
			}
			for _, v := range value {
				walk(file, v)
			}
		}
	}
	for _, name := range []string{"findings.json", "evidence.json", "raw/run.json", "raw/publisher-advisories.json"} {
		var document any
		if err := json.Unmarshal(get(t, filepath.Join(out, name)), &document); err != nil {
			t.Fatal(err)
		}
		walk(name, document)
	}
	if named < 3 {
		t.Errorf("only %d objects name an ecosystem", named)
	}
}
