package freshness

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

var candidateNow = time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)

func TestCandidateCacheEvidence(t *testing.T) {
	const public = "@scope/parent"
	const document = `{"name":"@scope/parent","versions":{
		"1.0.0":{"deprecated":false,"dependencies":{},"optionalDependencies":{},
			"peerDependencies":{"peer":"^2.0.0"},"overrides":{},"bundleDependencies":[],
			"engines":{"node":">=18"},"dist":{"tarball":"https://registry.npmjs.org/@scope/parent/-/parent-1.0.0.tgz"}},
		"1.1.0":{"dependencies":{"private": "https://user:private-token@example.test/forbidden"},
			"bundleDependencies":false,"deprecated":"deprecation text excluded"},
		"1.2.0":{"name":"unrelated"},
		"1.3.0":{},
		"1.4.0":{"name":"@scope/parent","version":"1.4.0","dependencies":null,
		    "dist":{"tarball":"https://registry.npmjs.org/@scope/parent/-/parent-1.4.0.tgz"}}
	}}`
	requests := 0
	client := NewCandidateClient(candidateNow, time.Hour, false, stubTransport(func(req *http.Request) (*http.Response, error) {
		requests++
		if req.URL.Scheme != "https" || req.URL.Host != "registry.npmjs.org" || req.URL.Path != "/"+public ||
			req.Header.Get("Authorization") != "" || req.URL.User != nil || req.URL.RawQuery != "" {
			t.Fatalf("unexpected registry request: %s", req.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(document))}, nil
	}), CandidateSnapshot{})
	if result := client.Package(t.Context(), public, false); result.Reason != "registry_ineligible" || requests != 0 {
		t.Fatalf("private route triggered lookup: %+v, requests=%d", result, requests)
	}
	record := client.Package(t.Context(), public, true)
	first, second, absent, full := record.Releases["1.0.0"], record.Releases["1.1.0"], record.Releases["1.3.0"], record.Releases["1.4.0"]
	if record.Complete || record.Reason != "metadata_incomplete" || requests != 1 ||
		first.Dependencies == nil || first.OptionalDependencies == nil || first.Bundled == nil || first.Tarball == "" ||
		first.PeerDependencies["peer"] != "^2.0.0" || first.Engines["node"] != ">=18" || first.Deprecated == nil || *first.Deprecated ||
		second.Dependencies != nil || second.Bundled == nil || second.Deprecated == nil || !*second.Deprecated ||
		absent.Dependencies != nil || absent.Bundled != nil || absent.Deprecated != nil || absent.Omitted("bundled") ||
		!full.Omitted("bundled") || !full.Omitted("optional_dependencies") || !full.Omitted("peer_dependencies") ||
		full.Omitted("dependencies") || full.Dependencies != nil || full.OptionalDependencies != nil {
		t.Fatalf("unexpected metadata projection: %+v", record)
	}
	if result := client.Package(t.Context(), public, false); result.Reason != "registry_ineligible" {
		t.Fatalf("private route consumed evidence from a public route: %+v", result)
	}
	encoded, err := EncodeCandidateSnapshot(client.Snapshot())
	if err != nil || bytes.Contains(encoded, []byte("private-token")) || bytes.Contains(encoded, []byte("deprecation text")) {
		t.Fatalf("cache retained unpublished selector or message text, err=%v", err)
	}
	decoded, err := DecodeCandidateSnapshot(encoded)
	if err != nil || !reflect.DeepEqual(decoded, client.Snapshot()) {
		t.Fatalf("cache did not preserve normalized field presence: %v", err)
	}
	repeat, err := EncodeCandidateSnapshot(decoded)
	if err != nil || !bytes.Equal(repeat, encoded) {
		t.Fatal("cache encoding changed after a round trip")
	}
	blockTransport := stubTransport(func(*http.Request) (*http.Response, error) {
		t.Fatal("offline lookup tried to use the transport")
		return nil, nil
	})
	offline := NewCandidateClient(candidateNow.Add(time.Minute), time.Hour, true, blockTransport, decoded)
	if reused := offline.Package(t.Context(), public, true); !reflect.DeepEqual(reused, record) {
		t.Fatalf("offline cache did not reuse complete release field evidence: %+v", reused)
	}
	expired := NewCandidateClient(candidateNow.Add(2*time.Hour), time.Hour, true, blockTransport, decoded)
	if reason := expired.Package(t.Context(), public, true).Reason; reason != "metadata_expired" {
		t.Fatalf("stale evidence used offline: %q", reason)
	}
	if _, err := DecodeCandidateSnapshot([]byte(`{"packages":{"example":{"releases":{"1.0.0":{}}}}}`)); err == nil {
		t.Fatal("freshness-only cache was accepted as candidate evidence")
	}
	modified := append([]byte(`{"unknown":"field",`), encoded[1:]...)
	if _, err := DecodeCandidateSnapshot(modified); err == nil {
		t.Fatal("noncanonical snapshot containing unknown data was accepted")
	}
}

