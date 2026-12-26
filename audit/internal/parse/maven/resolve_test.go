package maven

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

const parentReference = `<parent><groupId>t</groupId><artifactId>parent</artifactId><version>1</version>%s</parent>`

func metadata(versions ...string) string {
	return `<metadata><versioning><versions><version>` + strings.Join(versions, `</version><version>`) + `</version></versions></versioning></metadata>`
}

func TestFailureClasses(t *testing.T) {
	documents := map[string]string{
		"g/a/1/a-1.pom":               pomText("g:a:1", dependencies(needs("g:b:1"))),
		"g/b/1/b-1.pom":               pomText("g:b:1", ""),
		"g/child/1/child-1.pom":       pomText("g:child:1", `<parent><groupId>g</groupId><artifactId>gone</artifactId><version>7</version></parent>`+dependencies(needs("g:b:1"))),
		"g/imports/1/imports-1.pom":   pomText("g:imports:1", `<dependencyManagement>`+dependencies(importOf("g:nobom:3"))+`</dependencyManagement>`),
		"g/ranged/maven-metadata.xml": metadata("1", "2"),
		"g/broken/1/broken-1.pom":     `<project><artifactId>`,
	}
	for _, c := range []struct {
		name, body string
		notFound   []string // the list of an Unresolvable
		reason     string
	}{
		{"parent is nowhere", fmt.Sprintf(parentReference, ""), []string{"t/parent/1/parent-1.pom"}, "t:parent:1 was not found"},
		{"import is nowhere", `<dependencyManagement>` + dependencies(importOf("g:nobom:3")) + `</dependencyManagement>`,
			[]string{"g/nobom/3/nobom-3.pom"}, "g:nobom:3 was not found"},
		{"range on a package that is not held", dependencies(needs("g:absent:[1,2]")), []string{"g/absent/maven-metadata.xml"}, "g:absent"},
		{"range that no version meets", dependencies(needs("g:ranged:[5,6]")), nil, "[5,6]"},
		{"coordinates that hold a property", "<name>${x}</name>", nil, "the coordinates of pom.xml cannot be read: t:t:${unset}"},
	} {
		t.Run(c.name, func(t *testing.T) {
			text := pomText("t:t:1", c.body)
			if strings.Contains(c.name, "coordinates") {
				text = pomText("t:t:${unset}", c.body)
			}
			graph, limits, err := Resolve(context.Background(), registryOf(documents), "pom.xml", one(text))
			var unresolvable *Unresolvable
			if !errors.As(err, &unresolvable) || len(graph.Nodes) > 0 || limits != nil {
				t.Fatalf("%v, graph %v", err, graph)
			}
			if unresolvable.File != "pom.xml" || !slices.Equal(unresolvable.NotFound, c.notFound) || !strings.Contains(unresolvable.Reason, c.reason) {
				t.Errorf("%+v", unresolvable)
			}
		})
	}

	for _, c := range []struct{ name, needs, missing string }{
		{"a package that is not held", "g:absent:1", "g:absent:1"},
		{"a package whose parent is not held", "g:child:1", "g:gone:7"},
		{"a package whose import is not held", "g:imports:1", "g:nobom:3"},
		{"a package whose name can be no path", "g..h:a:1", "g..h:a:1"},
	} {
		t.Run(c.name, func(t *testing.T) {
			graph, _, err := Resolve(context.Background(), registryOf(documents), "pom.xml", one(pomText("t:t:1", dependencies(needs(c.needs), needs("g:b:1")))))
			if err != nil {
				t.Fatal(err)
			}
			name := c.needs[:strings.LastIndex(c.needs, ":")]
			if n, ok := findNode(graph, name); !ok || n.Missing != c.missing {
				t.Errorf("%+v", n)
			}
			if n, ok := findNode(graph, "g:b"); !ok || n.Missing != "" || len(graph.Nodes) != 2 {
				t.Errorf("the other package: %+v of %d", n, len(graph.Nodes))
			}
		})
	}

	// Maven warns about a bad document of a package, keeps the package without dependencies and
	// builds. Only a file of the project fails for what it holds.
	t.Run("a document of a package that is no POM", func(t *testing.T) {
		graph, limits, err := Resolve(context.Background(), registryOf(documents), "pom.xml", one(pomText("t:t:1", dependencies(needs("g:broken:1"), needs("g:a:1")))))
		if err != nil {
			t.Fatal(err)
		}
		if n, ok := findNode(graph, "g:broken"); !ok || !strings.Contains(n.Invalid, "g/broken/1/broken-1.pom") || n.Missing != "" {
			t.Errorf("%+v", n)
		}
		if got := subjects(limits, LimitRegistryDocumentsNotRead); len(got) != 1 || !strings.HasPrefix(got[0], "g:broken:1: g/broken/1/broken-1.pom: ") {
			t.Errorf("registry_documents_not_read %q", got)
		}
		if got := packagesOf(graph); len(got) != 3 || got["g:b@1"] != "compile" {
			t.Errorf("packages %v", got)
		}
	})

	t.Run("the registry fails", func(t *testing.T) {
		cause := errors.New("connection reset")
		for _, failing := range []string{"g/b/1/b-1.pom", "g/ranged/maven-metadata.xml"} {
			registry := registryFunc(func(_ context.Context, path string) ([]byte, bool, error) {
				if path == failing {
					return nil, false, cause
				}
				return []byte(documents[path]), documents[path] != "", nil
			})
			graph, _, err := Resolve(context.Background(), registry, "pom.xml", one(pomText("t:t:1", dependencies(needs("g:ranged:[1,2]"), needs("g:a:1")))))
			var unreadable *Unreadable
			if !errors.As(err, &unreadable) || unreadable.Path != failing || !errors.Is(err, cause) || len(graph.Nodes) > 0 {
				t.Errorf("%s: %v", failing, err)
			}
		}
	})

	t.Run("the context ends", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, _, err := Resolve(ctx, registryOf(documents), "pom.xml", one(pomText("t:t:1", dependencies(needs("g:a:1")))))
		var unreadable *Unreadable
		if !errors.As(err, &unreadable) || !errors.Is(err, context.Canceled) {
			t.Error(err)
		}
	})

	t.Run("two members with the same coordinates", func(t *testing.T) {
		text := []byte(pomText("t:t:1", ""))
		_, _, err := Resolve(context.Background(), registryOf(nil), "pom.xml",
			Options{Files: map[string][]byte{"pom.xml": text, "copy/pom.xml": text}, Members: []string{"pom.xml", "copy/pom.xml"}})
		var unresolvable *Unresolvable
		if !errors.As(err, &unresolvable) || !strings.Contains(unresolvable.Reason, "copy/pom.xml and pom.xml have the same coordinates t:t:1") {
			t.Error(err)
		}
	})

	t.Run("parents that form a cycle", func(t *testing.T) {
		files := map[string][]byte{
			"pom.xml":   []byte(pomText("t:t:1", fmt.Sprintf(parentReference, "<relativePath>p/pom.xml</relativePath>"))),
			"p/pom.xml": []byte(parentText("t:parent:1", `<parent><groupId>t</groupId><artifactId>t</artifactId><version>1</version></parent>`)),
		}
		_, _, err := Resolve(context.Background(), registryOf(nil), "pom.xml", Options{Files: files})
		var unresolvable *Unresolvable
		if !errors.As(err, &unresolvable) || !strings.Contains(unresolvable.Reason, "cycle") {
			t.Error(err)
		}
	})
}

