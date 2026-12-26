package cyclonedx

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

const root = `"metadata":{"component":{"type":"application","bom-ref":"app","group":"t","name":"app","version":"1"}}`

func lib(ref, purl string) string {
	return fmt.Sprintf(`{"type":"library","bom-ref":%q,"name":"n-%s","version":"0","purl":%q}`, ref, ref, purl)
}

func needs(ref string, on ...string) string {
	return fmt.Sprintf(`{"ref":%q,"dependsOn":["%s"]}`, ref, strings.Join(on, `","`))
}

// doc joins the parts of a document of version 1.6.
func doc(parts ...string) string {
	return `{"bomFormat":"CycloneDX","specVersion":"1.6",` + strings.Join(parts, ",") + "}"
}

func components(list ...string) string   { return `"components":[` + strings.Join(list, ",") + "]" }
func dependencies(list ...string) string { return `"dependencies":[` + strings.Join(list, ",") + "]" }

// read reads a document and checks what holds for every inventory.
func read(t *testing.T, data string) (inventory.Inventory, Report, error) {
	t.Helper()
	i, report, err := Read([]byte(data))
	if err != nil {
		var refused *Refused
		if !errors.As(err, &refused) || refused.Problem == "" {
			t.Errorf("error %#v", err)
		}
		return i, report, err
	}
	encoded, err := inventory.Encode(i)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := inventory.Decode(encoded); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte(data))
	if want := hex.EncodeToString(digest[:]); report.SHA256 != want || !slices.Equal(subjects(i, LimitSupplied), []string{want}) {
		t.Errorf("digest %s, limits %v", report.SHA256, i.Limits)
	}
	if subjects(i, LimitScopeNotSplit) == nil || i.Level != inventory.Built || len(i.Modules) != 1 {
		t.Errorf("level %s, limits %v", i.Level, i.Limits)
	}
	return i, report, nil
}

// subjects returns nil when there is no such limit.
func subjects(i inventory.Inventory, kind string) []string {
	for _, l := range i.Limits {
		if l.Kind == kind {
			return l.Subjects
		}
	}
	return nil
}

// short writes a module: each package, with * when it is direct, then each edge.
func short(i inventory.Inventory) string {
	var texts []string
	for _, p := range i.Modules[0].Packages {
		text := p.ID()
		if p.Direct {
			text += "*"
		}
		if p.Dev || p.Scope != "compile" {
			text += "?"
		}
		texts = append(texts, text)
	}
	for _, e := range i.Modules[0].Edges {
		texts = append(texts, e.From+">"+e.To)
	}
	return strings.Join(texts, " ")
}

