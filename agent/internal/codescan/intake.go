package codescan

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/zazzcode/zazzles/internal/reportversion"
	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// Run reads and validates an intake request before publishing its response.
func Run(path string, out io.Writer) (int, error) {
	return runIntake(path, out, false)
}

// RunWithEvidence includes the current capture's validated execution records.
func RunWithEvidence(path string, out io.Writer) (int, error) {
	return runIntake(path, out, true)
}

func runIntake(path string, out io.Writer, evidence bool) (int, error) {
	req, err := readRequest(path)
	if err != nil {
		return 1, err
	}
	result, err := inspect(req, evidence)
	if err != nil {
		return 1, err
	}
	raw, err := encodeIntake(result, maxResponse)
	if err != nil {
		return 1, err
	}
	n, err := out.Write(raw)
	if err != nil || n != len(raw) {
		return 1, errors.New("cannot write intake response")
	}
	if result.Binding == "held" {
		return 2, nil
	}
	return 0, nil
}

type responseBuffer struct {
	body  bytes.Buffer
	limit int
	err   error
}

func (b *responseBuffer) append(raw []byte) {
	if b.err != nil {
		return
	}
	if len(raw) > b.limit-b.body.Len() {
		b.err = errors.New("size_limit: intake response exceeds limit")
		return
	}
	b.body.Write(raw)
}
func (b *responseBuffer) add(s string) { b.append([]byte(s)) }
func (b *responseBuffer) value(v any) {
	if b.err != nil {
		return
	}
	raw, err := canonical(v)
	if err != nil {
		b.err = errors.New("invalid_schema: cannot encode intake")
		return
	}
	b.append(bytes.TrimSuffix(raw, []byte("\n")))
}
func responseRows[T any](b *responseBuffer, rows []T) {
	b.add("[")
	for i, row := range rows {
		if b.err != nil {
			break
		}
		if i > 0 {
			b.add(",")
		}
		b.value(row)
	}
	b.add("]")
}

func encodeIntake(result Intake, limit int) ([]byte, error) {
	b := &responseBuffer{limit: limit}
	b.add(`{"binding":`)
	b.value(result.Binding)
	b.add(`,"carry_forward":`)
	responseRows(b, result.CarryForward)
	b.add(`,"counts":`)
	b.value(result.Counts)
	b.add(`,"holds":`)
	responseRows(b, result.Holds)
	b.add(`,"items":`)
	responseRows(b, result.Items)
	if result.Judgments != nil {
		b.add(`,"judgments":`)
		responseRows(b, result.Judgments)
	}
	b.add(`,"kind":`)
	b.value(result.Kind)
	b.add(`,"next_steps":`)
	responseRows(b, result.NextSteps)
	b.add(`,"pins":`)
	b.value(result.Pins)
	b.add(`,"schema":`)
	b.value(result.Schema)
	b.add("}\n")
	if b.err != nil {
		return nil, b.err
	}
	return b.body.Bytes(), nil
}

type capture struct {
	report         report
	index          reportIndex
	manifest       *manifest
	findingsDigest string
	manifestDigest string
	items          []Item
	counts         Counts
}

func loadCapture(path string, b *budget) (capture, error) {
	c, _, err := loadCaptureBytes(path, b)
	return c, err
}

// loadCaptureBytes also returns the validated findings bytes, so a reader
// that needs more saved fields decodes the same bytes the capture came from.
func loadCaptureBytes(path string, b *budget) (capture, []byte, error) {
	raw, err := readBundle(path, b)
	if err != nil {
		return capture{}, nil, err
	}
	c, err := decodeCaptureBytes(raw.findings, raw.manifest, false, b)
	if err != nil {
		return capture{}, nil, err
	}
	return c, raw.findings, nil
}

