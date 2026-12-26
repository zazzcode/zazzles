package maven

import (
	"context"
	"errors"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"deps.dev/util/maven"
)

// rawPOM reads the entries of a POM a second time, apart from the reader and from its types.
type rawPOM struct {
	rawPart
	Profiles []rawPart `xml:"profiles>profile"`
}

type rawPart struct {
	Declarations []struct {
		Exclusions []struct{} `xml:"exclusions>exclusion"`
	} `xml:"dependencies>dependency"`
	Management []struct {
		Scope string `xml:"scope"`
		Type  string `xml:"type"`
	} `xml:"dependencyManagement>dependencies>dependency"`
}

func (p rawPart) count(into map[kind]int) {
	into[declaration] += len(p.Declarations)
	for _, d := range p.Declarations {
		into[exclusion] += len(d.Exclusions)
	}
	for _, m := range p.Management {
		if strings.TrimSpace(m.Scope) == "import" && strings.TrimSpace(m.Type) == "pom" {
			into[bomImport]++
		} else {
			into[management]++
		}
	}
}

// checkAccounting compares what the reader accounted for with what the files hold.
func checkAccounting(t *testing.T, m *model, text func(*pom) []byte) {
	t.Helper()
	want, got := map[kind]int{}, map[kind]int{}
	for _, l := range m.layers {
		var raw rawPOM
		if err := decode(text(l.pom), &raw); err != nil {
			t.Fatal(err)
		}
		raw.count(want)
		for i, j := range l.profiles {
			if j.active {
				raw.Profiles[i].count(want)
			}
		}
	}
	check := func(e *entry) {
		if len(e.ends) != 1 {
			t.Errorf("%s: %s has the ends %q", m.pom, e, e.ends)
		}
		if named := slices.Contains(m.left, e); slices.Contains(e.ends, leftOut) != named && e.of == nil {
			t.Errorf("%s: %s is left out and not named, or named and not left out", m.pom, e)
		}
	}
	for _, e := range m.entries {
		got[e.kind]++
		check(e)
		for _, x := range e.exclusions {
			check(x)
			if e.kind == declaration {
				got[exclusion]++
			}
		}
	}
	for _, k := range []kind{declaration, management, bomImport, exclusion} {
		if got[k] != want[k] {
			t.Errorf("%s: %d entries of the kind %s, the files hold %d", m.pom, got[k], k, want[k])
		}
	}
}

func TestNothingDisappears(t *testing.T) {
	read := 0
	check := func(t *testing.T, f *fixture, file string) map[string]*model {
		t.Helper()
		models := map[string]*model{}
		r := newReader(newSource(f.registry, Options{Files: f.files}))
		r.observe = func(m *model) {
			read++
			models[m.pom.String()] = m
			checkAccounting(t, m, func(p *pom) []byte {
				if p.inTarget() {
					return f.files[p.path]
				}
				return []byte(*f.registry.saved[p.held.document()])
			})
		}
		if _, _, err := resolveFile(context.Background(), r, file, slices.Collect(maps.Keys(f.files))); err != nil {
			t.Fatal(err)
		}
		return models
	}
	probe := loadFixture(t, probeDir)
	check(t, probe, "pom.xml")
	check(t, probe, "lib/pom.xml")
	models := check(t, probe, "app/pom.xml")
	ends := map[end]int{}
	for _, e := range models["io.netty:netty-common:4.1.100.Final"].entries {
		if e.kind == declaration {
			ends[e.ends[0]]++
		}
	}
	// One declaration that netty-common repeats from its parent stays beside the parent's: the parent
	// writes its group as ${project.groupId}, and Maven merges the two POMs before it replaces
	// properties.
	if want := map[end]int{applied: 18, merged: 6}; !maps.Equal(ends, want) {
		t.Errorf("netty-common: %v, want %v", ends, want)
	}
	for name, files := range equalCases {
		f := loadFixture(t, filepath.Join("testdata", "cases", name))
		for _, file := range files {
			check(t, f, file)
		}
	}
	for _, name := range []string{"no-version", "managed-scope", "managed-exclusion"} {
		check(t, loadFixture(t, filepath.Join("testdata", "cases", name)), "pom.xml")
	}
	check(t, loadFixture(t, filepath.Join("testdata", "cases", "child-no-version")), "child/pom.xml")
	if read < 150 {
		t.Errorf("only %d readings were checked", read)
	}
}

