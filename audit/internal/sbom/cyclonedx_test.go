package sbom

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

func TestInventoryScopeAndIdentity(t *testing.T) {
	inputs := []Input{
		{Project: "frontend", Ecosystem: "npm", Source: "frontend/package-lock.json", Members: []string{"."}, Data: []byte(`{"lockfileVersion":3,"packages":{"":{},"node_modules/@sample/widget":{"version":"1.0.0","resolved":"https://private.invalid/user"},"node_modules/helper":{"version":"1.1.0","dev":true}}}`)},
		{Project: ".", Ecosystem: "php", Source: "composer.lock", Data: []byte(`{"packages":[{"name":"vendor/tool","version":"v1.0.0"},{"name":"vendor/tool","version":"v1.0.0"}],"packages-dev":[{"name":"vendor/test","version":"1.0.0"}]}`)},
		{Project: "service", Ecosystem: "python", Source: "requirements.txt", Scope: "prod", Data: []byte("example==1.2.3\n")},
		{Project: "missing", Ecosystem: "npm"},
	}
	render := func(scope string) string {
		var buf bytes.Buffer
		if err := Write(&buf, "/private/target", "", scope, inputs); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}
	all := render("all")
	inputs[0], inputs[2] = inputs[2], inputs[0]
	if all != render("all") || strings.Contains(all, "private") || !strings.Contains(all, "unavailable") {
		t.Fatal("nondeterminism, path leak or hidden gap")
	}
	for _, tc := range []struct {
		scope string
		count int
	}{{"prod", 3}, {"all", 5}} {
		var d document
		data := render(tc.scope)
		if err := json.Unmarshal([]byte(data), &d); err != nil || len(d.Components) != tc.count {
			t.Fatalf("%s: %v %s", tc.scope, err, data)
		}
		for _, purl := range []string{"pkg:pypi/example@1.2.3", "pkg:npm/%40sample/widget@1.0.0", "pkg:composer/vendor/tool@v1.0.0"} {
			if strings.Count(data, purl) != 1 {
				t.Errorf("missing or duplicate %q", purl)
			}
		}
	}
}

func TestDevelopmentScopeAndOmissions(t *testing.T) {
	php := Input{Project: ".", Ecosystem: "php", Source: "composer.lock", Data: []byte(`{"packages":[{"name":"example/prod","version":"1"}],"packages-dev":[{"name":"example/dev","version":"dev-feature/branch"},{"name":"example/no-version","version":""}]}`)}
	py := Input{Project: "py", Ecosystem: "python", Source: "requirements.txt", Scope: "prod", Data: []byte("example==1.0.0\n")}
	var buf bytes.Buffer
	if err := Write(&buf, "project", "", "dev", []Input{php, py}); err != nil {
		t.Fatal(err)
	}
	var d document
	if err := json.Unmarshal(buf.Bytes(), &d); err != nil || len(d.Components) != 1 || d.Components[0].PURL != "pkg:composer/example/dev@dev-feature%2Fbranch" || !strings.Contains(buf.String(), "1 omitted") {
		t.Errorf("incorrect development inventory %s", buf.String())
	}
	buf.Reset()
	php.Data = []byte(`{"packages":[{"name":"example/private","version":"https://private.invalid/secret"}]}`)
	if err := Write(&buf, "project", "", "all", []Input{php}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "secret") || !strings.Contains(buf.String(), "1 omitted") || !strings.Contains(buf.String(), "no recognized versions") {
		t.Error("unusable record was disclosed or silently omitted")
	}
}

