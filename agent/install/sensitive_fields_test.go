package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/sensitivefields"
)

func TestInstallListOfSensitiveFields(t *testing.T) {
	foundation := string(sensitivefields.FoundationFile())
	const own = "version: 1\ncredentials: [\"*_pin\"]\n"
	const old = "version: 1\ncredentials: [password, loginProof]\nidentifiers: [member_code]\ntax_ids: []\n"
	for _, tc := range []struct {
		name, current, old string
		want               string // text of the new file, or "" for none
		adds               []string
		says               string
	}{
		{name: "new installation", want: foundation},
		{name: "own file", current: own, want: own},
		{name: "both files", current: own, old: old, want: own},
		{name: "old file", old: old, adds: []string{"loginProof", "member_code"}, says: "will not go back to the earlier version"},
		{name: "invalid old file", old: "version: 1\ncredentials: [unwantedmarker, unwantedmarker]\n", says: "it has the same name twice"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source, target := fixtureSource(t), fixtureTarget(t)
			for name, text := range map[string]string{sensitivefields.File: tc.current, sensitivefields.OldFile: tc.old} {
				if text != "" {
					writeFixture(t, target, name, text, 0o640)
				}
			}
			preview := invoke(t, source, target, "install", "--detected", "--dry-run")
			output := invoke(t, source, target, "install", "--detected")
			for _, text := range []string{preview, output} {
				if !strings.Contains(text, tc.says) || strings.Contains(text, "unwantedmarker") || tc.says == "" && strings.Contains(text, sensitivefields.OldFile) {
					t.Errorf("output: %s", text)
				}
			}
			if adds := strings.Contains(preview, "would add "+sensitivefields.File); adds != (tc.current == "" && (tc.want != "" || tc.adds != nil)) {
				t.Errorf("preview: %s", preview)
			}
			file := filepath.Join(target, sensitivefields.File)
			raw, err := os.ReadFile(file)
			written := string(raw)
			switch {
			case tc.want == "" && tc.adds == nil:
				if !os.IsNotExist(err) {
					t.Fatalf("a file was written: %v", err)
				}
			case tc.want != "" && written != tc.want:
				t.Fatalf("got:\n%s", written)
			case tc.adds != nil:
				root, err := os.OpenRoot(target)
				if err != nil {
					t.Fatal(err)
				}
				defer root.Close()
				s, shipped := sensitivefields.Load(root, nil).Summary(), sensitivefields.Foundation().Summary()
				if s.Source != sensitivefields.FromProject || len(s.Missing) > 0 || s.Count() != shipped.Count()+len(tc.adds) {
					t.Fatalf("new file: %+v", s)
				}
				for _, name := range tc.adds {
					if !strings.Contains(written, "\""+name+"\"") {
						t.Errorf("%s is not in the new file", name)
					}
				}
			}
			// Later actions leave both files as they are.
			writeFixture(t, source, "agent/assets/remediate/references/recovery.md", "# Revised recovery\n", 0o644)
			for _, action := range []string{"install", "rollback", "remove"} {
				invoke(t, source, target, action, "--detected")
				if now, _ := os.ReadFile(file); string(now) != written {
					t.Errorf("%s changed the file", action)
				}
				if tc.old != "" {
					assertContents(t, target, sensitivefields.OldFile, tc.old)
				}
			}
		})
	}
}
