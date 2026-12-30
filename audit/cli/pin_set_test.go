package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	python "github.com/zazzcode/zazzles/audit/internal/parse/python"
)

// setPyPI answers as PyPI, its file server and OSV do, and records each address.
type setPyPI struct {
	Requirements []string
	Fixes        map[string]string
	Releases     map[string]setRelease            // by name@version
	Indexes      map[string]map[string]setRelease // more releases, without their needs

	affected map[string][]string // versions by name that OSV names
	fail     string              // the part of an address that gets no answer
	private  bool                // the machine's pip is set to another index
	digest   string              // instead of the SHA-256 of the metadata files
	mu       sync.Mutex
	asked    []string
}

type setRelease struct {
	Needs     []string
	Python    string
	Wheels    []string
	Published string
	// Beside marks needs that only the metadata file beside the wheel states.
	Beside bool
	Yanked bool
}

func readSetPyPI(t *testing.T, sample string) *setPyPI {
	t.Helper()
	p := &setPyPI{}
	if err := json.Unmarshal(get(t, filepath.Join("../testdata/python-set", sample+".json")), p); err != nil {
		t.Fatal(err)
	}
	return p
}

func (p *setPyPI) RoundTrip(req *http.Request) (*http.Response, error) {
	address := req.URL.String()
	p.mu.Lock()
	p.asked = append(p.asked, address)
	p.mu.Unlock()
	parts := strings.Split(strings.Trim(req.URL.Path, "/"), "/")
	switch {
	case p.fail != "" && strings.Contains(address, p.fail):
		return releaseStatus(503)
	case address == "https://api.osv.dev/v1/query":
		return p.advisories(req)
	case req.URL.Host == "files.pythonhosted.org":
		return releaseReply([]byte(p.metadata(parts[1], parts[2])))
	case req.URL.Host != "pypi.org":
		return releaseStatus(404)
	case parts[0] == "simple":
		return p.index(parts[1])
	case len(parts) == 4:
		return p.release(parts[1], parts[2])
	}
	files := map[string]any{}
	for version, release := range p.versions(parts[1]) {
		files[version] = p.files(parts[1], version, release)
	}
	return setReply(map[string]any{"info": map[string]any{"name": parts[1]}, "releases": files})
}

func setReply(document any) (*http.Response, error) {
	data, err := json.Marshal(document)
	if err != nil {
		return nil, err
	}
	return releaseReply(data)
}

func (p *setPyPI) versions(name string) map[string]setRelease {
	out := maps.Clone(p.Indexes[name])
	if out == nil {
		out = map[string]setRelease{}
	}
	for key, release := range p.Releases {
		if of, version, _ := strings.Cut(key, "@"); of == name {
			out[version] = release
		}
	}
	return out
}

// files lists a wheel for each tag, and an sdist, so that the evaluation leaves the needs open.
func (p *setPyPI) files(name, version string, release setRelease) []map[string]any {
	stem := strings.ReplaceAll(name, "-", "_") + "-" + version
	sum := sha256.Sum256([]byte(p.metadata(name, version)))
	digest := hex.EncodeToString(sum[:])
	if p.digest != "" {
		digest = p.digest
	}
	files := []map[string]any{}
	for _, file := range append(slices.Clone(release.Wheels), "") {
		full := map[string]any{"filename": stem + ".tar.gz", "digests": map[string]string{"sha256": strings.Repeat("b", 64)}, "core-metadata": false}
		if file != "" {
			full["filename"], full["core-metadata"] = stem+"-"+file+"-any.whl", map[string]string{"sha256": digest}
		}
		full["yanked"], full["url"] = release.Yanked, "https://files.pythonhosted.org/packages/"+name+"/"+version+"/"+full["filename"].(string)
		full["upload_time_iso_8601"], full["requires_python"] = release.Published+"T10:00:00.123456Z", release.Python
		files = append(files, full)
	}
	return files
}

func (p *setPyPI) metadata(name, version string) string {
	text := "Metadata-Version: 2.1\nName: " + name + "\nVersion: " + version + "\n"
	for _, need := range p.Releases[name+"@"+version].Needs {
		text += "Requires-Dist: " + need + "\n"
	}
	return text + "\nRequires-Dist: this is the description\n"
}

