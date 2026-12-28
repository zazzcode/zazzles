package maven

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"
)

func managementOf(list ...string) string {
	return `<dependencyManagement>` + dependencies(list...) + `</dependencyManagement>`
}

func unversioned(name string) string {
	return `<dependency><groupId>` + name[:1] + `</groupId><artifactId>` + name[2:] + `</artifactId></dependency>`
}

func originOf(t *testing.T, registry Registry, text, name string) Origin {
	t.Helper()
	found, err := Explain(context.Background(), registry, "pom.xml", one(text))
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(found.Origins, func(o Origin) bool { return o.Package == name })
	if i < 0 {
		t.Fatalf("%s has no origin in %+v", name, found.Origins)
	}
	return found.Origins[i]
}

// A value says which version it stands for now, with the properties of its model replaced.
func TestValueInUse(t *testing.T) {
	registry := registryOf(map[string]string{
		"g/x/1.5/x-1.5.pom": pomText("g:x:1.5", ""), "g/x/3.0/x-3.0.pom": pomText("g:x:3.0", ""),
		"g/x/maven-metadata.xml": metadata("1.5", "3.0"),
		"g/up/1/up-1.pom": pomText("g:up:1", `<packaging>pom</packaging><properties><p>3.0</p><x.version>${p}</x.version></properties>`+
			managementOf(needs("g:x:${x.version}"))),
	})
	up := `<parent><groupId>g</groupId><artifactId>up</artifactId><version>1</version><relativePath/></parent>`
	for _, c := range []struct {
		name, body  string
		raise       string // the version that the value to raise stands for
		pinProperty string // the version that the property pin stands for, when there is one
	}{
		{"a version", dependencies(needs("g:x:1.5")), "1.5", ""},
		{"a property of the file", `<properties><v>1.5</v></properties>` + dependencies(needs("g:x:${v}")), "1.5", ""},
		{"a property that reads another one", `<properties><w>1.5</w><v>${w}</v></properties>` + dependencies(needs("g:x:${v}")), "1.5", ""},
		{"a range", dependencies(needs("g:x:[1.5,3.0]")), "", ""},
		{"a property of a parent in the registry", up + dependencies(unversioned("g:x")), "1", "3.0"},
	} {
		t.Run(c.name, func(t *testing.T) {
			o := originOf(t, registry, pomText("t:t:1", c.body), "g:x")
			if o.Raise == nil || o.Raise.InUse != c.raise {
				t.Errorf("raise %+v, want in use %q (%s)", o.Raise, c.raise, o.Reason)
			}
			for _, pin := range o.Pins {
				want := ""
				if pin.Section == SectionProperties {
					want = c.pinProperty
				}
				if pin.InUse != want {
					t.Errorf("pin %+v, want in use %q", pin, want)
				}
			}
			if c.pinProperty != "" && !slices.ContainsFunc(o.Pins, func(v Value) bool { return v.Section == SectionProperties }) {
				t.Errorf("no property pin in %+v", o.Pins)
			}
		})
	}
}

