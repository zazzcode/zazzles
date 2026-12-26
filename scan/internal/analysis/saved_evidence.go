package analysis

import (
	"errors"
	"fmt"
	"path"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanreceipt"
)

type savedEvidenceIndex struct {
	hashes map[string]string
	files  map[string]Span
}

func validateSavedEvidence(r *AnalysisReport, uses map[string]int) error {
	index := savedEvidenceIndex{map[string]string{}, map[string]Span{}}
	for i, e := range r.Files {
		if e.Span.File == "" || !validSavedDigest(e.SHA256) {
			return fmt.Errorf("files[%d]: expected file span and whole-file SHA-256", i)
		}
		if _, duplicate := index.files[e.Span.File]; duplicate {
			return fmt.Errorf("files[%d].span.file: duplicate file inventory path", i)
		}
		index.files[e.Span.File] = e.Span
		index.hashes[e.Span.File] = e.SHA256
	}
	for i, u := range r.Uses {
		if err := validateSavedAssessment(u, r.Uses, uses); err != nil {
			return fmt.Errorf("uses[%d].assessment.%w", i, err)
		}
		if err := validateSavedControlIndices(u); err != nil {
			return fmt.Errorf("uses[%d].%w", i, err)
		}
		if u.Sink.Span.File == "" {
			return fmt.Errorf("uses[%d].sink.span.file: sink file is required", i)
		}
	}
	return index.walk(reflect.ValueOf(r), "$", -1)
}

func validateSavedAssessment(u CandidateUse, uses []CandidateUse, ids map[string]int) error {
	a := u.Assessment
	if a.DeduplicatedFrom != "" {
		i, ok := ids[a.DeduplicatedFrom]
		if !ok || a.DeduplicatedFrom == u.ID || !savedReuseMatches(u, uses[i]) {
			return errors.New("deduplicated_from: requires a compatible completed direct origin")
		}
	}
	var gaps map[Gap]bool
	for i, res := range a.Resolutions {
		if res.Discharged && res.Blocker != nil && gaps == nil {
			gaps = savedDischargeBlockers(u)
		}
		if res.Discharged && (!res.Verified || len(res.Citation) == 0 || res.Dependency == nil && res.Blocker == nil ||
			res.Blocker != nil && !gaps[*res.Blocker]) {
			return fmt.Errorf("resolutions[%d].discharged: no verified citation and applicable dependency or blocker", i)
		}
	}
	for i, g := range a.PathGroups {
		if !savedAssessmentStateValid(g.Status) {
			return fmt.Errorf("path_groups[%d].status: unsupported assessment status", i)
		}
		if g.FindingStatus != "" && !savedAssessmentStatusValid(g.FindingStatus) {
			return fmt.Errorf("path_groups[%d].finding_status: unsupported result status", i)
		}
		if g.Group < 0 || g.Key == "" || g.RequestBytes < 0 || !distinctSavedPaths(g.Dependencies, g.Omitted) {
			return fmt.Errorf("path_groups[%d]: invalid group identity or dependency set", i)
		}
	}
	for i, o := range a.EvidenceOmissions {
		if o.Bytes < 0 || o.Kind == "" {
			return fmt.Errorf("evidence_omissions[%d]: invalid omitted evidence record", i)
		}
	}
	return nil
}

func savedReuseMatches(member, origin CandidateUse) bool {
	a, b := member.Assessment, origin.Assessment
	return a.Status == "completed" && b.Status == "completed" && b.DeduplicatedFrom == "" &&
		validSavedDigest(a.RequestDigest) && a.RequestDigest == b.RequestDigest && member.Kind == origin.Kind &&
		a.QuestionVersion != "" && a.QuestionVersion == b.QuestionVersion && a.Provider != "" &&
		a.Provider == b.Provider && a.Model != "" && a.Model == b.Model
}

func savedDischargeBlockers(u CandidateUse) map[Gap]bool {
	gaps := make(map[Gap]bool, len(u.Gaps))
	sources := [][]Gap{u.Gaps}
	if c := u.Completeness; c != nil {
		sources = append(sources, c.Blockers, c.Coverage, c.Judged, c.Resolved)
	}
	for _, source := range sources {
		for _, gap := range source {
			gaps[gap] = true
		}
	}
	return gaps
}

