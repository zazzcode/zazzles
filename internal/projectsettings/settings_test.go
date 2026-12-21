package projectsettings

import (
	"os"
	"strings"
	"testing"
)

func TestProjectDefaultView(t *testing.T) {
	dir := t.TempDir()
	if v, err := Resolve(dir); err != nil || v != Cards {
		t.Fatal(v, err)
	}
	if err := os.Mkdir(dir+"/.zazzles", 0700); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		yaml string
		want View
	}{
		{"version: 1", Cards}, {"version: 1\nreports: {}", Cards}, {"version: 1\nreports: {default_view: cards}", Cards}, {"version: 1\nreports: {default_view: rows}", Rows}, {"version: 1\nreports: {default_view: split}", Split},
		{"version: 2", ""}, {"reports: {}", ""}, {"version: 1\nreports: null", ""}, {"version: 1\nreports: {default_view: null}", ""}, {"version: 1\nreports: {default_view: ''}", ""}, {"version: 1\nreports: {default_view: SECRET}", ""}, {"version: 1\nreports: {default_view: rows, default_view: split}", ""}, {"version: 1\nreports: {default_view: [rows]}", ""}, {"version: 1\nextra: yes", ""},
	} {
		if err := os.WriteFile(dir+"/.zazzles/settings.yaml", []byte(tc.yaml), 0600); err != nil {
			t.Fatal(err)
		}
		v, err := Resolve(dir)
		if v != tc.want || (err != nil) != (tc.want == "") || err != nil && strings.Contains(err.Error(), "SECRET") {
			t.Errorf("%s got %q %v", tc.yaml, v, err)
		}
	}
	other := t.TempDir()
	if err := os.Symlink(dir+"/.zazzles", other+"/.zazzles"); err != nil {
		t.Fatal(err)
	}
	if _, err := Resolve(other); err == nil {
		t.Error("accepted symlink")
	}
}
