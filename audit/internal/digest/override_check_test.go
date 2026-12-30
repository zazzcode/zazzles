package digest

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// The check lists each copy at a version that Audit does not know to be good. So it finds an old copy that stays, and one
// that an earlier step brings to another affected release.
func TestTheCheckOfAForcedVersion(t *testing.T) {
	under := func(f *fixture, parent, version string) string {
		f.declare(parent, "^1.0.0", "prod", "1.0.0")
		at := loc(parent + "/node_modules/zz-x")
		f.node(loc(parent), at, "zz-x", version, "*")
		return at
	}
	force := func(f *fixture, parent, from, to string) {
		at := under(f, parent, from)
		f.affected(at, "zz-x", from, "prod", "high", parent)
		f.rec("rec-"+parent, parent, "unknown")
		f.remain(at, "range_excludes", step("override", "zz-x", at, from, to, "minor"))
	}
	for _, tc := range []struct {
		name    string
		change  func(*fixture)
		entries []string
		good    string
	}{
		{"one old version", func(f *fixture) {}, []string{"1.1.2]=1.5.0"}, "1.5.0"},
		{"two old versions with one target", func(f *fixture) { force(f, "zz-b", "1.2.0", "1.5.0") }, []string{"1.1.2 || 1.2.0]=1.5.0"}, "1.5.0"},
		{"two targets", func(f *fixture) { force(f, "zz-b", "2.0.1", "2.0.5") }, []string{"1.1.2]=1.5.0", "2.0.1]=2.0.5"}, "1.5.0 2.0.5"},
		{"a copy that Audit found clear", func(f *fixture) {
			f.copies.Copies = append(f.copies.Copies, facts.Copy{Location: under(f, "zz-b", "3.0.0"), Name: "zz-x", Version: "3.0.0", Status: "clear"})
		}, []string{"1.1.2]=1.5.0"}, "1.5.0 3.0.0"},
		{"a copy that Audit could not judge", func(f *fixture) {
			f.copies.Copies = append(f.copies.Copies, facts.Copy{Location: under(f, "zz-b", "3.0.0"), Name: "zz-x", Version: "3.0.0", Status: "unknown"})
		}, []string{"1.1.2]=1.5.0"}, "1.5.0"},
		{"an affected copy that stays open", func(f *fixture) {
			f.affected(under(f, "zz-b", "1.3.0"), "zz-x", "1.3.0", "prod", "high", "zz-b")
			f.rec("rec-b", "zz-b", "unknown")
			f.remain(loc("zz-b/node_modules/zz-x"), "bundle_unverified")
		}, []string{"1.1.2]=1.5.0"}, "1.5.0"},
	} {
		f := newFixture(t)
		f.confirm = &allConfirmed
		force(f, "zz-a", "1.1.2", "1.5.0")
		tc.change(f)
		res := built(t, f.input())
		records := byID(res.Records)
		p, set := records["pkg:.:override:zz-x"], records["set:.:override"]
		var want []string
		for _, entry := range tc.entries {
			want = append(want, "npm pkg set 'overrides[zz-x@"+entry+"'")
		}
		want = append(want, writeLock)
		check := `npm query '[name="zz-x"]:not([version="` + strings.ReplaceAll(tc.good, " ", `"]):not([version="`) + `"])' --package-lock-only --expect-results=false`
		if !slices.Equal(p.Action.Commands, append(slices.Clone(want), check)) || !slices.Equal(set.Action.Commands, want) {
			t.Errorf("%s: %q, and of the set %q", tc.name, p.Action.Commands, set.Action.Commands)
		}
		if len(p.Clears.Unconfirmed) != 1 || len(set.Clears.Unconfirmed) != 1 || p.Clears.Unconfirmed[0].Reason != reasonForcedCopy {
			t.Errorf("%s: the count stands as certain: %+v", tc.name, p.Clears)
		}
		md, _ := Render(res.Header, res.Records)
		for _, says := range []string{"then `npm install --package-lock-only`. Check after the install: `" + check + "`. ", "is not confirmed. The package manager can leave an old copy of `zz-x` and report success", "A copy that is still listed counts as open until the next audit."} {
			if !strings.Contains(string(md), says) {
				t.Errorf("%s: the digest does not say %q", tc.name, says)
			}
		}
	}
}

// Only npm has the check.
func TestNoCheckForAnotherPackageManager(t *testing.T) {
	p, md := forcedBeside(t, "^1.5.0", "prod", "1.5.0", func(f *fixture) { f.project.Tool.Name = "pnpm" })
	if len(p.Action.Commands) == 0 || !slices.Equal(p.Action.Commands, withoutCheck(p)) || p.Clears.Unconfirmed != nil || strings.Contains(md, "Check after the install") {
		t.Errorf("%q, %+v", p.Action.Commands, p.Clears)
	}
}

// npm pkg set writes the peer range of a name over the one in dependencies. When they differ, there is no command.
func TestAPeerRangeThatNpmWritesOverAnother(t *testing.T) {
	for declared, want := range map[string]string{"^2.0.0": commandUnverified, "^3.0.0": ""} {
		p, _ := forcedBeside(t, "^3.0.0", "prod", "3.0.0", func(f *fixture) {
			f.declare("zz-w", "^3.0.0", "prod", "3.0.0")
			f.graph.Followed = []facts.Edge{{Manifest: "package.json", Name: "zz-w", Range: declared, Kind: "peer", To: loc("zz-w")}}
		})
		if p.Action.CommandReason != want || (len(p.Action.Commands) == 0) != (want != "") {
			t.Errorf("%s: %q, %q", declared, p.Action.Commands, p.Action.CommandReason)
		}
	}
}

// Without its check, a forced version can fail unseen. So the entry of the set, which report.html shows too, names every
// check, also where the digest is shortened and the set's own record names only a part of its packages.
func TestAShortenedDigestKeepsEveryCheck(t *testing.T) {
	res := built(t, longSetFixture(t).input())
	text, _ := Render(res.Header, res.Records)
	if !strings.Contains(string(text), "beyond the first 20 of each set collapsed") || byID(res.Records)["set:.:override"].Set.MembersMore == 0 {
		t.Fatal("the digest or the set is not shortened")
	}
	entries := map[string]string{"digest.md": entryLine(string(text), "set:.:override")}
	for _, r := range RenderSections(res.Header, res.Records, CollapseDigest).Projects[0].Rows {
		if r.ID == "set:.:override" {
			entries["report.html"] = r.Entry
		}
	}
	for _, name := range []string{"digest.md", "report.html"} {
		for i := range 120 {
			if check := fmt.Sprintf(`npm query '[name="@zz-scope-name/zz-forced-name-%03d"]`, i); !strings.Contains(entries[name], check) {
				t.Fatalf("%s lacks %s", name, check)
			}
		}
	}
}
