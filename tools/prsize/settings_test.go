package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// sizeSettings wraps a flow-style mapping as the tool's section.
func sizeSettings(body string) string {
	return "pull_request_size: " + body + "\n"
}

const smallLimits = `{"max_files_per_pr": 5, "warn_files_per_pr": 3, "warn_fixtures_per_pr": 2, "fixture_dirs": ["fixtures"]}`

// The limits and classes come from the settings file, not from the tool.
func TestLimitsComeFromSettings(t *testing.T) {
	r, base := newRepo(t, sizeSettings(smallLimits))
	r.files("src", 2)
	r.files("pkg/fixtures", 2)
	r.write("pkg/testdata/in.json")
	r.write("go.sum")
	four := r.commit("four counted")
	r.write("src/fifth.go")
	five := r.commit("five counted")

	got := r.count(base, four, declaration{})
	want := []Signal{{"size_warn", 4, 3, false}, {"fixture_warn", 2, 2, false}}
	if got.Counted != 4 || got.Size != "warn" || got.OverCap || fmt.Sprint(got.Signals) != fmt.Sprint(want) {
		t.Errorf("four: %d counted, %q, %+v", got.Counted, got.Size, got.Signals)
	}
	if len(got.Paths.Excluded) != 0 || len(got.Paths.Mirrors) != 0 {
		t.Errorf("classes the settings do not name: %+v", got.Paths)
	}
	if got := r.count(base, five, declaration{}); !got.OverCap || got.Signals[0] != (Signal{"size_exceeds", 5, 5, false}) {
		t.Errorf("five: %+v", got.Signals)
	}
}

// A pull request is measured by the settings of its base, so it cannot raise
// its own cap. A pull request that introduces the file is measured by it.
func TestSettingsComeFromTheBase(t *testing.T) {
	t.Run("a head cannot raise its own cap", func(t *testing.T) {
		r, base := newRepo(t, sizeSettings(smallLimits))
		r.put(defaultSettings, sizeSettings(`{"max_files_per_pr": 1000, "warn_files_per_pr": 900, "warn_fixtures_per_pr": 900}`))
		r.files("src", 4)
		head := r.commit("raise the cap and add files")
		got := r.count(base, head, declaration{})
		if !got.OverCap || got.Counted != 5 || got.Settings.Commit != base || got.Settings.MaxFiles != 5 {
			t.Errorf("%d counted, over cap %t, settings %+v", got.Counted, got.OverCap, got.Settings)
		}
		if next := r.count(head, head, declaration{}); next.Settings.MaxFiles != 1000 {
			t.Errorf("the next pull request still uses the old cap: %+v", next.Settings)
		}
	})

	t.Run("introduced by the head", func(t *testing.T) {
		r, base := newRepo(t, "")
		r.put(defaultSettings, sizeSettings(smallLimits))
		r.files("src", 2)
		head := r.commit("adopt the limits")
		got := r.count(base, head, declaration{})
		if got.Settings.Commit != head || got.Counted != 3 || got.Size != "warn" {
			t.Errorf("%d counted, %q, settings %+v", got.Counted, got.Size, got.Settings)
		}
	})

	t.Run("absent from both", func(t *testing.T) {
		r, base := newRepo(t, "")
		r.write("src/new.go")
		head := r.commit("change")
		if _, err := count(r.dir, base, head, defaultSettings, declaration{}); err == nil || !strings.Contains(err.Error(), "no settings file") {
			t.Errorf("missing settings: %v", err)
		}
	})
}

func TestRejectedSettings(t *testing.T) {
	limits := `"max_files_per_pr": 75, "warn_files_per_pr": 50, "warn_fixtures_per_pr": 150`
	rejected := map[string]string{
		"not a mapping":          `limits`,
		"unreadable YAML":        "pull_request_size: [",
		"empty file":             ``,
		"no section":             "other_tool: {}\n",
		"repeated key":           sizeSettings(`{` + limits + `, "max_files_per_pr": 900}`),
		"limit as text":          sizeSettings(`{"max_files_per_pr": "75", "warn_files_per_pr": 50, "warn_fixtures_per_pr": 150}`),
		"limit as a fraction":    sizeSettings(`{"max_files_per_pr": 75.5, "warn_files_per_pr": 50, "warn_fixtures_per_pr": 150}`),
		"limit as a truth value": sizeSettings(`{"max_files_per_pr": 75, "warn_files_per_pr": yes, "warn_fixtures_per_pr": 150}`),
		"limit as a list":        sizeSettings(`{"max_files_per_pr": [75], "warn_files_per_pr": 50, "warn_fixtures_per_pr": 150}`),
		"unknown field":          sizeSettings(`{` + limits + `, "small_files_per_pr": 30}`),
		"no limits":              sizeSettings(`{}`),
		"warning at the cap":     sizeSettings(`{"max_files_per_pr": 50, "warn_files_per_pr": 50, "warn_fixtures_per_pr": 150}`),
		"zero warning":           sizeSettings(`{"max_files_per_pr": 75, "warn_files_per_pr": 0, "warn_fixtures_per_pr": 150}`),
		"zero fixture warning":   sizeSettings(`{"max_files_per_pr": 75, "warn_files_per_pr": 50, "warn_fixtures_per_pr": 0}`),
		"fixture path":           sizeSettings(`{` + limits + `, "fixture_dirs": ["pkg/testdata"]}`),
		"empty fixture name":     sizeSettings(`{` + limits + `, "fixture_dirs": [""]}`),
		"absolute excluded file": sizeSettings(`{` + limits + `, "excluded_files": ["/go.sum"]}`),
		"mirror without slash":   sizeSettings(`{` + limits + `, "mirrors": [{"copies": "docs/schema", "sources": "schema/"}]}`),
		"mirror of itself":       sizeSettings(`{` + limits + `, "mirrors": [{"copies": "schema/", "sources": "schema/"}]}`),
		"mirror above the root":  sizeSettings(`{` + limits + `, "mirrors": [{"copies": "../schema/", "sources": "schema/"}]}`),
	}
	for name, text := range rejected {
		t.Run(name, func(t *testing.T) {
			if got, err := parseSettings([]byte(text)); err == nil {
				t.Errorf("accepted %+v", got)
			}
		})
	}
	if got, err := parseSettings([]byte(testSettings)); err != nil || got.MaxFiles != 75 || len(got.Mirrors) != 1 {
		t.Errorf("valid settings: %+v, %v", got, err)
	}
}

// The repository's own settings file must load, or the size check fails for
// every pull request.
func TestRepositorySettings(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", ".zazz", "settings.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	settings, err := parseSettings(data)
	if err != nil {
		t.Fatalf("%s: %v", defaultSettings, err)
	}
	if len(settings.FixtureDirs) == 0 || len(settings.Excluded) == 0 || len(settings.Mirrors) == 0 {
		t.Errorf("%s lost a class: %+v", defaultSettings, settings)
	}
}
