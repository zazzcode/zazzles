package cyclonedx

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

const root = `"metadata":{"component":{"type":"application","bom-ref":"app","group":"t","name":"app","version":"1"}}`

func lib(ref, purl string) string {
	return fmt.Sprintf(`{"type":"library","bom-ref":%q,"name":"n-%s","version":"0","purl":%q}`, ref, ref, purl)
}

func needs(ref string, on ...string) string {
	return fmt.Sprintf(`{"ref":%q,"dependsOn":["%s"]}`, ref, strings.Join(on, `","`))
}

// doc joins the parts of a document of version 1.6.
func doc(parts ...string) string {
	return `{"bomFormat":"CycloneDX","specVersion":"1.6",` + strings.Join(parts, ",") + "}"
}

func components(list ...string) string   { return `"components":[` + strings.Join(list, ",") + "]" }
func dependencies(list ...string) string { return `"dependencies":[` + strings.Join(list, ",") + "]" }

// supply reads a document and checks what holds for every inventory.
func supply(t *testing.T, data string) (inventory.Inventory, error) {
	t.Helper()
	i, err := Read("bom.json", []byte(data))
	if err != nil {
		var refused *Refused
		if !errors.As(err, &refused) || refused.Problem == "" {
			t.Errorf("error %#v", err)
		}
		return i, err
	}
	encoded, err := inventory.Encode(i)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := inventory.Decode(encoded); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte(data))
	if name, got := i.SuppliedFile(); name != "bom.json" || got != hex.EncodeToString(digest[:]) {
		t.Errorf("limits %v", i.Limits)
	}
	if (subjects(i, LimitScopeNotSplit) == nil) == (subjects(i, LimitScopeFromMark) == nil) || i.Level != inventory.Built || len(i.Modules) != 1 {
		t.Errorf("level %s, limits %v", i.Level, i.Limits)
	}
	return i, nil
}

// subjects returns nil when there is no such limit.
func subjects(i inventory.Inventory, kind string) []string {
	for _, l := range i.Limits {
		if l.Kind == kind {
			return l.Subjects
		}
	}
	return nil
}

// short writes a module: each package, with * when it is direct and ^ when it is development, then each edge.
func short(i inventory.Inventory) string {
	var texts []string
	for _, p := range i.Modules[0].Packages {
		text := p.ID()
		if p.Direct {
			text += "*"
		}
		if p.Dev {
			text += "^"
		}
		if p.Scope != map[bool]string{true: "test", false: "compile"}[p.Dev] {
			text += "?"
		}
		texts = append(texts, text)
	}
	for _, e := range i.Modules[0].Edges {
		texts = append(texts, e.From+">"+e.To)
	}
	return strings.Join(texts, " ")
}

