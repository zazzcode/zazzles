package mavenplan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	codec    = "commons-codec:commons-codec"
	client   = "org.apache.httpcomponents:httpclient"
	core     = "org.apache.tomcat.embed:tomcat-embed-core"
	socket   = "org.apache.tomcat.embed:tomcat-embed-websocket"
	starter  = "org.springframework.boot:spring-boot-starter-parent"
	bootBOM  = "org.springframework.boot:spring-boot-dependencies"
	jackson  = "com.fasterxml.jackson:jackson-bom"
	databind = "com.fasterxml.jackson.core:jackson-databind"
)

// The projects, and what each change does to them, are real Maven's. The advisories are made up,
// and the lists of releases hold those that Maven was run with.
func TestPlanOnMavenCases(t *testing.T) {
	releases := map[string]string{
		codec: "1.6 1.11 1.15", client: "4.3.6 4.5.13 4.5.14", core: "9.0.36 9.0.37 9.0.46", socket: "9.0.36 9.0.37 9.0.46",
		starter: "2.3.1.RELEASE 2.3.12.RELEASE", bootBOM: "2.3.1.RELEASE 2.3.12.RELEASE", jackson: "2.10.5 2.11.0 2.11.4",
		databind: "2.10.5 2.11.0 2.11.4", "commons-io:commons-io": "2.6 2.11.0 2.15.1",
	}
	tomcats := map[string]string{core: "<9.0.37", socket: "<9.0.37"}
	for _, c := range []struct {
		title, project string
		affected, only map[string]string // only replaces lists of releases
		want           []string
		after          string // Maven's trees for the plan
	}{
		{"an own declaration", "declared-beats-managed", map[string]string{codec: "<1.15"}, nil,
			[]string{"raise pom.xml dependencies " + codec + " 1.11 > 1.15: . commons-codec"}, "set-version"},
		{"the package that brings it in", "raise-bringer", map[string]string{codec: "<1.9"}, nil,
			[]string{"raise pom.xml dependencies " + client + " 4.3.6 > 4.5.13: . commons-codec"}, "set-version"},
		{"the managed entry of that package", "managed-bringer", map[string]string{codec: "<1.9"},
			map[string]string{client: "4.3.6 4.5.13"},
			[]string{"raise pom.xml dependencyManagement " + client + " 4.3.6 > 4.5.13: . commons-codec"}, "set-managed"},
		{"no raise clears", "pin-transitive", map[string]string{codec: "<1.15"}, nil,
			[]string{"pin pom.xml dependencyManagement " + codec + " > 1.15: . commons-codec"}, "add-managed"},
		{"a parent", "parent-property", tomcats, nil,
			[]string{"raise pom.xml parent " + starter + " 2.3.1.RELEASE > 2.3.12.RELEASE: . tomcat-embed-core, . tomcat-embed-websocket"}, "set-parent"},
		{"a property of the parent", "parent-property", tomcats, map[string]string{starter: "2.3.1.RELEASE"},
			[]string{"pin pom.xml properties tomcat.version > 9.0.37: . tomcat-embed-core, . tomcat-embed-websocket"}, "add-property"},
		{"a property of an import of the parent", "parent-import-property", map[string]string{databind: "<2.11.4"}, map[string]string{starter: "2.3.1.RELEASE"},
			[]string{"pin pom.xml properties jackson-bom.version > 2.11.4: . jackson-databind"}, "add-property"},
		{"an import", "import-property", tomcats, nil,
			[]string{"raise pom.xml dependencyManagement " + bootBOM + " 2.3.1.RELEASE > 2.3.12.RELEASE: . tomcat-embed-core, . tomcat-embed-websocket"}, "set-import"},
		{"inside an import only a managed version helps", "import-property", map[string]string{core: "<9.0.37"}, map[string]string{bootBOM: "2.3.1.RELEASE"},
			[]string{"pin pom.xml dependencyManagement " + core + " > 9.0.37 with " + socket + " > 9.0.37 (apart): . tomcat-embed-core"}, "add-managed-pair"},
		{"the first of two imports", "two-imports", map[string]string{databind: "<2.11.0"}, map[string]string{jackson: "2.10.5 2.11.4"},
			[]string{"raise pom.xml dependencyManagement " + jackson + " 2.10.5 > 2.11.4: . jackson-databind"}, "set-first-import"},
		{"a property of the root", "root-property", map[string]string{codec: "<1.15"}, nil,
			[]string{"raise pom.xml properties codec.version 1.11 > 1.15: a commons-codec, b commons-codec"}, "set-property-root"},
		{"one package in three files", "modules", map[string]string{codec: "<1.15"}, nil,
			[]string{"pin pom.xml dependencyManagement " + codec + " > 1.15: a commons-codec, b commons-codec, d commons-codec",
				"pin c/pom.xml dependencyManagement " + codec + " > 1.15: c commons-codec",
				"pin e/pom.xml dependencyManagement " + codec + " > 1.15: e commons-codec"}, "after-plan"},
	} {
		t.Run(c.title, func(t *testing.T) {
			facts := &table{releases: map[string]string{}, affected: c.affected}
			for name, list := range releases {
				facts.releases[name] = list
			}
			for name, list := range c.only {
				facts.releases[name] = list
			}
			s := mavenCase(t, c.project, facts)
			r := s.plan(t)
			wantLines(t, r, c.want...)
			s.equalsMaven(t, r, c.project, "after-"+strings.TrimPrefix(c.after, "after-"))
		})
	}
}

// equalsMaven compares every module after the plan with the tree that Maven wrote for it.
func (s *setup) equalsMaven(t *testing.T, r Result, project, variant string) {
	t.Helper()
	installed := s.installed(t, r.Inside, true)
	for _, member := range s.project(t).Members {
		name := member.Path
		if name == "." {
			name = "root"
		}
		want := mavenTree(t, filepath.Join(editsDir, project, variant, "maven", "tree-"+name))
		var got []string
		for c, versions := range installed {
			for _, v := range versions {
				if c.Module == member.Path {
					got = append(got, c.Package+"@"+v)
				}
			}
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("%s has\n%v\nand Maven\n%v", member.File, got, want)
		}
	}
}

type treeNode struct {
	Group    string     `json:"groupId"`
	Artifact string     `json:"artifactId"`
	Version  string     `json:"version"`
	Children []treeNode `json:"children"`
}

var treeLine = regexp.MustCompile(`(?m)^\[INFO\] [ |+\\-]+([^\s:]+:[^\s:]+):[^\s:]+:([^\s:]+):[^\s:]+$`)

// mavenTree reads the packages of a tree in either form that was saved.
func mavenTree(t *testing.T, path string) []string {
	t.Helper()
	var packages []string
	if text, err := os.ReadFile(path + ".txt"); err == nil {
		for _, m := range treeLine.FindAllStringSubmatch(string(text), -1) {
			packages = append(packages, m[1]+"@"+m[2])
		}
	} else {
		data, err := os.ReadFile(path + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var root treeNode
		if err := json.Unmarshal(data, &root); err != nil {
			t.Fatal(err)
		}
		var walk func([]treeNode)
		walk = func(nodes []treeNode) {
			for _, n := range nodes {
				packages = append(packages, n.Group+":"+n.Artifact+"@"+n.Version)
				walk(n.Children)
			}
		}
		walk(root.Children)
	}
	slices.Sort(packages)
	return slices.Compact(packages)
}
