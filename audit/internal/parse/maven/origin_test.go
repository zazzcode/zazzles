package maven

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func (f *fixture) explain(t *testing.T, file string) Explanation {
	t.Helper()
	explanation, err := Explain(context.Background(), f.registry, file, Options{Files: f.files, Members: f.sortedFiles()})
	if err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	return explanation
}

func (e Explanation) of(t *testing.T, name string) Origin {
	t.Helper()
	i := slices.IndexFunc(e.Origins, func(o Origin) bool { return o.Package == name })
	if i < 0 {
		t.Fatalf("%s has no origin", name)
	}
	return e.Origins[i]
}

// brief writes a value on one line.
func brief(v Value) string {
	text := v.File + " " + v.Section
	if v.Profile != "" {
		text += "[" + v.Profile + "]"
	}
	text += " " + v.Name
	if v.Text != "" {
		text += " " + v.Text
	}
	if v.Artifact != v.Name {
		text += " (" + v.Artifact + ")"
	}
	if v.Own {
		text += " own"
	}
	return text
}

func checkOrigin(t *testing.T, o Origin, raise string, pins ...string) {
	t.Helper()
	got := "none: " + o.Reason
	if o.Raise != nil {
		got = brief(*o.Raise)
	}
	if got != raise {
		t.Errorf("%s: raise %s\nwant %s", o.Package, got, raise)
	}
	var offered []string
	for _, p := range o.Pins {
		offered = append(offered, brief(p))
	}
	if !slices.Equal(offered, pins) {
		t.Errorf("%s: pins %q\nwant %q", o.Package, offered, pins)
	}
}

const (
	codec      = "commons-codec:commons-codec"
	httpclient = "org.apache.httpcomponents:httpclient"
)

func TestOrigins(t *testing.T) {
	const (
		tomcat  = "org.apache.tomcat.embed:tomcat-embed-core"
		managed = "pom.xml dependencyManagement "
	)
	var runs [2][]byte
	for run := range runs {
		for _, c := range []struct {
			name, file, pkg, raise string
			line                   int
			pins                   []string
		}{
			{"pin-transitive", "pom.xml", codec, "pom.xml dependencies " + httpclient + " 4.5.13", 15, []string{managed + codec + " own"}},
			{"declared-beats-managed", "pom.xml", codec, "pom.xml dependencies " + codec + " 1.11 own", 15, nil},
			{"project-property", "pom.xml", codec, "pom.xml properties codec.version 1.11 (" + codec + ") own", 10, nil},
			{"project-property", "pom.xml", "commons-io:commons-io", "pom.xml properties io.version 2.11.0 (commons-io:commons-io) own", 11, nil},
			{"parent-property", "pom.xml", tomcat, "pom.xml parent org.springframework.boot:spring-boot-starter-parent 2.3.1.RELEASE", 7,
				[]string{"pom.xml properties tomcat.version (" + tomcat + ") own", managed + tomcat + " own"}},
			{"import-property", "pom.xml", tomcat, managed + "org.springframework.boot:spring-boot-dependencies 2.3.1.RELEASE", 16, []string{managed + tomcat + " own"}},
			{"two-imports", "pom.xml", "com.fasterxml.jackson.core:jackson-databind", managed + "com.fasterxml.jackson:jackson-bom 2.10.5", 16,
				[]string{managed + "com.fasterxml.jackson.core:jackson-databind own"}},
			{"modules", "a/pom.xml", codec, "a/pom.xml dependencies " + httpclient + " 4.5.13", 19, []string{managed + codec + " own", "a/" + managed + codec + " own"}},
			{"modules", "c/pom.xml", codec, "c/pom.xml dependencies " + httpclient + " 4.5.13", 15, []string{"c/" + managed + codec + " own"}},
			{"modules", "e/pom.xml", codec, "a/pom.xml dependencies " + httpclient + " 4.5.13", 19, []string{"e/" + managed + codec + " own"}},
			{"managed-bringer", "pom.xml", codec, managed + httpclient + " 4.3.6", 16, []string{managed + codec + " own"}},
			{"parent-import-property", "pom.xml", "com.fasterxml.jackson.core:jackson-databind", "pom.xml parent org.springframework.boot:spring-boot-starter-parent 2.3.1.RELEASE", 7,
				[]string{"pom.xml properties jackson-bom.version (com.fasterxml.jackson:jackson-bom)", managed + "com.fasterxml.jackson.core:jackson-databind own"}},
			{"modules", "d/pom.xml", "t.c38.modules:a", "none: it is a module of the project", 0, nil},
			{"root-property", "b/pom.xml", codec, "pom.xml properties codec.version 1.11 (" + codec + ") own", 15, nil},
			{"raise-bringer", "pom.xml", codec, "pom.xml dependencies " + httpclient + " 4.3.6", 15, []string{managed + codec + " own"}},
		} {
			f := loadVariant(t, c.name, "before")
			explanation := f.explain(t, c.file)
			o := explanation.of(t, c.pkg)
			t.Run(c.name+"/"+moduleOf(c.file)+"/"+c.pkg, func(t *testing.T) {
				checkOrigin(t, o, c.raise, c.pins...)
				if o.Raise == nil {
					return
				}
				lines := strings.Split(string(f.files[o.Raise.File]), "\n")
				if line := lines[o.Raise.Line-1]; !strings.Contains(line, ">"+o.Raise.Text+"<") || o.Raise.Line != c.line {
					t.Errorf("line %d is %q", o.Raise.Line, line)
				}
			})
			data, err := json.Marshal(explanation)
			if err != nil {
				t.Fatal(err)
			}
			runs[run] = append(runs[run], data...)
		}
	}
	if !bytes.Equal(runs[0], runs[1]) {
		t.Error("two runs differ")
	}
}

