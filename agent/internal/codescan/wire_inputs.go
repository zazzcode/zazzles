package codescan

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"strings"
)

func validateInputObservations(t target, files []evidence, limits []string, entry string) error {
	if !isHex(t.InputsSHA256, 64) || t.Inputs == nil {
		return errors.New("invalid_schema: invalid input observation header")
	}
	if t.RootChildren == nil && !slices.Contains(limits, "directory_inventory_unrecorded") {
		return errors.New("invalid_schema: missing root directory observation limit")
	}
	if err := validateChildren(t.RootChildren); err != nil {
		return err
	}
	var path string
	var probe, material inputObservation
	changed := false
	keys := make(map[string]bool, len(t.Inputs))
	for i, observed := range t.Inputs {
		if err := validateInputShape(observed, limits); err != nil {
			return err
		}
		core := observed
		core.Roles = nil
		key, _ := json.Marshal(core)
		if keys[string(key)] || i > 0 && compareInputObservations(t.Inputs[i-1], observed) >= 0 {
			return errors.New("invalid_schema: input observations must be ordered and distinct")
		}
		keys[string(key)] = true
		if observed.State == "excluded" {
			continue
		}
		if path != observed.Path {
			path = observed.Path
			probe, material = inputObservation{}, inputObservation{}
		}
		if observed.State == "changed" || probe.Path != "" && inputConflict(probe, observed) ||
			material.Path != "" && inputConflict(material, observed) {
			changed = true
		}
		if inputProbe(observed) {
			probe = observed
		} else {
			material = observed
		}
	}
	if changed && (t.Worktree != "changed" || !slices.Contains(limits, "input_changed")) {
		return referenceError("changed input observations lack their limiting state")
	}
	if (t.Before.Worktree == "dirty" || t.After.Worktree == "dirty") && t.Worktree != "dirty" && t.Worktree != "changed" ||
		(t.Before.Worktree == "changed" || t.After.Worktree == "changed") && t.Worktree != "changed" {
		return referenceError("worktree state discards dirty or changed observations")
	}
	if t.Worktree == "clean" {
		if !oneOf(t.Before.Worktree, "clean", "unknown") || !oneOf(t.After.Worktree, "clean", "unknown") {
			return referenceError("clean worktree contradicts passive observations")
		}
		for _, limit := range limits {
			switch limit {
			case "binary_sha256_unknown", "build_revision_unknown", "scanner_version_unknown", "coverage_unrecorded", "repository_id_unrecorded":
			case "entry_inventory_unrecorded":
				if !completeRegistrationInputReads(entry, t.Inputs) {
					return referenceError("clean worktree lacks full registration input reads")
				}
			default:
				return referenceError("clean worktree contradicts recorded limits")
			}
		}
		if !completeCleanInputMembership(t) {
			return referenceError("clean worktree lacks observed directory membership")
		}
	}
	return validateInputFiles(t, files, limits)
}

// completeRegistrationInputReads keeps the registration cut separate from
// the full observations required for source verification.
func completeRegistrationInputReads(entry string, inputs []inputObservation) bool {
	if !safePath(entry) {
		return false
	}
	required := map[string]bool{entry: true}
	for _, o := range inputs {
		if o.State != "excluded" || o.Path == ".git" && str(o.Reason) == "skipped_directory" {
			continue
		}
		if !registrationInputExclusion(o) {
			return false
		}
		required[o.Path] = true
	}
	for _, o := range inputs {
		if o.State == "read" && o.Digest != nil && o.Size != nil {
			delete(required, o.Path)
		}
	}
	return len(required) == 0
}

func registrationInputExclusion(o inputObservation) bool {
	return len(o.Roles) == 1 && (o.Roles[0] == "registration" && str(o.Reason) == "entry_not_selected" ||
		o.Roles[0] == "runner" && str(o.Reason) == "runner_not_selected")
}

func validateInputShape(o inputObservation, limits []string) error {
	if !safePath(o.Path) || len(o.Roles) == 0 || !sortedSet(o.Roles) ||
		slices.ContainsFunc(o.Roles, func(role string) bool { return !safeLabel(role, 128) }) ||
		(o.Digest == nil) != (o.Size == nil) || o.Size != nil && (*o.Size < 0 || !isHex(*o.Digest, 64)) {
		return errors.New("invalid_schema: invalid observation path, roles or file pin")
	}
	if o.State == "read" {
		if o.Reason != nil || (o.Digest == nil) == (o.Children == nil) {
			return errors.New("invalid_schema: invalid complete input")
		}
		return validateChildren(o.Children)
	}
	if !oneOf(o.State, "missing", "excluded", "partial", "unreadable", "changed") ||
		o.Reason == nil || !safeLabel(*o.Reason, 128) || o.Children != nil || o.State != "changed" && o.Digest != nil {
		return errors.New("invalid_schema: invalid incomplete input")
	}
	if oneOf(o.State, "partial", "unreadable", "changed") && !slices.Contains(limits, "input_"+o.State) {
		return errors.New("invalid_schema: incomplete input lacks its limit")
	}
	return nil
}

