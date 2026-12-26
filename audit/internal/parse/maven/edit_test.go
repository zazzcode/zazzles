package maven

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

var editsDir = filepath.Join("testdata", "edits")

// edit is a value and its new text.
type edit struct{ File, Section, Name, From, To string }

func (e edit) value() Value {
	return Value{File: e.File, Section: e.Section, Name: e.Name, Text: e.From}
}

// editList is an entry of edits.json: one edit, or a list of them.
type editList []edit

func (l *editList) UnmarshalJSON(data []byte) error {
	if bytes.HasPrefix(data, []byte("[")) {
		return json.Unmarshal(data, (*[]edit)(l))
	}
	*l = make(editList, 1)
	return json.Unmarshal(data, &(*l)[0])
}

// readEdits reads the edits of every case.
func readEdits(t *testing.T) map[string]map[string]editList {
	t.Helper()
	var entries map[string]map[string]editList
	readJSON(t, filepath.Join(editsDir, "edits.json"), &entries)
	return entries
}

func loadVariant(t *testing.T, name, variant string) *fixture {
	t.Helper()
	f := loadFixture(t, filepath.Join(editsDir, name, variant))
	return f
}

func (f *fixture) sortedFiles() []string { return slices.Sorted(maps.Keys(f.files)) }

// moduleOf is the name that Maven's files have for the module of a file.
func moduleOf(file string) string {
	if file == "pom.xml" {
		return "root"
	}
	return filepath.Dir(file)
}

// equalsTree compares coordinates, packages, versions and scopes with Maven's tree.
func equalsTree(t *testing.T, f *fixture, file string, g Graph) {
	t.Helper()
	want := f.mavenTree(t, moduleOf(file))
	if got := packagesOf(g); g.Name != want.name || g.Version != want.version || !maps.Equal(got, want.packages) {
		t.Errorf("%s: %s %s %v\nMaven has %s %s %v", file, g.Name, g.Version, got, want.name, want.version, want.packages)
	}
}

func TestCasesBeforeEqualMaven(t *testing.T) {
	for name := range readEdits(t) {
		t.Run(name, func(t *testing.T) {
			f := loadVariant(t, name, "before")
			for _, file := range f.sortedFiles() {
				graph, _ := f.mustResolve(t, file)
				equalsTree(t, f, file, graph)
			}
		})
	}
}

// Maven's trees are those of the edit that was made by hand. Apply must give the same project.
func TestEditsEqualMaven(t *testing.T) {
	entries := 0
	for name, variants := range readEdits(t) {
		for variant, list := range variants {
			entries++
			t.Run(name+"/"+variant, func(t *testing.T) {
				byHand := loadVariant(t, name, "after-"+variant)
				applied := loadVariant(t, name, "before")
				applied.files = applyAll(t, applied.files, list)
				for _, file := range byHand.sortedFiles() {
					graph, limits := applied.mustResolve(t, file)
					equalsTree(t, byHand, file, graph)
					handGraph, handLimits := byHand.mustResolve(t, file)
					if !reflect.DeepEqual(graph, handGraph) || !reflect.DeepEqual(limits, handLimits) {
						t.Errorf("%s: Apply gives another result than the edit by hand", file)
					}
				}
			})
		}
	}
	if entries != 25 {
		t.Errorf("%d entries", entries)
	}
}

func applyAll(t *testing.T, files map[string][]byte, list editList) map[string][]byte {
	t.Helper()
	for _, e := range list {
		var err error
		if files, err = Apply(files, e.value(), e.To); err != nil {
			t.Fatal(err)
		}
	}
	return files
}

const editable = `<?xml version="1.0" encoding="ISO-8859-1"?>
<!-- J` + "\xf6\xe4" + `rg -->
<project>
    <parent>
        <groupId>g</groupId>
        <artifactId>parent</artifactId>
        <version> 1 </version>
    </parent>
    <artifactId>a</artifactId>
    <properties>
        <x.version>1</x.version> <!-- keep -->
        <twice>1</twice>
        <twice>2</twice>
        <empty/>
        <noted>1<!-- why --></noted>
    </properties>

    <dependencies>
        <dependency><!-- first --><groupId>g</groupId><artifactId>x</artifactId><version>1</version></dependency>
        <dependency><groupId>g</groupId><artifactId>pair</artifactId><version>1</version></dependency>
        <dependency><groupId>g</groupId><artifactId>pair</artifactId><version>1</version><classifier>c</classifier></dependency>
        <dependency><groupId>g</groupId><artifactId>managed</artifactId></dependency>
    </dependencies>
    <profiles>
        <profile>
            <properties><x.version>1</x.version></properties>
            <dependencyManagement><dependencies><dependency><groupId>${project.groupId}</groupId><artifactId>x</artifactId><version>1</version></dependency></dependencies></dependencyManagement>
            <id>p</id>
        </profile>
        <profile><properties><x.version>1</x.version></properties></profile>
    </profiles>
</project>
`