// Management sets more than a version. A pin with a version only takes the place of the entry, so
// Maven then applies neither its scope nor its exclusions. A pin carries them in Keep, and Apply
// writes them into the new entry.
func TestPinKeepsWhatManagementSets(t *testing.T) {
	registry := registryOf(map[string]string{
		"g/top/1/top-1.pom": pomText("g:top:1", dependencies(needs("g:a:1.0"))),
		"g/a/1.0/a-1.0.pom": pomText("g:a:1.0", dependencies(needs("g:b:1"))),
		"g/a/1.1/a-1.1.pom": pomText("g:a:1.1", dependencies(needs("g:b:1"))),
		"g/b/1/b-1.pom":     pomText("g:b:1", ""),
		"g/bom/1/bom-1.pom": pomText("g:bom:1", `<packaging>pom</packaging>`+managementOf(
			`<dependency><groupId>g</groupId><artifactId>a</artifactId><version>1.0</version><scope>runtime</scope>`+
				`<exclusions><exclusion><groupId>g</groupId><artifactId>b</artifactId></exclusion></exclusions></dependency>`)),
	})
	text := pomText("t:t:1", managementOf(importOf("g:bom:1"))+dependencies(needs("g:top:1")))
	resolve := func(files map[string][]byte) map[string]string {
		graph, _, err := Resolve(context.Background(), registry, "pom.xml", Options{Files: files, Members: []string{"pom.xml"}})
		if err != nil {
			t.Fatal(err)
		}
		return packagesOf(graph)
	}
	files := one(text).Files
	if got, want := resolve(files), map[string]string{"g:top@1": "compile", "g:a@1.0": "runtime"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("before: %v", got)
	}
	o := originOf(t, registry, text, "g:a")
	if want := (&Managed{Scope: "runtime", Exclusions: []string{"g:b"}}); !reflect.DeepEqual(o.Managed, want) {
		t.Fatalf("managed %+v", o.Managed)
	}
	if top := originOf(t, registry, text, "g:top"); top.Managed != nil {
		t.Errorf("g:top: managed %+v", top.Managed)
	}
	pin := o.Pins[slices.IndexFunc(o.Pins, func(v Value) bool { return v.Section == SectionManagement })]
	if !reflect.DeepEqual(pin.Keep, o.Managed) {
		t.Fatalf("the pin keeps %+v", pin.Keep)
	}
	kept, err := Apply(files, pin, "1.1")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := resolve(kept), map[string]string{"g:top@1": "compile", "g:a@1.1": "runtime"}; !reflect.DeepEqual(got, want) {
		t.Errorf("a pin that keeps scope and exclusions: %v\n%s", got, kept["pom.xml"])
	}
	pin.Keep = nil
	bare, err := Apply(files, pin, "1.1")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := resolve(bare), map[string]string{"g:top@1": "compile", "g:a@1.1": "compile", "g:b@1": "compile"}; !reflect.DeepEqual(got, want) {
		t.Errorf("a pin with a version only: %v", got)
	}
}

// An explanation holds the graph and the limits of the same resolution.
func TestExplanationHoldsTheGraph(t *testing.T) {
	f := loadFixture(t, probeDir)
	graph, limits := f.mustResolve(t, "app/pom.xml")
	found, err := Explain(context.Background(), f.registry, "app/pom.xml", Options{Files: f.files, Members: slices.Collect(maps.Keys(f.files))})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(found.Graph, graph) || !reflect.DeepEqual(found.Limits, limits) || len(graph.Nodes) != 30 {
		t.Errorf("the explanation holds another graph: %d nodes, %d limits", len(found.Graph.Nodes), len(found.Limits))
	}
}

// The reviewer's project e0: the root manages httpclient with an exclusion and commons-codec with
// the scope test, and the module app inherits both. Two managed versions are added to app. Maven's
// trees say what follows: with a version only (the project e1) the excluded package is back and
// the scope is compile; with what the pins keep (e0-kept) only the versions change.
func TestPinUnderInheritedManagementKeepsScopeAndExclusion(t *testing.T) {
	const (
		client = "org.apache.httpcomponents:httpclient"
		codec  = "commons-codec:commons-codec"
	)
	set := readOracleSet(t, filepath.Join("testdata", "oracle", "pins.json.gz"))
	files := map[string][]byte{}
	for name, text := range set.Cases["e0"].Files {
		files[name] = []byte(text)
	}
	members := slices.Sorted(maps.Keys(files))
	r := newReader(newSource(set.Registry, Options{Files: files}))
	found, err := resolveWith(context.Background(), r, "app/pom.xml", members)
	if err != nil {
		t.Fatal(err)
	}
	x := newExplainer(context.Background(), found, files)
	pins := map[string]Value{}
	for _, n := range x.nearestFirst {
		pins[n.artifact.name] = Value{File: "app/pom.xml", Section: SectionManagement, Name: n.artifact.name, Keep: x.keptIn("app/pom.xml", n)}
	}
	if keep := pins[client].Keep; keep == nil || keep.Scope != "" || !slices.Equal(keep.Exclusions, []string{"commons-logging:commons-logging"}) {
		t.Errorf("httpclient keeps %+v", keep)
	}
	if keep := pins[codec].Keep; keep == nil || keep.Scope != "test" || keep.Exclusions != nil {
		t.Errorf("commons-codec keeps %+v", keep)
	}
	for _, c := range []struct {
		maven string // the project for which Maven printed the expected trees
		kept  bool
	}{{"e0-kept", true}, {"e1", false}} {
		changed := files
		for _, change := range []struct{ name, to string }{{client, "4.5.14"}, {codec, "1.15"}} {
			pin := pins[change.name]
			if !c.kept {
				pin.Keep = nil
			}
			if changed, err = Apply(changed, pin, change.to); err != nil {
				t.Fatal(err)
			}
		}
		after := &oracleCase{Files: map[string]string{}}
		for name, data := range changed {
			after.Files[name] = string(data)
		}
		for _, file := range members {
			want := set.Cases[c.maven].Trees[file]
			if got := compareModule(set.Registry, after, map[string]*pom{}, file, &want); !got.equal {
				t.Errorf("%s, %s: %s", c.maven, file, got.detail)
			}
		}
	}
}

