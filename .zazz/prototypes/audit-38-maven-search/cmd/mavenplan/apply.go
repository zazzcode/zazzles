package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"example.test/resolver/cmd/internal/checkout"
	"example.test/resolver/mavenplan"
)

// applied makes the changes of one part of a saved plan in a copy of the project, from the rows of
// the part alone, resolves the changed project and compares it with the look of the part in the
// plan's record. It writes the changed files to the output directory and says what it found.
func (p planning) applied(ctx context.Context, plan, part, dir, out string) error {
	data, err := os.ReadFile(plan)
	if err != nil {
		return err
	}
	// Only the rows are read for the changes: the edit of each step and of its companions.
	type steps struct {
		Changes, Forced []struct {
			mavenplan.Edit
			Companions []mavenplan.Edit `json:"companions"`
		}
		Look int `json:"look"`
	}
	var saved struct {
		Inside steps             `json:"inside_line"`
		Across *steps            `json:"across_line"`
		Asked  *mavenplan.Record `json:"asked"`
	}
	if err := json.Unmarshal(data, &saved); err != nil {
		return err
	}
	rows := saved.Inside
	switch {
	case part == "across" && saved.Across == nil:
		return errors.New("the plan has no second part")
	case part == "across":
		rows = *saved.Across
	case part != "inside":
		return fmt.Errorf("-part is inside or across, not %q", part)
	}
	var edits []mavenplan.Edit
	for _, step := range append(rows.Changes, rows.Forced...) {
		edits = append(append(edits, step.Edit), step.Companions...)
	}
	files, projects, err := checkout.Read(dir, out)
	if err != nil {
		return err
	}
	if len(projects) != 1 {
		return fmt.Errorf("the directory holds %d projects, and a plan is of one", len(projects))
	}
	changed, err := mavenplan.ApplyEdits(files, edits...)
	if err != nil {
		return err
	}
	for name, text := range changed {
		path := filepath.Join(out, "project", filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, text, 0o644); err != nil {
			return err
		}
	}
	inventory, outcome := mavenResolve(ctx, p, changed, projects[0])
	if !outcome.KeepsLibraries() {
		return fmt.Errorf("the changed project does not resolve: %s", outcome.Reason)
	}
	got := map[mavenplan.Copy][]string{}
	own := map[string]bool{}
	for _, module := range inventory.Modules {
		own[module.Name+"@"+module.Version] = true
	}
	for _, module := range inventory.Modules {
		for _, held := range module.Packages {
			if own[held.Name+"@"+held.Version] {
				continue // a module of the project is no copy of the plan
			}
			c := mavenplan.Copy{Module: module.Path, Package: held.Name}
			got[c] = append(got[c], held.Version)
		}
	}
	want, err := mavenplan.End(saved.Asked, rows.Look)
	if err != nil {
		return err
	}
	var differences []string
	for c := range want {
		if _, ok := got[c]; !ok {
			got[c] = nil
		}
	}
	for c, versions := range got {
		slices.Sort(versions)
		expected := slices.Clone(want[c])
		slices.Sort(expected)
		if !slices.Equal(versions, expected) {
			differences = append(differences, fmt.Sprintf("%s %s: the changed project has %v, the part's look %v", c.Module, c.Package, versions, expected))
		}
	}
	slices.Sort(differences)
	report := fmt.Sprintf("Part %s: %d changes of %d steps were made from its rows, in the project as it is. The changed project has %d packages in %d modules.\n",
		part, len(edits), len(rows.Changes)+len(rows.Forced), len(got), len(inventory.Modules))
	if outcome.Reason != "" {
		report += "Not everything could be read: " + outcome.Reason + "\n"
	}
	if len(differences) == 0 {
		report += "It is the project of the part's look in the record: every package of every module has the same version.\n"
	} else {
		report += fmt.Sprintf("It differs from the part's look in the record in %d packages:\n%s\n", len(differences), strings.Join(differences, "\n"))
	}
	if err := os.WriteFile(filepath.Join(out, "applied.txt"), []byte(report), 0o644); err != nil {
		return err
	}
	_, err = fmt.Fprint(p.stdout, report)
	return err
}
