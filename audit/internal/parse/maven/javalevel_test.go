package maven

import (
	"context"
	"strings"
	"testing"
)

func compilerPluginText(settings string) string {
	return "<plugins><plugin><artifactId>maven-compiler-plugin</artifactId><configuration>" + settings + "</configuration></plugin></plugins>"
}

// TestJavaLevelOf: the level is found where Maven takes it from, and named at the place that
// writes its value.
func TestJavaLevelOf(t *testing.T) {
	const own = "org.acme:shop:1"
	parent := func(coordinates string) string {
		c := strings.SplitN(coordinates, ":", 3)
		return "<parent><groupId>" + c[0] + "</groupId><artifactId>" + c[1] + "</artifactId><version>" + c[2] + "</version></parent>"
	}
	profile := func(id, active, body string) string {
		return "<profile><id>" + id + "</id><activation><activeByDefault>" + active + "</activeByDefault></activation>" + body + "</profile>"
	}
	level := func(name, value string) string {
		return "<properties><maven.compiler." + name + ">" + value + "</maven.compiler." + name + "></properties>"
	}
	plugin := func(body string) string {
		return "<build><plugins><plugin><artifactId>maven-compiler-plugin</artifactId>" + body + "</plugin></plugins></build>"
	}
	conditional := func(condition, body string) string {
		return "<profiles><profile><id>extra</id><activation>" + condition + "</activation>" + body + "</profile></profiles>"
	}
	jdk := func(condition, body string) string {
		return "<profile><id>jdk</id><activation><jdk>" + condition + "</jdk></activation>" + body + "</profile>"
	}
	remote := map[string]string{"org/acme/base/3/base-3.pom": parentText("org.acme:base:3",
		"<properties><java.version>1.8</java.version><maven.compiler.target>${java.version}</maven.compiler.target></properties>")}
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  JavaLevel
		none  bool
	}{
		{name: "a property", files: map[string]string{"pom.xml": pomText(own, "\n<properties>\n<maven.compiler.release>8</maven.compiler.release></properties>")},
			want: JavaLevel{File: "pom.xml", Line: 3, Field: "properties.maven.compiler.release", Text: "8"}},
		{name: "the plugin with a property", files: map[string]string{"pom.xml": pomText(own,
			"<properties>\n<bytecode>11</bytecode></properties><build>"+compilerPluginText("<release>${bytecode}</release>")+"</build>")},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "properties.bytecode", Text: "11"}},
		{name: "the plugin goes before the property", files: map[string]string{"pom.xml": pomText(own,
			"<properties><maven.compiler.target>17</maven.compiler.target></properties><build>\n"+compilerPluginText("<source>8</source><target>21</target>")+"</build>")},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "build.plugins.maven-compiler-plugin.target", Text: "21"}},
		{name: "the plugin management", files: map[string]string{"pom.xml": pomText(own,
			"<build><pluginManagement>"+compilerPluginText("<source>1.7</source>")+"</pluginManagement></build>")},
			want: JavaLevel{File: "pom.xml", Line: 1, Field: "build.pluginManagement.plugins.maven-compiler-plugin.source", Text: "1.7"}},
		{name: "a profile that is on by default", files: map[string]string{"pom.xml": pomText(own,
			"<profiles><profile><id>std</id><activation><activeByDefault>true</activeByDefault></activation>\n"+level("target", "21")+"</profile></profiles>")},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "properties.maven.compiler.target", Text: "21"}},
		{name: "release goes before target", files: map[string]string{"pom.xml": pomText(own, level("target", "11")+"<build>\n"+compilerPluginText("<target>17</target><release>9</release>")+"</build>")},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "build.plugins.maven-compiler-plugin.release", Text: "9"}},
		{name: "a release property goes before the target of the plugin", files: map[string]string{"pom.xml": pomText(own, level("release", "9")+"<build>\n"+compilerPluginText("<target>17</target>")+"</build>")},
			want: JavaLevel{File: "pom.xml", Line: 1, Field: "properties.maven.compiler.release", Text: "9"}},
		{name: "target goes before source", files: map[string]string{"pom.xml": pomText(own, "<build>"+compilerPluginText("<source>9</source><target>17</target>")+"</build>")},
			want: JavaLevel{File: "pom.xml", Line: 1, Field: "build.plugins.maven-compiler-plugin.target", Text: "17"}},
		{name: "the plugin goes before the property of the same name", files: map[string]string{"pom.xml": pomText(own, level("release", "17")+"<build>"+compilerPluginText("<release>11</release>")+"</build>")},
			want: JavaLevel{File: "pom.xml", Line: 1, Field: "build.plugins.maven-compiler-plugin.release", Text: "11"}},
		{name: "plugins go before the plugin management", files: map[string]string{"pom.xml": pomText(own,
			"<build><pluginManagement>"+compilerPluginText("<release>21</release>")+"</pluginManagement>"+compilerPluginText("<release>11</release>")+"</build>")},
			want: JavaLevel{File: "pom.xml", Line: 1, Field: "build.plugins.maven-compiler-plugin.release", Text: "11"}},
		{name: "an active profile goes before the main part", files: map[string]string{"pom.xml": pomText(own,
			"<build>"+compilerPluginText("<release>11</release>")+"</build><profiles>\n"+profile("next", "true", "<build>"+compilerPluginText("<release>21</release>")+"</build>")+"</profiles>")},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "build.plugins.maven-compiler-plugin.release", Text: "21"}},
		{name: "a profile that is off states nothing", files: map[string]string{"pom.xml": pomText(own,
			"<build>"+compilerPluginText("<release>11</release>")+"</build><profiles>\n"+profile("next", "false", "<build>"+compilerPluginText("<release>21</release>")+"</build>")+"</profiles>")},
			want: JavaLevel{File: "pom.xml", Line: 1, Field: "build.plugins.maven-compiler-plugin.release", Text: "11"}},
		{name: "a first setting without a value states no line", files: map[string]string{"pom.xml": pomText(own, level("release", "${corp.level}")+"<build>"+compilerPluginText("<target>17</target>")+"</build>")},
			want: JavaLevel{File: "pom.xml", Line: 1, Field: "properties.maven.compiler.release", Text: "${corp.level}"}},
		{name: "an execution with a level", files: map[string]string{"pom.xml": pomText(own, plugin("<configuration><release>17</release></configuration><executions>\n<execution><id>old</id><configuration><release>9</release></configuration></execution></executions>"))},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "build.plugins.maven-compiler-plugin.executions.release", Text: "9", Open: "unsupported_syntax"}},
		{name: "an execution without a level", files: map[string]string{"pom.xml": pomText(own, level("release", "17")+plugin("<executions><execution><id>off</id><phase>none</phase></execution></executions>"))},
			want: JavaLevel{File: "pom.xml", Line: 1, Field: "properties.maven.compiler.release", Text: "17"}},
		{name: "a plugin that modules do not inherit", files: map[string]string{
			"pom.xml":     parentText("org.acme:all:1", "\n"+plugin("<inherited>false</inherited><configuration><release>7</release></configuration>")),
			"svc/pom.xml": pomText(own, parent("org.acme:all:1")+level("release", "17"))},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "build.plugins.maven-compiler-plugin.inherited", Text: "false", Open: "unsupported_syntax"}},
		{name: "a plugin that is not inherited and states no level", files: map[string]string{"pom.xml": pomText(own,
			level("release", "17")+plugin("<inherited>false</inherited><configuration><parameters>true</parameters></configuration>"))},
			want: JavaLevel{File: "pom.xml", Line: 1, Field: "properties.maven.compiler.release", Text: "17"}},
		{name: "a profile with a JDK condition beside a level", files: map[string]string{"pom.xml": pomText(own, level("target", "17")+"\n"+conditional("<jdk>[9,)</jdk>", level("release", "7")))},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "properties.maven.compiler.release", Text: "7", Open: "unsupported_syntax"}},
		{name: "such a profile as the only place", files: map[string]string{"pom.xml": pomText(own, "\n"+conditional("<jdk>!1.8</jdk>", level("source", "17")))},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "properties.maven.compiler.source", Text: "17", Open: "unsupported_syntax"}},
		{name: "a profile with a system condition and the plugin", files: map[string]string{"pom.xml": pomText(own, level("release", "17")+"\n"+
			conditional("<os><family>windows</family></os>", plugin("<configuration><target>11</target></configuration>")))},
			want: JavaLevel{File: "pom.xml", Line: 1, Field: "properties.maven.compiler.release", Text: "17"}},
		{name: "a profile with a file condition and the plugin management", files: map[string]string{"pom.xml": pomText(own, level("release", "17")+"\n"+
			conditional("<file><exists>legacy.txt</exists></file>", "<build><pluginManagement>"+compilerPluginText("<release>9</release>")+"</pluginManagement></build>"))},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "build.pluginManagement.plugins.maven-compiler-plugin.release", Text: "9", Open: "unsupported_syntax"}},
		{name: "such a profile with an execution", files: map[string]string{"pom.xml": pomText(own, level("release", "17")+"\n"+
			conditional("<jdk>21</jdk>", plugin("<executions><execution><id>mr</id><configuration><release>21</release></configuration></execution></executions>")))},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "build.plugins.maven-compiler-plugin.executions.release", Text: "21", Open: "unsupported_syntax"}},
		{name: "such a profile in a parent", files: map[string]string{
			"pom.xml":     parentText("org.acme:all:1", "\n"+conditional("<jdk>[11,)</jdk>", level("release", "11"))),
			"svc/pom.xml": pomText(own, parent("org.acme:all:1")+level("target", "1.7"))},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "properties.maven.compiler.release", Text: "11", Open: "unsupported_syntax"}},
		{name: "such a profile without a level", files: map[string]string{"pom.xml": pomText(own, level("release", "17")+conditional("<jdk>[9,)</jdk>",
			"<properties><report.release>7</report.release></properties><build><plugins><plugin><artifactId>maven-jar-plugin</artifactId><configuration><release>7</release></configuration></plugin></plugins></build>"))},
			want: JavaLevel{File: "pom.xml", Line: 1, Field: "properties.maven.compiler.release", Text: "17"}},
		{name: "a profile with a system condition and another line", files: map[string]string{"pom.xml": pomText(own, level("target", "17")+"\n"+
			conditional("<os><family>windows</family></os>", plugin("<configuration><target>11</target></configuration>")))},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "build.plugins.maven-compiler-plugin.target", Text: "11", Open: "unsupported_syntax"}},
		{name: "a release of the project goes before one of such a profile in a parent", files: map[string]string{
			"pom.xml": parentText("org.acme:all:1", "<properties><oldest.jvm>7</oldest.jvm></properties>"+
				conditional("<jdk>[9,)</jdk>", level("release", "${oldest.jvm}"))),
			"svc/pom.xml": pomText(own, parent("org.acme:all:1")+"\n"+level("release", "17"))},
			want: JavaLevel{File: "svc/pom.xml", Line: 2, Field: "properties.maven.compiler.release", Text: "17"}},
		{name: "such a profile sets a property that the level uses", files: map[string]string{"pom.xml": pomText(own,
			"<properties><java.version>21</java.version><maven.compiler.release>${java.version}</maven.compiler.release></properties>\n"+
				conditional("<jdk>[9,)</jdk>", "<properties><java.version>11</java.version></properties>"))},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "properties.java.version", Text: "11", Open: "unsupported_syntax"}},
		{name: "such a profile turns off a profile that is on by default", files: map[string]string{"pom.xml": pomText(own, "\n"+level("target", "8")+
			"<profiles>"+profile("std", "true", level("target", "21"))+jdk("[25,)", "<properties><note>x</note></properties>")+"</profiles>")},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "properties.maven.compiler.target", Text: "8", Open: "unsupported_syntax"}},
		{name: "such a profile turns off the only level", files: map[string]string{"pom.xml": pomText(own,
			"<profiles>"+profile("std", "true", level("target", "21"))+"\n"+jdk("[25,)", "")+"</profiles>")},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "profiles.profile", Open: "unsupported_syntax"}},
		{name: "such a profile with another text of the same line", files: map[string]string{"pom.xml": pomText(own, level("source", "8")+
			conditional("<jdk>[9,)</jdk>", level("release", "1.8")))},
			want: JavaLevel{File: "pom.xml", Line: 1, Field: "properties.maven.compiler.source", Text: "8"}},
		{name: "such a profile with another text that names no line", files: map[string]string{"pom.xml": pomText(own, level("source", "${corp.level}")+"\n"+
			conditional("<jdk>[9,)</jdk>", level("source", "${corp.other}")))},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "properties.maven.compiler.source", Text: "${corp.other}", Open: "unsupported_syntax"}},
		{name: "such a profile with the same text that names no line", files: map[string]string{"pom.xml": pomText(own, level("source", "${corp.level}")+
			conditional("<jdk>[9,)</jdk>", level("target", "${corp.level}")))},
			want: JavaLevel{File: "pom.xml", Line: 1, Field: "properties.maven.compiler.source", Text: "${corp.level}"}},
		{name: "such a profile with a dependency", files: map[string]string{"pom.xml": pomText(own, level("release", "21")+
			conditional("<jdk>[9,)</jdk>", dependencies(needs("org.acme:shim:11"))))},
			want: JavaLevel{File: "pom.xml", Line: 1, Field: "properties.maven.compiler.release", Text: "21"}},
		{name: "such profiles without a name", files: map[string]string{"pom.xml": pomText(own, level("release", "21")+"<profiles>\n"+
			"<profile><activation><jdk>9</jdk></activation>"+level("release", "11")+"</profile>\n"+
			"<profile><activation><jdk>8</jdk></activation>"+level("release", "8")+"</profile></profiles>")},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "properties.maven.compiler.release", Text: "11", Open: "unsupported_syntax"}},
		{name: "each such profile alone", files: map[string]string{"pom.xml": pomText(own, level("release", "21")+"<profiles>"+
			jdk("9", "<properties><step>x</step></properties>")+"\n"+jdk("8", level("release", "11"))+"</profiles>")},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "properties.maven.compiler.release", Text: "11", Open: "unsupported_syntax"}},
		{name: "such a profile with the same line in an execution", files: map[string]string{"pom.xml": pomText(own, level("release", "17")+"\n"+
			conditional("<jdk>21</jdk>", plugin("<executions><execution><id>mr</id><configuration><release>17</release></configuration></execution></executions>")))},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "build.plugins.maven-compiler-plugin.executions.release", Text: "17", Open: "unsupported_syntax"}},
		{name: "two such profiles that change the level only together, which is not seen", files: map[string]string{"pom.xml": pomText(own,
			"<properties><floor>17</floor><maven.compiler.release>17</maven.compiler.release></properties><profiles>"+
				jdk("9", "<properties><floor>11</floor></properties>")+jdk("[9,)", level("release", "${floor}"))+"</profiles>")},
			want: JavaLevel{File: "pom.xml", Line: 1, Field: "properties.maven.compiler.release", Text: "17"}},
		{name: "such a profile with a text that is too long", files: map[string]string{"pom.xml": pomText(own, "<properties><long>"+strings.Repeat("x", maxTextSize/2)+
			"</long><maven.compiler.release>17</maven.compiler.release></properties>\n"+
			conditional("<jdk>[9,)</jdk>", "<properties><longer>${long}${long}${long}</longer></properties>"))},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "profiles.profile", Open: "unsupported_syntax"}},
		{name: "as many such profiles as are tried", files: map[string]string{"pom.xml": pomText(own, level("release", "17")+"<profiles>"+strings.Repeat(jdk("9", ""), 32)+"</profiles>")},
			want: JavaLevel{File: "pom.xml", Line: 1, Field: "properties.maven.compiler.release", Text: "17"}},
		{name: "one more than are tried", files: map[string]string{
			"pom.xml":     parentText("org.acme:all:1", "<profiles>"+strings.Repeat(jdk("9", ""), 30)+"\n"+jdk("9", "")+"</profiles>"),
			"svc/pom.xml": pomText(own, parent("org.acme:all:1")+level("release", "17")+"<profiles>"+jdk("9", "")+jdk("8", "")+"</profiles>")},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "profiles.profile", Open: "unsupported_syntax"}},
		{name: "a profile whose condition is not met", files: map[string]string{"pom.xml": pomText(own, level("release", "17")+conditional("<property><name>legacy</name></property>", level("release", "7")))},
			want: JavaLevel{File: "pom.xml", Line: 1, Field: "properties.maven.compiler.release", Text: "17"}},
		{name: "java.version alone", files: map[string]string{"pom.xml": pomText(own, "<properties><java.version>17</java.version></properties>")}, none: true},
		{name: "packaging pom", files: map[string]string{"pom.xml": parentText(own, level("release", "7"))}, none: true},
		{name: "a parent in the target", files: map[string]string{
			"pom.xml":     parentText("org.acme:all:1", level("source", "17")),
			"svc/pom.xml": pomText(own, parent("org.acme:all:1"))},
			want: JavaLevel{File: "pom.xml", Line: 1, Field: "properties.maven.compiler.source", Text: "17"}},
		{name: "a parent of the registry", files: map[string]string{"pom.xml": pomText(own, "\n"+parent("org.acme:base:3"))},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "properties.java.version of org.acme:base:3", Text: "1.8", FromRegistry: true}},
		{name: "a parent that cannot be read", files: map[string]string{"pom.xml": pomText(own, "\n"+parent("org.acme:gone:9"))},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "parent", Open: "parent_not_read"}},
		{name: "its own level beside such a parent", files: map[string]string{"pom.xml": pomText(own, parent("org.acme:gone:9")+"\n"+level("release", "25"))},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "properties.maven.compiler.release", Text: "25", Open: "parent_not_read"}},
		{name: "a property that nothing sets", files: map[string]string{"pom.xml": pomText(own, level("release", "${env.JDK}"))},
			want: JavaLevel{File: "pom.xml", Line: 1, Field: "properties.maven.compiler.release", Text: "${env.JDK}"}},
		{name: "nothing", files: map[string]string{"pom.xml": pomText(own, "")}, none: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			options, file := Options{Files: map[string][]byte{}}, "pom.xml"
			for name, text := range tc.files {
				options.Files[name] = []byte(text)
				if name != "pom.xml" {
					file = name
				}
			}
			got, ok := JavaLevelOf(context.Background(), registryOf(remote), file, options)
			if ok == tc.none || got != tc.want {
				t.Errorf("%+v %t, want %+v", got, ok, tc.want)
			}
		})
	}
}

// TestHeldRegistrySendsNothing: it answers from what was read, and without a client from nothing.
func TestHeldRegistrySendsNothing(t *testing.T) {
	h := NewHTTPRegistry("test", nil)
	text := []byte("saved")
	h.read["a"], h.read["b"] = &text, nil
	if data, found, err := h.Held().Document(context.Background(), "a"); string(data) != "saved" || !found || err != nil {
		t.Errorf("a read document: %q %t %v", data, found, err)
	}
	if _, found, err := h.Held().Document(context.Background(), "b"); found || err != nil {
		t.Errorf("a document that is not held: %t %v", found, err)
	}
	for _, registry := range []Registry{h.Held(), (*HTTPRegistry)(nil).Held()} {
		if _, _, err := registry.Document(context.Background(), "c"); err == nil {
			t.Error("a document that was not read has an answer")
		}
	}
}
