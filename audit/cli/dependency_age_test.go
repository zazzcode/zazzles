package cli

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

func TestStepTextDependencyTooNew(t *testing.T) {
	got := stepText(facts.RecommendationStep{Action: "upgrade-blocked", Package: "zz-a", Target: "2.0.0", Reason: "dependency_too_new:zz-new 1.0.0 2026-06-10T08:00:00Z"}, nil)
	if want := "zz-a → 2.0.0 clears it but needs a package newer than the minimum release age (zz-new 1.0.0 2026-06-10T08:00:00Z)"; got != want {
		t.Fatalf("%q, want %q", got, want)
	}
}

func TestStepTextUndatedDependency(t *testing.T) {
	got := stepText(facts.RecommendationStep{Action: "refresh", Package: "zz-a", Target: "1.0.1", UndatedDependencies: []string{"zz-new 1.0.0"}}, nil)
	if !strings.Contains(got, "publish time unknown: zz-new 1.0.0") {
		t.Fatal(got)
	}
}