func (p *setPyPI) release(name, version string) (*http.Response, error) {
	release, ok := p.Releases[name+"@"+version]
	if !ok {
		return releaseStatus(503)
	}
	info := map[string]any{"name": name, "version": version, "requires_dist": release.Needs, "requires_python": release.Python}
	if release.Beside || release.Wheels == nil {
		info["requires_dist"] = nil
	}
	return setReply(map[string]any{"info": info, "urls": p.files(name, version, release)})
}

func (p *setPyPI) index(name string) (*http.Response, error) {
	versions, files := p.versions(name), []any{}
	for _, version := range slices.Sorted(maps.Keys(versions)) {
		for _, file := range p.files(name, version, versions[version]) {
			files = append(files, map[string]any{"filename": file["filename"], "requires-python": file["requires_python"],
				"upload-time": file["upload_time_iso_8601"], "yanked": file["yanked"]})
		}
	}
	return setReply(map[string]any{"name": name, "versions": slices.Sorted(maps.Keys(versions)), "files": files})
}

func (p *setPyPI) advisories(req *http.Request) (*http.Response, error) {
	var query struct{ Package struct{ Name string } }
	if err := json.NewDecoder(req.Body).Decode(&query); err != nil {
		return nil, err
	}
	name := query.Package.Name
	p.mu.Lock()
	p.asked = append(p.asked, "advisories of "+name)
	p.mu.Unlock()
	if len(p.affected[name]) == 0 {
		return releaseReply([]byte("{}"))
	}
	return setReply(map[string]any{"vulns": []any{map[string]any{"id": "GHSA-5555-6666-7777", "affected": []any{
		map[string]any{"package": map[string]string{"name": name, "ecosystem": "PyPI"}, "versions": p.affected[name]}}}}})
}

const setHash = " --hash=sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

var setNow = func() time.Time { return time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC) }