func decodeCaptureBytes(rawFindings, rawManifest []byte, requireCards bool, b *budget) (capture, error) {
	var c capture
	// The version of the findings comes first: a report of another version
	// gets the one message, not a failure on a detail that hides the reason.
	header := reportHeaderError(rawFindings)
	if reportversion.IsRescan(header) {
		return c, fmt.Errorf("invalid_schema: %w", header)
	}
	if rawManifest != nil {
		m, err := decodeManifest(rawManifest, b)
		if err != nil {
			return c, err
		}
		if m.Artifact.Bytes != int64(len(rawFindings)) || m.Artifact.Digest != digest(rawFindings) {
			return c, errors.New("digest_mismatch: fixed artifact bytes differ")
		}
		c.manifest = &m
		c.manifestDigest = digest(rawManifest)
		c.findingsDigest = m.Artifact.Digest
	} else {
		c.findingsDigest = digest(rawFindings)
	}
	var err error
	c.report, err = decodeCheckedReport(rawFindings, header, b)
	if err != nil {
		return c, err
	}
	if requireCards && (c.report.SharedCode == nil || c.report.SharedCode.Cards == nil) {
		return c, ErrScanNeedsCards
	}
	c.index, err = index(c.report)
	if err != nil {
		return c, err
	}
	if err := validateLoggingEvidence(c.manifest, c.report, c.index); err != nil {
		return c, err
	}
	c.items, c.counts, err = project(c.report, c.index, c.manifest, c.findingsDigest, b)
	if err != nil {
		return c, err
	}
	if c.manifest != nil {
		if err := validateManifest(*c.manifest, c.report, c.index, c.counts); err != nil {
			return c, err
		}
	}
	return c, nil
}

// Inspect projects saved records into an independent, read-only intake.
func Inspect(req Request) (Intake, error) {
	return inspect(req, false)
}

func inspect(req Request, evidence bool) (Intake, error) {
	var result Intake
	if err := validateRequest(req); err != nil {
		return result, err
	}
	b := new(budget)
	c, err := loadCapture(req.BundleDir, b)
	if err != nil {
		return result, err
	}
	return intakeFromCapture(req, c, evidence, b)
}

// intakeFromCapture computes binding, holds and carried work for a loaded capture.
func intakeFromCapture(req Request, c capture, evidence bool, b *budget) (Intake, error) {
	var err error
	result := Intake{Schema: Schema, Kind: "intake", Binding: "inspection", Pins: c.pins(), Items: c.items, Counts: c.counts, CarryForward: []CarryResult{}, Holds: []Hold{}, NextSteps: []string{}}
	if evidence && c.manifest != nil && c.manifest.Judgment != nil {
		result.Judgments = intakeJudgments(c.manifest.Judgment, c.index.uses)
	}
	if req.Mode == "bind" {
		result.Pins.RunID = nonempty(req.RunID)
		result.Pins.ObjectiveSHA256 = nonempty(req.ObjectiveSHA256)
		result.Binding = "bound"
		if hold := bind(req, c); hold != "" {
			result.Binding = "held"
			result.Holds = append(result.Holds, Hold{"binding", hold})
			result.NextSteps = append(result.NextSteps, "verify_binding")
		}
	}
	if c.manifest == nil {
		result.Holds = append(result.Holds, Hold{"coverage", "manifest_missing"})
	} else if c.manifest.Coverage == nil {
		result.Holds = append(result.Holds, Hold{"coverage", "profile_incomplete"})
	} else {
		measured := make(map[string]bool, len(c.manifest.Coverage.Rows))
		for _, row := range c.manifest.Coverage.Rows {
			measured[row.ID] = measuredCoverageRow(row)
			switch {
			case row.State == "excluded":
				result.Holds = append(result.Holds, Hold{row.ID, "caller_excluded"})
			case !row.Complete:
				result.Holds = append(result.Holds, Hold{row.ID, "coverage_incomplete"})
			}
		}
		for _, claim := range c.manifest.Claims {
			if len(claimHoldTriggers(c, claim, measured)) > 0 {
				result.Holds = append(result.Holds, Hold{workID(c.findingsDigest, claim.FindingID), "coverage_incomplete"})
			}
		}
	}
	result.CarryForward, err = carry(req, result.Pins, &result.Holds, b)
	if err != nil {
		return Intake{}, err
	}
	slices.SortFunc(result.Holds, func(a, b Hold) int {
		if n := cmp.Compare(a.Subject, b.Subject); n != 0 {
			return n
		}
		return cmp.Compare(a.Reason, b.Reason)
	})
	result.Holds = slices.Compact(result.Holds)
	if len(result.Holds) > 0 {
		result.NextSteps = append(result.NextSteps, "retain_and_review_holds")
	}
	return result, nil
}