func TestCycloneDXToInventory(t *testing.T) {
	var ten, tenNeeds []string
	tenWant := ""
	for n := range 10 {
		ten = append(ten, lib(fmt.Sprint(n), fmt.Sprintf("pkg:maven/g/a%d@1", n)))
		tenWant += fmt.Sprintf("g:a%d@1", n)
		if n == 0 {
			tenWant += "*"
			tenNeeds = append(tenNeeds, needs("app", "0"))
		} else {
			tenNeeds = append(tenNeeds, needs(fmt.Sprint(n-1), fmt.Sprint(n)))
		}
		tenWant += " "
	}
	tenWant += ">g:a0@1"
	for n := range 9 {
		tenWant += fmt.Sprintf(" g:a%d@1>g:a%d@1", n, n+1)
	}
	a, b := lib("a", "pkg:maven/g/a@1"), lib("b", "pkg:maven/g/b@2")
	for _, c := range []struct {
		title, data, want string
		notMaven          []string
		paths             bool
		report            Report // the counts
	}{
		{title: "ten packages", data: doc(root, components(ten...), dependencies(tenNeeds...)), want: tenWant, paths: true, report: Report{Components: 10}},
		{title: "others are left out", data: doc(root, components(a, `{"type":"library","bom-ref":"x","name":"x"}`, lib("y", "pkg:npm/%40s/y@1"), b),
			dependencies(needs("app", "a", "x"), needs("x", "b"), needs("a", "y"))),
			want: "g:a@1* g:b@2 >g:a@1", notMaven: []string{"n-y@0", "x"}, paths: true, report: Report{Components: 4, Dropped: 3, NoPath: 1}},
		{title: "two classifiers", data: doc(root, components(a, b, lib("a2", "pkg:maven/g/a@1?classifier=tests&type=jar")),
			dependencies(needs("app", "a2"), needs("a2", "b", "a"), needs("a", "b"))),
			want: "g:a@1* g:b@2 >g:a@1 g:a@1>g:b@2", paths: true, report: Report{Components: 3, Merged: 1}},
		{title: "two versions", data: doc(root, components(lib("a2", "pkg:maven/g/a@2"), a), dependencies(needs("app", "a", "a2"))),
			want: "g:a@1* g:a@2* >g:a@1 >g:a@2", paths: true, report: Report{Components: 2}},
		{title: "no dependencies", data: doc(root, components(b, a)), want: "g:a@1 g:b@2", report: Report{Components: 2, NoPath: 2}},
		{title: "no root", data: doc(components(a, b), dependencies(needs("a", "b"))), want: "g:a@1 g:b@2", report: Report{Components: 2, NoPath: 2}},
		{title: "a root without a reference", data: doc(`"metadata":{"component":{"name":"app"}}`, components(a, b), dependencies(needs("", "a"), needs("a", "b"))),
			want: "g:a@1 g:b@2", report: Report{Components: 2, NoPath: 2}},
		{title: "no edge from the root", data: doc(root, components(a, b), dependencies(needs("a", "b"))), want: "g:a@1 g:b@2", report: Report{Components: 2, NoPath: 2}},
		{title: "unknown references", data: doc(root, components(a), dependencies(needs("app", "a", "none"), needs("other", "a"))),
			want: "g:a@1* >g:a@1", paths: true, report: Report{Components: 1, Unknown: 2}},
		{title: "a cycle, and one through the project", data: doc(root, components(a, b), dependencies(needs("app", "a", "a"), needs("a", "b"), needs("b", "a", "app"))),
			want: "g:a@1* g:b@2 >g:a@1 g:a@1>g:b@2 g:b@2> g:b@2>g:a@1", paths: true, report: Report{Components: 2}},
		{title: "the project among its components", data: doc(root, components(lib("app", "pkg:maven/t/app@1"), a), dependencies(needs("app", "a"))),
			want: "g:a@1* >g:a@1", paths: true, report: Report{Components: 1}},
		{title: "components inside a component", data: doc(root, components(`{"bom-ref":"f","name":"f","type":"file","components":[`+a+`]}`), dependencies(needs("app", "a"))),
			want: "g:a@1* >g:a@1", notMaven: []string{"f"}, paths: true, report: Report{Components: 2}},
		{title: "two others with one name", data: doc(root, components(a, `{"name":"x"}`, `{"name":"x"}`)), want: "g:a@1", notMaven: []string{"x", "x"},
			report: Report{Components: 3, NoPath: 1}},
		{title: "forms of a package URL", data: doc(root, components(lib("1", "PKG:Maven/g/a@1#sub"), lib("2", "pkg://maven/g/b@2%2B3"), lib("3", "pkg:maven/g/c"))),
			want: "g:a@1 g:b@2+3 g:c@0", report: Report{Components: 3, NoPath: 3}},
		{title: "package URLs that name no version of a package", data: doc(root, components(a, lib("1", "pkg:maven/a@1"), lib("2", "pkg:maven/g/a/b@1"),
			lib("3", "pkg:maven/g/a@%5B1,2)"), lib("4", "pkg:maven/g/%2e%2e%2fa@1"), lib("5", "pkg:maven/g/a@%zz"), lib("6", "pkg:maven/g/a@$%7Bv%7D"), lib("7", "maven/g/a@1"))),
			want: "g:a@1", notMaven: []string{"n-1@0", "n-2@0", "n-3@0", "n-4@0", "n-5@0", "n-6@0", "n-7@0"}, report: Report{Components: 8, NoPath: 1}},
		{title: "fields that are not read", data: doc(root, components(a), `"x":{"y":[1,null]}`, `"vulnerabilities":"no","externalReferences":[{"url":"https://example.test"}]`),
			want: "g:a@1", report: Report{Components: 1, NoPath: 1}},
		{title: "a byte order mark", data: "\ufeff" + doc(root, components(a)), want: "g:a@1", report: Report{Components: 1, NoPath: 1}},
	} {
		t.Run(c.title, func(t *testing.T) {
			i, report, err := read(t, c.data)
			if err != nil {
				t.Fatal(err)
			}
			if got := short(i); got != c.want {
				t.Errorf("%s\nand not\n%s", got, c.want)
			}
			if got := subjects(i, LimitNotMaven); !slices.Equal(got, c.notMaven) || len(report.LeftOut) != len(c.notMaven) {
				t.Errorf("left out %q, %v", got, report.LeftOut)
			}
			if unknown := subjects(i, LimitPathsUnknown) != nil; unknown == c.paths {
				t.Errorf("paths_unknown is %v", unknown)
			}
			got := Report{Components: report.Components, Merged: report.Merged, Dropped: report.Dropped, Unknown: report.Unknown, NoPath: report.NoPath}
			if fmt.Sprint(got) != fmt.Sprint(c.report) {
				t.Errorf("report %+v and not %+v", got, c.report)
			}
		})
	}
}