func TestCycloneDXToInventory(t *testing.T) {
	var ten, tenNeeds []string
	tenWant := ""
	for n := range 10 {
		ten = append(ten, lib(fmt.Sprint(n), fmt.Sprintf("pkg:maven/g/a%d@1", n)))
		tenWant += fmt.Sprintf("g:a%d@1", n)
		if n == 0 {
			tenWant += "*"
			tenNeeds = append(tenNeeds, needs("app", "0"))
		} else {
			tenNeeds = append(tenNeeds, needs(fmt.Sprint(n-1), fmt.Sprint(n)))
		}
		tenWant += " "
	}
	tenWant += ">g:a0@1"
	for n := range 9 {
		tenWant += fmt.Sprintf(" g:a%d@1>g:a%d@1", n, n+1)
	}
	a, b := lib("a", "pkg:maven/g/a@1"), lib("b", "pkg:maven/g/b@2")
	for _, c := range []struct {
		title, data, want string
		notMaven          []string
		noVersion         []string
		unreached         []string
	}{
		{title: "ten packages", data: doc(root, components(ten...), dependencies(tenNeeds...)), want: tenWant},
		{title: "others are left out", data: doc(root, components(a, `{"type":"library","bom-ref":"x","name":"x"}`, lib("y", "pkg:npm/%40s/y@1"), b),
			dependencies(needs("app", "a", "x"), needs("x", "b"), needs("a", "y"))),
			want: "g:a@1* g:b@2 >g:a@1", notMaven: []string{"n-y@0", "x"}, unreached: []string{"g:b@2"}},
		{title: "two classifiers", data: doc(root, components(a, b, lib("a2", "pkg:maven/g/a@1?classifier=tests&type=jar")),
			dependencies(needs("app", "a2"), needs("a2", "b", "a"), needs("a", "b"))),
			want: "g:a@1* g:b@2 >g:a@1 g:a@1>g:b@2"},
		{title: "two versions", data: doc(root, components(lib("a2", "pkg:maven/g/a@2"), a), dependencies(needs("app", "a", "a2"))),
			want: "g:a@1* g:a@2* >g:a@1 >g:a@2"},
		{title: "no dependencies", data: doc(root, components(b, a)), want: "g:a@1 g:b@2", unreached: []string{"g:a@1", "g:b@2"}},
		{title: "no root", data: doc(components(a, b), dependencies(needs("a", "b"))), want: "g:a@1 g:b@2 g:a@1>g:b@2", unreached: []string{"g:a@1", "g:b@2"}},
		{title: "a root without a reference", data: doc(`"metadata":{"component":{"name":"app"}}`, components(a, b), dependencies(needs("", "a"), needs("a", "b"))),
			want: "g:a@1 g:b@2 g:a@1>g:b@2", unreached: []string{"g:a@1", "g:b@2"}},
		{title: "no edge from the root", data: doc(root, components(a, b), dependencies(needs("a", "b"))), want: "g:a@1 g:b@2 g:a@1>g:b@2", unreached: []string{"g:a@1", "g:b@2"}},
		{title: "unknown references", data: doc(root, components(a), dependencies(needs("app", "a", "none"), needs("other", "a"))),
			want: "g:a@1* >g:a@1"},
		{title: "a cycle, and one through the project", data: doc(root, components(a, b), dependencies(needs("app", "a", "a"), needs("a", "b"), needs("b", "a", "app"))),
			want: "g:a@1* g:b@2 >g:a@1 g:a@1>g:b@2 g:b@2> g:b@2>g:a@1"},
		{title: "the project among its components", data: doc(root, components(lib("app", "pkg:maven/t/app@1"), a), dependencies(needs("app", "a"))),
			want: "g:a@1* >g:a@1"},
		{title: "components inside a component", data: doc(root, components(`{"bom-ref":"f","name":"f","type":"file","components":[`+a+`]}`), dependencies(needs("app", "a"))),
			want: "g:a@1* >g:a@1", notMaven: []string{"f"}},
		{title: "two others with one name", data: doc(root, components(a, `{"name":"x"}`, `{"name":"x"}`)), want: "g:a@1", notMaven: []string{"x", "x"}, unreached: []string{"g:a@1"}},
		{title: "forms of a package URL", data: doc(root, components(lib("1", "PKG:Maven/g/a@1#sub"), lib("2", "pkg://maven/g/b@2%2B3"), lib("3", "pkg:maven/g/c"))),
			want: "g:a@1 g:b@2+3 g:c@0", unreached: []string{"g:a@1", "g:b@2+3", "g:c@0"}},
		{title: "package URLs that name no version of a package", data: doc(root, components(a, lib("1", "pkg:maven/a@1"), lib("2", "pkg:maven/g/a/b@1"),
			lib("3", "pkg:maven/g/a@%5B1,2)"), lib("4", "pkg:maven/g/%2e%2e%2fa@1"), lib("5", "pkg:maven/g/a@%zz"), lib("6", "pkg:maven/g/a@$%7Bv%7D"), lib("7", "maven/g/a@1"))),
			want: "g:a@1", notMaven: []string{"n-7@0"}, noVersion: []string{"n-1@0", "n-2@0", "n-3@0", "n-4@0", "n-5@0", "n-6@0"}, unreached: []string{"g:a@1"}},
		{title: "fields that are not read", data: doc(root, components(a), `"x":{"y":[1,null]}`, `"vulnerabilities":"no","externalReferences":[{"url":"https://example.test"}]`),
			want: "g:a@1", unreached: []string{"g:a@1"}},
		{title: "a byte order mark", data: "\ufeff" + doc(root, components(a)), want: "g:a@1", unreached: []string{"g:a@1"}},
		{title: "a component inside the project", data: doc(`"metadata":{"component":{"bom-ref":"app","name":"app","components":[`+lib("m", "pkg:maven/t/m@1")+`]}}`, components(a, b),
			dependencies(needs("app", "m"), needs("m", "b"), needs("app", "a"))), want: "g:a@1* g:b@2 t:m@1* >g:a@1 >t:m@1 t:m@1>g:b@2"},
		{title: "a package behind an unknown reference", data: doc(root, components(a, b), dependencies(needs("app", "zz", "a"), needs("zz", "b"))),
			want: "g:a@1* g:b@2 >g:a@1", unreached: []string{"g:b@2"}},
	} {
		t.Run(c.title, func(t *testing.T) {
			i, err := supply(t, c.data)
			if err != nil {
				t.Fatal(err)
			}
			if got := short(i); got != c.want {
				t.Errorf("%s\nand not\n%s", got, c.want)
			}
			for kind, want := range map[string][]string{LimitNotMaven: c.notMaven, LimitNoVersion: c.noVersion, LimitPathsUnknown: c.unreached} {
				if got := subjects(i, kind); !slices.Equal(got, want) {
					t.Errorf("%s %q and not %q", kind, got, want)
				}
			}
			if subjects(i, LimitScopeNotSplit) == nil {
				t.Error("a document without a mark splits the scope")
			}
		})
	}
}

