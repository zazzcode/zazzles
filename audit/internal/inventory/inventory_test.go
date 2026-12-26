package inventory

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

const digest = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// document is the text that Encode must write for example.
const document = `{
  "schema": "zazzles.audit.inventory/v1",
  "level": "resolved",
  "modules": [
    {
      "path": ".",
      "manifest": "pom.xml",
      "manifest_sha256": "` + digest + `",
      "name": "g:root",
      "version": "1.0.0",
      "packages": [],
      "edges": []
    },
    {
      "path": "app",
      "manifest": "app/pom.xml",
      "manifest_sha256": "` + digest + `",
      "name": "g:app",
      "version": "1.0.0",
      "packages": [
        {
          "name": "g:a",
          "version": "1",
          "scope": "compile",
          "dev": false,
          "direct": true
        },
        {
          "name": "g:b",
          "version": "2",
          "scope": "test",
          "dev": true,
          "direct": false,
          "missing": "g:b-parent:2"
        }
      ],
      "edges": [
        {
          "from": "",
          "to": "g:a@1",
          "requirement": "[1,2)",
          "scope": "compile"
        },
        {
          "from": "g:a@1",
          "to": "g:b@2",
          "requirement": "2",
          "scope": "test"
        }
      ]
    }
  ],
  "limits": [
    {
      "kind": "repositories_not_contacted",
      "subjects": [
        "pom.xml: https://repo.example.test/a&b<c>"
      ]
    }
  ]
}
`

func example() Inventory {
	return Inventory{
		Schema: Schema, Level: Resolved,
		Modules: []Module{
			{Path: ".", Manifest: "pom.xml", ManifestSHA256: digest, Name: "g:root", Version: "1.0.0"},
			{Path: "app", Manifest: "app/pom.xml", ManifestSHA256: digest, Name: "g:app", Version: "1.0.0",
				Packages: []Package{
					{Name: "g:a", Version: "1", Scope: "compile", Direct: true},
					{Name: "g:b", Version: "2", Scope: "test", Dev: true, Missing: "g:b-parent:2"},
				},
				Edges: []Edge{
					{From: "", To: "g:a@1", Requirement: "[1,2)", Scope: "compile"},
					{From: "g:a@1", To: "g:b@2", Requirement: "2", Scope: "test"},
				}},
		},
		Limits: []Limit{{Kind: "repositories_not_contacted", Subjects: []string{"pom.xml: https://repo.example.test/a&b<c>"}}},
	}
}

func TestInventoryRoundTrip(t *testing.T) {
	first, err := Encode(example())
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != document {
		t.Fatalf("encoded\n%s", first)
	}
	read, err := Decode(first)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Encode(read)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Errorf("the second text differs\n%s", second)
	}
}

// An empty end of an edge is the module itself, and the releases keep the registry's order. Without
// releases the document has no such section.
func TestOptionalContentRoundTrip(t *testing.T) {
	i := example()
	i.Modules[1].Edges = append(i.Modules[1].Edges, Edge{From: "g:b@2", To: "", Requirement: "1.0.0", Scope: "compile"})
	i.Releases = []Releases{{Name: "g:a", Versions: []string{"1", "10", "2"}}, {Name: "g:b", Versions: []string{}}}
	data, err := Encode(i)
	if err != nil {
		t.Fatal(err)
	}
	read, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if e := read.Modules[1].Edges[2]; e.From != "g:b@2" || e.To != "" {
		t.Errorf("the edge to the module: %+v", e)
	}
	if len(read.Releases) != 2 || !slices.Equal(read.Releases[0].Versions, []string{"1", "10", "2"}) {
		t.Errorf("releases: %+v", read.Releases)
	}
	if again, err := Encode(read); err != nil || !bytes.Equal(again, data) {
		t.Errorf("the second text differs: %v", err)
	}
	if none, err := Decode([]byte(document)); err != nil || none.Releases != nil {
		t.Errorf("without the section: %+v, %v", none.Releases, err)
	}
}

