package comparison

import (
	"errors"
	"fmt"
	"slices"
)

type sourceReceipt struct {
	RequestSHA256  string `json:"request_sha256"`
	ResponseSHA256 string `json:"response_sha256"`
	FixtureSHA256  string `json:"fixture_sha256"`
}

type observedProject struct {
	Dir       string `json:"dir"`
	Ecosystem string `json:"ecosystem"`
	Passes    []struct {
		Scope          string `json:"scope"`
		Exit           *int   `json:"exit"`
		Reason         string `json:"reason"`
		ResponseSHA256 string `json:"response_sha256"`
	} `json:"passes"`
}

// Audit v1 supplies request digests only in the fixture declaration. Distinct
// requests and exact response counts establish coverage even when detector
// passes produce identical bytes. Attribution to a specific pass would require
// request identities observed by Audit.
func (s snapshot) confirmFrozenReceipts(projects []observedProject, receipts []sourceReceipt, fixture string) error {
	responses, err := s.observedResponses(projects)
	if err != nil {
		return err
	}
	if len(responses) == 0 {
		return errors.New("frozen source requires at least one observed detector response")
	}
	requests := make(map[string]bool, len(receipts))
	for _, r := range receipts {
		if r.FixtureSHA256 != fixture || !validDigest(r.RequestSHA256) {
			return errors.New("frozen source receipt has a different fixture or invalid request SHA-256")
		}
		if requests[r.RequestSHA256] {
			return errors.New("frozen source receipts repeat a request SHA-256")
		}
		requests[r.RequestSHA256] = true
		count := responses[r.ResponseSHA256]
		switch count {
		case 0:
			return errors.New("frozen source receipt response is unrelated or exceeds the observed pass count")
		case 1:
			delete(responses, r.ResponseSHA256)
		default:
			responses[r.ResponseSHA256] = count - 1
		}
	}
	if len(responses) != 0 {
		return errors.New("frozen source receipts are missing for observed detector passes")
	}
	return nil
}

func (s snapshot) observedResponses(projects []observedProject) (map[string]int, error) {
	if len(projects) != len(s.manifest.Projects) {
		return nil, errors.New("frozen capture observed project count differs from the run manifest")
	}
	responses := map[string]int{}
	for i, row := range s.manifest.Projects {
		p := projects[i]
		key := projectKey(row.Project.Dir, row.Project.Ecosystem)
		if p.Dir != row.Project.Dir || p.Ecosystem != row.Project.Ecosystem {
			return nil, fmt.Errorf("frozen capture observed project differs from manifest project %s", key)
		}
		// Audit records the direct passes first, then Python passes with
		// their source file appended to the scope.
		passes := slices.Clone(row.Passes)
		for _, entry := range row.Python {
			if entry.Pass != nil {
				pass := *entry.Pass
				pass.Scope = entry.Scope + ":" + entry.Source
				passes = append(passes, pass)
			}
		}
		if len(p.Passes) != len(passes) {
			return nil, fmt.Errorf("frozen capture observed pass count differs from the manifest for %s", key)
		}
		for j, pass := range passes {
			observed := p.Passes[j]
			if observed.Scope != pass.Scope || observed.Exit == nil || pass.Exit == nil || *observed.Exit != *pass.Exit ||
				observed.Reason != pass.Reason || observed.ResponseSHA256 != pass.Input.SHA256 {
				return nil, fmt.Errorf("frozen capture observed %s pass differs from the manifest for %s", pass.Scope, key)
			}
			if pass.Reason == "" {
				responses[observed.ResponseSHA256]++
			}
		}
	}
	return responses, nil
}
