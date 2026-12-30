package cli

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/parse/python"
)

// sourcePyPI gives the releases of setPyPI a real source archive with the list of needs that lists has for them.
type sourcePyPI struct {
	*setPyPI
	lists map[string]string // by name@version
	mu    sync.Mutex
	files []string // the archives and metadata files that were asked
}

func (p *sourcePyPI) archive(name, version string) []byte {
	var out bytes.Buffer
	gz := gzip.NewWriter(&out)
	w := tar.NewWriter(gz)
	if list, stated := p.lists[name+"@"+version]; stated {
		_ = w.WriteHeader(&tar.Header{Name: name + "-" + version + "/" + name + ".egg-info/requires.txt", Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(list))})
		_, _ = io.WriteString(w, list)
	}
	_ = w.Close()
	_ = gz.Close()
	return out.Bytes()
}

func (p *sourcePyPI) RoundTrip(req *http.Request) (*http.Response, error) {
	parts := strings.Split(strings.Trim(req.URL.Path, "/"), "/")
	if req.URL.Host == "files.pythonhosted.org" {
		p.mu.Lock()
		p.files = append(p.files, parts[1]+" "+parts[3])
		p.mu.Unlock()
		if strings.HasSuffix(req.URL.Path, ".tar.gz") {
			return releaseReply(p.archive(parts[1], parts[2]))
		}
	}
	response, err := p.setPyPI.RoundTrip(req)
	if err != nil || req.URL.Host != "pypi.org" || len(parts) != 4 || response.StatusCode != http.StatusOK {
		return response, err
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(p.archive(parts[1], parts[2]))
	return releaseReply(bytes.ReplaceAll(body, []byte(strings.Repeat("b", 64)), []byte(hex.EncodeToString(sum[:]))))
}

// sourceRun audits one requirements file.
func sourceRun(t *testing.T, p *sourcePyPI, at time.Time, runtime string, pins []string, extra ...string) string {
	t.Helper()
	target, out, report := filepath.Join(t.TempDir(), "target"), filepath.Join(t.TempDir(), "out"), filepath.Join(t.TempDir(), "pip.json")
	text := []byte(strings.Join(pins, "\n") + "\n")
	put(t, filepath.Join(target, ".python-version"), []byte(runtime+"\n"))
	put(t, filepath.Join(target, "requirements.txt"), text)
	rows := []any{}
	for _, pin := range python.FlatEntries("requirements.txt", text) {
		vulns := []any{}
		if fix := p.Fixes[pin.Name]; fix != "" {
			vulns = append(vulns, map[string]any{"id": "GHSA-2222-3333-4444", "fix_versions": []string{fix}})
		}
		rows = append(rows, map[string]any{"name": pin.Name, "version": pin.Version, "vulns": vulns})
	}
	data, err := json.Marshal(map[string]any{"dependencies": rows, "fixes": []any{}})
	if err != nil {
		t.Fatal(err)
	}
	put(t, report, data)
	env := testEnv()
	env.Now = func() time.Time { return at }
	env.publicPyPIDefaults = func(string) bool { return true }
	env.advisoryTransport, env.packageTransport = p, p
	args := append([]string{"ingest", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--pip-all", ".::requirements.txt=" + report}, extra...)
	if got := invoke(ownEnv(t, env), args...); got.code != 0 && got.code != 3 {
		t.Fatalf("exit %d\n%s", got.code, got.stderr)
	}
	return out
}

// sourcePins are the pins of the runs with sourceMade.
var sourcePins = []string{"a==1", "b==1", "c==1"}

// sourceMade has c without a wheel. Its archive states list, or nothing when list is "-".
func sourceMade(list string) *sourcePyPI {
	p := &sourcePyPI{setPyPI: made(), lists: map[string]string{}}
	p.Releases["c@1"] = setRelease{Published: "2026-01-01"}
	if list != "-" {
		p.lists["c@1"] = list
	}
	return p
}

// The list in a source archive decides like the needs of a wheel: what refuses the fix keeps it out and is named.
// A replay asks nothing and says the same. A release with a wheel is not asked for its archive.
func TestSourceArchiveDecides(t *testing.T) {
	parallel(t)
	fakeTools(t)
	for name, tc := range map[string]struct {
		list, set string
		says      []string
		lacks     []string
	}{
		"it refuses the fix": {"a==1\n", "none no_fix_fits; without a [c 1 ==1]",
			[]string{"No set of versions fits together with any of the fixes.", "With a 2 no set fits together: c 1 needs a ==1."}, []string{"could not check"}},
		"it accepts the fix": {"a>=1\n[test]\nd\n", "found; fix a 2; needed b 2; not checked c source_needs",
			[]string{"As far as Audit could read, these versions fit together on Python 3.13. Audit read what c 1 needs, but the package manager has to build it on Python 3.13, which can fail. Take them together or not at all.",
				"Fixes the one vulnerable package, if the package manager accepts the set",
				"Audit read what c 1 needs, but the package manager has to build it: it has no wheel, and a build can need something else than its source states.",
				"The new versions were compared with what the packages of the set ask for, as far as Audit could read it."},
			[]string{"could not check", "does not know what c"}},
		"it has no list": {"-", "found; fix a 2; needed b 2; not checked c no_wheel",
			[]string{"because of c 1, which Audit could not check.",
				"Audit does not know what c 1 needs: it has no wheel. Its source archive does not have one clear list of its needs."}, []string{"Audit read what"}},
	} {
		p := sourceMade(tc.list)
		out := sourceRun(t, p, setNow(), "3.13", sourcePins)
		if got := setText(t, out); got != tc.set {
			t.Errorf("%s: %s", name, got)
		}
		if want := []string{"c c-1.tar.gz"}; !slices.Equal(p.files, want) {
			t.Errorf("%s: asked for %q", name, p.files)
		}
		page := setPage(t, out)
		for _, text := range tc.says {
			if !strings.Contains(page, text) {
				t.Errorf("%s: the page lacks %q: %s", name, text, page)
			}
		}
		for _, text := range tc.lacks {
			if strings.Contains(page, text) {
				t.Errorf("%s: the page says %q", name, text)
			}
		}
		again := filepath.Join(t.TempDir(), "again")
		if got := invoke(ownEnv(t, replayEnv(t, setNow())), "ingest", "--raw", filepath.Join(out, "raw"), "--out", again); got.code != 0 && got.code != 3 {
			t.Fatalf("%s: exit %d\n%s", name, got.code, got.stderr)
		}
		for _, file := range []string{"remediation-plan.json", "remediation-plan.html", "findings.json"} {
			if !bytes.Equal(get(t, filepath.Join(out, file)), get(t, filepath.Join(again, file))) {
				t.Errorf("%s: the replay changed %s", name, file)
			}
		}
	}
}

// The archives of a public sample, with what they stated on 2026-12-30: one of them refuses a fix. pip refused the
// set that Audit gave without them.
func TestSourceArchivesOfASample(t *testing.T) {
	parallel(t)
	fakeTools(t)
	p, more := &sourcePyPI{setPyPI: readSetPyPI(t, "dvga")}, readSetPyPI(t, "dvga-sources")
	maps.Copy(p.Releases, more.Releases)
	maps.Copy(p.Indexes, more.Indexes)
	var stated struct{ Lists map[string]string }
	if err := json.Unmarshal(get(t, filepath.Join("../testdata/python-set", "dvga-sources.json")), &stated); err != nil {
		t.Fatal(err)
	}
	p.lists = stated.Lists
	out := sourceRun(t, p, setNow(), "3.10", p.Requirements)
	got := setText(t, out)
	const want = "; without pyjwt [flask-graphql-auth 1.3.3 ==2.0.1]; not checked flask-graphql source_needs; not checked flask-graphql-auth source_needs; " +
		"not checked graphql-server-core source_needs; not checked promise source_needs"
	if !strings.Contains(got, want) || strings.Contains(got, "fix pyjwt") {
		t.Errorf("the set: %s", got)
	}
}

// What a file states is asked once for each cache, whatever the age of the answer, unless the user sets an age or
// uses no cache.
func TestSourceArchiveIsAskedOnce(t *testing.T) {
	parallel(t)
	fakeTools(t)
	p, cache := sourceMade("a>=1\n"), filepath.Join(t.TempDir(), "cache")
	p.Releases["b@2"] = setRelease{Needs: []string{}, Wheels: []string{"py3-none"}, Published: "2026-01-01", Beside: true}
	for _, tc := range []struct {
		name  string
		later time.Duration
		flags []string
		asked int
	}{
		{"the first run", 0, nil, 2},
		{"after a month", 30 * 24 * time.Hour, nil, 0},
		{"an age of the user", 30 * 24 * time.Hour, []string{"--max-age", "48h"}, 2},
		{"no age", 30 * 24 * time.Hour, []string{"--max-age", "0"}, 2},
	} {
		p.files = nil
		out := sourceRun(t, p, setNow().Add(tc.later), "3.13", sourcePins, append([]string{"--cache-dir", cache}, tc.flags...)...)
		if len(p.files) != tc.asked {
			t.Errorf("%s: asked for %q", tc.name, p.files)
		}
		if got := setText(t, out); got != "found; fix a 2; needed b 2; not checked c source_needs" {
			t.Errorf("%s: %s", tc.name, got)
		}
	}
	p.files = nil
	if sourceRun(t, p, setNow(), "3.13", sourcePins, "--no-cache"); len(p.files) != 2 {
		t.Errorf("without a cache: asked for %q", p.files)
	}
}
