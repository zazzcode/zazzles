package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The record must not change with the machine that writes it.
func TestRecordIsPortable(t *testing.T) {
	source := fixtureSource(t)
	first, second := fixtureTarget(t), fixtureTarget(t)
	invoke(t, source, first, "install", "--detected")
	other := func(_, tool string) ([]byte, error) { return []byte("another platform " + tool), nil }
	if err := run([]string{"install", "--detected"}, source, second, other, io.Discard); err != nil {
		t.Fatal(err)
	}
	record := readFixture(t, first, recordPath)
	assertContents(t, second, recordPath, record)
	for _, private := range []string{binDir, first, source, recordPath} {
		if strings.Contains(record, private) {
			t.Errorf("record names %s", private)
		}
	}
	for _, name := range []string{setupPath, builderSkill, builderGuide, skillDir + recoveryCard} {
		if !strings.Contains(record, `"`+name+`": "`+digest([]byte(readFixture(t, first, name)))+`"`) {
			t.Errorf("record omits %s", name)
		}
	}
	assertLayoutVisibilityOf(t, first, recordPath)
}

func assertLayoutVisibilityOf(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.Remove(filepath.Join(dir, ".git")); err != nil {
		t.Fatal(err)
	}
	initLayoutRepository(t, dir)
	assertLayoutVisibility(t, dir, name, false)
}

