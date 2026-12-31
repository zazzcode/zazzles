package digest

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// The runtime the digest assumes comes from the project's declared floor. The container images
// the audit already recorded for the project say what the project is built and run on, so the
// run condition names them beside the floor: a planner sees the difference.
func TestRuntimeConditionNamesTheImagesDeclared(t *testing.T) {
	f := newFixture(t)
	f.runtime("20.0.0", "24.x")
	f.declare("zz-host", "^1.0.0", "prod", "1.0.0")
	location := loc("zz-host")
	f.affected(location, "zz-host", "1.0.0", "prod", "high", "zz-host")
	f.rec("rec-1", "zz-host", "candidate-found", location)
	f.action("direct-upgrade", "zz-host", location, "1.0.0", "1.0.1", "patch", "rec-1")
	f.cover(location)
	in := f.input()
	in.Findings.Platform = &model.Platform{Images: []model.PlatformImage{
		{ID: "a", File: "Dockerfile", Repository: "docker.io/library/node", Tag: "22-slim"},
		{ID: "b", File: "mocks/Dockerfile", Repository: "docker.io/library/node", Tag: "22-slim"},
		{ID: "c", File: "docker-compose.yml", Repository: "docker.io/library/postgres", Tag: "16-alpine"},
		{ID: "d", File: "other/Dockerfile", Repository: "docker.io/library/node", Tag: "18"},
	}}
	in.Findings.Projects[0].Dir = "."
	res := built(t, in)
	got := res.Header.Projects[0].Runtime.State
	if !strings.Contains(got, "images declare `node:18`, `node:22-slim`") || strings.Contains(got, "postgres") {
		t.Fatalf("runtime condition: %s", got)
	}
	if !strings.HasPrefix(got, "`node` `20.0.0`") {
		t.Fatalf("the declared floor stays first: %s", got)
	}
}

// A project in a subdirectory names only the images under it.
func TestRuntimeConditionNamesOnlyTheProjectsImages(t *testing.T) {
	images := []model.PlatformImage{
		{File: "app/Dockerfile", Repository: "docker.io/library/node", Tag: "22"},
		{File: "other/Dockerfile", Repository: "docker.io/library/node", Tag: "18"},
	}
	if got := runtimeImages("node", "app", images); got != "`node:22`" {
		t.Fatalf("images = %q", got)
	}
	if got := runtimeImages("php", ".", images); got != "" {
		t.Fatalf("no php image, got %q", got)
	}
}
