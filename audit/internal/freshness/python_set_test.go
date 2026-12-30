package freshness

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func setAnswer(body string) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
}

// The needs come from PyPI's document, or from the metadata file beside a wheel when it states none.
func TestReadPythonRelease(t *testing.T) {
	const wheel = "https://files.pythonhosted.org/packages/a1/a-1.0-py3-none-any.whl"
	metadata := "Metadata-Version: 2.1\r\nName: A\r\nVersion: 1.0\r\nRequires-Dist: c>=2; extra == 'x'\r\nRequires-Dist: b\r\n\r\nRequires-Dist: text\r\n"
	sum := func(text string) string {
		sum := sha256.Sum256([]byte(text))
		return hex.EncodeToString(sum[:])
	}
	file := func(url, digest string) string {
		return fmt.Sprintf(`{"filename":"a-1.0-py3-none-any.whl","url":%q,"yanked":false,"upload_time_iso_8601":"2026-01-02T03:04:05.678Z","core-metadata":{"sha256":%q}}`, url, digest)
	}
	const sdist = `{"filename":"a-1.0.tar.gz","url":"https://files.pythonhosted.org/packages/a1/a-1.0.tar.gz","yanked":false,"upload_time_iso_8601":"2026-01-01T03:04:05Z","core-metadata":false}`
	for name, tc := range map[string]struct {
		needs, files, metadata, reason string
		requests                       int
		want                           []string
	}{
		"stated":                     {`["b>=1"]`, file(wheel, sum(metadata)), metadata, "", 1, []string{"b>=1"}},
		"stated as empty":            {`[]`, file(wheel, sum(metadata)), metadata, "", 1, []string{}},
		"beside the wheel":           {`null`, sdist + "," + file(wheel, sum(metadata)), metadata, "", 2, []string{"b", "c>=2; extra == 'x'"}},
		"another SHA-256":            {`null`, file(wheel, sum("other")), metadata, model.PinDigest, 2, nil},
		"no SHA-256":                 {`null`, file(wheel, ""), metadata, model.NeedsNotStated, 1, nil},
		"another server":             {`null`, file("https://example.com/packages/a-1.0-py3-none-any.whl", sum(metadata)), metadata, model.NeedsNotStated, 1, nil},
		"an address with a query":    {`null`, file(wheel+"?x=.whl", sum(metadata)), metadata, model.NeedsNotStated, 1, nil},
		"a withdrawn wheel":          {`null`, strings.Replace(file(wheel, sum(metadata)), "false", "true", 1), metadata, model.PinNoWheel, 1, nil},
		"no wheel":                   {`null`, sdist, metadata, model.PinNoWheel, 1, nil},
		"metadata of another":        {`null`, file(wheel, sum("Name: b\nVersion: 1.0\n")), "Name: b\nVersion: 1.0\n", "release_identity_unverified", 2, nil},
		"metadata that is not clear": {`null`, file(wheel, sum("Name: a\nVersion: 1.0\nRequires-Dist: b @ x\n")), "Name: a\nVersion: 1.0\nRequires-Dist: b @ x\n", model.NeedsUnreadable, 2, nil},
		"no metadata":                {`null`, file(wheel, sum(metadata)), "", "metadata_unavailable", 2, nil},
	} {
		requests := 0
		c := NewCandidateClient(time.Now(), false, stubTransport(func(req *http.Request) (*http.Response, error) {
			requests++
			switch req.URL.String() {
			case "https://pypi.org/pypi/a/1.0/json":
				return setAnswer(`{"info":{"name":"a","version":"1.0","requires_python":" >=3.9","requires_dist":` + tc.needs + `},"urls":[` + tc.files + `]}`)
			case wheel + ".metadata":
				if tc.metadata == "" {
					return &http.Response{StatusCode: 404, Body: http.NoBody}, nil
				}
				return setAnswer(tc.metadata)
			}
			t.Errorf("%s: request %s", name, req.URL)
			return nil, io.EOF
		}))
		// The document of a recommended release is not requested again.
		c.ReadTargetRequirements(t.Context(), "a", "1.0")
		for range 2 {
			c.ReadPythonRelease(t.Context(), "a", "1.0")
		}
		got := c.Snapshot().PythonSet.Releases["a@1.0"]
		if got.Reason != tc.reason || requests != tc.requests || (got.Needs == nil) != (tc.want == nil) || got.Needs != nil && !reflect.DeepEqual(*got.Needs, tc.want) {
			t.Errorf("%s: %+v, %d requests", name, got, requests)
		}
		if tc.reason == "" && (got.Python != ">=3.9" || !strings.HasPrefix(got.Published, "2026-01-0") || !reflect.DeepEqual(got.Wheels, []string{"py3-none"})) {
			t.Errorf("%s: %+v", name, got)
		}
		roundTrip(t, name, c)
	}
}

