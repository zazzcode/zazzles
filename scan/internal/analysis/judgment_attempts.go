package analysis

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
)

type judgmentRequestKey struct {
	use, phase string
	index      int
}

type judgmentRequest struct {
	digest   string
	required bool
}

func validateJudgmentAttempts(j *Judgment, uses map[string]CandidateUse, proposals []DiscoveryProposal) (map[string]bool, error) {
	expected := map[judgmentRequestKey]judgmentRequest{}
	for _, row := range j.Uses {
		if err := indexUseRequests(expected, row, uses[row.UseID].Assessment); err != nil {
			return nil, err
		}
	}
	ordinal := 0
	for _, p := range proposals {
		if p.Protocol == "" {
			continue
		}
		required := p.ModelStatus == "completed" || p.ModelStatus == "failed" && p.RequestDigest != ""
		if required && p.RequestDigest == "" {
			return nil, fmt.Errorf("judgment.discovery: completed proposal has no request digest")
		}
		if p.RequestDigest != "" {
			expected[judgmentRequestKey{phase: "discovery", index: ordinal}] = judgmentRequest{p.RequestDigest, required}
		}
		ordinal++
	}
	if ordinal > j.Discovery.Limit {
		return nil, fmt.Errorf("judgment.discovery: recorded work exceeds the declared cap")
	}

	attempted := map[string]bool{}
	groups := map[string]int{}
	seen := map[judgmentRequestKey]bool{}
	for i, a := range j.Attempts {
		if a.Group < 0 || a.RequestIndex < 0 || a.AttemptIndex < 0 || a.AttemptIndex > j.Caps.MaxRetries ||
			!validSavedDigest(a.RequestSHA256) || i > 0 && CompareJudgmentAttempts(j.Attempts[i-1], a) >= 0 ||
			(a.RequestedModel == nil) != (j.Model == nil) || inputString(a.RequestedModel) != inputString(j.Model) {
			return nil, fmt.Errorf("judgment.attempts[%d]: invalid transport identity, model or order", i)
		}
		key := judgmentRequestKey{use: inputString(a.UseID), phase: a.Phase, index: a.RequestIndex}
		if a.Phase == "discovery" {
			if a.UseID != nil || !j.Discovery.Enabled || a.Group >= j.Discovery.Limit || a.RequestIndex != 0 {
				return nil, fmt.Errorf("judgment.attempts[%d]: invalid discovery request", i)
			}
			key.index = a.Group
		} else {
			_, found := uses[key.use]
			if !found {
				return nil, fmt.Errorf("judgment.attempts[%d]: unknown use", i)
			}
			if prior, ok := groups[key.use]; ok && prior != a.Group {
				return nil, fmt.Errorf("judgment.attempts[%d]: use changed scheduled group", i)
			}
			groups[key.use] = a.Group
			attempted[key.use] = true
		}
		request, found := expected[key]
		if !found || request.digest != a.RequestSHA256 {
			return nil, fmt.Errorf("judgment.attempts[%d]: request disagrees with the recorded phase and ordinal", i)
		}
		if a.AttemptIndex == 0 {
			if seen[key] {
				return nil, fmt.Errorf("judgment.attempts[%d]: duplicate request", i)
			}
			seen[key] = true
			continue
		}
		if i == 0 {
			return nil, fmt.Errorf("judgment.attempts[%d]: retry has no prior attempt", i)
		}
		prior := j.Attempts[i-1]
		a.AttemptIndex--
		if CompareJudgmentAttempts(prior, a) != 0 || prior.RequestSHA256 != a.RequestSHA256 {
			return nil, fmt.Errorf("judgment.attempts[%d]: retry has no matching prior attempt", i)
		}
	}
	for key, request := range expected {
		if request.required && !seen[key] {
			return nil, fmt.Errorf("judgment.attempts: completed or evidenced failed request lacks transport")
		}
	}
	return attempted, nil
}

