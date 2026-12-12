package cli

import (
	"encoding/json"
	"path"
	"path/filepath"
	"testing"
)

func coverageRawSourceFile(t *testing.T, bundle, source string) string {
	t.Helper()
	var manifest struct {
		Projects []struct {
			Project struct{ Dir string }
			Python  []struct {
				Sources []struct {
					Source string
					Raw    struct{ Path string }
				}
			}
		}
	}
	if err := json.Unmarshal(get(t, filepath.Join(bundle, "raw", "run.json")), &manifest); err != nil {
		t.Fatal(err)
	}
	for _, project := range manifest.Projects {
		for _, pass := range project.Python {
			for _, raw := range pass.Sources {
				if path.Join(project.Project.Dir, raw.Source) == source && raw.Raw.Path != "" {
					return filepath.Join(bundle, filepath.FromSlash(raw.Raw.Path))
				}
			}
		}
	}
	t.Fatalf("manifest is missing the raw Python source for %s", source)
	return ""
}
