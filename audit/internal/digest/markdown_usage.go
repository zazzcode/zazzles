package digest

import (
	"fmt"
	"slices"
	"strings"
)

// usageConditions states the usage scan: one clause for a single computed project, one per
// project otherwise, and "not assessed" when no project was scanned.
func usageConditions(views []view) string {
	var clauses []string
	scanned := false
	for _, v := range views {
		condition := v.header.Usage
		if condition == "" {
			condition = "not assessed"
		} else {
			scanned = true
		}
		clauses = append(clauses, span(v.header.Dir)+" "+condition)
	}
	switch {
	case !scanned:
		return "not assessed"
	case len(views) == 1:
		return views[0].header.Usage
	}
	return strings.Join(clauses, "; ")
}

// installScriptText is what digest.md says of a row that removes a package which can have an install script,
// "" for every other row.
func installScriptText(r Record) string {
	if r.Kind != KindDependency || r.Usage == nil || r.Usage.Status != "not-found" || !slices.Contains(r.Notes, NoteInstallScriptUnknown) {
		return ""
	}
	return "Not known: whether the package has an install script. Read `scripts` in its published `package.json` before you remove it."
}

// usageText is a row's usage sentences in Commands and notes: for a removal, that nothing
// was found and the fallback route; for a referenced dependency, the first location and how
// many more matches; for an inconclusive one, the guards and the mentions.
func usageText(r Record) []string {
	u := r.Usage
	if u == nil || r.Kind != KindDependency {
		return nil
	}
	var parts []string
	switch u.Status {
	case "not-found":
		parts = append(parts, "No reference found in any of 7 categories.")
		if text := installScriptText(r); text != "" {
			parts = append(parts, text)
		}
		if f := r.Fallback; f != nil {
			line := "If a reference is found: " + f.Class
			if f.Target != "" {
				line += " to " + span(f.Target)
			}
			if len(f.Commands) > 0 {
				line += " (" + strings.Join(spans(f.Commands), ", then ") + ")"
			}
			parts = append(parts, line+".")
		}
	case "referenced":
		total, first := 0, ""
		for _, name := range []string{"code", "scripts", "ci", "config", "markup", "other"} {
			s, ok := u.Surfaces[name]
			if !ok {
				continue
			}
			total += s.Count
			if first == "" && len(s.Where) > 0 {
				first = s.Where[0]
			}
		}
		if first != "" {
			line := "Used at " + span(first)
			if total > 1 {
				line += fmt.Sprintf(" and %d more", total-1)
			}
			parts = append(parts, line+".")
		}
	case "inconclusive":
		parts = append(parts, "Usage inconclusive: "+strings.Join(spans(u.Guards), ", ")+".")
		if len(u.Mentions) > 0 {
			parts = append(parts, "Mentioned at "+strings.Join(spans(u.Mentions), ", ")+".")
		}
	}
	return parts
}

// likelyUsage words the usage evidence of a likely code change.
func likelyUsage(reasons []string) string {
	switch {
	case slices.Contains(reasons, "referenced"):
		return "referenced"
	case slices.Contains(reasons, "usage_inconclusive"):
		return "usage inconclusive"
	}
	return "usage not assessed"
}