func TestLeftOutIsNamed(t *testing.T) {
	const slf4j = `<dependency><groupId>g</groupId><artifactId>other</artifactId><version>1</version></dependency>`
	registry := registryOf(map[string]string{
		"g/other/1/other-1.pom": pomText("g:other:1", ""),
		"g/a/1/a-1.pom":         pomText("g:a:1", dependencies(needs("g:b:1"), needs("t:x:1"))),
		"g/b/1/b-1.pom":         pomText("g:b:1", ""),
		"t/x/1/x-1.pom":         pomText("t:x:1", ""),
	})
	for _, c := range []struct {
		name, body, want string
		packages         []string
	}{
		{"management entry with an unset property",
			`<dependencyManagement>` + dependencies(needs("g:a:${unset}")) + `</dependencyManagement>` + dependencies(needs("g:a:1"), slf4j),
			"pom.xml: management entry g:a: its version is ${unset}, and a property is not set", []string{"g:a@1", "g:b@1", "g:other@1", "t:x@1"}},
		{"import with an unset property",
			`<dependencyManagement>` + dependencies(`<dependency><groupId>g</groupId><artifactId>bom</artifactId><version>${unset}</version><type>pom</type><scope>import</scope></dependency>`) +
				`</dependencyManagement>` + dependencies(slf4j),
			"pom.xml: import g:bom: its version is ${unset}, and a property is not set", []string{"g:other@1"}},
		{"exclusion with an unset property",
			dependencies(excluding("g:a:1", "g:${unset}"), slf4j),
			"pom.xml: exclusion g:${unset} of g:a: a property in its name is not set", []string{"g:a@1", "g:b@1", "g:other@1", "t:x@1"}},
		{"exclusion with the project's group", dependencies(excluding("g:a:1", "${project.groupId}:x"), slf4j),
			"", []string{"g:a@1", "g:b@1", "g:other@1"}},
		{"exclusion with the project's artifact", dependencies(excluding("g:a:1", "g:${project.artifactId}"), slf4j),
			"", []string{"g:a@1", "g:other@1", "t:x@1"}},
		{"declaration with an unset name", dependencies(needs("g:${unset}:1"), slf4j),
			"pom.xml: declaration g:${unset}: a property in its name is not set", []string{"g:other@1"}},
		// Of two entries with one key, the first that states a version gives it, also an unset one.
		{"declaration that takes an unset version from management",
			`<dependencyManagement>` + dependencies(needs("g:a:${unset}"), needs("g:a:1")) + `</dependencyManagement>` +
				dependencies(`<dependency><groupId>g</groupId><artifactId>a</artifactId></dependency>`, slf4j),
			"pom.xml: declaration g:a: its version is ${unset}, and a property is not set", []string{"g:other@1"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			graph, limits, err := Resolve(context.Background(), registry, "pom.xml", one(pomText("t:b:1", c.body)))
			if err != nil {
				t.Fatal(err)
			}
			got := subjects(limits, LimitDeclarationsNotRead)
			if c.want == "" && got != nil || c.want != "" && !slices.Contains(got, c.want) {
				t.Errorf("declarations_not_read %q, want %q", got, c.want)
			}
			if packages := slices.Sorted(maps.Keys(packagesOf(graph))); !slices.Equal(packages, c.packages) {
				t.Errorf("packages %q, want %q", packages, c.packages)
			}
		})
	}
}

