package cli

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// The vendored fixture: zv-tool 1.0.0 depends on zv-owner 1.0.0, which vendors the affected
// zv-x 1.0.0. zv-tool 1.1.0 moves to zv-owner 2.0.0, whose published archive vendors zv-x 1.1.0.
const vendoredTarball = "https://registry.npmjs.org/zv-owner/-/zv-owner-2.0.0.tgz"

func vendoredArchive(t *testing.T) []byte {
	t.Helper()
	var data bytes.Buffer
	gz := gzip.NewWriter(&data)
	writer := tar.NewWriter(gz)
	for path, body := range map[string]string{
		"package/package.json":                   `{"name":"zv-owner","version":"2.0.0","dependencies":{"zv-x":"1.1.0"},"bundleDependencies":["zv-x"]}`,
		"package/node_modules/zv-x/package.json": `{"name":"zv-x","version":"1.1.0"}`,
	} {
		if err := writer.WriteHeader(&tar.Header{Name: path, Mode: 0o644, Typeflag: tar.TypeReg, Size: int64(len(body))}); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(writer, body); err != nil {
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

// vendoredTarget writes the fixture target and returns it with an environment whose registry
// serves the packuments and, through archives, counts every archive request.
func vendoredTarget(t *testing.T, dir string, archives *atomic.Int32) (string, Env) {
	t.Helper()
	fakeTools(t, "npm")
	target := filepath.Join(dir, "target")
	resolved := func(name, version string) string {
		return "https://registry.npmjs.org/" + name + "/-/" + name + "-" + version + ".tgz"
	}
	packages := map[string]any{
		"": map[string]any{"name": "zv-fixture", "version": "1.0.0", "dependencies": map[string]string{"zv-tool": "^1.0.0"}},
		"node_modules/zv-tool": map[string]any{"version": "1.0.0", "resolved": resolved("zv-tool", "1.0.0"),
			"dependencies": map[string]string{"zv-owner": "^1.0.0"}},
		"node_modules/zv-owner": map[string]any{"version": "1.0.0", "resolved": resolved("zv-owner", "1.0.0"),
			"dependencies": map[string]string{"zv-x": "1.0.0"}, "bundleDependencies": []string{"zv-x"}},
		"node_modules/zv-owner/node_modules/zv-x": map[string]any{"version": "1.0.0", "inBundle": true},
	}
	lock, _ := json.Marshal(map[string]any{"name": "zv-fixture", "version": "1.0.0", "lockfileVersion": 3, "packages": packages})
	put(t, filepath.Join(target, "package.json"), []byte(`{"name":"zv-fixture","version":"1.0.0","dependencies":{"zv-tool":"^1.0.0"}}`))
	put(t, filepath.Join(target, "package-lock.json"), lock)
	put(t, filepath.Join(target, "index.js"), []byte("const tool = require('zv-tool');\n"))
	native, _ := json.Marshal(map[string]any{"auditReportVersion": 2, "vulnerabilities": map[string]any{"zv-x": map[string]any{
		"name": "zv-x", "isDirect": false, "severity": "high", "range": "<1.1.0", "fixAvailable": true,
		"nodes": []string{"node_modules/zv-owner/node_modules/zv-x"},
		"via":   []any{map[string]any{"source": 300, "name": "zv-x", "title": "Fixture advisory", "severity": "high", "range": "<1.1.0"}}}},
		"metadata": map[string]any{"vulnerabilities": map[string]int{"high": 1, "total": 1}}})
	put(t, filepath.Join(target, "all.json"), native)
	put(t, filepath.Join(target, "prod.json"), native)
	archive := vendoredArchive(t)
	sum := sha512.Sum512(archive)
	integrity := "sha512-" + base64.StdEncoding.EncodeToString(sum[:])
	env := testEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		// Every archive request is counted, whatever the package.
		if strings.Contains(req.URL.Path, "/-/") || strings.HasSuffix(req.URL.Path, ".tgz") {
			archives.Add(1)
			if req.URL.String() != vendoredTarball {
				return &http.Response{StatusCode: 404, Body: http.NoBody}, nil
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(archive))}, nil
		}
		name := strings.TrimPrefix(req.URL.Path, "/")
		release := func(version string, deps map[string]string, bundled ...string) map[string]any {
			r := map[string]any{"name": name, "version": version, "dependencies": deps, "dist": map[string]string{"tarball": resolved(name, version)}}
			if len(bundled) > 0 {
				r["bundleDependencies"] = bundled
			}
			return r
		}
		var versions map[string]any
		switch name {
		case "zv-tool":
			versions = map[string]any{"1.0.0": release("1.0.0", map[string]string{"zv-owner": "^1.0.0"}),
				"1.1.0": release("1.1.0", map[string]string{"zv-owner": "^2.0.0"})}
		case "zv-owner":
			newer := release("2.0.0", map[string]string{"zv-x": "1.1.0"}, "zv-x")
			newer["dist"] = map[string]string{"tarball": vendoredTarball, "integrity": integrity}
			versions = map[string]any{"1.0.0": release("1.0.0", map[string]string{"zv-x": "1.0.0"}, "zv-x"), "2.0.0": newer}
		case "zv-x":
			versions = map[string]any{"1.0.0": release("1.0.0", map[string]string{}), "1.1.0": release("1.1.0", map[string]string{})}
		default:
			return &http.Response{StatusCode: 404, Body: http.NoBody}, nil
		}
		data, _ := json.Marshal(map[string]any{"name": name, "versions": versions})
		return releaseReply(data)
	})
	return target, env
}

