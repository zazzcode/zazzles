//go:build cgo

package cli_test

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	scancli "github.com/zazzcode/zazzles/scan/cli"
)

func checkJavaPair(t *testing.T, dir string, want int) {
	t.Helper()
	var log bytes.Buffer
	if code := scancli.Run([]string{"--validate-run", dir}, &log, &log); code != want {
		t.Errorf("Scan exit %d, want %d: %s", code, want, log.String())
	}
	runScanInspect(t, map[string]any{"schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": dir}, want)
}

type javaObject = map[string]any
type javaMutation func(javaObject, string, any)

func TestJavaReceipts(t *testing.T) {
	for _, entry := range []string{"app.js", "", "A.java", "B.java", "filtered", ".", "./A.java", "dispatch", "malformed"} {
		t.Run("entry="+entry, func(t *testing.T) {
			r, m := javaBundle(t, entry)
			type obj = javaObject
			scope := m["scope"].(obj)
			applied := scope["applied"].(obj)
			target := m["target"].(obj)
			coverage := m["coverage"].(obj)
			runners := applied["runners"].([]any)
			reject := func(parent obj, key string, value any) {
				t.Helper()
				original := parent[key]
				parent[key] = value
				checkJavaPair(t, writeScanPair(t, scanJSON(t, r), m), 1)
				parent[key] = original
			}
			if entry == "dispatch" {
				for _, v := range r["callables"].([]any) {
					callable := v.(obj)
					if callable["language"] == "java" {
						binding := r["dispatch_bindings"].([]any)[0].(obj)
						checkStandaloneJava(t, r, 0)
						reject(binding, "callable_id", callable["id"])
						binding["callable_id"] = callable["id"]
						checkStandaloneJava(t, r, 1)
						return
					}
				}
				t.Fatal("missing Java method")
			}
			if entry == "app.js" {
				checkLegacyJava(t, r, m)
				return
			}
			sources, pin := checkJavaSources(t, entry, r, target, runners)
			if entry == "malformed" {
				return
			}
			if entry == "A.java" {
				pin["roles"] = []any{"java_syntax", "source"}
				checkJavaPair(t, writeScanPair(t, scanJSON(t, r), m), 0)
				pin["roles"] = []any{"java_syntax"}
			}
			if entry == "." || entry == "./A.java" {
				return
			}
			if entry == "filtered" {
				callables, _ := r["callables"].([]any)
				for _, v := range callables {
					if v.(obj)["name"] == "work" {
						t.Fatal("unreferenced Java callable survived filter")
					}
				}
				return
			}
			reject(applied, "runners", []any{"javascript"})
			if entry == "" {
				reject(applied, "runners", []any{"java"})
			}
			reject(applied, "runners", []any{"java", "python"})
			reject(applied, "runners", []any{"java", "java"})
			rejectJavaPins(target, pin, reject)
			rejectJavaEvidence(entry, r, sources, reject)
			checkJavaCoverage(t, coverage, reject)
		})
	}
}