func validateSavedControlIndices(u CandidateUse) error {
	context := len(u.Context)
	if u.Kind == "outbound_http_candidate" || u.Outbound != nil {
		if err := u.ValidateObservation(); err != nil {
			return err
		}
	}
	if u.Outbound.Validate(len(u.Dependencies), context) != nil {
		return errors.New("outbound: invalid destination origin, path or control reference")
	}
	if f := u.Path; f != nil {
		for i, path := range f.Paths {
			if !savedIndicesInRange(path.Controls, len(f.Guards)) {
				return fmt.Errorf("path.paths[%d].controls: guard index out of bounds", i)
			}
		}
		for i, operand := range f.Operands {
			if !savedIndicesInRange(operand.Context, context) {
				return fmt.Errorf("path.operands[%d].context: evidence index out of bounds", i)
			}
		}
		for i, guard := range f.Guards {
			if guard.Context < 0 || guard.Context >= context {
				return fmt.Errorf("path.guards[%d].context: evidence index out of bounds", i)
			}
		}
		if f.Extractor != nil && (f.Extractor.Context < 0 || f.Extractor.Context >= context) {
			return errors.New("path.extractor.context: evidence index out of bounds")
		}
	}
	if f := u.Command; f != nil {
		var id, library string
		if u.APIModel != nil {
			id, library = u.APIModel.ID, u.APIModel.Library
		}
		if !scanreceipt.CommandBinding(u.Sink.Span.File, f.Operation, f.ContractID, id, library) {
			return errors.New("command: source, operation and API contract disagree")
		}

		for i, path := range f.Paths {
			if !savedIndicesInRange(path.Controls, context) {
				return fmt.Errorf("command.paths[%d].controls: evidence index out of bounds", i)
			}
		}
		for i, operand := range f.Operands {
			if !savedIndicesInRange(operand.Context, context) {
				return fmt.Errorf("command.operands[%d].context: evidence index out of bounds", i)
			}
		}
		if f.ContractID == scanreceipt.JavaRuntimeVector && !validJavaCommandVector(u) {
			return errors.New("command.operands: Java vector evidence disagrees with position")
		}
	}
	if u.Code != nil {
		if problem := checkSavedCode(u); problem != "" {
			return errors.New(problem)
		}
	}
	if u.Redirect != nil {
		if problem := savedRedirect(u).Check(); problem != "" {
			return errors.New(problem)
		}
	}
	if f := u.Upload; f != nil {
		for i, control := range f.TypeControls {
			if control.Context < 0 || control.Context >= context {
				return fmt.Errorf("upload.type_controls[%d].context: evidence index out of bounds", i)
			}
		}
	}
	if u.Deserialization != nil || u.Kind == DeserializationKind {
		if problem := checkSavedDecoder(u); problem != "" {
			return errors.New(problem)
		}
	}
	if f := u.Deserialization; f != nil {
		for i, control := range f.Controls {
			if control.Context < 0 || control.Context >= context {
				return fmt.Errorf("deserialization.controls[%d].context: evidence index out of bounds", i)
			}
		}
	}
	var code, redirect, upload, deserialization, pollution []CommandPath
	if u.Code != nil {
		code = u.Code.Paths
	}
	if u.Redirect != nil {
		redirect = u.Redirect.Paths
	}
	if u.Upload != nil {
		upload = u.Upload.Paths
	}
	if u.Deserialization != nil {
		deserialization = u.Deserialization.Paths
	}
	if u.Pollution != nil {
		pollution = u.Pollution.Paths
	}
	for _, payload := range []struct {
		name  string
		paths []CommandPath
	}{
		{"code", code}, {"redirect", redirect}, {"upload", upload}, {"deserialization", deserialization}, {"pollution", pollution},
	} {
		for i, path := range payload.paths {
			if !savedIndicesInRange(path.Controls, context) {
				return fmt.Errorf("%s.paths[%d].controls: evidence index out of bounds", payload.name, i)
			}
		}
	}
	return nil
}

func savedIndicesInRange(indices []int, limit int) bool {
	for _, index := range indices {
		if index < 0 || index >= limit {
			return false
		}
	}
	return true
}

func distinctSavedPaths(lists ...[]int) bool {
	seen := map[int]bool{}
	for _, list := range lists {
		for _, d := range list {
			if seen[d] {
				return false
			}
			seen[d] = true
		}
	}
	return true
}

func validSavedDigest(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := range len(s) {
		if !('0' <= s[i] && s[i] <= '9' || 'a' <= s[i] && s[i] <= 'f') {
			return false
		}
	}
	return true
}

func (idx savedEvidenceIndex) evidence(e Evidence, field string) error {
	if err := idx.span(e.Span, field+".span"); err != nil {
		return err
	}
	if e.SHA256 == "" {
		return nil
	}
	if !validSavedDigest(e.SHA256) || e.Span.File == "" {
		return fmt.Errorf("%s.sha256: invalid whole-file digest or missing source path", field)
	}
	if hash := idx.hashes[e.Span.File]; hash != "" && hash != e.SHA256 {
		return fmt.Errorf("%s.sha256: disagrees with another whole-file digest", field)
	}
	idx.hashes[e.Span.File] = e.SHA256
	return nil
}