// setRun ingests requirements files, each folder as a project. Each pin with a fix in p has an advisory with that fix.
func setRun(t *testing.T, p *setPyPI, files map[string]string, extra ...string) (string, Env) {
	t.Helper()
	target, out := filepath.Join(t.TempDir(), "target"), filepath.Join(t.TempDir(), "out")
	args := []string{"ingest", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts"}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		put(t, filepath.Join(target, name), []byte(files[name]))
		if !strings.HasPrefix(filepath.Base(name), "requirements") {
			continue
		}
		rows := []any{}
		// The audit tool reports the pins of an included file too.
		text := strings.NewReplacer(setHash, "", "\\\n", "").Replace(files[name] + files["base.txt"])
		for _, pin := range python.FlatEntries(name, []byte(text)) {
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
		report := filepath.Join(t.TempDir(), "pip.json")
		put(t, report, data)
		args = append(args, "--pip-all", filepath.Dir(name)+"::"+filepath.Base(name)+"="+report)
	}
	env := testEnv()
	env.Now = setNow
	env.publicPyPIDefaults = func(string) bool { return !p.private }
	env.advisoryTransport, env.packageTransport = p, p
	// Exit 3 reports the lines that were not audited.
	if got := invoke(ownEnv(t, env), append(args, extra...)...); got.code != 0 && got.code != 3 {
		t.Fatalf("exit %d\n%s", got.code, got.stderr)
	}
	return out, env
}

// setText writes the answer of a run in one line.
func setText(t *testing.T, out string) string {
	t.Helper()
	set := bundleFindings(t, out).Projects[0].PinSet
	if set == nil {
		return "absent"
	}
	text := strings.Join(strings.Fields(set.Status+" "+set.Reason+" "+set.Package+" "+set.Release+" "+set.File), " ")
	if set.Line > 0 {
		text += fmt.Sprintf(":%d", set.Line)
	}
	for _, c := range set.Changes {
		if text += "; " + c.Why + " " + c.Package + " " + c.To; !c.Clear {
			text += " (" + c.Reason + ")"
		}
	}
	for _, l := range set.LeftOut {
		text += strings.TrimSuffix("; without "+l.Package+" "+l.Reason, " ")
		for _, b := range l.By {
			text += " [" + strings.Join(strings.Fields(b.Package+" "+b.Release+" "+b.Of+" "+b.Range+" "+b.Problem), " ") + "]"
		}
	}
	for _, n := range set.NotChecked {
		text += "; not checked " + strings.Join(strings.Fields(n.Package+" "+n.File+" "+n.Reason), " ")
	}
	return text
}

// checkAddresses fails when a run asked for a wheel, for the source archive of a release that has a wheel, or for
// the same document twice.
func checkAddresses(t *testing.T, p *setPyPI) {
	t.Helper()
	seen := map[string]bool{}
	for _, address := range p.asked {
		parts := strings.Split(address, "/")
		if strings.HasSuffix(address, ".whl") || strings.HasSuffix(address, ".zip") || strings.HasSuffix(address, ".tar.gz") && len(p.Releases[parts[4]+"@"+parts[5]].Wheels) > 0 {
			t.Errorf("an archive was requested: %s", address)
		}
		if seen[address] && !strings.Contains(address, "osv.dev") {
			t.Errorf("requested twice: %s", address)
		}
		seen[address] = true
	}
}

// The files of three public sample applications and of an older Flask project, with PyPI's answers of 2026-12-29
// and 2026-12-30.
func TestPinSetSamples(t *testing.T) {
	parallel(t)
	started := fakeTools(t, "pip", "pip3", "pip-audit", "python", "python3", "uv")
	const dvga = "; fix certifi 2026.10.18; fix flask 3.1.3; fix gevent %s; fix h11 0.16.0; fix idna 3.15; fix jinja2 3.1.6; fix pyjwt 2.15.0; fix pytest 9.0.3" +
		"; fix python-engineio 4.13.2; fix python-socketio 5.16.2; fix requests 2.33.0; fix urllib3 2.8.0; fix werkzeug 3.1.9" +
		"%s; needed itsdangerous 2.2.0; needed pluggy 1.5.0; needed simple-websocket 0.10.0" +
		"; not checked flask-graphql no_wheel; not checked flask-graphql-auth no_wheel; not checked graphql-server-core no_wheel"
	for _, tc := range []struct{ sample, python, want string }{
		{"threatbyte", "3.13.3", "found; fix flask 3.1.3; fix pyjwt 2.15.0; fix requests 2.33.0; fix werkzeug 3.1.9"},
		{"threatbyte", "3.9", "found; fix flask 3.1.3; fix pyjwt 2.15.0; fix werkzeug 3.1.9; without requests [requests 2.33.0 Python >=3.10]"},
		{"capital", "3.9.10", "found; fix fastapi 0.109.1; fix pydantic 1.10.13; fix pyjwt 2.15.0; not checked pypika no_wheel; not checked slugify no_wheel"},
		{"dvga", "3.10", "found" + fmt.Sprintf(dvga, "23.9.0", "") + "; not checked promise no_wheel; not checked flask-sockets requirements.txt address"},
		{"dvga", "3.13", "found" + fmt.Sprintf(dvga, "24.10.1", "; needed greenlet 3.1.1") + "; not checked markupsafe no_wheel_for_python; not checked promise no_wheel" +
			"; not checked sqlalchemy no_wheel_for_python; not checked zope-interface no_wheel_for_python; not checked flask-sockets requirements.txt address"},
		// Two pins of today have no wheel and move.
		{"flask-1", "3.9", "found; fix flask 3.1.3; fix jinja2 3.1.6; fix werkzeug 3.1.9; needed click 8.1.3; needed itsdangerous 2.2.0; needed markupsafe 2.1.1" +
			"; without requests [requests 2.33.0 Python >=3.10]"},
	} {
		p := readSetPyPI(t, tc.sample)
		out, _ := setRun(t, p, map[string]string{".python-version": tc.python + "\n", "requirements.txt": strings.Join(p.Requirements, "\n") + "\n"})
		if got := setText(t, out); got != tc.want {
			t.Errorf("%s on %s:\ngot  %s\nwant %s", tc.sample, tc.python, got, tc.want)
		}
		checkAddresses(t, p)
	}
	if log, err := os.ReadFile(started); err == nil {
		t.Errorf("a program was started: %s", log)
	}
}

// made is a small PyPI: a has the fix 2, which needs b 2.
func made() *setPyPI {
	release := func(needs ...string) setRelease {
		return setRelease{Needs: append([]string{}, needs...), Wheels: []string{"py3-none"}, Published: "2026-01-01"}
	}
	return &setPyPI{Fixes: map[string]string{"a": "2"}, Releases: map[string]setRelease{
		"a@1": release("b"), "a@2": release("b>=2"), "b@1": release(), "b@2": release(), "b@3": release()}}
}

// What a file has decides whether Audit asks PyPI, and what it can say.
func TestPinSetFiles(t *testing.T) {
	parallel(t)
	started := fakeTools(t, "pip", "pip3", "pip-audit", "python", "python3", "uv")
	const moved = "found; fix a 2; needed b 2"
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"pins", map[string]string{"requirements.txt": "a==1\nb==1\n"}, moved},
		{"another index", map[string]string{"requirements.txt": "--index-url https://packages.example.com/simple\na==1\nb==1\n"}, "not_known not_public"},
		{"one more index", map[string]string{"requirements.txt": "--extra-index-url https://packages.example.com/simple\na==1\nb==1\n"}, "not_known not_public"},
		{"--find-links", map[string]string{"requirements.txt": "--find-links https://packages.example.com/\na==1\nb==1\n"}, "not_known not_public"},
		{"--no-index", map[string]string{"requirements.txt": "--no-index\na==1\nb==1\n"}, "not_known not_public"},
		{"--trusted-host", map[string]string{"requirements.txt": "--trusted-host packages.example.com\na==1\nb==1\n"}, "not_known not_public"},
		{"a pip.conf", map[string]string{"pip.conf": "", "requirements.txt": "a==1\nb==1\n"}, "not_known not_public"},
		{"another index in another file", map[string]string{"requirements.txt": "a==1\nb==1\n", "requirements-dev.txt": "-i https://packages.example.com/simple\nb==1\n"}, "not_known not_public"},
		{"an address", map[string]string{"requirements.txt": "a==1\nb==1\ngit+https://github.com/example/c@main\n"}, moved + "; not checked c requirements.txt address"},
		{"an address with a name", map[string]string{"requirements.txt": "a==1\nb==1\nc @ https://example.com/c.zip\n"}, moved + "; not checked c requirements.txt address"},
		{"an address of the package with the fix", map[string]string{"requirements.txt": "a==1\nb==1\na @ https://example.com/a.zip\n"},
			"not_known address a; without a address; not checked a requirements.txt address"},
		{"an address under a condition that is false", map[string]string{"requirements.txt": "a==1; python_version >= \"3.8\"\nb==1\na @ https://example.com/a.zip ; python_version < \"3.8\"\n" +
			"-e git+https://github.com/example/c@main#egg=c ; python_version < \"3.8\"\nhttps://example.com/d.zip ; python_version < \"3.8\"\n./local ; python_version < \"3.8\"\n"}, moved},
		{"an address under a condition that is not decided", map[string]string{"requirements.txt": "a==1\nb==1\na @ https://example.com/a.zip ; sys_platform == \"win32\"\n"},
			"not_known address a; without a address; not checked a requirements.txt address"},
		{"-e and a path", map[string]string{"requirements.txt": "a==1\n-e .\nb==1\n./local\n"}, moved + "; not checked requirements.txt address; not checked requirements.txt address"},
		{"a line without an exact version", map[string]string{"requirements.txt": "a==1\nb>=1\n"}, "found; fix a 2"},
		{"a name that only a line has", map[string]string{"requirements.txt": "a==1\nb==1\nacme-internal\nAcme_Other>=2,<3\n"},
			moved + "; not checked acme-internal requirements.txt no_exact_version; not checked acme-other requirements.txt no_exact_version"},
		{"a line and a pin in a constraints file", map[string]string{"requirements.txt": "a==1\nb\n-c constraints.txt\n", "constraints.txt": "b==1\nacme-internal<3\n"}, moved},
		{"such a line that does not fit", map[string]string{"requirements.txt": "a==1\nb<2\n"}, "none no_fix_fits; without a [b <2] [a 2 b >=2]; not checked b requirements.txt no_exact_version"},
		{"an include that is not there", map[string]string{"requirements.txt": "a==1\n-r more.txt\nb==1\n"}, "not_known include_unread requirements.txt:2"},
		{"two versions of one package", map[string]string{"requirements.txt": "a==1\nb==1\n", "requirements-dev.txt": "# tools\nb==2\n"}, "not_known two_versions b requirements.txt:2"},
		{"the same version twice", map[string]string{"requirements.txt": "a==1\nb==1\n", "requirements-dev.txt": "b==1.0\n"}, moved},
		{"hashes", map[string]string{"requirements.txt": "a==1" + setHash + "\nb==1" + setHash + "  # note\n"}, moved},
		// Audit does not join continued lines.
		{"hashes on lines of their own", map[string]string{"requirements.txt": "a==1 \\\n   " + setHash + "\nb==1\n"}, "not_known line_continued requirements.txt:1"},
		{"a line that cannot be read", map[string]string{"requirements.txt": "a==1\nb===1\n"}, "not_known line_unread b requirements.txt:2"},
		{"an include and a constraint", map[string]string{"requirements.txt": "-r base.txt\n-c constraints.txt\n", "base.txt": "a==1\n", "constraints.txt": "b==1\nd==1\n"}, moved},
		{"a condition that is false", map[string]string{"requirements.txt": "a==1\nb==1; python_version < '3.8'\n"}, "found; fix a 2"},
		{"no pin with a fix", map[string]string{"requirements.txt": "b==1\n"}, "absent"},
		{"no version of Python", map[string]string{".python-version": "", "requirements.txt": "a==1\nb==1\n"}, "not_known python_unknown"},
	} {
		if _, stated := tc.files[".python-version"]; !stated {
			tc.files[".python-version"] = "3.12.4\n"
		}
		p := made()
		_, p.private = tc.files["pip.conf"]
		out, _ := setRun(t, p, tc.files)
		if got := setText(t, out); got != tc.want {
			t.Errorf("%s:\ngot  %s\nwant %s", tc.name, got, tc.want)
		}
		// The evaluation itself reads the package page of a pin whose own file is public.
		if slices.ContainsFunc(p.asked, func(address string) bool {
			return strings.Contains(tc.want, "not_public") && strings.Contains(address, "pypi") && (tc.files["requirements-dev.txt"] == "" || !strings.HasSuffix(address, "/pypi/a/json"))
		}) {
			t.Errorf("%s: requests %v", tc.name, p.asked)
		}
		if slices.ContainsFunc(p.asked, func(address string) bool { return strings.Contains(strings.ToLower(address), "acme") }) {
			t.Errorf("%s: a name that is not proven public was sent: %v", tc.name, p.asked)
		}
		checkAddresses(t, p)
	}
	if log, err := os.ReadFile(started); err == nil {
		t.Errorf("a program was started: %s", log)
	}
}

