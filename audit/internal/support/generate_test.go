package support

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

var update = flag.Bool("update", false, "rewrite the generated support date snapshot")

const (
	sourcesDir   = "testdata/sources"
	snapshotFile = "support-dates.json"
	// downloadEnv names a folder with the full endoflife.date document (full.json) and, for the
	// numbering check, registry documents. Only TestReduceDownload reads it.
	downloadEnv = "AUDIT_SUPPORT_DOWNLOAD"
)

// securityPhases are the names endoflife.date gives a product's `eol` phase that a person has
// read as "the last phase with free security fixes". A new name fails the generation.
var securityPhases = []string{"Community Support", "Critical Support", "LTS support", "Limited Support", "Maintenance", "Maintenance LTS",
	"Maintenance Support", "Security Support", "Support", "Supported"}

// leftOut lists the lines of a product that a package does not have, because the package is
// numbered differently. The key is the package URL.
var leftOut = map[string]struct {
	lines  []string
	reason string
}{
	"pkg:npm/%40fortawesome/fontawesome-svg-core": {[]string{"1", "2", "3", "4", "5"},
		"versions 1.x of this package belong to Font Awesome 5; the numbers agree from 6 on"},
}

type sourceManifest struct {
	ID    string `json:"id"`
	Files []struct {
		Name   string `json:"name"`
		SHA256 string `json:"sha256"`
		Bytes  int    `json:"bytes"`
	} `json:"files"`
	EndOfLife struct {
		URL       string `json:"url"`
		Generated string `json:"generated"`
		SHA256    string `json:"sha256"`
		Bytes     int    `json:"bytes"`
		License   string `json:"license"`
		Retrieved string `json:"retrieved"`
	} `json:"endoflife"`
}

type reducedProducts struct {
	Products []reducedProduct `json:"products"`
}

type reducedProduct struct {
	Name     string        `json:"name"`
	Packages []string      `json:"packages"`
	Phase    string        `json:"phase"`
	Lines    []reducedLine `json:"lines"`
}

type reducedLine struct {
	Line   string `json:"line"`
	Ended  bool   `json:"ended"`
	Until  string `json:"until,omitempty"`
	Latest string `json:"latest,omitempty"`
}

type publisherRecords struct {
	Publishers []publisher `json:"publishers"`
}

type publisher struct {
	Product string `json:"product"`
	URL     string `json:"url"`
	Checked string `json:"checked"`
	States  string `json:"states"`
	Lines   []struct {
		Line  string `json:"line"`
		End   string `json:"end"`
		Ended bool   `json:"ended"`
	} `json:"lines"`
	Shared *struct {
		Package    string `json:"package"`
		Repository string `json:"repository"`
		States     string `json:"states"`
		Lines      []struct {
			Line     string   `json:"line"`
			Commit   string   `json:"commit"`
			Packages []string `json:"packages"`
		} `json:"lines"`
	} `json:"shared"`
}

func strict(data []byte, into any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode(into)
}