// A value to raise is one that Apply can change, and so is each value to add.
func TestEveryPackageHasAnOrigin(t *testing.T) {
	fixtures := []*fixture{loadFixture(t, probeDir)}
	for name := range equalCases {
		fixtures = append(fixtures, loadFixture(t, filepath.Join("testdata", "cases", name)))
	}
	for name := range readEdits(t) {
		fixtures = append(fixtures, loadVariant(t, name, "before"))
	}
	origins := 0
	for _, f := range fixtures {
		for _, file := range f.sortedFiles() {
			graph, _ := f.mustResolve(t, file)
			explanation := f.explain(t, file)
			names := map[string]bool{}
			for _, n := range graph.Nodes {
				names[n.Name] = true
			}
			if len(names) != len(explanation.Origins) {
				t.Errorf("%s %s: %d packages, %d origins", f.dir, file, len(names), len(explanation.Origins))
			}
			for _, o := range explanation.Origins {
				origins++
				if !names[o.Package] || (o.Raise == nil) == (o.Reason == "") {
					t.Errorf("%s %s: %+v", f.dir, file, o)
				}
				values := o.Pins
				if o.Raise != nil {
					values = append(slices.Clone(values), *o.Raise)
				}
				for _, v := range values {
					if _, err := Apply(f.files, v, "9"); err != nil {
						t.Errorf("%s %s: %s: %v", f.dir, file, o.Package, err)
					}
				}
			}
		}
	}
	if origins < 150 {
		t.Errorf("only %d origins", origins)
	}
}

// Only the modules that read a changed file can change.
func TestReadsBoundATrial(t *testing.T) {
	modules := loadVariant(t, "modules", "before")
	for file, want := range map[string][]string{"e/pom.xml": {"a/pom.xml", "e/pom.xml", "pom.xml"}, "c/pom.xml": {"c/pom.xml"}, "pom.xml": {"pom.xml"}} {
		if got := modules.explain(t, file).Reads; !slices.Equal(got, want) {
			t.Errorf("%s read %q", file, got)
		}
	}
	_, importing := small(t, map[string]string{"g/x/1/x-1.pom": pomText("g:x:1", "")}, map[string]string{
		"pom.xml":     pomText("t:t:1", managing(importOf("t:own:1"))+dependencies(unversionedX)),
		"own/pom.xml": pomText("t:own:1", managing(needs("g:x:1"))),
	}, "pom.xml", "g:x")
	if got := importing.explain(t, "pom.xml").Reads; !slices.Equal(got, []string{"own/pom.xml", "pom.xml"}) {
		t.Errorf("with an imported module: read %q", got)
	}
	skipped := 0
	for name, variants := range readEdits(t) {
		before := loadVariant(t, name, "before")
		for variant, list := range variants {
			after := loadVariant(t, name, "before")
			after.files = applyAll(t, after.files, list)
			for _, file := range before.sortedFiles() {
				reads := before.explain(t, file).Reads
				if slices.ContainsFunc(list, func(e edit) bool { return slices.Contains(reads, e.File) }) {
					continue
				}
				skipped++
				graph, limits := before.mustResolve(t, file)
				changed, changedLimits := after.mustResolve(t, file)
				if !reflect.DeepEqual(graph, changed) || !reflect.DeepEqual(limits, changedLimits) {
					t.Errorf("%s/%s: %s changed and did not read the file", name, variant, file)
				}
			}
		}
	}
	if skipped < 10 {
		t.Errorf("only %d modules were skipped", skipped)
	}
}

