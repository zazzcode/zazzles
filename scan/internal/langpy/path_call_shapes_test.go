package langpy

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// Keep these examples independent of the tables. Each route has one call to
// inspect, so a missing operation cannot be hidden by another occurrence.
func TestPythonPathCallShapes(t *testing.T) {
	const (
		dir     = analysispacks.PythonDirectoryContract
		archive = analysispacks.PythonArchiveContract
		extract = analysispacks.PythonTarExtractContract
	)
	cases := []struct {
		call, contract, role string
		destination          bool
	}{
		{"os.listdir(path=a)", dir, "read", false},
		{"os.scandir(path=a)", dir, "read", false},
		{"os.walk(top=a)", dir, "read", false},
		{"os.mkdir(path=a)", dir, "write", false},
		{"os.makedirs(name=a)", dir, "write", false},
		{"os.rmdir(path=a)", dir, "delete", false},
		{"os.removedirs(name=a)", dir, "delete", false},
		{"shutil.rmtree(path=a)", dir, "delete", false},
		{"os.rename(dst=b, src=a)", dir, "write", true},
		{"os.replace(src=a, dst=b)", dir, "write", true},
		{"shutil.copytree(src=a, dst=b)", dir, "write", true},
		{"os.rename(a, b)", dir, "write", true},
		{"tarfile.open(name=a)", archive, "read", false},
		{"tarfile.TarFile(name=a)", archive, "read", false},
		{"tarfile.TarFile.open(name=a, mode='w')", archive, "write", false},
		{"bz2.open(filename=a)", archive, "read", false},
		{"bz2.BZ2File(filename=a)", archive, "read", false},
		{"gzip.open(filename=a, mode='wb')", archive, "write", false},
		{"gzip.GzipFile(filename=a)", archive, "read", false},
		{"lzma.open(filename=a)", archive, "read", false},
		{"lzma.LZMAFile(filename=a)", archive, "read", false},
		{"gzip.open(a, 'wb')", archive, "write", false},
		{"f = tarfile.open('fixed')\n    f.extractall(a)", extract, "write", false},
		{"f = tarfile.TarFile('fixed')\n    f.extractall(a)", extract, "write", false},
		{"f = tarfile.TarFile.open('fixed')\n    f.extractall(a)", extract, "write", false},
		{"f = gzip.open('fixed')\n    f.extractall(a)", "", "", false},
		{"os.rename(src=a)", "", "", false},
		{"os.walk(path=a)", "", "", false},
		{"os.listdir(*a)", "", "", false},
		{"gzip.open(name=a)", "", "", false},
		{"tarfile.open_extra(a)", "", "", false},
	}
	var source strings.Builder
	source.WriteString("from fastapi import FastAPI\nimport os, shutil, tarfile, bz2, gzip, lzma\napp = FastAPI()\n")
	for i, c := range cases {
		fmt.Fprintf(&source, "\n@app.get('/case%d')\ndef case%d(a: str, b: str):\n    %s\n", i, i, c.call)
	}
	report := pythonReport(t, map[string]string{"main.py": source.String()})
	routes := make(map[string]bool)
	for _, entry := range report.Entries {
		routes[entry.HTTPRoute().PathPattern] = true
	}
	uses := pathUses(report)
	for i, c := range cases {
		t.Run(c.call, func(t *testing.T) {
			route := fmt.Sprintf("/case%d", i)
			if !routes[route] {
				t.Fatalf("missing route %s", route)
			}
			u, found := uses[route]
			if c.contract == "" {
				if found {
					t.Errorf("unexpected path operation %+v", u.Path)
				}
				return
			}
			op, _, _ := strings.Cut(c.call, "(")
			if c.contract == extract {
				op = "tarfile.TarFile.extractall"
			} else if !dangerousNames[op[strings.LastIndexByte(op, '.')+1:]] {
				t.Errorf("%s missing from the function index", op)
			}
			p := u.Path
			if p == nil || p.Operation != op || p.ContractID != c.contract || p.Role != c.role {
				t.Fatalf("want %s %s %s, got %+v", op, c.contract, c.role, p)
			}
			var file, destination bool
			for _, flow := range p.Paths {
				file = file || flow.Operand == analysis.PathSlotFile
				destination = destination || flow.Operand == analysis.PathSlotDestination
			}
			if !file || destination != c.destination {
				t.Errorf("file %t, destination %t, want true and %t", file, destination, c.destination)
			}
			if c.destination {
				for _, operand := range p.Operands {
					want := "a"
					if operand.Slot == analysis.PathSlotDestination {
						want = "b"
					}
					if got := u.Context[operand.Context[0]].Text; got != want {
						t.Errorf("operand %s is %q, want %q", operand.Slot, got, want)
					}
				}
			}
		})
	}
}
