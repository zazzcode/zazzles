package workflow

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type State struct {
	Input    Input
	Pin      string
	Head     string
	Base     string
	Sequence int
	Items    map[string]*Item

	actors         map[string]Actor
	eventIDs       map[string]string
	originCoverage map[string]Scope
	coverage       map[string]Scope
	lastTime       time.Time
	draftReviews   map[string]DraftReview
	draftApprovals map[string]string
	final          string
}

type Item struct {
	GroupedBy string `json:"grouped_by,omitempty"`
	Finding
	Disposition string   `json:"disposition"`
	Tasks       []string `json:"tasks,omitempty"`
	Refactor    bool     `json:"refactor"`
	Plan        Plan     `json:"plan"`
	PlanReview  Review   `json:"plan_review"`
	Rounds      int      `json:"rounds"`
	Capped      bool     `json:"review_cap_reached"`
	Trial       *Trial   `json:"trial,omitempty"`
	Blocker     *Blocker `json:"blocker,omitempty"`
	Candidate   string   `json:"verified_candidate,omitempty"`

	impact         string
	diagnosis      Refactor
	coverage       *Coverage
	baseline       *Behavior
	artifacts      map[string]Artifact
	reviews        map[string]Review
	humanVetoes    map[Artifact]OperatorReview
	approvals      map[string]string
	reviewers      map[string]bool
	rejectedTrials map[string]bool
	attempts       map[string]Trial
	latest         map[string]string
	verifiedBefore string
	resumes        map[string]bool
	execution      *Execution
	dispatchClaim  string
	applied        bool
}

func hash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func isDigest(value string) bool {
	decoded, err := hex.DecodeString(value)
	return err == nil && len(decoded) == sha256.Size && strings.ToLower(value) == value
}

func label(value string) bool {
	return strings.TrimSpace(value) != "" && len(value) <= 200 && !strings.ContainsAny(value, "\x00\r\n")
}

func unique(values []string) bool {
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		if !label(value) || seen[value] {
			return false
		}
		seen[value] = true
	}
	return true
}

func safePath(p string) bool {
	return label(p) && path.Clean(p) == p && p != ".." && !strings.HasPrefix(p, "../") &&
		!strings.ContainsAny(p, "\\:") && !strings.HasPrefix(p, "/") && !slices.Contains(strings.Split(p, "/"), ".git")
}

func Pin(input Input) string {
	data, _ := json.Marshal(input)
	return hash(data)
}

func signingBytes(pin string, event Event) ([]byte, error) {
	event.Signature = ""
	return json.Marshal(struct {
		Domain string `json:"domain"`
		Pin    string `json:"pin"`
		Event  Event  `json:"event"`
	}{Schema, pin, event})
}

// Sign binds the event to an independently pinned run and an exact predecessor.
func Sign(pin string, event *Event, key ed25519.PrivateKey) error {
	if !isDigest(pin) || len(key) != ed25519.PrivateKeySize {
		return errors.New("invalid run pin or signing key")
	}
	payload, err := signingBytes(pin, *event)
	if err != nil {
		return err
	}
	event.Signature = hex.EncodeToString(ed25519.Sign(key, payload))
	return nil
}

func eventDigest(event Event) (string, error) {
	data, err := json.Marshal(event)
	if err != nil {
		return "", err
	}
	return hash(data), nil
}

// Decode rejects unknown fields, trailing input and duplicate JSON keys.
func Decode[T any](data []byte) (T, error) {
	var result T
	if !json.Valid(data) {
		return result, errors.New("invalid JSON")
	}
	if err := checkJSON(json.NewDecoder(bytes.NewReader(data)), 0); err != nil {
		return result, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&result); err != nil {
		return result, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return result, errors.New("unexpected trailing JSON")
	}
	return result, nil
}

func checkJSON(d *json.Decoder, depth int) error {
	if depth > 32 {
		return errors.New("JSON nesting exceeds workflow limit")
	}
	token, err := d.Token()
	if err != nil {
		return err
	}
	switch token {
	case json.Delim('{'):
		keys := map[string]bool{}
		for d.More() {
			token, err := d.Token()
			if err != nil {
				return err
			}
			key := strings.ToLower(token.(string))
			if keys[key] {
				return errors.New("duplicate JSON key")
			}
			keys[key] = true
			if err := checkJSON(d, depth+1); err != nil {
				return err
			}
		}
		_, err = d.Token()
	case json.Delim('['):
		for d.More() {
			if err := checkJSON(d, depth+1); err != nil {
				return err
			}
		}
		_, err = d.Token()
	}
	return err
}

func knownRole(role string) bool {
	return slices.Contains([]string{"lead", "reviewer", "operator", "executor", "verifier"}, role)
}