// marked is a component with the mark of a test package.
func marked(ref, purl, value string) string {
	return strings.TrimSuffix(lib(ref, purl), "}") + `,"properties":[{"name":"other","value":"true"},{"name":"cdx:maven:package:test","value":"` + value + `"}]}`
}

func TestDevelopmentMark(t *testing.T) {
	twice := func(first, second string) string {
		return fmt.Sprintf(`{"bom-ref":"a","purl":"pkg:maven/g/a@1","properties":[{"name":%[1]q,"value":%[2]q},{"name":%[1]q,"value":%[3]q}]}`, testMark, first, second)
	}
	a, b := marked("a", "pkg:maven/g/a@1", "false"), marked("b", "pkg:maven/g/b@2", "true")
	for _, c := range []struct {
		title, data, want string
		split             bool
	}{
		{"each component", doc(root, components(a, b), dependencies(needs("app", "a", "b"))), "g:a@1* g:b@2*^ >g:a@1 >g:b@2", true},
		{"one component only", doc(root, components(lib("a", "pkg:maven/g/a@1"), b)), "g:a@1 g:b@2^", true},
		{"no test package", doc(root, components(a)), "g:a@1", true},
		{"two artifacts of one package", doc(root, components(marked("t", "pkg:maven/g/a@1?classifier=tests", "true"), a)), "g:a@1", true},
		{"another property", doc(root, components(`{"purl":"pkg:maven/g/a@1","properties":[{"name":"x","value":"true"},{}]}`)), "g:a@1", false},
		{"no property", doc(root, components(`{"purl":"pkg:maven/g/a@1","properties":null}`)), "g:a@1", false},
		{"both values, true last", doc(root, components(twice("false", "true"), b)), "g:a@1 g:b@2^", true},
		{"both values, false last", doc(root, components(twice("true", "false"), b)), "g:a@1 g:b@2^", true},
		{"the same value twice", doc(root, components(twice("true", "true"))), "g:a@1^", true},
		{"a value that is no mark beside one", doc(root, components(twice("true", "True"))), "g:a@1", true},
		{"True", doc(root, components(marked("a", "pkg:maven/g/a@1", "True"))), "g:a@1", false},
		{"1", doc(root, components(marked("a", "pkg:maven/g/a@1", "1"))), "g:a@1", false},
		{"an empty value", doc(root, components(marked("a", "pkg:maven/g/a@1", ""))), "g:a@1", false},
		{"only on a component that is not Maven", doc(root, components(lib("a", "pkg:maven/g/a@1"), marked("n", "pkg:npm/n@1", "true"))), "g:a@1", false},
		{"only on a Maven package without a group", doc(root, components(lib("a", "pkg:maven/g/a@1"), marked("n", "pkg:maven/n@1", "false"))), "g:a@1", false},
		// CycloneDX has a scope of its own. It is not read.
		{"the scope field", doc(root, components(`{"purl":"pkg:maven/g/a@1","scope":"optional"}`, `{"purl":"pkg:maven/g/b@1","scope":"excluded"}`)), "g:a@1 g:b@1", false},
	} {
		t.Run(c.title, func(t *testing.T) {
			i, err := supply(t, c.data)
			if err != nil {
				t.Fatal(err)
			}
			if got := short(i); got != c.want || (subjects(i, LimitScopeFromMark) != nil) != c.split {
				t.Errorf("%s, limits %v", got, i.Limits)
			}
			for _, e := range i.Modules[0].Edges {
				if (e.Scope == "test") != (e.To == "g:b@2") {
					t.Errorf("edge %+v", e)
				}
			}
		})
	}
}