// An unknown fact never gives "none", and no pin moves to a release that must not be taken.
func TestPinSetFacts(t *testing.T) {
	parallel(t)
	fakeTools(t)
	change := func(key string, change func(*setRelease)) func(*setPyPI) {
		return func(p *setPyPI) {
			release := p.Releases[key]
			change(&release)
			p.Releases[key] = release
		}
	}
	for name, tc := range map[string]struct {
		change func(*setPyPI)
		want   string
	}{
		"another fix, when one is not answered": {func(p *setPyPI) {
			p.Fixes["c"], p.Releases["c@1"], p.Releases["c@2"], p.fail = "2", p.Releases["b@1"], p.Releases["b@1"], "/simple/b/"
		}, "found; fix c 2; without a metadata_unavailable"},
		"needs in the metadata file": {change("a@2", func(r *setRelease) { r.Beside = true }), "found; fix a 2; needed b 2"},
		"a wrong SHA-256": {func(p *setPyPI) {
			change("a@2", func(r *setRelease) { r.Beside = true })(p)
			p.digest = strings.Repeat("0", 64)
		}, "not_known metadata_digest a 2; without a metadata_digest"},
		"the metadata file fails":     {func(p *setPyPI) { change("a@2", func(r *setRelease) { r.Beside = true })(p); p.fail = ".metadata" }, "not_known metadata_unavailable a 2; without a metadata_unavailable"},
		"the fix is not answered":     {func(p *setPyPI) { p.fail = "/a/2/json" }, "not_known metadata_unavailable a 2; without a metadata_unavailable"},
		"a pin is not answered":       {func(p *setPyPI) { p.fail = "/b/2/json" }, "not_known metadata_unavailable b 2; without a metadata_unavailable"},
		"the index is not answered":   {func(p *setPyPI) { p.fail = "/simple/b/" }, "not_known metadata_unavailable b; without a metadata_unavailable"},
		"the advisories are unknown":  {func(p *setPyPI) { p.fail = "osv.dev/v1/query" }, "not_known advisories_unavailable b; without a advisories_unavailable"},
		"a need that cannot be read":  {change("a@2", func(r *setRelease) { r.Needs = []string{"b @ https://example.com/b.zip"} }), "not_known requirements_unreadable a 2; without a requirements_unreadable"},
		"a release that is withdrawn": {change("b@2", func(r *setRelease) { r.Yanked = true }), "found; fix a 2; needed b 3"},
		"one that is too young":       {change("b@2", func(r *setRelease) { r.Published = "2026-12-30" }), "found; fix a 2; needed b 3"},
		"one with an advisory":        {func(p *setPyPI) { p.affected = map[string][]string{"b": {"2"}} }, "found; fix a 2; needed b 3"},
		"the fix has an advisory": {func(p *setPyPI) {
			p.affected, p.Releases["a@3"] = map[string][]string{"a": {"1", "2"}}, p.Releases["a@2"]
		}, "found; fix a 3; needed b 2"},
		"the fix has one, and no later release is clear": {func(p *setPyPI) { p.affected = map[string][]string{"a": {"1", "2"}} }, "none no_fix_fits; without a [a 2 known_advisory]"},
		"the fix is not compared": {func(p *setPyPI) { p.Releases["a@2"], p.fail = p.Releases["b@1"], "osv.dev/v1/query" },
			"found; fix a 2 (advisories_unavailable)"},
		"one without a wheel":        {change("b@2", func(r *setRelease) { r.Wheels = nil }), "found; fix a 2; needed b 3"},
		"one for another Python":     {change("b@2", func(r *setRelease) { r.Python = ">=3.13" }), "found; fix a 2; needed b 3"},
		"one without a wheel for it": {change("b@2", func(r *setRelease) { r.Wheels = []string{"cp39-cp39"} }), "found; fix a 2; needed b 3"},
	} {
		p, requirements := made(), "a==1\nb==1\n"
		if tc.change(p); p.Fixes["c"] != "" {
			requirements += "c==1\n"
		}
		out, _ := setRun(t, p, map[string]string{".python-version": "3.12.4\n", "requirements.txt": requirements})
		if got := setText(t, out); got != tc.want {
			t.Errorf("%s:\ngot  %s\nwant %s", name, got, tc.want)
		}
		checkAddresses(t, p)
	}
}

