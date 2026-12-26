package maven

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// The tests of this file are for the fourth review of the resolver. The forms that Maven judged
// are in the saved sets package-forms-2, package-forms-3, file-forms-2 and unread.

// An element that is written with a prefix is none of Maven's elements: Maven's reader knows no
// name spaces. In a list of properties it is a property with the name as it is written.
func TestElementWithAPrefixIsNotMavens(t *testing.T) {
	registry := registryOf(map[string]string{
		"g/x/1/x-1.pom": pomText("g:x:1", ""), "g/x/2/x-2.pom": pomText("g:x:2", ""), "g/y/2/y-2.pom": pomText("g:y:2", ""),
		// For Maven this POM has one list of dependencies and one version in its declaration.
		"g/pkg/1/pkg-1.pom": `<project xmlns:z="urn:z"><modelVersion>4.0.0</modelVersion><groupId>g</groupId><artifactId>pkg</artifactId><version>1</version>` +
			`<z:artifactId>other</z:artifactId><z:dependencies>` + needs("g:y:2") + `</z:dependencies><z:build/><build/>` +
			`<dependencies><dependency><groupId>g</groupId><artifactId>x</artifactId><version>1</version><z:version>2</z:version><z:scope>test</z:scope></dependency></dependencies></project>`,
	})
	text := `<project xmlns:z="urn:z"><modelVersion>4.0.0</modelVersion><groupId>t</groupId><artifactId>t</artifactId><version>1</version>` +
		`<properties><v>1</v><z:v>2</z:v></properties><z:properties><v>2</v></z:properties>` +
		dependencies(needs("g:x:${v}"), needs("g:y:${z:v}"), needs("g:pkg:1")) + `</project>`
	graph, limits, err := Resolve(context.Background(), registry, "pom.xml", one(text))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, n := range graph.Nodes {
		got = append(got, n.Name+"@"+n.Version+" "+n.Scope+n.Invalid)
	}
	if want := []string{"g:pkg@1 compile", "g:x@1 compile", "g:y@2 compile"}; !slices.Equal(got, want) || len(limits) != 0 {
		t.Errorf("%v %+v", got, limits)
	}
	// A project whose root has a prefix is no project for Maven, and none here.
	_, _, err = Resolve(context.Background(), registry, "pom.xml", one(`<m:project xmlns:m="http://maven.apache.org/POM/4.0.0"><m:modelVersion>4.0.0</m:modelVersion></m:project>`))
	if err == nil || !strings.Contains(err.Error(), "its root element is <m:project>") {
		t.Errorf("%v", err)
	}
}

// A circle of properties gets the same name, and leaves the same texts, on every run.
func TestCircleOfPropertiesIsTheSameOnEveryRun(t *testing.T) {
	circle := `<properties><p>${q}</p><q>${r}</q><r>${p}</r><s>${t}</s><t>${s}</t></properties>`
	registry := registryOf(map[string]string{"g/c/1/c-1.pom": pomText("g:c:1", circle), "g/b/1/b-1.pom": pomText("g:b:1", "")})
	own := pomText("t:t:1", circle+`<repositories><repository><id>r</id><url>https://${p}.example.test/${s}</url></repository></repositories>`+
		dependencies(needs("g:c:1"), needs("g:b:1")))
	var first string
	for i := range 200 {
		graph, limits, err := Resolve(context.Background(), registry, "pom.xml", one(own))
		if err != nil {
			t.Fatal(err)
		}
		got := fmt.Sprintf("%+v\n%+v", graph, limits)
		if i == 0 {
			first = got
			if n, _ := findNode(graph, "g:c"); !strings.Contains(n.Invalid, "the property p reads itself") {
				t.Errorf("%+v", n)
			}
			if at := subjects(limits, LimitRepositoriesNotContacted); len(at) != 1 || at[0] != "pom.xml: https://${p}.example.test/${s}" {
				t.Errorf("%v", at)
			}
		} else if got != first {
			t.Fatalf("run %d gives\n%s\nand the first\n%s", i, got, first)
		}
	}
}

