package freshness

import (
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestPyPICandidateEvidence(t *testing.T) {
	when := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	var paths []string
	transport := stubTransport(func(req *http.Request) (*http.Response, error) {
		paths = append(paths, req.URL.String())
		const artifact = `{"filename":"fictional-1.1.0-py3-none-any.whl","yanked":false,"requires_python":">=3.12","digests":{"sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}}`
		const yanked = `{"filename":"fictional-1.0.0-py3-none-any.whl","yanked":true,"requires_python":null,"digests":{"sha256":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}}`
		var body string
		switch req.URL.String() {
		case "https://pypi.org/pypi/fictional/json":
			body = `{"info":{"name":"Fictional"},"releases":{"1.0.0":[` + yanked + `],"1.1.0":[` + artifact + `]}}`
		case "https://pypi.org/pypi/fictional/1.1.0/json":
			body = `{"info":{"name":"fictional","version":"1.1.0","requires_python":">=3.12","requires_dist":["another>=2; python_version >= '3.12'"]},"urls":[` + artifact + `]}`
		case "https://registry.npmjs.org/fictional":
			body = `{"name":"fictional","versions":{"2.0.0":{"name":"fictional","version":"2.0.0"}}}`
		default:
			t.Fatalf("unexpected request %s", req.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	client := NewCandidateClient(when, false, transport)
	if got := client.RegistryPackage(t.Context(), "python", "private-fictional", false); got.Reason != "registry_ineligible" || len(paths) != 0 {
		t.Fatal("unproven registry source reached PyPI")
	}
	pypi := client.RegistryPackage(t.Context(), "python", "fictional", true)
	npm := client.Package(t.Context(), "fictional", true)
	if !pypi.Complete || pypi.Releases["1.0.0"].Ineligible != "release_yanked" ||
		pypi.Releases["1.1.0"].Requirements == nil || pypi.Releases["1.1.0"].Engines["python_full_version"] != ">=3.12" ||
		npm.Releases["2.0.0"].Requirements != nil || len(paths) != 3 {
		t.Fatalf("invalid registry separation or artifact interpretation: %+v and %+v", pypi, npm)
	}
	wire, err := EncodeCandidateSnapshot(client.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeCandidateSnapshot(wire)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded.Registries[RegistryCandidateKey("python", "fictional")], pypi) {
		t.Fatal("PyPI evidence drifted through the snapshot")
	}
	// A PyPI record needs one document per release, so an offline client does not assemble it.
	offline := NewCandidateClient(when, true, transport)
	if got := offline.RegistryPackage(t.Context(), "python", "fictional", true); got.Reason != "metadata_missing" || len(paths) != 3 {
		t.Fatalf("offline PyPI lookup: %+v, requests %d", got, len(paths))
	}
}

func TestPackagistCandidateEvidence(t *testing.T) {
	const data = `{"minified":"composer/2.0","packages":{"fictional/framework":[
	 {"name":"fictional/framework","version":"1.0.2","require":{"fictional/cache":"^1.1","php":"^8.2","ext-json":"*"},"abandoned":false},
	 {"version":"1.0.1","require":"__unset"},
	 {"version":"1.0.0","require":null}
	]}}`
	pkg := readPackagist([]byte(data), "fictional/framework", time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC))
	inherited, removed, unknown := pkg.Releases["1.0.2"], pkg.Releases["1.0.1"], pkg.Releases["1.0.0"]
	if !pkg.Complete || inherited.Dependencies["fictional/cache"] != "^1.1" || inherited.Engines["ext-json"] != "*" ||
		removed.Dependencies == nil || len(removed.Dependencies) != 0 || unknown.Dependencies != nil || unknown.DependencyReason != "release_dependencies_unknown" {
		t.Fatalf("minification lost absent-field evidence: %+v", pkg)
	}
}

func TestPyPIAddresses(t *testing.T) {
	bodies := map[string]string{
		"links":  `{"info":{"name":"links","home_page":"https://example.com","project_urls":{"Homepage":"https://h","source code":"https://s","Docs":"https://d","Repository":"https://r"}}}`,
		"home":   `{"info":{"name":"home","home_page":"https://github.com/a/home","project_urls":null}}`,
		"other":  `{"info":{"name":"different"}}`,
		"broken": `<html>`,
	}
	registry := NewRegistry(stubTransport(func(req *http.Request) (*http.Response, error) {
		status, name := 200, strings.Split(req.URL.Path, "/")[2]
		if name == "missing" {
			status = 404
		} else if name == "down" {
			status = 503
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(bodies[name]))}, nil
	}), nil, time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC), false, 0)
	for name, want := range map[string][]string{
		"links": {"https://s", "https://r", "https://h", "https://example.com", "", ""},
		"home":  {"https://github.com/a/home", "", ""}, "missing": {"no_repository", ""}, "down": {"failed", "HTTP 503"},
		"other": {"failed", "unrecognized response"}, "broken": {"failed", "unrecognized response"},
	} {
		addresses, reason, cause := registry.PyPIAddresses(t.Context(), name)
		if got := append(addresses, reason, cause); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
}