func TestBounds(t *testing.T) {
	bounded := func(t *testing.T, registry Registry, body, want string) {
		t.Helper()
		_, _, err := Resolve(context.Background(), registry, "pom.xml", one(pomText("t:t:1", body)))
		var unreadable *Unreadable
		if !errors.As(err, &unreadable) || !strings.Contains(err.Error(), want) {
			t.Errorf("error %v, want %q", err, want)
		}
	}
	t.Run("documents", func(t *testing.T) {
		chain := registryFunc(func(_ context.Context, path string) ([]byte, bool, error) {
			var n int
			if _, err := fmt.Sscanf(path, "g/p%d/", &n); err != nil {
				return nil, false, err
			}
			return []byte(pomText(fmt.Sprintf("g:p%d:1", n), dependencies(needs(fmt.Sprintf("g:p%d:1", n+1))))), true, nil
		})
		bounded(t, chain, dependencies(needs("g:p0:1")), "at most 5000 documents")
	})
	t.Run("parents", func(t *testing.T) {
		line := registryFunc(func(_ context.Context, path string) ([]byte, bool, error) {
			var n int
			if _, err := fmt.Sscanf(path, "g/p%d/", &n); err != nil {
				return nil, false, err
			}
			return []byte(pomText(fmt.Sprintf("g:p%d:1", n), fmt.Sprintf(`<parent><groupId>g</groupId><artifactId>p%d</artifactId><version>1</version></parent>`, n+1))), true, nil
		})
		bounded(t, line, dependencies(needs("g:p0:1")), "at most 100 parents")
	})
	t.Run("property", func(t *testing.T) {
		properties := "<p0>x</p0>"
		for i := range 60 {
			properties += fmt.Sprintf("<p%d>${p%d}${p%d}</p%d>", i+1, i, i, i+1)
		}
		bounded(t, registryOf(nil), "<properties>"+properties+"</properties>"+dependencies(needs("g:a:${p60}")), "longer than 1 MiB")
	})
	t.Run("size", func(t *testing.T) {
		large := registryOf(map[string]string{"g/a/1/a-1.pom": pomText("g:a:1", "<!--"+strings.Repeat("x", maxDocumentSize)+"-->")})
		bounded(t, large, dependencies(needs("g:a:1")), "larger than 8 MiB")
	})
}