func TestBundledCandidateEvidence(t *testing.T) {
	entries := []archiveFixtureEntry{
		{path: "package/package.json", body: `{"name":"parent","version":"1.0.0"}`},
		{path: "package/node_modules/alias/package.json", body: `{"name":"bundled-child","version":"1.2.3","private":"ignored","dependencies":{"@scope/child":"^3.0.0"}}`},
		{path: "package/node_modules/alias/node_modules/@scope/child/package.json", body: `{"name":"@scope/child","version":"3.0.0","optionalDependencies":{},"peerDependencies":{},"bundleDependencies":[]}`},
	}
	data := candidateArchiveFixture(t, entries)
	client, requests := candidateArchiveClient(t, data, testIntegrity512(data), CandidateSnapshot{}, false)
	client.Package(t.Context(), "parent", true)
	want := []CandidateBundleEntry{
		{Path: "package/node_modules/alias", Name: "bundled-child", Version: "1.2.3"},
		{Path: "package/node_modules/alias/node_modules/@scope/child", Name: "@scope/child", Version: "3.0.0", Terminal: true},
	}
	result := client.Inspect(t.Context(), "parent", "1.0.0", true)
	if !result.Complete || !result.RootVerified || result.Reason != "" || !reflect.DeepEqual(result.Packages, want) || *requests != 2 {
		t.Fatalf("unexpected verified package archive: %+v, requests=%d", result, *requests)
	}
	if unverified := client.Inspect(t.Context(), "parent", "1.0.0", false); unverified.Reason != "artifact_ineligible" || unverified.Complete {
		t.Fatal("archive was used on an ineligible route")
	}
	encoded, err := EncodeCandidateSnapshot(client.Snapshot())
	if err != nil || bytes.Contains(encoded, []byte("ignored")) {
		t.Fatalf("cache did not project archive manifests: %v", err)
	}
	cache, err := DecodeCandidateSnapshot(encoded)
	if err != nil {
		t.Fatal(err)
	}
	offline, offlineRequests := candidateArchiveClient(t, data, testIntegrity512(data), cache, true)
	offline.Package(t.Context(), "parent", true)
	if cached := offline.Inspect(t.Context(), "parent", "1.0.0", true); !reflect.DeepEqual(cached, result) || *offlineRequests != 0 {
		t.Fatalf("offline could not reuse archive evidence: %+v, requests=%d", cached, *offlineRequests)
	}

	emptyArchive := candidateArchiveFixture(t, entries[:1])
	empty, _ := candidateArchiveClient(t, emptyArchive, testIntegrity512(emptyArchive), CandidateSnapshot{}, false)
	empty.Package(t.Context(), "parent", true)
	if found := empty.Inspect(t.Context(), "parent", "1.0.0", true); !found.Complete || found.Packages == nil || len(found.Packages) != 0 {
		t.Fatalf("verified empty archive did not establish absence: %+v", found)
	}
}