func TestProjectAndReasons(t *testing.T) {
	i, report, err := read(t, doc(root, components(lib("a", "pkg:maven/g/a@1"), `{"name":"x"}`, lib("y", "pkg:npm/y@1"), lib("z", "pkg:maven/z@1"))))
	if err != nil || i.Modules[0].Name != "t:app" || i.Modules[0].Version != "1" || report.SpecVersion != "1.6" {
		t.Errorf("%+v %+v %v", i.Modules, report, err)
	}
	if want := []LeftOut{{"x", NoPackageURL}, {"n-y@0", OtherType}, {"n-z@0", Unusable}}; !slices.Equal(report.LeftOut, want) {
		t.Errorf("%v", report.LeftOut)
	}
	i, _, err = read(t, doc(`"metadata":{"component":{"bom-ref":"r","name":"/Users/someone/work/app","version":"C:\\builds\\7"}}`, components(lib("a", "pkg:maven/g/a@1"))))
	if err != nil || i.Modules[0].Name != "app" || i.Modules[0].Version != "7" {
		t.Errorf("%+v %v", i.Modules, err)
	}
}

func TestRefused(t *testing.T) {
	a := components(lib("a", "pkg:maven/g/a@1"))
	for title, c := range map[string]struct {
		data string
		want Problem
	}{
		"empty":                 {"", NotJSON},
		"XML":                   {`<bom xmlns="http://cyclonedx.org/schema/bom/1.6"/>`, NotJSON},
		"cut off":               {`{"bomFormat":"CycloneDX","specVersion":"1.6","components":[`, NotJSON},
		"text after it":         {doc(a) + "x", NotJSON},
		"a field twice":         {doc(a, a), NotJSON},
		"a list":                {"[]", NotCycloneDX},
		"null":                  {"null", NotCycloneDX},
		"another format":        {`{"bomFormat":"SPDX","specVersion":"1.6"}`, NotCycloneDX},
		"SPDX":                  {`{"spdxVersion":"SPDX-2.3","components":7}`, NotCycloneDX},
		"a format of no text":   {`{"bomFormat":1,"specVersion":"1.6"}`, NotCycloneDX},
		"components of no list": {doc(`"components":{}`), NotCycloneDX},
		"version 1.3":           {`{"bomFormat":"CycloneDX","specVersion":"1.3",` + a + "}", UnknownVersion},
		"version 2.0":           {`{"bomFormat":"CycloneDX","specVersion":"2.0",` + a + "}", UnknownVersion},
		"no version":            {`{"bomFormat":"CycloneDX",` + a + "}", UnknownVersion},
		"no component":          {doc(root), NoMavenPackage},
		"only npm":              {doc(root, components(lib("a", "pkg:npm/a@1"))), NoMavenPackage},
		"too large":             {doc(a) + strings.Repeat(" ", MaxSize), TooLarge},
	} {
		t.Run(title, func(t *testing.T) {
			i, _, err := read(t, c.data)
			var refused *Refused
			if !errors.As(err, &refused) || refused.Problem != c.want || i.Modules != nil {
				t.Errorf("error %v, want %s", err, c.want)
			}
		})
	}
	for _, version := range []string{"1.4", "1.5", "1.6", "1.7"} {
		if _, _, err := read(t, `{"bomFormat":"CycloneDX","specVersion":"`+version+`",`+a+"}"); err != nil {
			t.Errorf("%s: %v", version, err)
		}
	}
}

// Short references can stand for many edges between long names.
func TestTooManyEdges(t *testing.T) {
	data := doc(root, components(lib("a", "pkg:maven/g/a@1"), lib("b", "pkg:maven/g/b@1")),
		`"dependencies":[{"ref":"a","dependsOn":["b"`+strings.Repeat(`,"b"`, maxEdges)+`]}]`)
	_, _, err := read(t, data)
	var refused *Refused
	if !errors.As(err, &refused) || refused.Problem != TooLarge {
		t.Errorf("error %v", err)
	}
}