// generate builds the snapshot from the committed sources.
func generate(sources fs.FS) ([]byte, error) {
	data, err := fs.ReadFile(sources, "sources.json")
	if err != nil {
		return nil, err
	}
	var manifest sourceManifest
	if err := strict(data, &manifest); err != nil {
		return nil, fmt.Errorf("sources.json: %w", err)
	}
	files := map[string][]byte{}
	for _, f := range manifest.Files {
		data, err := fs.ReadFile(sources, f.Name)
		if err != nil {
			return nil, err
		}
		if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != f.SHA256 || len(data) != f.Bytes {
			return nil, fmt.Errorf("%s differs from sources.json", f.Name)
		}
		files[f.Name] = data
	}
	var reduced reducedProducts
	if err := strict(files["endoflife.json"], &reduced); err != nil {
		return nil, fmt.Errorf("endoflife.json: %w", err)
	}
	var stated publisherRecords
	if err := strict(files["publishers.json"], &stated); err != nil {
		return nil, fmt.Errorf("publishers.json: %w", err)
	}
	read := manifest.EndOfLife.Retrieved
	snapshot := Snapshot{Schema: Schema, ID: manifest.ID, Retrieved: read}
	products := map[string]*Product{}
	for _, source := range reduced.Products {
		if !slices.Contains(securityPhases, source.Phase) {
			return nil, fmt.Errorf("%s: phase %q has not been reviewed", source.Name, source.Phase)
		}
		if products[source.Name] != nil {
			return nil, fmt.Errorf("%s is listed twice", source.Name)
		}
		p := &Product{Name: source.Name, URL: "https://endoflife.date/" + source.Name, Checked: read}
		for _, l := range source.Lines {
			// A line that the source calls ended although its day lies ahead contradicts itself.
			if _, last, ok := parseEnd(l.Until); ok && l.Ended && !last.Before(mustDay(read)) {
				return nil, fmt.Errorf("%s %s has ended before its date", source.Name, l.Line)
			}
			p.Lines = append(p.Lines, Line{Line: l.Line, Until: l.Until, Ended: l.Ended && l.Until == ""})
		}
		for _, purl := range source.Packages {
			p.Packages = append(p.Packages, Package{PURL: purl})
		}
		products[source.Name] = p
	}
	for _, s := range stated.Publishers {
		if err := applyPublisher(products, s); err != nil {
			return nil, fmt.Errorf("%s: %w", s.Product, err)
		}
		snapshot.Retrieved = min(snapshot.Retrieved, s.Checked)
	}
	for _, name := range slices.Sorted(maps.Keys(products)) {
		p := products[name]
		sortLines(p.Lines)
		for i := range p.Packages {
			if out, ok := leftOut[p.Packages[i].PURL]; ok {
				var kept []string
				for _, l := range p.Lines {
					if !slices.Contains(out.lines, l.Line) {
						kept = append(kept, l.Line)
					}
				}
				p.Packages[i].Lines = ranges(p.Lines, kept)
			}
		}
		slices.SortFunc(p.Packages, func(a, b Package) int { return strings.Compare(a.PURL, b.PURL) })
		snapshot.Products = append(snapshot.Products, *p)
	}
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", " ")
	if err := encoder.Encode(&snapshot); err != nil {
		return nil, err
	}
	_, err = Load(out.Bytes())
	return out.Bytes(), err
}

