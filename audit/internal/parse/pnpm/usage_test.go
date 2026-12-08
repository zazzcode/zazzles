package pnpm

import (
	"slices"
	"testing"
)

func TestUsageFacts(t *testing.T) {
	lock := `lockfileVersion: '9.0'
importers:
  .:
    dependencies:
      zz-tool:
        specifier: ^1.0.0
        version: 1.0.0
      zz-lib:
        specifier: ^1.0.0
        version: 1.0.0
    devDependencies:
      zz-native:
        specifier: ^1.0.0
        version: 1.0.0
      zz-local:
        specifier: link:../zz-local
        version: link:../zz-local
packages:
  zz-tool@1.0.0:
    resolution: {integrity: sha512-x}
    hasBin: true
  zz-lib@1.0.0:
    resolution: {integrity: sha512-y}
    peerDependencies:
      zz-native: ^1.0.0
  zz-native@1.0.0:
    resolution: {integrity: sha512-z}
    requiresBuild: true
snapshots:
  zz-tool@1.0.0: {}
  zz-lib@1.0.0: {}
  zz-native@1.0.0: {}
`
	read := func(member, name string) ([]string, bool) {
		if name == "zz-tool" {
			return []string{"zzt"}, true
		}
		return nil, false
	}
	facts, err := UsageFacts([]byte(lock), []string{"."}, read)
	if err != nil {
		t.Fatal(err)
	}
	tool, lib, native, local := facts.Dependencies["zz-tool"], facts.Dependencies["zz-lib"], facts.Dependencies["zz-native"], facts.Dependencies["zz-local"]
	if !tool.HasBin || !tool.BinsKnown || !slices.Equal(tool.Bins, []string{"zzt"}) {
		t.Errorf("hasBin with installed names: %+v", tool)
	}
	if lib.HasBin || !lib.BinsKnown || !native.Peer || !native.InstallScript {
		t.Errorf("peer and requiresBuild: %+v %+v", lib, native)
	}
	if !local.HasBin || local.BinsKnown {
		t.Errorf("a non-registry declaration has unknown bins: %+v", local)
	}
	unread, err := UsageFacts([]byte(lock), []string{"."}, nil)
	if err != nil || unread.Dependencies["zz-tool"].BinsKnown {
		t.Errorf("hasBin without readable names: %+v %v", unread.Dependencies["zz-tool"], err)
	}
}
