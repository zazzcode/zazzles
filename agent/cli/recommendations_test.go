package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	audit "github.com/zazzcode/zazzles/audit/cli"
)

func TestRecommendationGate(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(dir, "repo")
	if err := os.Mkdir(repo, 0700); err != nil {
		t.Fatal(err)
	}
	capture := frozenFixture(t, dir, repo)
	req := capture("1.1.0", false)
	gate := func(want int) {
		t.Helper()
		file := put(t, filepath.Join(dir, "request.json"), req)
		var out, log bytes.Buffer
		if code := journeyCommand([]string{"inspect", "--require-recommendations", file}, "", &out, &log); code != want {
			t.Fatalf("inspect exit %d, want %d: %s", code, want, log.String())
		}
		var result struct {
			Available *bool `json:"recommendations_available"`
			Qualified bool  `json:"qualified"`
		}
		if err := json.Unmarshal(out.Bytes(), &result); err != nil || result.Available == nil || *result.Available != (want == 0) || !result.Qualified {
			t.Fatalf("expected separate recommendation and detector decisions: %v %s", err, out.String())
		}
	}
	gate(2)
	bundle := req.Bundles[0].Directory
	var log bytes.Buffer
	if code := audit.Run([]string{"enrich", "--out", bundle, "--remediation-facts", "--offline", "--no-cache"}, audit.Env{}, &log, &log); code != 0 {
		t.Fatalf("offline enrich %d: %s", code, log.String())
	}
	req, err = inventory(repo, req.Revision, bundle)
	if err != nil {
		t.Fatal(err)
	}
	gate(0)
}
