package platform

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestServiceDeclarations(t *testing.T) {
	target := t.TempDir()
	writePlatformFixture(t, target, "compose.yml", "services:\n  mongo:\n    image: 'mongo:4.4'\n")
	writePlatformFixture(t, target, ".github/workflows/ci.yml", "jobs:\n  test:\n    container: node:22\n    services:\n      db:\n        image: mongo:7.0\n    steps:\n      - run: docker run -d -p 27017:27017 mongo:6.0\n")
	writePlatformFixture(t, target, ".travis.yml", "script:\n  - docker run -d -p 27017:27017 mongo:4.0\n")
	writePlatformFixture(t, target, "package.json", "{\n  \"scripts\": {\n    \"db\": \"docker run --name mongo -e TOKEN=hidden mongo:latest\"\n  }\n}\n")
	images, _, limits := Discover(target)
	if len(limits) != 0 || len(images) != 6 {
		t.Fatalf("want six declarations without limits, got %+v, %v", images, limits)
	}
	seen := map[string]bool{}
	for _, image := range images {
		if image.ID == "" || image.Line < 1 || seen[image.ID] {
			t.Fatalf("invalid provenance: %+v", image)
		}
		seen[image.ID] = true
		if image.Tag == "latest" && (image.State != "floating" || image.Environment != "local") {
			t.Fatalf("floating evidence was overstated: %+v", image)
		}
	}
	for _, expected := range []string{"docker.io/library/mongo:4.0", "docker.io/library/mongo:4.4", "docker.io/library/mongo:7.0"} {
		found := false
		for _, image := range images {
			found = found || image.Reference == expected
		}
		if !found {
			t.Errorf("missing %s", expected)
		}
	}
	encoded, _ := json.Marshal(images)
	if strings.Contains(string(encoded), "hidden") {
		t.Fatal("shell environment value leaked into declarations")
	}
}

func TestImageDeclarations(t *testing.T) {
	target := t.TempDir()
	digest := "sha256:" + strings.Repeat("f", 64)
	writePlatformFixture(t, target, "Dockerfile", "ARG BASE=example.com:5555/org/runtime:1.2@"+digest+"\nFROM --platform=linux/amd64 ${BASE} AS build\nFROM scratch AS empty\nFROM build AS copy\nFROM ${UNKNOWN}\n")
	images, _, limits := Discover(target)
	if len(images) != 4 || len(limits) != 0 {
		t.Fatalf("unexpected declarations: %+v, %v", images, limits)
	}
	base := images[0]
	if base.Repository != "example.com:5555/org/runtime" || base.Tag != "1.2" || base.Digest != digest || base.Platform != "linux/amd64" || base.State != "default" || base.Role != "build" {
		t.Errorf("unexpected default base: %+v", base)
	}
	if images[1].State != "scratch" || images[2].State != "stage_alias" || images[3].Role != "final" || images[3].State != "unresolved" || images[3].Reference != "" {
		t.Errorf("incorrect Docker stage evidence: %+v", images)
	}
	second, _, _ := Discover(target)
	if !reflect.DeepEqual(images, second) {
		t.Fatal("declarations are not deterministic")
	}
}

func TestSymfonyStaticAssociation(t *testing.T) {
	target := t.TempDir()
	writePlatformFixture(t, target, "app/compose.yaml", "services:\n  db:\n    image: 'mongo:4.4'\n")
	writePlatformFixture(t, target, "other/compose.yaml", "services:\n  db:\n    image: 'mongo:7.0'\n")
	writePlatformFixture(t, target, "app/config/packages/doctrine_mongodb.yaml", "doctrine_mongodb:\n  connections:\n    local:\n      server: mongodb://admin:secret@db:27017/test\n    unresolved:\n      server: '%env(MONGODB_URL)%'\n")
	writePlatformFixture(t, target, ".zazzles/ephemeral/compose.yaml", "services:\n  bad:\n    image: mongo:3.0\n")
	outside := t.TempDir()
	writePlatformFixture(t, outside, "compose.yaml", "services:\n  bad:\n    image: mongo:2.0\n")
	if err := os.Symlink(filepath.Join(outside, "compose.yaml"), filepath.Join(target, "compose.yml")); err != nil {
		t.Fatal(err)
	}
	images, connections, _ := Discover(target)
	if len(images) != 2 || len(connections) != 2 || connections[0].Project != "app" || connections[0].ImageID != images[0].ID || connections[1].ImageID != "" || connections[1].Reason == "" {
		t.Fatalf("incorrect association: %+v, %+v", images, connections)
	}
	encoded, _ := json.Marshal(connections)
	for _, secret := range []string{"admin", "secret", "MONGODB_URL"} {
		if strings.Contains(string(encoded), secret) {
			t.Fatalf("persisted credential or source fragment %q", secret)
		}
	}
}

