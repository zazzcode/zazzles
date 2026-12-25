package sensitivefields_test

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/sensitivefields"
	"github.com/zazzcode/zazzles/internal/sensitivefields/fieldstest"
)

func openRoot(t *testing.T) *os.Root {
	t.Helper()
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	return root
}

func TestWhichListCounts(t *testing.T) {
	for _, tc := range fieldstest.Cases(t) {
		t.Run(tc.Name, func(t *testing.T) {
			root := openRoot(t)
			tc.Write(t, root.Name())
			list := sensitivefields.Load(root, nil)
			s := list.Summary()
			path := sensitivefields.File
			if tc.New == "" && tc.Form == "" {
				path = sensitivefields.OldFile
			}
			problem, wantPath, ignored := "", path, ""
			if tc.Problem != "" {
				problem = path + " was not used: " + tc.Problem
			}
			if tc.Source == sensitivefields.FromFoundation {
				wantPath = ""
			}
			if tc.Form == "folder link" {
				problem = sensitivefields.ProjectFile + " was not used: " + tc.Problem
			}
			if tc.Ignored {
				ignored = sensitivefields.OldFile
			}
			if s.Source != tc.Source || s.Path != wantPath || s.Problem != problem || s.IgnoredPath != ignored || len(s.SHA256) != 64 || s.Count() == 0 {
				t.Errorf("summary %+v", s)
			}
			if err := s.Validate(); err != nil {
				t.Errorf("the readers refuse this summary: %v", err)
			}
			if (len(s.Missing) > 0) != (tc.Source == sensitivefields.FromProject) {
				t.Errorf("missing entries: %v", s.Missing)
			}
			for group, names := range map[bool][]string{true: tc.Credentials, false: tc.Personal} {
				for _, name := range names {
					if m, ok := list.Match(name); !ok || (m.Group == sensitivefields.Credentials) != group {
						t.Errorf("%s: credential=%t expected, got %v", name, group, m)
					}
				}
			}
			for _, name := range append(tc.NotFound, fieldstest.Marker) {
				if m, ok := list.Match(name); ok {
					t.Errorf("%s is found by %v", name, m)
				}
			}
		})
	}
}

func TestMissingFoundationEntriesComparePatterns(t *testing.T) {
	root := openRoot(t)
	text := string(sensitivefields.FoundationFile())
	text = strings.Replace(text, `"*_email_*"`, `"*-EMAIL-*"`, 1)
	text = strings.Replace(text, "  - username\n", "", 1)
	// A move out of the credentials can lose a record. Any other move cannot.
	text = strings.Replace(text, "  - \"*_jwt_*\"\n", "", 1)
	text = strings.Replace(text, "  - \"*_iban_*\"\n", "", 1)
	text = strings.Replace(text, "credentials:\n", "credentials:\n  - \"*_iban_*\"\n", 1)
	text = strings.Replace(text, "identifiers:\n", "identifiers:\n  - \"*_jwt_*\"\n", 1)
	fieldstest.Case{New: text}.Write(t, root.Name())
	if s := sensitivefields.Load(root, nil).Summary(); s.Problem != "" || !slices.Equal(s.Missing, []string{"*_jwt_*", "username"}) {
		t.Fatalf("missing: %v (%s)", s.Missing, s.Problem)
	}
}

func TestLoadReportsWhatItRead(t *testing.T) {
	root := openRoot(t)
	fieldstest.Case{New: "version: 1\nbad: 1\n", Old: "version: 1\n"}.Write(t, root.Name())
	var read []string
	sensitivefields.Load(root, func(name string, data []byte, before, after fs.FileInfo) {
		read = append(read, name+" "+string(data))
	})
	if want := []string{sensitivefields.File + " version: 1\nbad: 1\n"}; !slices.Equal(read, want) {
		t.Fatalf("read %q", read)
	}
}

func TestNewFile(t *testing.T) {
	for _, tc := range []struct {
		name, old string
		added     []string
		replaces  int // foundation names with the same text
		fails     bool
	}{
		{name: "no old file"},
		{name: "only known names", old: "version: 1\ncredentials: [password, accessToken]\n"},
		{name: "own names", old: "version: 1\ncredentials: [loginProof, token]\nidentifiers: [member_code, memberCode, '123']\ntax_ids: [steuer_id]\n",
			added: []string{"loginProof", "member_code", "memberCode", "123", "steuer_id"}},
		{name: "credentials that are personal data in the foundation list", old: "version: 1\ncredentials: [email, username]\n", added: []string{"email", "username"}, replaces: 1},
		{name: "invalid", old: "version: 1\ncredentials: [" + fieldstest.Marker + ", '<']\n", fails: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := openRoot(t)
			fieldstest.Case{Old: tc.old}.Write(t, root.Name())
			before := sensitivefields.Load(root, nil)
			body, old, err := sensitivefields.NewFile(root)
			if old != (tc.old != "") || (err != nil) != tc.fails {
				t.Fatalf("old=%t err=%v", old, err)
			}
			if tc.fails {
				if body != nil || strings.Contains(err.Error(), fieldstest.Marker) {
					t.Fatalf("body %q, error %v", body, err)
				}
				return
			}
			if err := os.WriteFile(filepath.Join(root.Name(), sensitivefields.File), body, 0o600); err != nil {
				t.Fatal(err)
			}
			after := sensitivefields.Load(root, nil)
			s, foundation := after.Summary(), sensitivefields.Foundation().Summary()
			if s.Source != sensitivefields.FromProject || s.Problem != "" || len(s.Missing) > 0 || s.Count() != foundation.Count()+len(tc.added)-tc.replaces {
				t.Fatalf("summary %+v", s)
			}
			for _, name := range tc.added {
				was, _ := before.Match(name)
				if now, ok := after.Match(name); !ok || !reflect.DeepEqual(was, now) {
					t.Errorf("%s: %v before, %v after", name, was, now)
				}
			}
		})
	}
}

