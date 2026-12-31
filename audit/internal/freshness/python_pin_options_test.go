package freshness

import "testing"

// TestPinSourcesPublicInlineOptions checks the entire line, including options
// on a requirement that may be left out of the audit snapshot.
func TestPinSourcesPublicInlineOptions(t *testing.T) {
	for _, tc := range []struct {
		name, line string
		public     bool
	}{
		{"unknown after pin", "demo==1.0 --new-index https://example.invalid/simple", false},
		{"short option", "some-pkg==2.0\t-i\thttps://example.invalid/simple", false},
		{"option after hash", "other==1 --hash=sha256:abc --pre", false},
		{"option before hash", "other==1 --new-index=x --hash=sha256:abc", false},
		{"option on local path", "../lib --extra-index-url=x", false},
		{"unknown hash flag", "lib==3 --hash-other=sha256:abc", false},
		{"missing hash value", "lib==3 --hash", false},
		{"option after quoted hash sign", "lib==3; os_name == 'a # b' --new-index=x", false},
		{"hash on directive", "--index-url https://pypi.org/simple --hash=sha256:abc", false},
		{"build setting", "lib==3 --config-settings x=y", true},
		{"hashes and build setting", "lib==3 --hash=sha256:abc --config-settings=x=y --hash sha256:def", true},
		{"setting on directive", "-r other.txt --config-settings x=y", false},
		{"unknown before setting", "lib==3 --new-index=x --config-settings key=value", false},
		{"unknown after setting", "lib==3 --config-settings key=value --new-index=x", false},
		{"option instead of setting", "lib==3 --config-settings --new-index=x", false},
		{"missing setting", "lib==3 --config-settings", false},
		{"missing key", "lib==3 --config-settings =value", false},
		{"missing value", "lib==3 --config-settings key=", false},
		{"unassigned key", "lib==3 --config-settings=key", false},
		{"comment", "demo==1.0 # --new-index x", true},
		{"only comment", "# -i x", true},
		{"marker and hashes", "some-pkg == 2.0 ; python_version < '3.13' --hash=sha256:abc\t--hash sha256:def # -i x", true},
		{"local path", "./local-pkg # --pre", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := PinSourcesPublic([][]byte{[]byte(tc.line + "\nzazzles-fixture-child==1.0.0\n")}); got != tc.public {
				t.Errorf("PinSourcesPublic(%q) = %t, want %t", tc.line, got, tc.public)
			}
		})
	}
}
