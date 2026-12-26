package maveninv

import (
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/osvscanner"
)

// maxTimes bounds the releases of one package whose publish time a run reads.
const maxTimes = 10

// agedFix is publishedFix among the releases that are not too young. The first release that it passes over
// for its age is kept beside the target. A target whose age is not known stays, with the reason.
func agedFix(l model.Library, r inventory.Releases, policy facts.ReleaseAgePolicy) model.Fix {
	left := slices.Clone(r.Versions)
	var young *model.TooNew
	for {
		fix := publishedFix(l, left)
		fix.TooNew = young
		if fix.Target == "" {
			return fix
		}
		state, reason, published := ageOf(r, fix.Target, policy)
		if state != "ineligible" {
			fix.AgeReason = reason
			return fix
		}
		if young == nil {
			young = &model.TooNew{Target: fix.Target, Change: fix.Change, Published: published,
				InstallableAt: facts.InstallableAt(published, policy.Minutes), Clears: []string{}}
			for _, a := range l.Advisories {
				if id := a.IDs[0]; !slices.Contains(fix.Unresolved, id) && !young.ClearsID(id) {
					young.Clears = append(young.Clears, id)
				}
			}
		}
		left = slices.DeleteFunc(left, func(v string) bool { return v == fix.Target })
	}
}

// ageOf applies the policy to one release. Rule: both times are at or after the publication, so either one
// can show that a release is old enough, and only its own time that it is too young.
func ageOf(r inventory.Releases, version string, policy facts.ReleaseAgePolicy) (state, reason, published string) {
	if state, _ := policy.Check(r.Name, version, r.Changed); state == "eligible" {
		return state, "", ""
	}
	published = r.PublishTime(version)
	state, reason = policy.Check(r.Name, version, published)
	return state, reason, published
}

// Unaged reports whether a release of the list can be younger than the policy admits.
func Unaged(r inventory.Releases, policy facts.ReleaseAgePolicy) bool {
	state, _ := policy.Check(r.Name, "", r.Changed)
	return state != "eligible"
}

// ReadTimes fills in the publish times that the fix targets need. It asks for the target that agedFix
// gives without the time, and again for the next one, so that agedFix gives the same answer from the saved
// times. read gives "" for a time that is not known, which ends the questions about that package.
func ReadTimes(raw []byte, releases []inventory.Releases, policy facts.ReleaseAgePolicy, read func(name, version string) string) {
	rows, _ := osvscanner.ReadMaven(raw) // An error leaves no rows, and Libraries reports it.
	ended := map[string]bool{}
	for _, row := range rows {
		n := slices.IndexFunc(releases, func(r inventory.Releases) bool { return r.Name == row.Name })
		if n < 0 || len(row.Advisories) == 0 {
			continue
		}
		l := model.Library{Name: row.Name, Version: row.Version, Advisories: row.Advisories}
		for r := &releases[n]; !ended[r.Name] && len(r.Published) < maxTimes; {
			fix := agedFix(l, *r, policy)
			if fix.AgeReason == "" {
				break
			}
			if at := read(r.Name, fix.Target); at != "" {
				r.SetPublishTime(fix.Target, at)
			} else {
				ended[r.Name] = true
			}
		}
	}
}
