package main

import (
	"os"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/sensitivefields"
)

func TestInstallListOfSensitiveFields(t *testing.T) {
	foundation := string(sensitivefields.FoundationFile())
	const own = "version: 1\ncredentials: [\"*_pin\"]\n"
	const customList = "# Keep this comment\r\nversion: 1\r\ncredentials: [customName]\r\n"
	const invalid = "version: 1\ncredentials: [unwantedmarker, unwantedmarker]\n"
	const old = "version: 1\ncredentials: [password, loginProof]\nidentifiers: [member_code]\ntax_ids: []\n"
	for _, tc := range []struct {
		name, preferred, current, old string
		want                          string // text of the new file, or "" for none
		adds                          []string
		says                          string
	}{
		{name: "new installation", want: foundation},
		{name: "compatibility only", current: own, want: own},
		{name: "preferred only", preferred: customList, want: customList},
		{name: "both project lists", preferred: customList, current: own},
		{name: "invalid compatibility", current: invalid, says: "it has the same name twice"},
		{name: "invalid preferred", preferred: invalid, old: old, says: "it has the same name twice"},
		{name: "both files", current: own, old: old, want: own},
		{name: "old file", old: old, adds: []string{"loginProof", "member_code"}, says: "will not go back to the earlier version"},
		{name: "invalid old file", old: invalid, says: "it has the same name twice"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source, target := fixtureSource(t), fixtureTarget(t)
			original := map[string]string{sensitivefields.ProjectFile: tc.preferred, sensitivefields.File: tc.current, sensitivefields.OldFile: tc.old}
			for name, text := range original {
				if text != "" {
					writeFixture(t, target, name, text, 0o640)
				}
			}
			checkFiles := func() {
				t.Helper()
				for name, text := range original {
					if text == "" {
						assertAbsent(t, target, name)
					} else {
						assertContents(t, target, name, text)
					}
				}
			}
			preview := invoke(t, source, target, "install", "--detected", "--dry-run")
			checkFiles()
			for name, text := range original {
				wantAdd := name != sensitivefields.OldFile && text == "" && (tc.want != "" || tc.adds != nil)
				if strings.Contains(preview, "would add "+name) != wantAdd {
					t.Errorf("preview for %s: %s", name, preview)
				}
			}
			output := invoke(t, source, target, "install", "--detected")
			for _, text := range []string{preview, output} {
				if !strings.Contains(text, tc.says) || strings.Contains(text, "unwantedmarker") || tc.says == "" && strings.Contains(text, sensitivefields.OldFile) {
					t.Errorf("output: %s", text)
				}
			}
			written := tc.want
			if tc.adds != nil {
				written = readFixture(t, target, sensitivefields.File)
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
			for _, path := range []string{sensitivefields.ProjectFile, sensitivefields.File} {
				if original[path] == "" {
					original[path] = written
				}
			}
			// Later actions leave all project lists as they are.
			writeFixture(t, source, "agent/assets/remediate/references/recovery.md", "# Revised recovery\n", 0o644)
			checkFiles()
			for _, action := range []string{"install", "rollback", "remove"} {
				invoke(t, source, target, action, "--detected")
				checkFiles()
			}
		})
	}
}
