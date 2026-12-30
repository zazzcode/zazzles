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

func TestPythonDestinationLookups(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		client, redirect, qualified bool
	}{
		{"xmlrpc.client.Server", true, false, true},
		{"xmlrpc.client.ServerProxy", true, false, false},
		{"flask.redirect", false, true, false},
		{"Server", false, false, false},
		{"flask.redirect_extra", false, false, false},
		{"", false, false, false},
	} {
		var row PythonNetworkClient
		var client, redirect bool
		allocs := testing.AllocsPerRun(1000, func() {
			row, client = PythonNetworkClients.Get(tc.name)
			_, redirect = PythonRedirects.Get(tc.name)
		})
		if allocs != 0 || client != tc.client || redirect != tc.redirect || row.QualifiedOnly != tc.qualified {
			t.Errorf("%q: client %t, redirect %t, qualified only %t, allocations %g", tc.name, client, redirect, row.QualifiedOnly, allocs)
		}
	}
}
