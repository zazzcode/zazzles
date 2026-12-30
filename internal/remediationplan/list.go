package remediationplan

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

// ListSchema is the schema identifier of the list of pull requests in the page of a plan.
const ListSchema = "zazzles.remediation.pull-requests/v1"

// What the list says of a pull request that nobody has made. The other states are those of the record of the work.
const (
	ListPlanned = "planned"
	NoAddress   = "not created yet"
)

// List has every planned pull request of a plan, in the order of its page. The page has it at its beginning, where the
// remediation writes what became of each one. The script of the page asks whether the values are allowed.
type List struct {
	About        string   `json:"about"` // for who changes the list
	Schema       string   `json:"schema"`
	PlanSHA256   string   `json:"plan_sha256"`
	PullRequests []Listed `json:"pull_requests"`
}

// Listed is one planned pull request. ID, Directory, Name and Title are the plan's. The others are what became of it.
type Listed struct {
	ID        string `json:"id"` // its place on the page
	Directory string `json:"directory"`
	Name      string `json:"name"` // as the page names it, such as "Pull request 3 of 16"
	Title     string `json:"title"`
	Status    string `json:"status"`
	URL       string `json:"url"`
	Note      string `json:"note"`
}

// Begun says whether somebody wrote what became of a pull request.
func (l Listed) Begun() bool { return l.Status != ListPlanned || l.URL != NoAddress || l.Note != "" }

// Encode gives the list as a person reads it. It has no "<", so it cannot end the element of the page that holds it.
func (l List) Encode() ([]byte, error) { return json.MarshalIndent(l, "", "  ") }

// DecodeList reads a list that somebody can have changed. It takes any text as a value, and refuses a key that is
// given twice, is not known or is missing.
func DecodeList(data []byte) (List, error) {
	if !json.Valid(data) {
		return List{}, errors.New("it is not one JSON document")
	}
	if err := RefuseDoubledKey("the list", data); err != nil {
		return List{}, err
	}
	var l List
	if err := readWhole(bytes.TrimSpace(data), &l); err != nil {
		return List{}, fmt.Errorf("it is no list of %s: %w", ListSchema, err)
	}
	if l.Schema != ListSchema {
		return List{}, errors.New("it has another schema than " + ListSchema)
	}
	return l, nil
}

// Keep gives the list with what an older list of the same plan says of each pull request. It refuses an older list
// that does not have the same pull requests, because a value would then be lost.
func (l List) Keep(old List) (List, error) {
	if old.PlanSHA256 != l.PlanSHA256 {
		return List{}, errors.New("it is about another plan")
	}
	out, seen := l, map[string]bool{}
	out.PullRequests = slices.Clone(l.PullRequests)
	for _, was := range old.PullRequests {
		i := slices.IndexFunc(out.PullRequests, func(now Listed) bool { return now.ID == was.ID })
		if i < 0 {
			return List{}, fmt.Errorf("the plan has no pull request %q", was.ID)
		}
		if seen[was.ID] {
			return List{}, fmt.Errorf("pull request %q is given twice", was.ID)
		}
		seen[was.ID] = true
		out.PullRequests[i].Status, out.PullRequests[i].URL, out.PullRequests[i].Note = was.Status, was.URL, was.Note
	}
	for _, now := range out.PullRequests {
		if !seen[now.ID] {
			return List{}, fmt.Errorf("pull request %q is missing", now.ID)
		}
	}
	return out, nil
}
