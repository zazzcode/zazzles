package model

import (
	"encoding/json"
	"flag"
	"strings"
	"testing"
)

// The CLI package owns the golden files. Accept its flag in the module-wide test command.
var _ = flag.Bool("update", false, "regenerate audit golden outputs")

func TestVersionChange(t *testing.T) {
	for _, tc := range []struct{ current, target, want string }{
		{"1.1.1", "1.1.2", "patch"},
		{"1.1.1", "1.2.0", "minor"},
		{"1.1.1", "2.0.0", "major"},
		{"0.33.5", "0.35.5", "major"},
		{"1.1.1", "1.2.0-rc.1", "unknown"},
		{"1.1.1", "1.1.1", "unknown"},
		{"1.1.1", "1.0.0", "unknown"},
		{"bad", "1.0.0", "unknown"},
	} {
		if got := VersionChange(tc.current, tc.target); got != tc.want {
			t.Errorf("%s to %s = %s, want %s", tc.current, tc.target, got, tc.want)
		}
	}
	for r, want := range map[string]string{">=1.1.1": "1.1.1", "^2.1.0": "", ">=2.1.0 || >=3.0.0": ""} {
		if got := ExactMinimum(r); got != want {
			t.Errorf("%s: %q, want %q", r, got, want)
		}
	}
	if CompareVersions("1.2.0", "1.10.0") >= 0 || CompareVersions("1.2.0-rc.2", "1.2.0-rc.10") >= 0 {
		t.Error("version ordering used lexical rather than semantic component ordering")
	}
}

func TestCleanText(t *testing.T) {
	text := "<script>\u202e\u200d\u17b4\u180b\n\x00" + strings.Repeat("a", 5000)
	if got := CleanText(text); got != "<script>"+strings.Repeat("a", 192) {
		t.Fatalf("clean length = %d or text did not match", len(got))
	}
	for _, absolute := range []string{`/Users/example/private.txt`, `C:\Users\example\private.txt`, `\\host\share\private.txt`} {
		if got := CleanText("Failed reading " + absolute); got != "Failed reading [local path]" {
			t.Errorf("machine path escaped: %q", got)
		}
	}
	// A slash between two code spans or words is no path; a private path in backticks is.
	for text, want := range map[string]string{
		"Prototype pollution in `merge`/`mergeWith`":  "Prototype pollution in `merge`/`mergeWith`",
		"a crafted `DELETE`/`OPTIONS` request":        "a crafted `DELETE`/`OPTIONS` request",
		"Failed reading `/Users/example/private.txt`": "Failed reading `[local path]",
		"see `/etc/passwd`/`x`":                       "see `[local path]",
	} {
		if got := CleanText(text); got != want || HasFilePath(got) {
			t.Errorf("CleanText(%q) = %q, want %q", text, got, want)
		}
	}

	for _, raw := range []string{"javascript:alert(1)", "https://user:password@host.test/"} {
		if got := AdvisoryURL(raw); got != "" {
			t.Errorf("allowed unsafe advisory URL %q", got)
		}
	}
}

func TestScopeLabels(t *testing.T) {
	prod := Library{Name: "a", Version: "1.0.0", ObservedDev: []bool{false}, Advisories: []Advisory{{IDs: []string{"1"}}}}
	dev := Library{Name: "b", Version: "1.0.0", ObservedDev: []bool{true}}
	mixed := prod
	mixed.ObservedDev = []bool{false, true}
	conflict := dev
	conflict.ObservedDev = []bool{false}
	for _, tc := range []struct {
		name      string
		all, prod []Library
		scope     string
		want      string
		fail      bool
	}{
		{"all", []Library{prod, dev}, []Library{prod}, "all", "prod,dev", false},
		{"mixed locations", []Library{mixed, dev}, []Library{prod}, "all", "prod,dev", false},
		{"dev", []Library{prod, dev}, []Library{prod}, "dev", "dev", false},
		{"prod", nil, []Library{prod}, "prod", "prod", false},
		{"contradiction", []Library{prod, conflict}, []Library{prod}, "all", "", true},
		{"missing prod", []Library{prod, dev}, nil, "all", "", true},
		{"missing all", nil, []Library{prod}, "all", "", true},
		{"production not in all", []Library{}, []Library{prod}, "all", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ScopeLibraries(tc.all, tc.prod, tc.scope)
			if (err != nil) != tc.fail {
				t.Fatalf("error = %v", err)
			}
			var scopes []string
			for _, l := range got {
				scopes = append(scopes, l.Scope)
			}
			if strings.Join(scopes, ",") != tc.want {
				t.Fatalf("scopes = %v, want %q", scopes, tc.want)
			}
		})
	}
}

func TestAdvisoryPrimaryID(t *testing.T) {
	for _, tc := range []struct {
		ids  []string
		want string
	}{
		{[]string{"npm-advisory:1", "CVE-2024-1", "GHSA-aaaa-bbbb-cccc"}, "GHSA-aaaa-bbbb-cccc"},
		{[]string{"GHSA-first-0000-0000", "GHSA-second-000-0000"}, "GHSA-first-0000-0000"},
		{[]string{"PYSEC-2024-1", "CVE-2024-2", "CVE-2024-3"}, "CVE-2024-2"},
		{[]string{"npm-advisory:9", "PYSEC-2024-1"}, "npm-advisory:9"},
		{nil, ""},
	} {
		if got := (Advisory{IDs: tc.ids}).ID(); got != tc.want {
			t.Errorf("%v: %q, want %q", tc.ids, got, tc.want)
		}
	}
	data, err := json.Marshal(Advisory{IDs: []string{"CVE-2024-2", "GHSA-x"}, Severity: "high", Source: "npm"})
	if err != nil || !strings.HasPrefix(string(data), `{"id":"GHSA-x","ids":["CVE-2024-2","GHSA-x"]`) {
		t.Fatalf("encoded advisory: %s %v", data, err)
	}
	var decoded Advisory
	if err := json.Unmarshal(data, &decoded); err != nil || decoded.ID() != "GHSA-x" {
		t.Fatalf("decoded advisory: %+v %v", decoded, err)
	}
	if json.Unmarshal([]byte(`{"id":"CVE-2024-2","ids":["CVE-2024-2","GHSA-x"],"severity":"high","source":"npm"}`), &decoded) == nil {
		t.Fatal("an id that is not the primary ID was accepted")
	}
	if json.Unmarshal([]byte(`{"ids":["GHSA-x"],"severity":"high","source":"npm","surprise":1}`), &decoded) == nil {
		t.Fatal("an unknown advisory field was accepted")
	}
}
