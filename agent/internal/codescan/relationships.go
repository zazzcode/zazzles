package codescan

import (
	"cmp"
	"reflect"
	"slices"
)

// Relationship proposes an edge between a retained original and candidate.
type Relationship struct {
	WorkID    string `json:"work_id"`
	FindingID string `json:"finding_id"`
	Kind      string `json:"kind"`
	ReviewRef string `json:"review_ref,omitempty"`
}

// RelationshipReview is the complete independently retained mapping review.
type RelationshipReview struct {
	ReviewRef     string             `json:"review_ref"`
	Reviewer      string             `json:"reviewer"`
	Decision      string             `json:"decision"`
	Before        Pins               `json:"before"`
	After         Pins               `json:"after"`
	EdgeSetSHA256 string             `json:"edge_set_sha256"`
	Edges         []ReviewedRelation `json:"edges"`
}

// ReviewedRelation includes the evidence examined on both sides of an edge.
type ReviewedRelation struct {
	WorkID    string               `json:"work_id"`
	FindingID string               `json:"finding_id"`
	Kind      string               `json:"kind"`
	Before    RelationshipEndpoint `json:"before"`
	After     RelationshipEndpoint `json:"after"`
}

// RelationshipEndpoint identifies the exact caller, operation and operands reviewed.
type RelationshipEndpoint struct {
	EntryID           string              `json:"entry_id"`
	InvocationID      string              `json:"invocation_context_id"`
	DispatchID        string              `json:"dispatch_binding_id"`
	RegistrationID    string              `json:"registration_id"`
	CallableID        string              `json:"callable_id"`
	Language          string              `json:"language"`
	EntryKind         string              `json:"entry_kind"`
	ClaimKind         string              `json:"claim_kind"`
	CheckID           *string             `json:"check_id"`
	OperationKind     string              `json:"operation_kind"`
	APIModelID        *string             `json:"api_model_id"`
	OperationName     *string             `json:"operation_name"`
	OperationContract *string             `json:"operation_contract_id"`
	OperationContext  *string             `json:"operation_context"`
	Operands          []descriptorOperand `json:"operands"`
}

func validateReviewShape(relationships []Relationship, review *RelationshipReview) error {
	seen := make(map[[2]string]bool, len(relationships))
	for _, r := range relationships {
		key := [2]string{r.WorkID, r.FindingID}
		if !validWorkID(r.WorkID) || !safeLabel(r.FindingID, 512) || !oneOf(r.Kind, "moved", "split", "merged") ||
			r.ReviewRef != "" && !safeLabel(r.ReviewRef, 256) || seen[key] {
			return referenceError("invalid or duplicate proposed relationship")
		}
		seen[key] = true
	}
	if review == nil {
		return nil
	}
	if len(relationships) == 0 || len(relationships) != len(review.Edges) || !safeLabel(review.ReviewRef, 256) ||
		!safeLabel(review.Reviewer, 256) || review.Decision != "approved" || !isHex(review.EdgeSetSHA256, 64) ||
		!completeRunPins(review.Before) || !completeRunPins(review.After) {
		return referenceError("invalid complete relationship review")
	}
	for _, r := range relationships {
		if r.ReviewRef != review.ReviewRef {
			return referenceError("relationship does not reference the complete review")
		}
	}
	for _, e := range review.Edges {
		key := [2]string{e.WorkID, e.FindingID}
		if !seen[key] || !oneOf(e.Kind, "moved", "split", "merged") || !validReviewEndpoint(e.Before) || !validReviewEndpoint(e.After) {
			return referenceError("invalid, duplicate or foreign reviewed relationship")
		}
		delete(seen, key)
	}
	return nil
}

func completeRunPins(p Pins) bool {
	return validOriginPins(p) && safeLabel(str(p.RepositoryID), 256) && safeLabel(str(p.RunID), 256) &&
		isHex(p.FindingsSHA256, 64) && isHex(str(p.ObjectiveSHA256), 64)
}

func validReviewEndpoint(e RelationshipEndpoint) bool {
	for _, id := range []string{e.EntryID, e.InvocationID, e.DispatchID, e.RegistrationID, e.CallableID} {
		if !safeLabel(id, 512) {
			return false
		}
	}
	for _, label := range []string{e.Language, e.EntryKind, e.ClaimKind, e.OperationKind} {
		if !safeLabel(label, 128) {
			return false
		}
	}
	for _, label := range []*string{e.CheckID, e.APIModelID, e.OperationName, e.OperationContract, e.OperationContext} {
		if label != nil && !safeLabel(*label, 128) {
			return false
		}
	}
	for n, operand := range e.Operands {
		if operand.DependencyIndex != n || len(operand.Roles) == 0 || !sortedSet(operand.Roles) {
			return false
		}
		for _, role := range operand.Roles {
			if !safeLabel(role, 128) {
				return false
			}
		}
	}
	return len(e.Operands) > 0
}