// The other files of the target stand at the end of the document, and are absent when there is
// none.
func TestFilesOfTheTarget(t *testing.T) {
	if strings.Contains(document, `"files"`) {
		t.Fatal("the example without other files writes the section")
	}
	with := example()
	with.Files = []File{{"build/base.xml", digest}, {"parent/pom.xml", digest}}
	data, err := Encode(with)
	if err != nil {
		t.Fatal(err)
	}
	want := `  "files": [
    {
      "path": "build/base.xml",
      "sha256": "` + digest + `"
    },
    {
      "path": "parent/pom.xml",
      "sha256": "` + digest + `"
    }
  ]
}
`
	if !strings.HasSuffix(string(data), want) {
		t.Errorf("the document ends with\n%s", data[max(0, len(data)-len(want)-40):])
	}
	back, err := Decode(data)
	if err != nil || len(back.Files) != 2 || back.Files[1] != with.Files[1] {
		t.Errorf("%v %+v", err, back.Files)
	}
	if _, err := Encode(Inventory{Schema: with.Schema, Level: with.Level, Modules: with.Modules, Limits: with.Limits, Files: []File{}}); !errors.Is(err, ErrInvalid) {
		t.Errorf("an empty list is encoded: %v", err)
	}
	for name, text := range map[string]string{
		"an empty list":            strings.Replace(string(data), want, `  "files": []`+"\n}\n", 1),
		"an unknown field of file": strings.Replace(string(data), `"path": "build/base.xml",`, `"path": "build/base.xml", "size": 1,`, 1),
	} {
		if _, err := Decode([]byte(text)); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// The places that were passed stand after the files: with a digest for a file that was not used, and
// without one where no file is.
func TestPassedPlaces(t *testing.T) {
	if strings.Contains(document, `"passed"`) {
		t.Fatal("the example without passed places writes the section")
	}
	with := example()
	with.Files = []File{{"parent/pom.xml", digest}}
	with.Passed = []Passed{{"base/pom.xml", digest, "it is not the parent g:p:1 that app/pom.xml names"}, {"up/pom.xml", "", "no file is there"}}
	data, err := Encode(with)
	if err != nil {
		t.Fatal(err)
	}
	want := `  "passed": [
    {
      "path": "base/pom.xml",
      "sha256": "` + digest + `",
      "reason": "it is not the parent g:p:1 that app/pom.xml names"
    },
    {
      "path": "up/pom.xml",
      "reason": "no file is there"
    }
  ]
}
`
	if !strings.HasSuffix(string(data), want) {
		t.Errorf("the document ends with\n%s", data[max(0, len(data)-len(want)-40):])
	}
	back, err := Decode(data)
	if err != nil || !slices.Equal(back.Passed, with.Passed) {
		t.Errorf("%v %+v", err, back.Passed)
	}
	with.Passed = []Passed{}
	if _, err := Encode(with); !errors.Is(err, ErrInvalid) {
		t.Errorf("an empty list is encoded: %v", err)
	}
	for name, text := range map[string]string{
		"an empty list":             strings.Replace(string(data), want, `  "passed": []`+"\n}\n", 1),
		"an unknown field":          strings.Replace(string(data), `"path": "up/pom.xml",`, `"path": "up/pom.xml", "used": false,`, 1),
		"an empty text as a digest": strings.Replace(string(data), `"path": "up/pom.xml",`, `"path": "up/pom.xml", "sha256": "",`, 1),
	} {
		if _, err := Decode([]byte(text)); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// Every field of the document, once absent and once null. Only the optional ones may be absent.
func TestDecodeRefusesAbsentAndNull(t *testing.T) {
	i := example()
	i.Releases = []Releases{{Name: "g:a", Versions: []string{"1"}}}
	i.Files = []File{{"parent/base.xml", digest}}
	i.Passed = []Passed{{"base/pom.xml", digest, "it is another project"}}
	i.Modules[1].Packages[1].Missing = "g:p:2"
	data, err := Encode(i)
	if err != nil {
		t.Fatal(err)
	}
	optional := map[string]bool{"files": true, "passed": true, "releases": true, "missing": true}
	seen := map[string]bool{}
	var document map[string]any
	var walk func(v any, at string)
	try := func(name string, legal bool) {
		text, err := json.Marshal(document)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Decode(text); legal != (err == nil) || err != nil && !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	walk = func(v any, at string) {
		switch v := v.(type) {
		case []any:
			for _, child := range v {
				walk(child, at)
			}
		case map[string]any:
			for _, key := range slices.Sorted(maps.Keys(v)) {
				kept := v[key]
				seen[at+"/"+key] = true
				v[key] = nil
				try(at+"/"+key+" null", false)
				delete(v, key)
				try(at+"/"+key+" absent", optional[key] || at+"/"+key == "/passed/sha256")
				v[key] = kept
				walk(kept, at+"/"+key)
			}
		}
	}
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	walk(document, "")
	// 7 of the document, 7 of a module, 6 of a package, 4 of an edge, 3 of a passed place and 2 each of a limit, a file and the releases.
	if len(seen) != 33 {
		t.Errorf("%d fields were tried: %v", len(seen), slices.Sorted(maps.Keys(seen)))
	}
}

// An error quotes the start of a long text only.
func TestErrorsAreBounded(t *testing.T) {
	long := strings.Repeat("ä", 1<<19)
	for name, text := range map[string]string{
		"a value":          strings.Replace(document, `"level": "resolved"`, `"level": "`+long+`"`, 1),
		"a field's name":   strings.Replace(document, `"level":`, `"`+long+`": 1, "level":`, 1),
		"an edge":          strings.Replace(document, `"to": "g:a@1"`, `"to": "`+long+`"`, 1),
		"a package's name": strings.Replace(document, `"name": "g:b"`, `"name": "`+long+`"`, 1),
	} {
		if _, err := Decode([]byte(text)); !errors.Is(err, ErrInvalid) || len(err.Error()) > 500 || !utf8.ValidString(err.Error()) {
			t.Errorf("%s: %.600v", name, err)
		}
	}
}

func TestLevels(t *testing.T) {
	for _, level := range []string{"resolved", "locked", "built", "shipped"} {
		i := example()
		i.Level = level
		i.Modules[0].Manifest, i.Modules[0].ManifestSHA256 = "", ""
		data, err := Encode(i)
		if err != nil {
			t.Fatalf("%s: %v", level, err)
		}
		if _, err := Decode(data); err != nil {
			t.Errorf("%s: %v", level, err)
		}
	}
}

// Each row changes one thing in the document. The writer refuses what the reader refuses.
func TestRefusals(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(*Inventory)
		want   string
	}{
		{"schema", func(i *Inventory) { i.Schema = "zazzles.audit.inventory/v2" }, "schema \"zazzles.audit.inventory/v2\" is not"},
		{"level", func(i *Inventory) { i.Level = "guessed" }, "unknown level \"guessed\""},
		{"no module", func(i *Inventory) { i.Modules = nil }, "the first module is not the root"},
		{"root not first", func(i *Inventory) { i.Modules[0], i.Modules[1] = i.Modules[1], i.Modules[0] }, "the first module is not the root"},
		{"root twice", func(i *Inventory) { i.Modules[1].Path = "." }, "module \".\" is out of order or repeated"},
		{"module twice", func(i *Inventory) { i.Modules = append(i.Modules, i.Modules[1]) }, "module \"app\" is out of order or repeated"},
		{"modules not sorted", func(i *Inventory) {
			other := i.Modules[1]
			other.Path = "aaa"
			i.Modules = append(i.Modules, other)
		}, "module \"aaa\" is out of order or repeated"},
		{"path outside", func(i *Inventory) { i.Modules[1].Path = "../app" }, "is not a clean path inside the target"},
		{"path absolute", func(i *Inventory) { i.Modules[1].Path = "/app" }, "is not a clean path inside the target"},
		{"path not clean", func(i *Inventory) { i.Modules[1].Path = "app/./x" }, "is not a clean path inside the target"},
		{"path with a backslash", func(i *Inventory) { i.Modules[1].Path = `app\..\..\x` }, "is not a clean path inside the target"},
		{"manifest outside", func(i *Inventory) { i.Modules[1].Manifest = "../pom.xml" }, "is not a clean path of a file inside the target"},
		{"manifest absolute", func(i *Inventory) { i.Modules[1].Manifest = "/pom.xml" }, "is not a clean path of a file inside the target"},
		{"manifest not clean", func(i *Inventory) { i.Modules[1].Manifest = "app//pom.xml" }, "is not a clean path of a file inside the target"},
		{"manifest is a directory", func(i *Inventory) { i.Modules[1].Manifest = "." }, "is not a clean path of a file inside the target"},
		{"manifest without a digest", func(i *Inventory) { i.Modules[1].ManifestSHA256 = "" }, "the digest of manifest \"app/pom.xml\" is not a SHA-256"},
		{"digest without a manifest", func(i *Inventory) { i.Modules[1].Manifest = "" }, "is not a clean path of a file inside the target"},
		{"digest of another form", func(i *Inventory) { i.Modules[1].ManifestSHA256 = strings.ToUpper(digest) }, "the digest of manifest \"app/pom.xml\" is not a SHA-256"},
		{"package without a name", func(i *Inventory) { i.Modules[1].Packages[0].Name = "" }, "has no name or no version"},
		{"package twice", func(i *Inventory) { i.Modules[1].Packages[1] = i.Modules[1].Packages[0] }, "package g:a@1 of module \"app\" is out of order or repeated"},
		{"packages not sorted by name", func(i *Inventory) {
			p := i.Modules[1].Packages
			p[0], p[1] = p[1], p[0]
		}, "package g:a@1 of module \"app\" is out of order or repeated"},
		{"packages not sorted by version", func(i *Inventory) {
			i.Modules[1].Packages[0].Version, i.Modules[1].Packages[1].Name = "3", "g:a"
			i.Modules[1].Edges = nil
		}, "package g:a@2 of module \"app\" is out of order or repeated"},
		{"edge from nowhere", func(i *Inventory) { i.Modules[1].Edges[1].From = "g:x@1" }, "names a package that is not listed"},
		{"edge to nowhere", func(i *Inventory) { i.Modules[1].Edges[0].To = "g:a@2" }, "names a package that is not listed"},
		{"edge to a package of another module", func(i *Inventory) {
			i.Modules[0].Edges = []Edge{{To: "g:a@1"}}
		}, "names a package that is not listed"},
		{"limit kind", func(i *Inventory) { i.Limits[0].Kind = "Not contacted" }, "is not made of lower-case words"},
		{"module path with a colon", func(i *Inventory) { i.Modules[1].Path = "C:/app" }, "is not a clean path inside the target"},
		{"manifest with a colon", func(i *Inventory) { i.Modules[1].Manifest = "C:/Users/me/pom.xml" }, "is not a clean path of a file inside the target"},
		{"manifest with a NUL", func(i *Inventory) { i.Modules[1].Manifest = "app/\x00pom.xml" }, "is not a clean path of a file inside the target"},
		{"limit subject with a path of the machine", func(i *Inventory) { i.Limits[0].Subjects[0] = "pom.xml: /home/me/repo" }, "a subject of limit \"repositories_not_contacted\" holds a path"},
		{"missing with a path of the machine", func(i *Inventory) { i.Modules[1].Packages[1].Missing = `C:\Users\me\x.pom` }, "the missing document of package g:b@2 holds a path"},
		{"edge with two empty ends", func(i *Inventory) { i.Modules[1].Edges[1] = Edge{} }, "has two empty ends"},
		{"releases without a name", func(i *Inventory) { i.Releases = []Releases{{Versions: []string{"1"}}} }, "the releases of \"\" are without a name"},
		{"releases twice", func(i *Inventory) { i.Releases = []Releases{{Name: "g:a"}, {Name: "g:a"}} }, "the releases of \"g:a\" are without a name, out of order or repeated"},
		{"releases not sorted", func(i *Inventory) { i.Releases = []Releases{{Name: "g:b"}, {Name: "g:a"}} }, "the releases of \"g:a\" are without a name, out of order or repeated"},
		{"an empty release", func(i *Inventory) { i.Releases = []Releases{{Name: "g:a", Versions: []string{""}}} }, "empty or holds a space"},
		{"a release with a space", func(i *Inventory) { i.Releases = []Releases{{Name: "g:a", Versions: []string{"1 2"}}} }, "empty or holds a space"},
		{"too many releases", func(i *Inventory) {
			i.Releases = []Releases{{Name: "g:a", Versions: slices.Repeat([]string{"1"}, MaxReleases+1)}}
		}, "more than 20000"},
		{"package without a version", func(i *Inventory) { i.Modules[1].Packages[0].Version = "" }, "has no name or no version"},
		{"file with a colon", func(i *Inventory) { i.Files = []File{{"C:/base.xml", digest}} }, "is not a clean path of a file inside the target"},
		{"file outside", func(i *Inventory) { i.Files = []File{{"../base.xml", digest}} }, "is not a clean path of a file inside the target"},
		{"file absolute", func(i *Inventory) { i.Files = []File{{"/base.xml", digest}} }, "is not a clean path of a file inside the target"},
		{"file with a backslash", func(i *Inventory) { i.Files = []File{{`parent\base.xml`, digest}} }, "is not a clean path of a file inside the target"},
		{"file is a directory", func(i *Inventory) { i.Files = []File{{".", digest}} }, "is not a clean path of a file inside the target"},
		{"files not sorted", func(i *Inventory) { i.Files = []File{{"b.xml", digest}, {"a.xml", digest}} }, "file \"a.xml\" is out of order or repeated"},
		{"file twice", func(i *Inventory) { i.Files = []File{{"a.xml", digest}, {"a.xml", digest}} }, "file \"a.xml\" is out of order or repeated"},
		{"file without a digest", func(i *Inventory) { i.Files = []File{{"a.xml", ""}} }, "the digest of file \"a.xml\" is not a SHA-256"},
		{"file with a digest of another form", func(i *Inventory) { i.Files = []File{{"a.xml", strings.ToUpper(digest)}} }, "the digest of file \"a.xml\" is not a SHA-256"},
		{"place outside", func(i *Inventory) { i.Passed = []Passed{{"../pom.xml", "", "x"}} }, "passed place \"../pom.xml\" is not a clean path of a file inside the target"},
		{"place absolute", func(i *Inventory) { i.Passed = []Passed{{"/pom.xml", "", "x"}} }, "is not a clean path of a file inside the target"},
		{"place with a backslash", func(i *Inventory) { i.Passed = []Passed{{`..\pom.xml`, "", "x"}} }, "is not a clean path of a file inside the target"},
		{"place is a directory", func(i *Inventory) { i.Passed = []Passed{{".", "", "x"}} }, "is not a clean path of a file inside the target"},
		{"places not sorted", func(i *Inventory) { i.Passed = []Passed{{"b.xml", "", "x"}, {"a.xml", "", "x"}} }, "passed place \"a.xml\" is out of order or repeated"},
		{"place twice", func(i *Inventory) { i.Passed = []Passed{{"a.xml", "", "x"}, {"a.xml", digest, "x"}} }, "passed place \"a.xml\" is out of order or repeated"},
		{"place is a file that was used", func(i *Inventory) {
			i.Files, i.Passed = []File{{"a.xml", digest}}, []Passed{{"a.xml", digest, "x"}}
		}, "passed place \"a.xml\" is also a file that was used"},
		{"place is a manifest", func(i *Inventory) { i.Passed = []Passed{{"app/pom.xml", digest, "x"}} }, "passed place \"app/pom.xml\" is also a file that was used"},
		{"place with a digest of another form", func(i *Inventory) { i.Passed = []Passed{{"a.xml", strings.ToUpper(digest), "x"}} }, "the digest of passed place \"a.xml\" is not a SHA-256"},
		{"place without a reason", func(i *Inventory) { i.Passed = []Passed{{"a.xml", "", ""}} }, "the reason of passed place \"a.xml\" is empty"},
		{"place with a long reason", func(i *Inventory) { i.Passed = []Passed{{"a.xml", "", strings.Repeat("x", MaxReason+1)}} }, "longer than 200 characters"},
		{"place with a path of the machine", func(i *Inventory) { i.Passed = []Passed{{"a.xml", "", "see /home/me/a.xml"}} }, "the reason of passed place \"a.xml\" holds a path"},
		{"limit kind that ends with _", func(i *Inventory) { i.Limits[0].Kind = "not_" }, "is not made of lower-case words"},
	} {
		t.Run(c.name, func(t *testing.T) {
			changed := example()
			c.change(&changed)
			if _, err := Encode(changed); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Encode: %v", err)
			}
			data, err := marshal(changed)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Decode(data); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Decode: %v", err)
			}
		})
	}
}

// What only a text can hold.
func TestDecodeRefusesText(t *testing.T) {
	replaced := func(old, new string) string { return strings.Replace(document, old, new, 1) }
	for name, text := range map[string]string{
		"no JSON":                       "inventory",
		"truncated":                     document[:len(document)/2],
		"unknown field":                 replaced(`"level":`, `"source": "x", "level":`),
		"unknown field of a package":    replaced(`"dev":`, `"optional": true, "dev":`),
		"field in another case":         replaced(`"level":`, `"Level":`),
		"field twice":                   replaced(`"level":`, `"level": "resolved", "level":`),
		"a second document":             document + "{}",
		"no packages":                   replaced(`"packages": [],`, ""),
		"no edges":                      replaced(`"packages": [],`+"\n"+`      "edges": []`, `"packages": []`),
		"no limits":                     document[:strings.Index(document, `,`+"\n"+`  "limits"`)] + "}",
		"a limit without subjects":      replaced(`"kind": "repositories_not_contacted",`, `"kind": "a"}, {"kind": "b",`),
		"larger than the limit of size": document + strings.Repeat(" ", MaxSize),
	} {
		if _, err := Decode([]byte(text)); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
