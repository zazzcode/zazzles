package model

import (
	"slices"
	"testing"
)

func TestPythonWheels(t *testing.T) {
	for _, tc := range []struct {
		name   string
		files  []string
		tags   []string
		serves map[string]bool
	}{
		{"native", []string{"gevent-22.10.2-cp311-cp311-manylinux_2_17_x86_64.manylinux2014_x86_64.whl", "gevent-22.10.2-cp310-cp310-win32.whl", "gevent-22.10.2.tar.gz"},
			[]string{"cp310-cp310", "cp311-cp311"}, map[string]bool{"3.10": true, "3.11": true, "3.12": false, "3.15": false}},
		{"stable ABI", []string{"cryptography-42.0.0-cp39-abi3-macosx_10_12_universal2.whl"}, []string{"cp39-abi3"},
			map[string]bool{"3.8": false, "3.9": true, "3.15": true}},
		{"every Python 3", []string{"zz-1.0-cp311-cp311-win32.whl", "zz-1.0-py2.py3-none-any.whl"}, []string{"py3-none"}, map[string]bool{"3.15": true}},
		{"a program for some systems", []string{"ruff-0.5.0-py3-none-win32.whl"}, []string{"py3-none"}, map[string]bool{"3.15": true}},
		{"pure from one line on", []string{"zz-1.0-py311-none-any.whl"}, []string{"py311-none"}, map[string]bool{"3.10": false, "3.11": true, "3.12": true}},
		{"CPython without an ABI, for one line", []string{"zz-1.0-cp311-none-win32.whl"}, []string{"cp311-none"}, map[string]bool{"3.11": true, "3.12": false}},
		{"tags pip never takes", []string{"zz-1.0-py3-abi3-win32.whl", "zz-1.0-pp311-pypy311_pp73-win32.whl"}, []string{"pp311-pypy311_pp73", "py3-abi3"}, map[string]bool{"3.11": false}},
		{"build number", []string{"zz-1.0-1-cp313-cp313-win32.whl"}, []string{"cp313-cp313"}, map[string]bool{"3.13": true}},
		{"old ABI mark", []string{"zz-1.0-cp37-cp37m-win32.whl"}, []string{"cp37-cp37m"}, map[string]bool{"3.7": true}},
		{"free-threaded only", []string{"zz-1.0-cp314-cp314t-win32.whl"}, []string{"cp314-cp314t"}, map[string]bool{"3.14": false}},
		{"no wheel", []string{"zz-1.0.tar.gz", "zz-1.0-py3-none.whl"}, nil, map[string]bool{"3.14": false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tags := PythonWheelTags(tc.files)
			if !slices.Equal(tags, tc.tags) {
				t.Fatalf("tags %v, want %v", tags, tc.tags)
			}
			for line, want := range tc.serves {
				if got := PythonWheelServes(tags, line); got != want {
					t.Errorf("Python %s: %v, want %v", line, got, want)
				}
			}
		})
	}
}
