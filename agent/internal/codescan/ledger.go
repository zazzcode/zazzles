package codescan

import (
	"cmp"
	"errors"
	"io/fs"
	"slices"
)

// carryOrigin retains the pins and requested item values after a capture's
// decoder, semantic indexes and projection backing array are released.
type carryOrigin struct {
	pins  Pins
	items map[string]Item
}

func retainCarryOrigin(c capture, requested map[string]struct{}) carryOrigin {
	origin := carryOrigin{pins: c.pins(), items: make(map[string]Item, min(len(c.items), len(requested)))}
	for _, item := range c.items {
		if _, ok := requested[item.WorkID]; ok {
			origin.items[item.WorkID] = item
		}
	}
	return origin
}

func carry(req Request, current Pins, holds *[]Hold, b *budget) ([]CarryResult, error) {
	if len(req.CarryForward) > 0 && current.RepositoryID != nil && *current.RepositoryID != req.RepositoryID {
		return nil, referenceError("carry repository differs from the current capture")
	}
	var approved Pins
	if req.Mode == "bind" {
		approved = Pins{RepositoryID: nonempty(req.RepositoryID), RunID: nonempty(req.RunID),
			Revision: nonempty(req.Revision), Tree: nonempty(req.Tree), FindingsSHA256: req.FindingsSHA256,
			ManifestSHA256: nonempty(req.ManifestSHA256), ScannerSHA256: nonempty(req.ScannerSHA256),
			ScopeSHA256: nonempty(req.ScopeSHA256), InputsSHA256: nonempty(req.InputsSHA256), ObjectiveSHA256: nonempty(req.ObjectiveSHA256)}
	}
	requested := make(map[string]map[string]struct{})
	seen := map[[3]string]bool{}
	namespaces := map[[2]string]Pins{}
	for _, row := range req.CarryForward {
		p := row.Origin
		if !validOriginPins(p) || str(p.RepositoryID) != req.RepositoryID || !safeLabel(str(p.RunID), 256) || !isHex(p.FindingsSHA256, 64) ||
			!isHex(str(p.ObjectiveSHA256), 64) || row.WorkID != "sc-"+framedDigest("scan-work/v1", p.FindingsSHA256, row.FindingID) ||
			!safeLabel(row.FindingID, 512) || !safeLabel(row.UseID, 512) || !safeLabel(row.EntryID, 512) ||
			!safeLabel(row.InvocationContextID, 512) || !safeLabel(row.DispatchBindingID, 512) ||
			!safeLabel(row.ClaimKind, 128) || row.TicketRef != nil && !safeLabel(*row.TicketRef, 256) {
			return nil, referenceError("invalid carry origin or work identity")
		}
		ns := [2]string{str(p.RepositoryID), str(p.RunID)}
		// A held binding can have differing requested and observed pins. A
		// carry within that run namespace must agree with both.
		if approved.RunID != nil && ns == [2]string{str(approved.RepositoryID), *approved.RunID} &&
			(!sameRunPins(approved, p) || !sameRunPins(current, p)) {
			return nil, referenceError("inconsistent carry origin with current run namespace")
		}
		if prior, ok := namespaces[ns]; ok && !sameRunPins(prior, p) {
			return nil, referenceError("inconsistent carry origin namespace")
		}
		namespaces[ns] = p
		key := [3]string{ns[0], ns[1], row.WorkID}
		if seen[key] {
			return nil, referenceError("duplicate carry work identity")
		}
		seen[key] = true
		if row.OriginBundleDir != nil {
			path := *row.OriginBundleDir
			if path == "" || len(path) > 4096 {
				return nil, referenceError("invalid origin location")
			}
			if requested[path] == nil {
				if len(requested) >= maxCaptures-b.captures {
					return nil, errors.New("size_limit: too many captures")
				}
				requested[path] = map[string]struct{}{}
			}
			requested[path][row.WorkID] = struct{}{}
		}
	}
	rows := make([]CarryResult, 0, len(req.CarryForward))
	loaded := make(map[string]carryOrigin, len(requested))
	for _, row := range req.CarryForward {
		p := row.Origin
		v := CarryResult{Origin: p, WorkID: row.WorkID, FindingID: row.FindingID, TicketRef: row.TicketRef, State: "pending"}
		if row.OriginBundleDir != nil {
			path := *row.OriginBundleDir
			origin, ok := loaded[path]
			if !ok {
				c, err := loadCapture(path, b)
				if err != nil && !errors.Is(err, fs.ErrNotExist) {
					return nil, err
				}
				if err == nil {
					origin = retainCarryOrigin(c, requested[path])
				}
				// Absence is a snapshot too. Every row for this explicit origin has
				// the same interpretation and consumes a single capture slot.
				loaded[path] = origin
			}
			if origin.pins.FindingsSHA256 != "" {
				if origin.pins.FindingsSHA256 != p.FindingsSHA256 || !sameOptionalPins(p, origin.pins) {
					return nil, referenceError("carry origin pin mismatch")
				}
				item, ok := origin.items[row.WorkID]
				if !ok {
					return nil, referenceError("carry finding is absent")
				}
				if item.FindingID != row.FindingID || item.UseID != row.UseID || item.EntryID != row.EntryID || item.InvocationContextID != row.InvocationContextID ||
					item.DispatchBindingID != row.DispatchBindingID || !oneOf(row.ClaimKind, item.Kind, str(item.Claim.Kind)) {
					return nil, referenceError("carry membership does not match origin")
				}
				v.Item, v.State = &item, "retained"
			}
		}
		if v.State == "pending" {
			*holds = append(*holds, Hold{v.WorkID, "origin_unavailable"})
		}
		rows = append(rows, v)
	}
	slices.SortFunc(rows, func(a, b CarryResult) int {
		if n := cmp.Compare(str(a.Origin.RepositoryID), str(b.Origin.RepositoryID)); n != 0 {
			return n
		}
		if n := cmp.Compare(str(a.Origin.RunID), str(b.Origin.RunID)); n != 0 {
			return n
		}
		return cmp.Compare(a.WorkID, b.WorkID)
	})
	return rows, nil
}

func sameRunPins(a, b Pins) bool {
	return sameOptionalPins(a, b) && a.FindingsSHA256 == b.FindingsSHA256 && str(a.ObjectiveSHA256) == str(b.ObjectiveSHA256)
}

func sameOptionalPins(a, b Pins) bool {
	return str(a.RepositoryID) == str(b.RepositoryID) && str(a.Revision) == str(b.Revision) && str(a.Tree) == str(b.Tree) &&
		str(a.ManifestSHA256) == str(b.ManifestSHA256) && str(a.ScannerSHA256) == str(b.ScannerSHA256) &&
		str(a.ScopeSHA256) == str(b.ScopeSHA256) && str(a.InputsSHA256) == str(b.InputsSHA256)
}

func validOriginPins(p Pins) bool {
	for _, value := range []*string{p.ManifestSHA256, p.ScannerSHA256, p.ScopeSHA256, p.InputsSHA256} {
		if value == nil || !isHex(*value, 64) {
			return false
		}
	}
	return gitOID(str(p.Revision)) && gitOID(str(p.Tree)) && len(*p.Revision) == len(*p.Tree)
}
