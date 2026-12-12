// Package workflow verifies a dependency remediation run's signed decisions.
package workflow

import (
	"encoding/json"
	"time"
)

const Schema = "zazzles.remediation.workflow/v1"

type Input struct {
	Schema     string    `json:"schema"`
	Run        string    `json:"run"`
	Base       string    `json:"base"`
	Profile    string    `json:"profile"`
	Execute    bool      `json:"local_execution_grant"`
	TargetRoot string    `json:"native_target_root,omitempty"`
	Policy     string    `json:"refactor_approval"`
	Projects   []string  `json:"projects"`
	Findings   []Finding `json:"findings"`
	Actors     []Actor   `json:"actors"`
}

type Actor struct {
	ID   string `json:"id"`
	Role string `json:"role"`
	Key  string `json:"public_key"`
}

type Finding struct {
	Association string   `json:"audit_association"`
	ID          string   `json:"id"`
	Project     string   `json:"project"`
	Owner       string   `json:"owner"`
	Routes      []string `json:"routes"`
	Paths       []string `json:"paths"`
	DependsOn   []string `json:"depends_on,omitempty"`
}

type Event struct {
	Sequence  int             `json:"sequence"`
	Previous  string          `json:"previous"`
	ID        string          `json:"id"`
	Actor     string          `json:"actor"`
	Time      time.Time       `json:"time"`
	Action    string          `json:"action"`
	Finding   string          `json:"finding,omitempty"`
	Data      json.RawMessage `json:"data"`
	Signature string          `json:"signature,omitempty"`
}

type Inventory struct {
	Tree   string  `json:"tree"`
	Scopes []Scope `json:"scopes"`
}

type Scope struct {
	Associations []string         `json:"audit_associations"`
	Strategies   []StrategySignal `json:"strategy_signals,omitempty"`
	Project      string           `json:"project"`
	Scope        string           `json:"scope"`
	Status       string           `json:"status"`
	Evidence     string           `json:"evidence"`
	Lock         string           `json:"lock,omitempty"`
	Reason       string           `json:"reason,omitempty"`
}

type Plan struct {
	Covers []string `json:"covers_findings,omitempty"`
	Digest string   `json:"digest"`
	Route  string   `json:"route"`
	Reason string   `json:"priority_rationale,omitempty"`
}

type Review struct {
	Kind     string `json:"kind"`
	Digest   string `json:"digest"`
	Verdict  string `json:"verdict"`
	Cause    string `json:"cause,omitempty"`
	Evidence string `json:"evidence"`
}

type Artifact struct {
	Kind   string `json:"kind"`
	Digest string `json:"digest"`
}

type OperatorReview struct {
	Artifact Artifact `json:"artifact"`
	Reason   string   `json:"reason"`
	Evidence string   `json:"evidence"`
}

type Refactor struct {
	Impact   string `json:"impact"`
	Evidence string `json:"evidence"`
}

type Coverage struct {
	Check    string `json:"check"`
	Evidence string `json:"evidence"`
	Gaps     bool   `json:"gaps"`
}

type Behavior struct {
	Tree     string `json:"tree"`
	Check    string `json:"check"`
	Evidence string `json:"evidence"`
	Cases    int    `json:"cases"`
	Passed   int    `json:"passed"`
	Setup    bool   `json:"setup_ok"`
	Negative bool   `json:"negative_control_failed_as_expected"`
}

type Trial struct {
	Targets    []string  `json:"qualified_findings,omitempty"`
	NativeItem string    `json:"qualified_native_item_sha256,omitempty"`
	Route      string    `json:"route"`
	Base       string    `json:"base"`
	Candidate  string    `json:"candidate,omitempty"`
	Inputs     string    `json:"inputs"`
	Evidence   string    `json:"evidence"`
	Passed     bool      `json:"passed"`
	Failure    string    `json:"failure,omitempty"`
	Change     *Refactor `json:"required_refactor,omitempty"`
}

type Execution struct {
	NativeItem string `json:"native_item_sha256,omitempty"`
	Candidate  string `json:"candidate"`
	Spec       string `json:"spec"`
}

type Target struct {
	ID      string `json:"id"`
	Outcome string `json:"outcome"`
}

type Verification struct {
	Before         string     `json:"before"`
	After          string     `json:"after"`
	Scope          Inventory  `json:"coverage"`
	Checks         Behavior   `json:"behavior"`
	CombinedChecks []Behavior `json:"combined_behavior,omitempty"`
	Regressions    *int       `json:"regressions"`
	Evidence       string     `json:"evidence"`
	Targets        []Target   `json:"targets"`
}

type Blocker struct {
	Owner        string   `json:"owner"`
	Failure      string   `json:"failure"`
	Alternatives []string `json:"failed_trial_evidence"`
	Paths        []string `json:"paths"`
	Capability   string   `json:"minimum_capability"`
	Next         string   `json:"next_action"`
	Trigger      string   `json:"retry_trigger"`
}

type Resume struct {
	Trigger  string `json:"retry_trigger"`
	Evidence string `json:"changed_input"`
}

type Resolve struct {
	ObservedTree string    `json:"observed_tree,omitempty"`
	Execution    Execution `json:"execution"`
	Outcome      string    `json:"outcome"`
	Evidence     string    `json:"evidence"`
}

type Rebase struct {
	Base     string `json:"base"`
	Evidence string `json:"evidence"`
}

type TrialChoice struct {
	Evidence string `json:"trial_evidence"`
	Reason   string `json:"rationale"`
}
