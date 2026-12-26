package mavenproject

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
)

// listing is a POM file with these modules.
func listing(modules ...string) string {
	return `<project><modules><module>` + strings.Join(modules, `</module><module>`) + `</module></modules></project>`
}

const plain = `<project/>`

func filesOf(texts map[string]string) map[string][]byte {
	files := map[string][]byte{}
	for path, text := range texts {
		files[path] = []byte(text)
	}
	return files
}

func project(dir string, members ...Member) Project {
	return Project{File: members[0].File, Dir: dir, Members: members}
}

func failed(p Project, reason string) Project {
	p.Failure = reason
	return p
}

func TestDiscover(t *testing.T) {
	const notYet = "Audit does not read this layout yet"
	root := Member{".", "pom.xml"}
	for _, c := range []struct {
		name   string
		files  map[string]string
		want   []Project
		unread []string
	}{
		{"a file that no other lists", map[string]string{"pom.xml": plain, "svc/pom.xml": plain},
			[]Project{project(".", root), project("svc", Member{".", "svc/pom.xml"})}, nil},
		{"a module as a directory, in order", map[string]string{"pom.xml": listing("lib", "app/"), "app/pom.xml": plain, "lib/pom.xml": plain},
			[]Project{project(".", root, Member{"app", "app/pom.xml"}, Member{"lib", "lib/pom.xml"})}, nil},
		{"a module as a file of any name", map[string]string{"pom.xml": listing("app/build.xml", "lib/pom.xml"), "app/build.xml": plain, "lib/pom.xml": plain},
			[]Project{project(".", root, Member{"app", "app/build.xml"}, Member{"lib", "lib/pom.xml"})}, nil},
		{"a module of a module, named from the root", map[string]string{"svc/pom.xml": listing("a"), "svc/a/pom.xml": listing("b", "../c"), "svc/a/b/pom.xml": plain, "svc/c/pom.xml": plain},
			[]Project{project("svc", Member{".", "svc/pom.xml"}, Member{"a", "svc/a/pom.xml"}, Member{"a/b", "svc/a/b/pom.xml"}, Member{"c", "svc/c/pom.xml"})}, nil},
		{"a module of a profile", map[string]string{"pom.xml": `<project><profiles><profile>` + strings.TrimPrefix(strings.TrimSuffix(listing("app"), `</project>`), `<project>`) + `</profile></profiles></project>`, "app/pom.xml": plain},
			[]Project{project(".", root, Member{"app", "app/pom.xml"})}, nil},
		{"a file that two roots list", map[string]string{"pom.xml": listing("x/shared"), "x/pom.xml": listing("shared"), "x/shared/pom.xml": plain},
			[]Project{project(".", root, Member{"x/shared", "x/shared/pom.xml"}), project("x", Member{".", "x/pom.xml"}, Member{"shared", "x/shared/pom.xml"})}, nil},
		{"a listed module in a directory named target", map[string]string{"pom.xml": listing("target/gen"), "target/gen/pom.xml": plain},
			[]Project{project(".", root, Member{"target/gen", "target/gen/pom.xml"})}, nil},
		{"a listed module without a file", map[string]string{"pom.xml": listing("app", "gone"), "app/pom.xml": plain},
			[]Project{failed(project(".", root, Member{"app", "app/pom.xml"}), "Module gone of pom.xml has no file.")}, []string{"gone"}},
		{"a module whose path a saved run cannot hold", map[string]string{"pom.xml": listing("a:b"), "a:b/pom.xml": plain},
			[]Project{failed(project(".", root), "Module a:b of pom.xml has a path that a saved run cannot hold, such as one with a colon.")}, nil},
		{"a module outside the root's directory", map[string]string{"parent/pom.xml": listing("../app"), "app/pom.xml": plain},
			[]Project{failed(project("parent", Member{".", "parent/pom.xml"}), "Module ../app of parent/pom.xml is outside the directory of the project. "+notYet+".")}, nil},
		{"a module outside the target", map[string]string{"pom.xml": listing("../app")},
			[]Project{failed(project(".", root), "Module ../app of pom.xml is outside the directory of the project. "+notYet+".")}, nil},
		{"two listed files in one directory", map[string]string{"pom.xml": listing("app", "app/other.xml"), "app/pom.xml": plain, "app/other.xml": plain},
			[]Project{failed(project(".", root, Member{"app", "app/pom.xml"}), "Module app/other.xml of pom.xml is in the directory of app/pom.xml. "+notYet+".")}, nil},
		{"a listed file beside the root", map[string]string{"pom.xml": listing("other.xml"), "other.xml": plain},
			[]Project{failed(project(".", root), "Module other.xml of pom.xml is in the directory of pom.xml. "+notYet+".")}, nil},
		{"files that list each other", map[string]string{"a/pom.xml": listing("../b"), "b/pom.xml": listing("../a", "c"), "b/c/pom.xml": plain},
			[]Project{
				failed(project("a", Member{".", "a/pom.xml"}), "The modules of a/pom.xml, b/pom.xml list each other."),
				failed(project("b", Member{".", "b/pom.xml"}), "The modules of a/pom.xml, b/pom.xml list each other."),
				failed(project("b/c", Member{".", "b/c/pom.xml"}), "The modules of a/pom.xml, b/pom.xml list each other."),
			}, nil},
		{"modules that list each other below a root", map[string]string{"pom.xml": listing("a"), "a/pom.xml": listing("b"), "a/b/pom.xml": listing("..")},
			[]Project{failed(project(".", root, Member{"a", "a/pom.xml"}, Member{"a/b", "a/b/pom.xml"}), "The modules of a/b/pom.xml, a/pom.xml list each other.")}, nil},
		{"the same, with a root that sorts before them", map[string]string{"pom.xml": listing("z"), "z/pom.xml": listing("a"), "z/a/pom.xml": listing("..")},
			[]Project{failed(project(".", root, Member{"z", "z/pom.xml"}, Member{"z/a", "z/a/pom.xml"}), "The modules of z/a/pom.xml, z/pom.xml list each other.")}, nil},
		{"a member below a cycle that is not the project's", map[string]string{"pom.xml": listing("x/s"), "x/a/pom.xml": listing("../b", "../s"), "x/b/pom.xml": listing("../a"), "x/s/pom.xml": plain},
			[]Project{
				project(".", root, Member{"x/s", "x/s/pom.xml"}),
				failed(project("x/a", Member{".", "x/a/pom.xml"}), "The modules of x/a/pom.xml, x/b/pom.xml list each other."),
				failed(project("x/b", Member{".", "x/b/pom.xml"}), "The modules of x/a/pom.xml, x/b/pom.xml list each other."),
			}, nil},
		{"a file that lists itself", map[string]string{"pom.xml": listing(".")},
			[]Project{failed(project(".", root), "The modules of pom.xml list each other.")}, nil},
		{"a copy below target", map[string]string{"pom.xml": plain, "target/classes/pom.xml": listing("../.."), "target/x/pom.xml": listing("y"), "target/x/y/pom.xml": plain},
			[]Project{project(".", root)}, nil},
		{"a module without a file that only a profile lists", map[string]string{"pom.xml": `<project><profiles><profile><modules><module>it</module><module>app</module></modules></profile></profiles></project>`, "app/pom.xml": plain},
			[]Project{{File: "pom.xml", Dir: ".", Members: []Member{root, {"app", "app/pom.xml"}}, NotRead: []string{"pom.xml: it"}}}, []string{"it"}},
		{"a module without a file that the main part lists too", map[string]string{"pom.xml": `<project><modules><module>it</module></modules><profiles><profile><modules><module>it</module></modules></profile></profiles></project>`},
			[]Project{failed(project(".", root), "Module it of pom.xml has no file.")}, []string{"it"}},
		{"a file that is only a parent", map[string]string{"parent/pom.xml": plain, "app/pom.xml": `<project><parent><relativePath>../parent</relativePath></parent></project>`},
			[]Project{project("app", Member{".", "app/pom.xml"}), project("parent", Member{".", "parent/pom.xml"})}, nil},
		{"a parent's path in a file that is not there yet", map[string]string{"app/pom.xml": `<project><parent><relativePath>../base/base.xml</relativePath></parent></project>`},
			[]Project{project("app", Member{".", "app/pom.xml"})}, []string{"base/base.xml"}},
		{"a file of another name starts no project", map[string]string{"base.xml": listing("app"), "pom.xml": plain},
			[]Project{project(".", root)}, nil},
		{"a file that cannot be read", map[string]string{"pom.xml": `<project><modules>`},
			[]Project{project(".", root)}, nil},
		{"no file", nil, nil, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, unread := Discover(filesOf(c.files), nil)
			for n := range got {
				got[n].Looked = nil // TestLooked
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("projects\n%+v, want\n%+v", got, c.want)
			}
			if !slices.Equal(unread, c.unread) {
				t.Errorf("unread %q, want %q", unread, c.unread)
			}
		})
	}
}