// A package without a release that can be taken is a saved answer like any other.
func TestPinSetReplaysWithdrawnPackage(t *testing.T) {
	parallel(t)
	fakeTools(t)
	for name, requirements := range map[string]string{"a pin that has to move": "a==1\nb==1\n", "a package that no file lists": "a==1\n"} {
		p := made()
		for _, version := range []string{"1", "2", "3"} {
			release := p.Releases["b@"+version]
			release.Yanked = true
			p.Releases["b@"+version] = release
		}
		out, _ := setRun(t, p, map[string]string{".python-version": "3.12.4\n", "requirements.txt": requirements})
		if got := setText(t, out); !strings.HasPrefix(got, "none no_fix_fits; without a [") {
			t.Errorf("%s: %s", name, got)
		}
		again := filepath.Join(t.TempDir(), "again")
		expect(t, 0, replayEnv(t, setNow()), "ingest", "--raw", filepath.Join(out, "raw"), "--out", again)
		if !bytes.Equal(get(t, filepath.Join(out, "findings.json")), get(t, filepath.Join(again, "findings.json"))) {
			t.Errorf("%s: the replay changed findings.json", name)
		}
	}
}

// A replay searches again in the saved facts, and the search changes no recommendation.
func TestPinSetReplays(t *testing.T) {
	parallel(t)
	fakeTools(t)
	for sample, python := range map[string]string{"threatbyte": "3.9", "capital": "3.9.10", "dvga": "3.10"} {
		p := readSetPyPI(t, sample)
		files := map[string]string{".python-version": python + "\n", "requirements.txt": strings.Join(p.Requirements, "\n") + "\n"}
		out, _ := setRun(t, p, files)
		again := filepath.Join(t.TempDir(), "again")
		if got := invoke(ownEnv(t, replayEnv(t, setNow())), "ingest", "--raw", filepath.Join(out, "raw"), "--out", again); got.code != 0 && got.code != 3 {
			t.Fatalf("%s: exit %d\n%s", sample, got.code, got.stderr)
		}
		if set := bundleFindings(t, out).Projects[0].PinSet; set == nil || set.Status != model.PinSetFound {
			t.Fatalf("%s: %+v", sample, set)
		}
		for _, name := range []string{"findings.json", companionName, "raw/remediation-inputs.json.gz"} {
			if !bytes.Equal(get(t, filepath.Join(out, name)), get(t, filepath.Join(again, name))) {
				t.Errorf("%s: the replay changed %s", sample, name)
			}
		}
		// Without an answer for the search, the recommendations keep their bytes.
		silent := readSetPyPI(t, sample)
		silent.fail = "/simple/"
		without, _ := setRun(t, silent, files)
		if set := bundleFindings(t, without).Projects[0].PinSet; set == nil || set.Status != model.PinSetNotKnown {
			t.Fatalf("%s: %+v", sample, set)
		}
		if !bytes.Equal(get(t, filepath.Join(out, companionName)), get(t, filepath.Join(without, companionName))) {
			t.Errorf("%s: the search changed a recommendation", sample)
		}
	}
}

