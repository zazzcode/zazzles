package intake

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/yarnlock"
	"gopkg.in/yaml.v3"
)

type dependencySelectors[T any] struct {
	Dependencies map[string]T `json:"dependencies" yaml:"dependencies"`
	Dev          map[string]T `json:"devDependencies" yaml:"devDependencies"`
	Optional     map[string]T `json:"optionalDependencies" yaml:"optionalDependencies"`
}

type pnpmSelector struct {
	Specifier string `yaml:"specifier"`
	Version   string `yaml:"version"`
}

func verifyLockedSelectors(ecosystem string, lock []byte, manifests map[string][]byte) error {
	declared := make(map[string]dependencySelectors[string], len(manifests))
	for _, member := range slices.Sorted(maps.Keys(manifests)) {
		var selectors *dependencySelectors[string]
		if json.Unmarshal(manifests[member], &selectors) != nil || selectors == nil {
			return fmt.Errorf("workspace %q has unsupported package.json dependency selectors", member)
		}
		declared[member] = *selectors
	}
	switch ecosystem {
	case "npm":
		return verifyNpmSelectors(lock, declared)
	case "pnpm":
		return verifyPnpmSelectors(lock, declared)
	case "yarn":
		return verifyYarnSelectors(lock, declared, manifests)
	}
	return fmt.Errorf("dependency selector reconciliation is unsupported for %q", ecosystem)
}

func verifyNpmSelectors(data []byte, declared map[string]dependencySelectors[string]) error {
	var lock struct {
		Version  int                                     `json:"lockfileVersion"`
		Packages map[string]*dependencySelectors[string] `json:"packages"`
	}
	if json.Unmarshal(data, &lock) != nil || (lock.Version != 2 && lock.Version != 3) || lock.Packages == nil {
		return fmt.Errorf("unsupported npm lockfile for dependency selector reconciliation; expected v2 or v3 packages")
	}
	for _, member := range slices.Sorted(maps.Keys(declared)) {
		name := member
		if member == "." {
			name = ""
		}
		entry := lock.Packages[name]
		if entry == nil {
			return fmt.Errorf("workspace %q is missing from npm lockfile packages", member)
		}
		if err := compareDependencySelectors(member, declared[member], *entry); err != nil {
			return err
		}
	}
	return nil
}