func pairOrder(aWork, aFinding, bWork, bFinding string) int {
	return cmp.Or(cmp.Compare(aWork, bWork), cmp.Compare(aFinding, bFinding))
}

func sortedRelationships(req RequestPair) ([]Relationship, *RelationshipReview) {
	proposals := append([]Relationship{}, req.Relationships...)
	slices.SortFunc(proposals, func(a, b Relationship) int {
		return pairOrder(a.WorkID, a.FindingID, b.WorkID, b.FindingID)
	})
	if req.RelationshipReview == nil {
		return proposals, nil
	}
	review := *req.RelationshipReview
	review.Edges = slices.Clone(review.Edges)
	slices.SortFunc(review.Edges, func(a, b ReviewedRelation) int {
		return pairOrder(a.WorkID, a.FindingID, b.WorkID, b.FindingID)
	})
	return proposals, &review
}

func reviewedDigest(before, after Pins, edges []ReviewedRelation) string {
	return framedDigest("scan-relationship-edges/v1", comparisonValue(before), comparisonValue(after), comparisonValue(edges))
}

func applyRelationships(g *matchGraph, before, after []identity, beforePin, afterPin Pins, proposals []Relationship, review *RelationshipReview, b *budget) error {
	if len(proposals) == 0 {
		return nil
	}
	if review != nil && (!reflect.DeepEqual(review.Before, beforePin) || !reflect.DeepEqual(review.After, afterPin) ||
		review.EdgeSetSHA256 != reviewedDigest(beforePin, afterPin, review.Edges)) {
		return referenceError("relationship review pins or complete edge digest differ")
	}
	if err := b.add(len(proposals)); err != nil {
		return err
	}
	old := make(map[string]int, len(before))
	current := make(map[string]int, len(after))
	for n, a := range before {
		old[a.item.WorkID] = n
	}
	for n, z := range after {
		current[z.item.FindingID] = n
	}
	mappings := make(map[matchPair]string, len(proposals))
	ordered := make([]matchPair, 0, len(proposals))
	for n, edge := range proposals {
		left, okLeft := old[edge.WorkID]
		right, okRight := current[edge.FindingID]
		if !okLeft || !okRight || !mappingCompatible(before[left], after[right], edge.Kind) {
			return referenceError("foreign or incompatible proposed relationship")
		}
		if review != nil {
			p := review.Edges[n]
			if edge.WorkID != p.WorkID || edge.FindingID != p.FindingID || edge.Kind != p.Kind ||
				!reflect.DeepEqual(p.Before, before[left].review) || !reflect.DeepEqual(p.After, after[right].review) {
				return referenceError("reviewed edge contradicts exact caller or operation evidence")
			}
		}
		pair := matchPair{left, right}
		g.add(pair, "possible")
		if review == nil {
			g.pairs[pair] = "possible"
		}
		mappings[pair] = edge.Kind
		ordered = append(ordered, pair)
	}
	if review == nil {
		return nil
	}
	return acceptMappings(g, mappings, ordered)
}

func mappingCompatible(a, b identity, kind string) bool {
	if !a.complete || !b.complete || !sameOperation(a, b) || a.ingress.Kind != b.ingress.Kind {
		return false
	}
	if kind == "moved" {
		return a.ingress == b.ingress && sameCaller(a, b) &&
			(a.roles == b.roles || sqlRoleTransition(a, b))
	}
	return a.roles == b.roles || sqlRoleTransition(a, b)
}

func acceptMappings(g *matchGraph, mappings map[matchPair]string, order []matchPair) error {
	checkedLeft, checkedRight := map[int]bool{}, map[int]bool{}
	for _, pair := range order {
		kind := mappings[pair]
		left := g.left[pair.left]
		right := g.right[pair.right]
		if kind == "moved" && (len(left) != 1 || len(right) != 1) ||
			kind == "split" && (len(left) < 2 || len(right) != 1) ||
			kind == "merged" && (len(left) != 1 || len(right) < 2) {
			return referenceError("reviewed relationship has competing or incomplete edges")
		}
		if !checkedLeft[pair.left] {
			if !completeMappingGroup(left, mappings, kind) {
				return referenceError("reviewed edge set omits compatible relationships")
			}
			checkedLeft[pair.left] = true
		}
		if !checkedRight[pair.right] {
			if !completeMappingGroup(right, mappings, kind) {
				return referenceError("reviewed edge set omits compatible relationships")
			}
			checkedRight[pair.right] = true
		}
	}
	for pair := range mappings {
		g.pairs[pair] = "reviewed"
	}
	g.review = mappings
	return nil
}

func completeMappingGroup(group []matchPair, mappings map[matchPair]string, kind string) bool {
	for _, edge := range group {
		if mappings[edge] != kind {
			return false
		}
	}
	return true
}