// Nothing disappears from a file of the project. What looks like a declaration and is not read
// as one is named with its line: an element called dependency outside the lists that are read,
// and what stands in such a list and is no dependency. What a plugin holds is not the project's.
func TestUnreadDeclarationsAreNamed(t *testing.T) {
	registry := registryOf(map[string]string{"g/x/1/x-1.pom": pomText("g:x:1", ""), "g/x/2/x-2.pom": pomText("g:x:2", ""), "g/y/1/y-1.pom": pomText("g:y:1", "")})
	x, y := needs("g:x:1"), needs("g:y:1")
	plugin := func(inner string) string {
		return `<plugin><groupId>g</groupId><artifactId>p</artifactId><version>1</version>` + inner + `</plugin>`
	}
	for name, c := range map[string]struct {
		body  string
		nodes int
		want  []string // what the limit names, without the file and the line
	}{
		"a misspelt list":    {"<dependancies>" + x + "</dependancies>", 0, []string{"<dependency> in <dependancies> is no declaration that is read"}},
		"a list in capitals": {"<Dependencies>" + x + "</Dependencies>", 0, []string{"<dependency> in <Dependencies> is no declaration that is read"}},
		"a list and its item in capitals": {"<Dependencies>" + strings.ReplaceAll(x, "dependency>", "Dependency>") + "</Dependencies>", 0,
			[]string{"<Dependency> in <Dependencies> is no declaration that is read"}},
		"a list inside build":       {"<build>" + dependencies(x) + "</build>", 0, []string{"<dependency> in <dependencies> is no declaration that is read"}},
		"directly below project":    {x, 0, []string{"<dependency> in <project> is no declaration that is read"}},
		"inside another one":        {dependencies(strings.Replace(y, "</dependency>", x+"</dependency>", 1)), 1, []string{"<dependency> in <dependency> is no declaration that is read"}},
		"a misspelt item":           {dependencies(strings.ReplaceAll(x, "dependency>", "dependancy>"), y), 1, []string{"<dependancy> stands in a list of dependencies and is no dependency"}},
		"an item in capitals":       {dependencies(strings.ReplaceAll(x, "dependency>", "Dependency>"), y), 1, []string{"<Dependency> stands in a list of dependencies and is no dependency"}},
		"management without a list": {"<dependencyManagement>" + x + "</dependencyManagement>" + dependencies(y), 1, []string{"<dependency> in <dependencyManagement> is no declaration that is read"}},
		"a misspelt list in a profile": {`<profiles><profile><id>q</id><activation><activeByDefault>true</activeByDefault></activation><dependancies>` + x + `</dependancies></profile></profiles>`, 0,
			[]string{"<dependency> in <dependancies> is no declaration that is read"}},
		"a version twice": {dependencies(strings.Replace(needs("g:x:2"), "</dependency>", "<version>1</version></dependency>", 1)), 1,
			[]string{"the dependency writes <version> twice, and the last one is read"}},
		"the dependencies of a plugin": {`<build><plugins>` + plugin(dependencies(x)) + `</plugins><pluginManagement><plugins>` + plugin(dependencies(x)) + `</plugins></pluginManagement></build>` + dependencies(y), 1, nil},
		"the configuration of a plugin": {`<build><plugins>` + plugin(`<configuration><items>`+x+`</items></configuration><executions><execution><configuration>`+x+`</configuration></execution></executions>`) +
			`</plugins></build><reporting><plugins>` + plugin(`<configuration>`+x+`</configuration>`) + `</plugins></reporting>` + dependencies(y), 1, nil},
		"what is read": {managementOf(x) + dependencies(y) + `<profiles><profile><id>q</id>` + managementOf(x) + dependencies(x) + `</profile></profiles>`, 1, nil},
	} {
		t.Run(name, func(t *testing.T) {
			graph, limits, err := Resolve(context.Background(), registry, "pom.xml", one("<!-- a line -->\n"+pomText("t:t:1", c.body)))
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, subject := range subjects(limits, LimitDeclarationsNotRead) {
				text, ok := strings.CutPrefix(subject, "pom.xml: line 2: ")
				if !ok {
					t.Errorf("%q names no place", subject)
				}
				got = append(got, text)
			}
			if !slices.Equal(got, c.want) || len(graph.Nodes) != c.nodes {
				t.Errorf("%d nodes, named %q", len(graph.Nodes), got)
			}
		})
	}
	// The same in a parent of the file, which is a file of the project too.
	files := map[string][]byte{
		"pom.xml":   []byte(parentText("t:root:1", "<modules><module>m</module></modules><dependancies>"+x+"</dependancies>")),
		"m/pom.xml": []byte(pomText("t:m:1", `<parent><groupId>t</groupId><artifactId>root</artifactId><version>1</version></parent>`)),
	}
	_, limits, err := Resolve(context.Background(), registry, "m/pom.xml", Options{Files: files, Members: []string{"pom.xml", "m/pom.xml"}})
	if named := subjects(limits, LimitDeclarationsNotRead); err != nil || len(named) != 1 || !strings.HasPrefix(named[0], "pom.xml: line 1: <dependency> in <dependancies>") {
		t.Errorf("%v %q", err, named)
	}
}

