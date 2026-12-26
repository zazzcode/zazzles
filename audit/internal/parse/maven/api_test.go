package maven

import (
	"context"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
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
	r := newReader(newSource(set.Registry, files))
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
		"pom.xml": []byte(`<project><parent><groupId>t</groupId><artifactId>base</artifactId><version>1</version>` +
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
