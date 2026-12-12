package workflow

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"strings"
)

type DraftPayload struct {
	Repository string   `json:"repository"`
	BaseRef    string   `json:"base_ref"`
	Base       string   `json:"base"`
	Branch     string   `json:"branch"`
	Head       string   `json:"head"`
	Body       string   `json:"body_sha256"`
	Title      string   `json:"title"`
	Files      []string `json:"files"`
}

type DraftIntent struct {
	DraftPayload
	Findings []string `json:"findings"`
}

type DraftReview struct {
	Package  DraftPackageProof `json:"package"`
	Intent   DraftIntent       `json:"intent"`
	Verdict  string            `json:"verdict"`
	Evidence string            `json:"evidence"`
}

type DraftApproval struct {
	Digest   string `json:"digest"`
	Evidence string `json:"evidence"`
}

type HostObservation struct {
	Repository string        `json:"repository"`
	BaseRef    string        `json:"base_ref"`
	Base       string        `json:"base"`
	BranchRef  string        `json:"branch_ref"`
	Branch     string        `json:"branch_status"`
	BranchHead string        `json:"branch_head,omitempty"`
	Draft      string        `json:"draft_status"`
	IsDraft    bool          `json:"is_draft,omitempty"`
	OpenDraft  *DraftPayload `json:"open_draft,omitempty"`
}

type DraftQuery struct {
	Digest string          `json:"digest"`
	Host   HostObservation `json:"host"`
}

type DraftDecision struct {
	Action string `json:"action"`
	Reason string `json:"reason,omitempty"`
}

func (d DraftIntent) digest() string {
	data, _ := json.Marshal(d)
	return hash(data)
}

func draftRef(ref string) bool {
	return safePath(ref) && ref != "." && !strings.HasPrefix(ref, "-") && !strings.HasSuffix(ref, ".") &&
		!strings.ContainsFunc(ref, func(r rune) bool { return r <= 0x20 || r == 0x7f }) && !strings.ContainsAny(ref, "~^?*[@") && !strings.Contains(ref, "..") && !strings.HasSuffix(ref, ".lock")
}

func gitRevision(s string) bool {
	p, err := hex.DecodeString(s)
	return err == nil && (len(p) == 20 || len(p) == 32) && strings.ToLower(s) == s
}

func (s *State) checkDraft(d DraftIntent) error {
	owner, repo, ok := strings.Cut(d.Repository, "/")
	if !ok || !draftRef(owner) || !draftRef(repo) || strings.Contains(repo, "/") ||
		!draftRef(d.BaseRef) || !draftRef(d.Branch) || d.Branch == d.BaseRef || !gitRevision(d.Base) ||
		!gitRevision(d.Head) || d.Head == d.Base || !isDigest(d.Body) || !label(d.Title) ||
		len(d.Findings) == 0 || !unique(d.Findings) || len(d.Files) == 0 || !unique(d.Files) {
		return errors.New("invalid exact draft packet")
	}
	allowed := map[string]bool{}
	head := DigestRevision(d.Head)
	for _, id := range d.Findings {
		finding := s.Items[id]
		if finding == nil || finding.Disposition != "verified" || (finding.Candidate != head && s.final != head) {
			return errors.New("draft scope is not verified on the candidate head")
		}
		for _, file := range finding.Paths {
			allowed[file] = true
		}
	}
	for _, file := range d.Files {
		if !safePath(file) || !allowed[file] {
			return errors.New("draft files differ from the verified finding scope")
		}
	}
	return nil
}

func (s *State) reviewDraft(r DraftReview) error {
	if !isDigest(r.Evidence) || !slices.Contains([]string{"ready", "revise"}, r.Verdict) {
		return errors.New("invalid draft review")
	}
	if err := s.checkDraft(r.Intent); err != nil {
		return err
	}
	if !r.Package.matches(r.Intent.DraftPayload) {
		return errors.New("draft review requires matching packaged ancestry and exact Git paths")
	}
	digest := r.Intent.digest()
	if s.draftReviews[digest].Verdict != "" {
		return errors.New("draft packet already reviewed")
	}
	s.draftReviews[digest] = r
	return nil
}

func (s *State) approveDraft(a DraftApproval) error {
	r := s.draftReviews[a.Digest]
	if r.Verdict != "ready" || !isDigest(a.Evidence) || s.draftApprovals[a.Digest] != "" {
		return errors.New("draft grant requires an exact independent review")
	}
	if err := s.checkDraft(r.Intent); err != nil {
		return err
	}
	s.draftApprovals[a.Digest] = a.Evidence
	return nil
}

// DraftNext evaluates a saved provider observation. The caller must obtain a
// current observation and issue create-only requests under its own host grant.
func (s *State) DraftNext(digest string, h HostObservation) DraftDecision {
	r := s.draftReviews[digest]
	if r.Verdict != "ready" || s.draftApprovals[digest] == "" {
		return DraftDecision{"hold", "independent review and operator draft authorization required"}
	}
	if err := s.checkDraft(r.Intent); err != nil {
		return DraftDecision{"hold", err.Error()}
	}
	d := r.Intent
	if h.Repository != d.Repository || h.BaseRef != d.BaseRef || h.Base != d.Base || h.BranchRef != d.Branch {
		return DraftDecision{"hold", "host destination or base drifted"}
	}
	switch {
	case h.Branch == "absent" && h.BranchHead == "" && h.Draft == "absent" && !h.IsDraft && h.OpenDraft == nil:
		return DraftDecision{Action: "create_branch"}
	case h.Branch == "found" && h.BranchHead == d.Head && h.Draft == "absent" && !h.IsDraft && h.OpenDraft == nil:
		return DraftDecision{Action: "create_draft"}
	case h.Branch == "found" && h.BranchHead == d.Head && h.Draft == "found" && h.IsDraft && h.OpenDraft != nil:
		observed := *h.OpenDraft
		if observed.Repository == d.Repository && observed.BaseRef == d.BaseRef && observed.Base == d.Base &&
			observed.Branch == d.Branch && observed.Head == d.Head && observed.Body == d.Body &&
			observed.Title == d.Title && unique(observed.Files) && sameMembers(observed.Files, d.Files) {
			return DraftDecision{Action: "verified"}
		}
	}
	return DraftDecision{"hold", "host observation is unavailable or conflicts with reviewed draft"}
}