// small explains one package of a project of small files.
func small(t *testing.T, documents, files map[string]string, file, name string) (Origin, *fixture) {
	t.Helper()
	f := &fixture{files: map[string][]byte{}, registry: &countingRegistry{Registry: registryOf(documents), saved: SavedRegistry{}}}
	for path, text := range files {
		f.files[path] = []byte(text)
	}
	return f.explain(t, file).of(t, name), f
}

func managing(list ...string) string {
	return `<dependencyManagement>` + dependencies(list...) + `</dependencyManagement>`
}

func properties(name, value string) string {
	return fmt.Sprintf("<properties><%s>%s</%s></properties>", name, value, name)
}

func parentOf(coordinates string) string {
	c := strings.SplitN(coordinates, ":", 3)
	return `<parent><groupId>` + c[0] + `</groupId><artifactId>` + c[1] + `</artifactId><version>` + c[2] + `</version></parent>`
}

const unversionedX = `<dependency><groupId>g</groupId><artifactId>x</artifactId></dependency>`

// A version that no file of the project writes gives a reason, and the resolution is as before.
func TestValuesOutsideTheFiles(t *testing.T) {
	documents := map[string]string{"g/x/1.2/x-1.2.pom": pomText("g:x:1.2", ""), "g/y/1/y-1.pom": pomText("g:y:1", "")}
	mixed := `<properties><a>1</a><b>2</b></properties>`
	o, f := small(t, documents, map[string]string{"pom.xml": pomText("t:t:1", mixed+dependencies(needs("g:x:${a}.${b}"), needs("g:y:1"), needs("g:z:${revision}")))}, "pom.xml", "g:x")
	checkOrigin(t, o, "none: its version is ${a}.${b} in pom.xml, which is more than one property")
	graph, limits := f.mustResolve(t, "pom.xml")
	if got := packagesOf(graph); !maps.Equal(got, map[string]string{"g:x@1.2": "compile", "g:y@1": "compile"}) {
		t.Errorf("packages %v", got)
	}
	want := []string{"pom.xml: declaration g:z: its version is ${revision}, and a property is not set"}
	if got := subjects(limits, LimitDeclarationsNotRead); !slices.Equal(got, want) {
		t.Errorf("declarations_not_read %q", got)
	}
	// A package that such a declaration brings in is not in the graph, so it has no origin. A
	// parent whose version nobody writes is found at its path.
	o, _ = small(t, documents, map[string]string{
		"pom.xml":   pomText("t:r:1", dependencies(needs("g:x:1.2"))),
		"m/pom.xml": strings.Replace(pomText("t:m:1", parentOf("t:r:${revision}")), "<version>1</version>", "", 1),
	}, "m/pom.xml", "g:x")
	checkOrigin(t, o, "pom.xml dependencies g:x 1.2 own")
}

