package planpage

import (
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// A package whose fixed version has an advisory of its own has a fix. The page says what stands in the way.
func TestStaysOpenBesideAReleaseThatHasAnAdvisory(t *testing.T) {
	for code, sentence := range map[string]string{
		"affected_release":       "An advisory names the newer version too.",
		"advisory_range_unknown": "An advisory does not say clearly whether the newer version is affected.",
	} {
		r := noLines(t)
		e := &r.Projects[0].Beside.StaysOpen[0]
		e.Reason = plan.Note{Code: code, Text: "in the way: GHSA-made-up"}
		e.Way.Text, e.NoFix = "The upgrade of old-shard to 2.0.0 is blocked.", nil
		page := firstPart(t, r, "-open")
		has(t, code, page, sentence+" Audit's own words in the way: GHSA-made-up", "The upgrade of old-shard to 2.0.0 is blocked.")
		lacks(t, code, page, "no release with a fix")
	}
}
