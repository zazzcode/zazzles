package enrich

import (
	"cmp"
	"math"
	"regexp"
	"slices"
	"strings"

	gocvss40 "github.com/zazzcode/zazzles/audit/internal/enrich/internal/cvss40"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

var cwePattern = regexp.MustCompile(`^CWE-[0-9]+$`)

func cwes(values []string) []string {
	var result []string
	for _, s := range values {
		if cwePattern.MatchString(s) {
			result = append(result, s)
		}
	}
	slices.Sort(result)
	return slices.Compact(result)
}

func cleanStrings(values []string) []string {
	var result []string
	for _, s := range values {
		if s = model.CleanText(s); s != "" {
			result = append(result, s)
		}
	}
	return result
}

func mechanism(text, field string) *model.Mechanism {
	text = model.CleanDescription(text)
	if text == "" {
		return nil
	}
	return &model.Mechanism{Text: text, SourceField: field}
}

func references(values []model.Reference) []model.Reference {
	var result []model.Reference
	for _, r := range values {
		if url := model.AdvisoryURL(r.URL); url != "" {
			result = append(result, model.Reference{URL: url, Type: model.CleanText(r.Type), Tags: cleanStrings(r.Tags)})
		}
	}
	return result
}

func appendSymbol(list []model.AffectedSymbol, name, field, provider string) []model.AffectedSymbol {
	if name != "" && model.CleanText(name) == name {
		return append(list, model.AffectedSymbol{Name: name, SourceField: field, Provider: model.CleanText(provider)})
	}
	return list
}

func sortedSymbols(list []model.AffectedSymbol) []model.AffectedSymbol {
	compare := func(a, b model.AffectedSymbol) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.SourceField, b.SourceField), cmp.Compare(a.Provider, b.Provider))
	}
	slices.SortFunc(list, compare)
	return slices.CompactFunc(list, func(a, b model.AffectedSymbol) bool { return compare(a, b) == 0 })
}

// baseScore scores the base metrics of the advisory's vector.
func baseScore(vector string) (float64, bool) {
	if !strings.HasPrefix(vector, "CVSS:4.0/") {
		return cvss3(vector)
	}
	if _, err := gocvss40.ParseVector(vector); err != nil {
		return 0, false
	}
	// The first eleven metrics are the required base metrics. Optional
	// threat and environmental metrics do not contribute to the base score.
	fields := strings.SplitN(vector, "/", 13)
	base, err := gocvss40.ParseVector(strings.Join(fields[:12], "/"))
	if err != nil {
		return 0, false
	}
	return base.Score(), true
}

// cvss3 calculates the base score for OSV's version 3.0 and 3.1 vectors.
func cvss3(vector string) (float64, bool) {
	version, vector, ok := strings.Cut(vector, "/")
	if !ok || version != "CVSS:3.1" && version != "CVSS:3.0" {
		return 0, false
	}
	metrics := map[string]string{}
	for field := range strings.SplitSeq(vector, "/") {
		key, value, ok := strings.Cut(field, ":")
		if !ok || metrics[key] != "" {
			return 0, false
		}
		metrics[key] = value
	}
	impact := map[string]float64{"N": 0, "L": .22, "H": .56}
	c, cOK := impact[metrics["C"]]
	i, iOK := impact[metrics["I"]]
	a, aOK := impact[metrics["A"]]
	av := map[string]float64{"N": .85, "A": .62, "L": .55, "P": .2}[metrics["AV"]]
	ac := map[string]float64{"L": .77, "H": .44}[metrics["AC"]]
	ui := map[string]float64{"N": .85, "R": .62}[metrics["UI"]]
	scope := metrics["S"]
	privileges := map[string]float64{"N": .85, "L": .62, "H": .27}
	if scope == "C" {
		privileges["L"], privileges["H"] = .68, .5
	}
	pr := privileges[metrics["PR"]]
	if !cOK || !iOK || !aOK || av == 0 || ac == 0 || ui == 0 || pr == 0 || scope != "C" && scope != "U" {
		return 0, false
	}
	iss := 1 - (1-c)*(1-i)*(1-a)
	subscore := 6.42 * iss
	if scope == "C" {
		subscore = 7.52*(iss-.029) - 3.25*math.Pow(iss-.02, 15)
	}
	if subscore <= 0 {
		return 0, true
	}
	score := subscore + 8.22*av*ac*pr*ui
	if scope == "C" {
		score *= 1.08
	}
	return math.Ceil(math.Round(min(score, 10)*100000)/10000) / 10, true
}
