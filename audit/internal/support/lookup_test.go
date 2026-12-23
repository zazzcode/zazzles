package support

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func at(value string) time.Time {
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		panic(err)
	}
	return t
}

func TestLookup(t *testing.T) {
	const (
		next    = "https://nextjs.org/support-policy"
		symfony = "https://symfony.com/releases"
		express = "https://expressjs.com/en/support/"
		django  = "https://www.djangoproject.com/download/"
	)
	eol := func(name string) string { return "https://endoflife.date/" + name }
	for _, c := range []struct {
		ecosystem, name, version string
		// want is status, reason, line, until.
		want   [4]string
		source string
	}{
		{"npm", "next", "13.5.11", [4]string{"ended", "", "13", "2024-12-21"}, eol("nextjs")},
		{"pnpm", "next", "15.5.31", [4]string{"ending", "", "15", "2027-01-31"}, next},
		{"yarn", "next", "16.4.6", [4]string{"ending", "", "16", "2027-10-22"}, eol("nextjs")},
		// Only the publisher lists these ended lines.
		{"npm", "next", "8.1.0", [4]string{"ended", "", "8", ""}, next},
		{"npm", "@angular/core", "7.2.16", [4]string{"ended", "", "7", ""}, "https://angular.dev/reference/releases"},
		{"npm", "express", "0.14.1", [4]string{"ended", "", "0.14", "2010-12"}, express},
		{"npm", "next", "17.0.0", [4]string{"unknown", "line_not_listed", "", ""}, ""},
		{"npm", "next", "16.6.0-canary.3", [4]string{"unknown", "prerelease", "16", ""}, eol("nextjs")},
		{"npm", "next", "13.0.0-rc.1", [4]string{"ended", "", "13", "2024-12-21"}, eol("nextjs")},
		{"npm", "next", "latest", [4]string{"unknown", "not_a_release", "", ""}, ""},
		// A range is not a release, also on a line that has ended.
		{"npm", "next", "13.x", [4]string{"unknown", "not_a_release", "", ""}, ""},
		{"python", "django", "4.2.*", [4]string{"unknown", "not_a_release", "", ""}, ""},
		{"npm", "mongodb", "3.7.4", [4]string{"unknown", "no_policy", "", ""}, ""},
		{"npm", "react-dom", "18.3.1", [4]string{"unknown", "no_policy", "", ""}, ""},
		{"npm", "react", "18.3.1", [4]string{"unknown", "no_end_date", "18", ""}, eol("react")},
		{"npm", "express", "4.22.3", [4]string{"ending", "", "4", "2027-12"}, express},
		{"npm", "express", "5.3.0", [4]string{"unknown", "no_end_date", "5", ""}, eol("express")},
		{"npm", "@angular/core", "22.3.4", [4]string{"supported", "", "22", "2028-06"}, "https://angular.dev/reference/releases"},
		{"npm", "@fortawesome/fontawesome-svg-core", "1.2.36", [4]string{"unknown", "line_not_listed", "", ""}, ""},
		{"npm", "@fortawesome/fontawesome-svg-core", "6.7.2", [4]string{"unknown", "no_end_date", "6", ""}, eol("font-awesome")},
		{"npm", "vue", "1.0.28", [4]string{"ended", "", "1", ""}, eol("vue")},
		{"npm", "vue", "0.12.16", [4]string{"unknown", "line_not_listed", "", ""}, ""},
		// A line is numbers, not text: 1.10 is not on 1.1.
		{"python", "django", "1.10.8+local.1", [4]string{"ended", "", "1.10", "2017-12-02"}, django},
		{"python", "Django", "5.2.20", [4]string{"supported", "", "5.2", "2028-04"}, django},
		// A local version is a release, not a prerelease.
		{"python", "django", "5.2.20+local.1", [4]string{"supported", "", "5.2", "2028-04"}, django},
		{"python", "django", "5", [4]string{"ended", "", "5.0", "2025-04-02"}, django},
		{"python", "django", "6.1rc1", [4]string{"unknown", "prerelease", "6.1", ""}, django},
		{"python", "django", "6.1.post1", [4]string{"ending", "", "6.1", "2027-12"}, django},
		{"python", "django", "1!6.1", [4]string{"unknown", "not_a_release", "", ""}, ""},
		{"php", "symfony/http-foundation", "v5.4.51", [4]string{"supported", "", "5.4", "2029-02"}, symfony},
		{"php", "Symfony/Symfony", "v6.4.53", [4]string{"ending", "", "6.4", "2027-11"}, symfony},
		{"php", "symfony/polyfill-mbstring", "v1.31.0", [4]string{"unknown", "no_policy", "", ""}, ""},
		{"php", "symfony/amazon-mailer", "v5.4.1", [4]string{"unknown", "line_not_listed", "", ""}, ""},
		{"php", "symfony/yaml", "v8.2.0-BETA1", [4]string{"unknown", "prerelease", "8.2", ""}, symfony},
		{"php", "symfony/yaml", "dev-main", [4]string{"unknown", "not_a_release", "", ""}, ""},
		{"php", "symfony/yaml", "7.4.x-dev", [4]string{"unknown", "not_a_release", "", ""}, ""},
		{"php", "illuminate/support", "v12.1.0", [4]string{"ending", "", "12", "2027-02-24"}, "https://laravel.com/docs/13.x/releases"},
		{"ruby", "rails", "7.0.0", [4]string{"unknown", "no_policy", "", ""}, ""},
	} {
		got := Embedded().Lookup(Installed{Ecosystem: c.ecosystem, Name: c.name, Version: c.version, Release: true, Public: true}, at("2026-12-23T12:00:00Z"))
		if have := [4]string{got.Status, got.Reason, got.Line, got.Until}; have != c.want || got.Source != c.source || (got.Checked == "2026-12-23") != (c.source != "") {
			t.Errorf("%s %s@%s: got %+v, want %v from %q", c.ecosystem, c.name, c.version, got, c.want, c.source)
		}
		if (got.Status == model.SupportUnknown) != (got.Reason != "") || got.Status == model.SupportUnknown && got.Until != "" {
			t.Errorf("%s@%s: an unknown status needs a reason and has no date: %+v", c.name, c.version, got)
		}
	}
	for _, c := range []struct {
		p    Installed
		want string
	}{
		{Installed{Ecosystem: "npm", Name: "express", Version: "4.22.3", Public: true}, "not_a_release"},
		{Installed{Ecosystem: "npm", Name: "express", Version: "4.22.3", Release: true}, "source_not_public"},
		{Installed{Ecosystem: "python", Name: "django", Release: true, Public: true}, "not_pinned"},
	} {
		if got := Embedded().Lookup(c.p, at("2026-12-23T12:00:00Z")); got != (model.Support{Status: "unknown", Reason: c.want}) {
			t.Errorf("%+v: got %+v, want %s", c.p, got, c.want)
		}
	}
}

