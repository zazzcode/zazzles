package nativecandidate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBatchLockReleasePolicy(t *testing.T) {
	makeLock := func(v string) []byte {
		return fmt.Appendf(nil, `{"lockfileVersion":3,"packages":{"":{},"node_modules/safe":{"version":%q}}}`, v)
	}
	tree := t.TempDir()
	if err := os.WriteFile(filepath.Join(tree, "package-lock.json"), makeLock("1.0.0"), 0600); err != nil {
		t.Fatal(err)
	}
	stamp := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	group := []batchGroup{{ID: "approved"}}
	for _, test := range []struct {
		name, version, approvedGroup string
		age                          time.Duration
		ok                           bool
	}{
		{"old stable within major", "1.2.0", "approved", 48 * time.Hour, true},
		{"release too recent", "1.2.0", "approved", time.Hour, false},
		{"approved for different action", "1.2.0", "other", 48 * time.Hour, false},
		{"major", "2.0.0", "approved", 48 * time.Hour, false},
		{"pre-release", "1.2.0-rc.1", "approved", 48 * time.Hour, false},
		{"unknown release", "1.2.1", "", 48 * time.Hour, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			plan := batchPlan{MinAgeHours: 24, assessedAt: stamp, Releases: []batchRelease{
				{Group: test.approvedGroup, Package: "safe", Version: test.version, PublishedAt: stamp.Add(-test.age)},
			}}
			err := checkBatchLockPolicy(plan, tree, map[string][]byte{"package-lock.json": makeLock(test.version)}, group)
			if (err == nil) != test.ok {
				t.Fatalf("policy = %v, want allowed=%v", err, test.ok)
			}
		})
	}
}

func TestBatchLockPreservesPackageIdentity(t *testing.T) {
	const baseline = `{"lockfileVersion":3,"packages":{"":{},"node_modules/safe":{"version":"1.0.0","integrity":"sha512-original"},"node_modules/member":{"link":true,"resolved":"apps/member"}}}`
	tree := t.TempDir()
	if err := os.WriteFile(filepath.Join(tree, "package-lock.json"), []byte(baseline), 0600); err != nil {
		t.Fatal(err)
	}
	for _, next := range []string{
		strings.Replace(baseline, "sha512-original", "sha512-other", 1),
		strings.Replace(baseline, "apps/member", "apps/other", 1),
	} {
		err := checkBatchLockPolicy(batchPlan{}, tree, map[string][]byte{"package-lock.json": []byte(next)}, nil)
		if err == nil || !strings.Contains(err.Error(), "same-version package identity") {
			t.Fatalf("identity change = %v", err)
		}
	}
}
