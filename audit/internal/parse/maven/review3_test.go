package maven

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// The tests of this file are for the third review of the resolver. The forms of POMs that Maven
// judged are in the saved sets package-forms, file-forms, attributes, exact and parent-paths.

// A range such as [1.0] names one version. Maven takes it as it is written and never asks which
// versions exist: a package that no list names resolves, and the registry's other spelling of the
// version is not taken.
func TestOneVersionInBracketsIsNotARange(t *testing.T) {
	registry := registryOf(map[string]string{
		"g/private/1/private-1.pom":   pomText("g:private:1", dependencies(needs("g:b:[1.0]"))), // no list of versions
		"g/b/1.0/b-1.0.pom":           pomText("g:b:1.0", ""),
		"g/b/1.0.0/b-1.0.0.pom":       pomText("g:b:1.0.0", dependencies(needs("g:other:1"))),
		"g/b/maven-metadata.xml":      metadata("1.0.0"),
		"g/up/3/up-3.pom":             parentText("g:up:3", dependencies(needs("g:b:[1.0,1.0]"))),
		"g/ranged/1/ranged-1.pom":     pomText("g:ranged:1", ""),
		"g/ranged/maven-metadata.xml": metadata("1"),
	})
	parent := `<parent><groupId>g</groupId><artifactId>up</artifactId><version>[3]</version><relativePath/></parent>`
	graph, _, err := Resolve(context.Background(), registry, "pom.xml", one(pomText("t:t:1", parent+dependencies(needs("g:private:[1]"), needs("g:ranged:[1,2)")))))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, n := range graph.Nodes {
		got = append(got, n.Name+"@"+n.Version+n.Missing)
	}
	if want := []string{"g:b@1.0", "g:private@1", "g:ranged@1"}; !slices.Equal(got, want) {
		t.Errorf("%v", got)
	}
}

// The files that a graph names are the same on every run, sorted, and clean paths of the target,
// also when a module names its parent by a path with a backslash or with steps that cancel out.
func TestFilesOfAGraphAreTheSameOnEveryRun(t *testing.T) {
	registry := registryOf(map[string]string{"g/b/1/b-1.pom": pomText("g:b:1", "")})
	inherit := func(relativePath string) string {
		return `<parent><groupId>t</groupId><artifactId>root</artifactId><version>1</version><relativePath>` + relativePath + `</relativePath></parent>`
	}
	files := map[string][]byte{
		"pom.xml":        []byte(parentText("t:root:1", `<modules><module>m1</module><module>m2</module><module>sub\m3</module></modules>`+managementOf(needs("g:b:1")))),
		"m1/pom.xml":     []byte(pomText("t:m1:1", inherit(`..\pom.xml`))),
		"m2/pom.xml":     []byte(pomText("t:m2:1", inherit(`./../m1/../pom.xml`))),
		"sub/m3/pom.xml": []byte(pomText("t:m3:1", inherit(`..\..`)+dependencies(needs("t:m1:1"), needs("t:m2:1"), unversioned("g:b")))),
	}
	members := []string{"pom.xml", "m1/pom.xml", "m2/pom.xml", "sub/m3/pom.xml"}
	var first Graph
	for i := range 50 {
		graph, _, err := Resolve(context.Background(), registry, "sub/m3/pom.xml", Options{Files: files, Members: members})
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = graph
		} else if !reflect.DeepEqual(graph, first) {
			t.Fatalf("run %d gives\n%+v\nand the first\n%+v", i, graph, first)
		}
	}
	if want := []string{"m1/pom.xml", "m2/pom.xml", "pom.xml", "sub/m3/pom.xml"}; !slices.Equal(first.Files, want) {
		t.Errorf("files %q", first.Files)
	}
	if n, ok := findNode(first, "g:b"); !ok || n.Version != "1" {
		t.Errorf("the parent's management was not read: %+v", first.Nodes)
	}
	// The links of a file say the same: a module and a parent with a backslash.
	links, err := ReadLinks(files["pom.xml"])
	if err != nil || !slices.Equal(links.Modules, []string{"m1", "m2", "sub/m3"}) {
		t.Errorf("%v %q", err, links.Modules)
	}
	if links, err := ReadLinks(files["m1/pom.xml"]); err != nil || links.Parent != "../pom.xml" {
		t.Errorf("%v %q", err, links.Parent)
	}
}

