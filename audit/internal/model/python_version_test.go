package model

import "testing"

func TestPythonSpecifierOnLine(t *testing.T) {
	for _, tc := range []struct {
		name, specifier, line string
		want                  LineMatch
		admitted              string
	}{
		{"patch-only minimum is some", ">=3.12.4", "3.12", LineSome, ">=3.12.4,<3.13"},
		{"excluded minor is none", "!=3.12.*", "3.12", LineNone, ""},
		{"upper bound below the line is none", "<3.12", "3.12", LineNone, ""},
		{"compatible release admits the line", "~=3.11", "3.12", LineAll, ">=3.12,<3.13"},
		{"excluded patch is some", ">=3.9,!=3.12.1", "3.12", LineSome, ">=3.12,<3.13,!=3.12.1"},
		{"arbitrary equality is some", "===3.12.0", "3.12", LineSome, "==3.12.0"},
		{"garbage is unknown", ">=banana", "3.12", LineUnknown, ""},
		{"floor below the line", ">=3.8", "3.12", LineAll, ">=3.12,<3.13"},
		{"floor on its own line", ">=3.8", "3.8", LineAll, ">=3.8,<3.9"},
		{"floor above the line", ">=3.8", "3.7", LineNone, ""},
		{"floor above an old major", ">=3.8", "2.7", LineNone, ""},
		{"floor above an older major", ">=3.8", "1.6", LineNone, ""},
		{"exclusive minor bound", ">3.12", "3.12", LineSome, ">=3.12.1,<3.13"},
		{"upper bound above the line", "<3.12", "3.11", LineAll, ">=3.11,<3.12"},
		{"inclusive minor upper bound", "<=3.12", "3.12", LineSome, "==3.12.0"},
		{"patch upper bound", "<3.12.2", "3.12", LineSome, ">=3.12,<3.12.2"},
		{"wildcard on the line", "==3.12.*", "3.12", LineAll, ">=3.12,<3.13"},
		{"wildcard on another line", "==3.12.*", "3.13", LineNone, ""},
		{"major wildcard", "==3.*", "3.13", LineAll, ">=3.13,<3.14"},
		{"one patch", "==3.12.1", "3.12", LineSome, "==3.12.1"},
		{"excluded patch alone", "!=3.12.1", "3.12", LineSome, ">=3.12,<3.13,!=3.12.1"},
		{"excluded patch on another line", "!=3.12.1", "3.11", LineAll, ">=3.11,<3.12"},
		{"compatible release on a later line", "~=3.8", "3.13", LineAll, ">=3.13,<3.14"},
		{"compatible release on a later major", "~=3.8", "4.0", LineNone, ""},
		{"compatible patch release", "~=3.8.1", "3.8", LineSome, ">=3.8.1,<3.9"},
		{"compatible patch release on a later line", "~=3.8.1", "3.9", LineNone, ""},
		{"bounded set", ">=3.8,<3.13", "3.12", LineAll, ">=3.12,<3.13"},
		{"bounded set above", ">=3.8,<3.13", "3.13", LineNone, ""},
		{"empty interval", ">=3.12.5,<3.12.3", "3.12", LineNone, ""},
		{"floor with exclusion", ">=3.12.1,!=3.12.2", "3.12", LineSome, ">=3.12.1,<3.13,!=3.12.2"},
		{"four-part floor", ">=3.12.1.1", "3.12", LineSome, ">=3.12.2,<3.13"},
		{"any", "*", "3.12", LineAll, ">=3.12,<3.13"},
		{"empty", "", "3.12", LineAll, ">=3.12,<3.13"},
		{"union admits the line", ">=3.8 || <2", "3.12", LineAll, ">=3.12,<3.13"},
		{"union of patch ranges", "<3.12.2 || >=3.12.9", "3.12", LineSome, ">=3.12,<3.12.2 || >=3.12.9,<3.13"},
		{"union excludes the line", "<3.11 || >=3.13", "3.12", LineNone, ""},
		{"union with garbage", ">=3.8 || >=banana", "3.12", LineUnknown, ""},
		{"line without a minor", ">=3.8", "3", LineUnknown, ""},
		{"oversized patch", ">=3.12.99999999999999999999", "3.12", LineUnknown, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, admitted := PythonSpecifierOnLine(tc.specifier, tc.line)
			if got != tc.want || admitted != tc.admitted {
				t.Errorf("%q on %s = %s %q, want %s %q", tc.specifier, tc.line, got, admitted, tc.want, tc.admitted)
			}
		})
	}
}
