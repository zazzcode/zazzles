package codescan

import (
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"time"
)

type verificationDisposition struct {
	Kind                  string   `json:"kind"`
	Decision              string   `json:"decision"`
	WorkID                string   `json:"work_id"`
	Caller                string   `json:"caller,omitempty"`
	ComparisonID          string   `json:"comparison_id"`
	BeforeRef             string   `json:"before_ref"`
	AfterRef              string   `json:"after_ref"`
	Reviewer              string   `json:"reviewer"`
	BehaviorRefs          []string `json:"behavior_refs"`
	Owner                 string   `json:"owner,omitempty"`
	Reason                string   `json:"reason,omitempty"`
	Scope                 string   `json:"scope,omitempty"`
	ReviewTrigger         string   `json:"review_trigger,omitempty"`
	TriggerCheckedAt      string   `json:"trigger_checked_at,omitempty"`
	ExpiresAt             string   `json:"expires_at,omitempty"`
	OriginFindingID       string   `json:"origin_finding_id,omitempty"`
	ReplacementFindingIDs []string `json:"replacement_finding_ids,omitempty"`
	ContinuedCallers      []string `json:"continued_callers,omitempty"`
	Ref                   string   `json:"-"`
}

// Optional residual members may be omitted. An explicit empty value cannot
// satisfy the private catalog's text and date-time fields.
func (d *verificationDisposition) UnmarshalJSON(raw []byte) error {
	type dispositionWire verificationDisposition
	wire := struct {
		*dispositionWire
		ReviewTrigger    *string `json:"review_trigger,omitempty"`
		TriggerCheckedAt *string `json:"trigger_checked_at,omitempty"`
		ExpiresAt        *string `json:"expires_at,omitempty"`
	}{dispositionWire: (*dispositionWire)(d)}
	if err := json.Unmarshal(raw, &wire); err != nil {
		return err
	}
	for _, value := range []*string{wire.ReviewTrigger, wire.TriggerCheckedAt, wire.ExpiresAt} {
		if value != nil && *value == "" {
			return errors.New("invalid_schema: empty optional disposition field")
		}
	}
	d.ReviewTrigger = str(wire.ReviewTrigger)
	d.TriggerCheckedAt = str(wire.TriggerCheckedAt)
	d.ExpiresAt = str(wire.ExpiresAt)
	return nil
}

type dispositionKey struct {
	decision, work, caller, comparison, before, after string
}

func (p verificationProofs) loadDisposition(c *verificationCatalog, ref string) error {
	var record verificationDisposition
	ok, err := c.read(ref, "disposition", &record)
	if !ok || err != nil || !record.valid() {
		return err
	}
	if err := c.budget.add(1); err != nil {
		return err
	}
	key := dispositionKey{record.Decision, record.WorkID, record.Caller, record.ComparisonID, record.BeforeRef, record.AfterRef}
	record.Ref = ref
	if prior, exists := p.dispositions[key]; exists && prior.Ref != ref {
		record = verificationDisposition{}
	}
	p.dispositions[key] = record
	return nil
}

func (d verificationDisposition) valid() bool {
	if !validWorkID(d.WorkID) || d.Caller != "" && !safeLabel(d.Caller, 512) ||
		len(d.ComparisonID) != 69 || d.ComparisonID[:5] != "scmp-" || !isHex(d.ComparisonID[5:], 64) ||
		!safeLabel(d.Reviewer, 256) || !isHex(d.BeforeRef, 64) || !isHex(d.AfterRef, 64) ||
		d.BeforeRef == d.AfterRef || !sortedSet(d.BehaviorRefs) {
		return false
	}
	for _, ref := range d.BehaviorRefs {
		if !isHex(ref, 64) {
			return false
		}
	}
	switch d.Decision {
	case "accept_repair":
		return len(d.BehaviorRefs) > 0
	case "retire":
		return d.Caller != "" && len(d.BehaviorRefs) > 0 && verificationText(d.Reason, 2048)
	case "remove":
		return len(d.BehaviorRefs) > 0 && d.validMapping()
	case "reconcile":
		return d.validMapping()
	case "investigation":
		return verificationText(d.Reason, 2048)
	case "residual":
		return d.validResidual()
	default:
		return false
	}
}

func (d verificationDisposition) validResidual() bool {
	if !safeLabel(d.Owner, 256) || !verificationText(d.Reason, 2048) || !verificationText(d.Scope, 1024) ||
		d.ReviewTrigger != "" && !verificationText(d.ReviewTrigger, 1024) {
		return false
	}
	if !validOptionalReviewInstant(d.TriggerCheckedAt) || !validOptionalReviewInstant(d.ExpiresAt) {
		return false
	}
	return d.ExpiresAt != "" || d.ReviewTrigger != "" && d.TriggerCheckedAt != ""
}

var verificationReviewInstant = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]{1,9})?(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

func validOptionalReviewInstant(value string) bool {
	if value == "" {
		return true
	}
	_, ok := parseVerificationReviewInstant(value)
	return ok
}

func parseVerificationReviewInstant(value string) (time.Time, bool) {
	if !verificationReviewInstant.MatchString(value) {
		return time.Time{}, false
	}
	instant, err := time.Parse(time.RFC3339, value)
	return instant, err == nil
}

func (d verificationDisposition) validMapping() bool {
	if !safeLabel(d.OriginFindingID, 512) || !sortedSet(d.ReplacementFindingIDs) || !sortedSet(d.ContinuedCallers) {
		return false
	}
	for _, id := range d.ReplacementFindingIDs {
		if !safeLabel(id, 512) {
			return false
		}
	}
	for _, caller := range d.ContinuedCallers {
		if !safeLabel(caller, 512) {
			return false
		}
	}
	return true
}

func (p verificationProofs) disposition(decision, workID, caller, comparisonID, beforeRef, afterRef string, behaviorRefs []string, reviewAt string) (verificationDisposition, bool) {
	d := p.dispositions[dispositionKey{decision, workID, caller, comparisonID, beforeRef, afterRef}]
	if d.Ref == "" || !slices.Equal(d.BehaviorRefs, behaviorRefs) || !d.currentAt(reviewAt) {
		return verificationDisposition{}, false
	}
	return d, true
}

func (d verificationDisposition) currentAt(instant string) bool {
	if d.Decision != "residual" {
		return true
	}
	at, ok := parseVerificationReviewInstant(instant)
	if !ok {
		return false
	}
	if d.ExpiresAt == "" {
		checked, ok := parseVerificationReviewInstant(d.TriggerCheckedAt)
		return ok && at.Equal(checked) && verificationText(d.ReviewTrigger, 1024)
	}
	expires, ok := parseVerificationReviewInstant(d.ExpiresAt)
	return ok && at.Before(expires)
}