// A managed version is offered only in a file where it would be the one in force. Each form here
// is a project in which the version of g:leaf, which g:top brings in, could be pinned in the root
// or in the module; where another entry wins, the pin is not offered there. Where a file of the
// project writes the version already, that entry is the value to raise and no pin is offered.
func TestPinIsOfferedOnlyWhereItIsInForce(t *testing.T) {
	registry := registryOf(map[string]string{
		"g/top/1/top-1.pom":   pomText("g:top:1", dependencies(needs("g:leaf:1"))),
		"g/leaf/1/leaf-1.pom": pomText("g:leaf:1", ""), "g/leaf/2/leaf-2.pom": pomText("g:leaf:2", ""), "g/leaf/3/leaf-3.pom": pomText("g:leaf:3", ""),
		"g/leaf/maven-metadata.xml": metadata("1", "2", "3"),
	})
	inherit := `<parent><groupId>t</groupId><artifactId>root</artifactId><version>1</version></parent>`
	noVersion := `<dependency><groupId>g</groupId><artifactId>leaf</artifactId><exclusions><exclusion><groupId>g</groupId><artifactId>none</artifactId></exclusion></exclusions></dependency>`
	asEJB := strings.Replace(needs("g:leaf:2"), "</dependency>", "<type>ejb</type></dependency>", 1)
	profile := func(body string) string {
		return `<profiles><profile><id>on</id><activation><activeByDefault>true</activeByDefault></activation>` + body + `</profile></profiles>`
	}
	for name, c := range map[string]struct {
		root, module string
		pins         []string // the files in which a managed version is offered
		raise        string   // the file whose entry is raised, where the project writes the version
	}{
		"nothing manages it":                      {"", "", []string{"pom.xml", "m/pom.xml"}, ""},
		"the module has an entry without version": {"", managementOf(noVersion), []string{"m/pom.xml"}, ""},
		"an active profile of the module manages": {"", profile(managementOf(needs("g:leaf:2"))), []string{}, "m/pom.xml"},
		"an active profile of the root manages":   {profile(managementOf(needs("g:leaf:2"))), "", []string{}, "pom.xml"},
		"the root manages its other type":         {managementOf(asEJB), "", []string{}, "pom.xml"},
		"the module manages its other type":       {"", managementOf(asEJB), []string{}, "m/pom.xml"},
	} {
		t.Run(name, func(t *testing.T) {
			files := map[string][]byte{
				"pom.xml":   []byte(parentText("t:root:1", "<modules><module>m</module></modules>"+c.root)),
				"m/pom.xml": []byte(pomText("t:m:1", inherit+c.module+dependencies(needs("g:top:1")))),
			}
			options := Options{Files: files, Members: []string{"pom.xml", "m/pom.xml"}}
			found, err := Explain(context.Background(), registry, "m/pom.xml", options)
			if err != nil {
				t.Fatal(err)
			}
			o := found.Origins[slices.IndexFunc(found.Origins, func(o Origin) bool { return o.Package == "g:leaf" })]
			offered := []string{}
			for _, pin := range o.Pins {
				if pin.Section != SectionManagement {
					continue
				}
				offered = append(offered, pin.File)
				// What is offered moves the package.
				changed, err := Apply(files, pin, "3")
				if err != nil {
					t.Fatal(err)
				}
				options.Files = changed
				graph, _, err := Resolve(context.Background(), registry, "m/pom.xml", options)
				if n, ok := findNode(graph, "g:leaf"); err != nil || !ok || n.Version != "3" {
					t.Errorf("the pin in %s gives %+v, %v", pin.File, graph.Nodes, err)
				}
			}
			if !slices.Equal(offered, c.pins) {
				t.Errorf("offered in %v, want %v; raise %+v", offered, c.pins, o.Raise)
			}
			// Where no pin is offered, the entry that wins is the value to raise, and raising it moves
			// the package.
			if c.raise == "" {
				return
			}
			if o.Raise == nil || o.Raise.File != c.raise {
				t.Fatalf("raise %+v", o.Raise)
			}
			changed, err := Apply(files, *o.Raise, "3")
			if err != nil {
				t.Fatal(err)
			}
			options.Files = changed
			graph, _, err := Resolve(context.Background(), registry, "m/pom.xml", options)
			if n, ok := findNode(graph, "g:leaf"); err != nil || !ok || n.Version != "3" {
				t.Errorf("the raise gives %+v, %v", graph.Nodes, err)
			}
		})
	}
}