func TestSummaryValidation(t *testing.T) {
	root := openRoot(t)
	fieldstest.Case{New: "version: 1\ncredentials: [a]\n", Old: "version: 1\n"}.Write(t, root.Name())
	good := sensitivefields.Load(root, nil).Summary()
	for name, edit := range map[string]func(*sensitivefields.Summary){
		"source":       func(s *sensitivefields.Summary) { s.Source = "other" },
		"path":         func(s *sensitivefields.Summary) { s.Path = "other" },
		"group":        func(s *sensitivefields.Summary) { s.Entries["other"] = []string{"a"} },
		"name in use":  func(s *sensitivefields.Summary) { s.Entries[sensitivefields.TaxIDs] = []string{"<b>"} },
		"digest":       func(s *sensitivefields.Summary) { s.SHA256 = "x" },
		"problem":      func(s *sensitivefields.Summary) { s.Problem = "but the file was used" },
		"ignored":      func(s *sensitivefields.Summary) { s.IgnoredPath = "other" },
		"entry":        func(s *sensitivefields.Summary) { s.Missing[0] = "<b>" },
		"entry twice":  func(s *sensitivefields.Summary) { s.Missing[0] = s.Missing[1] },
		"unused lists": func(s *sensitivefields.Summary) { s.Source, s.Path = sensitivefields.FromFoundation, "" },
	} {
		s := good
		s.Missing, s.Entries = slices.Clone(good.Missing), maps.Clone(good.Entries)
		if err := s.Validate(); err != nil {
			t.Fatal(err)
		}
		if edit(&s); s.Validate() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestProjectFilePrecedence(t *testing.T) {
	const own = "version: 1\ncredentials: [blueCode]\n"
	for _, tc := range []struct {
		name, preferred string
		invalid         bool
	}{
		{"custom", own, false},
		{"invalid", "version: 1\nunknown: [blueCode]\n", true},
		{"empty", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := openRoot(t)
			if err := root.MkdirAll(".zazzles/policies", 0700); err != nil {
				t.Fatal(err)
			}
			for path, body := range map[string]string{sensitivefields.ProjectFile: tc.preferred, sensitivefields.File: "version: 1\nidentifiers: [greenCode]\n", sensitivefields.OldFile: "version: 1\nidentifiers: [olderCode]\n"} {
				if err := root.WriteFile(path, []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			var seen []string
			list := sensitivefields.Load(root, func(name string, raw []byte, before, after fs.FileInfo) { seen = append(seen, name+" "+string(raw)) })
			s := list.Summary()
			if !slices.Equal(seen, []string{sensitivefields.ProjectFile + " " + tc.preferred}) || s.Validate() != nil || s.IgnoredPath != sensitivefields.File {
				t.Fatalf("observed %q, path %q ignored %q", seen, s.Path, s.IgnoredPath)
			}
			if tc.invalid {
				if s.Source != sensitivefields.FromFoundation || s.Path != "" || !strings.HasPrefix(s.Problem, sensitivefields.ProjectFile+" was not used: ") {
					t.Fatal("invalid fields file must report a foundation fallback")
				}
			} else if s.Source != sensitivefields.FromProject || s.Path != sensitivefields.ProjectFile || s.Problem != "" {
				t.Fatal("wrong policy source")
			}
			for _, key := range []string{"blueCode", "greenCode", "olderCode", "password"} {
				_, ok := list.Match(key)
				if ok != (key == "blueCode" && !tc.invalid || key == "password" && tc.invalid) {
					t.Errorf("unexpected membership for %s", key)
				}
			}
			s.IgnoredPath = sensitivefields.ProjectFile
			if s.Validate() == nil {
				t.Fatal("accepted preferred name as an ignored path")
			}
		})
	}
}

func TestIrregularPolicySiblings(t *testing.T) {
	for _, link := range []bool{false, true} {
		root := openRoot(t)
		if err := root.MkdirAll(".zazzles/policies", 0700); err != nil {
			t.Fatal(err)
		}
		if err := root.WriteFile(sensitivefields.File, []byte("version: 1\ncredentials: [greenCode]\n"), 0600); err != nil {
			t.Fatal(err)
		}
		var err error
		if link {
			err = root.Symlink("pii-redacted-fields.yaml", sensitivefields.ProjectFile)
		} else {
			err = root.Mkdir(sensitivefields.ProjectFile, 0700)
		}
		if err != nil {
			t.Fatal(err)
		}
		s := sensitivefields.Load(root, func(string, []byte, fs.FileInfo, fs.FileInfo) { t.Fatal("irregular policy read") }).Summary()
		if s.Source != sensitivefields.FromFoundation || s.Problem == "" || s.IgnoredPath != sensitivefields.File || s.Validate() != nil {
			t.Errorf("symlink %t: problem %q, ignored %q", link, s.Problem, s.IgnoredPath)
		}
	}
}