func TestBundleRootSelectorsRequireAgreement(t *testing.T) {
	data := candidateArchiveFixture(t, []archiveFixtureEntry{{
		path: "package/package.json",
		body: `{"name":"parent","version":"1.0.0","dependencies":{"child":"^2.0.0"}}`,
	}})
	client, _ := candidateArchiveClient(t, data, testIntegrity512(data), CandidateSnapshot{}, false)
	client.Package(t.Context(), "parent", true)
	first := client.Inspect(t.Context(), "parent", "1.0.0", true)
	if !first.Complete || first.RootVerified {
		t.Fatalf("mismatched registry selectors were treated as verified: %+v", first)
	}
	record := client.Snapshot().Packages["parent"]
	release := record.Releases["1.0.0"]
	release.Dependencies = map[string]string{"child": "^2.0.0"}
	release.OmittedFields = slices.DeleteFunc(slices.Clone(release.OmittedFields), func(field string) bool { return field == "dependencies" })
	record.Releases["1.0.0"] = release
	// A stale cached comparison must not be reused when the projected release changes.
	refreshed, requests := candidateArchiveClient(t, data, release.Integrity, client.Snapshot(), false)
	refreshed.Package(t.Context(), "parent", true)
	second := refreshed.Inspect(t.Context(), "parent", "1.0.0", true)
	if !second.Complete || !second.RootVerified || first.ReleaseSHA256 == second.ReleaseSHA256 || *requests != 1 {
		t.Fatalf("archive verification was not refreshed for changed metadata: %+v, requests=%d", second, *requests)
	}
	release.OmittedFields = nil
	record.Releases["1.0.0"] = release
	unproven, _ := candidateArchiveClient(t, data, release.Integrity, refreshed.Snapshot(), false)
	unproven.Package(t.Context(), "parent", true)
	if result := unproven.Inspect(t.Context(), "parent", "1.0.0", true); !result.Complete || result.RootVerified {
		t.Fatalf("missing registry evidence was treated as agreement: %+v", result)
	}
}

func TestBundledTerminalRequiresReliableEmptySelectors(t *testing.T) {
	for _, fields := range []string{
		`"optionalDependencies":{"child":"^1.0.0"}`, `"peerDependencies":{"child":"^1.0.0"}`,
		`"bundleDependencies":["child"]`, `"bundledDependencies":["child"]`, `"overrides":{"child":"2.0.0"}`,
		`"dependencies":null`, `"dependencies":{},"dependencies":{}`, `"peerDependencies":[]`,
	} {
		t.Run(fields, func(t *testing.T) {
			manifest, ok := readBundleManifest(strings.NewReader(`{"name":"child","version":"1.0.0",` + fields + `}`))
			if !ok || manifest.Terminal {
				t.Fatalf("manifest with unresolved runtime routes was treated as terminal: %+v", manifest)
			}
		})
	}
}