// One project whose fix needs more tries than a step has keeps its other fix, and costs the next project
// nothing. Each release of x takes other releases of y, and no release of y takes the fix of u.
func TestPinSetLimitCostsOneFix(t *testing.T) {
	parallel(t)
	fakeTools(t)
	p := made()
	free := p.Releases["b@1"]
	p.Fixes["c"], p.Fixes["u"], p.Releases["c@1"], p.Releases["c@2"], p.Releases["u@1"], p.Releases["u@2"] = "2", "2", free, free, free, free
	for v := 1; v <= 110; v++ {
		x, y := free, free
		x.Needs, y.Needs = []string{fmt.Sprintf("y<=%d", v)}, []string{"u<2"}
		p.Releases[fmt.Sprintf("x@%d", v)], p.Releases[fmt.Sprintf("y@%d", v)] = x, y
	}
	out, _ := setRun(t, p, map[string]string{"one/.python-version": "3.12.4\n", "one/requirements.txt": "c==1\nu==1\nx==1\ny==1\n",
		"two/.python-version": "3.12.4\n", "two/requirements.txt": "a==1\nb==1\n"})
	projects := bundleFindings(t, out).Projects
	if len(projects) != 2 {
		t.Fatalf("%d projects", len(projects))
	}
	one, two := projects[0].PinSet, projects[1].PinSet
	if one.Status != model.PinSetFound || len(one.Changes) != 1 || one.Changes[0].Package != "c" || len(one.LeftOut) != 1 || one.LeftOut[0].Package != "u" || one.LeftOut[0].Reason != model.PinTries {
		t.Errorf("the first project: %+v", one)
	}
	if two.Status != model.PinSetFound || len(two.Changes) != 2 || len(two.LeftOut) != 0 {
		t.Errorf("the second project: %+v", two)
	}
	again := filepath.Join(t.TempDir(), "again")
	expect(t, 0, replayEnv(t, setNow()), "ingest", "--raw", filepath.Join(out, "raw"), "--out", again)
	if !bytes.Equal(get(t, filepath.Join(out, "findings.json")), get(t, filepath.Join(again, "findings.json"))) {
		t.Error("the replay changed findings.json")
	}
}