func TestApply(t *testing.T) {
	for _, c := range []struct {
		name     string
		value    Value
		to       string
		old, new string // the one place that changes
	}{
		{"a declaration", Value{Section: "dependencies", Name: "g:x", Text: "1"}, "2",
			"<!-- first --><groupId>g</groupId><artifactId>x</artifactId><version>1<", "<!-- first --><groupId>g</groupId><artifactId>x</artifactId><version>2<"},
		{"a parent, with the space around it", Value{Section: "parent", Name: "g:parent", Text: "1"}, "2", "<version> 1 </version>", "<version> 2 </version>"},
		{"a property", Value{Section: "properties", Name: "x.version", Text: "1"}, "[1,2)&", "<x.version>1</x.version> <!--", "<x.version>[1,2)&amp;</x.version> <!--"},
		{"a property of a profile", Value{Section: "properties", Name: "x.version", Profile: "p", Text: "1"}, "2",
			"            <properties><x.version>1", "            <properties><x.version>2"},
		{"a property of a profile without an id", Value{Section: "properties", Name: "x.version", Profile: "default", Text: "1"}, "2",
			"<profile><properties><x.version>1", "<profile><properties><x.version>2"},
		{"a managed entry of a profile, named as the file writes it", Value{Section: "dependencyManagement", Name: "${project.groupId}:x", Profile: "p", Text: "1"}, "2",
			"${project.groupId}</groupId><artifactId>x</artifactId><version>1", "${project.groupId}</groupId><artifactId>x</artifactId><version>2"},
		{"an added property", Value{Section: "properties", Name: "y.version"}, "2",
			"<!-- why --></noted>\n", "<!-- why --></noted>\n        <y.version>2</y.version>\n"},
		{"an added managed entry", Value{Section: "dependencyManagement", Name: "g:y"}, "2", "    </properties>\n", `    </properties>
    <dependencyManagement>
        <dependencies>
            <dependency>
                <groupId>g</groupId>
                <artifactId>y</artifactId>
                <version>2</version>
            </dependency>
        </dependencies>
    </dependencyManagement>
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if strings.Count(editable, c.old) != 1 {
				t.Fatalf("%d places", strings.Count(editable, c.old))
			}
			c.value.File = "pom.xml"
			files := map[string][]byte{"pom.xml": []byte(editable), "other": []byte("x")}
			got, err := Apply(files, c.value, c.to)
			if err != nil {
				t.Fatal(err)
			}
			if want := strings.Replace(editable, c.old, c.new, 1); string(got["pom.xml"]) != want {
				t.Errorf("file\n%s", got["pom.xml"])
			}
			if string(files["pom.xml"]) != editable || len(got) != 2 || string(got["other"]) != "x" {
				t.Error("another file changed, or the map that was given")
			}
		})
	}
}

func TestApplyAddsToAnyLayout(t *testing.T) {
	property := Value{File: "pom.xml", Section: "properties", Name: "p"}
	managed := Value{File: "pom.xml", Section: "dependencyManagement", Name: "g:a"}
	const entry = "<dependency><groupId>g</groupId><artifactId>a</artifactId><version>2</version></dependency>"
	for _, c := range []struct {
		name      string
		value     Value
		old, want string
	}{
		{"one line, no section", property, "<project><artifactId>a</artifactId><build/></project>", "<project><artifactId>a</artifactId><properties><p>2</p></properties><build/></project>"},
		{"one line, no section, managed", managed, "<project><dependencies/></project>", "<project><dependencyManagement><dependencies>" + entry + "</dependencies></dependencyManagement><dependencies/></project>"},
		{"an empty project", property, "<project></project>", "<project>\n  <properties>\n    <p>2</p>\n  </properties>\n</project>"},
		{"a self-closing section", property, "<project>\n\t<properties />\n</project>\n", "<project>\n\t<properties>\n\t\t<p>2</p>\n\t</properties>\n</project>\n"},
		{"an empty section", property, "<project>\n  <properties>\n  </properties>\n</project>", "<project>\n  <properties>\n    <p>2</p>\n  </properties>\n</project>"},
		{"an empty section on one line", property, "<project>\n  <properties></properties>\n</project>", "<project>\n  <properties>\n    <p>2</p>\n  </properties>\n</project>"},
		{"a comment after the last child", property, "<project>\n  <properties>\n    <q>1</q> <!-- q -->\n  </properties>\n</project>", "<project>\n  <properties>\n    <q>1</q> <!-- q -->\n    <p>2</p>\n  </properties>\n</project>"},
		{"Windows line ends", property, "<project>\r\n  <properties>\r\n    <q>1</q>\r\n  </properties>\r\n</project>\r\n", "<project>\r\n  <properties>\r\n    <q>1</q>\r\n    <p>2</p>\r\n  </properties>\r\n</project>\r\n"},
		{"management without a list", managed, "<project><dependencyManagement/></project>", "<project><dependencyManagement><dependencies>" + entry + "</dependencies></dependencyManagement></project>"},
		{"management with a list", managed, "<project><dependencyManagement><dependencies><dependency><groupId>g</groupId><artifactId>b</artifactId></dependency></dependencies></dependencyManagement></project>",
			"<project><dependencyManagement><dependencies><dependency><groupId>g</groupId><artifactId>b</artifactId></dependency>" + entry + "</dependencies></dependencyManagement></project>"},
		{"a section of a profile only", property, "<project><profiles><profile><properties><p>1</p></properties></profile></profiles></project>",
			"<project><properties><p>2</p></properties><profiles><profile><properties><p>1</p></properties></profile></profiles></project>"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := Apply(map[string][]byte{"pom.xml": []byte(c.old)}, c.value, "2")
			if err != nil {
				t.Fatal(err)
			}
			if string(got["pom.xml"]) != c.want {
				t.Errorf("file\n%q\nwant\n%q", got["pom.xml"], c.want)
			}
		})
	}
}

func TestApplyRefuses(t *testing.T) {
	property := Value{File: "pom.xml", Section: "properties", Name: "x.version", Text: "1"}
	with := func(change func(*Value)) Value {
		v := property
		change(&v)
		return v
	}
	for _, c := range []struct {
		name  string
		file  string
		value Value
		to    string
		want  string
	}{
		{"another text", editable, with(func(v *Value) { v.Text = "3" }), "2", `it writes "1" and not "3"`},
		{"no such name", editable, with(func(v *Value) { v.Name = "z" }), "2", "does not hold it"},
		{"a property twice", editable, with(func(v *Value) { v.Name = "twice" }), "3", "2 times"},
		{"an entry of the name with another classifier", editable, with(func(v *Value) { v.Section, v.Name, v.Classifier = "dependencies", "g:pair", "x" }), "2", "does not hold it"},
		{"an entry without a version", editable, with(func(v *Value) { v.Section, v.Name = "dependencies", "g:managed" }), "2", "no version"},
		{"a text with a comment", editable, with(func(v *Value) { v.Name = "noted" }), "2", "comment"},
		{"no such profile", editable, with(func(v *Value) { v.Profile = "q" }), "2", "0 profiles"},
		{"no such section", editable, with(func(v *Value) { v.Section = "build" }), "2", "no such section"},
		{"no such file", editable, with(func(v *Value) { v.File = "a/pom.xml" }), "2", "not among the files"},
		{"no text", editable, property, "", "not a version text"},
		{"added, but there", editable, with(func(v *Value) { v.Text = "" }), "2", "already"},
		{"added, but there and empty", editable, with(func(v *Value) { v.Name, v.Text = "empty", "" }), "2", "already"},
		{"added to a profile", editable, with(func(v *Value) { v.Name, v.Profile, v.Text = "n", "p", "" }), "2", "nothing is added to a profile"},
		{"an added declaration", editable, with(func(v *Value) { v.Section, v.Name, v.Text = "dependencies", "g:n", "" }), "2", "nothing is added to this section"},
		{"an added entry without a group", editable, with(func(v *Value) { v.Section, v.Name, v.Text = "dependencyManagement", "n", "" }), "2", "no group"},
		{"an added name that is markup", editable, with(func(v *Value) { v.Name, v.Text = "a/><b", "" }), "2", ""},
		{"an added name that another one is read for", editable, with(func(v *Value) { v.Name, v.Text = "n ", "" }), "2", "does not hold it"},
		{"two profiles with one id", `<project><profiles><profile><id>p</id></profile><profile><id>p</id></profile></profiles></project>`, with(func(v *Value) { v.Profile = "p" }), "2", "2 profiles"},
		{"not XML", "version: 1", property, "2", "it holds no element"},
		{"XML that is cut off", editable[:len(editable)-5], property, "2", "cannot be changed"},
		{"another document", "<settings/>", property, "2", "its root element is <settings> and not <project>"},
		{"elements with a prefix", `<m:project xmlns:m="x"/>`, with(func(v *Value) { v.Text = "" }), "2", "its root element is <m:project> and not <project>"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := Apply(map[string][]byte{"pom.xml": []byte(c.file)}, c.value, c.to)
			var refused *NotApplied
			if !errors.As(err, &refused) || !strings.Contains(err.Error(), c.want) || got != nil {
				t.Errorf("%v, %d files", err, len(got))
			}
		})
	}
}

// A change of a value leaves every byte outside its text, in every project of the cases.
func TestApplyKeepsEveryOtherByte(t *testing.T) {
	changed := 0
	for name := range readEdits(t) {
		f := loadVariant(t, name, "before")
		for _, file := range f.sortedFiles() {
			got, err := Apply(f.files, Value{File: file, Section: "properties", Name: "maven.compiler.release", Text: "17"}, "21")
			if err != nil {
				t.Fatal(err)
			}
			want := bytes.Replace(f.files[file], []byte("<maven.compiler.release>17<"), []byte("<maven.compiler.release>21<"), 1)
			if !bytes.Equal(got[file], want) {
				t.Errorf("%s %s", name, file)
			}
			changed++
		}
	}
	if changed < 15 {
		t.Errorf("only %d files", changed)
	}
}
