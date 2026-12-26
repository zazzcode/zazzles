package maven

import (
	"slices"
	"testing"
)

func TestReadLinks(t *testing.T) {
	const parent = `<parent><groupId>g</groupId><artifactId>p</artifactId><version>1</version>`
	for _, c := range []struct {
		name, body string
		modules    []string
		profile    []string
		parent     string
	}{
		{"nothing", ``, nil, nil, ""},
		{"main part and profiles", `<modules><module> app </module><module/></modules><profiles><profile><modules><module>lib\x</module></modules></profile>` +
			`<profile><modules><module>last</module></modules></profile></profiles>`, []string{"app", "lib/x", "last"}, []string{"lib/x", "last"}, ""},
		{"in the main part and in a profile", `<modules><module>app</module></modules><profiles><profile><modules><module>app</module></modules></profile></profiles>`,
			[]string{"app"}, nil, ""},
		{"parent without a path", parent + `</parent>`, nil, nil, "../pom.xml"},
		{"parent with a path", parent + `<relativePath>../parent</relativePath></parent>`, nil, nil, "../parent"},
		{"parent of the registry", parent + `<relativePath/></parent>`, nil, nil, ""},
	} {
		links, err := ReadLinks([]byte(pomText("g:a:1", c.body)))
		if err != nil || !slices.Equal(links.Modules, c.modules) || !slices.Equal(links.ProfileOnly, c.profile) || links.Parent != c.parent {
			t.Errorf("%s: %+v, %v", c.name, links, err)
		}
	}
	if _, err := ReadLinks([]byte("<project><modules>")); err == nil {
		t.Error("a truncated file was read")
	}
}
