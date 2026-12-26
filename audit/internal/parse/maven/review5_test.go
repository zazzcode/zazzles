package maven

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"
)

// A text that is neither UTF-8 nor UTF-16 is read byte by byte, and two different bytes are never
// the same character: every byte has a character of its own, an XML name can hold each of them,
// and the way back gives the bytes again.
func TestEveryByteHasItsOwnCharacter(t *testing.T) {
	all := make([]byte, 256)
	for i := range all {
		all[i] = byte(i)
	}
	text := fromBytes(all)
	if runes := []rune(string(text)); len(runes) != 256 || len(slices.Compact(slices.Sorted(slices.Values(runes)))) != 256 {
		t.Errorf("%d characters for 256 bytes", len(runes))
	}
	if back, err := toBytes(text); err != nil || !bytes.Equal(back, all) {
		t.Errorf("%v: the way back gives other bytes", err)
	}
	for b := 0x80; b < 0x100; b++ {
		name := "v" + string(fromBytes([]byte{byte(b)}))
		document, err := parseDocument([]byte("<" + name + ">1</" + name + ">"))
		if err != nil || document.children[0].name != name {
			t.Errorf("byte %#x is no part of a name: %v", b, err)
		}
	}
	// ASCII and the letters of ISO-8859-1 are themselves.
	if got := string(fromBytes([]byte("a\t\xe9\xd6\xf8"))); got != "a\té\u00d6\u00f8" {
		t.Errorf("%q", got)
	}
	// A text that is UTF-8 is read as UTF-8, whatever it declares.
	utf := []byte(`<?xml version="1.0" encoding="ISO-8859-1"?><propriété>1</propriété>`)
	if got := decodedBytes(utf); !bytes.Equal(got, utf) {
		t.Errorf("%q", got)
	}
	if _, err := toBytes([]byte("1€")); err == nil {
		t.Error("a character that no byte stands for was written")
	}
}