// applyPublisher lets a publisher's own statement replace the date of each line it names, and
// adds the packages that share the product's versions, each with the lines that declare it.
func applyPublisher(products map[string]*Product, s publisher) error {
	p := products[s.Product]
	if p == nil {
		if s.Shared == nil {
			return errors.New("no source names its package")
		}
		p = &Product{Name: s.Product, URL: s.URL, Checked: s.Checked}
		products[s.Product] = p
	}
	seen := map[string]bool{}
	for _, l := range s.Lines {
		if seen[l.Line] || (l.End == "") != l.Ended {
			return fmt.Errorf("line %s is listed twice, or has no end or two", l.Line)
		}
		seen[l.Line] = true
		line := Line{Line: l.Line, Until: l.End, Ended: l.Ended, Source: s.URL, Checked: s.Checked}
		i := slices.IndexFunc(p.Lines, func(have Line) bool { return have.Line == l.Line })
		if i < 0 {
			p.Lines = append(p.Lines, line)
			continue
		}
		if _, last, ok := parseEnd(p.Lines[i].Until); l.Ended && ok && last.Before(mustDay(s.Checked)) {
			// The publisher gives no date, and the other source's date agrees that it has ended.
			continue
		}
		p.Lines[i] = line
	}
	if s.Shared == nil {
		return nil
	}
	sortLines(p.Lines)
	main := "pkg:composer/" + s.Shared.Package
	if !slices.ContainsFunc(p.Packages, func(have Package) bool { return have.PURL == main }) {
		p.Packages = append(p.Packages, Package{PURL: main})
	}
	lines := map[string][]string{}
	for _, l := range s.Shared.Lines {
		if !p.has(l.Line) {
			return fmt.Errorf("shared packages of the unlisted line %s", l.Line)
		}
		for _, name := range l.Packages {
			lines[name] = append(lines[name], l.Line)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(lines)) {
		p.Packages = append(p.Packages, Package{PURL: "pkg:composer/" + name, Lines: ranges(p.Lines, lines[name])})
	}
	return nil
}

// ranges writes the kept lines as runs of neighbours in the product's sorted lines.
func ranges(all []Line, kept []string) [][2]string {
	out := [][2]string{}
	open := false
	for _, l := range all {
		switch {
		case !slices.Contains(kept, l.Line):
			open = false
		case open:
			out[len(out)-1][1] = l.Line
		default:
			out, open = append(out, [2]string{l.Line, l.Line}), true
		}
	}
	return out
}

func sortLines(lines []Line) {
	slices.SortFunc(lines, func(a, b Line) int { return compareLines(a.Line, b.Line) })
}

func mustDay(value string) time.Time {
	t, err := time.Parse(time.DateOnly, value)
	if err != nil {
		panic(err)
	}
	return t
}

func TestSnapshotGenerated(t *testing.T) {
	got, err := generate(os.DirFS(sourcesDir))
	if err != nil {
		t.Fatal(err)
	}
	if *update {
		if err := os.WriteFile(snapshotFile, got, 0644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(snapshotFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("%s differs from its sources; run this test with -update and review the diff", snapshotFile)
	}
}

// changedSources returns the committed sources with one text of one file replaced, and with the
// digest of the changed file unless keepDigest is set.
func changedSources(t *testing.T, file, old, replacement string, keepDigest bool) fs.FS {
	t.Helper()
	files := fstest.MapFS{}
	for _, name := range []string{"sources.json", "endoflife.json", "publishers.json"} {
		data, err := os.ReadFile(filepath.Join(sourcesDir, name))
		if err != nil {
			t.Fatal(err)
		}
		files[name] = &fstest.MapFile{Data: data}
	}
	before := files[file].Data
	after := bytes.Replace(before, []byte(old), []byte(replacement), 1)
	if bytes.Equal(before, after) {
		t.Fatalf("%s does not contain %q", file, old)
	}
	files[file].Data = after
	if !keepDigest {
		was, is := sha256.Sum256(before), sha256.Sum256(after)
		manifest := strings.Replace(string(files["sources.json"].Data), hex.EncodeToString(was[:]), hex.EncodeToString(is[:]), 1)
		manifest = strings.Replace(manifest, fmt.Sprintf(`"bytes": %d}`, len(before)), fmt.Sprintf(`"bytes": %d}`, len(after)), 1)
		files["sources.json"].Data = []byte(manifest)
	}
	return files
}

// TestPublisherEnded checks a line that the publisher calls ended without a date: a past date of
// the other source stays, and a later one is dropped.
func TestPublisherEnded(t *testing.T) {
	const line = `{"line": "14", "ended": true, "until": "2025-10-26"`
	for _, c := range []struct{ replacement, until, source string }{
		{`{"line": "14", "ended": true, "until": "2025-10-27"`, "2025-10-27", "https://endoflife.date/nextjs"},
		{`{"line": "14", "ended": false, "until": "2027-10-26"`, "", "https://nextjs.org/support-policy"},
		{`{"line": "14", "ended": false`, "", "https://nextjs.org/support-policy"},
	} {
		data, err := generate(changedSources(t, "endoflife.json", line, c.replacement, false))
		if err != nil {
			t.Fatal(err)
		}
		s, err := Load(data)
		if err != nil {
			t.Fatal(err)
		}
		got := s.Lookup(Installed{Ecosystem: "npm", Name: "next", Version: "14.2.0", Release: true, Public: true}, mustDay("2026-12-23"))
		if got.Status != "ended" || got.Until != c.until || got.Source != c.source {
			t.Errorf("%s: got %+v", c.replacement, got)
		}
	}
}

// TestLeftOutLines checks a package that has none of its product's lines: it gets no date, also
// after the snapshot was saved and read again.
func TestLeftOutLines(t *testing.T) {
	const purl = "pkg:npm/%40fortawesome/fontawesome-svg-core"
	before := leftOut[purl]
	t.Cleanup(func() { leftOut[purl] = before })
	every := before
	every.lines = []string{"1", "2", "3", "4", "5", "6", "7"}
	leftOut[purl] = every
	data, err := generate(os.DirFS(sourcesDir))
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		s, err := Load(data)
		if err != nil {
			t.Fatal(err)
		}
		got := s.Lookup(Installed{Ecosystem: "npm", Name: "@fortawesome/fontawesome-svg-core", Version: "1.2.36", Release: true, Public: true}, mustDay("2026-12-23"))
		if got != unknown("line_not_listed") {
			t.Errorf("got %+v", got)
		}
		data = s.Bytes()
	}
}

// TestRetrieved checks that the snapshot is as old as the source that was read first, so that
// refreshing only one source does not make it look new.
func TestRetrieved(t *testing.T) {
	for _, c := range []struct{ file, old, changed string }{
		{"publishers.json", `"checked": "2026-12-23"`, `"checked": "2026-12-22"`},
		{"sources.json", `"retrieved": "2026-12-23"`, `"retrieved": "2026-12-22"`},
	} {
		data, err := generate(changedSources(t, c.file, c.old, c.changed, c.file == "sources.json"))
		if err != nil {
			t.Fatal(err)
		}
		s, err := Load(data)
		if err != nil {
			t.Fatal(err)
		}
		if s.Retrieved != "2026-12-22" {
			t.Errorf("%s: retrieved %s", c.file, s.Retrieved)
		}
	}
}

func TestGenerateRejects(t *testing.T) {
	for _, c := range []struct {
		name, file, old, new, want string
		keepDigest                 bool
	}{
		{"changed source", "publishers.json", `"end": "2027-01-31"`, `"end": "2027-02-28"`, "differs from sources.json", true},
		{"unreviewed phase", "endoflife.json", `"phase": "Maintenance LTS"`, `"phase": "Paid LTS"`, "has not been reviewed", false},
		{"duplicate package", "endoflife.json", `"pkg:npm/vue"`, `"pkg:npm/react"`, "listed twice", false},
		{"malformed date", "publishers.json", `"end": "2027-01-31"`, `"end": "2027-02-30"`, "malformed date", false},
		{"malformed source date", "endoflife.json", `"until": "2027-10-22"`, `"until": "October 2027"`, "malformed date", false},
		{"malformed line", "endoflife.json", `{"line": "16", "ended": false, "until": "2027-10-22"`, `{"line": "16.x", "ended": false, "until": "2027-10-22"`, "malformed line", false},
		{"ended before its date", "endoflife.json", `"ended": false, "until": "2027-10-22"`, `"ended": true, "until": "2027-10-22"`, "ended before its date", false},
		{"line twice", "publishers.json", `{"line": "21", "end": "2027-06"}`, `{"line": "22", "end": "2027-06"}`, "listed twice", false},
		{"unknown field", "publishers.json", `"states": "Security releases`, `"note": "Security releases`, "unknown field", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := changedSources(t, c.file, c.old, c.new, c.keepDigest)
			if _, err := generate(files); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want an error with %q", err, c.want)
			}
		})
	}
}

