package analysispacks

import "testing"

func TestPythonPathCallLookup(t *testing.T) {
	for _, c := range []struct {
		name       string
		found, tar bool
	}{
		{"os.walk", true, false},
		{"tarfile.TarFile.open", true, true},
		{"gzip.open", true, false},
		{"tarfile.TarFile.extractall", false, false},
		{"tarfile.other", false, false},
		{"", false, false},
	} {
		var row PythonPathCall
		var ok bool
		allocs := testing.AllocsPerRun(1000, func() {
			row, ok = PythonPathCalls.Get(c.name)
		})
		if ok != c.found || row.TarReceiver != c.tar || allocs != 0 {
			t.Errorf("%q: found %t, tar %t, allocations %v, want %t, %t, 0", c.name, ok, row.TarReceiver, allocs, c.found, c.tar)
		}
	}
}