func (c capture) pins() Pins {
	p := Pins{FindingsSHA256: c.findingsDigest, ManifestSHA256: nonempty(c.manifestDigest)}
	if m := c.manifest; m != nil {
		p.ScannerSHA256 = m.Producer.Binary
		if m.Scope != nil {
			p.ScopeSHA256 = nonempty(m.Scope.Digest)
		}
		if m.Target != nil {
			p.RepositoryID, p.Revision, p.Tree = m.Target.RepositoryID, m.Target.Revision, m.Target.Tree
			p.InputsSHA256 = nonempty(m.Target.InputsSHA256)
		}
	}
	return p
}

func validateRequest(req Request) error {
	invalid := errors.New("invalid_schema: invalid intake request")
	if req.Schema != Schema || req.BundleDir == "" || len(req.BundleDir) > 4096 || !oneOf(req.Mode, "inspect", "bind") || len(req.CarryForward) > maxReferences {
		return invalid
	}
	if req.Mode == "inspect" {
		if req.Repository != "" || req.Revision != "" || req.Tree != "" || req.FindingsSHA256 != "" || req.ManifestSHA256 != "" || req.ScannerSHA256 != "" ||
			req.ScopeSHA256 != "" || req.InputsSHA256 != "" || req.RunID != "" || req.ObjectiveSHA256 != "" || req.ExpectedScope != nil {
			return invalid
		}
		if req.RepositoryID != "" && !safeLabel(req.RepositoryID, 256) || len(req.CarryForward) > 0 && req.RepositoryID == "" {
			return invalid
		}
		return nil
	}
	if req.Repository == "" || len(req.Repository) > 4096 || !safeLabel(req.RepositoryID, 256) || !safeLabel(req.RunID, 256) ||
		!gitOID(req.Revision) || len(req.Tree) != len(req.Revision) || !gitOID(req.Tree) || req.ExpectedScope == nil {
		return invalid
	}
	for _, d := range []string{req.FindingsSHA256, req.ManifestSHA256, req.ScannerSHA256, req.ScopeSHA256, req.InputsSHA256, req.ObjectiveSHA256} {
		if !isHex(d, 64) {
			return invalid
		}
	}
	return validateExpectedScope(*req.ExpectedScope)
}

func gitOID(v string) bool { return isHex(v, 40) || isHex(v, 64) }

func workID(findingsSHA, findingID string) string {
	return "sc-" + framedDigest("scan-work/v1", findingsSHA, findingID)
}