// TestReduceDownload reduces a downloaded endoflife.date document to endoflife.json and compares
// it with the committed file. For each line it also looks for the latest release in the
// package's registry document, when that was downloaded, because a package can be numbered
// differently from the product. It sends no request and is skipped without a download.
func TestReduceDownload(t *testing.T) {
	dir := os.Getenv(downloadEnv)
	if dir == "" {
		t.Skip(downloadEnv + " is not set")
	}
	data, err := os.ReadFile(filepath.Join(dir, "full.json"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := reduce(data)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(sourcesDir, "endoflife.json")
	if *update {
		if err := os.WriteFile(file, got, 0644); err != nil {
			t.Fatal(err)
		}
	}
	sum := sha256.Sum256(data)
	t.Logf("full.json: sha256 %s, %d bytes", hex.EncodeToString(sum[:]), len(data))
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s differs from the download; run this test with -update and review the diff", file)
	}
	var reduced reducedProducts
	if err := strict(got, &reduced); err != nil {
		t.Fatal(err)
	}
	for _, p := range reduced.Products {
		for _, purl := range p.Packages {
			address, name := registryDocument(purl)
			doc, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				t.Logf("not compared: curl -fsSL -o %s %s", name, address)
				continue
			}
			for _, l := range p.Lines {
				if l.Latest != "" && !slices.Contains(leftOut[purl].lines, l.Line) &&
					!bytes.Contains(doc, []byte(`"`+l.Latest+`"`)) && !bytes.Contains(doc, []byte(`"v`+l.Latest+`"`)) {
					t.Logf("check the numbering: %s line %s, release %s is not in the registry", purl, l.Line, l.Latest)
				}
			}
		}
	}
}