// Forms of the walk that the cases of real Maven do not hold. They state which text is found; the
// trial of the caller says what a change of it does.
func TestWalkBackToTheProject(t *testing.T) {
	x := pomText("g:x:1", "")
	for _, c := range []struct {
		name      string
		documents map[string]string
		files     map[string]string
		file      string
		pkg       string
		raise     string
		pins      []string
	}{
		{"the nearest package on the way that management sets",
			map[string]string{"g/x/1/x-1.pom": x, "g/near/1/near-1.pom": pomText("g:near:1", dependencies(needs("g:x:1"))), "g/far/1/far-1.pom": pomText("g:far:1", dependencies(needs("g:near:0")))},
			map[string]string{"pom.xml": pomText("t:t:1", managing(needs("g:near:1"))+dependencies(needs("g:far:1")))}, "pom.xml", "g:x",
			"pom.xml dependencyManagement g:near 1", []string{"pom.xml dependencyManagement g:x own"}},
		{"a registry entry that reads a property of the project",
			map[string]string{"g/x/1/x-1.pom": x, "g/p/1/p-1.pom": pomText("g:p:1", properties("x.version", "0")+managing(needs("g:x:${x.version}")))},
			map[string]string{"pom.xml": pomText("t:t:1", parentOf("g:p:1")+properties("x.version", "1")+dependencies(unversionedX))}, "pom.xml", "g:x",
			"pom.xml properties x.version 1 (g:x) own", nil},
		{"a declaration that reads a property of a registry parent",
			map[string]string{"g/x/1/x-1.pom": x, "g/p/1/p-1.pom": pomText("g:p:1", properties("x.version", "1"))},
			map[string]string{"pom.xml": pomText("t:t:1", parentOf("g:p:1")+dependencies(needs("g:x:${x.version}")))}, "pom.xml", "g:x",
			"pom.xml dependencies g:x ${x.version} own", []string{"pom.xml properties x.version (g:x) own"}},
		{"an import of the project that reads a property of a registry parent",
			map[string]string{"g/x/1/x-1.pom": x, "g/p/1/p-1.pom": pomText("g:p:1", properties("bom", "1")), "g/b/1/b-1.pom": pomText("g:b:1", managing(needs("g:x:1")))},
			map[string]string{"pom.xml": pomText("t:t:1", parentOf("g:p:1")+managing(importOf("g:b:${bom}"))+dependencies(unversionedX))}, "pom.xml", "g:x",
			"pom.xml dependencyManagement g:b ${bom}", []string{"pom.xml properties bom (g:b)", "pom.xml dependencyManagement g:x own"}},
		{"a property inside a BOM, which the project cannot set",
			map[string]string{"g/x/1/x-1.pom": x, "g/b/1/b-1.pom": pomText("g:b:1", properties("x.version", "1")+managing(needs("g:x:${x.version}")))},
			map[string]string{"pom.xml": pomText("t:t:1", managing(importOf("g:b:1"))+dependencies(unversionedX))}, "pom.xml", "g:x",
			"pom.xml dependencyManagement g:b 1", []string{"pom.xml dependencyManagement g:x own"}},
		{"a package that a bringer with such a property brings in",
			map[string]string{"g/x/1/x-1.pom": x, "g/near/1/near-1.pom": pomText("g:near:1", dependencies(needs("g:x:1"))), "g/p/1/p-1.pom": pomText("g:p:1", properties("near", "1")+managing(needs("g:near:${near}")))},
			map[string]string{"pom.xml": pomText("t:t:1", parentOf("g:p:1")+dependencies(`<dependency><groupId>g</groupId><artifactId>near</artifactId></dependency>`))}, "pom.xml", "g:x",
			"pom.xml parent g:p 1", []string{"pom.xml properties near (g:near)", "pom.xml dependencyManagement g:x own"}},
		{"a declaration that a registry parent holds",
			map[string]string{"g/x/1/x-1.pom": x, "g/p/1/p-1.pom": pomText("g:p:1", dependencies(needs("g:x:1")))},
			map[string]string{"pom.xml": pomText("t:t:1", parentOf("g:p:1"))}, "pom.xml", "g:x",
			"pom.xml parent g:p 1", nil},
		{"a registry parent above another file",
			map[string]string{"g/x/1/x-1.pom": x, "g/p/1/p-1.pom": pomText("g:p:1", managing(needs("g:x:1")))},
			map[string]string{"pom.xml": pomText("t:r:1", parentOf("g:p:1")), "m/pom.xml": pomText("t:m:1", parentOf("t:r:1")+dependencies(unversionedX))}, "m/pom.xml", "g:x",
			"pom.xml parent g:p 1", []string{"pom.xml dependencyManagement g:x own", "m/pom.xml dependencyManagement g:x own"}},
		{"an import inside a registry parent",
			map[string]string{"g/x/1/x-1.pom": x, "g/p/1/p-1.pom": pomText("g:p:1", properties("bom", "1")+managing(importOf("g:b:${bom}"))), "g/b/1/b-1.pom": pomText("g:b:1", managing(needs("g:x:1")))},
			map[string]string{"pom.xml": pomText("t:t:1", parentOf("g:p:1")+dependencies(unversionedX))}, "pom.xml", "g:x",
			"pom.xml parent g:p 1", []string{"pom.xml properties bom (g:b)", "pom.xml dependencyManagement g:x own"}},
		{"an import that a module holds",
			map[string]string{"g/x/1/x-1.pom": x, "g/b/1/b-1.pom": pomText("g:b:1", managing(needs("g:x:1")))},
			map[string]string{"pom.xml": pomText("t:t:1", managing(importOf("t:own:1"))+dependencies(unversionedX)), "own/pom.xml": pomText("t:own:1", managing(importOf("g:b:1")))}, "pom.xml", "g:x",
			"own/pom.xml dependencyManagement g:b 1", []string{"pom.xml dependencyManagement g:x own"}},
		{"a property that names a property, set in an active profile",
			map[string]string{"g/x/1/x-1.pom": x},
			map[string]string{"pom.xml": pomText("t:t:1", `<properties><a>${b}</a><b>0</b></properties><profiles><profile><id>on</id><activation><property><name>!off</name></property></activation>`+properties("b", "1")+`</profile></profiles>`+dependencies(needs("g:x:${a}")))}, "pom.xml", "g:x",
			"pom.xml properties[on] b 1 (g:x) own", nil},
		{"the property of the project's own version",
			map[string]string{"g/x/1/x-1.pom": x},
			map[string]string{"pom.xml": pomText("t:t:1", dependencies(needs("g:x:${project.version}")))}, "pom.xml", "g:x",
			"none: its version is ${project.version} in pom.xml, which is the project's own", nil},
		{"a name that holds a property",
			map[string]string{"t/x/1/x-1.pom": pomText("t:x:1", "")},
			map[string]string{"pom.xml": pomText("t:t:1", dependencies(needs("${project.groupId}:x:1")))}, "pom.xml", "t:x",
			"pom.xml dependencies ${project.groupId}:x 1 (t:x) own", nil},
		{"two entries with one name",
			map[string]string{"g/x/1/x-1.pom": x},
			map[string]string{"pom.xml": pomText("t:t:1", dependencies(needs("g:x:1"), strings.Replace(needs("g:x:1"), "</dependency>", "<classifier>c</classifier></dependency>", 1)))}, "pom.xml", "g:x",
			"none: pom.xml: dependencies g:x: the section holds it 2 times", nil},
		{"a managed entry with a mixed text",
			map[string]string{"g/x/1.0/x-1.0.pom": pomText("g:x:1.0", "")},
			map[string]string{"pom.xml": pomText("t:t:1", properties("a", "1")+managing(needs("g:x:${a}.0"))+dependencies(unversionedX))}, "pom.xml", "g:x",
			"none: its version is ${a}.0 in pom.xml, which is more than one property", nil},
		{"a package that others need by its old name, which management sets",
			map[string]string{"g/x/1/x-1.pom": x, "g/far/1/far-1.pom": pomText("g:far:1", dependencies(needs("g:old:0"))),
				"g/old/1/old-1.pom": pomText("g:old:1", `<distributionManagement><relocation><artifactId>x</artifactId></relocation></distributionManagement>`)},
			map[string]string{"pom.xml": pomText("t:t:1", managing(needs("g:old:1"))+dependencies(needs("g:far:1")))}, "pom.xml", "g:x",
			"pom.xml dependencyManagement g:old 1", nil},
		{"a relocated package",
			map[string]string{"g/x/1/x-1.pom": x, "g/old/1/old-1.pom": pomText("g:old:1", `<distributionManagement><relocation><artifactId>x</artifactId></relocation></distributionManagement>`)},
			map[string]string{"pom.xml": pomText("t:t:1", dependencies(needs("g:old:1")))}, "pom.xml", "g:x",
			"pom.xml dependencies g:old 1", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			o, _ := small(t, c.documents, c.files, c.file, c.pkg)
			checkOrigin(t, o, c.raise, c.pins...)
		})
	}
}

func TestExplainFailsAsResolve(t *testing.T) {
	files := map[string][]byte{"pom.xml": []byte(pomText("t:t:1", parentOf("g:gone:1")))}
	options := Options{Files: files, Members: []string{"pom.xml"}}
	_, _, want := Resolve(context.Background(), registryOf(nil), "pom.xml", options)
	explanation, err := Explain(context.Background(), registryOf(nil), "pom.xml", options)
	if !reflect.DeepEqual(err, want) || err == nil || explanation.Origins != nil {
		t.Errorf("%v, Resolve gives %v", err, want)
	}
}
