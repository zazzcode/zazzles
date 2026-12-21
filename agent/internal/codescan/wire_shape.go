package codescan

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
)

// Manifest objects are closed by the public v1 schema. The projection structs
// intentionally omit some public fields, so they cannot enforce this shape.
// A question mark permits null, brackets require an array, and a tilde marks
// an optional key. Profile and evidence semantics are checked
// separately. The findings reader remains open to additive fields.
var manifestObjectShapes = map[string]map[string]string{
	"loggingPin":      {"id": "string", "sha256": "string", "selector": "loggingSelector"},
	"loggingSelector": {"kind": "string", "method": "string", "path": "string", "registration_file": "string"},
	"appliedInputScope": {
		"entry": "?string", "route": "?string", "entry_kind": "?string", "entry_id": "?string",
		"checks_sha256": "?string", "check_ids": "[]string", "~logging_privacy_checks": "[]loggingPin", "only_families": "[]string",
		"skip_families": "[]string", "discover_routes": "boolean", "discovery_limit": "?integer",
		"runners": "[]string", "eligible_entries": "[]string", "selected_entries": "[]string",
		"exclusions": "[]inputExclusion",
	},
	"artifact": {
		"path": "string", "bytes": "integer", "sha256": "string", "schema_version": "integer",
		"presentation_version": "integer",
	},
	"claimCaller": {
		"invocation_context_id": "string", "dispatch_binding_id": "?string", "registration_id": "?string",
		"registration": "?claimSpan", "callable_id": "?string", "callable_name": "?string",
		"callable_definition": "?claimSpan", "mechanism": "?string", "resolution": "?string",
	},
	"claimComponent": {
		"id": "string", "version": "string", "digest": "string",
	},
	"claimDescriptor": {
		"version": "string", "entry": "claimEntry", "caller": "claimCaller", "claim_kind": "?string",
		"check_id": "?string", "component_pack": "?claimComponent", "components": "[]claimComponent",
		"component_sha256": "?string", "operation": "claimOperation", "operands": "[]claimOperand",
		"unknowns": "[]string",
	},
	"claimEntry": {
		"id": "string", "instance_sha256": "?string", "target_sha256": "?string", "source_path": "?string",
		"kind": "?string", "framework": "?string", "surface": "?string", "package": "?string",
		"method": "?string", "path": "?string", "operation": "?string", "type": "?string", "field": "?string",
		"service": "?string", "category": "?string", "target": "?string", "event": "?string",
	},
	"claimGapRef": {
		"ledger": "string", "index": "integer",
	},
	"claimOperand": {
		"dependency_index": "integer", "roles": "[]string",
	},
	"claimOperation": {
		"kind": "?string", "api_model_id": "?string", "name": "?string", "contract_id": "?string",
		"context": "?string", "location": "?claimSpan", "sha256": "?string",
	},
	"claimSpan": {
		"file": "string", "start_line": "integer", "end_line": "integer", "start_byte": "integer",
		"end_byte": "integer",
	},
	"coverageEvent": {
		"surface": "string", "entry_id": "?string", "invocation_context_id": "?string", "check_id": "?string",
		"state": "string",
	},
	"coverageEvidence": {
		"events": "[]coverageEvent", "rows": "[]coverageRow", "counts": "coverageEvidenceCounts",
	},
	"coverageEvidenceCounts": {
		"rows": "integer", "selected_entries": "integer", "contextual_uses": "integer",
		"representatives": "integer", "folded_members": "integer", "practice_observations": "integer",
		"report_gaps": "integer", "uses_with_gaps": "integer", "blocked_claims": "integer",
		"findings_by_status": "coverageEvidenceCountsFindingsByStatus",
	},
	"coverageEvidenceCountsFindingsByStatus": {
		"~needs_review": "integer", "~needs_evidence": "integer", "~supported_potential": "integer",
		"~poor_practice": "integer", "~confirmed_vulnerability": "integer", "~confirmed_data_exposure": "integer",
		"~protected_for_claim": "integer", "~not_applicable": "integer",
	},
	"coverageGap": {
		"ledger": "string", "use_id": "?string", "dispatch_binding_id": "?string", "index": "integer",
	},
	"coverageRow": {
		"id": "string", "surface": "string", "entry_id": "?string", "invocation_context_id": "?string",
		"check_id": "?string", "component_id": "?string", "selector_ref": "?coverageRowSelectorRef",
		"state": "string", "complete": "boolean", "use_ids": "[]string", "reasons": "[]string",
		"gap_refs": "[]coverageGap",
	},
	"coverageRowSelectorRef": {
		"kind": "string", "id": "string",
	},
	"directoryEntry": {
		"name": "string", "type": "string",
	},
	"inputExclusion": {
		"stage": "string", "path": "?string", "entry_id": "?string", "reason": "string",
	},
	"inputObservation": {
		"path": "string", "roles": "[]string", "state": "string", "bytes": "?integer", "sha256": "?string",
		"reason": "?string", "children": "?[]directoryEntry",
	},
	"inputScope": {
		"requested": "requestedInputScope", "requested_sha256": "string", "applied": "appliedInputScope",
	},
	"inputTarget": {
		"revision": "?string", "tree": "?string", "object_format": "?string", "worktree": "string",
		"repository_id": "?string", "before": "targetState", "after": "targetState",
		"inputs": "[]inputObservation", "inputs_sha256": "string", "root_children": "?[]directoryEntry",
	},
	"judgmentAttempt": {
		"group": "integer", "use_id": "?string", "phase": "string", "request_index": "integer",
		"attempt_index": "integer", "request_sha256": "string", "requested_model": "?string",
	},
	"judgmentEvidence": {
		"follow_up_base_requests": "integer", "provider": "?string", "model": "?string",
		"wire_version": "?string", "question_versions": "[]string",
		"guidelines": "[]judgmentEvidenceGuidelinesItem", "reuse_policy": "string",
		"caps": "judgmentEvidenceCaps", "discovery": "judgmentEvidenceDiscovery",
		"stop": "judgmentEvidenceStop", "uses": "[]judgmentUse", "attempts": "[]judgmentAttempt",
		"counts": "judgmentEvidenceCounts", "reasons": "[]string",
	},
	"judgmentEvidenceCaps": {
		"use_limit": "integer", "follow_up_percent": "integer", "concurrency": "integer",
		"max_retries": "integer", "request_bytes": "integer", "rpm": "integer", "tpm": "integer",
	},
	"judgmentEvidenceCounts": {
		"completed": "integer", "reused": "integer", "skipped": "integer", "failed": "integer",
		"not_run": "integer", "attempted_uses": "integer", "transport_attempts": "integer",
		"retries": "integer", "assessment_attempts": "integer", "split_attempts": "integer",
		"follow_up_attempts": "integer", "discovery_attempts": "integer", "assessment_requests": "integer",
		"split_requests": "integer", "follow_up_requests": "integer", "discovery_requests": "integer",
	},
	"judgmentEvidenceDiscovery": {
		"enabled": "boolean", "limit": "integer",
	},
	"judgmentEvidenceGuidelinesItem": {
		"id": "string", "version": "string", "languages": "[]string",
	},
	"judgmentEvidenceStop": {
		"state": "string", "reason": "?string",
	},
	"judgmentFollowUp": {
		"status": "string", "request_sha256": "?string", "path_groups": "[]judgmentPrimaryPathGroup",
	},
	"judgmentGate": {
		"code": "string", "basis": "?string", "available": "?integer", "required": "?integer",
	},
	"judgmentPrimaryPathGroup": {
		"group": "integer", "request_sha256": "?string", "status": "string",
	},
	"judgmentUse": {
		"gate": "?judgmentGate", "follow_up": "?judgmentFollowUp", "primary_request_sha256": "?string",
		"primary_path_groups": "[]judgmentPrimaryPathGroup", "use_id": "string", "outcome": "string",
		"reason": "?string", "reused_from": "?string", "inherited_outcome": "?string",
		"request_sha256": "?string", "origin_request_sha256": "?string", "question_version": "?string",
		"component_sha256": "?string",
	},
	"producer": {
		"scanner_version": "?string", "build_revision": "?string", "binary_sha256": "?string",
	},
	"requestedInputScope": {
		"entry": "?string", "route": "?string", "entry_kind": "?string", "entry_id": "?string",
		"checks_sha256": "?string", "check_ids": "[]string", "~logging_privacy_checks": "[]loggingPin", "only_families": "[]string",
		"skip_families": "[]string", "discover_routes": "boolean", "discovery_limit": "?integer",
	},
	"runClaim": {
		"finding_id": "string", "use_id": "string", "kind": "string", "coverage_row_ids": "[]string",
		"descriptor": "claimDescriptor", "blockers": "[]claimGapRef", "resolved_gaps": "[]claimGapRef",
		"coverage_gaps": "[]claimGapRef", "unclassified_gaps": "[]claimGapRef",
		"resolution_indices": "[]integer", "omission_indices": "[]integer", "linked_finding_ids": "[]string",
	},
	"runManifest": {
		"schema": "string", "profile": "string", "producer": "producer", "artifact": "artifact",
		"target": "?inputTarget", "scope": "?inputScope", "coverage": "?coverageEvidence",
		"judgment": "?judgmentEvidence", "claims": "?[]runClaim", "limits": "[]string",
	},
	"targetState": {
		"revision": "?string", "tree": "?string", "object_format": "?string", "worktree": "string",
	},
}