func javaBundle(t *testing.T, entry string) (javaObject, javaObject) {
	t.Helper()
	root := t.TempDir()
	out := t.TempDir()
	args := []string{"--analyze", "--run-manifest", "--output-dir", out}
	fixture := map[string]string{
		"A.java":  "class A { void work() {} }",
		"B.java":  "interface B { void work(); }",
		"app.js":  "const a = 1;",
		"main.go": "package main",
	}
	if entry == "filtered" || entry == "dispatch" {
		fixture["app.js"] = "const express=require('express'); const app=express(); app.get('/one',(req,res)=>res.send('ok'));"
		if entry == "filtered" {
			args = append(args, "--route", "/one")
		}
	} else if entry != "" {
		if entry == "malformed" {
			fixture["A.java"] = "class A {"
			entry = "A.java"
		}
		args = append(args, "--entry", entry)
	}
	for file, body := range fixture {
		if err := os.WriteFile(filepath.Join(root, file), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var log bytes.Buffer
	if scancli.Run(append(args, root), &log, &log) != 0 {
		t.Fatal(log.String())
	}
	files, err := filepath.Glob(filepath.Join(out, "*", "*", "findings.json"))
	if err != nil || len(files) != 1 {
		t.Fatal(err, files)
	}
	dir := filepath.Dir(files[0])
	checkJavaPair(t, dir, 0)
	_, r := savedScanObject(t, dir, "findings.json")
	_, m := savedScanObject(t, dir, "scan-run.json")
	return r, m
}

func checkLegacyJava(t *testing.T, r, m javaObject) {
	t.Helper()
	type obj = javaObject
	scope := m["scope"].(obj)
	applied := scope["applied"].(obj)
	target := m["target"].(obj)
	coverage := m["coverage"].(obj)
	runners := applied["runners"].([]any)
	if !slices.Equal(runners, []any{"javascript"}) {
		t.Fatal(runners)
	}
	// Recreate the old unsupported cuts from the scoped JS bundle.
	for _, list := range [][]any{target["inputs"].([]any), applied["exclusions"].([]any)} {
		for _, v := range list {
			cut := v.(obj)
			if cut["path"] == "A.java" || cut["path"] == "B.java" {
				if cut["reason"] != "runner_not_selected" {
					t.Error(cut)
				}
				cut["reason"] = "runner_unsupported"
			}
		}
	}
	// The unsupported Java surface is identical to the Go surface apart from its ID.
	for _, field := range []string{"events", "rows"} {
		list := coverage[field].([]any)
		if len(list) != 1 || list[0].(obj)["surface"] != "go" {
			t.Fatal(list)
		}
		java := obj{}
		for k, v := range list[0].(obj) {
			java[k] = v
		}
		java["surface"] = "java"
		if field == "rows" {
			java["id"] = fmt.Sprintf("row:%x", sha256.Sum256([]byte(`["java","","","","",""]`+"\n")))
			coverage["counts"].(obj)["rows"] = 2
		}
		coverage[field] = append(list, java)
	}
	for _, path := range []any{nil, "A.java"} {
		requested := scope["requested"].(obj)
		requested["entry"] = path
		applied["entry"] = path
		if path == nil {
			delete(r, "selected_scope")
		} else {
			r["selected_scope"] = obj{"registration_file": path}
		}
		scope["requested_sha256"] = fmt.Sprintf("%x", sha256.Sum256(bytes.TrimSpace(scanJSON(t, requested))))
		checkJavaPair(t, writeScanPair(t, scanJSON(t, r), m), 0)
	}
	applied["runners"] = []any{"java"}
	checkJavaPair(t, writeScanPair(t, scanJSON(t, r), m), 1)
}

func checkJavaSources(t *testing.T, entry string, r, target javaObject, runners []any) ([]javaObject, javaObject) {
	t.Helper()
	type obj = javaObject
	expected := []any{"java"}
	if entry == "" || entry == "filtered" || entry == "." {
		expected = []any{"java", "javascript"}
	}
	if !slices.Equal(runners, expected) {
		t.Fatalf("runners %v", runners)
	}
	var sources []obj
	for _, v := range r["files"].([]any) {
		file := v.(obj)
		if file["kind"] == "java_source" {
			sources = append(sources, file)
		}
	}
	want := 1
	if entry == "" || entry == "filtered" || entry == "." {
		want = 2
	}
	if entry == "A.java" || entry == "" {
		if r["callables"] == nil || len(r["callables"].([]any)) != 1 {
			t.Fatal("missing concrete method")
		}
	}
	if len(sources) != want {
		t.Fatalf("Java sources %v", sources)
	}
	var pin obj
	for _, v := range target["inputs"].([]any) {
		input := v.(obj)
		if input["path"] == sources[0]["span"].(obj)["file"] {
			pin = input
		}
	}
	if pin == nil || !slices.Equal(pin["roles"].([]any), []any{"java_syntax"}) || pin["sha256"] != sources[0]["sha256"] {
		t.Fatal(pin)
	}
	return sources, pin
}

func rejectJavaPins(target, pin javaObject, reject javaMutation) {
	type obj = javaObject
	// Recompute the read digest so the missing pin reaches the cross-record checks.
	inputs := target["inputs"].([]any)
	kept := slices.DeleteFunc(slices.Clone(inputs), func(v any) bool { return v.(obj)["path"] == pin["path"] })
	digest := sha256.New()
	field := func(s string) {
		var n [8]byte
		binary.BigEndian.PutUint64(n[:], uint64(len(s)))
		digest.Write(n[:])
		digest.Write([]byte(s))
	}
	field("scan-inputs/v1")
	for _, v := range kept {
		input := v.(obj)
		if input["state"] == "read" {
			field(input["path"].(string))
			field(input["sha256"].(string))
		}
	}
	oldDigest := target["inputs_sha256"]
	target["inputs_sha256"] = fmt.Sprintf("%x", digest.Sum(nil))
	reject(target, "inputs", kept)
	target["inputs_sha256"] = oldDigest
	reject(pin, "roles", []any{"source"})
	reject(pin, "roles", []any{"source", "java_syntax"})
}

func rejectJavaEvidence(entry string, r javaObject, sources []javaObject, reject javaMutation) {
	type obj = javaObject
	if entry == "A.java" {
		callable := r["callables"].([]any)[0].(obj)
		reject(callable, "language", "python")
		def := callable["definition"].(obj)
		reject(def, "kind", "other")
		reject(def, "sha256", fmt.Sprintf("%064d", 0))
		reject(def["span"].(obj), "file", "B.java")
	}
	reject(sources[0], "kind", "file")
	reject(sources[0], "sha256", fmt.Sprintf("%064d", 0))
	reject(r, "files", []any{})
	reject(r, "files", append(r["files"].([]any), sources[0]))
	if entry != "" && entry != "filtered" {
		reject(sources[0]["span"].(obj), "file", "Other.java")
	}
}

func checkJavaCoverage(t *testing.T, coverage javaObject, reject javaMutation) {
	t.Helper()
	type obj = javaObject
	for _, field := range []string{"events", "rows"} {
		list := coverage[field].([]any)
		index := slices.IndexFunc(list, func(v any) bool { return v.(obj)["surface"] == "java" })
		if index < 0 {
			t.Fatal(field, list)
		}
		item := list[index].(obj)
		state := "syntax_only"
		if field == "rows" {
			state = "unsupported"
			if item["complete"] != false {
				t.Fatal(item)
			}
			reject(item, "complete", true)
		}
		if item["state"] != state {
			t.Fatal(item)
		}
		reject(coverage, field, slices.Delete(slices.Clone(list), index, index+1))
		reject(coverage, field, append(list, item))
		reject(item, "surface", "go")
		reject(item, "state", "completed")
		for _, dimension := range []string{"entry_id", "invocation_context_id", "check_id"} {
			if item[dimension] != nil {
				t.Fatal(item)
			}
			reject(item, dimension, "extra")
		}
	}
}

func TestJavaMissingSyntaxRead(t *testing.T) {
	r, m := javaBundle(t, "")
	// B has no methods. A valid pin for A must not cover both files.
	for _, v := range m["target"].(javaObject)["inputs"].([]any) {
		input := v.(javaObject)
		if input["path"] == "B.java" {
			input["roles"] = []any{"source"}
		}
	}
	r["files"] = slices.DeleteFunc(r["files"].([]any), func(v any) bool {
		return v.(javaObject)["span"].(javaObject)["file"] == "B.java"
	})
	checkJavaPair(t, writeScanPair(t, scanJSON(t, r), m), 1)
}

func checkStandaloneJava(t *testing.T, r javaObject, want int) {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "findings.json")
	if err := os.WriteFile(p, scanJSON(t, r), 0600); err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	if code := scancli.Run([]string{"--export-sarif", p}, &log, &log); code != want {
		t.Errorf("standalone Scan exit %d, want %d: %.200s", code, want, log.String())
	}
	runScanInspect(t, map[string]any{"schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": dir}, want)
}

func TestJavaRegistrationCut(t *testing.T) {
	for _, entry := range []string{"A.java", "./A.java", "src/../A.java"} {
		t.Run(entry, func(t *testing.T) {
			r, m := javaBundle(t, entry)
			inputs := m["target"].(javaObject)["inputs"].([]any)
			applied := m["scope"].(javaObject)["applied"].(javaObject)
			// Move the unrelated file's registration cut onto the selected source.
			// Keep the input and applied cuts consistent and in canonical order.
			for _, rows := range [][]any{inputs, applied["exclusions"].([]any)} {
				changed := false
				for _, v := range rows {
					row := v.(javaObject)
					if row["path"] == "B.java" && row["reason"] == "entry_not_selected" {
						row["path"] = "A.java"
						changed = true
					}
				}
				if !changed {
					t.Fatal("missing registration cut for B.java")
				}
			}
			slices.SortStableFunc(inputs, func(a, b any) int {
				x, y := a.(javaObject), b.(javaObject)
				return cmp.Or(cmp.Compare(x["path"].(string), y["path"].(string)), cmp.Compare(x["state"].(string), y["state"].(string)))
			})
			checkJavaPair(t, writeScanPair(t, scanJSON(t, r), m), 1)
		})
	}
}
