package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestScanSettingScope runs scan-packet over the scanner's pinned PHP and
// Express reports with setting scopes, and over the PHP report with its
// scopes removed as a build before setting scopes wrote it. Each packet
// validates against the closed v1 packet schema, so a scope changes nothing
// the Agent hands on.
func TestScanSettingScope(t *testing.T) {
	for _, name := range []string{"php", "express", "php-old"} {
		t.Run(name, func(t *testing.T) {
			capture := name
			if name == "php-old" {
				capture = "php"
			}
			raw, err := os.ReadFile(filepath.Join("..", "..", "scan", "cli", "testdata", "setting-scope", "capture-"+capture+".json"))
			if err != nil {
				t.Fatal(err)
			}
			if name == "php-old" {
				var doc map[string]any
				if err := json.Unmarshal(raw, &doc); err != nil {
					t.Fatal(err)
				}
				delete(doc, "applications")
				for _, u := range doc["uses"].([]any) {
					delete(u.(map[string]any), "setting_scope")
				}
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
