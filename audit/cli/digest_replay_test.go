package cli

import (
	"bytes"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"testing"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
)

var digestGenerated = regexp.MustCompile("generated `[^`]*`")

// Rule: a raw replay of a live bundle writes the digest and the dependency records the live run
// wrote. A release whose registry document omitted `deprecated` is read as not deprecated by
// the evaluator and by the saved candidate inputs, so a step target taken from those inputs
// carries the same `deprecated` in both.
func TestDigestRawReplayReproducesLiveRecords(t *testing.T) {
	dir := t.TempDir()
	target, env := consolidatedTarget(t, dir)
	out := filepath.Join(dir, "out")
	recommendationRun(t, env, target, out, "--no-cache", "--usage-scan=off")
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", out, "--out", replay)
	live, again := get(t, filepath.Join(out, "dependencies.jsonl")), get(t, filepath.Join(replay, "dependencies.jsonl"))
	if !bytes.Equal(live, again) {
		t.Fatalf("raw replay does not reproduce dependencies.jsonl (%d and %d bytes)", len(live), len(again))
	}
	liveDigest := digestGenerated.ReplaceAll(get(t, filepath.Join(out, "digest.md")), []byte("generated `-`"))
	replayDigest := digestGenerated.ReplaceAll(get(t, filepath.Join(replay, "digest.md")), []byte("generated `-`"))
	if !bytes.Equal(liveDigest, replayDigest) {
		t.Fatal("raw replay does not reproduce digest.md")
	}
}

// Rule: the digest reads the candidate inputs of a live run and of its replay alike. A live
// snapshot records a field the registry omitted as omitted; the saved inputs write it as
// known-empty, so a release with no `deprecated` is not deprecated in both, and a release the
// registry marked deprecated stays deprecated.
func TestCandidateFactsMatchSavedInputs(t *testing.T) {
	yes := true
	tarball := func(version string) string { return "https://registry.npmjs.org/zz-pkg/-/zz-pkg-" + version + ".tgz" }
	snapshot := freshness.CandidateSnapshot{Schema: "zazzles.audit.candidate-inputs/v1", Artifacts: map[string]freshness.CandidateArchive{},
		Packages: map[string]freshness.CandidatePackage{"zz-pkg": {Fetched: fixedTime, Complete: true, Releases: map[string]freshness.CandidateRelease{
			"1.0.0": {Tarball: tarball("1.0.0"), OmittedFields: []string{"deprecated"}},
			"1.1.0": {Tarball: tarball("1.1.0"), Deprecated: &yes},
			"1.2.0": {Tarball: tarball("1.2.0")},
		}}}}
	data, err := freshness.EncodeCandidateSnapshot(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := freshness.DecodeCandidateSnapshot(data)
	if err != nil {
		t.Fatal(err)
	}
	live, replay := candidateFacts(snapshot)["zz-pkg"].Releases, candidateFacts(saved)["zz-pkg"].Releases
	for version, want := range map[string]*bool{"1.0.0": new(bool), "1.1.0": &yes, "1.2.0": nil} {
		for name, releases := range map[string]map[string]depdigest.ReleaseFacts{"live": live, "replay": replay} {
			if got := releases[version].Deprecated; !reflect.DeepEqual(got, want) {
				t.Errorf("%s %s deprecated = %s, want %s", name, version, deprecationText(got), deprecationText(want))
			}
		}
	}
}

func deprecationText(value *bool) string {
	if value == nil {
		return "absent"
	}
	return strconv.FormatBool(*value)
}
