package maven

import (
	"context"
	"slices"
	"testing"
)

func TestJavaLevel(t *testing.T) {
	registry := registryOf(map[string]string{"g/a/1/a-1.pom": pomText("g:a:1", "")})
	property := func(name, value string) string { return "<" + name + ">" + value + "</" + name + ">" }
	const skip, extra = `<property><name>!skip</name></property>`, `<property><name>extra</name></property>`
	for _, c := range []struct {
		name, properties, activation string
		active                       bool
		kind, subject                string // the limit that names the level or the profile
	}{
		{"target", property("maven.compiler.target", "17"), "<jdk>[17,)</jdk>", true, LimitJavaLevel, "pom.xml: 17 from maven.compiler.target"},
		{"java.version in the old form", property("java.version", "1.8"), "<jdk>1.8</jdk>", true, LimitJavaLevel, "pom.xml: 1.8 from java.version"},
		{"release comes first", property("java.version", "8") + property("maven.compiler.release", "21"), "<jdk>21</jdk>", true, LimitJavaLevel, "pom.xml: 21 from maven.compiler.release"},
		{"a level from another property", property("jdk", "11") + property("maven.compiler.release", "${jdk}"), "<jdk>[11,12)</jdk>", true, LimitJavaLevel, "pom.xml: 11 from maven.compiler.release"},
		{"a property that gives no number is passed over", property("maven.compiler.release", "${unset}") + property("java.version", "11"), "<jdk>11</jdk>", true, LimitJavaLevel, "pom.xml: 11 from java.version"},
		{"8 meets 1.8", property("java.version", "8"), "<jdk>1.8</jdk>", true, LimitJavaLevel, "pom.xml: 1.8 from java.version"},
		{"8 meets (,1.8]", property("java.version", "8"), "<jdk>(,1.8]</jdk>", true, LimitJavaLevel, "pom.xml: 1.8 from java.version"},
		{"8 meets [1.5,1.9)", property("java.version", "8"), "<jdk>[1.5,1.9)</jdk>", true, LimitJavaLevel, "pom.xml: 1.8 from java.version"},
		{"17 does not meet 1.8", property("java.version", "17"), "<jdk>1.8</jdk>", false, LimitProfilesNotActive, "pom.xml: p"},
		{"17 meets !1.8", property("java.version", "17"), "<jdk>!1.8</jdk>", true, LimitJavaLevel, "pom.xml: 17 from java.version"},
		{"8 does not meet !1.8", property("java.version", "8"), "<jdk>!1.8</jdk>", false, LimitProfilesNotActive, "pom.xml: p"},
		{"an unreadable condition", property("java.version", "17"), "<jdk>[9</jdk>", false, LimitProfileConditionsNotRead, "pom.xml: p"},
		{"no level", "", "<jdk>[17,)</jdk>", false, LimitJavaLevelUnknown, "pom.xml: p"},
		{"no level, a property that is absent", "", skip, true, "", ""},
		{"no level, a property that is asked for", "", extra, false, LimitProfilesNotActive, "pom.xml: p"},
		{"a JDK and a property, one not met", property("java.version", "17"), "<jdk>17</jdk>" + extra, false, LimitProfilesNotActive, "pom.xml: p"},
		{"a JDK that is met and a file", property("java.version", "17"), "<jdk>17</jdk><file><exists>x</exists></file>", false, LimitProfileConditionsNotRead, "pom.xml: p"},
		{"an operating system", property("java.version", "17"), "<os><family>unix</family></os>", false, LimitProfileConditionsNotRead, "pom.xml: p"},
		{"an operating system, active by default", "", "<activeByDefault>true</activeByDefault><os><family>unix</family></os>", false, LimitProfileConditionsNotRead, "pom.xml: p"},
		{"active by default", "", "<activeByDefault>true</activeByDefault>", true, "", ""},
		{"no condition", "", "", false, LimitProfilesNotActive, "pom.xml: p"},
	} {
		t.Run(c.name, func(t *testing.T) {
			text := pomText("t:t:1", "<properties>"+c.properties+"</properties><profiles><profile><id>p</id><activation>"+c.activation+"</activation>"+
				dependencies(needs("g:a:1"))+"</profile></profiles>")
			graph, limits, err := Resolve(context.Background(), registry, "pom.xml", one(text))
			if err != nil {
				t.Fatal(err)
			}
			if active := len(graph.Nodes) == 1; active != c.active {
				t.Errorf("active %v, want %v", active, c.active)
			}
			if c.kind != "" && !slices.Equal(subjects(limits, c.kind), []string{c.subject}) {
				t.Errorf("limits %q, want %s %q", limits, c.kind, c.subject)
			}
			// A profile has one name in the limits, and an active one has none.
			named := 0
			for _, kind := range []string{LimitProfilesNotActive, LimitProfileConditionsNotRead, LimitJavaLevelUnknown} {
				named += len(subjects(limits, kind))
			}
			if want := map[bool]int{true: 0, false: 1}[c.active]; named != want {
				t.Errorf("the profile is named %d times: %q", named, limits)
			}
		})
	}
}

func TestDefaultProfileGivesWay(t *testing.T) {
	registry := registryOf(map[string]string{"g/a/1/a-1.pom": pomText("g:a:1", ""), "g/b/1/b-1.pom": pomText("g:b:1", "")})
	profile := func(id, activation, dependency string) string {
		return "<profile><id>" + id + "</id><activation>" + activation + "</activation>" + dependencies(needs(dependency)) + "</profile>"
	}
	text := pomText("t:t:1", "<profiles>"+profile("default", "<activeByDefault>true</activeByDefault>", "g:a:1")+
		profile("other", "<property><name>!skip</name></property>", "g:b:1")+"</profiles>")
	graph, limits, err := Resolve(context.Background(), registry, "pom.xml", one(text))
	if err != nil || len(graph.Nodes) != 1 || graph.Nodes[0].Name != "g:b" {
		t.Errorf("%v %+v", err, graph.Nodes)
	}
	if got := subjects(limits, LimitProfilesNotActive); !slices.Equal(got, []string{"pom.xml: default"}) {
		t.Errorf("profiles_not_active %q", got)
	}
}
