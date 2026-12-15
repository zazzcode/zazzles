package codescan

import (
	"reflect"
	"slices"
	"strings"
)

// citedInputs lists every repository file cited by the saved records behind
// one claim: its finding and claim descriptor, its use with grouped and linked
// uses, and its entry, registration, dispatch, callable, invocation and related
// entries. The scanner's Finding and Use IDs bind the entry and callable file
// digests but only the path and byte offset of the sink, so an unchanged ID
// alone cannot show that the cited code is unchanged. Bound means every cited
// file has one read digest in the capture's input inventory and every cited
// digest agrees with it.
type citedInputs struct {
	files []string
	bound bool
}

// claimCitations keeps the shared caller and use lists apart from the files
// that only the finding and descriptor add, so wide shared records are
// charged once.
type claimCitations struct{ caller, use, finding citedInputs }

func (c claimCitations) all() [3]citedInputs { return [3]citedInputs{c.caller, c.use, c.finding} }

// inputDigests maps each read input path to its single recorded digest. A path
// with conflicting digests or a changed, partial or unreadable observation
// has no usable digest. It also returns every inventoried path.
func inputDigests(m *manifest, b *budget) (map[string]string, map[string]bool, error) {
	out, known := map[string]string{}, map[string]bool{}
	if m == nil || m.Target == nil {
		return out, known, nil
	}
	if err := b.add(len(m.Target.Inputs)); err != nil {
		return nil, nil, err
	}
	unusable := map[string]bool{}
	for _, o := range m.Target.Inputs {
		known[o.Path] = true
		switch {
		case inputProbe(o):
		case o.State == "read" && o.Digest != nil && isHex(*o.Digest, 64):
			if prior, ok := out[o.Path]; ok && prior != *o.Digest {
				unusable[o.Path] = true
			}
			out[o.Path] = *o.Digest
		case o.State == "read" || incompleteCoverageInput(o.State):
			unusable[o.Path] = true
		}
	}
	for path := range unusable {
		delete(out, path)
	}
	return out, known, nil
}

// indexCheckMatches keys check matches by invocation and by the use a logging
// witness names, so each claim's walk includes the matches about it.
func (m *identityBuilder) indexCheckMatches(matches []checkMatch) error {
	if err := m.budget.add(len(matches)); err != nil {
		return err
	}
	m.checks = make(map[string][]checkMatch)
	for _, match := range matches {
		if match.InvocationID != "" {
			key := "invocation\x00" + match.InvocationID
			m.checks[key] = append(m.checks[key], match)
		}
		if match.Logging != nil && match.Logging.UseID != "" {
			key := "use\x00" + match.Logging.UseID
			m.checks[key] = append(m.checks[key], match)
		}
	}
	return nil
}

func (m *identityBuilder) citations(item Item, desc scanDescriptor) (claimCitations, error) {
	inv := m.index.invocations[item.InvocationContextID]
	d := m.index.dispatch[inv.DispatchID]
	caller, err := m.citedRecords("invocation\x00"+item.InvocationContextID+"\x00"+item.EntryID, func(w *citationWalk) {
		w.visit(m.index.entries[item.EntryID], m.index.entries[inv.EntryID], inv, d,
			m.index.registrations[d.RegistrationID], m.index.callables[d.CallableID])
		for _, args := range [][]coverageInput{inv.Inputs, inv.Closures} {
			for _, arg := range args {
				w.related(m.index.entries, arg)
			}
		}
		if inv.Receiver != nil {
			w.related(m.index.entries, *inv.Receiver)
		}
		w.visit(m.checks["invocation\x00"+item.InvocationContextID])
	})
	if err != nil {
		return claimCitations{}, err
	}
	use, err := m.citedRecords("use\x00"+item.UseID, func(w *citationWalk) {
		w.visit(m.index.uses[item.UseID], m.checks["use\x00"+item.UseID])
	})
	if err != nil {
		return claimCitations{}, err
	}
	// The finding and descriptor usually repeat the use's files; keep and
	// charge only the files they add.
	key := "finding\x00" + item.FindingID + "\x00" + item.UseID + "\x00" + item.InvocationContextID + "\x00" + item.EntryID
	finding, err := m.citedRecords(key, func(w *citationWalk) {
		f := m.index.findings[item.FindingID]
		w.visit(f, desc)
		for _, ids := range [][]string{f.GroupedUseIDs, f.LinkedUseIDs} {
			for _, id := range ids {
				w.visit(m.index.uses[id])
			}
		}
	}, caller, use)
	if err != nil {
		return claimCitations{}, err
	}
	return claimCitations{caller, use, finding}, nil
}

