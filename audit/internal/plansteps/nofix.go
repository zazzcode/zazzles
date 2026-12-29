package plansteps

import (
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// noFixReasons are the answers of a search that read every newer release of a package and found none that
// clears it. The first one says less and is true for both.
var noFixReasons = []string{"no_clearing_release", "no_clearing_release_deprecated"}

// noFix says that no release clears any of the packages of an entry that stays open. It is nil when that
// is not known for each of them, or when the reason of the entry says it already.
func (b *shown) noFix(packages []digest.PackageCount, more int, reason string) *remediationplan.Note {
	says := func(code string) bool { return slices.Contains(noFixReasons, code) }
	if more > 0 || slices.ContainsFunc(strings.Split(reason, ", "), says) {
		return nil
	}
	code := ""
	for _, p := range packages {
		found := false
		for _, c := range b.remaining() {
			if c.Name != p.Name || c.Version != p.Version {
				continue
			}
			answer := b.noFixAt(c)
			if answer == "" {
				return nil
			}
			if found = true; code == "" {
				code = answer
			} else if code != answer {
				code = noFixReasons[0]
			}
		}
		if !found {
			return nil
		}
	}
	if code == "" {
		return nil
	}
	return &remediationplan.Note{Code: code, Text: model.ReasonText(code)}
}

// noFixAt gives the answer for one copy that the plan leaves open, or "". It is that of the plan's own next
// step. Where the plan has none, because it drops the route of today, another recommendation can have
// looked at the same copy. The answer comes from the releases and the advisories and not from the route.
func (b *shown) noFixAt(c facts.RecommendationCopy) string {
	if len(c.NextSteps) > 0 {
		return noFixIn(c.NextSteps)
	}
	if b.Candidates.Recommendations == nil {
		return ""
	}
	code := ""
	for _, r := range *b.Candidates.Recommendations {
		for _, o := range r.Remaining {
			if o.Location != c.Location || o.Version != c.Version || len(o.NextSteps) == 0 || !sameAdvisories(o, c) {
				continue
			}
			if code = noFixIn(o.NextSteps); code == "" {
				return "" // Something else was found for the copy.
			}
		}
	}
	return code
}

func noFixIn(steps []facts.RecommendationStep) string {
	for _, s := range steps {
		if stepWords[s.Action] != namesNoStep || !slices.Contains(noFixReasons, s.Reason) {
			return ""
		}
	}
	return steps[0].Reason
}

func sameAdvisories(a, b facts.RecommendationCopy) bool {
	return slices.Equal(slices.Sorted(slices.Values(a.AdvisoryIDs)), slices.Sorted(slices.Values(b.AdvisoryIDs)))
}
