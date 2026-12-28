package inventory

import (
	"bytes"
	"errors"
	"strings"
	"testing"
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
		{"schema", func(i *Inventory) { i.Schema = "zazzles.audit.inventory/v2" }, "schema"},
		{"level", func(i *Inventory) { i.Level = "guessed" }, "level"},
		{"no module", func(i *Inventory) { i.Modules = nil }, "first module"},
		{"root not first", func(i *Inventory) { i.Modules[0], i.Modules[1] = i.Modules[1], i.Modules[0] }, "first module"},
		{"root twice", func(i *Inventory) { i.Modules[1].Path = "." }, "order"},
		{"module twice", func(i *Inventory) { i.Modules = append(i.Modules, i.Modules[1]) }, "order"},
		{"modules not sorted", func(i *Inventory) {
			other := i.Modules[1]
			other.Path = "aaa"
			i.Modules = append(i.Modules, other)
		}, "order"},
		{"path outside", func(i *Inventory) { i.Modules[1].Path = "../app" }, "path"},
		{"path absolute", func(i *Inventory) { i.Modules[1].Path = "/app" }, "path"},
		{"path not clean", func(i *Inventory) { i.Modules[1].Path = "app/./x" }, "path"},
		{"path with a backslash", func(i *Inventory) { i.Modules[1].Path = `app\..\..\x` }, "path"},
		{"manifest outside", func(i *Inventory) { i.Modules[1].Manifest = "../pom.xml" }, "manifest"},
		{"manifest absolute", func(i *Inventory) { i.Modules[1].Manifest = "/pom.xml" }, "manifest"},
		{"manifest not clean", func(i *Inventory) { i.Modules[1].Manifest = "app//pom.xml" }, "manifest"},
		{"manifest is a directory", func(i *Inventory) { i.Modules[1].Manifest = "." }, "manifest"},
		{"manifest without a digest", func(i *Inventory) { i.Modules[1].ManifestSHA256 = "" }, "manifest"},
		{"digest without a manifest", func(i *Inventory) { i.Modules[1].Manifest = "" }, "manifest"},
		{"digest of another form", func(i *Inventory) { i.Modules[1].ManifestSHA256 = strings.ToUpper(digest) }, "digest"},
		{"file outside", func(i *Inventory) { i.Files = []File{{"../base.xml", digest}} }, "file"},
		{"file absolute", func(i *Inventory) { i.Files = []File{{"/base.xml", digest}} }, "file"},
		{"file with a backslash", func(i *Inventory) { i.Files = []File{{`parent\base.xml`, digest}} }, "file"},
		{"file is a directory", func(i *Inventory) { i.Files = []File{{".", digest}} }, "file"},
		{"files not sorted", func(i *Inventory) { i.Files = []File{{"b.xml", digest}, {"a.xml", digest}} }, "order"},
		{"file twice", func(i *Inventory) { i.Files = []File{{"a.xml", digest}, {"a.xml", digest}} }, "order"},
		{"file without a digest", func(i *Inventory) { i.Files = []File{{"a.xml", ""}} }, "digest"},
		{"file with a digest of another form", func(i *Inventory) { i.Files = []File{{"a.xml", strings.ToUpper(digest)}} }, "digest"},
		{"package without a name", func(i *Inventory) { i.Modules[1].Packages[0].Name = "" }, "name"},
		{"package twice", func(i *Inventory) { i.Modules[1].Packages[1] = i.Modules[1].Packages[0] }, "order"},
		{"packages not sorted by name", func(i *Inventory) {
			p := i.Modules[1].Packages
			p[0], p[1] = p[1], p[0]
		}, "order"},
		{"packages not sorted by version", func(i *Inventory) {
			i.Modules[1].Packages[0].Version, i.Modules[1].Packages[1].Name = "3", "g:a"
			i.Modules[1].Edges = nil
		}, "order"},
		{"edge from nowhere", func(i *Inventory) { i.Modules[1].Edges[1].From = "g:x@1" }, "edge"},
		{"edge to nowhere", func(i *Inventory) { i.Modules[1].Edges[0].To = "g:a@2" }, "edge"},
		{"edge to a package of another module", func(i *Inventory) {
			i.Modules[0].Edges = []Edge{{To: "g:a@1"}}
		}, "edge"},
		{"limit kind", func(i *Inventory) { i.Limits[0].Kind = "Not contacted" }, "limit"},
		{"limit kind that ends with _", func(i *Inventory) { i.Limits[0].Kind = "not_" }, "limit"},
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