func (m *identityBuilder) citedRecords(key string, walk func(*citationWalk), known ...citedInputs) (citedInputs, error) {
	if prior, ok := m.cites[key]; ok {
		return prior, nil
	}
	w := &citationWalk{inputs: m.inputs, known: m.inventoried, files: map[string]bool{}, bound: true}
	walk(w)
	for _, prior := range known {
		for _, file := range prior.files {
			delete(w.files, file)
		}
	}
	if err := m.budget.add(len(w.files)); err != nil {
		return citedInputs{}, err
	}
	result := citedInputs{make([]string, 0, len(w.files)), w.bound}
	for file := range w.files {
		result.files = append(result.files, file)
	}
	slices.Sort(result.files)
	m.cites[key] = result
	return result, nil
}

type citationWalk struct {
	known  map[string]bool
	inputs map[string]string
	files  map[string]bool
	bound  bool
}

var (
	evidenceType = reflect.TypeFor[evidence]()
	spanType     = reflect.TypeFor[span]()
)

func (w *citationWalk) related(entries map[string]entry, arg coverageInput) {
	if arg.Origin.RelatedEntryID != "" {
		w.visit(entries[arg.Origin.RelatedEntryID])
	}
}

func (w *citationWalk) visit(records ...any) {
	for _, record := range records {
		w.value(reflect.ValueOf(record))
	}
}

// value walks the decoded wire records and cites every evidence and span
// value and every string field tagged source_path or registration_file. A
// source_path names a file only for some frameworks and a route for others,
// so it is cited only when either inventory records that path. A newly
// decoded field of those types is covered without another list. Scanner
// fields that the agent does not decode, such as dependency transforms, are
// not seen; a source file they alone name is not compared.
func (w *citationWalk) value(v reflect.Value) {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			w.value(v.Elem())
		}
	case reflect.Struct:
		switch v.Type() {
		case evidenceType:
			w.cite(v.FieldByName("Span").FieldByName("File").String(), v.FieldByName("SHA256").String())
		case spanType:
			w.cite(v.FieldByName("File").String(), "")
		default:
			for n := range v.NumField() {
				if name := fileNameField(v.Type().Field(n)); name != "" {
					w.citeName(v.Field(n), name == "registration_file")
				} else {
					w.value(v.Field(n))
				}
			}
		}
	case reflect.Slice, reflect.Array:
		if v.Type().Elem().Kind() == reflect.Uint8 {
			return
		}
		for n := range v.Len() {
			w.value(v.Index(n))
		}
	case reflect.Map:
		for it := v.MapRange(); it.Next(); {
			w.value(it.Value())
		}
	}
}

func fileNameField(f reflect.StructField) string {
	name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
	if name == "source_path" || name == "registration_file" {
		return name
	}
	return ""
}

func (w *citationWalk) citeName(v reflect.Value, file bool) {
	if v.Kind() == reflect.Pointer && !v.IsNil() {
		v = v.Elem()
	}
	if v.Kind() == reflect.String && (file || w.known[v.String()]) {
		w.cite(v.String(), "")
	}
}

func (w *citationWalk) cite(file, sha string) {
	if file == "" {
		return
	}
	w.files[file] = true
	recorded := w.inputs[file]
	if recorded == "" || sha != "" && sha != recorded {
		w.bound = false
	}
}

// unchangedInputs requires each use to cite source, so a record without
// source evidence cannot pass as unchanged.
func unchangedInputs(a, z identity) bool {
	if len(a.cited.use.files) == 0 || len(z.cited.use.files) == 0 {
		return false
	}
	for _, side := range [2]identity{a, z} {
		for _, cited := range side.cited.all() {
			if !cited.bound {
				return false
			}
			for _, file := range cited.files {
				if digest := a.inputs[file]; digest == "" || digest != z.inputs[file] {
					return false
				}
			}
		}
	}
	return true
}

func citedFiles(i identity) int {
	n := 0
	for _, cited := range i.cited.all() {
		n += len(cited.files)
	}
	return n
}
