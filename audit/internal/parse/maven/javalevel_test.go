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
			"<profiles><profile><id>std</id><activation><activeByDefault>true</activeByDefault></activation>\n<properties><java.version>21</java.version></properties></profile></profiles>")},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "properties.java.version", Text: "21"}},
		{name: "a parent in the target", files: map[string]string{
			"pom.xml":     parentText("org.acme:all:1", "<properties><java.version>17</java.version></properties>"),
			"svc/pom.xml": pomText(own, parent("org.acme:all:1"))},
			want: JavaLevel{File: "pom.xml", Line: 1, Field: "properties.java.version", Text: "17"}},
		{name: "a parent of the registry", files: map[string]string{"pom.xml": pomText(own, "\n"+parent("org.acme:base:3"))},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "properties.java.version of org.acme:base:3", Text: "1.8", FromRegistry: true}},
		{name: "a parent that cannot be read", files: map[string]string{"pom.xml": pomText(own, "\n"+parent("org.acme:gone:9"))},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "parent"}},
		{name: "its own level beside such a parent", files: map[string]string{"pom.xml": pomText(own, parent("org.acme:gone:9")+"\n<properties><java.version>25</java.version></properties>")},
			want: JavaLevel{File: "pom.xml", Line: 2, Field: "properties.java.version", Text: "25"}},
		{name: "a property that nothing sets", files: map[string]string{"pom.xml": pomText(own, "<properties><java.version>${env.JDK}</java.version></properties>")},
			want: JavaLevel{File: "pom.xml", Line: 1, Field: "properties.java.version", Text: "${env.JDK}"}},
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