// A graph names every file of the target that decided it: a parent that is no module and has
// another name, a BOM and a module of the project. A member that the file does not need is not named.
func TestGraphNamesTheFilesItRead(t *testing.T) {
	relative := loadCase(t, "relative-parent")
	for file, want := range map[string][]string{
		"child/pom.xml":  {"child/pom.xml", "parent/pom.xml"},
		"child2/pom.xml": {"child2/pom.xml", "parent/pom.xml"},
	} {
		if graph, _ := relative.mustResolve(t, file); !slices.Equal(graph.Files, want) {
			t.Errorf("%s: files %q", file, graph.Files)
		}
	}

	registry := registryOf(map[string]string{"g/b/1/b-1.pom": pomText("g:b:1", "")})
	files := map[string][]byte{
		"pom.xml": []byte(`<project><modelVersion>4.0.0</modelVersion><parent><groupId>t</groupId><artifactId>base</artifactId><version>1</version>` +
			`<relativePath>parent/base.xml</relativePath></parent><artifactId>app</artifactId>` +
			dependencies(needs("t:lib:1"), unversioned("g:b")) + `</project>`),
		"parent/base.xml": []byte(pomText("t:base:1", `<packaging>pom</packaging>`+managementOf(importOf("t:bom:1")))),
		"bom/pom.xml":     []byte(pomText("t:bom:1", `<packaging>pom</packaging>`+managementOf(needs("g:b:1")))),
		"lib/pom.xml":     []byte(pomText("t:lib:1", "")),
		"other/pom.xml":   []byte(pomText("t:other:1", dependencies(needs("g:b:1")))),
	}
	options := Options{Files: files, Members: []string{"pom.xml", "bom/pom.xml", "lib/pom.xml", "other/pom.xml"}}
	graph, _, err := Resolve(context.Background(), registry, "pom.xml", options)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"bom/pom.xml", "lib/pom.xml", "parent/base.xml", "pom.xml"}; !slices.Equal(graph.Files, want) {
		t.Errorf("files %q, want %q", graph.Files, want)
	}
	if got := packagesOf(graph); len(got) != 2 || got["g:b@1"] != "compile" {
		t.Errorf("packages %v", got)
	}
	found, err := Explain(context.Background(), registry, "pom.xml", options)
	if err != nil || !slices.Equal(found.Graph.Files, graph.Files) {
		t.Errorf("the explanation: %v %q", err, found.Graph.Files)
	}
}