// Names that differ only in a byte that is no ASCII are different names in every encoding, and
// the editor reads the names that the resolver reads. Before, a byte outside ISO-8859-1 was read
// as "_", so two properties became one and a version was wrong without a word.
func TestNamesInOtherEncodings(t *testing.T) {
	documents := map[string]string{}
	for _, c := range []string{"g:x:1", "g:x:2", "g:x:7", "g:y:1", "g:y:2"} {
		p := strings.Split(c, ":")
		documents[p[0]+"/"+p[1]+"/"+p[2]+"/"+p[1]+"-"+p[2]+".pom"] = pomText(c, "")
	}
	registry := registryOf(documents)
	declarations := []string{`<?xml version="1.0" encoding="ISO-8859-1"?>`, `<?xml version="1.0" encoding="iso-8859-1"?>`, `<?xml version="1.0" encoding="ISO8859_1"?>`,
		`<?xml version="1.0" encoding="windows-1252"?>`, `<?xml version="1.0" encoding="ISO-8859-15"?>`, `<?xml version="1.0" encoding="ISO-8859-2"?>`, ``}
	versions := func(text string) string {
		graph, limits, err := Resolve(context.Background(), registry, "pom.xml", one(text))
		if err != nil || len(subjects(limits, LimitDeclarationsNotRead)) != 0 {
			t.Fatalf("%v %+v", err, limits)
		}
		var found []string
		for _, n := range graph.Nodes {
			found = append(found, n.Name+"@"+n.Version)
		}
		return strings.Join(found, " ")
	}
	for _, declared := range declarations {
		// \x9c is a letter in windows-1252 and a control character in ISO-8859-1; \x80 is the euro
		// sign in one and a control character in the other.
		body := "<!-- \x80 --><properties><propri\xe9t\xe9>7\n</propri\xe9t\xe9><plain>1</plain><c\x9cur>1</c\x9cur></properties>" +
			`<build><plugins><plugin><artifactId>p</artifactId><configuration><` + "\xe9" + ` ` + "\xe8" + `="1">2</` + "\xe9" + `></configuration></plugin></plugins></build>` +
			dependencies(needs("g:x:${propri\xe9t\xe9}"), needs("g:y:${c\x9cur}"))
		text := declared + "\n" + pomText("t:t:1", body)
		if got := versions(text); got != "g:x@7 g:y@1" {
			t.Errorf("%s: %s", declared, got)
		}
		// The editor keeps every byte that it does not change.
		files := map[string][]byte{"pom.xml": []byte(text)}
		changed, err := Apply(files, Value{File: "pom.xml", Section: SectionProperties, Name: "plain", Text: "1"}, "2")
		if err != nil || !bytes.Equal(changed["pom.xml"], []byte(strings.Replace(text, "<plain>1</plain>", "<plain>2</plain>", 1))) {
			t.Errorf("%s: %v\n%q", declared, err, changed["pom.xml"])
		}
		// The value that Explain offers is one that Apply can set: a property whose name is no ASCII.
		found, err := Explain(context.Background(), registry, "pom.xml", one(text))
		if err != nil || len(found.Origins) != 2 || found.Origins[0].Raise == nil {
			t.Fatalf("%s: %v %+v", declared, err, found.Origins)
		}
		raise := found.Origins[0].Raise
		if raise.Name != "propriété" || raise.Line != 2 {
			t.Errorf("%s: %+v", declared, raise)
		}
		// The line is the one of the file: the next line begins right after the text.
		if changed, err := Apply(files, *raise, "8"); err != nil || !bytes.Equal(changed["pom.xml"], []byte(strings.Replace(text, ">7\n</propri", ">8\n</propri", 1))) {
			t.Errorf("%s: %v\n%q", declared, err, changed["pom.xml"])
		}
		// A new text must be one that the bytes of the file can hold.
		if _, err := Apply(files, *raise, "8€"); err == nil {
			t.Errorf("%s: a character that the file cannot hold was written", declared)
		}
	}
	const head = `<?xml version="1.0" encoding="windows-1252"?>` + "\n"
	// A managed version that is added stands at its place in the bytes of the file, also behind
	// bytes that are no ASCII.
	documents["g/top/1/top-1.pom"] = pomText("g:top:1", dependencies(needs("g:x:1")))
	behind := head + pomText("t:t:1", "<description>"+strings.Repeat("\x80", 400)+" \xe9t\xe9</description>\n"+dependencies(needs("g:top:1")))
	found, err := Explain(context.Background(), registry, "pom.xml", one(behind))
	if err != nil || len(found.Origins) != 2 || len(found.Origins[1].Pins) == 0 {
		t.Fatalf("%v %+v", err, found.Origins)
	}
	pinned, err := Apply(map[string][]byte{"pom.xml": []byte(behind)}, found.Origins[1].Pins[0], "2")
	if err != nil {
		t.Fatal(err)
	}
	added := `<dependencyManagement>` + dependencies(`<dependency><groupId>g</groupId><artifactId>x</artifactId><version>2</version></dependency>`) + `</dependencyManagement>`
	if got := string(pinned["pom.xml"]); strings.Replace(got, added, "", 1) != behind || got == behind {
		t.Errorf("%q", got)
	}
	if got := versions(string(pinned["pom.xml"])); got != "g:top@1 g:x@2" {
		t.Errorf("with the pin: %s", got)
	}
	two := head + pomText("t:t:1", "<properties><v\xe9>1</v\xe9><v\xeb>2</v\xeb></properties>"+dependencies(needs("g:x:${v\xe9}"), needs("g:y:${v\xeb}")))
	if got := versions(two); got != "g:x@1 g:y@2" {
		t.Errorf("two names that differ in one byte: %s", got)
	}
	under := head + pomText("t:t:1", "<properties><v_>1</v_><v\xe9>2</v\xe9></properties>"+dependencies(needs("g:x:${v_}"), needs("g:y:${v\xe9}")))
	if got := versions(under); got != "g:x@1 g:y@2" {
		t.Errorf("a name with an underscore beside one with a byte: %s", got)
	}

	// The place of a parent: a path of ASCII and letters of ISO-8859-1 names the file of that name.
	parent := parentText("t:pp:1", `<dependencyManagement>`+dependencies(needs("g:x:2"))+`</dependencyManagement>`)
	child := head + `<project><modelVersion>4.0.0</modelVersion><parent><groupId>t</groupId><artifactId>pp</artifactId><version>1</version>` +
		"<relativePath>../\xe9t\xe9</relativePath></parent><artifactId>b</artifactId>" + dependencies(unversionedX) + `</project>`
	options := Options{Files: map[string][]byte{"été/pom.xml": []byte(parent), "b/pom.xml": []byte(child)}, Members: []string{"b/pom.xml"}}
	graph, _, err := Resolve(context.Background(), registry, "b/pom.xml", options)
	if n, ok := findNode(graph, "g:x"); err != nil || !ok || n.Version != "2" {
		t.Errorf("%v %+v", err, graph.Nodes)
	}
}