// A file of the project is refused only when it cannot be read as a project at all: it is no XML
// that can be parsed, its root is no project, or it holds a second root. Maven fails a build for
// many more reasons, and the resolver does not judge them: it reads the file on and says what the
// file declares. The forms here are ones that Maven refuses.
func TestFileOfTheProjectIsReadOn(t *testing.T) {
	registry := registryOf(map[string]string{"g/b/1/b-1.pom": pomText("g:b:1", "")})
	system := func(more string) string {
		return strings.Replace(scoped("g:b:1", "system"), "</dependency>", more+"</dependency>", 1)
	}
	valid := `<modelVersion>4.0.0</modelVersion><groupId>t</groupId><artifactId>t</artifactId><version>1</version>`
	for name, text := range map[string]string{
		"a declaration without an artifact": pomText("t:t:1", dependencies(`<dependency><groupId>g</groupId><version>1</version></dependency>`)),
		"a name with a space":               pomText("t:t:1", dependencies(needs("g x:b:1"))),
		"its own name with a space":         pomText("t x:t:1", ""),
		"no modelVersion":                   `<project><groupId>t</groupId><artifactId>t</artifactId><version>1</version></project>`,
		"another modelVersion":              `<project>` + strings.Replace(valid, "4.0.0", "4.1.0", 1) + `</project>`,
		"an empty version":                  pomText("t:t:1", managementOf(needs("g:b:1"))+dependencies(`<dependency><groupId>g</groupId><artifactId>b</artifactId><version></version></dependency>`)),
		"an empty type":                     pomText("t:t:1", dependencies(strings.Replace(needs("g:b:1"), "</dependency>", "<type/></dependency>", 1))),
		"system without a file":             pomText("t:t:1", dependencies(system(""))),
		"system with a relative file":       pomText("t:t:1", dependencies(system("<systemPath>lib/b.jar</systemPath>"))),
		"a file without system":             pomText("t:t:1", dependencies(strings.Replace(needs("g:b:1"), "</dependency>", "<systemPath>/b.jar</systemPath></dependency>", 1))),
		"properties in a circle":            pomText("t:t:1", `<properties><a>${b}</a><b>${a}</b></properties>`),
		"two profiles with one id":          pomText("t:t:1", `<profiles><profile><id>x</id></profile><profile><id>x</id></profile></profiles>`),
		"modules without the packaging pom": pomText("t:t:1", `<modules><module>m</module></modules>`),
		"an import with a classifier":       pomText("t:t:1", managementOf(strings.Replace(importOf("g:b:1"), "</dependency>", "<classifier>c</classifier></dependency>", 1))),
		"an attribute that Maven knows":     pomText("t:t:1", `<scm child.scm.url.inherit.append.path="false"><url>u</url></scm>`+dependencies(needs("g:b:1"))),
		"an attribute that it does not":     pomText("t:t:1", `<properties foo="1"><a xml:space="preserve">1</a></properties><dependencies xmlns="">`+needs("g:b:1")+`</dependencies>`),
		"an element that it does not know":  pomText("t:t:1", `<foo/>`+dependencies(needs("g:b:1"))),
		"an element twice":                  pomText("t:t:1", `<name>a</name><name>b</name>`+dependencies(needs("g:b:1"))),
		"a line before the declaration":     "\n<?xml version=\"1.0\"?>" + pomText("t:t:1", dependencies(needs("g:b:1"))),
		"a mark and a line before it":       "\xef\xbb\xbf\n<?xml version=\"1.0\"?>" + pomText("t:t:1", dependencies(needs("g:b:1"))),
		"a control character":               pomText("t:t:1", "<description>a \x01 b</description>"+dependencies(needs("g:b:1"))),
		"a property named like the machine's": pomText("t:t:1", `<properties><java.home>${java.home}</java.home><env.HOME>${env.HOME}</env.HOME><version>${version}</version></properties>`+
			dependencies(needs("g:b:1"))),
		"a system file below a machine's property": pomText("t:t:1", dependencies(system("<systemPath>${maven.home}/lib/b.jar</systemPath>"), system2("${file.separator}b.jar"))),
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, err := Resolve(context.Background(), registry, "pom.xml", one(text)); err != nil {
				t.Errorf("%v", err)
			}
		})
	}
	for name, c := range map[string]struct{ text, want string }{
		"no XML":             {`<project><modelVersion>4.0.0</modelVersion>`, "unexpected EOF"},
		"no project":         {`<settings/>`, "its root element is <settings>"},
		"a second root":      {pomText("t:t:1", "") + `<project/>`, "stands after the end of the project"},
		"text after the end": {pomText("t:t:1", "") + `x`, "text stands outside the project"},
		"nothing":            {``, "it holds no element"},
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := Resolve(context.Background(), registry, "pom.xml", one(c.text))
			var unresolvable *Unresolvable
			if !errors.As(err, &unresolvable) || !strings.Contains(unresolvable.Reason, c.want) {
				t.Errorf("%v", err)
			}
		})
	}
	// What the file declares is still what the graph holds: the dependency of a form is a node.
	graph, _, err := Resolve(context.Background(), registry, "pom.xml", one(pomText("t:t:1", `<properties foo="1"/>`+dependencies(system("<systemPath>${basedir}/lib/b.jar</systemPath>")))))
	if n, ok := findNode(graph, "g:b"); err != nil || !ok || n.Scope != "system" {
		t.Errorf("%v %+v", err, graph.Nodes)
	}
	// A property that names itself is passed over, as Maven does, and the model answers for version.
	graph, _, err = Resolve(context.Background(), registry, "pom.xml", one(pomText("t:t:1",
		`<properties><version>${version}</version></properties>`+dependencies(needs("g:b:${version}")))))
	if n, ok := findNode(graph, "g:b"); err != nil || !ok || n.Version != "1" {
		t.Errorf("%v %+v", err, graph.Nodes)
	}
}

// system2 is a second system dependency, for a test with two of them.
func system2(path string) string {
	return `<dependency><groupId>g</groupId><artifactId>b2</artifactId><version>1</version><scope>system</scope><systemPath>` + path + `</systemPath></dependency>`
}