func verifyPnpmSelectors(data []byte, declared map[string]dependencySelectors[string]) error {
	var lock struct {
		Version   string                                        `yaml:"lockfileVersion"`
		Importers map[string]*dependencySelectors[pnpmSelector] `yaml:"importers"`
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	if decoder.Decode(&lock) != nil || lock.Version != "9.0" || lock.Importers == nil || decoder.Decode(&yaml.Node{}) != io.EOF {
		return fmt.Errorf("unsupported pnpm lockfile for dependency selector reconciliation; expected one v9 document with importers")
	}
	for _, member := range slices.Sorted(maps.Keys(declared)) {
		entry := lock.Importers[member]
		if entry == nil {
			return fmt.Errorf("workspace %q is missing from pnpm lockfile importers", member)
		}
		locked := dependencySelectors[string]{
			Dependencies: pnpmSpecifiers(entry.Dependencies),
			Dev:          pnpmSpecifiers(entry.Dev),
			Optional:     pnpmSpecifiers(entry.Optional),
		}
		if err := compareDependencySelectors(member, declared[member], locked); err != nil {
			return err
		}
	}
	return nil
}

// verifyYarnSelectors reconciles through internal/yarnlock, as Audit resolves (Audit 06 D-5):
// every declared selector of every member resolves to a lockfile key, by the member's locator
// for a range Yarn bound to it, or in v1 to the member whose package name it is. Berry also
// records each member's declarations in its workspace entry; that entry must declare the same
// names with the same ranges, Yarn's default npm: protocol aside. v1 records none, so it gives
// no reverse check. resolutions are not applied: Yarn keys a resolved package by its declared
// range, so a declaration with no key of its own is drift.
func verifyYarnSelectors(data []byte, declared map[string]dependencySelectors[string], manifests map[string][]byte) error {
	lock, err := yarnlock.Read(data)
	if err != nil {
		return fmt.Errorf("yarn.lock could not be read: %v", err)
	}
	var d yarnlock.Declarations
	for _, member := range slices.Sorted(maps.Keys(manifests)) {
		var named struct{ Name string }
		_ = json.Unmarshal(manifests[member], &named)
		m := yarnlock.Member{Dir: member}
		if yarnlock.ValidName(named.Name) {
			m.Name = named.Name
		}
		d.Members = append(d.Members, m)
	}
	workspaces := map[string]yarnlock.Entry{}
	for _, e := range lock.Entries {
		if e.Kind == yarnlock.Workspace {
			workspaces[e.Member] = e
		}
	}
	for _, m := range d.Members {
		selectors := declared[m.Dir]
		ranges := map[string]string{}
		for _, group := range []struct {
			name     string
			selected map[string]string
		}{{"dependencies", selectors.Dependencies}, {"devDependencies", selectors.Dev}, {"optionalDependencies", selectors.Optional}} {
			for _, name := range slices.Sorted(maps.Keys(group.selected)) {
				rng := group.selected[name]
				if _, gap := lock.Resolve(m.Locator(), name, rng, d); strings.TrimSpace(rng) == "" || gap != "" {
					return fmt.Errorf("workspace %q %s selector for %q is missing or differs in the lockfile", m.Dir, group.name, name)
				}
				ranges[name] = rng
			}
		}
		if lock.Format != yarnlock.Berry {
			continue
		}
		entry, ok := workspaces[m.Dir]
		if !ok {
			return fmt.Errorf("workspace %q is missing from yarn.lock workspace entries", m.Dir)
		}
		recorded := maps.Clone(entry.Dependencies)
		if recorded == nil {
			recorded = map[string]string{}
		}
		maps.Copy(recorded, entry.Optional)
		for _, name := range slices.Sorted(maps.Keys(ranges)) {
			if got, want := recorded[name], ranges[name]; got != want && got != "npm:"+want {
				return fmt.Errorf("workspace %q selector for %q is missing or differs in the lockfile", m.Dir, name)
			}
		}
		for _, name := range slices.Sorted(maps.Keys(recorded)) {
			if _, exists := ranges[name]; !exists {
				return fmt.Errorf("workspace %q selector for %q has no matching manifest declaration", m.Dir, name)
			}
		}
	}
	return nil
}

func pnpmSpecifiers(entries map[string]pnpmSelector) map[string]string {
	selectors := make(map[string]string, len(entries))
	for name, entry := range entries {
		specifier := entry.Specifier
		if strings.TrimSpace(entry.Version) == "" {
			specifier = ""
		}
		selectors[name] = specifier
	}
	return selectors
}

func compareDependencySelectors(member string, declared, locked dependencySelectors[string]) error {
	for _, group := range []struct {
		name             string
		declared, locked map[string]string
	}{
		{"dependencies", declared.Dependencies, locked.Dependencies},
		{"devDependencies", declared.Dev, locked.Dev},
		{"optionalDependencies", declared.Optional, locked.Optional},
	} {
		for _, name := range slices.Sorted(maps.Keys(group.declared)) {
			want, got := group.declared[name], group.locked[name]
			if strings.TrimSpace(want) == "" || want != got {
				return fmt.Errorf("workspace %q %s selector for %q is missing or differs in the lockfile", member, group.name, name)
			}
		}
		for _, name := range slices.Sorted(maps.Keys(group.locked)) {
			if _, exists := group.declared[name]; !exists {
				return fmt.Errorf("workspace %q %s selector for %q has no matching manifest declaration", member, group.name, name)
			}
		}
	}
	return nil
}
