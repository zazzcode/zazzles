package model

import "testing"

func TestNodeEcosystems(t *testing.T) {
	for _, test := range []struct {
		ecosystem     string
		node, keyed   bool
		lock, osv, pu string
	}{
		{"npm", true, false, "package-lock.json", "npm", "npm"},
		{"pnpm", true, true, "pnpm-lock.yaml", "npm", "npm"},
		{"yarn", true, true, "yarn.lock", "npm", "npm"},
		{"python", false, false, "", "PyPI", "pypi"},
		{"php", false, false, "", "Packagist", "composer"},
		{"bun", false, false, "", "", ""},
		{"", false, false, "", "", ""},
	} {
		if got := NodeEcosystem(test.ecosystem); got != test.node {
			t.Errorf("NodeEcosystem(%q) = %v", test.ecosystem, got)
		}
		if got := KeyedLayout(test.ecosystem); got != test.keyed {
			t.Errorf("KeyedLayout(%q) = %v", test.ecosystem, got)
		}
		if got := NodeLockName(test.ecosystem); got != test.lock {
			t.Errorf("NodeLockName(%q) = %q", test.ecosystem, got)
		}
		if got := OSVEcosystem(test.ecosystem); got != test.osv {
			t.Errorf("OSVEcosystem(%q) = %q", test.ecosystem, got)
		}
		if got := PackageURLType(test.ecosystem); got != test.pu {
			t.Errorf("PackageURLType(%q) = %q", test.ecosystem, got)
		}
	}
}
