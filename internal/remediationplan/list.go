package remediationplan

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

// The page of a plan begins with a copy of the record of the work that has every planned pull request. This file has what
// the copy needs beside the rules of that record.

// earlierList is the schema of the list in a page that an earlier build drew. Its notes do not say whether tests passed.
const earlierList = "zazzles.remediation.pull-requests/v1"

// Encode gives the record as a person reads it. It has no "<", so it cannot end the element of the page that holds it.
func (w Work) Encode() ([]byte, error) { return json.MarshalIndent(w, "", "  ") }

// Begun says whether somebody wrote what became of any pull request, or when the states were read.
func (w Work) Begun() bool { return w.ReadAt != "" || w.Written() }

// Written says whether somebody wrote what became of any pull request, of this plan or an earlier one.
func (w Work) Written() bool {
	return w.HasEarlier() || slices.ContainsFunc(w.Projects, func(p WorkProject) bool { return slices.ContainsFunc(p.Requests, Request.Begun) })
}

// HasEarlier says whether any project has an entry of an earlier plan.
func (w Work) HasEarlier() bool {
	return slices.ContainsFunc(w.Projects, func(p WorkProject) bool { return len(p.Earlier) > 0 })
}

// WithEarlier gives the record with the entries of earlier plans that another one has.
func (w Work) WithEarlier(of Work) Work {
	w.Projects = slices.Clone(w.Projects)
	for _, p := range of.Projects {
		if len(p.Earlier) == 0 {
			continue
		}
		at := slices.IndexFunc(w.Projects, p.same)
		if at < 0 {
			at, w.Projects = len(w.Projects), append(w.Projects, WorkProject{Dir: p.Dir, Ecosystem: p.Ecosystem, Requests: []Request{}})
		}
		w.Projects[at].Earlier = p.Earlier
	}
	return w
}

// same says whether two entries are about one project.
func (p WorkProject) same(other WorkProject) bool {
	return p.Dir == other.Dir && p.Ecosystem == other.Ecosystem
}

// DecodeList reads the copy in a page. It gives nil for the list of an earlier build that nobody changed, and refuses one
// that somebody changed.
func DecodeList(data []byte) (*Work, error) {
	var earlier struct {
		Schema       string `json:"schema"`
		PullRequests []struct {
			Status string `json:"status"`
			URL    string `json:"url"`
			Note   string `json:"note"`
		} `json:"pull_requests"`
	}
	if json.Unmarshal(data, &earlier) == nil && earlier.Schema == earlierList {
		for _, l := range earlier.PullRequests {
			if l.Status != WorkPlanned || l.URL != NoAddress || l.Note != "" {
				return nil, errors.New("the page is from an earlier build. Write what became of the pull requests into remediation-work.json")
			}
		}
		return nil, nil
	}
	w, err := DecodeWork(data)
	if err != nil {
		return nil, err
	}
	return &w, nil
}

// Keep gives a new copy with what an older one of the same plan says of each pull request. It refuses an older one that
// has a mistake or does not have the same pull requests, because a value would then be lost.
func (w Work) Keep(old Work) (Work, error) {
	if old.PlanSHA256 != w.PlanSHA256 {
		return Work{}, errors.New("it is about another plan")
	}
	if err := old.fits(w); err != nil {
		return Work{}, err
	}
	out := w
	out.ReadAt = old.ReadAt
	out.Projects = slices.Clone(w.Projects)
	for i, p := range out.Projects {
		at := slices.IndexFunc(old.Projects, func(was WorkProject) bool { return was.Dir == p.Dir && was.Ecosystem == p.Ecosystem })
		requests := slices.Clone(p.Requests)
		for j, now := range requests {
			k := -1
			if at >= 0 {
				k = slices.IndexFunc(old.Projects[at].Requests, func(was Request) bool { return was.Unit == now.Unit })
			}
			if k < 0 {
				return Work{}, fmt.Errorf("project %q (%s), unit %q is missing", p.Dir, p.Ecosystem, now.Unit)
			}
			requests[j] = old.Projects[at].Requests[k]
			requests[j].Name, requests[j].Title = now.Name, now.Title
		}
		out.Projects[i].Requests = requests
	}
	return out, nil
}