func registryDocument(purl string) (address, file string) {
	kind, name, _ := strings.Cut(strings.TrimPrefix(purl, "pkg:"), "/")
	name, _ = url.PathUnescape(name)
	file = kind + "-" + strings.NewReplacer("/", "-", "@", "").Replace(name) + ".json"
	switch kind {
	case "npm":
		return "https://registry.npmjs.org/" + strings.Replace(name, "/", "%2F", 1), file
	case "pypi":
		return "https://pypi.org/pypi/" + name + "/json", file
	}
	return "https://packagist.org/packages/" + name + ".json", file
}

// reduce keeps the products that name an npm, PyPI or Packagist package, and of each only what
// the snapshot needs.
func reduce(data []byte) ([]byte, error) {
	var full struct {
		Result []struct {
			Name        string `json:"name"`
			Identifiers []struct{ ID, Type string }
			Labels      struct {
				EOL string `json:"eol"`
			} `json:"labels"`
			Releases []struct {
				Name    string  `json:"name"`
				IsEOL   bool    `json:"isEol"`
				EOLFrom *string `json:"eolFrom"`
				Latest  *struct {
					Name string `json:"name"`
				} `json:"latest"`
			} `json:"releases"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &full); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	text := func(v any) string {
		encoded, _ := json.Marshal(v)
		return string(encoded)
	}
	out.WriteString("{\n \"products\": [")
	first := true
	for _, p := range full.Result {
		var packages []string
		for _, id := range p.Identifiers {
			if id.Type == "purl" && purlKey(id.ID) != "" {
				packages = append(packages, text(id.ID))
			}
		}
		if packages == nil {
			continue
		}
		if !first {
			out.WriteString(",")
		}
		first = false
		fmt.Fprintf(&out, "\n  {\"name\": %s, \"packages\": [%s], \"phase\": %s, \"lines\": [", text(p.Name), strings.Join(packages, ", "), text(p.Labels.EOL))
		for i, r := range p.Releases {
			if i > 0 {
				out.WriteString(",")
			}
			fmt.Fprintf(&out, "\n   {\"line\": %s, \"ended\": %t", text(r.Name), r.IsEOL)
			if r.EOLFrom != nil {
				fmt.Fprintf(&out, ", \"until\": %s", text(*r.EOLFrom))
			}
			if r.Latest != nil {
				fmt.Fprintf(&out, ", \"latest\": %s", text(r.Latest.Name))
			}
			out.WriteString("}")
		}
		out.WriteString("\n  ]}")
	}
	out.WriteString("\n ]\n}\n")
	return out.Bytes(), nil
}
