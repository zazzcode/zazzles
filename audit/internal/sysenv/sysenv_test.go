package sysenv

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func TestZeroVarsReadTheProcessEnvironment(t *testing.T) {
	t.Setenv("ZAZZLES_SYSENV_TEST", "process")
	var v Vars
	if got, ok := v.Lookup("ZAZZLES_SYSENV_TEST"); !ok || got != "process" || v.Get("ZAZZLES_SYSENV_TEST") != "process" {
		t.Fatalf("Lookup = %q, %v", got, ok)
	}
	if !slices.Contains(v.Environ(), "ZAZZLES_SYSENV_TEST=process") {
		t.Fatal("Environ lacks the process variable")
	}
	want, wantErr := os.UserHomeDir()
	if got, err := v.HomeDir(); got != want || (err == nil) != (wantErr == nil) {
		t.Fatalf("HomeDir = %q, %v; os.UserHomeDir = %q, %v", got, err, want, wantErr)
	}
}

func TestOwnVarsIgnoreTheProcessEnvironment(t *testing.T) {
	if runtime.GOOS == "windows" || runtime.GOOS == "plan9" {
		t.Skip("HOME and executable bits are Unix conventions")
	}
	t.Setenv("ZAZZLES_SYSENV_TEST", "process")
	bin := t.TempDir()
	tool := filepath.Join(bin, "tool")
	if err := os.WriteFile(tool, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "data"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	list := []string{"HOME=/first", "PATH=relative:" + bin, "HOME=/home/test"}
	v := Of(list)
	list[0] = "CHANGED=1"
	if _, ok := v.Lookup("ZAZZLES_SYSENV_TEST"); ok {
		t.Fatal("own Vars read the process environment")
	}
	if got := v.Get("HOME"); got != "/home/test" {
		t.Fatalf("HOME = %q, want the later entry", got)
	}
	if home, err := v.HomeDir(); err != nil || home != "/home/test" {
		t.Fatalf("HomeDir = %q, %v", home, err)
	}
	if _, err := Of(nil).HomeDir(); err == nil {
		t.Fatal("HomeDir without HOME succeeded")
	}
	if got := v.Environ(); len(got) != 3 || got[0] != "HOME=/first" {
		t.Fatalf("Environ = %q, want a copy of the list given", got)
	}
	if path, err := v.LookPath("tool"); err != nil || path != tool {
		t.Fatalf("LookPath(tool) = %q, %v", path, err)
	}
	for _, name := range []string{"data", "missing"} {
		if _, err := v.LookPath(name); !errors.Is(err, exec.ErrNotFound) {
			t.Fatalf("LookPath(%s) error %v, want not found", name, err)
		}
	}
	if path, err := v.LookPath(tool); err != nil || path != tool {
		t.Fatalf("LookPath(%s) = %q, %v", tool, path, err)
	}
	relative := Of([]string{"PATH=" + filepath.Base(bin)})
	t.Chdir(filepath.Dir(bin))
	if _, err := relative.LookPath("tool"); !errors.Is(err, exec.ErrDot) {
		t.Fatalf("LookPath through a relative entry: %v, want ErrDot", err)
	}
}
