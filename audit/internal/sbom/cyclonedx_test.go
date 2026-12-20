package sbom

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestInventoryScopeAndIdentity(t *testing.T) {
	inputs := []Input{
		{Project: "frontend", Ecosystem: "npm", Source: "frontend/package-lock.json", Members: []string{"."}, Data: []byte(`{"lockfileVersion":3,"packages":{"":{},"node_modules/@sample/widget":{"version":"1.0.0","resolved":"https://private.invalid/user"},"node_modules/helper":{"version":"1.1.0","dev":true}}}`)},
		{Project: ".", Ecosystem: "php", Source: "composer.lock", Data: []byte(`{"packages":[{"name":"vendor/tool","version":"v1.0.0"},{"name":"vendor/tool","version":"v1.0.0"}],"packages-dev":[{"name":"vendor/test","version":"1.0.0"}]}`)},
		{Project: "service", Ecosystem: "python", Source: "requirements.txt", Scope: "prod", Data: []byte("example==1.2.3\n")},
		{Project: "missing", Ecosystem: "npm"},
	}
	render := func(scope string) string {
		var buf bytes.Buffer
		if err := Write(&buf, "/private/target", "", scope, inputs); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}
	all := render("all")
	inputs[0], inputs[2] = inputs[2], inputs[0]
	if all != render("all") || strings.Contains(all, "private") || !strings.Contains(all, "unavailable") {
		t.Fatal("nondeterminism, path leak or hidden gap")
	}
	for _, tc := range []struct {
		scope string
		count int
	}{{"prod", 3}, {"all", 5}} {
		var d document
		data := render(tc.scope)
		if err := json.Unmarshal([]byte(data), &d); err != nil || len(d.Components) != tc.count {
			t.Fatalf("%s: %v %s", tc.scope, err, data)
		}
		for _, purl := range []string{"pkg:pypi/example@1.2.3", "pkg:npm/%40sample/widget@1.0.0", "pkg:composer/vendor/tool@v1.0.0"} {
			if strings.Count(data, purl) != 1 {
				t.Errorf("missing or duplicate %q", purl)
			}
		}
	}
}