// Each project names every path that was read or looked for because of its own files, with what was
// there: for the modules of its members, and for the parents of these and of their parents.
func TestLooked(t *testing.T) {
	const (
		read, absent, unreadable = inventory.Read, inventory.Absent, inventory.Unreadable
		profiled                 = `<project>%s<profiles><profile><modules><module>%s</module></modules></profile></profiles></project>`
	)
	child := func(place string) string {
		return `<parent><relativePath>` + place + `</relativePath></parent>`
	}
	alone := func(place string) string { return `<project>` + child(place) + `</project>` }
	for _, c := range []struct {
		name    string
		files   map[string]string
		refused map[string]string
		want    map[string]map[string]string // by the directory of the project
		links   []string                     // Refused of the first project
	}{
		{"no other file", map[string]string{"pom.xml": listing("a"), "a/pom.xml": alone("../pom.xml")}, nil, map[string]map[string]string{".": nil}, nil},
		{"a module that only a profile lists", map[string]string{"pom.xml": fmt.Sprintf(profiled, "", "dist")}, nil, map[string]map[string]string{".": {"dist/pom.xml": absent}}, nil},
		{"the same, named as a file", map[string]string{"pom.xml": fmt.Sprintf(profiled, "", "x/build.xml")}, nil, map[string]map[string]string{".": {"x/build.xml": absent}}, nil},
		{"a parent's parent, and one that a module names", map[string]string{"pom.xml": alone("base/base.xml"), "base/base.xml": alone("../up"), "app/pom.xml": plain}, nil,
			map[string]map[string]string{".": {"base/base.xml": read, "up/pom.xml": absent}, "app": nil}, nil},
		{"the default place of a parent, inside and outside", map[string]string{"pom.xml": `<project><parent/></project>`, "a/b/pom.xml": `<project><parent/></project>`}, nil,
			map[string]map[string]string{".": nil, "a/b": {"a/pom.xml": absent}}, nil},
		{"the parent of another project", map[string]string{"a/pom.xml": alone("../b"), "b/pom.xml": fmt.Sprintf(profiled, "", "gone")}, nil,
			map[string]map[string]string{"a": {"b/pom.xml": read}, "b": {"b/gone/pom.xml": absent}}, nil},
		{"links", map[string]string{"pom.xml": fmt.Sprintf(profiled, child("up"), "it")}, map[string]string{"up": "up", "it": "it/pom.xml"},
			map[string]map[string]string{".": {"up": unreadable, "it/pom.xml": unreadable}}, []string{"pom.xml: it", "pom.xml: up"}},
		{"parents in a circle", map[string]string{"pom.xml": alone("x.xml"), "x.xml": alone("pom.xml")}, nil, map[string]map[string]string{".": {"x.xml": read}}, nil},
		{"a path with backslashes, which Maven reads as slashes, and one that no inventory can hold", map[string]string{"pom.xml": alone(`b\base.xml`), "p/pom.xml": alone("../c:d")}, nil,
			map[string]map[string]string{".": {"b/base.xml": absent}, "p": {"c:d/pom.xml": absent}}, nil},
	} {
		files := filesOf(c.files)
		projects, _ := Discover(files, c.refused)
		got := map[string]map[string]string{}
		for _, p := range projects {
			got[p.Dir] = p.Looked
			if p.Failure != "" || p.NotRead != nil && c.refused != nil {
				t.Errorf("%s: failure %q, not read %q", c.name, p.Failure, p.NotRead)
			}
		}
		if !reflect.DeepEqual(got, c.want) || !slices.Equal(projects[0].Refused, c.links) {
			t.Errorf("%s: %v, and not %v; refused %q", c.name, got, c.want, projects[0].Refused)
		}
	}
	linked, _ := Discover(filesOf(map[string]string{"pom.xml": listing("a")}), map[string]string{"a": "a"})
	if want := "Module a of pom.xml is a link, or something else that Audit does not read."; linked[0].Failure != want {
		t.Errorf("%s", linked[0].Failure)
	}
}