// When only a newer Python has a set and the project's own is due, the set is for the newer one.
func TestPinSetOnNewerPython(t *testing.T) {
	parallel(t)
	fakeTools(t)
	p := made()
	fix := p.Releases["a@2"]
	fix.Python = ">=3.10"
	p.Releases["a@2"] = fix
	out, _ := setRun(t, p, map[string]string{".python-version": "3.8\n", "requirements.txt": "a==1\nb==1\n"})
	set := bundleFindings(t, out).Projects[0].PinSet
	if got := setText(t, out); got != "found; fix a 2; needed b 2" || set.Python == "3.8" {
		t.Errorf("%s on %s", got, set.Python)
	}
	// What the project installs on the newer Python is not known when two lines there disagree.
	out, _ = setRun(t, p, map[string]string{".python-version": "3.8\n", "requirements.txt": "a==1\nb==1; python_version >= '3.9'\n",
		"requirements-dev.txt": "b==3; python_version >= '3.9'\n"})
	if got := setText(t, out); got != "none no_fix_fits; without a [a 2 Python >=3.10]" {
		t.Error(got)
	}
	// On a Python that is not due there is no second search.
	fix.Python = ">=3.14"
	p.Releases["a@2"] = fix
	out, _ = setRun(t, p, map[string]string{".python-version": "3.13\n", "requirements.txt": "a==1\nb==1\n"})
	if got := setText(t, out); got != "none no_fix_fits; without a [a 2 Python >=3.14]" {
		t.Error(got)
	}
}