func vendoredCompanion(t *testing.T, out string) facts.ProjectCandidates {
	t.Helper()
	var doc struct {
		Candidates []facts.ProjectCandidates `json:"candidates"`
	}
	if err := json.Unmarshal(get(t, filepath.Join(out, companionName)), &doc); err != nil {
		t.Fatal(err)
	}
	return doc.Candidates[0]
}

// AC7: raw replay is byte-exact with and without saved archive evidence.
func TestVendoredRawReplay(t *testing.T) {
	dir := t.TempDir()
	var archives atomic.Int32
	target, env := vendoredTarget(t, dir, &archives)
	for _, inspect := range []bool{false, true} {
		out := filepath.Join(dir, "out-"+map[bool]string{false: "plain", true: "inspected"}[inspect])
		args := []string{"--no-cache"}
		if inspect {
			args = append(args, "--inspect-artifacts")
		}
		recommendationRun(t, env, target, out, args...)
		project := vendoredCompanion(t, out)
		if len(project.Vendored) != 1 {
			t.Fatalf("vendored groups: %+v", project.Vendored)
		}
		group := project.Vendored[0]
		want := "owner_updated_unverified"
		if inspect {
			want = "owner_updated_verified"
		}
		if group.Outcome != want {
			t.Fatalf("inspect %v: outcome %s, want %s: %+v", inspect, group.Outcome, want, group)
		}
		covered := slices.Contains(project.Plan.Covered, "node_modules/zv-owner/node_modules/zv-x")
		if covered != inspect {
			t.Fatalf("inspect %v: covered %v", inspect, covered)
		}
		replayExact(t, testEnv(), out, filepath.Join(dir, "replay-"+filepath.Base(out)))
		markdown := string(get(t, filepath.Join(out, digestName)))
		condition := "Vendored contents: not inspected"
		if inspect {
			condition = "Vendored contents: inspected, 1 archive"
		}
		if !strings.Contains(markdown, condition) {
			t.Fatalf("run conditions lack %q:\n%s", condition, markdown)
		}
		if !inspect && !strings.Contains(markdown, "| `res:.:vendored:zv-owner` |") {
			t.Fatalf("the open group has no Left open line:\n%s", markdown)
		}
	}
	if archives.Load() != 1 {
		t.Fatalf("archive requests: %d, want 1", archives.Load())
	}
}

// AC7: no archive is requested unless --inspect-artifacts is set.
func TestVendoredNoArchiveRequests(t *testing.T) {
	dir := t.TempDir()
	var archives atomic.Int32
	target, env := vendoredTarget(t, dir, &archives)
	recommendationRun(t, env, target, filepath.Join(dir, "out"), "--no-cache")
	if archives.Load() != 0 {
		t.Fatalf("an archive was requested without --inspect-artifacts: %d", archives.Load())
	}
	project := vendoredCompanion(t, filepath.Join(dir, "out"))
	entry := project.Plan.Remaining[slices.IndexFunc(project.Plan.Remaining, func(c facts.RecommendationCopy) bool {
		return c.Location == "node_modules/zv-owner/node_modules/zv-x"
	})]
	if entry.Reason != "vendored_owner_update_unverified" || len(entry.NextSteps) != 1 || entry.NextSteps[0].Verify != "inspect-artifacts" {
		t.Fatalf("unverified owner upgrade: %+v", entry)
	}
}
