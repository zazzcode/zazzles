package run

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const plainPom = "<project/>"

// pomOf is a pom.xml that lists these modules.
func pomOf(modules ...string) string {
	return "<project><modules><module>" + strings.Join(modules, "</module><module>") + "</module></modules></project>"
}

func TestMavenDiscovery(t *testing.T) {
	profile := func(module string) string {
		return "<project><profiles><profile><id>x</id><modules><module>" + module + "</module></modules></profile></profiles></project>"
	}
	for _, c := range []struct {
		name  string
		files map[string]string
		// Each project as directory:ecosystem:status, with the members of a Maven project.
		want   []string
		reason string // of the first project
	}{
		{"a file that no other lists", map[string]string{"pom.xml": plainPom}, []string{".:maven: [.]"}, ""},
		{"listed as a directory and as a file", map[string]string{"pom.xml": pomOf("app", "lib/build.xml"), "app/pom.xml": plainPom, "lib/build.xml": plainPom},
			[]string{".:maven: [. app lib]"}, ""},
		{"listed by a profile", map[string]string{"pom.xml": profile("app"), "app/pom.xml": plainPom}, []string{".:maven: [. app]"}, ""},
		{"listed by two roots", map[string]string{"pom.xml": pomOf("x/shared"), "x/pom.xml": pomOf("shared"), "x/shared/pom.xml": plainPom},
			[]string{".:maven: [. x/shared]", "x:maven: [. shared]"}, ""},
		{"listed in a directory that discovery skips", map[string]string{"pom.xml": pomOf("build/gen", "vendor/v"), "build/gen/pom.xml": plainPom, "vendor/v/pom.xml": plainPom},
			[]string{".:maven: [. build/gen vendor/v]"}, ""},
		{"listed and without a file", map[string]string{"pom.xml": pomOf("gone")}, []string{".:maven:failed [.]"}, "Module gone of pom.xml has no file."},
		{"only a profile lists the module without a file", map[string]string{"pom.xml": profile("gone")}, []string{".:maven: [.]"}, ""},
		{"listed outside the root's directory", map[string]string{"parent/pom.xml": pomOf("../app"), "app/pom.xml": plainPom}, []string{"parent:maven:failed [.]"},
			"Module ../app of parent/pom.xml is outside the directory of the project. Audit does not read this layout yet."},
		{"two listed files in one directory", map[string]string{"pom.xml": pomOf("app", "app/other.xml"), "app/pom.xml": plainPom, "app/other.xml": plainPom},
			[]string{".:maven:failed [. app]"}, "Module app/other.xml of pom.xml is in the directory of app/pom.xml. Audit does not read this layout yet."},
		{"files that list each other", map[string]string{"a/pom.xml": pomOf("../b"), "b/pom.xml": pomOf("../a")}, []string{"a:maven:failed [.]", "b:maven:failed [.]"},
			"The modules of a/pom.xml, b/pom.xml list each other."},
		{"a copy below target", map[string]string{"pom.xml": plainPom, "target/classes/META-INF/pom.xml": plainPom}, []string{".:maven: [.]"}, ""},
		{"a parent that lists no module", map[string]string{"parent/pom.xml": plainPom, "app/pom.xml": "<project><parent><relativePath>../parent</relativePath></parent></project>"},
			[]string{"app:maven: [.]", "parent:maven: [.]"}, ""},
		{"beside Gradle files", map[string]string{"pom.xml": plainPom, "build.gradle": "", "settings.gradle.kts": ""}, []string{".:maven: [.]"}, ""},
		{"only Gradle files", map[string]string{"build.gradle": ""}, []string{".:jvm:unsupported"}, "unsupported ecosystem: jvm"},
		{"beside a project of npm", map[string]string{"api/pom.xml": plainPom, "web/package-lock.json": "{}", "web/package.json": "{}"}, []string{"api:maven: [.]", "web:npm:"}, ""},
		{"in one directory with npm", map[string]string{"pom.xml": plainPom, "package-lock.json": "{}", "package.json": "{}"}, []string{".:maven: [.]", ".:npm:"}, ""},
	} {
		root := t.TempDir()
		writeTree(t, root, c.files)
		d := Detect(root, "")
		var got []string
		for _, p := range d.Projects {
			text := p.Dir + ":" + p.Ecosystem + ":" + p.Status
			if p.Ecosystem == "maven" {
				text += " [" + strings.Join(p.Workspaces, " ") + "]"
				if p.Tool.Name != OSVScanner || p.Lockfile != nil || p.Language != "Java" {
					t.Errorf("%s: %+v", c.name, p)
				}
			}
			got = append(got, text)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		} else if reason := d.Projects[0].Reason; c.reason == "" && reason != "" || !strings.Contains(reason, c.reason) {
			t.Errorf("%s: reason %q", c.name, reason)
		}
	}
}

// Discovery follows no link out of the target, and says so.
func TestMavenDiscoveryLinkedFile(t *testing.T) {
	root, outside := t.TempDir(), filepath.Join(t.TempDir(), "pom.xml")
	if err := os.WriteFile(outside, []byte(plainPom), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "pom.xml")); err != nil {
		t.Fatal(err)
	}
	d := Detect(root, "")
	if len(d.Projects) != 1 || d.Projects[0].Ecosystem != "maven" || d.Projects[0].Status != "failed" || d.Projects[0].Reason != "pom.xml is unreadable or nonregular" {
		t.Errorf("%+v", d.Projects)
	}
}

// The files of the run are those that discovery read, with the parent that a file names.
func TestMavenInputHoldsTheParent(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"build/parent/base.xml": plainPom,
		"app/pom.xml": "<project><parent><relativePath>../build/parent/base.xml</relativePath></parent></project>"})
	if input := Detect(root, "").Maven["app"]; string(input.Files["build/parent/base.xml"]) != plainPom || input.Project.File != "app/pom.xml" {
		t.Errorf("%+v", input)
	}
}
