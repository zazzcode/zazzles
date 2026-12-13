package cli

import (
	"encoding/json"
	"path"
	"path/filepath"
	"slices"
	"testing"
)

type coverageProjectPasses struct {
	Passes []coveragePass `json:"passes"`
}

type coveragePass struct {
	Source         string          `json:"source"`
	SnapshotSHA256 string          `json:"snapshot_sha256"`
	SourcesBound   bool            `json:"sources_bound"`
	RawSources     json.RawMessage `json:"raw_sources"`
}

type coverageRawSource struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

func requireCoveragePass(t *testing.T, projects []coverageProjectPasses, source string) coveragePass {
	t.Helper()
	for _, project := range projects {
		for _, pass := range project.Passes {
			if pass.Source == source {
				return pass
			}
		}
	}
	t.Fatalf("coverage is missing the pass for %s", source)
	return coveragePass{}
}

func checkCoverageRawSources(t *testing.T, pass coveragePass, want ...coverageRawSource) {
	t.Helper()
	if len(want) == 0 {
		if pass.RawSources != nil {
			t.Errorf("%s: raw_sources must be omitted, got %s", pass.Source, pass.RawSources)
		}
		return
	}
	var got []coverageRawSource
	if pass.RawSources != nil {
		if err := json.Unmarshal(pass.RawSources, &got); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("%s: raw_sources = %v, want %v", pass.Source, got, want)
	}
}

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