// What an edge asked is what Maven's verbose tree prints as "version managed from". Maven printed
// these lines for the three projects of this test, offline, on 2026-12-26:
//
//	\- rq:top:jar:1:compile
//	   +- rq:new:jar:2:compile (version managed from 1)
//	   \- rq:same:jar:2.0:compile
//
//	+- (rq:new:jar:1:compile - omitted for conflict with 2)
//	\- rq:hard:jar:1:compile
//	   \- rq:new:jar:2:compile
//
// top needs old at 1.5, which is relocated to new at 1, and same at 1.5, which is relocated to its
// own 2.0. So for a relocated package the version that is asked is the one that the relocation
// names, and not the text of the declaration that led to it.
func TestEdgeAskedForRelocatedAndOverruled(t *testing.T) {
	relocated := func(artifact, version string) string {
		return `<distributionManagement><relocation><artifactId>` + artifact + `</artifactId><version>` + version + `</version></relocation></distributionManagement>`
	}
	registry := registryOf(map[string]string{
		"rq/top/1/top-1.pom":       pomText("rq:top:1", dependencies(needs("rq:old:1.5"), needs("rq:same:1.5"))),
		"rq/old/1.5/old-1.5.pom":   pomText("rq:old:1.5", relocated("new", "1")),
		"rq/same/1.5/same-1.5.pom": pomText("rq:same:1.5", relocated("same", "2.0")),
		"rq/same/2.0/same-2.0.pom": pomText("rq:same:2.0", ""),
		"rq/new/1/new-1.pom":       pomText("rq:new:1", ""), "rq/new/2/new-2.pom": pomText("rq:new:2", ""),
		"rq/hard/1/hard-1.pom": pomText("rq:hard:1", dependencies(needs("rq:new:[2]"))),
	})
	edges := func(body string) map[string]Edge {
		graph, _, err := Resolve(context.Background(), registry, "pom.xml", one(pomText("t:t:1", body)))
		if err != nil {
			t.Fatal(err)
		}
		found := map[string]Edge{}
		for _, e := range graph.Edges {
			found[e.From+" > "+e.To] = e
		}
		return found
	}
	managed := edges(managementOf(needs("rq:new:2")) + dependencies(needs("rq:top:1")))
	if e := managed["rq:top@1 > rq:new@2"]; e.Asked != "1" {
		t.Errorf("relocated and managed: %+v", e)
	}
	if e := managed["rq:top@1 > rq:same@2.0"]; e.Asked != "2.0" {
		t.Errorf("relocated to its own next version: %+v", e)
	}
	// A declaration of the file that a hard requirement overruled asked for its own text.
	overruled := edges(dependencies(needs("rq:new:1"), needs("rq:hard:1")))
	if e := overruled[" > rq:new@2"]; e.Asked != "1" {
		t.Errorf("overruled: %+v in %+v", e, overruled)
	}
	if e := overruled["rq:hard@1 > rq:new@2"]; e.Asked != "[2]" {
		t.Errorf("the hard requirement: %+v", e)
	}
}

// An entry whose version holds a property that is not set states no version, so a managed version
// behind it is in force and is offered.
func TestPinBehindAnEntryWithoutAReadableVersionIsOffered(t *testing.T) {
	asEJB := strings.Replace(needs("g:leaf:${unset}"), "</dependency>", "<type>ejb</type></dependency>", 1)
	registry := registryOf(map[string]string{
		"g/top/1/top-1.pom":   pomText("g:top:1", dependencies(needs("g:leaf:1"))),
		"g/leaf/1/leaf-1.pom": pomText("g:leaf:1", ""), "g/leaf/3/leaf-3.pom": pomText("g:leaf:3", ""),
	})
	files := one(pomText("t:t:1", managementOf(asEJB)+dependencies(needs("g:top:1"))))
	found, err := Explain(context.Background(), registry, "pom.xml", files)
	if err != nil {
		t.Fatal(err)
	}
	o := found.Origins[slices.IndexFunc(found.Origins, func(o Origin) bool { return o.Package == "g:leaf" })]
	if len(o.Pins) != 1 || o.Pins[0].Section != SectionManagement || o.Pins[0].Type != "" {
		t.Fatalf("pins %+v", o.Pins)
	}
	changed, err := Apply(files.Files, o.Pins[0], "3")
	if err != nil {
		t.Fatal(err)
	}
	files.Files = changed
	graph, _, err := Resolve(context.Background(), registry, "pom.xml", files)
	if n, ok := findNode(graph, "g:leaf"); err != nil || !ok || n.Version != "3" {
		t.Errorf("%v %+v", err, graph.Nodes)
	}
}

// The members of a resolution are part of what a shared store answers for: the same files with
// another list of members are another project.
func TestSharedStoreKnowsTheMembers(t *testing.T) {
	files := map[string][]byte{
		"a/pom.xml": []byte(pomText("t:a:1", dependencies(needs("t:b:1")))),
		"b/pom.xml": []byte(pomText("t:b:1", "")),
	}
	options := Options{Files: files, Members: []string{"a/pom.xml"}, Parsed: NewParsed()}
	alone, _, err := Resolve(context.Background(), registryOf(nil), "a/pom.xml", options)
	if n, ok := findNode(alone, "t:b"); err != nil || !ok || n.Missing == "" {
		t.Fatalf("a alone: %v %+v", err, alone.Nodes)
	}
	options.Members = []string{"a/pom.xml", "b/pom.xml"}
	both, _, err := Resolve(context.Background(), registryOf(nil), "a/pom.xml", options)
	if n, ok := findNode(both, "t:b"); err != nil || !ok || n.Missing != "" || !reflect.DeepEqual(both.Files, []string{"a/pom.xml", "b/pom.xml"}) {
		t.Errorf("a with b: %v %+v %v", err, both.Nodes, both.Files)
	}
}