func TestProjectName(t *testing.T) {
	i, err := supply(t, doc(root, components(lib("a", "pkg:maven/g/a@1"))))
	if err != nil || i.Modules[0].Name != "t:app" || i.Modules[0].Version != "1" {
		t.Errorf("%+v %v", i.Modules, err)
	}
	i, err = supply(t, doc(`"metadata":{"component":{"bom-ref":"r","name":"/Users/someone/work/app","version":"C:\\builds\\7"}}`, components(lib("a", "pkg:maven/g/a@1"))))
	if err != nil || i.Modules[0].Name != "app" || i.Modules[0].Version != "7" {
		t.Errorf("%+v %v", i.Modules, err)
	}
}

func TestRefused(t *testing.T) {
	a := components(lib("a", "pkg:maven/g/a@1"))
	for title, c := range map[string]struct {
		data string
		want Problem
	}{
		"empty":                             {"", NotJSON},
		"XML":                               {`<bom xmlns="http://cyclonedx.org/schema/bom/1.6"/>`, NotJSON},
		"cut off":                           {`{"bomFormat":"CycloneDX","specVersion":"1.6","components":[`, NotJSON},
		"text after it":                     {doc(a) + "x", NotJSON},
		"a field twice":                     {doc(a, a), NotJSON},
		"a list":                            {"[]", NotCycloneDX},
		"null":                              {"null", NotCycloneDX},
		"another format":                    {`{"bomFormat":"SPDX","specVersion":"1.6"}`, NotCycloneDX},
		"SPDX":                              {`{"spdxVersion":"SPDX-2.3","components":7}`, NotCycloneDX},
		"a format of no text":               {`{"bomFormat":1,"specVersion":"1.6"}`, NotCycloneDX},
		"components of no list":             {doc(`"components":{}`), NotCycloneDX},
		"properties of no list":             {doc(components(`{"properties":{}}`)), NotCycloneDX},
		"a name of no text":                 {doc(components(`{"properties":[{"name":1}]}`)), NotCycloneDX},
		"a Maven package without a version": {doc(components(`{"purl":"pkg:maven/g/a"}`)), NoMavenPackage},
		"version 1.3":                       {`{"bomFormat":"CycloneDX","specVersion":"1.3",` + a + "}", UnknownVersion},
		"version 2.0":                       {`{"bomFormat":"CycloneDX","specVersion":"2.0",` + a + "}", UnknownVersion},
		"no version":                        {`{"bomFormat":"CycloneDX",` + a + "}", UnknownVersion},
		"no component":                      {doc(root), NoMavenPackage},
		"only npm":                          {doc(root, components(lib("a", "pkg:npm/a@1"))), NoMavenPackage},
		"too large":                         {doc(a) + strings.Repeat(" ", MaxSize), TooLarge},
	} {
		t.Run(title, func(t *testing.T) {
			i, err := supply(t, c.data)
			var refused *Refused
			if !errors.As(err, &refused) || refused.Problem != c.want || i.Modules != nil {
				t.Errorf("error %v, want %s", err, c.want)
			}
		})
	}
	for _, version := range []string{"1.4", "1.5", "1.6", "1.7"} {
		if _, err := supply(t, `{"bomFormat":"CycloneDX","specVersion":"`+version+`",`+a+"}"); err != nil {
			t.Errorf("%s: %v", version, err)
		}
	}
}

// refusedAs reads a document that must be refused, with this detail.
func refusedAs(t *testing.T, data []byte, problem Problem, detail string) {
	t.Helper()
	_, err := Read("bom.json", data)
	var refused *Refused
	if !errors.As(err, &refused) || refused.Problem != problem || refused.Detail != detail {
		t.Errorf("error %v", err)
	}
}

// large is a document with that many packages, each needed by the project and by another package, and
// with one name for all their groups.
func large(packages int, group string) []byte {
	list, all := make([]string, packages), make([]string, packages)
	each := make([]string, packages-1, packages)
	for n := range packages {
		ref := strconv.Itoa(n)
		list[n], all[n] = fmt.Sprintf(`{"bom-ref":%q,"purl":"pkg:maven/%s/a%d@1.0.0"}`, ref, group, n), ref
		if n > 0 {
			each[n-1] = needs(strconv.Itoa(n-1), ref)
		}
	}
	return []byte(doc(root, components(list...), dependencies(append(each, needs("app", all...))...)))
}

