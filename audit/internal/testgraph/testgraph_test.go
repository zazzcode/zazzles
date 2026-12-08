package testgraph

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func TestBuildIsDeterministic(t *testing.T) {
	first, second := Build(30, 190, 700), Build(30, 190, 700)
	if !bytes.Equal(first.Lockfile, second.Lockfile) || !bytes.Equal(first.Audit, second.Audit) || !reflect.DeepEqual(first.Packuments, second.Packuments) {
		t.Fatal("the same integers built different fixtures")
	}
	var lock struct {
		Packages map[string]struct {
			Version string `json:"version"`
		} `json:"packages"`
	}
	if err := json.Unmarshal(first.Lockfile, &lock); err != nil {
		t.Fatal(err)
	}
	vulnerable, declared := 0, 0
	for location := range lock.Packages {
		switch {
		case strings.Contains(location, "/node_modules/zz-v"):
			vulnerable++
		case strings.HasPrefix(location, "node_modules/zz-d"):
			declared++
		}
	}
	releases := 0
	for name, document := range first.Packuments {
		if strings.HasPrefix(name, "zz-d") {
			var packument struct {
				Versions map[string]any `json:"versions"`
			}
			if err := json.Unmarshal(document, &packument); err != nil {
				t.Fatal(err)
			}
			releases += len(packument.Versions)
		}
	}
	if vulnerable != 190 || declared != 30 || releases != 700 {
		t.Fatalf("built %d affected copies, %d declared dependencies, %d controller releases", vulnerable, declared, releases)
	}
	request, _ := http.NewRequest(http.MethodGet, "https://registry.npmjs.org/zz-d0", nil)
	response, err := first.Registry().RoundTrip(request)
	if err != nil || response.StatusCode != 200 {
		t.Fatalf("registry: %v %v", response, err)
	}
	body, _ := io.ReadAll(response.Body)
	if !bytes.Equal(body, first.Packuments["zz-d0"]) {
		t.Fatal("registry served another document")
	}
}
