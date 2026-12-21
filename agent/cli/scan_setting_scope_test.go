package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func settingCapture(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "scan", "cli", "testdata", "setting-scope", "capture-"+name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// settingFindings returns the finding IDs of the setting records of a
// captured report.
func settingFindings(t *testing.T, raw []byte) map[string]bool {
	t.Helper()
	var doc struct {
		Uses []struct {
			ID            string          `json:"id"`
			Configuration json.RawMessage `json:"configuration"`
		} `json:"uses"`
		Findings []struct {
			ID    string `json:"id"`
			UseID string `json:"use_id"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	setting := map[string]bool{}
	for _, u := range doc.Uses {
		if len(u.Configuration) > 0 && string(u.Configuration) != "null" {
			setting[u.ID] = true
		}
	}
	out := map[string]bool{}
	for _, f := range doc.Findings {
		if setting[f.UseID] {
			out[f.ID] = true
		}
	}
	return out
}

// TestScanSettingScope runs scan-packet over the scanner's pinned reports
// with setting scopes: PHP, Express, PHP with settings of unknown reach, and
// the PHP report with its scopes removed as a build before setting scopes
// wrote it. Each packet validates against the closed v1 packet schema, so a
// scope changes nothing the Agent hands on.
func TestScanSettingScope(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"php", "express", "php-unknown", "php-old"} {
		t.Run(name, func(t *testing.T) {
			capture := name
			if name == "php-old" {
				capture = "php"
			}
			raw := settingCapture(t, capture)
			if name == "php-old" {
				var doc map[string]any
				if err := json.Unmarshal(raw, &doc); err != nil {
					t.Fatal(err)
				}
				delete(doc, "applications")
				for _, u := range doc["uses"].([]any) {
					delete(u.(map[string]any), "setting_scope")
				}
				var err error
				if raw, err = json.Marshal(doc); err != nil {
					t.Fatal(err)
				}
			}
			packet, ids := sharedPacket(t, raw, nil)
			if len(ids) == 0 || packet == nil {
				t.Fatal("no work in the packet")
			}
		})
	}
}

// TestScanSettingSelection gives the Agent's intake the two selected runs of
// the scanner's TestSettingsCompatibility. The run of the carrier entry has
// every setting record of the full run as work; the run of another entry has
// none, because a selection never moves a setting record to a remaining
// entry.
func TestScanSettingSelection(t *testing.T) {
	full := settingFindings(t, settingCapture(t, "php"))
	for _, c := range []struct {
		name string
		want int
	}{{"php-carrier-only", len(full)}, {"php-other-only", 0}} {
		t.Run(c.name, func(t *testing.T) {
			raw := settingCapture(t, c.name)
			selected := settingFindings(t, raw)
			_, ids := sharedPacket(t, raw, nil)
			work := 0
			for id := range ids {
				if selected[id] {
					if !full[id] {
						t.Fatalf("setting finding %s is not one of the full run's", id)
					}
					work++
				}
			}
			if work != c.want || len(selected) != c.want {
				t.Fatalf("setting work items %d, setting findings %d, want %d", work, len(selected), c.want)
			}
		})
	}
}