func TestCandidateLimits(t *testing.T) {
	root := archiveFixtureEntry{path: "package/package.json", body: `{"name":"parent","version":"1.0.0"}`}
	child := archiveFixtureEntry{path: "package/node_modules/child/package.json", body: `{"name":"child","version":"1.0.0"}`}
	for _, tc := range []struct {
		name      string
		extra     []archiveFixtureEntry
		integrity string
		limits    func(*candidateLimits)
		reason    string
	}{
		{name: "entry limit", extra: []archiveFixtureEntry{child}, limits: func(l *candidateLimits) { l.entries = 1 }, reason: "artifact_limit"},
		{name: "manifest limit", limits: func(l *candidateLimits) { l.manifest = 20 }, reason: "artifact_limit"},
		{name: "compressed limit", limits: func(l *candidateLimits) { l.compressed = 4 }, reason: "artifact_limit"},
		{name: "decompressed limit", limits: func(l *candidateLimits) { l.unpacked = 512 }, reason: "artifact_limit"},
		{name: "inspection limit", limits: func(l *candidateLimits) { l.archives = 0 }, reason: "artifact_limit"},
		{name: "integrity mismatch", integrity: testIntegrity512([]byte("mismatch")), reason: "artifact_integrity"},
		{name: "weak integrity", integrity: "sha1-metadata", reason: "bundle_unverified"},
		{name: "archive path escape", extra: []archiveFixtureEntry{{path: "package/../outside"}}, reason: "artifact_layout"},
		{name: "ambiguous duplicate manifest", extra: []archiveFixtureEntry{child, child}, reason: "artifact_layout"},
		{name: "ambiguous duplicate field", extra: []archiveFixtureEntry{{path: child.path, body: `{"name":"child","version":"1.0.0","version":"1.2.0"}`}}, reason: "artifact_layout"},
		{name: "unexpected node modules layout", extra: []archiveFixtureEntry{{path: "package/sub/node_modules/child/package.json", body: child.body}}, reason: "artifact_layout"},
		{name: "missing child manifest", extra: []archiveFixtureEntry{{path: "package/node_modules/child/README.md", body: "placeholder"}}, reason: "artifact_layout"},
		{name: "symlink entry", extra: []archiveFixtureEntry{{path: "package/node_modules/child", symlink: "../somewhere"}}, reason: "artifact_layout"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := candidateArchiveFixture(t, append([]archiveFixtureEntry{root}, tc.extra...))
			integrity := tc.integrity
			if integrity == "" {
				integrity = testIntegrity512(data)
			}
			client, _ := candidateArchiveClient(t, data, integrity, CandidateSnapshot{}, false)
			if tc.limits != nil {
				tc.limits(&client.limits)
			}
			client.Package(t.Context(), "parent", true)
			result := client.Inspect(t.Context(), "parent", "1.0.0", true)
			if result.Complete || result.Packages != nil || result.Reason != tc.reason {
				t.Fatalf("unusable archive produced evidence: %+v, want %s", result, tc.reason)
			}
		})
	}

	client, requests := candidateArchiveClient(t, nil, "", CandidateSnapshot{}, false)
	client.limits.metadata = 5
	if first := client.Package(t.Context(), "parent", true); first.Reason != "metadata_limit" ||
		client.limits.metadata != 0 || *requests != 1 {
		t.Fatalf("metadata read was not bounded: %+v, remaining=%d, requests=%d", first, client.limits.metadata, *requests)
	}
	if second := client.Package(t.Context(), "other", true); second.Reason != "metadata_limit" || *requests != 1 {
		t.Fatalf("exhausted budget made another HTTP request: %+v, requests=%d", second, *requests)
	}
}

func TestCandidateArchiveRequiresCanonicalTarball(t *testing.T) {
	requests := 0
	client := NewCandidateClient(candidateNow, time.Hour, false, stubTransport(func(req *http.Request) (*http.Response, error) {
		requests++
		if requests != 1 || req.URL.String() != registry+"parent" {
			t.Fatalf("unexpected request: %s", req.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(
			`{"name":"parent","versions":{"1.0.0":{"dist":{"tarball":"https://registry.npmjs.org:443/parent/-/parent-1.0.0.tgz","integrity":"` +
				testIntegrity512(nil) + `"}}}}`))}, nil
	}), CandidateSnapshot{})
	record := client.Package(t.Context(), "parent", true)
	if record.Releases["1.0.0"].Tarball != "" || client.Inspect(t.Context(), "parent", "1.0.0", true).Reason != "bundle_unverified" || requests != 1 {
		t.Fatal("noncanonical artifact URL was retained or accessed")
	}
}

func TestCandidateIntegrityAlgorithms(t *testing.T) {
	data := []byte("artifact")
	sum256, sum384 := sha256.Sum256(data), sha512.Sum384(data)
	sri256 := "sha256-" + base64.StdEncoding.EncodeToString(sum256[:])
	sri384 := "sha384-" + base64.StdEncoding.EncodeToString(sum384[:])
	for _, integrity := range []string{sri256, sri384, testIntegrity512(data)} {
		if !verifyCandidateIntegrity(integrity, data) || verifyCandidateIntegrity(integrity, []byte("mismatch")) {
			t.Errorf("bad integrity verification for %s", integrity[:6])
		}
	}
	if got := canonicalIntegrity(sri256 + " " + sri384); got != sri384 {
		t.Fatalf("strongest digest not retained: %s", got)
	}
}

type archiveFixtureEntry struct{ path, body, symlink string }