// A document at the bounds is read and can be saved, with names as long as usual ones.
func TestBounds(t *testing.T) {
	i, err := Read("bom.json", large(maxComponents, "org.springframework.boot.example"))
	if err != nil {
		t.Fatal(err)
	}
	if m := i.Modules[0]; len(m.Packages) != maxComponents || len(m.Edges) != 2*maxComponents-1 || subjects(i, LimitPathsUnknown) != nil {
		t.Errorf("%d packages, %d edges", len(m.Packages), len(m.Edges))
	}
	refusedAs(t, large(maxComponents+1, "g"), TooLarge, "it has more than 50000 components")
	refusedAs(t, []byte(doc(root, components(lib("a", "pkg:maven/g/a@1")), dependencies(needs("a", slices.Repeat([]string{"b"}, maxNeeds)...)))),
		TooLarge, "it has more than 150000 dependency entries")
	refusedAs(t, large(maxComponents, strings.Repeat("g", maxName)), TooLarge, "its packages and dependencies take more than 48 MiB when Audit saves them")
}

// A part of a document can be two characters long. The memory that is used stays near the size of the
// document, also when it is refused.
func TestMemoryIsBounded(t *testing.T) {
	const size = 16 << 20
	fill := func(before, part, after string) []byte {
		part += ","
		return []byte(before + strings.Repeat(part, (size-len(before)-len(after))/len(part)) + strings.TrimSuffix(part, ",") + after)
	}
	head := `{"bomFormat":"CycloneDX","specVersion":"1.6",`
	for title, data := range map[string][]byte{
		"components":        fill(head+`"components":[`, "{}", "]}"),
		"nested components": fill(head+`"components":[{"components":[`, "{}", "]}]}"),
		"dependencies":      fill(head+`"dependencies":[`, "{}", "]}"),
		"references":        fill(head+`"dependencies":[{"dependsOn":[`, `""`, "]}]}"),
		"properties":        fill(head+`"components":[{"properties":[`, "{}", "]}]}"),
		"other fields":      fill(head+`"services":[`, "{}", "]}"),
	} {
		t.Run(title, func(t *testing.T) {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			if _, err := Read("bom.json", data); err == nil {
				t.Error("the document is not refused")
			}
			runtime.ReadMemStats(&after)
			// All that was allocated, also what was freed again: more than was ever in use.
			if used := after.TotalAlloc - before.TotalAlloc; used > 4*size {
				t.Errorf("%d MiB for a document of %d MiB", used>>20, size>>20)
			}
		})
	}
}

func TestNamesThatGoIntoSubjects(t *testing.T) {
	for name, want := range map[string]string{
		"@angular/core":                    "@angular/core",
		"/Users/someone/lib/x.jar":         "x.jar",
		`C:\Users\someone\x.jar`:           "x.jar",
		"~/x.jar":                          "x.jar",
		"jar:file:/home/someone/x.jar":     "x.jar",
		"from C:/Users/someone/x.jar":      "x.jar",
		"/":                                "",
		"a\n\t b":                          "a b",
		strings.Repeat("é", maxName):       strings.Repeat("é", maxName/2) + "…",
		"org.example":                      "org.example",
		"file:///home/someone/x.jar":       "x.jar",
		"built in (/home/someone/project)": "project)",
	} {
		if got := clean(name); got != want {
			t.Errorf("clean(%q) is %q and not %q", name, got, want)
		}
	}
	if got := componentName(component{}); got == "" {
		t.Error("a component without a name has no words")
	}
	list := []string{lib("a", "pkg:maven/g/a@1")}
	for n := range model.MaxSubjects + 5 {
		list = append(list, fmt.Sprintf(`{"name":"x%04d"},{"name":"x%04d"}`, n, n))
	}
	i, err := supply(t, doc(components(list...)))
	if err != nil {
		t.Fatal(err)
	}
	names, left := subjects(i, LimitNotMaven), 2*(model.MaxSubjects+5)
	if len(names) != model.MaxSubjects+1 || names[model.MaxSubjects] != model.MoreSubjects(left-model.MaxSubjects) {
		t.Errorf("%d subjects, the last is %q", len(names), names[len(names)-1])
	}
}

