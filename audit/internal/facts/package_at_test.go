package facts

import "testing"

// A location names its package in the forms of the package managers. No form is chosen by a manager's name.
func TestPackageAt(t *testing.T) {
	for location, want := range map[string]string{
		// A folder of node_modules, as npm writes it.
		"node_modules/left-pad":                                                    "left-pad",
		"node_modules/@scope/left-pad":                                             "@scope/left-pad",
		"node_modules/a/node_modules/left-pad":                                     "left-pad",
		"node_modules/@scope/a/node_modules/@other/left-pad":                       "@other/left-pad",
		"packages/web/node_modules/left-pad":                                       "left-pad",
		"node_modules/@angular/compiler-cli/node_modules/@babel/core":              "@babel/core",
		"node_modules/a/node_modules/b/node_modules/@scope/c/node_modules/d.e_f-g": "d.e_f-g",
		// A name with its version, as in the graphs of pnpm and Yarn.
		"left-pad@1.3.0":        "left-pad",
		"@scope/left-pad@1.3.0": "@scope/left-pad",
		"left-pad@1.3.0-rc.1":   "left-pad",
		"@typescript-eslint/parser@6.21.0(eslint@8.48.0(supports-color@7.2.0))(typescript@7.0.2)": "@typescript-eslint/parser",
		"left-pad@1.3.0(@scope/peer@2.0.0)":   "left-pad",
		"left-pad@npm:other@1.3.0":            "left-pad", // the name under which an alias is installed
		"left-pad@patch:left-pad@npm%3A1.3.0": "left-pad",
		// A name without a version.
		"left-pad":             "left-pad",
		"@scope/left-pad":      "@scope/left-pad",
		"left-pad(peer@2.0.0)": "left-pad",
		"symfony/http-kernel":  "symfony/http-kernel", // as in Composer
		"doctrine/orm":         "doctrine/orm",
		"":                     "",
		"@":                    "@",
	} {
		if got := PackageAt(location); got != want {
			t.Errorf("%q names %q, want %q", location, got, want)
		}
	}
}
