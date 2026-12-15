package codescan

import (
	"slices"
	"strings"
)

type verificationAssertion struct {
	AssertionID    string `json:"assertion_id"`
	Expectation    string `json:"expectation"`
	Harness        string `json:"harness"`
	Test           string `json:"test"`
	Discriminating bool   `json:"discriminating"`
	BeforeResult   string `json:"before_result"`
	AfterResult    string `json:"after_result"`
	BeforeExit     int    `json:"before_exit"`
	AfterExit      int    `json:"after_exit"`
}

func (a verificationAssertion) valid() bool {
	return safeLabel(a.AssertionID, 256) && verificationText(a.Expectation, 2048) &&
		safeLabel(a.Harness, 256) && safeLabel(a.Test, 512) &&
		verificationText(a.BeforeResult, 2048) && verificationText(a.AfterResult, 2048) &&
		a.BeforeExit >= 0 && a.BeforeExit <= 255 && a.AfterExit >= 0 && a.AfterExit <= 255
}

type verificationExecution struct {
	CaptureRef     string `json:"capture_ref"`
	Revision       string `json:"revision"`
	Tree           string `json:"tree"`
	Result         string `json:"result"`
	ExpectedResult string `json:"expected_result"`
	Exit           int    `json:"exit"`
	ExpectedExit   int    `json:"expected_exit"`
	Executions     int    `json:"executions"`
	Skips          int    `json:"skips"`
	SetupExit      int    `json:"setup_exit"`
	TeardownExit   int    `json:"teardown_exit"`
}

func (e verificationExecution) matches(ref string, pin Pins, expectedResult string, expectedExit int) bool {
	return e.CaptureRef == ref && e.Revision == str(pin.Revision) && e.Tree == str(pin.Tree) &&
		e.Result == expectedResult && e.Result == e.ExpectedResult && e.Exit == expectedExit && e.Exit == e.ExpectedExit &&
		e.Executions > 0 && e.Skips == 0 && e.SetupExit == 0 && e.TeardownExit == 0
}

type verificationBehavior struct {
	Kind           string                `json:"kind"`
	WorkID         string                `json:"work_id"`
	Caller         string                `json:"caller"`
	AssertionID    string                `json:"assertion_id"`
	Expectation    string                `json:"expectation"`
	Harness        string                `json:"harness"`
	Test           string                `json:"test"`
	ArtifactSHA256 string                `json:"artifact_sha256"`
	Reviewer       string                `json:"reviewer"`
	Before         verificationExecution `json:"before"`
	After          verificationExecution `json:"after"`
	Ref            string                `json:"-"`
}

type behaviorKey struct {
	work, caller, assertion, before, after string
}

type verificationProofs struct {
	behaviors    map[behaviorKey]verificationBehavior
	dispositions map[dispositionKey]verificationDisposition
}

func loadVerificationProofs(c *verificationCatalog, behaviorRefs, dispositionRefs []string) (verificationProofs, error) {
	proofs := verificationProofs{behaviors: make(map[behaviorKey]verificationBehavior), dispositions: make(map[dispositionKey]verificationDisposition)}
	for _, ref := range behaviorRefs {
		if err := proofs.loadBehavior(c, ref); err != nil {
			return verificationProofs{}, err
		}
	}
	for _, ref := range dispositionRefs {
		if err := proofs.loadDisposition(c, ref); err != nil {
			return verificationProofs{}, err
		}
	}
	return proofs, nil
}

func (p verificationProofs) loadBehavior(c *verificationCatalog, ref string) error {
	var record verificationBehavior
	ok, err := c.read(ref, "behavior", &record)
	if !ok || err != nil {
		return err
	}
	if !validWorkID(record.WorkID) || !safeLabel(record.Caller, 512) || !safeLabel(record.AssertionID, 256) ||
		!safeLabel(record.Reviewer, 256) || !isHex(record.Before.CaptureRef, 64) || !isHex(record.After.CaptureRef, 64) ||
		record.Before.CaptureRef == record.After.CaptureRef || !isHex(record.ArtifactSHA256, 64) {
		return nil
	}
	verified, err := c.artifact(record.ArtifactSHA256)
	if !verified || err != nil {
		return err
	}
	if err := c.budget.add(1); err != nil {
		return err
	}
	key := behaviorKey{record.WorkID, record.Caller, record.AssertionID, record.Before.CaptureRef, record.After.CaptureRef}
	// Conflicting independent records leave the assertion unresolved.
	record.Ref = ref
	if prior, exists := p.behaviors[key]; exists && prior.Ref != ref {
		record = verificationBehavior{}
	}
	p.behaviors[key] = record
	return nil
}

func (p verificationProofs) behavior(work verificationWork, caller, beforeRef, afterRef string, before, after Pins) ([]string, bool) {
	refs, complete, _ := p.behaviorFor(work, caller, beforeRef, afterRef, before, after, false)
	return refs, complete
}

func (p verificationProofs) behaviorFor(work verificationWork, caller, beforeRef, afterRef string, before, after Pins, retainedControl bool) ([]string, bool, bool) {
	i, found := slices.BinarySearchFunc(work.Callers, caller, func(c verificationCaller, id string) int {
		return strings.Compare(c.Caller, id)
	})
	if !found || len(work.Callers[i].Assertions) == 0 {
		return []string{}, false, false
	}
	assertions := work.Callers[i].Assertions
	refs := make([]string, 0, len(assertions))
	discriminating := false
	for _, assertion := range assertions {
		if retainedControl {
			// Both runs must demonstrate the reviewed protected behavior.
			assertion.BeforeResult, assertion.BeforeExit = assertion.AfterResult, assertion.AfterExit
			assertion.Discriminating = false
		}
		record := p.behaviors[behaviorKey{work.WorkID, caller, assertion.AssertionID, beforeRef, afterRef}]
		if record.matches(assertion, beforeRef, afterRef, before, after) {
			refs = append(refs, record.Ref)
			discriminating = discriminating || record.Before.Result != record.After.Result || record.Before.Exit != record.After.Exit
		}
	}
	slices.Sort(refs)
	return refs, len(refs) == len(assertions), discriminating
}

func (a verificationBehavior) matches(expected verificationAssertion, beforeRef, afterRef string, before, after Pins) bool {
	return a.Ref != "" && a.Expectation == expected.Expectation && a.Harness == expected.Harness && a.Test == expected.Test &&
		a.Before.matches(beforeRef, before, expected.BeforeResult, expected.BeforeExit) &&
		a.After.matches(afterRef, after, expected.AfterResult, expected.AfterExit) &&
		(!expected.Discriminating || a.Before.Result != a.After.Result || a.Before.Exit != a.After.Exit)
}
