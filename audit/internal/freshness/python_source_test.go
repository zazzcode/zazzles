package freshness

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

type packed struct {
	name, text string
	kind       byte // of a tar entry; a regular file when it is 0
}

func tarball(t *testing.T, entries ...packed) []byte {
	t.Helper()
	var out bytes.Buffer
	gz := gzip.NewWriter(&out)
	w := tar.NewWriter(gz)
	for _, e := range entries {
		header := &tar.Header{Name: e.name, Typeflag: e.kind, Mode: 0o644, Size: int64(len(e.text))}
		switch e.kind {
		case 0:
			header.Typeflag = tar.TypeReg
		case tar.TypeSymlink, tar.TypeLink:
			header.Linkname, header.Size = e.text, 0
		}
		if err := w.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if header.Size > 0 {
			if _, err := io.WriteString(w, e.text); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func zipped(t *testing.T, entries ...packed) []byte {
	t.Helper()
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	for _, e := range entries {
		header := &zip.FileHeader{Name: e.name, Method: zip.Deflate}
		header.SetMode(0o644)
		if e.kind == tar.TypeSymlink {
			header.SetMode(0o777 | 1<<27) // fs.ModeSymlink
		}
		f, err := w.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(f, e.text); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func shaOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// sourceOnly answers as PyPI for a release a-b 1.0 that has one file, and counts the requests for the file.
type sourceOnly struct {
	file, address, digest string
	size, status          int
	body                  []byte
	needs                 string // what PyPI itself states
	asked                 []string
}

func (s *sourceOnly) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Host == PyPI {
		return setAnswer(fmt.Sprintf(`{"info":{"name":"a-b","version":"1.0","requires_dist":%s},"urls":[{"filename":%q,"url":%q,"size":%d,"yanked":false,"digests":{"sha256":%q},"upload_time_iso_8601":"2026-01-01T03:04:05Z","core-metadata":false}]}`,
			s.needs, s.file, s.address, s.size, s.digest))
	}
	s.asked = append(s.asked, req.URL.String())
	return &http.Response{StatusCode: s.status, Body: io.NopCloser(bytes.NewReader(s.body)), ContentLength: -1}, nil
}

func sourceOf(file string, body []byte) *sourceOnly {
	return &sourceOnly{file: file, address: "https://files.pythonhosted.org/packages/a1/" + file, digest: shaOf(body), size: len(body), status: 200, body: body, needs: "null"}
}

// A release without a wheel states its needs in one file of its source archive, or it is not known why not.
func TestNeedsOfASourceArchive(t *testing.T) {
	const at = "a_b-1.0/a_b.egg-info/requires.txt"
	other := packed{name: "a_b-1.0/setup.py", text: "raise SystemExit('never run')"}
	stated := packed{name: at, text: "PyJWT==2.0.1\n"}
	many := []packed{stated}
	for i := range sourceEntries {
		many = append(many, packed{name: fmt.Sprintf("a_b-1.0/%d", i)})
	}
	tars := func(entries ...packed) *sourceOnly { return sourceOf("a_b-1.0.tar.gz", tarball(t, entries...)) }
	but := func(s *sourceOnly, change func(*sourceOnly)) *sourceOnly { change(s); return s }
	for name, tc := range map[string]struct {
		source *sourceOnly
		needs  []string
		reason string
		asked  int
	}{
		"a tar file":                 {tars(other, stated), []string{"PyJWT==2.0.1"}, "", 1},
		"below src":                  {tars(packed{name: "a_b-1.0/src/a.b.egg-info/requires.txt", text: "c\n"}), []string{"c"}, "", 1},
		"a zip file":                 {sourceOf("a_b-1.0.zip", zipped(t, other, stated)), []string{"PyJWT==2.0.1"}, "", 1},
		"an empty file":              {tars(packed{name: at}), []string{}, "", 1},
		"no file":                    {tars(other, packed{name: "a_b-1.0/a_b.egg-info/PKG-INFO", text: "Name: a-b"}), nil, model.PinSourceUnclear, 1},
		"two files":                  {tars(stated, packed{name: "a_b-1.0/tests/a_b.egg-info/requires.txt", text: "c"}), nil, model.PinSourceUnclear, 1},
		"a file of another package":  {tars(packed{name: "a_b-1.0/c.egg-info/requires.txt", text: "c"}), nil, model.PinSourceUnclear, 1},
		"a line from an address":     {tars(packed{name: at, text: "c @ git+https://github.com/example/c\n"}), nil, model.PinSourceUnread, 1},
		"no archive":                 {sourceOf("a_b-1.0.tar.gz", []byte("text")), nil, model.PinSourceUnread, 1},
		"a zip file that is a tar":   {sourceOf("a_b-1.0.zip", tarball(t, stated)), nil, model.PinSourceUnread, 1},
		"a path that leaves":         {tars(packed{name: "a_b-1.0/../../x"}, stated), nil, model.PinSourceUnread, 1},
		"an absolute path":           {tars(packed{name: "/x"}, stated), nil, model.PinSourceUnread, 1},
		"a path that leaves the zip": {sourceOf("a_b-1.0.zip", zipped(t, stated, packed{name: "../x"})), nil, model.PinSourceUnread, 1},
		"a symbolic link":            {tars(stated, packed{"a_b-1.0/x", "/etc/passwd", tar.TypeSymlink}), nil, model.PinSourceUnread, 1},
		"a hard link":                {tars(stated, packed{"a_b-1.0/x", at, tar.TypeLink}), nil, model.PinSourceUnread, 1},
		"a link in a zip":            {sourceOf("a_b-1.0.zip", zipped(t, stated, packed{"a_b-1.0/x", "/etc/passwd", tar.TypeSymlink})), nil, model.PinSourceUnread, 1},
		"too many entries":           {tars(many...), nil, model.PinSourceLimit, 1},
		"too many in a zip":          {sourceOf("a_b-1.0.zip", zipped(t, many...)), nil, model.PinSourceLimit, 1},
		"too much unpacked":          {tars(packed{name: "a_b-1.0/x", text: strings.Repeat("0", sourceUnpacked)}, stated), nil, model.PinSourceLimit, 1},
		"a list that is too long":    {tars(packed{name: at, text: strings.Repeat("c\n", sourceList)}), nil, model.PinSourceLimit, 1},
		"a long list in a zip":       {sourceOf("a_b-1.0.zip", zipped(t, packed{name: at, text: strings.Repeat("c\n", sourceList)})), nil, model.PinSourceLimit, 1},
		"stated as too large":        {but(tars(stated), func(s *sourceOnly) { s.size = sourceBytes + 1 }), nil, model.PinSourceLimit, 0},
		"larger than stated":         {but(tars(stated), func(s *sourceOnly) { s.body = make([]byte, sourceBytes+1) }), nil, model.PinSourceLimit, 1},
		"another SHA-256":            {but(tars(stated), func(s *sourceOnly) { s.digest = shaOf(nil) }), nil, model.PinSourceUnproven, 1},
		"no SHA-256":                 {but(tars(stated), func(s *sourceOnly) { s.digest = "" }), nil, model.PinSourceUnproven, 0},
		"another server":             {but(tars(stated), func(s *sourceOnly) { s.address = "https://example.com/packages/a_b-1.0.tar.gz" }), nil, model.PinSourceUnproven, 0},
		"without TLS":                {but(tars(stated), func(s *sourceOnly) { s.address = strings.Replace(s.address, "https", "http", 1) }), nil, model.PinSourceUnproven, 0},
		"sent to another address":    {but(tars(stated), func(s *sourceOnly) { s.status = 302 }), nil, "metadata_unavailable", 1},
		"no answer":                  {but(tars(stated), func(s *sourceOnly) { s.status = 503 }), nil, "metadata_unavailable", 1},
		"another kind of file":       {sourceOf("a_b-1.0.tar.bz2", nil), nil, "", 0},
		"PyPI states the needs":      {but(tars(stated), func(s *sourceOnly) { s.needs = `["d"]` }), []string{"d"}, "", 0},
	} {
		c := NewCandidateClient(time.Now(), false, tc.source)
		for range 2 {
			c.ReadPythonRelease(t.Context(), "a-b", "1.0")
		}
		got := c.Snapshot().PythonSet.Releases["a-b@1.0"]
		if (got.Needs == nil) != (tc.needs == nil) || got.Needs != nil && !slices.Equal(*got.Needs, tc.needs) || got.Source != tc.reason || len(tc.source.asked) != tc.asked {
			t.Errorf("%s: %+v, asked %d", name, got, len(tc.source.asked))
		}
		// The search knows a release without a wheel by this reason, whatever its archive says.
		if (got.Reason == model.PinNoWheel) != (tc.needs == nil) {
			t.Errorf("%s: the reason is %q", name, got.Reason)
		}
		roundTrip(t, name, c)
	}
}

// The sections of the file become the conditions that a wheel would state.
func TestSourceRequirements(t *testing.T) {
	for name, tc := range map[string]struct {
		text string
		want []string // nil: not readable
	}{
		"plain":                    {"b>=1,<2\r\nA_b[x,y] (>=2)\n", []string{"A_b[x,y] (>=2)", "b>=1,<2"}},
		"comments and empty lines": {"# first\n\nb  # why\n   \n", []string{"b"}},
		"a condition":              {"[:python_version < \"3\"]\nb\n", []string{`b; python_version < "3"`}},
		"an extra":                 {"a\n\n[dev]\nb\nc==1\n", []string{"a", `b; extra == "dev"`, `c==1; extra == "dev"`}},
		"an extra and a condition": {"[dev:python_version < \"3\" or os_name == 'nt']\nb\n", []string{`b; (python_version < "3" or os_name == 'nt') and extra == "dev"`}},
		"a condition on the line":  {"b; os_name == 'nt'\n[:python_version < '3' or os_name == 'nt']\nc ; os_name == 'x'\n", []string{"b; os_name == 'nt'", "c; (python_version < '3' or os_name == 'nt') and (os_name == 'x')"}},
		"twice":                    {"b\nb\n", []string{"b"}},
		"a section without an end": {"[dev\nb\n", nil},
		"a section without a name": {"[]\nb\n", nil},
		"no condition":             {"[dev:]\nb\n", nil},
		"a name with a quote":      {"[d\"ev]\nb\n", nil},
		"an address":               {"b @ https://example.com/b.zip\n", nil},
		"a path":                   {"./b\n", nil},
		"an option":                {"-e .\n", nil},
		"a continued line":         {"b \\\n>=1\n", nil},
		"no text":                  {"\x00\xff", nil},
	} {
		got, reason := sourceRequirements([]byte(tc.text))
		if (got == nil) != (tc.want == nil) || got != nil && !slices.Equal(*got, tc.want) || (reason == "") != (got != nil) || !validRequirements(got) {
			t.Errorf("%s: %q %s", name, got, reason)
		}
	}
	// What an extra adds counts only when a pin asks for the extra.
	got, _ := sourceRequirements([]byte("[Dev_x:python_version < \"3.9\"]\nb\n"))
	r, _ := model.ParsePythonRequirement((*got)[0])
	for _, tc := range []struct {
		python string
		extras []string
		want   bool
	}{{"3.8", []string{"dev-x"}, true}, {"3.8", nil, false}, {"3.9", []string{"dev-x"}, false}} {
		if on, known := model.PythonRequirementActive(r.Marker, map[string]string{"python_version": tc.python}, tc.extras); on != tc.want || !known {
			t.Errorf("%+v: %t %t", tc, on, known)
		}
	}
}

// What a released file states does not change. The cache keeps it without an age limit under its SHA-256, and also
// that a file does not state it. An answer that failed is asked again.
func TestStatedNeedsAreKept(t *testing.T) {
	now := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)
	stated := tarball(t, packed{name: "a_b-1.0/a_b.egg-info/requires.txt", text: "c\n"})
	metadata := "Name: a-b\nVersion: 1.0\nRequires-Dist: c\n"
	wheel := stubTransport(nil)
	files := 0
	wheel = func(req *http.Request) (*http.Response, error) {
		if req.URL.Host == PyPI {
			return setAnswer(fmt.Sprintf(`{"info":{"name":"a-b","version":"1.0","requires_dist":null},"urls":[{"filename":"a_b-1.0-py3-none-any.whl","url":"https://files.pythonhosted.org/packages/a1/a_b-1.0-py3-none-any.whl","yanked":false,"core-metadata":{"sha256":%q}}]}`, shaOf([]byte(metadata))))
		}
		files++
		return setAnswer(metadata)
	}
	source, silent, failed := sourceOf("a_b-1.0.tar.gz", stated), sourceOf("a_b-1.0.tar.gz", tarball(t, packed{name: "a_b-1.0/x"})), sourceOf("a_b-1.0.tar.gz", stated)
	failed.status = 503
	for name, tc := range map[string]struct {
		transport http.RoundTripper
		asked     func() int
		again     int // requests of the second run
	}{
		"a wheel":         {wheel, func() int { return files }, 0},
		"an archive":      {source, func() int { return len(source.asked) }, 0},
		"nothing in it":   {silent, func() int { return len(silent.asked) }, 0},
		"a failed answer": {failed, func() int { return len(failed.asked) }, 1},
	} {
		dir, last := t.TempDir(), model.PythonRelease{}
		run := func(at time.Time, limit time.Duration, offline bool) int {
			before := tc.asked()
			c := NewCandidateClient(at, offline, tc.transport)
			store := testStore(t, dir, at, limit)
			c.UseRegistry(NewRegistry(tc.transport, store, at, offline, 0))
			c.ReadPythonRelease(t.Context(), "a-b", "1.0")
			got := c.Snapshot().PythonSet.Releases["a-b@1.0"]
			got.Fetched = time.Time{}
			if !last.Withdrawn && last.Reason+last.Source != "" && (got.Reason != last.Reason || got.Source != last.Source) {
				t.Errorf("%s: %+v, and first %+v", name, got, last)
			}
			last = got
			return tc.asked() - before
		}
		// testStore gives every source one limit, so this one stands for a run without --max-age.
		if first := run(now, 1000*time.Hour, false); first != 1 {
			t.Errorf("%s: %d requests of the first run", name, first)
		}
		if again := run(now.Add(100*time.Hour), 1000*time.Hour, false); again != tc.again {
			t.Errorf("%s: %d requests of the second run", name, again)
		}
		if asked := run(now.Add(100*time.Hour), 0, false); asked != 1 {
			t.Errorf("%s: %d requests with an age of 0", name, asked)
		}
	}
	// Another package cannot get the answer of this file, and another build of the reader asks again.
	if neededKey("a", "1.0", "x") == neededKey("b", "1.0", "x") || !strings.Contains(neededKey("a", "1.0", "x"), needsReader) {
		t.Error("the key of an answer does not name its question")
	}
}

// Offline, an answer of the cache counts and nothing is asked.
func TestNeedsOffline(t *testing.T) {
	now, dir := time.Now().UTC(), t.TempDir()
	source := sourceOf("a_b-1.0.tar.gz", tarball(t, packed{name: "a_b-1.0/a_b.egg-info/requires.txt", text: "c\n"}))
	for _, tc := range []struct {
		offline bool
		dir     string
		needs   bool
	}{{false, dir, true}, {true, dir, true}, {true, t.TempDir(), false}} {
		before := len(source.asked)
		c := NewCandidateClient(now, tc.offline, source)
		c.UseRegistry(NewRegistry(source, testStore(t, tc.dir, now, time.Hour), now, tc.offline, 0))
		c.ReadPythonRelease(t.Context(), "a-b", "1.0")
		got := c.Snapshot().PythonSet.Releases["a-b@1.0"]
		if (got.Needs != nil) != tc.needs || tc.offline && len(source.asked) != before {
			t.Errorf("%+v: %+v", tc, got)
		}
	}
}

func TestInvalidSourceReason(t *testing.T) {
	needs := &[]string{}
	for name, tc := range map[string]struct {
		release model.PythonRelease
		valid   bool
	}{
		"a reason":            {model.PythonRelease{Reason: model.PinNoWheel, Source: model.PinSourceLimit}, true},
		"an older run":        {model.PythonRelease{Reason: model.PinNoWheel}, true},
		"another reason":      {model.PythonRelease{Reason: model.PinNoWheel, Source: "other"}, false},
		"with needs":          {model.PythonRelease{Fetched: time.Now(), Needs: needs, Source: model.PinSourceLimit}, false},
		"not without a wheel": {model.PythonRelease{Reason: model.PinTime, Source: model.PinSourceLimit}, false},
	} {
		set := &PythonSetInputs{Releases: map[string]model.PythonRelease{"a@1.0": tc.release}, Indexes: map[string]PythonIndex{}}
		if got := validPythonSet(set); got != tc.valid {
			t.Errorf("%s: %t", name, got)
		}
	}
	unknown := model.PinReasonText("a value of another build")
	for _, reason := range sourceReasons {
		if model.PinReasonText(reason) == unknown {
			t.Errorf("%s has no words", reason)
		}
	}
}
