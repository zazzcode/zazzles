package walk

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestWalkPackageFoldersClosedListAndExclusions(t *testing.T) {
	root := tree(t,
		"package.json",
		"svc-py-1/pyproject.toml",
		"svc-py-2/setup.py",
		"svc-py-3/requirements.txt",
		"svc-py-4/Pipfile",
		"svc-php/composer.json",
		"svc-java-1/pom.xml",
		"svc-java-2/build.gradle",
		"svc-java-3/build.gradle.kts",
		"svc-go/go.mod",
		// Multiple package files in one folder still produce one entry.
		"svc-py-1/requirements.txt",
		// Nested folder without a package file is not listed.
		"svc-py-1/src/handlers/app.py",
		// Skipped directories are excluded even when they contain package files.
		"node_modules/pkg/package.json",
		"vendor/pkg/composer.json",
		".git/go.mod",
		"dist/package.json",
		"venv/requirements.txt",
		"custom-skip/go.mod",
	)
	// A symlink named like a package file is not a regular file and is ignored.
	symDir := filepath.Join(root, "sym-only")
	if err := os.MkdirAll(symDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "package.json"), filepath.Join(symDir, "package.json")); err != nil {
		t.Fatal(err)
	}

	result, err := Walk(root, Options{SkipDirs: []string{"custom-skip"}})
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}

	want := []string{
		".",
		"svc-go",
		"svc-java-1",
		"svc-java-2",
		"svc-java-3",
		"svc-php",
		"svc-py-1",
		"svc-py-2",
		"svc-py-3",
		"svc-py-4",
	}
	if !slices.Equal(result.PackageFolders, want) {
		t.Fatalf("PackageFolders = %v, want %v", result.PackageFolders, want)
	}
}

func TestWalkPackageFoldersEmptyIsNonNil(t *testing.T) {
	root := tree(t, "src/app.js", "README.md")

	result, err := Walk(root, Options{})
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	if result.PackageFolders == nil || len(result.PackageFolders) != 0 {
		t.Fatalf("PackageFolders = %#v, want empty non-nil slice", result.PackageFolders)
	}
}
