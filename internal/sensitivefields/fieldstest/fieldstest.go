// Package fieldstest holds the one table of project files and expected results
// for the tests of the shared list, the scanner and the Agent.
package fieldstest

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/sensitivefields"
	"gopkg.in/yaml.v3"
)

// Marker is in every file that cannot be used. No message may show it.
const Marker = "unwantedmarker"

//go:embed cases.yaml
var table []byte

// Case is one row of the table.
type Case struct {
	Name, New, Old, Form  string
	Source, Problem       string
	Ignored               bool
	Credentials, Personal []string
	NotFound              []string `yaml:"not_found"`
}

// Cases returns the table.
func Cases(t *testing.T) []Case {
	t.Helper()
	var cases []Case
	if err := yaml.Unmarshal(table, &cases); err != nil || len(cases) == 0 {
		t.Fatalf("invalid table: %v", err)
	}
	return cases
}

// Write puts the files of the case into the project at root.
func (c Case) Write(t *testing.T, root string) {
	t.Helper()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(root, filepath.FromSlash(sensitivefields.File))
	policies := filepath.Dir(file)
	check(os.MkdirAll(policies, 0o755))
	if c.Old != "" {
		check(os.WriteFile(filepath.Join(root, filepath.FromSlash(sensitivefields.OldFile)), []byte(c.Old), 0o600))
	}
	text := c.New
	switch c.Form {
	case "large":
		text += strings.Repeat("#", 64<<10)
	case "many":
		text = "version: 1\ncredentials:\n"
		for i := range 1001 {
			text += fmt.Sprintf("  - %s%d\n", Marker, i)
		}
	case "folder":
		check(os.Mkdir(file, 0o755))
	case "link":
		check(os.WriteFile(filepath.Join(policies, "other"), []byte(text), 0o600))
		check(os.Symlink("other", file))
		return
	case "folder link":
		check(os.Rename(policies, policies+"-other"))
		check(os.Symlink("policies-other", policies))
	}
	if text != "" {
		check(os.WriteFile(file, []byte(text), 0o600))
	}
	if c.Form == "no permission" {
		check(os.Chmod(file, 0))
		if f, err := os.Open(file); err == nil {
			f.Close()
			t.Skip("this user can read every file")
		}
	}
}
