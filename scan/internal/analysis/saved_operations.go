package analysis

import (
	"errors"
	"slices"

	"github.com/zazzcode/zazzles/internal/scanreceipt"
)

// Translate operation evidence into the common receipt checks. The
// reader keeps its native report types and the source rules stay shared.
func validJavaCommandVector(u CandidateUse) bool {
	f := u.Command
	v := scanreceipt.JavaCommandVector{
		Sink: javaSite(u.Sink), ShellCommand: f.EffectiveShellMode == "enabled", Context: len(u.Context), Positions: len(f.Operands),
		Paths: len(f.Paths), Dependencies: len(u.Dependencies),
		Evidence: func(i int) (scanreceipt.Site, string) { e := u.Context[i]; return javaSite(e), e.Text },
		Position: func(i int) scanreceipt.CommandPosition { return scanreceipt.CommandPosition(f.Operands[i]) },
		Link: func(i int) scanreceipt.CommandLink {
			p, d := f.Paths[i], u.Dependencies[i]
			if len(d.Transfers) == 0 {
				return scanreceipt.CommandLink{}
			}
			return scanreceipt.CommandLink{Dependency: p.Dependency, Operand: p.Operand, SinkSlot: d.SinkSlot, Transfer: javaSite(d.Transfers[len(d.Transfers)-1])}
		},
	}
	return v.Valid()
}

func savedRedirect(u CandidateUse) scanreceipt.Redirect {
	f := u.Redirect
	r := scanreceipt.Redirect{Sink: javaSite(u.Sink), Operation: f.Operation, Contract: f.ContractID, Paths: len(f.Paths), Dependencies: len(u.Dependencies)}
	if u.APIModel != nil {
		r.API, r.Library = u.APIModel.ID, u.APIModel.Library
	}
	if len(f.Paths) > 0 {
		r.Operand = f.Paths[0].Operand
	}
	if len(u.Dependencies) > 0 {
		d := u.Dependencies[0]
		r.SinkSlot = d.SinkSlot
		if len(d.Transfers) > 0 {
			r.Transfer = javaSite(d.Transfers[len(d.Transfers)-1])
		}
	}
	if u.Completeness != nil {
		sites := u.Completeness.Evidence["redirect_operand"]
		r.Citations = len(sites)
		if len(sites) > 0 {
			r.Citation = javaSite(sites[0])
		}
	}
	return r
}

// Keep conversion local. Both readers check the same native references.
func checkSavedCode(u CandidateUse) string {
	f := u.Code
	c := scanreceipt.Code{Sink: javaSite(u.Sink), Kind: u.Kind, Operation: f.Operation, Contract: f.ContractID,
		ExecutionContext: f.ExecutionContext, Shape: f.Shape, Constraint: f.Constraint, Paths: len(f.Paths), Dependencies: len(u.Dependencies)}
	if u.APIModel != nil {
		c.API, c.Library = u.APIModel.ID, u.APIModel.Library
	}
	if len(f.Paths) > 0 {
		p := f.Paths[0]
		c.Dependency = p.Dependency
		c.Operand, c.Protection, c.Controls = p.Operand, p.Protection, len(p.Controls)
	}
	if len(u.Dependencies) > 0 {
		d := u.Dependencies[0]
		c.SinkSlot, c.Source = d.SinkSlot, javaSite(d.Source)
		if len(d.Transfers) > 0 {
			c.Transfer = javaSite(d.Transfers[len(d.Transfers)-1])
		}
	}
	if u.Completeness == nil {
		return scanreceipt.CheckCode(c, u.Context, nil, javaSite)
	}
	return scanreceipt.CheckCode(c, u.Context, u.Completeness.Evidence, javaSite)
}

func checkSavedDecoder(u CandidateUse) string {
	d := scanreceipt.Decoder{Sink: javaSite(u.Sink), Kind: u.Kind,
		FindingStatus: u.Assessment.FindingStatus, AssessmentProtection: u.Assessment.Protection,
		Dependencies: len(u.Dependencies)}
	if u.APIModel != nil {
		d.API, d.Library = u.APIModel.ID, u.APIModel.Library
	}
	if f := u.Deserialization; f != nil {
		d.Operation, d.Contract, d.Paths = f.Operation, f.ContractID, len(f.Paths)
		d.Capability, d.OptionGap, d.Option, d.Version = f.Capability, f.OptionGap, f.Option, f.Version
		if len(f.Paths) > 0 {
			p := f.Paths[0]
			d.Dependency = p.Dependency
			d.Operand, d.Protection, d.Controls = p.Operand, p.Protection, len(p.Controls)+len(f.Controls)
		}
		if len(u.Dependencies) > 0 {
			dep := u.Dependencies[0]
			d.SinkSlot, d.Source = dep.SinkSlot, javaSite(dep.Source)
			if len(dep.Transfers) > 0 {
				d.Transfer = javaSite(dep.Transfers[len(dep.Transfers)-1])
			}
		}
	}
	var roles map[string][]Evidence
	if c := u.Completeness; c != nil {
		roles = c.Evidence
		for _, g := range u.Gaps {
			if g.Kind == "java_deserialization_type_policy" && g.At == u.Sink.Span && g.Detail != "" {
				d.TypePolicyGap = slices.Contains(c.Blockers, g) && slices.Contains(c.Coverage, g)
				break
			}
		}
	}
	return scanreceipt.CheckDecoder(d, u.Context, roles, javaSite)
}

// ValidateObservation checks the same invocation and fixed destination
// before material selection and after a report is read.
func (u CandidateUse) ValidateObservation() error {
	a := u.Assessment
	o := scanreceipt.Observation[Evidence]{
		Sink: citationSite(u.Sink), Kind: u.Kind, Invocation: u.InvocationContextID, Context: u.Context,
		Status: a.Status, Decision: a.QuestionVersion != "" || a.RequestDigest != "" || len(a.Answers) != 0 || a.FindingStatus != "" || a.Protection != "",
		Dependencies: len(u.Dependencies)}
	if u.CallableFacts != nil {
		o.Method = citationSite(u.CallableFacts.Definition)
	}
	if u.APIModel != nil {
		o.API, o.Library = u.APIModel.ID, u.APIModel.Library
	}
	if f := u.Outbound; f != nil {
		o.Operation, o.Contract, o.Origin = f.Operation, f.ContractID, f.DestinationOrigin
		o.Transport, o.Slot, o.Paths = f.Transport, f.Operand, len(f.Paths)
		if p := f.Provenance; p != nil {
			o.Binding, o.Operand, o.Origins, o.Gaps = p.Binding, citationSite(p.Operand), len(p.Origins), len(p.Gaps)
			if len(p.Origins) == 1 {
				path := p.Origins[0]
				o.PathOrigin, o.Literal, o.Transfers, o.StorageKey = path.Origin, citationSite(path.Source), path.Transfers, path.StorageKey
			}
		}
	}
	if problem := scanreceipt.CheckObservation(o, citationSite); problem != "" {
		return errors.New(problem)
	}
	return nil
}

func citationSite(e Evidence) scanreceipt.Site {
	s := javaSite(e)
	s.Text, s.FirstLine, s.LastLine = e.Text, e.Span.StartLine, e.Span.EndLine
	return s
}
