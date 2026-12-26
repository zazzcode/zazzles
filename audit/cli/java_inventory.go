package cli

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/cyclonedx"
)

// javaInventories reads the values of --java-inventory: the file for each directory of the target.
func javaInventories(values []string, out string) (map[string]string, error) {
	files := map[string]string{}
	for _, value := range values {
		dir, file, ok := strings.Cut(value, "=")
		if dir != "" {
			dir = path.Clean(dir) // app/ and ./app are app
		}
		if !ok || file == "" || !safeRelative(dir) {
			return nil, fmt.Errorf("--java-inventory %q: expected dir=file, with a directory relative to the target, or . for the target", value)
		}
		if files[dir] != "" {
			return nil, fmt.Errorf("--java-inventory names the directory %q twice", dir)
		}
		file, err := suppliedFile(file, out)
		if err != nil {
			return nil, fmt.Errorf("--java-inventory for the directory %q: %w", dir, err)
		}
		files[dir] = file
	}
	return files, nil
}

// supplyInventories gives each file to the project of its directory.
func (b *bundle) supplyInventories(files map[string]string) error {
	for _, dir := range slices.Sorted(maps.Keys(files)) {
		i := slices.IndexFunc(b.Manifest.Projects, func(p projectRun) bool {
			return p.Project.Dir == dir && model.EcosystemOf(p.Project.Ecosystem).Inventory
		})
		if i < 0 {
			return fmt.Errorf("--java-inventory names the directory %q, and Audit finds no pom.xml, build.gradle or build.gradle.kts in it", dir)
		}
		if p := b.Manifest.Projects[i].Project; p.Status == "excluded" {
			return fmt.Errorf("--java-inventory names the directory %q, and --ecosystems excludes its project (%s)", dir, p.Ecosystem)
		}
	}
	b.suppliedInventories = files
	return nil
}

// readSuppliedInventory reads the document that a build wrote, or says why it cannot be used. The
// reason names the file without its directory.
func readSuppliedInventory(file string) (inventory.Inventory, string) {
	unread := func(why string) (inventory.Inventory, string) {
		return inventory.Inventory{}, "the supplied inventory " + filepath.Base(file) + " could not be read: " + why
	}
	if _, err := os.Lstat(file); errors.Is(err, os.ErrNotExist) {
		return unread("there is no such file")
	}
	f, err := openRegular(os.Lstat, os.Open, file)
	switch {
	case errors.Is(err, os.ErrPermission):
		return unread("permission denied")
	case err != nil:
		return unread("not a regular file")
	}
	defer f.Close()
	// One byte more than the reader takes, so that it refuses a larger file.
	data, err := io.ReadAll(io.LimitReader(f, cyclonedx.MaxSize+1))
	if err != nil {
		return unread("reading it failed")
	}
	packages, err := cyclonedx.Read(filepath.Base(file), data)
	var refused *cyclonedx.Refused
	switch {
	case errors.As(err, &refused) && refused.Problem == cyclonedx.NoMavenPackage:
		return inventory.Inventory{}, "the supplied inventory names no Maven package with a version"
	case err != nil:
		return unread(err.Error())
	}
	return packages, ""
}
