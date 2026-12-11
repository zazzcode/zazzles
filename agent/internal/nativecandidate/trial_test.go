package nativecandidate

import (
	"archive/tar"
	"bytes"
	"testing"
)

func trialTar(t *testing.T, files []struct {
	name, data string
	kind       byte
}) []byte {
	t.Helper()
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	for _, f := range files {
		if err := w.WriteHeader(&tar.Header{Name: f.name, Mode: 0600, Typeflag: f.kind, Size: int64(len(f.data))}); err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(f.data)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestCandidateTrialExport(t *testing.T) {
	r := fixtureRequest()
	r.Inputs[0].SHA256 = digest([]byte("{}"))
	r.Inputs[1].SHA256 = digest([]byte("old"))
	type entry = struct {
		name, data string
		kind       byte
	}
	input := []entry{{"./package.json", "{}", tar.TypeReg}, {"./package-lock.json", "new", tar.TypeReg}}
	got, err := readTrialChanges(trialTar(t, input), r)
	if err != nil || string(got["package-lock.json"]) != "new" || len(got) != 1 {
		t.Fatalf("changes %v, %v", got, err)
	}
	variants := [][]entry{
		input[:1],
		{input[0], input[0], input[1]},
		{input[0], input[1], {"./unexpected", "x", tar.TypeReg}},
		{input[0], input[1], {"./untracked/", "", tar.TypeDir}},
		{input[0], input[1], {"../outside", "", tar.TypeReg}},
		{{"./package.json", "other", tar.TypeReg}, input[1]},
		{input[0], {"./package-lock.json", "", tar.TypeSymlink}},
	}
	for i, v := range variants {
		if _, err := readTrialChanges(trialTar(t, v), r); err == nil {
			t.Fatalf("accepted unauthorized export %d", i)
		}
	}
}
