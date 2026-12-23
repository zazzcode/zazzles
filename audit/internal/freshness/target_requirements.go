package freshness

import (
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// TargetRequirements is what PyPI states that one recommended release requires, or the reason it
// is unknown. It stays apart from the candidate releases, so no recommendation can use it.
type TargetRequirements struct {
	Fetched      time.Time `json:"fetched,omitzero"`
	Requirements *[]string `json:"requirements,omitempty"`
	Reason       string    `json:"reason,omitempty"`
}

// Rule: at most TargetLookups requests and targetTime for all of them in one run. A target beyond
// that is unknown.
const TargetLookups = 100

var targetTime = 2 * time.Minute

var targetReasons = []string{model.NeedsTargetLimit, model.NeedsTargetTime, model.NeedsNotStated, model.NeedsUnreadable,
	"release_identity_unverified", "metadata_limit", "metadata_missing", "metadata_unavailable", "metadata_timeout"}

// TargetKey names a release in CandidateSnapshot.TargetRequirements.
func TargetKey(name, version string) string { return name + "@" + version }

// ReadTargetRequirements reads what one recommended public PyPI release requires. The caller runs
// it after every recommendation is made and has proven that the package is public.
func (c *CandidateClient) ReadTargetRequirements(ctx context.Context, name, version string) {
	if c.used.TargetRequirements == nil {
		c.used.TargetRequirements = map[string]TargetRequirements{}
	}
	key := TargetKey(name, version)
	if _, read := c.used.TargetRequirements[key]; read || model.PythonPackage(name) != name || name == "" || !model.IsPythonVersion(version) {
		return
	}
	switch {
	case c.targets == TargetLookups:
		c.used.TargetRequirements[key] = TargetRequirements{Reason: model.NeedsTargetLimit}
		return
	case c.targetTime >= targetTime:
		c.used.TargetRequirements[key] = TargetRequirements{Reason: model.NeedsTargetTime}
		return
	}
	c.targets++
	start := time.Now()
	bounded, stop := context.WithTimeout(ctx, targetTime-c.targetTime)
	defer stop()
	result, reason := c.document(bounded, "https://"+PyPI+"/pypi/"+url.PathEscape(name)+"/"+url.PathEscape(version)+"/json")
	c.targetTime += time.Since(start)
	switch {
	case reason == offlineMiss:
		reason = "metadata_missing"
	case reason != "" && bounded.Err() != nil && ctx.Err() == nil:
		reason = model.NeedsTargetTime
	}
	if reason != "" {
		c.used.TargetRequirements[key] = TargetRequirements{Reason: reason}
		return
	}
	read := readTargetRequirements(result.body, name, version)
	read.Fetched = result.fetched
	c.used.TargetRequirements[key] = read
}

// readTargetRequirements reads the list PyPI states for the release, whatever files it has.
func readTargetRequirements(body []byte, name, version string) TargetRequirements {
	var details pypiResponse
	if json.Unmarshal(body, &details) != nil {
		return TargetRequirements{Reason: "metadata_unavailable"}
	}
	if same, known := model.ComparePythonVersions(details.Info.Version, version); !known || same != 0 || model.PythonPackage(details.Info.Name) != name {
		return TargetRequirements{Reason: "release_identity_unverified"}
	}
	// PyPI answers null for a release without requirements and for one whose files do not state them.
	var stated *[]string
	if len(details.Info.RequiresDist) > 0 && json.Unmarshal(details.Info.RequiresDist, &stated) != nil {
		return TargetRequirements{Reason: model.NeedsUnreadable}
	}
	if stated == nil {
		return TargetRequirements{Reason: model.NeedsNotStated}
	}
	requirements := []string{}
	for _, text := range *stated {
		text = strings.TrimSpace(text)
		if _, ok := model.ParsePythonRequirement(text); !ok {
			return TargetRequirements{Reason: model.NeedsUnreadable}
		}
		requirements = append(requirements, text)
	}
	slices.Sort(requirements)
	return TargetRequirements{Requirements: new(slices.Compact(requirements))}
}

func validTargetRequirements(key string, t TargetRequirements) bool {
	name, version, ok := strings.Cut(key, "@")
	if !ok || name == "" || model.PythonPackage(name) != name || !model.IsPythonVersion(version) {
		return false
	}
	if t.Requirements == nil {
		return slices.Contains(targetReasons, t.Reason)
	}
	return t.Reason == "" && !t.Fetched.IsZero() && slices.IsSorted(*t.Requirements) && !slices.ContainsFunc(*t.Requirements, func(text string) bool {
		_, ok := model.ParsePythonRequirement(text)
		return !ok || strings.TrimSpace(text) != text
	})
}