// Maven passes over a byte order mark and reads UTF-16. The mark stays when a value is changed, and
// a UTF-16 file is read and not changed.
func TestMarksAndUTF16(t *testing.T) {
	registry := registryOf(map[string]string{"g/b/1/b-1.pom": pomText("g:b:1", ""), "g/b/2/b-2.pom": pomText("g:b:2", "")})
	text := pomText("t:t:1", dependencies(needs("g:b:1")))
	wide := []byte{0xFF, 0xFE}
	for _, unit := range utf16.Encode([]rune(`<?xml version="1.0" encoding="UTF-16"?>` + text)) {
		wide = append(wide, byte(unit), byte(unit>>8))
	}
	for name, data := range map[string][]byte{"a mark": append([]byte{0xEF, 0xBB, 0xBF}, text...), "UTF-16": wide} {
		options := Options{Files: map[string][]byte{"pom.xml": data}, Members: []string{"pom.xml"}}
		found, err := Explain(context.Background(), registry, "pom.xml", options)
		if err != nil || len(found.Graph.Nodes) != 1 || found.Origins[0].Raise == nil && name != "UTF-16" {
			t.Fatalf("%s: %v %+v", name, err, found.Graph.Nodes)
		}
		if name == "UTF-16" {
			// No value is offered that Apply would refuse.
			_, err := Apply(options.Files, Value{File: "pom.xml", Section: SectionDependencies, Name: "g:b", Text: "1"}, "2")
			var refused *NotApplied
			if !errors.As(err, &refused) || !strings.Contains(refused.Reason, "UTF-16") || found.Origins[0].Raise != nil || !strings.Contains(found.Origins[0].Reason, "UTF-16") {
				t.Errorf("%s: %v %+v", name, err, found.Origins[0])
			}
			continue
		}
		changed, err := Apply(options.Files, *found.Origins[0].Raise, "2")
		if err != nil || !bytes.Equal(changed["pom.xml"], bytes.Replace(data, []byte("<version>1</version><scope>"), []byte("<version>2</version><scope>"), 1)) {
			t.Errorf("%s: %v\n%s", name, err, changed["pom.xml"])
		}
	}
	for text, want := range map[string]string{
		pomText("t:t:1", "") + "<dependencies/>": "the element <dependencies> stands after the end of the project",
		pomText("t:t:1", "") + " more":           "text stands outside the project",
		"<html/>":                                "its root element is <html> and not <project>",
		"  ":                                     "it holds no element",
	} {
		_, _, err := Resolve(context.Background(), registry, "pom.xml", one(text))
		var unresolvable *Unresolvable
		if !errors.As(err, &unresolvable) || !strings.Contains(unresolvable.Reason, want) {
			t.Errorf("%q: %v", text, err)
		}
	}
}

// caseOf returns the files of a saved project and the registry of its set.
func caseOf(t *testing.T, set, name string) (map[string][]byte, *oracleSet) {
	t.Helper()
	saved := readOracleSet(t, filepath.Join("testdata", "oracle", set+".json.gz"))
	found := saved.Cases[name]
	if found == nil {
		t.Fatalf("the set %s holds no project %s", set, name)
	}
	return found.bytes(), saved
}

// sameBelow reports whether a file resolves to what Maven printed below the root of another
// project: the same dependencies at the same places.
func sameBelow(t *testing.T, saved *oracleSet, files map[string][]byte, maven string) {
	t.Helper()
	r := newReader(newSource(saved.Registry, Options{Files: files}))
	found, err := resolveWith(context.Background(), r, "pom.xml", []string{"pom.xml"})
	if err != nil {
		t.Fatal(err)
	}
	want, got := saved.Cases[maven].Trees["pom.xml"].lines("", nil), treeOf(found).lines("", nil)
	if len(want) < 2 || !slices.Equal(got[1:], want[1:]) {
		t.Errorf("Maven has for %s\n%s\nthe resolver has\n%s", maven, strings.Join(want, "\n"), strings.Join(got, "\n"))
	}
}

