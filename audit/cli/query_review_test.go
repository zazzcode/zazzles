package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestQueryRefusesBadRecordLines checks that validate reports, by line and reason code, a
// dependencies.jsonl line over the record cap, a repeated record ID and invalid UTF-8, and
// that deps and dep refuse such a bundle with exit 3.
func TestQueryRefusesBadRecordLines(t *testing.T) {
	parallel(t)
	out := queryTwoControllers(t)
	for _, tc := range []struct {
		reason string
		change func(lines []string) []string
	}{
		{"record_over_cap", func(lines []string) []string {
			lines[1] = strings.TrimSuffix(lines[1], "}") + `,"ecosystem_detail":{"padding":"` + strings.Repeat("x", 4096) + `"}}`
			return lines
		}},
		{"duplicate_id", func(lines []string) []string {
			return append(lines, lines[1])
		}},
		{"invalid_utf8", func(lines []string) []string {
			lines[1] = strings.Replace(lines[1], `"scope":"prod"`, "\"scope\":\"pr\xffod\"", 1)
			return lines
		}},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			bundle := copyBundle(t, out)
			lines := tc.change(fileLines(t, filepath.Join(bundle, dependenciesName)))
			data := []byte(strings.Join(lines, "\n") + "\n")
			put(t, filepath.Join(bundle, dependenciesName), data)
			m := runManifest(t, bundle)
			m.Dependencies.SHA256 = digest(data)
			if err := writeRunManifest(bundle, m); err != nil {
				t.Fatal(err)
			}
			line := 2
			if tc.reason == "duplicate_id" {
				line = len(lines)
			}
			want := `"line":` + strconv.Itoa(line) + `,"reason":"` + tc.reason + `"`
			if r := queryRun(t, "validate", "--bundle", bundle); r.code != 3 || r.stdout != "" || !strings.Contains(r.stderr, want) {
				t.Errorf("validate: exit %d, stderr %s", r.code, r.stderr)
			}
			for _, args := range [][]string{{"deps"}, {"dep", "zq-alpha"}} {
				if r := queryRun(t, append(args, "--bundle", bundle)...); r.code != 3 || r.stdout != "" || !strings.Contains(r.stderr, want) {
					t.Errorf("%v: exit %d, stderr %s", args, r.code, r.stderr)
				}
			}
		})
	}
}

// TestQuerySummaryLimits checks that summary lists the limits of the digest's run conditions,
// project-level ones included, with the same text in the same order, stored or built.
func TestQuerySummaryLimits(t *testing.T) {
	parallel(t)
	markdown := string(get(t, filepath.Join(fixtureBundlePath, digestName)))
	_, line, found := strings.Cut(markdown, "\n- Limits: ")
	line, _, _ = strings.Cut(line, "\n")
	if !found || line == "none." {
		t.Fatal("fixture digest states no limits")
	}
	var want []string
	for _, item := range regexp.MustCompile("`([^`]*)`").FindAllStringSubmatch(line, -1) {
		want = append(want, item[1])
	}
	built := copyBundle(t, fixtureBundlePath)
	if err := os.Remove(filepath.Join(built, dependenciesName)); err != nil {
		t.Fatal(err)
	}
	withoutDigestReferences(t, built)
	for name, bundle := range map[string]string{"stored": fixtureBundlePath, "built": built} {
		var got []string
		for _, item := range jsonLines(t, queryOK(t, "summary", "--bundle", bundle))[0]["limits"].([]any) {
			got = append(got, item.(string))
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: summary limits %q, digest %q", name, got, want)
		}
	}
}

// TestQueryResidualRoutes checks that a reason or controller line prints route only when all
// its copies share it, and otherwise the count per route class; owner lines keep the stored
// route of their residual line.
func TestQueryResidualRoutes(t *testing.T) {
	parallel(t)
	out := queryTwoControllers(t)
	reason := jsonLines(t, queryOK(t, "residual", "--by", "reason", "--bundle", out))
	if len(reason) != 1 || reason[0]["route"] != nil || reason[0]["routes"] == nil ||
		reason[0]["routes"].(map[string]any)["replace"].(json.Number).String() != "2" {
		t.Fatalf("a reason line mixing routes: %v", reason)
	}
	for _, line := range jsonLines(t, queryOK(t, "residual", "--by", "controller", "--bundle", out)) {
		if line["route"] == nil || line["routes"] != nil {
			t.Errorf("a controller line whose copies share one route: %v", line)
		}
	}
	stored := map[string]any{}
	for _, record := range jsonLines(t, string(get(t, filepath.Join(out, dependenciesName)))) {
		if group, ok := record["group"].(map[string]any); ok {
			stored[record["id"].(string)] = group["route"]
		}
		if causes, ok := record["residual"].([]any); ok {
			for _, c := range causes {
				stored[c.(map[string]any)["id"].(string)] = c.(map[string]any)["route"]
			}
		}
	}
	for _, line := range jsonLines(t, queryOK(t, "residual", "--by", "owner", "--bundle", out)) {
		want, _ := json.Marshal(stored[line["owner"].(string)])
		got, _ := json.Marshal(line["route"])
		if string(got) != string(want) || line["routes"] != nil {
			t.Errorf("owner %v: route %s, stored %s", line["owner"], got, want)
		}
	}
}

// TestQueryTableCleansTerminalSequences checks that table cells lose ESC and C1 control
// sequences whole, parameters included.
func TestQueryTableCleansTerminalSequences(t *testing.T) {
	for in, want := range map[string]string{
		"a\x1b[31mb\x1b[0m":      "ab",
		"a\u009b31mb":            "ab",
		"a\u009b1;31;42mb\u0007": "ab",
		"a\u009d0;title\u009cb":  "ab",
		"plain\ttext":            "plaintext",
	} {
		if got := cleanCell(in); got != want {
			t.Errorf("cleanCell(%q) = %q, want %q", in, got, want)
		}
	}
}