// An unread input can name a file without having inspected even its first
// line. Validate that placeholder as a path with no coordinates.
func savedGapValidationSpan(g Gap) Span {
	s := g.At
	if s.File == "" || s.StartLine != 1 || s.EndLine != 0 || s.StartByte != 0 || s.EndByte != 0 {
		return s
	}
	switch g.Kind {
	case "symfony_config_unread", "config_file_unread", "work_limit":
		s.StartLine = 0
	}
	return s
}

func (idx savedEvidenceIndex) span(s Span, field string) error {
	if s == (Span{}) {
		return nil
	}
	if s.File == "" || s.File == "." || s.File == ".." || path.IsAbs(s.File) || strings.ContainsAny(s.File, "\\:\x00") ||
		path.Clean(s.File) != s.File || strings.HasPrefix(s.File, "../") {
		return fmt.Errorf("%s.file: expected a normalized repository-relative file path", field)
	}
	if s.StartByte < 0 || s.EndByte < s.StartByte || s.StartLine < 0 || s.EndLine < s.StartLine ||
		s.StartLine == 0 && (s.EndLine != 0 || s.EndByte != 0) {
		return fmt.Errorf("%s: invalid span order or missing line coordinates", field)
	}
	if f, ok := idx.files[s.File]; ok && (f.EndByte > 0 && s.EndByte > f.EndByte || f.EndLine > 0 && s.EndLine > f.EndLine) {
		return fmt.Errorf("%s: exceeds known file bounds", field)
	}
	return nil
}

// Walk persisted Go fields only. Evidence-like opaque metadata does not gain
// semantic authority merely for including a span or a digest.
func (idx savedEvidenceIndex) walk(v reflect.Value, field string, deps int) error {
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}
	switch v.Type() {
	case reflect.TypeFor[Evidence]():
		return idx.evidence(v.Interface().(Evidence), field)
	case reflect.TypeFor[Span]():
		return idx.span(v.Interface().(Span), field)
	case reflect.TypeFor[Gap]():
		gap := v.Interface().(Gap)
		return idx.span(savedGapValidationSpan(gap), field+".at")
	case reflect.TypeFor[CandidateUse]():
		deps = v.FieldByName("Dependencies").Len()
	}
	switch v.Kind() {
	case reflect.Struct:
		return idx.walkStruct(v, field, deps)
	case reflect.Slice, reflect.Array:
		kind := v.Type().Elem().Kind()
		if kind != reflect.Struct && kind != reflect.Pointer && kind != reflect.Slice {
			return nil
		}
		for i := 0; i < v.Len(); i++ {
			if err := idx.walk(v.Index(i), field+"["+strconv.Itoa(i)+"]", deps); err != nil {
				return err
			}
		}
	case reflect.Map:
		if v.Type().Key().Kind() != reflect.String {
			return nil
		}
		keys := v.MapKeys()
		slices.SortFunc(keys, func(a, b reflect.Value) int { return strings.Compare(a.String(), b.String()) })
		for _, key := range keys {
			if err := idx.walk(v.MapIndex(key), field+"[]", deps); err != nil {
				return err
			}
		}
	}
	return nil
}

func (idx savedEvidenceIndex) walkStruct(v reflect.Value, field string, deps int) error {
	for i := 0; i < v.NumField(); i++ {
		f := v.Type().Field(i)
		key, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if key == "" || key == "-" || !f.IsExported() {
			continue
		}
		child := field + "." + key
		value := v.Field(i)
		if deps >= 0 && !validSavedPathIndices(v.Type(), value, key, deps) {
			return fmt.Errorf("%s: dependency index out of bounds", child)
		}
		if err := idx.walk(value, child, deps); err != nil {
			return err
		}
	}
	return nil
}

func validSavedPathIndices(parent reflect.Type, v reflect.Value, key string, count int) bool {
	if key == "dependency" {
		if v.Kind() == reflect.Pointer {
			if v.IsNil() {
				return true
			}
			v = v.Elem()
		}
		if v.Kind() == reflect.Int {
			return v.Int() >= 0 && v.Int() < int64(count)
		}
	}
	if key == "dependencies" && v.Kind() == reflect.Slice && v.Type().Elem().Kind() == reflect.Int ||
		key == "omitted" && parent == reflect.TypeFor[PathGroupResult]() {
		for i := 0; i < v.Len(); i++ {
			if n := v.Index(i).Int(); n < 0 || n >= int64(count) {
				return false
			}
		}
	}
	return true
}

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
