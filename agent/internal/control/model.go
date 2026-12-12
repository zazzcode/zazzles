// Package control implements the signed, source-independent remediation state machine.
package control

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"slices"
	"strings"
	"time"
)

// Genesis is the operator's immutable authority and objective.
type Genesis struct {
	Artifacts                                                  string
	Feed                                                       json.RawMessage
	Version                                                    int
	ID, Repository, Base, Tree, Framework, Environment, Policy string
	Keys                                                       map[string]string
	Approval                                                   string
	ReviewLimit                                                int
	Paths                                                      map[string][]string
	Requires                                                   map[string][]string
	Baseline                                                   json.RawMessage
}

// Action is the signed transition. Observations are constructed by the controller.
type Action struct {
	Kind            string
	IDs             []string
	Subject, Reason string
	Design          *Design   `json:",omitempty"`
	Checks          *Contract `json:",omitempty"`
	Plan            *Plan     `json:",omitempty"`
	Blocker         *Blocker  `json:",omitempty"`
	Proof           *Proof    `json:",omitempty"`
	Packet          *Packet   `json:",omitempty"`
}

// Design keeps refactoring obligations attached to the original findings.
type Design struct {
	Route, Proposal     string
	Callers, APIs, Gaps []string
	Consequential       bool
}

// Trial records one isolated resolver attempt. Options share the pinned base.
type Trial struct {
	Base, Commit, Version, Resolver, Runtime, Evidence, Outcome, Option string
}

// Plan is reviewed together with its complete group, tests and selected trial.
type Plan struct {
	Route, Spec               string
	Paths                     []string
	Checks                    Contract
	Trials                    []Trial
	Selected                  int
	Comparable, Consequential bool
}

// Blocker documents technical exhaustion separately from authorization waits.
type Blocker struct {
	Owner, Obstacle, Next, Retry string
	Attempts                     []Trial
}

// Proof binds verifier observations to a candidate and its reviewed contracts.
type Proof struct {
	CapturedAt               time.Time
	Candidate                json.RawMessage
	Receipt                  json.RawMessage
	Commit, Tree, Comparison string
	Cleared                  []string
	Behavior                 map[string]Pair
}

// State is reconstructed from the journal. Items retain their original IDs.
type State struct {
	Genesis  Genesis
	Items    map[string]*Item
	Complete bool
	Final    *Proof
	Delivery *Delivery
}

// Item reports the next action and the evidence that still constrains it.
type Item struct {
	// Rebuilt from the signed design action on replay. Resetting a plan
	// restores this subject for every member without hashing the group again.
	designSubject                string
	Retries                      []string
	Next, Subject, Claim, Reason string
	Group                        []string
	Design                       *Design
	Checks                       *Contract
	Plan                         *Plan
	Blocker                      *Blocker
	Rejected                     []string
	Failures                     []string
	FailedTrials                 map[string]string
	ResumeFailureCount           int
	Verified                     *Proof
}

func start(g Genesis) *State {
	s := &State{Genesis: g, Items: map[string]*Item{}}
	for id := range g.Paths {
		s.Items[id] = &Item{Next: "plan"}
	}
	return s
}
func digest(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return sum(b)
}
func sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}
func hexID(s string, n int) bool {
	if len(s) != n || strings.Trim(s, "0") == "" || strings.ToLower(s) != s {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}
func hash(s string) bool   { return hexID(s, 64) }
func commit(s string) bool { return hexID(s, 40) || hash(s) }
func filled(values ...string) bool {
	for _, v := range values {
		if strings.TrimSpace(v) == "" {
			return false
		}
	}
	return true
}
func set(v []string) bool {
	return len(v) > 0 && filled(v...) && slices.IsSorted(v) && !slices.ContainsFunc(v, func(s string) bool { return strings.ContainsRune(s, 0) }) && len(slices.Compact(slices.Clone(v))) == len(v)
}
func safe(path string) bool {
	if !fs.ValidPath(path) || path == "." || strings.ContainsAny(path, "\\\n\r\x00") {
		return false
	}
	for _, p := range strings.Split(path, "/") {
		switch strings.ToLower(p) {
		case ".git", ".zazzles", ".agents", ".env":
			return false
		}
		if strings.HasPrefix(strings.ToLower(p), ".env.") {
			return false
		}
	}
	return true
}