func TestNamesThatGoIntoSubjects(t *testing.T) {
	for name, want := range map[string]string{
		"@angular/core":                    "@angular/core",
		"/Users/someone/lib/x.jar":         "x.jar",
		`C:\Users\someone\x.jar`:           "x.jar",
		"~/x.jar":                          "x.jar",
		"jar:file:/home/someone/x.jar":     "x.jar",
		"from C:/Users/someone/x.jar":      "x.jar",
		"/":                                "",
		"a\n\t b":                          "a b",
		strings.Repeat("é", maxName):       strings.Repeat("é", maxName/2) + "…",
		"org.example":                      "org.example",
		"file:///home/someone/x.jar":       "x.jar",
		"built in (/home/someone/project)": "project)",
	} {
		if got := clean(name); got != want {
			t.Errorf("clean(%q) is %q and not %q", name, got, want)
		}
	}
	if got := componentName(component{}); got == "" {
		t.Error("a component without a name has no words")
	}
	list := []string{lib("a", "pkg:maven/g/a@1")}
	for n := range model.MaxSubjects + 5 {
		list = append(list, fmt.Sprintf(`{"name":"x%04d"},{"name":"x%04d"}`, n, n))
	}
	i, report, err := read(t, doc(components(list...)))
	if err != nil {
		t.Fatal(err)
	}
	names, left := subjects(i, LimitNotMaven), 2*(model.MaxSubjects+5)
	if len(names) != model.MaxSubjects+1 || names[model.MaxSubjects] != model.MoreSubjects(left-model.MaxSubjects) || len(report.LeftOut) != left {
		t.Errorf("%d subjects, the last is %q; %d left out", len(names), names[len(names)-1], len(report.LeftOut))
	}
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// The document that a real Gradle build wrote, without the fields that are not read.
func TestGradleBuild(t *testing.T) {
	i, report, err := read(t, fixture(t, "gradle.json"))
	if err != nil {
		t.Fatal(err)
	}
	m, direct := i.Modules[0], 0
	for _, p := range m.Packages {
		if p.Direct {
			direct++
		}
	}
	if len(m.Packages) != 110 || len(m.Edges) != 210 || direct != 19 || m.Name != "work" || m.Version != "" ||
		report.Merged+len(report.LeftOut)+report.Dropped+report.Unknown+report.NoPath != 0 {
		t.Errorf("%s %s: %d packages, %d edges, %d direct, %+v", m.Name, m.Version, len(m.Packages), len(m.Edges), direct, report)
	}
}

// Maven's own document and the inventory that the resolver wrote for the same project.
func TestMavenBuildEqualsTheResolver(t *testing.T) {
	built, _, err := read(t, fixture(t, "maven.json"))
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := inventory.Decode([]byte(fixture(t, "maven-resolved.json")))
	if err != nil {
		t.Fatal(err)
	}
	// The document has no scopes and no requirements.
	module := &resolved.Modules[0]
	for n := range module.Packages {
		module.Packages[n].Scope, module.Packages[n].Dev = "compile", false
	}
	if got, want := short(built), short(resolved); got != want || len(module.Packages) != 78 || built.Modules[0].Name != module.Name || built.Modules[0].Version != module.Version {
		t.Errorf("%s\nand not\n%s", got, want)
	}
}

// Whatever the document holds, there is no panic, and an inventory can be written.
func FuzzRead(f *testing.F) {
	f.Add([]byte(doc(root, components(lib("a", "pkg:maven/g/a@1"), lib("b", "pkg:npm/b@1")), dependencies(needs("app", "a"), needs("a", "b", "app")))))
	f.Add([]byte(doc(components(`{"purl":"pkg:maven/g/a@1","components":[{"purl":"pkg:maven//@"}]}`))))
	f.Add([]byte(`{"bomFormat":"CycloneDX","specVersion":"1.6","metadata":null,"components":[null],"dependencies":[null]}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		i, _, err := Read(data)
		if err != nil {
			return
		}
		first, err := inventory.Encode(i)
		if err != nil {
			t.Fatal(err)
		}
		again, _, _ := Read(data)
		if second, _ := inventory.Encode(again); !bytes.Equal(first, second) {
			t.Fatal("two readings differ")
		}
	})
}