// What a public parent or BOM holds cannot fail a project, wherever the project uses it.
func TestLeftOutInRegistryParentAndBOM(t *testing.T) {
	const managing = `<dependencyManagement>`
	bom := `<dependency><groupId>g</groupId><artifactId>bom</artifactId><version>1</version><type>pom</type><scope>import</scope></dependency>`
	inner := strings.Replace(bom, "<artifactId>bom<", "<artifactId>inner<", 1)
	registry := registryOf(map[string]string{
		"g/parent/1/parent-1.pom": parentText("g:parent:1", managing+dependencies(needs("g:x:${unset}"))+`</dependencyManagement>`+
			dependencies(needs("g:y:${unset}"))),
		"g/bom/1/bom-1.pom":     pomText("g:bom:1", managing+dependencies(needs("g:z:${unset}"), inner)+`</dependencyManagement>`+dependencies(needs("g:own:${unset}"))),
		"g/inner/1/inner-1.pom": pomText("g:inner:1", managing+dependencies(needs("g:v:${unset}"))+`</dependencyManagement>`),
		"g/a/1/a-1.pom":         pomText("g:a:1", ""),
	})
	body := `<parent><groupId>g</groupId><artifactId>parent</artifactId><version>1</version><relativePath/></parent>` +
		managing + dependencies(bom) + `</dependencyManagement>`
	resolve := func(declared string) []Limit {
		t.Helper()
		graph, limits, err := Resolve(context.Background(), registry, "pom.xml", one(pomText("t:t:1", body+dependencies(needs("g:a:1"), declared))))
		if err != nil {
			t.Fatal(err)
		}
		if len(graph.Nodes) != 1 {
			t.Errorf("nodes %+v", graph.Nodes)
		}
		return limits
	}
	const reason = ": its version is ${unset}, and a property is not set"
	want := []string{
		"g:bom:1: management entry g:z" + reason, "g:inner:1: management entry g:v" + reason,
		"g:parent:1: declaration g:y" + reason, "g:parent:1: management entry g:x" + reason,
	}
	limits := resolve("")
	if got := subjects(limits, LimitRegistryDeclarationsNotRead); !slices.Equal(got, want) {
		t.Errorf("registry_declarations_not_read %q", got)
	}
	if got := subjects(limits, LimitDeclarationsNotRead); got != nil {
		t.Errorf("declarations_not_read %q", got)
	}
	// A declaration of the project's own that needs such an entry is the project's.
	limits = resolve(`<dependency><groupId>g</groupId><artifactId>z</artifactId></dependency>`)
	if got := subjects(limits, LimitDeclarationsNotRead); !slices.Equal(got, []string{"pom.xml: declaration g:z" + reason}) {
		t.Errorf("declarations_not_read %q", got)
	}
}

func TestRegistryDeclarationsLeftOut(t *testing.T) {
	registry := registryOf(map[string]string{
		"g/a/1/a-1.pom": pomText("g:a:1",
			`<dependencyManagement>`+dependencies(needs("g:never:${unset}"))+`</dependencyManagement>`+
				dependencies(needs("g:followed:${unset}"), scoped("g:tested:${unset}", "test"), scoped("g:given:${unset}", "provided"),
					strings.Replace(needs("g:maybe:${unset}"), "</dependency>", "<optional>true</optional></dependency>", 1),
					excluding("g:b:1", "${unset}:x"))),
		"g/b/1/b-1.pom": pomText("g:b:1", ""),
	})
	graph, limits, err := Resolve(context.Background(), registry, "pom.xml", one(pomText("t:t:1", dependencies(needs("g:a:1")))))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"g:a:1: declaration g:followed: its version is ${unset}, and a property is not set",
		"g:a:1: exclusion ${unset}:x of g:b: a property in its name is not set",
	}
	if got := subjects(limits, LimitRegistryDeclarationsNotRead); !slices.Equal(got, want) {
		t.Errorf("registry_declarations_not_read %q", got)
	}
	if got := subjects(limits, LimitDeclarationsNotRead); got != nil {
		t.Errorf("declarations_not_read %q", got)
	}
	if len(graph.Nodes) != 2 {
		t.Errorf("nodes %+v", graph.Nodes)
	}
}

