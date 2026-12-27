package maven

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var probeDir = filepath.Join("testdata", "probe")

var probeModules = []struct {
	module, file    string
	packages, edges int
}{
	{"lib", "lib/pom.xml", 17, 17},
	{"app", "app/pom.xml", 30, 44},
	{"root", "pom.xml", 1, 1},
}

func TestProbeEqualsMaven(t *testing.T) {
	var runs [2][]byte
	for run := range runs {
		var out bytes.Buffer
		for _, m := range probeModules {
			f := loadFixture(t, probeDir)
			want := f.mavenResult(t, m.module)
			if len(want.packages) != m.packages || len(want.edges) != m.edges {
				t.Fatalf("%s: Maven's files hold %d packages and %d edges", m.module, len(want.packages), len(want.edges))
			}
			graph, limits := f.mustResolve(t, m.file)
			t.Run(m.module, func(t *testing.T) { equalsMaven(t, graph, want) })
			if err := json.NewEncoder(&out).Encode(map[string]any{"graph": graph, "limits": limits}); err != nil {
				t.Fatal(err)
			}
		}
		runs[run] = out.Bytes()
	}
	if !bytes.Equal(runs[0], runs[1]) {
		t.Error("two runs differ")
	}
}

// The version text that each declaration of the three files gives, or its management. The range
// and the relocated package keep the text of the file.
func TestProbeRequirements(t *testing.T) {
	want := map[string][]string{
		"pom.xml": {"org.slf4j:slf4j-api 2.0.9"},
		"lib/pom.xml": {
			"com.fasterxml.jackson.core:jackson-databind 2.15.0", "com.google.guava:guava [30.0-jre,31.0-jre]",
			"commons-io:commons-io 2.11.0", "org.apache.commons:commons-collections4 4.4",
			"org.apache.httpcomponents:httpclient 4.5.13", "org.slf4j:slf4j-api 2.0.9", "org.yaml:snakeyaml 1.33",
		},
		"app/pom.xml": {
			"com.example.probe:probe-lib 1.0.0", "com.mysql:mysql-connector-j 8.0.33", "commons-fileupload:commons-fileupload 1.4",
			"io.netty:netty-transport-native-epoll 4.1.100.Final", "javax.servlet:javax.servlet-api 4.0.1", "junit:junit 4.13.2",
			"org.apache.commons:commons-collections4 4.1", "org.slf4j:slf4j-api 2.0.9",
		},
	}
	f := loadFixture(t, probeDir)
	for file, texts := range want {
		graph, _ := f.mustResolve(t, file)
		var got []string
		for _, e := range graph.Edges {
			if e.From == "" {
				name, _, _ := strings.Cut(e.To, "@")
				got = append(got, name+" "+e.Requirement)
			}
		}
		if slices.Sort(got); !slices.Equal(got, texts) {
			t.Errorf("%s: requirements %q, want %q", file, got, texts)
		}
	}
}

func TestParentProfileNeedsJavaLevel(t *testing.T) {
	f := loadFixture(t, probeDir)
	files := []string{"pom.xml", "lib/pom.xml", "app/pom.xml"}
	for _, file := range files {
		graph, limits := f.mustResolve(t, file)
		if n, ok := findNode(graph, "org.slf4j:slf4j-api"); !ok || !n.Direct {
			t.Errorf("%s: slf4j-api is absent", file)
		}
		if got := subjects(limits, LimitJavaLevel); !slices.Equal(got, []string{file + ": 17 from maven.compiler.release"}) {
			t.Errorf("%s: java_level %q", file, got)
		}
		if got := subjects(limits, LimitProfilesNotActive); !slices.Equal(got, []string{"pom.xml: by-property"}) {
			t.Errorf("%s: profiles_not_active %q", file, got)
		}
	}
	f.files["pom.xml"] = bytes.Replace(f.files["pom.xml"], []byte("<maven.compiler.release>17</maven.compiler.release>"), nil, 1)
	for _, file := range files {
		graph, limits := f.mustResolve(t, file)
		if _, ok := findNode(graph, "org.slf4j:slf4j-api"); ok {
			t.Errorf("%s: slf4j-api is present without a Java level", file)
		}
		if got := subjects(limits, LimitJavaLevelUnknown); !slices.Equal(got, []string{"pom.xml: jdk17plus"}) {
			t.Errorf("%s: java_level_unknown %q", file, got)
		}
		if got := subjects(limits, LimitProfilesNotActive); !slices.Equal(got, []string{"pom.xml: by-property"}) {
			t.Errorf("%s: profiles_not_active %q", file, got)
		}
		if got := subjects(limits, LimitJavaLevel); got != nil {
			t.Errorf("%s: java_level %q", file, got)
		}
	}
}

func TestRelocationReplacesCoordinates(t *testing.T) {
	graph, limits := loadFixture(t, probeDir).mustResolve(t, "app/pom.xml")
	for _, name := range []string{"com.mysql:mysql-connector-j", "com.google.protobuf:protobuf-java"} {
		if _, ok := findNode(graph, name); !ok {
			t.Errorf("%s is absent", name)
		}
	}
	if _, ok := findNode(graph, "mysql:mysql-connector-java"); ok {
		t.Error("the old coordinates are present")
	}
	want := []string{"mysql:mysql-connector-java:8.0.33 -> com.mysql:mysql-connector-j:8.0.33"}
	if got := subjects(limits, LimitRelocated); !slices.Equal(got, want) {
		t.Errorf("relocated %q", got)
	}
}

func TestMemberIsLocal(t *testing.T) {
	f := loadFixture(t, probeDir)
	graph, _ := f.mustResolve(t, "app/pom.xml")
	if n, ok := findNode(graph, "com.example.probe:probe-lib"); !ok || n.Missing != "" || !n.Direct {
		t.Errorf("probe-lib: %+v", n)
	}
	for _, path := range f.registry.asked {
		if strings.HasPrefix(path, "com/example/probe/") {
			t.Errorf("the registry was asked for %s", path)
		}
	}
}
