package reportview

import (
	"html/template"
	"strings"
	"testing"
)

func TestOfflineSelector(t *testing.T) {
	page := template.Must(template.New("page").Parse(Header))
	var b strings.Builder
	for _, name := range []string{"icon", "brand", "selector"} {
		if err := page.ExecuteTemplate(&b, name, nil); err != nil {
			t.Fatal(err)
		}
	}
	for _, token := range []string{"data:image/svg+xml", `role="group"`, `data-view="cards"`, `data-view="rows"`, `data-view="split"`} {
		if strings.Count(b.String(), token) != 1 {
			t.Error(token)
		}
	}
	if strings.Index(b.String(), `data-view="rows"`) > strings.Index(b.String(), `data-view="cards"`) {
		t.Fatal("expandable rows must come first")
	}
	if strings.Contains(b.String(), "#ZgotmplZ") || strings.Contains(Script, "localStorage") {
		t.Fatal("invalid embedded resource or persisted view")
	}
}