func roundTrip(t *testing.T, name string, c *CandidateClient) {
	t.Helper()
	data, err := EncodeCandidateSnapshot(c.Snapshot())
	if err != nil {
		t.Fatal(name, err)
	}
	saved, err := DecodeCandidateSnapshot(data)
	if err != nil {
		t.Fatal(name, err)
	}
	if again, err := EncodeCandidateSnapshot(saved); err != nil || string(again) != string(data) {
		t.Errorf("%s: saved again as other bytes, %v", name, err)
	}
}

func TestReadPythonIndex(t *testing.T) {
	const index = `{"name":"A.b","versions":["0.9","1.0.0","1.0.1","1.1","2.0rc1","x"],"files":[
		{"filename":"other-0.9.tar.gz","upload-time":"2024-01-01T00:00:00Z","yanked":false},
		{"filename":"a_b-7.tar.gz","upload-time":"2024-01-01T00:00:00Z","yanked":false},
		{"filename":"a_b-0.9.tar.gz","requires-python":null,"upload-time":"2025-01-01T00:00:00Z","yanked":false},
		{"filename":"a_b-1.0-cp39-cp39-linux_x86_64.whl","requires-python":">=3.9","upload-time":"2026-01-02T00:00:00.5Z","yanked":false},
		{"filename":"A.b-1.0.tar.gz","requires-python":">=3.9","upload-time":"2026-01-01T00:00:00Z","yanked":false},
		{"filename":"a_b-1.0.1.zip","requires-python":">=3.9","upload-time":"2026-01-03T00:00:00Z","yanked":false},
		{"filename":"a_b-1.1-py3-none-any.whl","upload-time":"2026-01-04T00:00:00Z","yanked":"broken"},
		{"filename":"a_b-2.0rc1-py3-none-any.whl","upload-time":"2026-01-05T00:00:00Z","yanked":false}]}`
	var body string
	c := NewCandidateClient(time.Now(), false, stubTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path != "/simple/a-b/" || req.Header.Get("Accept") != "application/vnd.pypi.simple.v1+json" {
			t.Errorf("%s with %s", req.URL, req.Header.Get("Accept"))
		}
		return setAnswer(body)
	}))
	body = index
	c.ReadPythonIndex(t.Context(), "a-b", false)
	want := map[string]model.PythonRelease{
		"0.9":    {Published: "2025-01-01T00:00:00Z"},
		"1.0.0":  {Published: "2026-01-01T00:00:00Z", Python: ">=3.9", Wheels: []string{"cp39-cp39"}},
		"1.0.1":  {Published: "2026-01-03T00:00:00Z", Python: ">=3.9"},
		"2.0rc1": {Published: "2026-01-05T00:00:00Z", Wheels: []string{"py3-none"}},
	}
	if got := c.Snapshot().PythonSet.Indexes["a-b"]; !reflect.DeepEqual(got.Releases, want) || got.AdvisoriesChecked {
		t.Errorf("%+v", got)
	}
	roundTrip(t, "index", c)
	// A package can have no release that anybody can take. That is an answer and no failure.
	for name, text := range map[string]string{
		"withdrawn": `{"name":"a-b","versions":["1.0"],"files":[{"filename":"a_b-1.0-py3-none-any.whl","upload-time":"2026-01-04T00:00:00Z","yanked":true}]}`,
		"no file":   `{"name":"a-b","versions":[],"files":[]}`,
	} {
		c := NewCandidateClient(time.Now(), false, stubTransport(func(*http.Request) (*http.Response, error) { return setAnswer(text) }))
		c.ReadPythonIndex(t.Context(), "a-b", false)
		if got := c.Snapshot().PythonSet.Indexes["a-b"]; got.Releases == nil || len(got.Releases) != 0 || got.Reason != "" {
			t.Errorf("%s: %+v", name, got)
		}
		roundTrip(t, name, c)
	}
	for name, text := range map[string]string{"another package": `{"name":"b","versions":[],"files":[]}`, "HTML": `<html>`, "no versions": `{"name":"a-b","files":[]}`} {
		if got := readPythonIndex([]byte(text), "a-b"); got.Reason != "metadata_unavailable" || got.Releases != nil {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

// The time holds for the whole run, and what lies beyond it is saved as unknown.
func TestPythonSetLimits(t *testing.T) {
	defer func(d time.Duration) { pythonSetTime = d }(pythonSetTime)
	pythonSetTime = 20 * time.Millisecond
	requests := 0
	slow := NewCandidateClient(time.Now(), false, stubTransport(func(req *http.Request) (*http.Response, error) {
		requests++
		<-req.Context().Done()
		return nil, context.Cause(req.Context())
	}))
	slow.ReadPythonRelease(t.Context(), "a", "1.0")
	slow.ReadPythonRelease(t.Context(), "a", "1.1")
	set := slow.Snapshot().PythonSet
	if requests != 1 || set.Releases["a@1.0"].Reason != model.PinTime || set.Releases["a@1.1"].Reason != model.PinTime {
		t.Errorf("%d requests, %+v", requests, set.Releases)
	}

	roundTrip(t, "time", slow)

	offline := NewCandidateClient(time.Now(), true, stubTransport(func(req *http.Request) (*http.Response, error) {
		t.Errorf("offline request %s", req.URL)
		return nil, io.EOF
	}))
	offline.ReadPythonRelease(t.Context(), "a", "1.0")
	if got := offline.Snapshot().PythonSet.Releases["a@1.0"]; got.Reason != "metadata_missing" {
		t.Errorf("offline: %+v", got)
	}
}

// A metadata file is text. The shared cache keeps it, and a later run reads the same bytes.
func TestMetadataFileIsCached(t *testing.T) {
	const address = "https://files.pythonhosted.org/packages/a1/a-1.0-py3-none-any.whl.metadata"
	now, dir, requests := time.Now(), t.TempDir(), 0
	transport := stubTransport(func(*http.Request) (*http.Response, error) {
		requests++
		return setAnswer("Name: a\r\nSummary: \u00e9 \"quoted\"\r\n")
	})
	for run := range 2 {
		c := NewCandidateClient(now, false, transport)
		c.UseRegistry(NewRegistry(transport, testStore(t, dir, now, time.Hour), now, false, 0))
		if got, reason := c.document(t.Context(), address); reason != "" || string(got.body) != "Name: a\r\nSummary: \u00e9 \"quoted\"\r\n" {
			t.Errorf("run %d: %q, %s", run, got.body, reason)
		}
	}
	if requests != 1 {
		t.Errorf("%d requests", requests)
	}
}

func TestInvalidPythonSet(t *testing.T) {
	at, needs := time.Now(), &[]string{}
	set := func(key string, r model.PythonRelease) *PythonSetInputs {
		return &PythonSetInputs{Releases: map[string]model.PythonRelease{key: r}, Indexes: map[string]PythonIndex{}}
	}
	index := func(name string, i PythonIndex) *PythonSetInputs {
		return &PythonSetInputs{Releases: map[string]model.PythonRelease{}, Indexes: map[string]PythonIndex{name: i}}
	}
	releases := map[string]model.PythonRelease{"1.0": {}}
	for name, tc := range map[string]struct {
		set   *PythonSetInputs
		valid bool
	}{
		"none":                   {nil, true},
		"a release":              {set("a@1.0", model.PythonRelease{Fetched: at, Needs: needs, Published: "2026-01-01T00:00:00Z", Wheels: []string{"py3-none"}}), true},
		"an unknown release":     {set("a@1.0", model.PythonRelease{Reason: model.PinNoWheel}), true},
		"an index":               {index("a", PythonIndex{Fetched: at, Releases: releases}), true},
		"no maps":                {&PythonSetInputs{}, false},
		"a name":                 {set("A@1.0", model.PythonRelease{Fetched: at, Needs: needs}), false},
		"a version":              {set("a@x", model.PythonRelease{Fetched: at, Needs: needs}), false},
		"no time":                {set("a@1.0", model.PythonRelease{Needs: needs}), false},
		"no needs, no reason":    {set("a@1.0", model.PythonRelease{Fetched: at}), false},
		"another reason":         {set("a@1.0", model.PythonRelease{Reason: "other"}), false},
		"a tag":                  {set("a@1.0", model.PythonRelease{Fetched: at, Needs: needs, Wheels: []string{"x y"}}), false},
		"a date":                 {set("a@1.0", model.PythonRelease{Fetched: at, Needs: needs, Published: "today"}), false},
		"needs in another order": {set("a@1.0", model.PythonRelease{Fetched: at, Needs: &[]string{"c", "b"}}), false},
		"an index without time":  {index("a", PythonIndex{Releases: releases}), false},
		"an index with needs":    {index("a", PythonIndex{Fetched: at, Releases: map[string]model.PythonRelease{"1.0": {Needs: needs}}}), false},
		"an unknown index":       {index("a", PythonIndex{}), false},
	} {
		if got := validPythonSet(tc.set); got != tc.valid {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// Each reason that a source of the search gives has words of its own. Only PyPI's reasons name PyPI, and a
// value that nobody knows names no source.
func TestPythonSetReasonsHaveWords(t *testing.T) {
	unknown := model.PinReasonText("a value of another build")
	if strings.Contains(unknown, "PyPI") {
		t.Errorf("an unknown reason says %q", unknown)
	}
	for _, reason := range pythonSetReasons {
		if model.PinReasonText(reason) == unknown {
			t.Errorf("%s has no words", reason)
		}
	}
	for _, reason := range append([]string{model.PinAdvisories, model.PinAdvisoryRange, model.PinAffected, model.PinNoFixFits}, advisoryReasons[1:]...) {
		if text := model.PinReasonText(reason); text == unknown || strings.Contains(text, "PyPI") {
			t.Errorf("%s: %q", reason, text)
		}
	}
}
