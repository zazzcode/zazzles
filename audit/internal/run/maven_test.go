package run

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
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

// With a supplied inventory a directory is a project of its own, and nothing that Audit would have
// audited without the flag is lost.
func TestSuppliedInventoryDiscovery(t *testing.T) {
	gradle := map[string]string{"build.gradle": "", "app/build.gradle.kts": "", "settings.gradle": "", "web/package-lock.json": "{}", "web/package.json": "{}"}
	modules := map[string]string{"pom.xml": pomOf("app", "lib"), "app/pom.xml": plainPom, "lib/pom.xml": pomOf("deep"), "lib/deep/pom.xml": plainPom}
	for _, c := range []struct {
		name     string
		files    map[string]string
		supplied []string
		want     []string
	}{
		{"no flag", gradle, nil, []string{".:jvm:unsupported [.]", "app:jvm:unsupported [.]", "web:npm: [.]"}},
		{"Gradle", gradle, []string{"."}, []string{".:gradle: [.]", "app:jvm:unsupported [.]", "web:npm: [.]"}},
		{"Gradle in Kotlin", gradle, []string{"app"}, []string{".:jvm:unsupported [.]", "app:gradle: [.]", "web:npm: [.]"}},
		{"no build file", gradle, []string{"web"}, []string{".:jvm:unsupported [.]", "app:jvm:unsupported [.]", "web:npm: [.]"}},
		{"Maven beside Gradle", map[string]string{"pom.xml": plainPom, "build.gradle": ""}, []string{"."}, []string{".:maven: [.]"}},
		{"a pom.xml that lists a module without a file", map[string]string{"pom.xml": pomOf("gone")}, []string{"."}, []string{".:maven: [.]"}},
		{"a pom.xml below target", map[string]string{"target/x/pom.xml": plainPom}, []string{"target/x"}, []string{"target/x:maven: [.]"}},
		// The modules that only the supplied project lists are resolved as projects of their own.
		{"a root with modules", modules, []string{"."}, []string{".:maven: [.]", "app:maven: [.]", "lib:maven: [. deep]"}},
		{"a root and a module", modules, []string{".", "lib"}, []string{".:maven: [.]", "app:maven: [.]", "lib:maven: [.]", "lib/deep:maven: [.]"}},
		// A module stays a member of a project that Audit resolves, as one that two roots list does.
		{"a module", modules, []string{"app"}, []string{".:maven: [. app lib lib/deep]", "app:maven: [.]"}},
		{"a module file of another name", map[string]string{"pom.xml": pomOf("lib/build.xml"), "lib/build.xml": plainPom}, []string{"."},
			[]string{".:maven: [.]", "lib:maven:failed [.]"}},
	} {
		root := t.TempDir()
		writeTree(t, root, c.files)
		var got []string
		for _, p := range Detect(root, "", c.supplied...).Projects {
			got = append(got, p.Dir+":"+p.Ecosystem+":"+p.Status+" ["+strings.Join(p.Workspaces, " ")+"]")
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// The parents of the other projects are still read from a file whose project has a supplied inventory.
func TestSuppliedInventoryKeepsTheParent(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"pom.xml": pomOf("app"), "app/pom.xml": "<project><parent/></project>"})
	if input := Detect(root, "", ".").Maven["app"]; string(input.Files["pom.xml"]) != pomOf("app") || input.Project.File != "app/pom.xml" ||
		!maps.Equal(input.Project.Looked, map[string]string{"pom.xml": "read"}) {
		t.Errorf("%+v", input)
	}
}

// Each form of a place that a file can name. Nothing is read through a link.
func TestLookForPom(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	writeTree(t, root, map[string]string{"lib/pom.xml": plainPom, "base.xml": plainPom, "empty/readme": "", "odd/pom.xml/readme": "", "real/pom.xml": plainPom,
		"linked/readme": "", "c:d/pom.xml": plainPom})
	writeTree(t, outside, map[string]string{"pom.xml": plainPom})
	for name, to := range map[string]string{"link": "real", "out": outside, "file.xml": "base.xml", "linked/pom.xml": "../base.xml", "broken": "nowhere"} {
		if err := os.Symlink(to, filepath.Join(root, filepath.FromSlash(name))); err != nil {
			t.Fatal(err)
		}
	}
	large, err := os.Create(filepath.Join(root, "large.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(large.Truncate(64<<20+1), large.Close()); err != nil {
		t.Fatal(err)
	}
	target, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	long := strings.Repeat("n", 300) // No file system here has such a name, so nothing is there.
	for place, want := range map[string]string{
		"lib": "read lib/pom.xml", "lib/pom.xml": "read lib/pom.xml", "base.xml": "read base.xml", "c:d": "read c:d/pom.xml",
		"gone": "absent ", "gone/x.xml": "absent ", "empty": "absent ", ".": "absent ",
		"link": "unreadable link", "link/pom.xml": "unreadable link", "out": "unreadable out", "file.xml": "unreadable file.xml", "broken": "unreadable broken",
		"linked": "unreadable linked/pom.xml", "odd": "unreadable odd/pom.xml", "odd/pom.xml": "unreadable odd/pom.xml",
		"base.xml/pom.xml": "unreadable base.xml", "large.xml": "unreadable large.xml", long: "unreadable " + long,
	} {
		file, data, state := lookForPom(target, place)
		if got := state + " " + file; got != want || (state == inventory.Read) != (string(data) == plainPom) {
			t.Errorf("%s: %s, %d bytes, and not %s", place, got, len(data), want)
		}
	}
}

// A module and a parent behind links are named by the project that names them, and nothing of them is used.
func TestMavenDiscoveryNamesLinks(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"real/pom.xml": plainPom,
		"app/pom.xml": "<project><parent><relativePath>../base</relativePath></parent><profiles><profile><modules><module>it</module><module>gone</module></modules></profile></profiles></project>"})
	for _, link := range []string{"base", "app/it"} {
		if err := os.Symlink(filepath.Join(root, "real"), filepath.Join(root, link)); err != nil {
			t.Fatal(err)
		}
	}
	p := Detect(root, "").Maven["app"].Project
	if want := map[string]string{"base": "unreadable", "app/it": "unreadable", "app/gone/pom.xml": "absent"}; !maps.Equal(p.Looked, want) {
		t.Errorf("looked %v", p.Looked)
	}
	if !slices.Equal(p.Refused, []string{"app/pom.xml: it", "app/pom.xml: ../base"}) || !slices.Equal(p.NotRead, []string{"app/pom.xml: gone"}) || p.Failure != "" {
		t.Errorf("%+v", p)
	}
}
