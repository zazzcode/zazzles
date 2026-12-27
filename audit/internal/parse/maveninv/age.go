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

// agedFix is publishedFix among the releases that are not too young. While the answer rests on a release that is
// too young, that release is taken out and the question is asked again. So a release that is too young neither
// is the target nor changes it. It is kept beside the answer when it resolves an advisory that none kept
// before it resolves. The test is the one by which the answer rests on a release, so the first one taken out is always kept. A release whose age is not known stays in, and an answer that rests on one says so; ask names it.
func agedFix(l model.Library, r inventory.Releases, policy facts.ReleaseAgePolicy) (fix model.Fix, ask string) {
	left := slices.Clone(r.Versions)
	var passed model.Fix
	for {
		fix, rests := publishedFix(l, left)
		young := slices.IndexFunc(rests, func(v string) bool { state, _, _ := ageOf(r, v, policy); return state == "ineligible" })
		if young < 0 {
			fix.TooNew = passed.TooNew
			for _, v := range rests {
				if _, reason, _ := ageOf(r, v, policy); reason != "" {
					fix.AgeReason = reason
					return fix, v
				}
			}
			return fix, ""
		}
		version := rests[young]
		_, _, published := ageOf(r, version, policy)
		t := model.TooNew{Target: version, Change: model.MavenVersions.Change(l.Version, version), Published: published,
			InstallableAt: facts.InstallableAt(published, policy.Minutes), Clears: []string{}}
		more := false
		for _, a := range l.Advisories {
			if id := a.IDs[0]; resolves(l.Version, a, version) && !slices.Contains(t.Clears, id) {
				t.Clears = append(t.Clears, id)
				more = more || !passed.YoungClears(id)
			}
		}
		if more {
			passed.TooNew = append(passed.TooNew, t)
		}
		left = slices.DeleteFunc(left, func(v string) bool { return v == version })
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

// AgeState is what the saved times say about the age of a release: "eligible", "ineligible" or "unknown".
func AgeState(r inventory.Releases, version string, policy facts.ReleaseAgePolicy) string {
	state, _, _ := ageOf(r, version, policy)
	return state
}

// ReadTimes fills in the publish times that the fix targets need: those that agedFix asks for, so that it
// gives the same answer from the saved times. read gives "" for a time that is not known, which ends the questions about that package.
func ReadTimes(raw []byte, releases []inventory.Releases, policy facts.ReleaseAgePolicy, read func(name, version string) string) {
	rows, _ := osvscanner.ReadMaven(raw) // An error leaves no rows, and Libraries reports it.
	ended := map[string]bool{}
	for _, row := range rows {
		n := slices.IndexFunc(releases, func(r inventory.Releases) bool { return r.Name == row.Name })
		if n < 0 {
			continue
		}
		l := model.Library{Name: row.Name, Version: row.Version, Advisories: row.Advisories}
		for r := &releases[n]; !ended[r.Name] && len(r.Published) < maxTimes; {
			_, version := agedFix(l, *r, policy)
			if version == "" {
				break
			}
			if at := read(r.Name, version); at != "" {
				r.SetPublishTime(version, at)
			} else {
				ended[r.Name] = true
			}
		}
	}
}
