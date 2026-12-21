package sbom

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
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

func TestDevelopmentScopeAndOmissions(t *testing.T) {
	php := Input{Project: ".", Ecosystem: "php", Source: "composer.lock", Data: []byte(`{"packages":[{"name":"example/prod","version":"1"}],"packages-dev":[{"name":"example/dev","version":"dev-feature/branch"},{"name":"example/no-version","version":""}]}`)}
	py := Input{Project: "py", Ecosystem: "python", Source: "requirements.txt", Scope: "prod", Data: []byte("example==1.0.0\n")}
	var buf bytes.Buffer
	if err := Write(&buf, "project", "", "dev", []Input{php, py}); err != nil {
		t.Fatal(err)
	}
	var d document
	if err := json.Unmarshal(buf.Bytes(), &d); err != nil || len(d.Components) != 1 || d.Components[0].PURL != "pkg:composer/example/dev@dev-feature%2Fbranch" || !strings.Contains(buf.String(), "1 omitted") {
		t.Errorf("incorrect development inventory %s", buf.String())
	}
	buf.Reset()
	php.Data = []byte(`{"packages":[{"name":"example/private","version":"https://private.invalid/secret"}]}`)
	if err := Write(&buf, "project", "", "all", []Input{php}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "secret") || !strings.Contains(buf.String(), "1 omitted") || !strings.Contains(buf.String(), "no recognized versions") {
		t.Error("unusable record was disclosed or silently omitted")
	}
}

func TestPythonInventoryCoverage(t *testing.T) {
	for _, tc := range []struct {
		line    string
		partial bool
	}{
		{"optional[extra]==2.0", true},
		{"conditional==3.0 ; python_version >= '3.12'", true},
		{"", false},
	} {
		var buf bytes.Buffer
		in := Input{Project: ".", Ecosystem: "python", Source: "requirements.txt", Scope: "prod", Data: []byte("plain==1.0\n" + tc.line + "\n")}
		if err := Write(&buf, "project", "", "all", []Input{in}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(buf.String(), "plain@1.0") || strings.Contains(buf.String(), "partial") != tc.partial || strings.Contains(buf.String(), "marker_unbound") != tc.partial {
			t.Errorf("wrong coverage for %q", tc.line)
		}
	}
}

func TestKnownInactiveExtrasAreNotInventoryGaps(t *testing.T) {
	for _, data := range []struct{ source, contents string }{
		{"requirements.txt", "plain==1.0\noptional[extra]==2.0 ; python_version >= '3.12'\n"},
		{"Pipfile.lock", `{"_meta":{"pipfile-spec":6},"default":{"plain":{"version":"==1.0"},"optional":{"version":"==2.0","markers":"python_version >= '3.12'","extras":["extra"]}}}`},
	} {
		for _, v := range []string{"3.11.1", "3.12.1"} {
			in := Input{Project: ".", Ecosystem: "python", Source: data.source, Scope: "prod", Markers: &model.PythonMarkers{Version: v}, Data: []byte(data.contents)}
			var buf bytes.Buffer
			if err := Write(&buf, "project", "", "all", []Input{in}); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(buf.String(), "plain@1.0") || strings.Contains(buf.String(), "marker_unbound") != (v == "3.12.1") {
				t.Errorf("wrong extras coverage for %s on %s", data.source, v)
			}
		}
	}
}