// A new managed version goes into the entry of its own file only. Here the management holds an
// entry for the tests of g:leaf without a version; the version for the JAR is a new entry.
func TestNewManagedVersionKeepsToItsFile(t *testing.T) {
	tests := `<dependency><groupId>g</groupId><artifactId>leaf</artifactId><classifier>tests</classifier></dependency>`
	files := map[string][]byte{"pom.xml": []byte(pomText("t:t:1", managementOf(tests)))}
	changed, err := Apply(files, Value{File: "pom.xml", Section: SectionManagement, Name: "g:leaf"}, "2")
	if err != nil {
		t.Fatal(err)
	}
	if text := string(changed["pom.xml"]); !strings.Contains(text, tests) || strings.Count(text, "<artifactId>leaf</artifactId>") != 2 {
		t.Errorf("%s", text)
	}
	changed, err = Apply(files, Value{File: "pom.xml", Section: SectionManagement, Name: "g:leaf", Classifier: "tests"}, "2")
	if text := string(changed["pom.xml"]); err != nil || strings.Count(text, "<artifactId>leaf</artifactId>") != 1 || !strings.Contains(text, "<classifier>tests</classifier><version>2</version>") {
		t.Errorf("%v %s", err, text)
	}
	twice := []byte(pomText("t:t:1", dependencies(`<dependency><groupId>g</groupId><artifactId>leaf</artifactId><version>1</version><version>1</version></dependency>`)))
	if _, err := Apply(map[string][]byte{"pom.xml": twice}, Value{File: "pom.xml", Section: SectionDependencies, Name: "g:leaf", Text: "1"}, "2"); err == nil || !strings.Contains(err.Error(), "twice") {
		t.Errorf("%v", err)
	}
}

// A package that others bring in as two files has a managed version for each of them.
func TestSecondFileOfAPackageHasItsOwnPin(t *testing.T) {
	linux := strings.Replace(needs("g:leaf:1"), "</dependency>", "<classifier>linux</classifier></dependency>", 1)
	registry := registryOf(map[string]string{
		"g/top/1/top-1.pom":   pomText("g:top:1", dependencies(needs("g:leaf:1"), linux)),
		"g/leaf/1/leaf-1.pom": pomText("g:leaf:1", ""),
	})
	o := originOf(t, registry, pomText("t:t:1", dependencies(needs("g:top:1"))), "g:leaf")
	var files []string
	for _, pin := range o.Pins {
		files = append(files, pin.Type+"/"+pin.Classifier)
	}
	slices.Sort(files)
	if !slices.Equal(files, []string{"/", "/linux"}) {
		t.Errorf("pins %+v", o.Pins)
	}
}

// The POM of a package that imports a BOM by a property that is not set: Maven looks for the BOM
// under that text and fails the build. The package is marked as missing that BOM, like one whose
// parent the registry does not hold, and keeps no dependencies.
func TestImportByUnsetPropertyIsMissing(t *testing.T) {
	bom := `<dependency><groupId>g</groupId><artifactId>bom</artifactId><version>${nope}</version><type>pom</type><scope>import</scope></dependency>`
	registry := registryOf(map[string]string{
		"g/a/1/a-1.pom": pomText("g:a:1", managementOf(bom)+dependencies(needs("g:b:1"))),
		"g/b/1/b-1.pom": pomText("g:b:1", ""),
	})
	graph, _, err := Resolve(context.Background(), registry, "pom.xml", one(pomText("t:t:1", dependencies(needs("g:a:1")))))
	if n, ok := findNode(graph, "g:a"); err != nil || !ok || n.Missing != "g:bom:${nope}" || len(graph.Nodes) != 1 {
		t.Errorf("%v %+v", err, graph.Nodes)
	}
}