func project(r report, i reportIndex, m *manifest, findingsSHA string, b *budget) ([]Item, Counts, error) {
	count := Counts{FindingsByStatus: map[string]int{}, ContextualUses: len(r.Uses), SelectedEntries: len(r.Entries), ReportGaps: len(r.Gaps), PracticeObservations: len(r.Practice)}
	items := make([]Item, 0, len(r.Findings))
	claims := make(map[string]scanClaim)
	if m != nil {
		for _, c := range m.Claims {
			if _, exists := claims[c.FindingID]; exists {
				return nil, count, referenceError("duplicate claim finding")
			}
			claims[c.FindingID] = c
		}
	}
	declarations := map[string]*Coordinate{}
	callers := map[string]*Coordinate{}
	bytes := 0
	for _, f := range r.Findings {
		u := i.uses[f.UseID]
		inv := i.invocations[u.InvocationID]
		d := i.dispatch[inv.DispatchID]
		declaration, known := declarations[d.RegistrationID]
		if !known {
			declaration = coordinate(i.registrations[d.RegistrationID].Origin.Span)
			declarations[d.RegistrationID] = declaration
		}
		caller, known := callers[d.CallableID]
		if !known {
			caller = coordinate(i.callables[d.CallableID].Definition.Span)
			callers[d.CallableID] = caller
		}
		item := Item{WorkID: workID(findingsSHA, f.ID), FindingID: f.ID, UseID: u.ID, EntryID: u.EntryID, InvocationContextID: inv.ID,
			DispatchBindingID: d.ID, CallerID: d.CallableID, Kind: u.Kind, Status: f.Status, AssessmentState: f.AssessmentState,
			GroupedInto: nonempty(f.GroupedInto), LinkedFindingIDs: []string{}, Blockers: []Blocker{}, Declaration: declaration,
			Caller: caller, Operation: coordinate(u.Sink.Span)}
		for _, id := range f.LinkedUseIDs {
			item.LinkedFindingIDs = append(item.LinkedFindingIDs, i.byUse[id].ID)
		}
		item.LinkedFindingIDs = canonicalSet(item.LinkedFindingIDs)
		claim := Claim{Version: "claim/v1", OperationSHA256: nonempty(u.Sink.SHA256), OperandRoles: []string{}, Unknowns: []string{}}
		if safeLabel(u.Sink.Kind, 128) {
			claim.OperationKind = nonempty(u.Sink.Kind)
		}
		if u.Check != nil {
			claim.CheckID = nonempty(u.Check.ID)
		}
		if u.Components != nil {
			claim.ComponentSHA256 = nonempty(u.Components.Digest)
		}
		if u.Completeness != nil {
			claim.Kind = nonempty(u.Completeness.ClaimKind)
		}
		if c, ok := claims[f.ID]; ok {
			if str(c.Descriptor.Operation.Kind) != str(claim.OperationKind) {
				return nil, count, referenceError("claim operation kind contradicts saved sink")
			}
			for _, op := range c.Descriptor.Operands {
				claim.OperandRoles = append(claim.OperandRoles, op.Roles...)
			}
			claim.Unknowns = append(claim.Unknowns, c.Descriptor.Unknowns...)
			for _, ref := range c.Blockers {
				g, ok := claimGap(r, u, f, ref)
				if !ok || !safeLabel(g.Kind, 128) {
					return nil, count, referenceError("invalid active blocker reference")
				}
				item.Blockers = append(item.Blockers, Blocker{ref.Ledger, ref.Index, g.Kind})
			}
		} else {
			for n, g := range f.BlockingEvidence {
				if !safeLabel(g.Kind, 128) {
					return nil, count, referenceError("invalid blocker kind")
				}
				item.Blockers = append(item.Blockers, Blocker{"finding_blocking_evidence", n, g.Kind})
			}
			if claim.Kind == nil {
				claim.Unknowns = append(claim.Unknowns, "claim_kind_unrecorded")
			}
		}
		if claim.OperationKind == nil && !slices.Contains(claim.Unknowns, "operation_unrecorded") {
			claim.Unknowns = canonicalSet(append(claim.Unknowns, "operation_unrecorded"))
		}
		for _, value := range append(slices.Clone(claim.Unknowns), claim.OperandRoles...) {
			if !safeLabel(value, 128) {
				return nil, count, referenceError("invalid claim role or limit")
			}
		}
		if claim.Kind != nil && !safeLabel(*claim.Kind, 128) || claim.CheckID != nil && !safeLabel(*claim.CheckID, 128) ||
			claim.ComponentSHA256 != nil && !isHex(*claim.ComponentSHA256, 64) {
			return nil, count, referenceError("invalid item claim metadata")
		}
		item.Claim = claim
		item.Claim.OperandRoles = canonicalSet(item.Claim.OperandRoles)
		count.FindingsByStatus[f.Status]++
		if f.GroupedInto == "" {
			count.Representatives++
		} else {
			count.FoldedMembers++
		}
		if len(u.Gaps) > 0 {
			count.UsesWithGaps++
		}
		switch o := scanmeaning.OutcomeOf(f.RecordType, f.Status); {
		case o.Repair():
			item.Action = "repair"
			count.Repair++
		case o == scanmeaning.OutcomeProtected:
			item.Action = "preserve"
			count.Preserve++
		case o == scanmeaning.OutcomeNotApplicable:
			item.Action = "context"
			count.Context++
		default:
			item.Action = "investigate"
			count.Investigate++
		}
		if err := b.add(1 + len(item.Blockers) + len(item.LinkedFindingIDs)); err != nil {
			return nil, count, err
		}
		raw, err := canonical(item)
		if err != nil {
			return nil, count, fmt.Errorf("invalid_schema: cannot encode item")
		}
		bytes += len(raw) + 1
		if bytes > maxResponse {
			return nil, count, errors.New("size_limit: intake items exceed limit")
		}
		items = append(items, item)
	}
	slices.SortFunc(items, func(a, b Item) int { return cmp.Compare(a.WorkID, b.WorkID) })
	return items, count, nil
}

func coordinate(s span) *Coordinate {
	if s.File == "" {
		return nil
	}
	return &Coordinate{"sf-" + framedDigest("scan-coordinate/v1", s.File), s.StartLine, s.EndLine, s.StartByte, s.EndByte}
}