func newState(input Input) (*State, error) {
	if input.Schema != Schema || input.Profile != "dependency" || !label(input.Run) || !isDigest(input.Base) || len(input.Projects) == 0 ||
		!unique(input.Projects) || !slices.Contains([]string{"independent", "consequential", "all"}, input.Policy) {
		return nil, errors.New("invalid workflow intake")
	}
	if input.TargetRoot != "" && (!filepath.IsAbs(input.TargetRoot) ||
		filepath.Clean(input.TargetRoot) != input.TargetRoot || !input.Execute) {
		return nil, errors.New("native target requires a clean absolute root and local execution grant")
	}
	keys := map[string]bool{}
	actors := map[string]Actor{}
	roles := map[string]bool{}
	for _, actor := range input.Actors {
		if !label(actor.ID) || !isDigest(actor.Key) || keys[actor.Key] || actors[actor.ID].ID != "" ||
			!knownRole(actor.Role) {
			return nil, errors.New("invalid or overlapping actor assignment")
		}
		actors[actor.ID], keys[actor.Key], roles[actor.Role] = actor, true, true
	}
	for _, role := range []string{"lead", "reviewer", "operator", "executor", "verifier"} {
		if !roles[role] {
			return nil, fmt.Errorf("missing %s role", role)
		}
	}
	items := map[string]*Item{}
	for _, f := range input.Findings {
		if !label(f.ID) || !isDigest(f.Association) || items[f.ID] != nil || !slices.Contains(input.Projects, f.Project) ||
			actors[f.Owner].Role != "lead" || !unique(f.DependsOn) || !unique(f.Routes) || len(f.Routes) == 0 ||
			!unique(f.Paths) || len(f.Paths) == 0 {
			return nil, errors.New("invalid or duplicate finding")
		}
		for _, route := range f.Routes {
			if routeKind(route) == "" {
				return nil, errors.New("unknown remediation strategy route")
			}
		}
		for _, p := range f.Paths {
			if !safePath(p) {
				return nil, errors.New("unsafe finding path")
			}
		}
		items[f.ID] = &Item{Finding: f, Disposition: "open", artifacts: map[string]Artifact{},
			reviews: map[string]Review{}, approvals: map[string]string{}, humanVetoes: map[Artifact]OperatorReview{}, reviewers: map[string]bool{},
			attempts: map[string]Trial{}, rejectedTrials: map[string]bool{}, latest: map[string]string{}, resumes: map[string]bool{}}
	}
	if err := validateGraph(items); err != nil {
		return nil, err
	}
	pin := Pin(input)
	return &State{Input: input, Pin: pin, Head: pin, Base: input.Base, Items: items, actors: actors,
		eventIDs: map[string]string{}, coverage: map[string]Scope{}, draftReviews: map[string]DraftReview{}, draftApprovals: map[string]string{}}, nil
}

func validateGraph(items map[string]*Item) error {
	pending := map[string]int{}
	after := map[string][]string{}
	var queue []string
	for id, item := range items {
		if len(item.DependsOn) == 0 {
			queue = append(queue, id)
		}
		for _, dep := range item.DependsOn {
			if items[dep] == nil {
				return errors.New("unknown finding dependency")
			}
			pending[id]++
			after[dep] = append(after[dep], id)
		}
	}
	for i := 0; i < len(queue); i++ {
		for _, next := range after[queue[i]] {
			pending[next]--
			if pending[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	if len(queue) != len(items) {
		return errors.New("finding dependency cycle")
	}
	return nil
}

func Replay(input Input, events []Event) (*State, error) {
	state, err := newState(input)
	if err != nil {
		return nil, err
	}
	for _, event := range events {
		if err := state.record(event); err != nil {
			return nil, fmt.Errorf("event %d: %w", event.Sequence, err)
		}
	}
	return state, nil
}

func (s *State) record(e Event) error {
	digest, err := eventDigest(e)
	if err != nil {
		return err
	}
	if past, ok := s.eventIDs[e.ID]; ok {
		if past == digest {
			return nil
		}
		return errors.New("conflicting event ID")
	}
	if !label(e.ID) || e.Sequence != s.Sequence+1 || e.Previous != s.Head ||
		e.Time.IsZero() || e.Time.Location() != time.UTC || e.Time.Before(s.lastTime) {
		return errors.New("stale or invalid event predecessor, sequence or time")
	}
	if s.final != "" && e.Action != "draft-review" && e.Action != "draft-approve" {
		return errors.New("run already finalized")
	}
	actor := s.actors[e.Actor]
	key, _ := hex.DecodeString(actor.Key)
	signature, _ := hex.DecodeString(e.Signature)
	payload, err := signingBytes(s.Pin, e)
	if err != nil || len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, payload, signature) {
		return errors.New("invalid actor signature")
	}
	if err := s.transition(actor, e); err != nil {
		return err
	}
	s.Sequence, s.Head, s.lastTime = e.Sequence, digest, e.Time
	s.eventIDs[e.ID] = digest
	return nil
}
