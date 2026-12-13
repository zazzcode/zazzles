package model

import "testing"

// TestPythonMarkerOnLine: a python_full_version comparison against a line token is decided by
// how much of the line the comparison admits; part of a line leaves the marker unknown.
func TestPythonMarkerOnLine(t *testing.T) {
	env := map[string]string{"python_version": "3.12", "python_full_version": "line:3.12", "sys_platform": "linux"}
	for _, tc := range []struct {
		marker        string
		active, known bool
	}{
		{`python_full_version >= "3.10"`, true, true},
		{`python_full_version < "3.12"`, false, true},
		{`python_full_version >= "3.12.4"`, false, false},
		{`"3.12.4" <= python_full_version`, false, false},
		{`"3.13" > python_full_version`, true, true},
		{`"3.11" >= python_full_version`, false, true},
		{`python_full_version ~= "3.11"`, true, true},
		{`"3.11" ~= python_full_version`, false, false},
		{`python_full_version in "3.12.1 3.12.2"`, false, false},
		{`python_full_version >= "3.12.4" or sys_platform == "linux"`, true, true},
		{`python_full_version >= "3.12.4" and sys_platform == "win32"`, false, true},
		{`python_version < "3.11"`, false, true},
	} {
		active, known := PythonMarker(tc.marker, env)
		if active != tc.active || known != tc.known {
			t.Errorf("%s = %t %t, want %t %t", tc.marker, active, known, tc.active, tc.known)
		}
	}
}