// A property that is written with a prefix is a property where the reader reads properties: in
// the project and in a profile. With an element in it, it is none.
func TestPrefixedPropertyOfAProfile(t *testing.T) {
	registry := registryOf(map[string]string{"g/x/1/x-1.pom": pomText("g:x:1", ""), "g/x/2/x-2.pom": pomText("g:x:2", "")})
	active := `<profiles><profile><id>q</id><activation><property><name>!unset</name></property></activation><properties><a:v>2</a:v></properties></profile></profiles>`
	graph, _, err := Resolve(context.Background(), registry, "pom.xml", one(pomText("t:t:1", active+dependencies(needs("g:x:${a:v}")))))
	if n, ok := findNode(graph, "g:x"); err != nil || !ok || n.Version != "2" {
		t.Errorf("%v %+v", err, graph.Nodes)
	}
	// <a:v><c/></a:v> sets nothing: the property of the dependency is not set, and not empty.
	_, limits, err := Resolve(context.Background(), registry, "pom.xml", one(pomText("t:t:1", `<properties><a:v><c/></a:v></properties>`+dependencies(needs("g:x:${a:v}")))))
	if got := subjects(limits, LimitDeclarationsNotRead); err != nil || !slices.Equal(got, []string{"pom.xml: declaration g:x: its version is ${a:v}, and a property is not set"}) {
		t.Errorf("%v %q", err, got)
	}
}

// Content that Maven's model keeps as it is written holds no declaration, and a property is a
// name that somebody chose. Maven builds each of these files, and nothing in them is named.
func TestFreeFormContentHoldsNoDeclaration(t *testing.T) {
	registry := registryOf(map[string]string{"g/x/1/x-1.pom": pomText("g:x:1", "")})
	x := dependencies(needs("g:x:1"))
	for title, body := range map[string]string{
		"a property":              `<properties><dependency>x</dependency></properties>` + x,
		"a property, capital":     `<properties><Dependency>x</Dependency><parent>y</parent></properties>` + x,
		"a property of a profile": `<profiles><profile><id>q</id><properties><dependency>x</dependency></properties></profile></profiles>` + x,
		"a property that is used": `<properties><dependency>1</dependency></properties>` + dependencies(needs("g:x:${dependency}")),
		"a notifier":              `<ciManagement><notifiers><notifier><type>mail</type><configuration><dependency>a</dependency></configuration></notifier></notifiers></ciManagement>` + x,
		"reports":                 x + `<reports><dependency/></reports>`,
		"a report's plugin":       `<reporting><plugins><plugin><artifactId>p</artifactId><configuration>` + needs("g:y:1") + `</configuration></plugin></plugins></reporting>` + x,
	} {
		graph, limits, err := Resolve(context.Background(), registry, "pom.xml", one(pomText("t:t:1", body)))
		if n, ok := findNode(graph, "g:x"); err != nil || !ok || n.Version != "1" || len(subjects(limits, LimitDeclarationsNotRead)) != 0 {
			t.Errorf("%s: %v %+v %+v", title, err, graph.Nodes, limits)
		}
	}
	// What is no property and no free content is still named: a list inside the properties, which
	// is no property, and a dependency in the build.
	for title, c := range map[string]struct{ body, want string }{
		"a list in the properties": {`<properties><dependencies>` + needs("g:y:1") + `</dependencies></properties>` + x, "pom.xml: line 1: <dependency> in <dependencies> is no declaration that is read"},
		"the build":                {`<build>` + dependencies(needs("g:y:1")) + `</build>` + x, "pom.xml: line 1: <dependency> in <dependencies> is no declaration that is read"},
		"with a prefix":            {`<build><z:dependency xmlns:z="urn:z"/></build>` + x, "pom.xml: line 1: <z:dependency> in <build> is no declaration that is read"},
	} {
		_, limits, err := Resolve(context.Background(), registry, "pom.xml", one(pomText("t:t:1", c.body)))
		if got := subjects(limits, LimitDeclarationsNotRead); err != nil || !slices.Equal(got, []string{c.want}) {
			t.Errorf("%s: %v %q", title, err, got)
		}
	}
	// Only the parts of a dependency that the reader reads are named when they stand twice.
	twice := dependencies(strings.Replace(needs("g:x:1"), "</dependency>", "<note>a</note><note>b</note></dependency>", 1))
	if _, limits, err := Resolve(context.Background(), registry, "pom.xml", one(pomText("t:t:1", twice))); err != nil || len(subjects(limits, LimitDeclarationsNotRead)) != 0 {
		t.Errorf("%v %+v", err, limits)
	}
}