func compareInputObservations(a, b inputObservation) int {
	for _, order := range []int{cmp.Compare(a.Path, b.Path), cmp.Compare(a.State, b.State),
		cmp.Compare(str(a.Digest), str(b.Digest)), slices.Compare(a.Roles, b.Roles), cmp.Compare(str(a.Reason), str(b.Reason))} {
		if order != 0 {
			return order
		}
	}
	return slices.CompareFunc(a.Children, b.Children, func(x, y directoryChild) int {
		if n := cmp.Compare(x.Name, y.Name); n != 0 {
			return n
		}
		return cmp.Compare(x.Type, y.Type)
	})
}

func inputProbe(input inputObservation) bool {
	return input.State == "partial" && oneOf(str(input.Reason), "path_type_directory", "path_type_nondirectory")
}

func inputConflict(a, b inputObservation) bool {
	if a.State == "changed" || b.State == "changed" {
		return true
	}
	if inputProbe(b) {
		a, b = b, a
	}
	if inputProbe(a) {
		directory := str(a.Reason) == "path_type_directory"
		switch {
		case inputProbe(b):
			return directory != (str(b.Reason) == "path_type_directory")
		case b.State == "read":
			return directory != (b.Children != nil)
		default:
			return b.State == "missing"
		}
	}
	return a.State != b.State || str(a.Digest) != str(b.Digest) ||
		(a.Size == nil) != (b.Size == nil) || a.Size != nil && *a.Size != *b.Size ||
		(a.Children == nil) != (b.Children == nil) || !slices.Equal(a.Children, b.Children)
}

func validateInputFiles(t target, files []evidence, limits []string) error {
	type inputPin struct{ path, digest string }
	reads := map[inputPin]int64{}
	fields := []string{"scan-inputs/v1"}
	var lastRead inputPin
	for _, o := range t.Inputs {
		if o.Digest == nil {
			continue
		}
		pin := inputPin{o.Path, *o.Digest}
		if prior, ok := reads[pin]; ok && prior != *o.Size {
			return referenceError("recorded file pin has conflicting sizes")
		}
		reads[pin] = *o.Size
		// The observations already passed canonical order by path, state and
		// digest, so the full reads can be collected in their observed order.
		if o.State == "read" && pin != lastRead {
			fields = append(fields, pin.path, pin.digest)
			lastRead = pin
		}
	}
	if framedDigest(fields...) != t.InputsSHA256 {
		return referenceError("input digest differs from the recorded full reads")
	}
	for _, f := range files {
		path := f.Span.File
		if f.SHA256 == "" || path == "" ||
			!safePath(path) && t.Worktree != "clean" && slices.Contains(limits, "input_path_redacted") {
			continue
		}
		size, ok := reads[inputPin{path, f.SHA256}]
		end := int64(f.Span.EndByte)
		if !ok || size < end || f.Span.StartByte == 0 && size != end {
			return referenceError("saved file bytes do not agree with observed inputs")
		}
	}
	return nil
}

func completeCleanInputMembership(t target) bool {
	type listing struct {
		children []directoryChild
		matched  int
	}
	dirs := map[string]*listing{"": {children: t.RootChildren}}
	for _, o := range t.Inputs {
		if o.State == "excluded" && o.Path != ".git" && str(o.Reason) == "skipped_directory" {
			return false
		}
		if o.Children != nil {
			dirs[o.Path] = &listing{children: o.Children}
		}
	}
	for _, o := range t.Inputs {
		if o.State != "read" {
			continue
		}
		parent, name := "", o.Path
		if i := strings.LastIndexByte(o.Path, '/'); i >= 0 {
			parent, name = o.Path[:i], o.Path[i+1:]
		}
		kind := "file"
		if o.Children != nil {
			kind = "directory"
		}
		dir := dirs[parent]
		if dir == nil || o.Path == ".git" {
			return false
		}
		i, ok := slices.BinarySearchFunc(dir.children, name, compareInputChild)
		if !ok || dir.children[i].Type != kind {
			return false
		}
		dir.matched++
	}
	for path, dir := range dirs {
		want := len(dir.children)
		if path == "" {
			if _, git := slices.BinarySearchFunc(dir.children, ".git", compareInputChild); git {
				want--
			}
		}
		if dir.matched != want {
			return false
		}
	}
	return true
}

func compareInputChild(child directoryChild, name string) int {
	return cmp.Compare(child.Name, name)
}