func TestDiscoveryIgnoresShellAndDockerfileEmbeddedText(t *testing.T) {
	target := t.TempDir()
	writePlatformFixture(t, target, "Dockerfile", "FROM alpine:3.20 AS build\nRUN <<TEXT\n\tTEXT\nFROM malformed:tag\nTEXT\nFROM alpine:3.21\n")
	writePlatformFixture(t, target, "package.json", `{"scripts":{"text":"echo 'docker run bad:1.0'","dynamic":"docker run --env $OPTIONS mongo:4.0","two":"docker run --rm node:22 && docker container run --platform linux/arm64 mongo:7.0"}}`)
	images, _, limits := Discover(target)
	if len(images) != 5 || len(limits) != 0 {
		t.Fatalf("unexpected command or heredoc declarations: %+v, %v", images, limits)
	}
	for _, image := range images {
		if strings.Contains(image.Reference, "malformed") || strings.Contains(image.Reference, "bad") ||
			(image.Name == "dynamic" && image.State != "unresolved") {
			t.Fatalf("overstated embedded or dynamic image: %+v", image)
		}
	}
}

func TestDiscoverySkipsShellHeredocBodies(t *testing.T) {
	target := t.TempDir()
	writePlatformFixture(t, target, ".github/workflows/ci.yml", "jobs:\n"+
		"  test:\n"+
		"    steps:\n"+
		"      - run: |\n"+
		"          cat <<'EXAMPLE'\n"+
		"          docker run --env $(printf placeholder) mongo:4.0\n"+
		"          EXAMPLE\n"+
		"          docker run --rm mongo:7.0\n")
	writePlatformFixture(t, target, "package.json", `{"scripts":{"documentation":"cat <<-EXAMPLE\n\tdocker run mongo:4.2\n\tEXAMPLE\ndocker run mongo:8.0","quoted":"echo '<<EXAMPLE' && docker run mongo:6.0"}}`)
	images, _, limits := Discover(target)
	if len(limits) != 0 || len(images) != 3 {
		t.Fatalf("want only real declarations, got %+v, %v", images, limits)
	}
	versions := map[string]bool{"7.0": true, "8.0": true, "6.0": true}
	for _, image := range images {
		if !versions[image.Tag] {
			t.Fatalf("Docker text was treated as a declaration: %+v", image)
		}
		delete(versions, image.Tag)
		if image.Tag == "7.0" && image.Line != 8 {
			t.Fatalf("heredoc changed location of actual CI command: %+v", image)
		}
	}
}

func writePlatformFixture(t *testing.T, root, relative, content string) {
	t.Helper()
	file := filepath.Join(root, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

// TestWorkflowNamedLikeAPipeline: the folder decides what a file is. A GitHub workflow whose name
// begins as an Azure pipeline's does keeps its setup steps and its container, and the same name
// outside the workflows is read as a pipeline.
func TestWorkflowNamedLikeAPipeline(t *testing.T) {
	target := t.TempDir()
	writePlatformFixture(t, target, ".github/workflows/azure-pipelines-mirror.yml", `jobs:
  verify:
    container: example.com/tools/builder:4
    steps:
      - uses: actions/setup-node@v4
        with: {node-version: 22}
      - task: Maven@4
        inputs: {jdkVersionOption: '1.11'}
`)
	writePlatformFixture(t, target, "ci/azure-pipelines-mirror.yml", "steps:\n- task: Maven@4\n  inputs: {jdkVersionOption: '1.17'}\n")
	images, _, limits, sites := DiscoverRuntimes(target)
	if len(images) != 1 || images[0].Repository != "example.com/tools/builder" || len(limits) != 0 {
		t.Errorf("the workflow's container: %+v, %v", images, limits)
	}
	if len(sites.Steps) != 2 || len(sites.Unreadable) != 0 {
		t.Fatalf("steps %+v, unreadable %v", sites.Steps, sites.Unreadable)
	}
	for _, step := range sites.Steps {
		want := RuntimeStep{File: ".github/workflows/azure-pipelines-mirror.yml", Job: "verify", Runtime: "node", Input: "node-version", Value: "22", Line: step.Line}
		if step.AzureTask {
			want = RuntimeStep{File: "ci/azure-pipelines-mirror.yml", Job: "steps", Runtime: "java", Input: "jdkVersionOption", Value: "1.17", Line: step.Line, AzureTask: true}
		}
		if !reflect.DeepEqual(step, want) {
			t.Errorf("step %+v, want %+v", step, want)
		}
	}
}

// TestPipelinesLeaveTheOtherDeclarations: pipelines that are too large, or that use up what may be
// read of them, are listed as unreadable. They set no platform limit, and a declaration that the
// walk meets after them is read.
func TestPipelinesLeaveTheOtherDeclarations(t *testing.T) {
	target := t.TempDir()
	full := strings.Repeat("#", declarationBytes)
	for i := range discoveryBytes / declarationBytes {
		writePlatformFixture(t, target, fmt.Sprintf("ci/%02d/azure-pipelines.yml", i), full)
	}
	writePlatformFixture(t, target, "ci/large/azure-pipelines.yml", full+"#")
	writePlatformFixture(t, target, "ci/rest/azure-pipelines.yml", "steps: []\n")
	writePlatformFixture(t, target, "service/Dockerfile", "FROM example.com/tools/runner:2\n")
	images, _, limits, sites := DiscoverRuntimes(target)
	if len(images) != 1 || len(limits) != 0 {
		t.Errorf("images %+v, limits %v", images, limits)
	}
	if want := []string{"ci/large/azure-pipelines.yml", "ci/rest/azure-pipelines.yml"}; !slices.Equal(sites.Unreadable, want) {
		t.Errorf("unreadable %v, want %v", sites.Unreadable, want)
	}
}
