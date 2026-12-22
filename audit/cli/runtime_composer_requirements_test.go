package cli

import (
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

func TestComposerRuntimeActionChecksBoundExtensions(t *testing.T) {
	parallel(t)
	registry := runtimeFixtureRegistry(t, "php-conflict")
	stub := func(req *http.Request) (*http.Response, error) {
		res, err := registry(req)
		if err != nil || !strings.HasSuffix(req.URL.Path, "zz/easy.json") {
			return res, err
		}
		data, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			return nil, err
		}
		return releaseReply([]byte(strings.Replace(string(data), `"php": ">=8.1"`, `"php": ">=8.1", "ext-json": ">=8.2"`, 1)))
	}
	for _, c := range []struct {
		pinned, prerequisite string
		incompatible         bool
	}{
		{"8.1.27", "runtime-upgrade", false},
		{"8.2.27", "", false},
		{"8.0.27", "", true},
	} {
		t.Run(c.pinned, func(t *testing.T) {
			out := phpFixtureRunOn(t, "php-conflict", stub, func(target string) {
				editJSON(t, filepath.Join(target, "composer.json"), func(doc map[string]any) {
					doc["require"].(map[string]any)["ext-json"] = "*"
					doc["config"].(map[string]any)["platform"] = map[string]any{"php": "8.1.27", "ext-json": c.pinned}
				})
			})
			entry := readRecommendationCompanion(t, out).Candidates[0]
			if c.incompatible {
				if entry.Recommendations == nil || !slices.ContainsFunc(*entry.Recommendations, func(r facts.Recommendation) bool {
					return r.Controller.Name == "zz/easy" && r.Reason == "runtime_incompatible"
				}) {
					t.Errorf("independently pinned extension %s did not block zz/easy", c.pinned)
				}
				return
			}
			if entry.Plan == nil || !slices.ContainsFunc(entry.Plan.Actions, func(a facts.PlanAction) bool {
				return a.Package == "zz/easy" && a.Target == "1.0.1" && a.Prerequisite == c.prerequisite
			}) {
				t.Errorf("extension %s: want zz/easy plan with prerequisite %q, got %+v", c.pinned, c.prerequisite, entry.Plan)
			}
		})
	}
}

func TestComposerRuntimeImpactUsesConstraintBoundaries(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		spec, reason string
		needsNewLine bool
	}{
		{">=8.3.40", "requires_newer_patch", false},
		{">=8.3.41", "requires_newer_patch", false},
		{">8.3.101", "requires_newer_patch", false},
		{">=8.7", "requires_newer", true},
		{"!=8.3.*", "excludes_line", false},
	} {
		t.Run(tc.spec, func(t *testing.T) {
			out := phpFixtureRun(t, "php-conflict", func(target string) {
				editJSON(t, filepath.Join(target, "composer.json"), func(doc map[string]any) {
					doc["config"].(map[string]any)["platform"] = map[string]any{"php": "8.3.0"}
					doc["require"].(map[string]any)["php"] = ">=8.1"
				})
				editJSON(t, filepath.Join(target, "composer.lock"), func(doc map[string]any) {
					doc["packages"].([]any)[0].(map[string]any)["require"] = map[string]any{"php": tc.spec}
					delete(doc, "platform-overrides")
				})
			})
			base := baselineOf(t, out)
			if base.Current != "8.3.0" || !slices.ContainsFunc(base.Impact, func(row facts.RuntimeImpact) bool {
				return row.Package == "zz/easy" && row.Line == "8.3" && row.Reason == tc.reason
			}) || slices.Contains(base.Limits, "recommended_below_locked_minimum") != tc.needsNewLine {
				t.Errorf("constraint %s: want reason %s, newer line limit=%t, got impact=%+v limits=%v",
					tc.spec, tc.reason, tc.needsNewLine, base.Impact, base.Limits)
			}
		})
	}
}