func relocatedTo(group, artifact, version string) string {
	body := `<distributionManagement><relocation>`
	for name, value := range map[string]string{"groupId": group, "artifactId": artifact, "version": version} {
		if value != "" {
			body += "<" + name + ">" + value + "</" + name + ">"
		}
	}
	return body + `</relocation></distributionManagement>`
}

func TestRelocation(t *testing.T) {
	documents := map[string]string{
		"g/old/1/old-1.pom":     pomText("g:old:1", relocatedTo("h", "new", "")),
		"h/new/1/new-1.pom":     pomText("h:new:1", dependencies(needs("g:b:1"))),
		"g/b/1/b-1.pom":         pomText("g:b:1", ""),
		"g/user/1/user-1.pom":   pomText("g:user:1", dependencies(needs("g:old:1"))),
		"g/bad/1/bad-1.pom":     pomText("g:bad:1", relocatedTo("", "", "2")),
		"g/bad/2/bad-2.pom":     pomText("g:bad:2", ""),
		"g/usbad/1/usbad-1.pom": pomText("g:usbad:1", dependencies(needs("g:bad:1"))),
		"g/ping/1/ping-1.pom":   pomText("g:ping:1", relocatedTo("", "pong", "")),
		"g/pong/1/pong-1.pom":   pomText("g:pong:1", relocatedTo("", "ping", "")),
	}
	resolve := func(t *testing.T, body string) (Graph, []Limit, error) {
		t.Helper()
		return Resolve(context.Background(), registryOf(documents), "pom.xml", one(pomText("t:t:1", body)))
	}
	names := func(g Graph) (names []string) {
		for _, n := range g.Nodes {
			names = append(names, n.Name+"@"+n.Version)
		}
		return names
	}
	t.Run("an exclusion of the old name holds for the new one", func(t *testing.T) {
		graph, _, err := resolve(t, dependencies(excluding("g:user:1", "g:old"), needs("g:old:1")))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range graph.Edges {
			if e.From == "g:user@1" {
				t.Errorf("the excluded package came back: %+v", e)
			}
		}
		if got := names(graph); !slices.Equal(got, []string{"g:b@1", "g:user@1", "h:new@1"}) {
			t.Errorf("packages %q", got)
		}
	})
	t.Run("management selects a version that moves to another version", func(t *testing.T) {
		graph, limits, err := resolve(t, `<dependencyManagement>`+dependencies(needs("g:bad:1"))+`</dependencyManagement>`+dependencies(needs("g:usbad:1")))
		if err != nil {
			t.Fatal(err)
		}
		if got := names(graph); !slices.Equal(got, []string{"g:bad@2", "g:usbad@1"}) {
			t.Errorf("packages %q", got)
		}
		if got := subjects(limits, LimitRelocated); !slices.Equal(got, []string{"g:bad:1 -> g:bad:2"}) {
			t.Errorf("relocated %q", got)
		}
	})
	t.Run("relocations without an end mark the package", func(t *testing.T) {
		graph, limits, err := resolve(t, dependencies(needs("g:ping:1"), needs("g:b:1")))
		if err != nil {
			t.Fatal(err)
		}
		if n, ok := findNode(graph, "g:ping"); !ok || n.Invalid != "the relocations of g:ping:1 form a cycle" || len(graph.Nodes) != 2 {
			t.Errorf("%+v of %v", n, names(graph))
		}
		if got := subjects(limits, LimitRegistryDocumentsNotRead); !slices.Equal(got, []string{"g:ping:1: the relocations of g:ping:1 form a cycle"}) {
			t.Errorf("registry_documents_not_read %q", got)
		}
	})
}

