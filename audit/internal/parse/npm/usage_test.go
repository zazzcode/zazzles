package npm

import (
	"slices"
	"testing"
)

func TestUsageFacts(t *testing.T) {
	lock := `{"lockfileVersion":3,"packages":{
		"":{"name":"app","dependencies":{"zz-cli":"^1.0.0","zz-lib":"^1.0.0","zz-native":"^1.0.0"},"devDependencies":{"zz-single":"^1.0.0","zz-gone":"^1.0.0"}},
		"node_modules/zz-cli":{"version":"1.0.0","bin":{"zz-cli":"bin/cli.js","zzc":"bin/short.js"}},
		"node_modules/zz-lib":{"version":"1.0.0","peerDependencies":{"zz-native":"^1.0.0"}},
		"node_modules/zz-native":{"version":"1.0.0","hasInstallScript":true},
		"node_modules/zz-single":{"version":"1.0.0","bin":"cli.js"}}}`
	facts, err := UsageFacts([]byte(lock), []string{"."})
	if err != nil {
		t.Fatal(err)
	}
	cli, lib, native, single, gone := facts.Dependencies["zz-cli"], facts.Dependencies["zz-lib"], facts.Dependencies["zz-native"],
		facts.Dependencies["zz-single"], facts.Dependencies["zz-gone"]
	if !slices.Equal(cli.Bins, []string{"zz-cli", "zzc"}) || !cli.HasBin || !cli.BinsKnown {
		t.Errorf("bin map: %+v", cli)
	}
	if lib.HasBin || !lib.BinsKnown || lib.Peer || !native.Peer || !native.InstallScript {
		t.Errorf("peer and install script: %+v %+v", lib, native)
	}
	if !slices.Equal(single.Bins, []string{"zz-single"}) {
		t.Errorf("string bin: %+v", single)
	}
	if !gone.HasBin || gone.BinsKnown {
		t.Errorf("a declaration without an installed entry has unknown bins: %+v", gone)
	}
	if got := facts.Declared(); !slices.Equal(got, []string{"zz-cli", "zz-gone", "zz-lib", "zz-native", "zz-single"}) {
		t.Errorf("declared %v", got)
	}
	if _, err := UsageFacts([]byte(`{"lockfileVersion":1,"dependencies":{}}`), []string{"."}); err == nil {
		t.Error("a v1 lockfile has no package entries to read")
	}
}

// A name two members declare keeps the members that declare it, in order.
func TestUsageFactsNameTheDeclaringMembers(t *testing.T) {
	lock := `{"lockfileVersion":3,"packages":{
		"":{"name":"app","dependencies":{"zz-lib":"^1.0.0"}},
		"member":{"name":"member","dependencies":{"zz-lib":"^1.0.0","zz-own":"^1.0.0"}},
		"node_modules/zz-lib":{"version":"1.0.0"},"node_modules/zz-own":{"version":"1.0.0"}}}`
	facts, err := UsageFacts([]byte(lock), []string{".", "member"})
	if err != nil {
		t.Fatal(err)
	}
	if got := facts.Dependencies["zz-lib"].Members; !slices.Equal(got, []string{".", "member"}) {
		t.Errorf("zz-lib members %v", got)
	}
	if got := facts.Dependencies["zz-own"].Members; !slices.Equal(got, []string{"member"}) {
		t.Errorf("zz-own members %v", got)
	}
}
