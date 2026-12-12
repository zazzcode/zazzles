package control

import (
	"errors"
	"maps"
	"slices"
)

// Packet identifies exactly one draft. It never authorizes a live provider call.
type Packet struct {
	Destination, Branch, Base, BaseSHA, Head, Body string
	Paths                                          []string
}

// Delivery is the independent review and authorization state of a draft.
type Delivery struct {
	Packet        *Packet
	Subject, Next string
}

// Host is a complete saved provider lookup for the requested branch and draft.
type Host struct {
	RefStatus, DraftStatus                         string
	Observed                                       bool
	Destination, Branch, Base, BaseSHA, Ref, Error string
	Draft                                          *Packet
}

func (s *State) delivery(a Action) error {
	if !slices.Equal(a.IDs, slices.Sorted(maps.Keys(s.Items))) {
		return errors.New("packet must bind all findings")
	}
	if a.Kind == "packet" {
		p := a.Packet
		if p == nil || !filled(p.Destination, p.Branch, p.Base) || p.Branch == p.Base || p.BaseSHA != s.Genesis.Base || p.Head != s.Final.Commit || !hash(p.Body) || !set(p.Paths) {
			return errors.New("invalid draft packet")
		}
		s.Delivery = &Delivery{Packet: p, Subject: digest([]any{a.IDs, p}), Next: "review-packet"}
		return nil
	}
	d := s.Delivery
	if d == nil || d.Subject != a.Subject || a.Kind != d.Next || !filled(a.Reason) {
		return errors.New("packet needs exact independent review and grant")
	}
	switch a.Kind {
	case "review-packet":
		d.Next = "grant-packet"
	case "grant-packet":
		d.Next = "preflight"
	default:
		return errors.New("unknown delivery action")
	}
	return nil
}

// Preflight is a pure decision. An interrupted caller must read the host again.
func (s *State) Preflight(h Host) string {
	if !s.Complete || s.Delivery == nil || s.Delivery.Next != "preflight" || !h.Observed || h.Error != "" {
		return "hold"
	}
	if (h.RefStatus != "absent" && h.RefStatus != "present") || (h.DraftStatus != "absent" && h.DraftStatus != "present") || (h.RefStatus == "present") != (h.Ref != "") || (h.DraftStatus == "present") != (h.Draft != nil) {
		return "hold"
	}
	p := s.Delivery.Packet
	if h.Destination != p.Destination || h.Branch != p.Branch || h.Base != p.Base || h.BaseSHA != p.BaseSHA {
		return "hold"
	}
	if h.Ref == "" && h.Draft == nil {
		return "create-branch"
	}
	if h.Ref != p.Head {
		return "hold"
	}
	if h.Draft == nil {
		return "create-draft"
	}
	if digest(h.Draft) != digest(p) {
		return "hold"
	}
	return "verified-readback"
}
