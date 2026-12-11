package nativecandidate

import (
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

type batchRelease struct {
	Group       string    `json:"group"`
	Package     string    `json:"package"`
	Version     string    `json:"version"`
	PublishedAt time.Time `json:"published_at"`
}

func (p batchPlan) validateReleases() error {
	if len(p.Releases) == 0 || len(p.Releases) > 8192 || p.MinAgeHours < 24 || p.MinAgeHours > 24*365 {
		return errors.New("release policy requires observed releases and at least a 24-hour floor")
	}
	groups := map[string]bool{}
	for _, group := range p.Groups {
		groups[group.ID] = true
	}
	seen := map[[3]string]bool{}
	for _, release := range p.Releases {
		key := [3]string{release.Group, release.Package, release.Version}
		if !groups[release.Group] || !npmName.MatchString(release.Package) ||
			!version.MatchString(release.Version) || release.PublishedAt.IsZero() || seen[key] {
			return errors.New("invalid approved release")
		}
		seen[key] = true
	}
	return nil
}

type batchInstalled struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	Link      bool   `json:"link"`
	Resolved  string `json:"resolved"`
	Integrity string `json:"integrity"`
}

func batchLockInventory(data []byte) (map[string]batchInstalled, error) {
	var lock struct {
		Version  int                       `json:"lockfileVersion"`
		Packages map[string]batchInstalled `json:"packages"`
	}
	// Frozen Audit rejects ambiguous lock keys before retention.
	if json.Unmarshal(data, &lock) != nil ||
		lock.Packages == nil || lock.Version < 2 || lock.Version > 3 {
		return nil, errors.New("invalid npm lock inventory")
	}
	for path, entry := range lock.Packages {
		_, name, installed := strings.Cut("/"+path, "/node_modules/")
		if !installed {
			delete(lock.Packages, path)
			continue
		}
		if i := strings.LastIndex(name, "/node_modules/"); i >= 0 {
			name = name[i+len("/node_modules/"):]
		}
		if entry.Name != "" && entry.Name != name || !npmName.MatchString(name) {
			return nil, errors.New("unapproved npm lock source alias")
		}
		entry.Name = name
		lock.Packages[path] = entry
	}
	return lock.Packages, nil
}

func checkBatchLockPolicy(plan batchPlan, tree string, changes map[string][]byte, groups []batchGroup) error {
	data, present := changes["package-lock.json"]
	if len(changes) != 1 || !present {
		return errors.New("lock refresh changed an unapproved path")
	}
	root, err := os.OpenRoot(tree)
	if err != nil {
		return err
	}
	defer root.Close()
	original, err := readAt(root, "package-lock.json", maxFileBytes)
	if err != nil {
		return err
	}
	before, err := batchLockInventory(original)
	if err != nil {
		return err
	}
	after, err := batchLockInventory(data)
	if err != nil {
		return err
	}

	groupIDs := map[string]bool{}
	for _, group := range groups {
		groupIDs[group.ID] = true
	}
	allowed := map[[2]string]bool{}
	floor := plan.assessedAt.Add(-time.Duration(plan.MinAgeHours) * time.Hour)
	for _, release := range plan.Releases {
		if groupIDs[release.Group] && !release.PublishedAt.After(floor) {
			allowed[[2]string{release.Package, release.Version}] = true
		}
	}
	for location, next := range after {
		prior, exists := before[location]
		if exists && prior == next {
			continue
		}
		if next.Link || prior.Link || exists && prior.Version == next.Version {
			return errors.New("lock refresh changed a workspace link or same-version package identity")
		}
		if !allowed[[2]string{next.Name, next.Version}] {
			return errors.New("resolved release lacks approval or publication age evidence")
		}
		if exists {
			if prior.Name != next.Name || !batchInRangeUpgrade(prior.Version, next.Version) {
				return errors.New("lock refresh changed a package name or crossed its prior major line")
			}
		} else if !batchKnownLine(before, next) {
			return errors.New("lock refresh added a package or an unapproved major line")
		}
	}
	for location, prior := range before {
		if prior.Link && !after[location].Link {
			return errors.New("lock refresh removed a workspace link")
		}
	}
	return nil
}

func batchKnownLine(before map[string]batchInstalled, next batchInstalled) bool {
	for _, prior := range before {
		if !prior.Link && prior.Name == next.Name && batchInRangeUpgrade(prior.Version, next.Version) {
			return true
		}
	}
	return false
}

func batchInRangeUpgrade(previous, next string) bool {
	if !version.MatchString(previous) || !version.MatchString(next) {
		return false
	}
	before, after := strings.Split(previous, "."), strings.Split(next, ".")
	if before[0] != after[0] {
		return false
	}
	for i := 1; i < len(before); i++ {
		left, leftErr := strconv.Atoi(before[i])
		right, rightErr := strconv.Atoi(after[i])
		if leftErr != nil || rightErr != nil {
			return false
		}
		if left != right {
			return right > left
		}
	}
	return true
}
