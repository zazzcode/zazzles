package digest

import (
	"fmt"
	"slices"
	"strings"
)

const (
	detailUndated     = "undated_dependencies"
	detailUndatedMore = "undated_dependencies_more"
	// capUndated bounds the packages a record names.
	capUndated = 3
)

// addUndated names the new packages the rows install whose age is unknown, with the note.
func addUndated(rec *Record, rows ...*row) {
	var names []string
	for _, r := range rows {
		names = appendUnique(names, r.undated...)
	}
	if len(names) == 0 {
		return
	}
	slices.Sort(names)
	rec.Notes = appendUnique(rec.Notes, NoteDependencyUndated)
	if rec.EcosystemDetail == nil {
		rec.EcosystemDetail = map[string]any{}
	}
	list, more := capList(names, capUndated)
	rec.EcosystemDetail[detailUndated] = list
	if more > 0 {
		rec.EcosystemDetail[detailUndatedMore] = more
	}
}

// undatedText is what digest.md says beside a row that installs a package of unknown age.
func undatedText(r Record) string {
	names, _ := r.EcosystemDetail[detailUndated].([]string)
	if len(names) == 0 {
		return ""
	}
	more := ""
	if n, _ := r.EcosystemDetail[detailUndatedMore].(int); n > 0 {
		more = fmt.Sprintf(" and %d more", n)
	}
	return "Also installs " + strings.Join(spans(names), ", ") + more +
		" with an unknown publish time: check its age against the minimum release age."
}
