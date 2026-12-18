package codescan

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/reportversion"
)

// TestJudgmentGroupsAnyCount mirrors the scanner's reader: the digest of a
// record's path groups covers every group, whatever their count. A digest
// over only the first five of seven groups is refused (352.10).
func TestJudgmentGroupsAnyCount(t *testing.T) {
	sha := func(i int) *string { s := fmt.Sprintf("%064x", i+1); return &s }
	aggregate := func(groups []judgmentPathGroup, n int) string {
		parts := []string{}
		for _, g := range groups[:n] {
			parts = append(parts, str(g.Digest))
		}
		return digest([]byte("path-groups:" + strings.Join(parts, ",")))
	}
	current := make([]judgmentPathGroup, 7)
	unsent := make([]judgmentPathGroup, 7)
	for i := range current {
		current[i] = judgmentPathGroup{Group: i, Digest: sha(i), Status: "completed"}
		unsent[i] = judgmentPathGroup{Group: i, Status: "not_run"}
		if i < 5 {
			unsent[i] = current[i]
		}
	}
	for _, tt := range []struct {
		name   string
		groups []judgmentPathGroup
		agg    string
		slots  int
	}{
		{"seven groups", current, aggregate(current, 7), 7},
		{"five sent of seven, digest over seven", unsent, aggregate(unsent, 7), 5},
		{"seven sent, digest over the first five", current, aggregate(current, 5), -1},
		{"five sent of seven, digest over the first five", unsent, aggregate(unsent, 5), -1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			slots, err := indexJudgmentGroups(map[judgmentKey]observedRequest{}, "u", "split", tt.groups, tt.agg, true, true)
			if (err == nil) != (tt.slots >= 0) || err == nil && slots != tt.slots {
				t.Fatalf("slots=%d err=%v", slots, err)
			}
		})
	}
}

// TestJudgedRunShare mirrors the scanner's reader: a judged run records the
// follow-up share 100, and a run that records another share gets the
// scanner's rescan message under invalid_schema, with no inspection.
func TestJudgedRunShare(t *testing.T) {
	reference := filepath.Join("..", "..", "..", "scan", "testdata", "remediation", "shared-helper", "reference", "before")
	for _, share := range []int{25, 0, 99} {
		dir := t.TempDir()
		for _, name := range []string{"findings.json", "scan-run.json"} {
			raw, err := os.ReadFile(filepath.Join(reference, name))
			if err != nil {
				t.Fatal(err)
			}
			if name == "scan-run.json" {
				changed := bytes.Replace(raw, []byte(`"follow_up_percent":100`), []byte(`"follow_up_percent":`+strconv.Itoa(share)), 1)
				if bytes.Equal(changed, raw) {
					t.Fatal("the reference records no share of 100")
				}
				raw = changed
			}
			if err := os.WriteFile(filepath.Join(dir, name), raw, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		want := "invalid_schema: " + (&reportversion.OtherVersionError{Field: "judgment.caps.follow_up_percent", Found: strconv.Itoa(share), Want: "100"}).Error()
		if _, err := loadCapture(dir, new(budget)); err == nil || err.Error() != want {
			t.Errorf("share %d: %v, want %q", share, err, want)
		}
	}
}