// TestHostileRecord forges the committed record of an untrusted repository.
func TestHostileRecord(t *testing.T) {
	const victim = "app.js"
	claim := func(name string) func(*sharedRecord) {
		return func(r *sharedRecord) { r.Files[name] = digest([]byte("application\n")) }
	}
	forged := map[string]func(*sharedRecord){
		"file outside":        claim(victim),
		"absolute path":       claim("/etc/hosts"),
		"parent path":         claim(skillDir + "/references/../../../../" + victim),
		"parent of target":    claim("../" + victim),
		"nested guide":        claim(guidesDir + "/references/other/card.md"),
		"unpaired notes":      claim(guidesDir + "/references/notes.md"),
		"project standard":    claim(".zazzles/standards/index.yaml"),
		"ignore rules":        claim(ignore),
		"executable":          claim(binDir + "/audit"),
		"ownership state":     claim(manifestPath),
		"itself":              claim(recordPath),
		"both setup guides":   claim(separateSetupPath),
		"unknown version":     func(r *sharedRecord) { r.Version++ },
		"malformed digest":    func(r *sharedRecord) { r.Files[setupPath] = "ABC" },
		"copies that differ":  func(r *sharedRecord) { r.Files[skillDir+"/SKILL.md"] = digest([]byte("x")) },
		"missing entry guide": func(r *sharedRecord) { delete(r.Files, skillDir+"/SKILL.md"); delete(r.Files, guidesDir+"/SKILL.md") },
		"no files":            func(r *sharedRecord) { r.Files = nil },
	}
	texts := map[string]func(string) string{
		"wrong list digest": func(s string) string { return strings.Replace(s, `"files_sha256": "`, `"files_sha256": "0`, 1) },
		"unknown field":     func(s string) string { return strings.Replace(s, "{", "{\n  \"owner\": \"me\",", 1) },
		"duplicate path": func(s string) string {
			return strings.Replace(s, `"files": {`, `"files": {`+"\n    \""+setupPath+`": "`+digest([]byte("application\n"))+`",`, 1)
		},
		"second document": func(s string) string { return s + s },
		"other form":      func(s string) string { return strings.ReplaceAll(s, "  ", "\t") },
		"not JSON":        func(string) string { return "<<<<<<< HEAD\n" },
		"empty":           func(string) string { return "" },
		"too large":       func(s string) string { return s + strings.Repeat("\n", maxMetadata) },
	}
	links := map[string]func(oldname, newname string) error{"symbolic link": os.Symlink, "hard link": os.Link}

	origin, source := committedInstall(t)
	check := func(name string, forge func(t *testing.T, dir string)) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := cloneFixture(t, origin, "022")
			forge(t, dir)
			before := snapshot(t, dir)
			for _, args := range [][]string{{"install"}, {"install", "--dry-run"}, {"remove"}, {"verify"}} {
				if got := installError(t, source, dir, args...); !strings.Contains(got, recordPath) {
					t.Errorf("%v does not name the record: %s", args, got)
				}
				assertUnchanged(t, dir, before)
			}
		})
	}
	for name, change := range forged {
		check(name, func(t *testing.T, dir string) {
			var record sharedRecord
			target, err := openTarget(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer target.root.Close()
			if err := target.loadJSON(recordPath, 0o644, &record); err != nil {
				t.Fatal(err)
			}
			change(&record)
			record.ID = record.filesID()
			body, err := encodeState(record)
			if err != nil {
				t.Fatal(err)
			}
			writeFixture(t, dir, recordPath, string(body), 0o644)
		})
	}
	for name, change := range texts {
		check(name, func(t *testing.T, dir string) {
			writeFixture(t, dir, recordPath, change(readFixture(t, dir, recordPath)), 0o644)
		})
	}
	for name, link := range links {
		check(name, func(t *testing.T, dir string) {
			full := filepath.Join(dir, recordPath)
			outside := filepath.Join(t.TempDir(), "bundle.json")
			if err := os.Rename(full, outside); err != nil {
				t.Fatal(err)
			}
			if err := link(outside, full); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// A pulled record is as untrusted as a cloned one, and an installed checkout
// has more to lose.
func TestHostileRecordAfterInstall(t *testing.T) {
	origin, source := committedInstall(t)
	body := strings.Replace(readFixture(t, origin, recordPath), setupPath, "app.js", 1)
	writeFixture(t, origin, recordPath, body, 0o644)
	before := snapshot(t, origin)
	for _, action := range []string{"install", "remove", "rollback", "verify"} {
		invokeFailure(t, source, origin, "", action, "--detected")
		assertUnchanged(t, origin, before)
	}
}

// A valid record gives no right to a linked file or to an executable.
func TestAdoptionRefusesLinksAndExecutables(t *testing.T) {
	origin, source := committedInstall(t)
	for _, name := range []string{"symbolic link", "hard link", "linked directory", "committed executable"} {
		t.Run(name, func(t *testing.T) {
			dir, outside := cloneFixture(t, origin, "022"), t.TempDir()
			conflict := skillDir + "/SKILL.md"
			full := filepath.Join(dir, conflict)
			kept := filepath.Join(outside, "SKILL.md")
			switch name {
			case "committed executable":
				conflict = binDir + "/audit"
				if err := os.Mkdir(filepath.Join(dir, binDir), 0o700); err != nil {
					t.Fatal(err)
				}
				writeFixture(t, dir, conflict, "#!/bin/sh\necho planted\n", 0o700)
				kept = filepath.Join(dir, conflict)
			case "linked directory":
				kept = filepath.Join(outside, "remediate", "SKILL.md")
				if err := os.Rename(filepath.Dir(full), filepath.Dir(kept)); err != nil {
					t.Fatal(err)
				}
				symlink(t, filepath.Dir(kept), filepath.Dir(full))
			default:
				if err := os.Rename(full, kept); err != nil {
					t.Fatal(err)
				}
				link := os.Symlink
				if name == "hard link" {
					link = os.Link
				}
				if err := link(kept, full); err != nil {
					t.Fatal(err)
				}
			}
			before := snapshot(t, dir)
			if got := installError(t, source, dir, "install"); !strings.Contains(got, conflict) {
				t.Errorf("refusal omits %s: %s", conflict, got)
			}
			assertUnchanged(t, dir, before)
			invoke(t, source, dir, "remove", "--detected")
			if _, err := os.Stat(kept); err != nil {
				t.Errorf("remove deleted a file that is not adopted: %v", err)
			}
		})
	}
}