// A value names the file of its entry. Maven's trees for the changed projects are the expected
// values: a managed version reaches a package with a classifier only with that classifier; an
// entry that sets a scope and no version takes the version; of two declarations of one package
// each is raised by its type.
func TestValueNamesTheFileOfItsEntry(t *testing.T) {
	t.Run("a pin for a classifier", func(t *testing.T) {
		files, saved := caseOf(t, "pins", "clspin-before")
		found, err := Explain(context.Background(), saved.Registry, "pom.xml", Options{Files: files, Members: []string{"pom.xml"}})
		if err != nil {
			t.Fatal(err)
		}
		o := found.Origins[slices.IndexFunc(found.Origins, func(o Origin) bool { return o.Package == "nz:cl" })]
		if len(o.Pins) != 1 || o.Pins[0].Classifier != "linux" || o.Pins[0].Type != "" {
			t.Fatalf("pins %+v", o.Pins)
		}
		with, err := Apply(files, o.Pins[0], "2")
		if err != nil {
			t.Fatal(err)
		}
		sameBelow(t, saved, with, "clspin2")
		bare := o.Pins[0]
		bare.Classifier = ""
		without, err := Apply(files, bare, "2")
		if err != nil {
			t.Fatal(err)
		}
		sameBelow(t, saved, without, "clspin")
	})
	t.Run("an entry without a version takes it", func(t *testing.T) {
		files, saved := caseOf(t, "pins", "entry-before")
		found, err := Explain(context.Background(), saved.Registry, "pom.xml", Options{Files: files, Members: []string{"pom.xml"}})
		if err != nil {
			t.Fatal(err)
		}
		o := found.Origins[slices.IndexFunc(found.Origins, func(o Origin) bool { return o.Package == "x.t:leaf" })]
		if len(o.Pins) != 1 || o.Pins[0].Section != SectionManagement {
			t.Fatalf("pins %+v", o.Pins)
		}
		changed, err := Apply(files, o.Pins[0], "2.0")
		if err != nil || bytes.Count(changed["pom.xml"], []byte("<artifactId>leaf</artifactId>")) != 1 {
			t.Fatalf("%v\n%s", err, changed["pom.xml"])
		}
		sameBelow(t, saved, changed, "entry-after")
	})
	t.Run("two declarations of one package", func(t *testing.T) {
		files, saved := caseOf(t, "pins", "files-before")
		value := Value{File: "pom.xml", Section: SectionDependencies, Name: "x.t:leaf", Type: "test-jar", Text: "1.0"}
		changed, err := Apply(files, value, "2.0")
		if err != nil {
			t.Fatal(err)
		}
		sameBelow(t, saved, changed, "files-after")
		value.Type = ""
		if plain, err := Apply(files, value, "3.0"); err != nil || !bytes.Contains(plain["pom.xml"], []byte("<version>3.0</version></dependency><dependency>")) {
			t.Errorf("the plain JAR: %v\n%s", err, plain["pom.xml"])
		}
	})
}

// A parent at the path of the file is used when it is the project that the file names. When no
// file is there, or another project is, the parent comes from the registry, and the graph names
// the files that it read. Maven's trees for the three projects are in the set named.
func TestGraphNamesTheParentItUsed(t *testing.T) {
	for name, want := range map[string][]string{
		"parent-used":   {"parent/base.xml", "pom.xml"},
		"parent-absent": {"pom.xml"},
		"parent-other":  {"pom.xml"},
	} {
		files, saved := caseOf(t, "named", name)
		graph, _, err := Resolve(context.Background(), saved.Registry, "pom.xml", Options{Files: files, Members: []string{"pom.xml"}})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(graph.Files, want) {
			t.Errorf("%s: files %q", name, graph.Files)
		}
	}
}

// An edge says what the library itself asks for, before the project's management. In the case
// pin-transitive, after a managed version for commons-codec, Maven worked with 1.15, and
// httpclient's own POM asks for 1.11. For a declaration of the file the two are one text.
func TestEdgesSayWhatWasAsked(t *testing.T) {
	graph, _ := loadVariant(t, "pin-transitive", "after-add-managed").mustResolve(t, "pom.xml")
	checked := 0
	for _, e := range graph.Edges {
		switch {
		case strings.HasPrefix(e.To, "commons-codec:commons-codec@") && e.From != "":
			checked++
			if e.To != "commons-codec:commons-codec@1.15" || e.Requirement != "1.15" || e.Asked != "1.11" {
				t.Errorf("%+v", e)
			}
		case e.From == "" && e.Asked != e.Requirement:
			t.Errorf("a declaration of the file: %+v", e)
		}
	}
	if checked != 1 {
		t.Errorf("%d edges to commons-codec", checked)
	}
	before, _ := loadVariant(t, "pin-transitive", "before").mustResolve(t, "pom.xml")
	for _, e := range before.Edges {
		if e.Asked != e.Requirement {
			t.Errorf("without management: %+v", e)
		}
	}
}