func candidateArchiveFixture(t *testing.T, entries []archiveFixtureEntry) []byte {
	t.Helper()
	var data bytes.Buffer
	gz := gzip.NewWriter(&data)
	writer := tar.NewWriter(gz)
	for _, item := range entries {
		h := tar.Header{Name: item.path, Mode: 0644, Typeflag: tar.TypeReg, Size: int64(len(item.body))}
		if item.symlink != "" {
			h.Typeflag, h.Linkname = tar.TypeSymlink, item.symlink
		}
		if err := writer.WriteHeader(&h); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(writer, item.body); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func candidateArchiveClient(t *testing.T, data []byte, integrity string, cache CandidateSnapshot, offline bool) (*CandidateClient, *int) {
	t.Helper()
	const address = registry + "parent/-/parent-1.0.0.tgz"
	packument, err := json.Marshal(map[string]any{
		"name": "parent",
		"versions": map[string]any{
			"1.0.0": map[string]any{"name": "parent", "version": "1.0.0", "dist": map[string]string{"tarball": address, "integrity": integrity}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	requests := 0
	transport := stubTransport(func(req *http.Request) (*http.Response, error) {
		requests++
		if offline {
			t.Fatal("offline client made an HTTP request")
		}
		var body []byte
		switch req.URL.String() {
		case registry + "parent":
			body = packument
		case address:
			body = data
		default:
			t.Fatalf("unexpected request to %s", req.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(body))}, nil
	})
	return NewCandidateClient(candidateNow, time.Hour, offline, transport, cache), &requests
}

func testIntegrity512(data []byte) string {
	sum := sha512.Sum512(data)
	return "sha512-" + base64.StdEncoding.EncodeToString(sum[:])
}

func TestCandidatePackageCapturesPublishTimes(t *testing.T) {
	data := []byte(`{"name":"example","versions":{"1.0.0":{},"1.0.1":{},"1.0.2":{}},` +
		`"time":{"1.0.0":"2026-06-09T16:00:00.250+02:00","1.0.1":"yesterday","modified":"2026-06-10T00:00:00Z"}}`)
	record := readCandidatePackage(data, "example", time.Time{})
	if got := record.Releases["1.0.0"].Published; got != "2026-06-09T14:00:00.25Z" {
		t.Fatalf("published = %q", got)
	}
	if record.Releases["1.0.1"].Published != "" || record.Releases["1.0.2"].Published != "" {
		t.Fatalf("invalid or missing time must stay empty: %+v", record.Releases)
	}
}

// A record cached by a build that did not read publish times is refetched online and
// expired offline, so the release-age rule never runs on missing times.
func TestCandidateCacheWithoutPublishTimesIsRefreshed(t *testing.T) {
	const document = `{"name":"example","versions":{"1.0.0":{}},"time":{"1.0.0":"2026-01-01T00:00:00Z"}}`
	requests := 0
	transport := stubTransport(func(*http.Request) (*http.Response, error) {
		requests++
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(document))}, nil
	})
	warm := NewCandidateClient(candidateNow, time.Hour, false, transport, CandidateSnapshot{})
	fresh := warm.Package(t.Context(), "example", true)
	if !fresh.PublishTimesRead || fresh.Releases["1.0.0"].Published != "2026-01-01T00:00:00Z" {
		t.Fatalf("fresh record = %+v", fresh)
	}
	old := warm.Snapshot()
	record := old.Packages["example"]
	record.PublishTimesRead = false
	old.Packages["example"] = record
	online := NewCandidateClient(candidateNow.Add(time.Minute), time.Hour, false, transport, old)
	if got := online.Package(t.Context(), "example", true); requests != 2 || !got.PublishTimesRead {
		t.Fatalf("old cache was reused online: requests=%d record=%+v", requests, got)
	}
	offline := NewCandidateClient(candidateNow.Add(time.Minute), time.Hour, true, transport, old)
	if got := offline.Package(t.Context(), "example", true); got.Reason != "metadata_expired" || requests != 2 {
		t.Fatalf("old cache offline: requests=%d record=%+v", requests, got)
	}
}