// TestLongestLine checks a product that lists a line and a part of it, which the built-in snapshot
// does not have today: a version belongs to the longest line that fits.
func TestLongestLine(t *testing.T) {
	s, err := Load([]byte(`{"schema": "zazzles.audit.support-dates/v1", "id": "x", "retrieved": "2026-12-23", "products": [
		{"name": "x", "url": "https://example.com/x", "checked": "2026-12-23", "packages": [{"purl": "pkg:npm/x"}],
		 "lines": [{"line": "3", "ended": true}, {"line": "3.2", "until": "2029-01"}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	for version, want := range map[string]string{"3.2.1": "3.2", "3.1.0": "3", "3.20.0": "3"} {
		got := s.Lookup(Installed{Ecosystem: "npm", Name: "x", Version: version, Release: true, Public: true}, at("2026-12-23T12:00:00Z"))
		if got.Line != want {
			t.Errorf("%s: got %+v, want line %s", version, got, want)
		}
	}
}

func TestStatus(t *testing.T) {
	for _, c := range []struct{ until, at, want string }{
		// The last day still has security fixes.
		{"2027-01-31", "2027-01-30T00:00:00Z", "ending"},
		{"2027-01-31", "2027-01-31T23:59:59Z", "ending"},
		{"2027-01-31", "2027-02-01T00:00:00Z", "ended"},
		// Days are those of UTC.
		{"2027-01-31", "2027-02-01T01:00:00+02:00", "ending"},
		{"2027-01-31", "2027-01-31T23:00:00-02:00", "ended"},
		// Exactly twelve months is within twelve months.
		{"2027-01-31", "2026-01-31T00:00:00Z", "ending"},
		{"2027-01-31", "2026-01-30T23:59:59Z", "supported"},
		// A month counts from its first day and lasts until its last.
		{"2028-02", "2027-01-31T12:00:00Z", "supported"},
		{"2028-02", "2027-02-01T00:00:00Z", "ending"},
		{"2028-02", "2028-02-29T12:00:00Z", "ending"},
		{"2028-02", "2028-03-01T00:00:00Z", "ended"},
	} {
		if got := status(Line{Until: c.until}, at(c.at)); got.Status != c.want || got.Until != c.until {
			t.Errorf("until %s at %s: got %+v, want %s", c.until, c.at, got, c.want)
		}
	}
}

func TestOnLine(t *testing.T) {
	for _, c := range []struct {
		ecosystem, name, version, other string
		same, known                     bool
	}{
		{"npm", "next", "15.0.0", "15.5.31", true, true},
		{"npm", "next", "15.0.0", "16.0.0", false, true},
		{"npm", "next", "16.0.0", "17.0.0", false, true},
		{"npm", "next", "17.0.0", "18.0.0", false, false},
		{"python", "django", "5.2.1", "5.3", false, true},
		{"npm", "mongodb", "2.2.0", "7.0.0", false, false},
	} {
		if same, known := Embedded().OnLine(c.ecosystem, c.name, c.version, c.other); same != c.same || known != c.known {
			t.Errorf("%s %s and %s: got %t %t", c.name, c.version, c.other, same, known)
		}
	}
}

func TestStale(t *testing.T) {
	for value, want := range map[string]bool{"2026-12-23T00:00:00Z": false, "2027-03-23T23:59:59Z": false, "2027-03-24T00:00:00Z": true} {
		if got := Embedded().Stale(at(value)); got != want {
			t.Errorf("%s: got %t", value, got)
		}
	}
}

func TestLoad(t *testing.T) {
	compact, err := Load(Embedded().Bytes())
	if err != nil || compact.SHA256() != Embedded().SHA256() {
		t.Fatalf("the compact form has another identity: %v", err)
	}
	valid := string(Embedded().Bytes())
	for old, changed := range map[string]string{
		`"schema":"zazzles.audit.support-dates/v1"`:                  `"schema":"zazzles.audit.support-dates/v2"`,
		`"id":"support-dates-2026-12-23"`:                            `"id":"../x"`,
		`"retrieved":"2026-12-23"`:                                   `"retrieved":"today"`,
		`"url":"https://endoflife.date/nextjs"`:                      `"url":"javascript:alert(1)"`,
		`"source":"https://nextjs.org/support-policy"`:               `"source":"http://nextjs.org/"`,
		`"purl":"pkg:npm/next"`:                                      `"purl":"pkg:gem/next"`,
		`"lines":[["6","7"]]`:                                        `"lines":[["7","6"]]`,
		`{"line":"16","until":"2027-10-22"}`:                         `{"line":"16","until":"2027-10-22","ended":true}`,
		`{"line":"14","until":"2025-10-26"}`:                         `{"line":"13","until":"2025-10-26"}`,
		`{"line":"14","until":"2025-10-26"},{"line":"15","until":"2`: `{"line":"14","until":"2025-10-26","x":1},{"line":"15","until":"2`,
	} {
		bad := strings.Replace(valid, old, changed, 1)
		if bad == valid {
			t.Fatalf("the snapshot does not contain %s", old)
		}
		if _, err := Load([]byte(bad)); err == nil {
			t.Errorf("accepted %s", changed)
		}
	}
}

// TestNoNetwork checks that nothing in the package could send a request or read a file.
func TestNoNetwork(t *testing.T) {
	allowed := []string{"bytes", "crypto/sha256", "embed", "encoding/hex", "encoding/json", "errors", "fmt", "io", "regexp", "slices",
		"strconv", "strings", "sync", "time", "github.com/zazzcode/zazzles/audit/internal/model"}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		checked++
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range file.Imports {
			if path, _ := strconv.Unquote(i.Path.Value); !slices.Contains(allowed, path) {
				t.Errorf("%s imports %s", name, path)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no file was checked")
	}
}