// A declaration that has no version after management is a value with an empty text, and Apply
// writes a version into it. The case is real: spring-boot-starter-parent 2.3.1.RELEASE manages
// javax.servlet:jstl, and 4.2.0 does not. Maven answered for the three states, in the set
// lost-version: it builds the project, refuses it after the raise of the parent because the
// version is missing, and builds it again when the declaration has the version it had.
func TestLostVersions(t *testing.T) {
	const jstl = "javax.servlet:jstl"
	files, saved := caseOf(t, "lost-version", "before")
	options := Options{Files: files, Members: []string{"pom.xml"}}
	before, _, err := Resolve(t.Context(), saved.Registry, "pom.xml", options)
	if err != nil || len(before.Unversioned) != 0 {
		t.Fatalf("before: %v %+v", err, before.Unversioned)
	}
	sameBelow(t, saved, files, "before")
	had, ok := findNode(before, jstl)
	if !ok || had.Version != "1.2" {
		t.Fatalf("before: %+v", before.Nodes)
	}

	raised, err := Apply(files, Value{File: "pom.xml", Section: SectionParent, Name: "org.springframework.boot:spring-boot-starter-parent", Text: "2.3.1.RELEASE"}, "4.2.0")
	if err != nil {
		t.Fatal(err)
	}
	refused := saved.Cases["parent-raised"]
	if !bytes.Equal(raised["pom.xml"], []byte(refused.Files["pom.xml"])) || !slices.Equal(refused.Failed, []string{"pom.xml"}) {
		t.Fatalf("the raise is not the file that Maven refused:\n%s", raised["pom.xml"])
	}
	options.Files = raised
	lost, limits, err := Resolve(t.Context(), saved.Registry, "pom.xml", options)
	if err != nil {
		t.Fatal(err)
	}
	want := []Value{{File: "pom.xml", Section: SectionDependencies, Name: jstl, Artifact: jstl, Readers: []string{jstl}, Own: true}}
	if _, held := findNode(lost, jstl); held || !reflect.DeepEqual(lost.Unversioned, want) {
		t.Fatalf("after the raise: %+v, nodes %+v", lost.Unversioned, lost.Nodes)
	}
	if !slices.ContainsFunc(limits, func(l Limit) bool { return l.Kind == LimitDeclarationsNotRead && len(l.Subjects) == 1 }) {
		t.Errorf("limits %+v", limits)
	}

	written, err := Apply(raised, lost.Unversioned[0], had.Version)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(written["pom.xml"], []byte(saved.Cases["version-written"].Files["pom.xml"])) {
		t.Fatalf("the file is not the one that Maven built:\n%s", written["pom.xml"])
	}
	sameBelow(t, saved, written, "version-written")
	options.Files = written
	if after, limits, err := Resolve(t.Context(), saved.Registry, "pom.xml", options); err != nil || len(after.Unversioned) != 0 ||
		slices.ContainsFunc(limits, func(l Limit) bool { return l.Kind == LimitDeclarationsNotRead }) {
		t.Errorf("with the version written: %v %+v %+v", err, after.Unversioned, limits)
	}
}

