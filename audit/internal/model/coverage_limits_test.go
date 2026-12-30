package model

import "testing"

// TestNotChecked checks each reason alone, in the order of importance that the documentation gives.
func TestNotChecked(t *testing.T) {
	last := 0
	for _, tc := range []struct{ limit, scope, want string }{
		{LimitNoScopeSplit, "dev", "packages that Audit cannot tell apart from production packages"},
		{LimitSuppliedScope, "dev", "packages that Audit cannot tell apart from production packages"},
		{"2" + LimitUnreached, "dev", "packages that Audit cannot tell apart from production packages"},
		{"1" + LimitNotRegistry, "dev", "packages that Audit cannot tell apart from production packages"},
		{LimitConstraintsOnly + "requirements/con`straints.txt", "all", "the packages in the constraints file `requirements/con'straints.txt` that no requirements file lists"},
		{LimitUnlisted, "all", "the packages that the listed ones bring in, if the requirements files do not list them"},
		{"osv-scanner.toml beside uv.lock" + LimitSuppressed, "all", "what `osv-scanner.toml` tells OSV-Scanner to ignore"},
		{"2" + LimitUnread, "all", "2 locked packages whose source Audit does not read"},
		{InventoryLimit("packages_without_version", []string{"a"}), "all", "1 Maven package that the supplied inventory does not name with one version"},
		{InventoryLimit("packages_without_version", []string{"a", "b"}), "prod", "2 Maven packages that the supplied inventory does not name with one version"},
		{"1" + LimitNotLocked, "all", "1 entry of `package.json` that Audit does not find in `yarn.lock`"},
		{LimitSkippedRequirements + "requirements.txt", "all", "the requirements files beside a lockfile"},
		{"1" + LimitSources, "prod", "the packages that git or URL packages bring in, if Audit counts them as development packages"},
	} {
		rank, text, ok := NotChecked(tc.limit, tc.scope)
		if !ok || text != tc.want || rank < last {
			t.Errorf("%q: %d %q %v, want %q after rank %d", tc.limit, rank, text, ok, tc.want, last)
		}
		last = rank
	}
	for _, tc := range []struct{ limit, scope string }{
		{LimitNoScopeSplit, "all"}, {LimitSuppliedScope, "all"}, {LimitSuppliedScope, "prod"}, {"2" + LimitUnreached, "prod"}, {"1" + LimitNotRegistry, "all"},
		{"1" + LimitSources, "all"}, {"1" + LimitSources, "dev"},
		{"osv-scanner 9.9.9 is untested", "dev"},
		// The limit of a directory named "a (yarn): b", after the label of its neighbor "a".
		{"b (yarn): 2" + LimitUnreached, "dev"},
	} {
		if _, text, ok := NotChecked(tc.limit, tc.scope); ok {
			t.Errorf("%q with scope %s gives %q", tc.limit, tc.scope, text)
		}
	}
}
