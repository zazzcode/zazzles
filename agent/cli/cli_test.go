package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNoStandaloneWriter(t *testing.T) {
	for _, args := range [][]string{{"apply"}, {"dispatch"}, {"native-apply"}, {"act", "run", "head", "action.json"}} {
		var out, diag bytes.Buffer
		if Run(args, strings.NewReader(""), &out, &diag) == 0 || out.Len() != 0 || diag.Len() == 0 {
			t.Fatal("unexpected writer success", args)
		}
	}
}
func TestStrictInput(t *testing.T) {
	for _, raw := range []string{`{"Kind":"review","Kind":"approve"}`, `{"Kind":"review","kind":"approve"}`, `{"Kind":"review"}{}`, `{"Kind":"review","typo":true}`} {
		f := filepath.Join(t.TempDir(), "action")
		if err := os.WriteFile(f, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		var a struct{ Kind string }
		if err := read(f, &a); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
}