func indexUseRequests(expected map[judgmentRequestKey]judgmentRequest, row JudgmentUse, saved Assessment) error {
	if row.PrimaryPathGroups == nil {
		return fmt.Errorf("judgment.uses: primary path groups must be an array")
	}
	sent := saved.FollowUp != nil && saved.FollowUp.Status == "sent"
	if !sent && (inputString(row.PrimaryRequestSHA256) != saved.RequestDigest ||
		!slices.EqualFunc(row.PrimaryPathGroups, saved.PathGroups, func(a JudgmentPathGroup, b PathGroupResult) bool {
			return a.Group == b.Group && inputString(a.RequestSHA256) == b.RequestDigest && a.Status == b.Status
		})) {
		return fmt.Errorf("judgment.uses: primary request provenance disagrees with saved assessment")
	}

	primary := inputString(row.PrimaryRequestSHA256)
	hasFollowUp := row.FollowUp != nil
	completedPrimary := sent || saved.Status == "completed"
	if hasFollowUp && (!completedPrimary || row.Outcome == "reused" || primary == "") {
		return fmt.Errorf("judgment.uses: follow-up lacks a completed primary assessment")
	}
	if len(row.PrimaryPathGroups) != 0 {
		if err := indexJudgmentPathGroups(expected, judgmentRequestKey{use: row.UseID, phase: "split"},
			row.PrimaryPathGroups, primary, completedPrimary, row.Outcome != "reused"); err != nil {
			return err
		}
	} else if row.Outcome != "reused" && primary != "" {
		required := completedPrimary || saved.Status == "failed"
		expected[judgmentRequestKey{row.UseID, "assessment", 0}] = judgmentRequest{primary, required}
	}
	return indexFollowUpRequests(expected, row, saved, sent)
}

func indexFollowUpRequests(expected map[judgmentRequestKey]judgmentRequest, row JudgmentUse, saved Assessment, sent bool) error {
	recorded := sent || saved.FollowUp != nil && saved.FollowUp.Status == "failed" && saved.FollowUp.Evidence != nil
	followUp := row.FollowUp
	if recorded != (followUp != nil) {
		return fmt.Errorf("judgment.uses: follow-up provenance disagrees with saved evidence")
	}
	if !recorded {
		return nil
	}
	digest := inputString(followUp.RequestSHA256)
	if followUp.PathGroups == nil || !savedAssessmentStateValid(followUp.Status) ||
		sent != (followUp.Status == "completed") || followUp.RequestSHA256 != nil && !validSavedDigest(digest) ||
		sent && (digest == "" || digest != saved.RequestDigest || !slices.EqualFunc(followUp.PathGroups, saved.PathGroups,
			func(a JudgmentPathGroup, b PathGroupResult) bool {
				return a.Group == b.Group && inputString(a.RequestSHA256) == b.RequestDigest && a.Status == b.Status
			})) {
		return fmt.Errorf("judgment.uses: invalid follow-up request provenance")
	}
	if len(followUp.PathGroups) == 0 {
		if digest != "" {
			expected[judgmentRequestKey{row.UseID, "follow_up", 0}] = judgmentRequest{digest, followUp.Status != "not_run"}
		}
		return nil
	}

	return indexJudgmentPathGroups(expected, judgmentRequestKey{use: row.UseID, phase: "follow_up"},
		followUp.PathGroups, digest, sent, true)
}

// legacyPathGroupLimit is how many groups a record was judged in before
// 2026-12-15. Older reports record later groups as not_run with a null digest
// and digest only the first five; current reports judge and digest every group.
const legacyPathGroupLimit = 5

func judgmentPrimarySlots(row JudgmentUse) int {
	if len(row.PrimaryPathGroups) == 0 {
		if row.PrimaryRequestSHA256 != nil {
			return 1
		}
		return 0
	}
	slots := 0
	for _, group := range row.PrimaryPathGroups {
		if group.RequestSHA256 != nil {
			slots++
		}
	}
	return slots
}

func indexJudgmentPathGroups(expected map[judgmentRequestKey]judgmentRequest, key judgmentRequestKey,
	groups []JudgmentPathGroup, digest string, completed, index bool) error {
	digests := make([]string, len(groups))
	legacy := true // groups after the fifth were never sent
	hasCompleted := false
	for i, group := range groups {
		groupDigest := inputString(group.RequestSHA256)
		if group.Group != i || !savedAssessmentStateValid(group.Status) ||
			group.RequestSHA256 != nil && !validSavedDigest(groupDigest) || group.Status == "completed" && groupDigest == "" {
			return fmt.Errorf("judgment.uses: invalid %s path group", key.phase)
		}
		legacy = legacy && (i < legacyPathGroupLimit || group.Status == "not_run" && groupDigest == "")
		hasCompleted = hasCompleted || group.Status == "completed"
		digests[i] = groupDigest
		if index && groupDigest != "" {
			key.index = i
			expected[key] = judgmentRequest{groupDigest, group.Status != "not_run"}
		}
	}
	sum := fmt.Sprintf("%x", sha256.Sum256([]byte("path-groups:"+strings.Join(digests, ","))))
	if legacy && len(digests) > legacyPathGroupLimit && digest != sum {
		sum = fmt.Sprintf("%x", sha256.Sum256([]byte("path-groups:"+strings.Join(digests[:legacyPathGroupLimit], ","))))
	}
	if digest != sum || hasCompleted != completed {
		return fmt.Errorf("judgment.uses: %s path-group digest or outcome disagrees with its records", key.phase)
	}
	return nil
}
