package nativecandidate

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestNativeDocumentSchemas(t *testing.T) {
	for _, name := range []string{"request", "result", "item"} {
		b, err := os.ReadFile(filepath.Join("../../schema", "zazzles.native."+name+".v1.schema.json"))
		if err != nil {
			t.Fatal(err)
		}
		var schema struct {
			Additional *bool                      `json:"additionalProperties"`
			Properties map[string]json.RawMessage `json:"properties"`
			Required   []string                   `json:"required"`
		}
		if err := json.Unmarshal(b, &schema); err != nil || schema.Additional == nil || *schema.Additional || len(schema.Required) == 0 {
			t.Fatalf("%s invalid schema %v", name, err)
		}
		var id struct {
			Const string `json:"const"`
		}
		if err := json.Unmarshal(schema.Properties["schema"], &id); err != nil || id.Const != "zazzles.native."+name+"/v1" {
			t.Fatalf("wrong schema identity for %s", name)
		}
	}
}