// A parent that the reader does not read is named: it would take its packages away without a
// word. Maven refuses each of these files.
func TestUnreadParentIsNamed(t *testing.T) {
	registry := registryOf(map[string]string{
		"g/up/1/up-1.pom": parentText("g:up:1", dependencies(needs("g:x:1"))), "g/other/1/other-1.pom": parentText("g:other:1", ""), "g/x/1/x-1.pom": pomText("g:x:1", ""),
	})
	up, other := parentOf("g:up:1"), parentOf("g:other:1")
	prefixed := strings.NewReplacer("<parent>", "<z:parent>", "</parent>", "</z:parent>").Replace(up)
	for title, c := range map[string]struct {
		body, want string
		x          bool // the parent that is read brings x
	}{
		"twice":         {up + other, "pom.xml: line 1: <parent> in <project> is no parent that is read", false},
		"a capital":     {strings.NewReplacer("<parent>", "<Parent>", "</parent>", "</Parent>").Replace(up), "pom.xml: line 1: <Parent> in <project> is no parent that is read", false},
		"a prefix":      {prefixed, "pom.xml: line 1: <z:parent> in <project> is no parent that is read", false},
		"in the build":  {up + `<build>` + other + `</build>`, "pom.xml: line 1: <parent> in <build> is no parent that is read", true},
		"read, and one": {up, "", true},
	} {
		text := `<project xmlns:z="urn:z"><modelVersion>4.0.0</modelVersion>` + c.body + `<groupId>t</groupId><artifactId>t</artifactId><version>1</version></project>`
		graph, limits, err := Resolve(context.Background(), registry, "pom.xml", one(text))
		got := subjects(limits, LimitDeclarationsNotRead)
		if _, has := findNode(graph, "g:x"); err != nil || has != c.x || (c.want == "") != (len(got) == 0) || c.want != "" && !slices.Equal(got, []string{c.want}) {
			t.Errorf("%s: %v %q, x %v", title, err, got, has)
		}
	}
}

// A parent that is a file of the project is taken from the project, wherever it lies, also while
// the coordinates of the members are still being read. The registry is never asked for the exact
// coordinates of a member. Maven itself looks for such a parent in its local repository, where
// an earlier build of the project put it.
func TestParentThatIsAMemberElsewhere(t *testing.T) {
	x := map[string]string{"g/x/1/x-1.pom": pomText("g:x:1", ""), "g/x/2/x-2.pom": pomText("g:x:2", "")}
	manages := `<properties><rev>1</rev></properties><dependencyManagement>` + dependencies(needs("g:x:2")) + `</dependencyManagement>`
	root := func(modules ...string) string {
		return parentText("t:root:1", `<modules><module>`+strings.Join(modules, `</module><module>`)+`</module></modules>`)
	}
	member := func(parent, rest string) string {
		return `<project><modelVersion>4.0.0</modelVersion>` + parent + rest + dependencies(unversionedX) + `</project>`
	}
	nowhere := strings.Replace(parentOf("t:pp:1"), "</parent>", "<relativePath/></parent>", 1)
	for title, c := range map[string]struct {
		files   map[string]string
		version string
	}{
		"its version is the parent's, no path": {map[string]string{"pom.xml": root("pp", "b"), "pp/pom.xml": parentText("t:pp:1", manages),
			"b/pom.xml": member(nowhere, `<artifactId>b</artifactId>`)}, "1"},
		"its version is a property of the parent": {map[string]string{"pom.xml": root("pp", "b"), "pp/pom.xml": parentText("t:pp:1", manages),
			"b/pom.xml": member(nowhere, `<groupId>t</groupId><artifactId>b</artifactId><version>${rev}</version>`)}, "1"},
		"its version is a property of its own": {map[string]string{"pom.xml": root("pp", "b"), "pp/pom.xml": parentText("t:pp:1", manages),
			"b/pom.xml": member(nowhere, `<artifactId>b</artifactId><version>${r2}</version><properties><r2>3</r2></properties>`)}, "3"},
		// The layout of the review: the default path leads to the root, which is another project.
		"the default path leads to another file": {map[string]string{"pom.xml": root("pp", "b"), "pp/pom.xml": parentText("t:pp:1", manages),
			"b/pom.xml": member(parentOf("t:pp:1"), `<artifactId>b</artifactId><version>${project.parent.version}</version>`)}, "1"},
		"the parent writes its version with a property": {map[string]string{"pom.xml": root("pp", "b"), "pp/pom.xml": parentText("t:pp:${rev}", manages),
			"b/pom.xml": member(nowhere, `<artifactId>b</artifactId><version>${rev}</version>`)}, "1"},
		// a is read first and needs mid, which needs top: both are read when a asks for them.
		"a line of three": {map[string]string{"pom.xml": root("a", "m", "z"), "z/pom.xml": parentText("t:pp:${rev}", manages),
			"m/pom.xml": `<project><modelVersion>4.0.0</modelVersion>` + nowhere + `<artifactId>mid</artifactId><version>${rev}</version><packaging>pom</packaging></project>`,
			"a/pom.xml": member(strings.Replace(nowhere, ">pp<", ">mid<", 1), `<artifactId>b</artifactId><version>${rev}</version>`)}, "1"},
	} {
		var asked []string
		registry := registryFunc(func(_ context.Context, path string) ([]byte, bool, error) {
			asked = append(asked, path)
			text, ok := x[path]
			return []byte(text), ok, nil
		})
		options := Options{Files: map[string][]byte{}}
		file := "b/pom.xml"
		for name, text := range c.files {
			options.Files[name] = []byte(text)
			options.Members = append(options.Members, name)
			if name == "a/pom.xml" {
				file = name
			}
		}
		graph, _, err := Resolve(context.Background(), registry, file, options)
		if n, ok := findNode(graph, "g:x"); err != nil || !ok || n.Version != "2" || graph.Version != c.version {
			t.Errorf("%s: %v, version %q, %+v", title, err, graph.Version, graph.Nodes)
		}
		if slices.ContainsFunc(asked, func(path string) bool { return strings.HasPrefix(path, "t/") }) {
			t.Errorf("%s: the registry was asked for %v", title, asked)
		}
	}

	// A parent that is no file of the project is asked for, as before: here it is not held.
	options := Options{Files: map[string][]byte{"pom.xml": []byte(member(parentOf("t:pp:1"), `<artifactId>b</artifactId><version>${rev}</version>`))}, Members: []string{"pom.xml"}}
	if _, _, err := Resolve(context.Background(), registryOf(x), "pom.xml", options); err == nil || !strings.Contains(err.Error(), "t:pp:1 was not found") {
		t.Errorf("%v", err)
	}
}