// Whatever the texts of a component that is left out are, the inventory of the others can be saved, and no
// text names a path of the machine. supply checks that.
func TestOddNamesFailNothing(t *testing.T) {
	parts := []string{"'", `"`, "=", "(", "[", "{", ">", ",", ";", "`", "/", `\`, " ", ":", "~", "@", "<", "|", "C:", "é", "\u00a0", "\u2028", "a", "John <john@example.test>", "..", ""}
	random := rand.New(rand.NewPCG(1, 2))
	text := func() string {
		var out strings.Builder
		for range random.IntN(6) {
			out.WriteString(parts[random.IntN(len(parts))])
		}
		return out.String()
	}
	odd := func(group, name, version, purl string) string {
		data, err := json.Marshal(map[string]string{"group": group, "name": name, "version": version, "purl": purl})
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	list := []string{lib("a", "pkg:maven/g/a@1")}
	for _, part := range parts {
		list = append(list, odd("x"+part, "bar", "1", ""), odd("", "bar"+part, part+"/x", ""), odd(part, part, part, ""))
	}
	for range 200 {
		list = append(list, odd(text(), text(), text(), ""), odd(text(), text(), text(), "pkg:maven/"+text()))
	}
	// One document for each, so that the bound of the subjects hides none.
	for _, c := range list[1:] {
		if _, err := supply(t, doc(components(list[0], c))); err != nil {
			t.Errorf("%s: %v", c, err)
		}
	}
	for _, file := range []string{"", " ", "`", "a`/b", "/home/someone/bom.json", "x>/y", "\u202egnp.json"} {
		i, err := Read(file, []byte(doc(components(list[0]))))
		if name, _ := i.SuppliedFile(); err != nil || name == "" || strings.ContainsAny(name, "`/\u202e") {
			t.Errorf("%q: %q %v", file, name, err)
		}
	}
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// The document that a real Gradle build wrote, without the fields that are not read.
func TestGradleBuild(t *testing.T) {
	i, err := supply(t, fixture(t, "gradle.json"))
	if err != nil {
		t.Fatal(err)
	}
	m, direct, dev := i.Modules[0], 0, 0
	for _, p := range m.Packages {
		if p.Direct {
			direct++
		}
		if p.Dev {
			dev++
		}
	}
	if len(m.Packages) != 110 || dev != 27 || len(m.Edges) != 210 || direct != 19 || m.Name != "work" || m.Version != "" || len(i.Limits) != 2 || subjects(i, LimitScopeFromMark) == nil {
		t.Errorf("%s %s: %d packages, %d development, %d edges, %d direct, limits %v", m.Name, m.Version, len(m.Packages), dev, len(m.Edges), direct, i.Limits)
	}
}

// Maven's own document and the inventory that the resolver wrote for the same project.
func TestMavenBuildEqualsTheResolver(t *testing.T) {
	built, err := supply(t, fixture(t, "maven.json"))
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := inventory.Decode([]byte(fixture(t, "maven-resolved.json")))
	if err != nil {
		t.Fatal(err)
	}
	// The document has no scopes and no requirements.
	module := &resolved.Modules[0]
	for n := range module.Packages {
		module.Packages[n].Scope, module.Packages[n].Dev = "compile", false
	}
	if got, want := short(built), short(resolved); got != want || len(module.Packages) != 78 || built.Modules[0].Name != module.Name || built.Modules[0].Version != module.Version {
		t.Errorf("%s\nand not\n%s", got, want)
	}
}

// Whatever the document holds, there is no panic, and an inventory can be written.
func FuzzRead(f *testing.F) {
	f.Add([]byte(doc(root, components(lib("a", "pkg:maven/g/a@1"), lib("b", "pkg:npm/b@1")), dependencies(needs("app", "a"), needs("a", "b", "app")))))
	f.Add([]byte(doc(components(`{"purl":"pkg:maven/g/a@1","components":[{"purl":"pkg:maven//@"}]}`))))
	f.Add([]byte(`{"bomFormat":"CycloneDX","specVersion":"1.6","metadata":null,"components":[null],"dependencies":[null]}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		i, err := Read("bom.json", data)
		if err != nil {
			return
		}
		first, err := inventory.Encode(i)
		if err != nil {
			t.Fatal(err)
		}
		again, _ := Read("bom.json", data)
		if second, _ := inventory.Encode(again); !bytes.Equal(first, second) {
			t.Fatal("two readings differ")
		}
	})
}
