package langphp

import (
	"slices"
	"strings"
	"testing"
)

// TestRouteIdentity holds rule M in PHP: a route in a group gets the group's prefix, and no
// entry has its own path alone. The last case pins a group whose prefix is not text: today
// the path is shown without it and nothing says so. A follow-up pull request gives it the
// saved fact of 350 M.
func TestRouteIdentity(t *testing.T) {
	const handler = "<?php\nnamespace App;\nclass A { public function a($r) { exec('ls ' . $r->get('d')); } }\n"
	for _, tc := range []struct{ name, code, want string }{
		{"a group", `$app->group('/v1', function ($g) { $g->get('/a', [\App\A::class, 'a']); });`, "GET /v1/a"},
		{"two groups", `$app->group('/v1', function ($g) { $g->get('/a', [\App\A::class, 'a']); }); $app->group('/v2', function ($g) { $g->get('/a', [\App\A::class, 'a']); });`, "GET /v1/a, GET /v2/a"},
		{"a prefix in a chain", `Route::prefix('v1')->group(function () { Route::get('/a', [\App\A::class, 'a']); });`, "GET /v1/a"},
		{"PIN: a group whose prefix is not text", `$app->group(getenv('P'), function ($g) { $g->get('/a', [\App\A::class, 'a']); });`, "GET /a"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			names, records := outsideEntries(t, map[string]string{"src/A.php": handler, "index.php": "<?php\n" + tc.code})
			names = slices.DeleteFunc(names, func(n string) bool { return strings.HasPrefix(n, "function ") })
			if got := strings.Join(names, ", "); got != tc.want {
				t.Errorf("routes %q, want %q", got, tc.want)
			}
			if got := strings.Join(slices.Compact(records), ", "); got != tc.want {
				t.Errorf("records under %q, want %q", got, tc.want)
			}
		})
	}
}