// An import that is named with a version in brackets is no range for Maven: it looks for a
// version of that text, and there is none. A parent in brackets is a range.
func TestImportInBracketsIsNoRange(t *testing.T) {
	bom := parentText("g:bom:2", `<dependencyManagement>`+dependencies(needs("g:x:2"))+`</dependencyManagement>`)
	documents := map[string]string{"g/bom/2/bom-2.pom": bom, "g/x/2/x-2.pom": pomText("g:x:2", ""),
		"g/bom/maven-metadata.xml": `<metadata><versioning><versions><version>2</version></versions></versioning></metadata>`}
	imports := func(version string) string {
		return `<dependencyManagement><dependencies><dependency><groupId>g</groupId><artifactId>bom</artifactId><version>` + version +
			`</version><type>pom</type><scope>import</scope></dependency></dependencies></dependencyManagement>` + dependencies(unversionedX)
	}
	graph, _, err := Resolve(context.Background(), registryOf(documents), "pom.xml", one(pomText("t:t:1", imports("2"))))
	if n, ok := findNode(graph, "g:x"); err != nil || !ok || n.Version != "2" {
		t.Errorf("%v %+v", err, graph.Nodes)
	}
	var asked []string
	registry := registryFunc(func(_ context.Context, path string) ([]byte, bool, error) {
		asked = append(asked, path)
		text, ok := documents[path]
		return []byte(text), ok, nil
	})
	// Nothing is asked for it: no document has such a version in its path.
	if _, _, err = Resolve(context.Background(), registry, "pom.xml", one(pomText("t:t:1", imports("[2]")))); err == nil || !strings.Contains(err.Error(), "g:bom:[2] was not found") || len(asked) != 0 {
		t.Errorf("an import at [2]: %v, asked %v", err, asked)
	}
	child := `<project><modelVersion>4.0.0</modelVersion><parent><groupId>g</groupId><artifactId>bom</artifactId><version>[2]</version><relativePath/></parent><artifactId>c</artifactId><version>1</version>` +
		dependencies(unversionedX) + `</project>`
	graph, _, err = Resolve(context.Background(), registryOf(documents), "pom.xml", one(child))
	if n, ok := findNode(graph, "g:x"); err != nil || !ok || n.Version != "2" {
		t.Errorf("a parent at [2]: %v %+v", err, graph.Nodes)
	}
}