// Maven's rules for two entries with one key: the last declaration of one POM counts, a child wins
// over its parent, and an active profile wins over the main part.
func TestWhichEntryCounts(t *testing.T) {
	registry := registryOf(map[string]string{
		"g/a/1/a-1.pom": pomText("g:a:1", ""), "g/a/2/a-2.pom": pomText("g:a:2", ""), "g/a/3/a-3.pom": pomText("g:a:3", ""),
	})
	profile := `<profiles><profile><id>p</id><activation><property><name>!skip</name></property></activation>` +
		dependencies(needs("g:a:3")) + `</profile></profiles>`
	parent := parentText("t:parent:1", dependencies(needs("g:a:1")))
	child := `<parent><groupId>t</groupId><artifactId>parent</artifactId><version>1</version></parent>`
	for _, c := range []struct{ name, child, want string }{
		{"the last of one POM", pomText("t:c:1", dependencies(needs("g:a:1"), needs("g:a:2"))), "2"},
		{"the child", pomText("t:c:1", child+dependencies(needs("g:a:2"))), "2"},
		{"the parent alone", pomText("t:c:1", child), "1"},
		{"the profile", pomText("t:c:1", dependencies(needs("g:a:1"))+profile), "3"},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := map[string][]byte{"pom.xml": []byte(parent), "c/pom.xml": []byte(c.child)}
			r := newReader(newSource(registry, Options{Files: files}))
			r.observe = func(m *model) {
				if m.pom.inTarget() {
					checkAccounting(t, m, func(p *pom) []byte { return files[p.path] })
				}
			}
			graph, _, err := resolveFile(context.Background(), r, "c/pom.xml", nil)
			if err != nil {
				t.Fatal(err)
			}
			if n, _ := findNode(graph, "g:a"); n.Version != c.want {
				t.Errorf("version %q, want %q", n.Version, c.want)
			}
		})
	}
}

func TestDecodeReadsOtherCharacterSets(t *testing.T) {
	var p maven.Project
	if err := decode([]byte("<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?><project><name>Andr\xe9</name><artifactId>a</artifactId></project>"), &p); err != nil || p.ArtifactID != "a" {
		t.Errorf("%v %q", err, p.ArtifactID)
	}
	if err := decode([]byte("<project><artifactId>"), &p); err == nil {
		t.Error("a truncated file was read")
	}
}

func TestImports(t *testing.T) {
	bom := func(coordinates string, entries ...string) string {
		return pomText(coordinates, `<dependencyManagement>`+dependencies(entries...)+`</dependencyManagement>`)
	}
	const a = `<dependency><groupId>g</groupId><artifactId>a</artifactId></dependency>`
	registry := registryOf(map[string]string{
		"g/a/1/a-1.pom": pomText("g:a:1", ""), "g/a/2/a-2.pom": pomText("g:a:2", ""), "g/a/3/a-3.pom": pomText("g:a:3", ""),
		"g/one/1/one-1.pom": bom("g:one:1", needs("g:a:1")), "g/two/1/two-1.pom": bom("g:two:1", needs("g:a:2")),
		"g/outer/1/outer-1.pom": bom("g:outer:1", importOf("g:two:1")),
		"g/loop/1/loop-1.pom":   bom("g:loop:1", importOf("g:loop:1"), needs("g:a:3")),
	})
	for _, c := range []struct {
		name    string
		managed []string
		want    string
	}{
		{"the first import", []string{importOf("g:one:1"), importOf("g:two:1")}, "1"},
		{"an entry of the POM before an import", []string{importOf("g:one:1"), needs("g:a:3")}, "3"},
		{"an import of an import", []string{importOf("g:outer:1"), importOf("g:one:1")}, "2"},
		{"an import of a member", []string{importOf("t:bom:1"), importOf("g:one:1")}, "3"},
		{"an import that imports itself", []string{importOf("g:loop:1")}, "3"},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := map[string][]byte{
				"pom.xml":     []byte(pomText("t:t:1", `<dependencyManagement>`+dependencies(c.managed...)+`</dependencyManagement>`+dependencies(a))),
				"bom/pom.xml": []byte(bom("t:bom:1", needs("g:a:3"))),
			}
			graph, limits, err := Resolve(context.Background(), registry, "pom.xml", Options{Files: files, Members: []string{"pom.xml", "bom/pom.xml"}})
			if err != nil {
				t.Fatal(err)
			}
			if n, _ := findNode(graph, "g:a"); n.Version != c.want || subjects(limits, LimitDeclarationsNotRead) != nil {
				t.Errorf("version %q, want %q; limits %q", n.Version, c.want, limits)
			}
			var cycle []string
			if strings.Contains(c.managed[0], "loop") {
				cycle = []string{"g:loop:1: import g:loop: its imports form a cycle"}
			}
			if got := subjects(limits, LimitRegistryDeclarationsNotRead); !slices.Equal(got, cycle) {
				t.Errorf("registry_declarations_not_read %q", got)
			}
		})
	}
}