func TestParentInTheTarget(t *testing.T) {
	parent := []byte(parentText("t:parent:1", dependencies(needs("g:b:1"))))
	registry := registryOf(map[string]string{
		"g/b/1/b-1.pom":           pomText("g:b:1", ""),
		"g/c/1/c-1.pom":           pomText("g:c:1", ""),
		"t/parent/1/parent-1.pom": parentText("t:parent:1", dependencies(needs("g:c:1"))),
		"t/parent/2/parent-2.pom": parentText("t:parent:2", dependencies(needs("g:c:1"))),
	})
	for _, c := range []struct {
		name, reference, at string
		want                string // the package that the parent brings
	}{
		{"default path", fmt.Sprintf(parentReference, ""), "pom.xml", "g:b"},
		{"a directory", fmt.Sprintf(parentReference, "<relativePath>../build</relativePath>"), "build/pom.xml", "g:b"},
		{"a file of another name", fmt.Sprintf(parentReference, "<relativePath>../build/parent.xml</relativePath>"), "build/parent.xml", "g:b"},
		{"an empty path means the registry", fmt.Sprintf(parentReference, "<relativePath/>"), "pom.xml", "g:c"},
		{"another version there", strings.Replace(fmt.Sprintf(parentReference, ""), "<version>1<", "<version>2<", 1), "pom.xml", "g:c"},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := map[string][]byte{"child/pom.xml": []byte(pomText("t:child:1", c.reference)), c.at: parent}
			graph, _, err := Resolve(context.Background(), registry, "child/pom.xml", Options{Files: files, Members: []string{"child/pom.xml"}})
			if err != nil {
				t.Fatal(err)
			}
			if len(graph.Nodes) != 1 || graph.Nodes[0].Name != c.want {
				t.Errorf("nodes %+v, want %s", graph.Nodes, c.want)
			}
		})
	}
}

func TestLimitsBelongToTheProject(t *testing.T) {
	const repository = `<repositories><repository><id>r</id><url>https://user:secret@%s.example.test/maven?key=1</url></repository></repositories>`
	const profile = `<profiles><profile><id>%s</id><properties><x>1</x></properties></profile></profiles>`
	project := func(name string) string {
		return pomText("t:"+name+":1", fmt.Sprintf(repository, name)+fmt.Sprintf(profile, name)+dependencies(needs("g:${unset-"+name+"}:1"), needs("t:second:1")))
	}
	files := map[string][]byte{"first/pom.xml": []byte(project("first")), "second/pom.xml": []byte(project("second"))}
	registry := &countingRegistry{Registry: registryOf(nil), saved: SavedRegistry{}}
	graph, limits, err := Resolve(context.Background(), registry, "first/pom.xml", Options{Files: files, Members: []string{"first/pom.xml"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range limits {
		for _, subject := range l.Subjects {
			if !strings.HasPrefix(subject, "first/pom.xml: ") || strings.Contains(subject, "second.") || strings.Contains(subject, "secret") || strings.Contains(subject, "key=") {
				t.Errorf("%s: %s", l.Kind, subject)
			}
		}
	}
	for kind, want := range map[string]string{
		LimitRepositoriesNotContacted: "first/pom.xml: https://first.example.test/maven",
		LimitProfilesNotActive:        "first/pom.xml: first",
		LimitDeclarationsNotRead:      "first/pom.xml: declaration g:${unset-first}: a property in its name is not set",
	} {
		if got := subjects(limits, kind); !slices.Equal(got, []string{want}) {
			t.Errorf("%s: %q", kind, got)
		}
	}
	if !slices.Contains(registry.asked, "t/second/1/second-1.pom") {
		t.Errorf("the registry was asked for %q", registry.asked)
	}
	if n, _ := findNode(graph, "t:second"); n.Missing != "t:second:1" {
		t.Errorf("%+v", n)
	}
}

func TestSystemDeclarationIsNotAsked(t *testing.T) {
	registry := &countingRegistry{saved: SavedRegistry{}, Registry: registryOf(map[string]string{
		"g/a/1/a-1.pom": pomText("g:a:1", dependencies(strings.Replace(scoped("sun:tools:1", "system"), "</dependency>",
			"<systemPath>${java.home}/../lib/tools.jar</systemPath></dependency>", 1))),
	})}
	graph, _, err := Resolve(context.Background(), registry, "pom.xml", one(pomText("t:t:1", dependencies(needs("g:a:1")))))
	if err != nil {
		t.Fatal(err)
	}
	if n, ok := findNode(graph, "sun:tools"); !ok || n.Scope != "system" || n.Missing != "" || n.Direct {
		t.Errorf("%+v", n)
	}
	if !slices.Equal(registry.asked, []string{"g/a/1/a-1.pom"}) {
		t.Errorf("asked %q", registry.asked)
	}
}

func importOf(coordinates string) string {
	return strings.Replace(scoped(coordinates, "import"), "</dependency>", "<type>pom</type></dependency>", 1)
}