// The coordinates of the members are found once for all resolutions of the same files. With a
// property in every version, each one needs its parents merged; without the shared answer every
// module would merge every other one again.
func TestMembersAreNamedOnceForAllResolutions(t *testing.T) {
	const count = 600
	files := map[string][]byte{}
	members := []string{"pom.xml"}
	var modules strings.Builder
	for i := range count {
		name := fmt.Sprintf("m%d", i)
		fmt.Fprintf(&modules, "<module>%s</module>", name)
		files[name+"/pom.xml"] = []byte(`<project><modelVersion>4.0.0</modelVersion><parent><groupId>t</groupId><artifactId>root</artifactId><version>${revision}</version></parent><artifactId>` + name + `</artifactId></project>`)
		members = append(members, name+"/pom.xml")
	}
	files["pom.xml"] = []byte(`<project><modelVersion>4.0.0</modelVersion><groupId>t</groupId><artifactId>root</artifactId><version>${revision}</version><packaging>pom</packaging>` +
		`<properties><revision>1</revision></properties><modules>` + modules.String() + `</modules></project>`)
	options := Options{Files: files, Members: members, Parsed: NewParsed()}
	// Two readers of the same files get one answer, and not two that are equal.
	var answers []uintptr
	for range 2 {
		r := newReader(newSource(registryOf(nil), options))
		if err := r.findMembers(context.Background(), members); err != nil {
			t.Fatal(err)
		}
		answers = append(answers, reflect.ValueOf(r.source.members).Pointer())
	}
	if answers[0] != answers[1] || len(options.Parsed.members) != 1 {
		t.Errorf("the members were named %d times", len(options.Parsed.members))
	}
	start := time.Now()
	for _, member := range members {
		if _, _, err := Resolve(context.Background(), registryOf(nil), member, options); err != nil {
			t.Fatal(err)
		}
	}
	if spent := time.Since(start); spent > 10*time.Second {
		t.Errorf("%d modules took %v", count, spent)
	}
	// Another set of files is another answer: the same store serves a changed project.
	changed, err := Apply(files, Value{File: "pom.xml", Section: SectionProperties, Name: "revision", Text: "1"}, "2")
	if err != nil {
		t.Fatal(err)
	}
	options.Files = changed
	graph, _, err := Resolve(context.Background(), registryOf(nil), "m0/pom.xml", options)
	if err != nil || graph.Version != "2" || len(options.Parsed.members) != 2 {
		t.Errorf("%v %s, %d answers", err, graph.Version, len(options.Parsed.members))
	}
}

// Maven applies the first version that the management states for a file of a package, whatever
// type the entry is written with. Here the root manages the JAR of g:leaf, and a package brings
// the JAR in as an EJB: a new entry for the EJB in the root would stand behind the one that is
// there and change nothing, so it is offered in the module only. In the module an active profile
// holds an entry for another package without a version: a new entry for that package in the
// module's main part would lose its place to it, and is offered nowhere.
func TestPinBehindAnotherEntryIsNotOffered(t *testing.T) {
	asEJB := strings.Replace(needs("g:leaf:1"), "</dependency>", "<type>ejb</type></dependency>", 1)
	client := strings.Replace(needs("g:leaf:1"), "</dependency>", "<type>ejb-client</type></dependency>", 1)
	registry := registryOf(map[string]string{
		"g/top/1/top-1.pom":   pomText("g:top:1", dependencies(asEJB, needs("g:other:1"))),
		"g/leaf/1/leaf-1.pom": pomText("g:leaf:1", ""), "g/leaf/2/leaf-2.pom": pomText("g:leaf:2", ""), "g/leaf/3/leaf-3.pom": pomText("g:leaf:3", ""),
		"g/other/1/other-1.pom": pomText("g:other:1", ""), "g/other/3/other-3.pom": pomText("g:other:3", ""),
	})
	held := `<profiles><profile><id>on</id><activation><activeByDefault>true</activeByDefault></activation>` +
		managementOf(`<dependency><groupId>g</groupId><artifactId>other</artifactId><scope>runtime</scope></dependency>`) + `</profile></profiles>`
	files := map[string][]byte{
		"pom.xml": []byte(parentText("t:root:1", "<modules><module>m</module></modules>"+managementOf(needs("g:leaf:2")))),
		"m/pom.xml": []byte(pomText("t:m:1", `<parent><groupId>t</groupId><artifactId>root</artifactId><version>1</version></parent>`+
			held+dependencies(needs("g:top:1"), client))),
	}
	options := Options{Files: files, Members: []string{"pom.xml", "m/pom.xml"}}
	found, err := Explain(context.Background(), registry, "m/pom.xml", options)
	if err != nil {
		t.Fatal(err)
	}
	origin := func(name string) Origin {
		return found.Origins[slices.IndexFunc(found.Origins, func(o Origin) bool { return o.Package == name })]
	}
	if n, ok := findNode(found.Graph, "g:other"); !ok || n.Scope != "runtime" {
		t.Fatalf("%+v", found.Graph.Nodes)
	}
	if pins := origin("g:other").Pins; len(pins) != 0 {
		t.Errorf("pins of g:other %+v", pins)
	}
	pins := origin("g:leaf").Pins
	if len(pins) != 1 || pins[0].File != "m/pom.xml" || pins[0].Type != "ejb" {
		t.Fatalf("pins of g:leaf %+v", pins)
	}
	changed, err := Apply(files, pins[0], "3")
	if err != nil {
		t.Fatal(err)
	}
	options.Files = changed
	graph, _, err := Resolve(context.Background(), registry, "m/pom.xml", options)
	if err != nil || !slices.ContainsFunc(graph.Nodes, func(n Node) bool { return n.Name == "g:leaf" && n.Version == "3" }) {
		t.Errorf("%v %+v", err, graph.Nodes)
	}
}