var errRunManifestShape = errors.New("invalid_schema: manifest does not match its closed wire shape")

// validateClosedManifestShape runs after the shared alias, reference count and
// depth preflight. It streams tokens without materializing a second document.
func validateClosedManifestShape(raw []byte) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	return readManifestShape(dec, "runManifest")
}

func readManifestShape(dec *json.Decoder, shape string) error {
	token, err := dec.Token()
	if err != nil {
		return errRunManifestShape
	}
	if inner, nullable := strings.CutPrefix(shape, "?"); nullable {
		if token == nil {
			return nil
		}
		shape = inner
	}
	if inner, array := strings.CutPrefix(shape, "[]"); array {
		if token != json.Delim('[') {
			return errRunManifestShape
		}
		for dec.More() {
			if err := readManifestShape(dec, inner); err != nil {
				return err
			}
		}
		_, err := dec.Token()
		return err
	}
	switch shape {
	case "string":
		if _, valid := token.(string); valid {
			return nil
		}
	case "boolean":
		if _, valid := token.(bool); valid {
			return nil
		}
	case "integer":
		if number, valid := token.(json.Number); valid {
			if _, err := number.Int64(); err == nil {
				return nil
			}
		}
	default:
		if fields := manifestObjectShapes[shape]; fields != nil && token == json.Delim('{') {
			return readManifestObject(dec, fields)
		}
	}
	return errRunManifestShape
}

func readManifestObject(dec *json.Decoder, fields map[string]string) error {
	remaining := 0
	for name := range fields {
		if !strings.HasPrefix(name, "~") {
			remaining++
		}
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return errRunManifestShape
		}
		name, valid := key.(string)
		if !valid {
			return errRunManifestShape
		}
		if strings.HasPrefix(name, "~") {
			return errRunManifestShape
		}
		shape, required := fields[name]
		if required {
			remaining--
		} else {
			var known bool
			shape, known = fields["~"+name]
			if !known {
				return errRunManifestShape
			}
		}
		if err := readManifestShape(dec, shape); err != nil {
			return err
		}

	}
	if remaining != 0 {
		return errRunManifestShape
	}
	_, err := dec.Token()
	return err
}