// The same on a registry written in the test, for what the real case does not hold: a declaration
// in a profile, and a declaration that has a version already. A parent of the registry manages
// g:x and g:y, and its next release manages neither.
func TestLostVersionOfAProfileAndTwice(t *testing.T) {
	registry := registryOf(map[string]string{
		"g/x/1.5/x-1.5.pom": pomText("g:x:1.5", ""), "g/y/2.0/y-2.0.pom": pomText("g:y:2.0", ""),
		"g/up/1/up-1.pom": parentText("g:up:1", managementOf(needs("g:x:1.5"), needs("g:y:2.0"))),
		"g/up/2/up-2.pom": parentText("g:up:2", ""),
	})
	up := `<parent><groupId>g</groupId><artifactId>up</artifactId><version>1</version><relativePath/></parent>`
	inProfile := `<profiles><profile><id>extra</id><activation><activeByDefault>true</activeByDefault></activation>` + dependencies(unversioned("g:y")) + `</profile></profiles>`
	files := one(pomText("t:t:1", up+dependencies(unversioned("g:x"))+inProfile))
	before, _, err := Resolve(t.Context(), registry, "pom.xml", files)
	if err != nil || len(before.Unversioned) != 0 || len(before.Nodes) != 2 {
		t.Fatalf("before: %v %+v", err, before)
	}
	raised, err := Apply(files.Files, Value{File: "pom.xml", Section: SectionParent, Name: "g:up", Text: "1"}, "2")
	if err != nil {
		t.Fatal(err)
	}
	files.Files = raised
	lost, limits, err := Resolve(t.Context(), registry, "pom.xml", files)
	if err != nil {
		t.Fatal(err)
	}
	want := []Value{
		{File: "pom.xml", Section: SectionDependencies, Name: "g:x", Artifact: "g:x", Readers: []string{"g:x"}, Own: true},
		{File: "pom.xml", Section: SectionDependencies, Name: "g:y", Profile: "extra", Artifact: "g:y", Readers: []string{"g:y"}, Own: true},
	}
	if !reflect.DeepEqual(lost.Unversioned, want) || len(lost.Nodes) != 0 {
		t.Fatalf("after the raise: %+v", lost)
	}
	if !slices.ContainsFunc(limits, func(l Limit) bool { return l.Kind == LimitDeclarationsNotRead && len(l.Subjects) == 2 }) {
		t.Errorf("limits %+v", limits)
	}
	for _, v := range lost.Unversioned {
		had := before.Nodes[slices.IndexFunc(before.Nodes, func(n Node) bool { return n.Name == v.Name })].Version
		if files.Files, err = Apply(files.Files, v, had); err != nil {
			t.Fatal(err)
		}
	}
	after, limits, err := Resolve(t.Context(), registry, "pom.xml", files)
	if err != nil || len(after.Unversioned) != 0 || !reflect.DeepEqual(after.Nodes, before.Nodes) {
		t.Errorf("with the versions written: %v %+v", err, after)
	}
	if slices.ContainsFunc(limits, func(l Limit) bool { return l.Kind == LimitDeclarationsNotRead }) {
		t.Errorf("limits %+v", limits)
	}
	if text := string(files.Files["pom.xml"]); strings.Count(text, "<version>1.5</version>") != 1 || strings.Count(text, "<version>2.0</version>") != 1 {
		t.Errorf("the file is %s", text)
	}
	// A version is written once: a declaration that has one is no such value.
	if _, err := Apply(files.Files, want[0], "1.6"); err == nil {
		t.Error("a second version was written")
	}
}

// A value names every package of the graph whose version text reads it, sorted. A release that
// one of them does not have is no candidate for the value.
func TestReadersOfAValue(t *testing.T) {
	// In the case project-property one declaration reads the property.
	found, err := Explain(context.Background(), loadVariant(t, "project-property", "before").registry, "pom.xml",
		Options{Files: loadVariant(t, "project-property", "before").files, Members: []string{"pom.xml"}})
	if err != nil {
		t.Fatal(err)
	}
	properties := 0
	for _, o := range found.Origins {
		if o.Raise == nil {
			continue
		}
		if o.Raise.Section == SectionProperties {
			properties++
			if len(o.Raise.Readers) != 1 || o.Raise.Readers[0] != o.Raise.Artifact {
				t.Errorf("%s: %+v", o.Package, o.Raise)
			}
		}
		if len(o.Raise.Readers) == 0 || o.Raise.Readers[0] != o.Raise.Artifact {
			t.Errorf("%s: readers %v, artifact %s", o.Package, o.Raise.Readers, o.Raise.Artifact)
		}
	}
	if properties == 0 {
		t.Error("the case holds no property that is read")
	}
	// Two declarations read one property, and a managed entry of a package that the graph does not
	// hold reads it too: that one is no reader.
	registry := registryOf(map[string]string{"g/zeta/1/zeta-1.pom": pomText("g:zeta:1", ""), "g/alpha/1/alpha-1.pom": pomText("g:alpha:1", "")})
	text := pomText("t:t:1", `<properties><v>1</v></properties>`+managementOf(needs("g:absent:${v}"))+dependencies(needs("g:zeta:${v}"), needs("g:alpha:${v}")))
	for _, name := range []string{"g:alpha", "g:zeta"} {
		raise := originOf(t, registry, text, name).Raise
		if raise == nil || raise.Name != "v" || !slices.Equal(raise.Readers, []string{"g:alpha", "g:zeta"}) || raise.Artifact != "g:alpha" {
			t.Errorf("%s: %+v", name, raise)
		}
	}
}