func TestPythonInventoryCoverage(t *testing.T) {
	for _, tc := range []struct {
		line    string
		partial bool
	}{
		{"optional[extra]==2.0", true},
		{"conditional==3.0 ; python_version >= '3.12'", true},
		{"", false},
	} {
		var buf bytes.Buffer
		in := Input{Project: ".", Ecosystem: "python", Source: "requirements.txt", Scope: "prod", Data: []byte("plain==1.0\n" + tc.line + "\n")}
		if err := Write(&buf, "project", "", "all", []Input{in}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(buf.String(), "plain@1.0") || strings.Contains(buf.String(), "partial") != tc.partial || strings.Contains(buf.String(), "marker_unbound") != tc.partial {
			t.Errorf("wrong coverage for %q", tc.line)
		}
	}
}

func TestKnownInactiveExtrasAreNotInventoryGaps(t *testing.T) {
	for _, data := range []struct{ source, contents string }{
		{"requirements.txt", "plain==1.0\noptional[extra]==2.0 ; python_version >= '3.12'\n"},
		{"Pipfile.lock", `{"_meta":{"pipfile-spec":6},"default":{"plain":{"version":"==1.0"},"optional":{"version":"==2.0","markers":"python_version >= '3.12'","extras":["extra"]}}}`},
	} {
		for _, v := range []string{"3.11.1", "3.12.1"} {
			in := Input{Project: ".", Ecosystem: "python", Source: data.source, Scope: "prod", Markers: &model.PythonMarkers{Version: v}, Data: []byte(data.contents)}
			var buf bytes.Buffer
			if err := Write(&buf, "project", "", "all", []Input{in}); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(buf.String(), "plain@1.0") || strings.Contains(buf.String(), "marker_unbound") != (v == "3.12.1") {
				t.Errorf("wrong extras coverage for %s on %s", data.source, v)
			}
		}
	}
}

// AC12: a Yarn project's SBOM lists every registry copy of yarn.lock once with a pkg:npm/ URL,
// one without an advisory and one on a private host included; a git and a URL entry are listed
// without a package URL (Audit 23 D-7).
func TestSBOMYarn(t *testing.T) {
	dir := filepath.Join("..", "..", "testdata", "yarn", "v1-sources")
	lock, err := os.ReadFile(filepath.Join(dir, "yarn.lock"))
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	member, err := yarnlock.ReadMember(".", manifest, func(r string) bool { return !strings.ContainsAny(r, ":/#") })
	if err != nil {
		t.Fatal(err)
	}
	declarations, err := yarnlock.Declarations{Members: []yarnlock.Member{member}, RegistryPublic: true}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := yarnlock.Read(lock)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, e := range parsed.Entries {
		if e.Kind == yarnlock.Registry {
			want["pkg:npm/"+strings.Replace(e.Name, "@", "%40", 1)+"@"+e.Version] = true
		}
	}
	var out bytes.Buffer
	in := Input{Project: ".", Ecosystem: "yarn", Source: "yarn.lock", Members: []string{"."}, Data: lock, Declarations: declarations}
	if err := Write(&out, "target", "", "all", []Input{in}); err != nil {
		t.Fatal(err)
	}
	var d document
	if err := json.Unmarshal(out.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	got, unregistered := map[string]bool{}, []string{}
	for _, c := range d.Components {
		if c.PURL == "" {
			unregistered = append(unregistered, c.Name+"@"+c.Version)
			continue
		}
		if got[c.PURL] {
			t.Errorf("listed twice: %s", c.PURL)
		}
		got[c.PURL] = true
	}
	if !maps.Equal(got, want) || !got["pkg:npm/is-number@7.0.0"] || !got["pkg:npm/wrappy@1.0.2"] {
		t.Fatalf("components %v, want %v", slices.Sorted(maps.Keys(got)), slices.Sorted(maps.Keys(want)))
	}
	if slices.Sort(unregistered); !slices.Equal(unregistered, []string{"gitdep@1.0.0", "tarball-dep@1.0.0"}) {
		t.Fatalf("git and URL components %q", unregistered)
	}
	if label := d.Metadata.Properties[len(d.Metadata.Properties)-1].Value; !strings.HasPrefix(label, ". · yarn · yarn.lock · captured") {
		t.Errorf("input label %q", label)
	}
	in.Declarations = nil
	out.Reset()
	if err := Write(&out, "target", "", "all", []Input{in}); err != nil || !strings.Contains(out.String(), "unavailable") {
		t.Errorf("an SBOM without declarations is not stated as unavailable: %v", err)
	}
}

// AC6: the local fixtures list each registry copy with its package URL, each git and URL
// package once with no package URL, its origin, its commit when known and its scope, and no
// local package. No URL or host of the lockfile reaches the document.
func TestSBOMYarnSources(t *testing.T) {
	for _, fixture := range []string{"v1-local", "berry-local"} {
		t.Run(fixture, func(t *testing.T) {
			dir := filepath.Join("..", "..", "testdata", "yarn", fixture)
			lock, err := os.ReadFile(filepath.Join(dir, "yarn.lock"))
			if err != nil {
				t.Fatal(err)
			}
			manifest, err := os.ReadFile(filepath.Join(dir, "package.json"))
			if err != nil {
				t.Fatal(err)
			}
			member, err := yarnlock.ReadMember(".", manifest, func(r string) bool { return !strings.ContainsAny(r, ":/#") })
			if err != nil {
				t.Fatal(err)
			}
			declarations, err := yarnlock.Declarations{Members: []yarnlock.Member{member}, RegistryPublic: true}.Encode()
			if err != nil {
				t.Fatal(err)
			}
			in := Input{Project: ".", Ecosystem: "yarn", Source: "yarn.lock", Members: []string{"."}, Data: lock, Declarations: declarations}
			render := func(scope string) (document, string) {
				var out bytes.Buffer
				if err := Write(&out, "target", "", scope, []Input{in}); err != nil {
					t.Fatal(err)
				}
				var d document
				if err := json.Unmarshal(out.Bytes(), &d); err != nil {
					t.Fatal(err)
				}
				return d, out.String()
			}
			d, text := render("all")
			var purls []string
			sources := map[string][]property{}
			for _, c := range d.Components {
				if c.PURL != "" {
					purls = append(purls, c.PURL)
					continue
				}
				if _, dup := sources[c.Name]; dup || c.Version != "1.0.0" {
					t.Errorf("component %+v", c)
				}
				sources[c.Name] = c.Properties
			}
			wantPURLs := []string{"pkg:npm/zz-dev-only@2.0.0", "pkg:npm/zz-git-dep@1.0.0", "pkg:npm/zz-leaf@1.0.3", "pkg:npm/zz-left@1.0.0", "pkg:npm/zz-mid@1.1.0", "pkg:npm/zz-tar-dep@1.0.0"}
			if fixture == "berry-local" {
				wantPURLs = append(wantPURLs, "pkg:npm/zz-nested-dep@1.0.0", "pkg:npm/zz-portal-dep@3.0.1")
			}
			if slices.Sort(purls); !slices.Equal(purls, slices.Sorted(slices.Values(wantPURLs))) {
				t.Errorf("package URLs %q", purls)
			}
			base := []property{{"zazzles:project", "."}, {"zazzles:source", "yarn.lock"}, {"zazzles:scope", "prod"}}
			want := map[string][]property{
				"zz-git": append(slices.Clone(base), property{"zazzles:origin", "git"}, property{"zazzles:commit", "0123456789abcdef0123456789abcdef01234567"}),
				"zz-url": append(slices.Clone(base), property{"zazzles:origin", "url"}),
			}
			if !maps.EqualFunc(sources, want, slices.Equal) {
				t.Errorf("git and URL components %+v", sources)
			}
			for _, leak := range []string{"example.test", "git+", "file:", "portal:", "link:", "vendor/"} {
				if strings.Contains(text, leak) {
					t.Errorf("the SBOM holds %q", leak)
				}
			}
			if dev, _ := render("dev"); slices.ContainsFunc(dev.Components, func(c component) bool { return c.PURL == "" }) {
				t.Errorf("a production git or URL package is in the dev SBOM")
			}
		})
	}
}

// Audit 23 review r1: two git entries of one name and version with no commit are two components
// with their own references, and a project with only git or URL packages is captured, not
// "no recognized versions". A URL tarball's fragment is never written as a commit.
func TestSBOMYarnSourcesOnly(t *testing.T) {
	lock := []byte(`# yarn lockfile v1

"zz-dup@git+https://a.example.test/zz-dup.git#main":
  version "1.0.0"
  resolved "git+https://a.example.test/zz-dup.git#main"

"zz-dup@git+https://b.example.test/zz-dup.git#main":
  version "1.0.0"
  resolved "git+https://b.example.test/zz-dup.git#main"

"zz-tgz@https://downloads.example.test/zz-tgz-1.0.0.tgz":
  version "1.0.0"
  resolved "https://downloads.example.test/zz-tgz-1.0.0.tgz#4444444444444444444444444444444444444444"
`)
	declarations, err := yarnlock.Declarations{Members: []yarnlock.Member{{Dir: ".", Name: "zz-app"}}, RegistryPublic: true}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	in := Input{Project: ".", Ecosystem: "yarn", Source: "yarn.lock", Members: []string{"."}, Data: lock, Declarations: declarations}
	if err := Write(&out, "target", "", "all", []Input{in}); err != nil {
		t.Fatal(err)
	}
	var d document
	if err := json.Unmarshal(out.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	refs := map[string]bool{}
	for _, c := range d.Components {
		refs[c.Ref] = true
		if slices.ContainsFunc(c.Properties, func(p property) bool { return p.Name == "zazzles:commit" }) {
			t.Errorf("commit written for %+v", c)
		}
	}
	if len(d.Components) != 3 || len(refs) != 3 {
		t.Fatalf("components %+v", d.Components)
	}
	if label := d.Metadata.Properties[len(d.Metadata.Properties)-1].Value; !strings.HasPrefix(label, ". · yarn · yarn.lock · captured") {
		t.Errorf("input label %q", label)
	}
	if strings.Contains(out.String(), "example.test") {
		t.Error("the SBOM holds a URL")
	}
}
