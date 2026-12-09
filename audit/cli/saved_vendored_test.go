package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// TestSavedBundleVendored is Audit 13.08 AC9: the saved NodeGoat bundle re-evaluated offline,
// and the fresh keyed NodeGoat bundle beside the saved bundles when it is present, group their
// 66 vendored left copies by owner and route each group. The fsevents group's figures as built
// are recorded in the specification's change log: fsevents' own copy is moved by the override
// set, so the group is owner_overridden by the combining rule.
func TestSavedBundleVendored(t *testing.T) {
	root := os.Getenv(savedBundlesEnv)
	if root == "" {
		t.Skip(savedBundlesEnv + " is not set")
	}
	fakeTools(t)
	env := testEnv()
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	bundles := map[string]string{"saved": filepath.Join(root, "nodegoat"), "fresh": filepath.Join(root, "..", "audit-evaluator-fresh-06", "nodegoat")}
	// The controllers' own outcomes for the fsevents group: the saved bundle's projections stopped.
	keepers := map[string][]string{"saved": {"unknown", "unknown"}, "fresh": {"owner_kept", "shared_owner"}}
	for _, name := range []string{"saved", "fresh"} {
		bundle := bundles[name]
		t.Run(name, func(t *testing.T) {
			if !fileExists(filepath.Join(bundle, "raw", "run.json")) {
				t.Skip("bundle not present: " + bundle)
			}
			out := filepath.Join(t.TempDir(), "out")
			if r := invoke(env, "ingest", "--raw", bundle, "--reevaluate", "--out", out); r.code != 0 && r.code != 1 {
				t.Fatalf("replay exited %d: %s", r.code, r.stderr)
			}
			project := vendoredCompanion(t, out)
			groups := map[string]facts.VendoredGroup{}
			total := 0
			for _, g := range project.Vendored {
				groups[g.Owner.Name] = g
				total += g.Copies
			}
			if len(groups) != 3 || total != 66 || groups["npm"].Copies != 38 || groups["nyc"].Copies != 19 || groups["fsevents"].Copies != 9 {
				t.Fatalf("vendored groups: %+v", project.Vendored)
			}
			npm := groups["npm"]
			if npm.Outcome != "owner_overridden" || npm.Route.Kind != "owner-override" || npm.Route.Package != "npm" || npm.Owner.Version != "3.10.10" {
				t.Fatalf("npm group: %+v", npm)
			}
			var names, outcomes []string
			for _, c := range groups["fsevents"].Controllers {
				names, outcomes = append(names, c.Name), append(outcomes, c.Outcome)
			}
			if !slices.Equal(names, []string{"forever", "nodemon"}) || !slices.Equal(outcomes, keepers[name]) {
				t.Fatalf("fsevents controllers: %+v", groups["fsevents"].Controllers)
			}
			fsevents := groups["fsevents"]
			if fsevents.Outcome != "owner_overridden" || fsevents.Route != (facts.VendoredRoute{Kind: "owner-override", Package: "fsevents",
				Target: "2.3.3", Reason: "vendored_owner_override_unverified"}) {
				t.Fatalf("fsevents group: %s %+v", fsevents.Outcome, fsevents.Route)
			}
			nyc := groups["nyc"]
			if len(nyc.Controllers) != 1 || nyc.Controllers[0].Name != "grunt-if" || nyc.Outcome != "no_later_release" {
				t.Fatalf("nyc group: %+v", nyc)
			}
			records, err := depdigest.Decode(get(t, filepath.Join(out, dependenciesName)))
			if err != nil {
				t.Fatal(err)
			}
			byID := map[string]depdigest.Record{}
			for _, r := range records {
				byID[r.ID] = r
			}
			plugin := byID["dep:package.json:grunt-npm-install"]
			if plugin.Action == nil || plugin.Action.Class != depdigest.ClassOverride || !slices.Contains(plugin.Notes, depdigest.NotePartialReplace) {
				t.Fatalf("grunt-npm-install: %+v notes %v", plugin.Action, plugin.Notes)
			}
			if g := byID["res:.:vendored:npm"]; g.Group == nil || g.Group.Route.Class != depdigest.ClassOverride || g.Group.Route.Package != "npm" {
				t.Fatalf("npm group record: %+v", g.Group)
			}
			if g := byID["res:.:vendored:nyc"]; g.Group == nil || g.Group.Route.Class != depdigest.ClassReplace || g.Group.Route.Package != "grunt-if" {
				t.Fatalf("nyc group record: %+v", g.Group)
			}
			if gruntIf := byID["dep:package.json:grunt-if"]; gruntIf.Opaque == nil {
				t.Fatal("grunt-if is not an opaque declaration")
			}
			markdown := string(get(t, filepath.Join(out, digestName)))
			_, left, _ := strings.Cut(markdown, "## Left open")
			left, _, _ = strings.Cut(left, "## Not shown")
			if n := strings.Count(left, "| `res:.:vendored:"); n != 3 {
				t.Fatalf("Left open has %d vendored lines:\n%s", n, left)
			}
		})
	}
}
