package maven

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestReleases(t *testing.T) {
	down := errors.New("HTTP 503")
	for _, c := range []struct {
		name, pkg, text string
		err             error
		want            []string
		fails           string
	}{
		{"in the order of the file", "a.b:c", metadata(" 2.0 ", "1.0", "10.0-jre", ""), nil, []string{"2.0", "1.0", "10.0-jre"}, ""},
		{"no versions", "a.b:c", "<metadata/>", nil, nil, ""},
		{"not found", "a.b:c", "", nil, nil, ""},
		{"a name that is no path", "a.b:../c", "x", nil, nil, ""},
		{"the registry fails", "a.b:c", "", down, nil, "a/b/c/maven-metadata.xml: HTTP 503"},
		{"another document", "a.b:c", "<html><versions/></html>", nil, nil, "a/b/c/maven-metadata.xml"},
		{"a document that is cut off", "a.b:c", "<metadata><versioning><versions><version>1</version>", nil, nil, "unexpected EOF"},
		{"a document that is too large", "a.b:c", metadata("1") + strings.Repeat(" ", maxDocumentSize), nil, nil, "larger than 8 MiB"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := Releases(context.Background(), registryFunc(func(_ context.Context, path string) ([]byte, bool, error) {
				if path != "a/b/c/maven-metadata.xml" {
					t.Errorf("asked for %s", path)
				}
				return []byte(c.text), c.text != "", c.err
			}), c.pkg)
			var unreadable *Unreadable
			if (c.fails != "") != errors.As(err, &unreadable) || err != nil && !strings.Contains(err.Error(), c.fails) {
				t.Fatalf("error %v", err)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("%q", got)
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Releases(ctx, registryOf(nil), "a:b"); !errors.Is(err, context.Canceled) {
		t.Errorf("a context that ended: %v", err)
	}
}

func TestReleaseDocument(t *testing.T) {
	if got := ReleaseDocument("org.yaml:snakeyaml", "1.33"); got != "org/yaml/snakeyaml/1.33/snakeyaml-1.33.pom" {
		t.Error(got)
	}
	if got := ReleaseDocument("org.yaml:snakeyaml", "../1"); got != "" {
		t.Error(got)
	}
	if got := ReleaseFolder("org.yaml:snakeyaml", "1.33"); got != "org/yaml/snakeyaml/1.33/" {
		t.Error(got)
	}
	if got := ReleaseFolder("org.yaml:snakeyaml", "../1"); got != "" {
		t.Error(got)
	}
	if got := ReleaseList("org.yaml:snakeyaml"); got != "org/yaml/snakeyaml/maven-metadata.xml" {
		t.Error(got)
	}
}

func TestModified(t *testing.T) {
	const day = "Tue, 09 Jun 2020 07:26:19 GMT"
	want := time.Date(2020, 6, 9, 7, 26, 19, 0, time.UTC)
	for _, c := range []struct {
		name, header string
		status       int
		known        bool
		fails        bool
	}{
		{"a time", day, 200, true, false},
		{"no time", "", 200, false, false},
		{"a text that is no time", "yesterday", 200, false, false},
		{"not found", day, 404, false, false},
		{"refused", day, 403, false, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			sent := 0
			h := NewHTTPRegistry("test", transport(func(r *http.Request) (*http.Response, error) {
				sent++
				return &http.Response{StatusCode: c.status, Body: io.NopCloser(strings.NewReader("text")), Header: http.Header{"Last-Modified": {c.header}}}, nil
			}))
			var dated Dated = h
			at, known, err := dated.Modified(context.Background(), "g/a/1/a-1.pom")
			if (err != nil) != c.fails || known != c.known || known && !at.Equal(want) {
				t.Errorf("%v, %v, %v", at, known, err)
			}
			if c.fails {
				return
			}
			if _, _, err := h.Document(context.Background(), "g/a/1/a-1.pom"); err != nil || sent != 1 {
				t.Errorf("%d requests, %v", sent, err)
			}
		})
	}
}

func TestSavedTimes(t *testing.T) {
	var saved SavedTimes
	if err := json.Unmarshal([]byte(`{"a": "2020-06-09T07:26:19Z", "b": null}`), &saved); err != nil {
		t.Fatal(err)
	}
	var dated Dated = saved
	if at, known, err := dated.Modified(context.Background(), "a"); !known || err != nil || at.Year() != 2020 {
		t.Error(at, known, err)
	}
	if _, known, err := dated.Modified(context.Background(), "b"); known || err != nil {
		t.Error("a time that is not known", known, err)
	}
	if _, _, err := dated.Modified(context.Background(), "c"); err == nil {
		t.Error("a time that was never saved looks like an answer")
	}
}
