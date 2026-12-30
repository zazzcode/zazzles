package report

import (
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

type runtimeCheck struct {
	Anchor, Project, Name, Current, Source, End, Target, Recommended, Record, Evidence string
	// Later says which line has enough support when the runtime stays.
	Later string
	// OnPage leaves the line to move to, because the plan page says it.
	OnPage bool
}

// runtimeState is what is known of the runtimes of the projects that the report plans itself, or of the
// others.
type runtimeState struct {
	Checks    []runtimeCheck
	Guidance  []string
	Badges    []runtimeBadge
	Attention []runtimeAttention
	Supported int
	Targets   []string
}

type runtimeBadge struct{ Scope, Status string }

// runtimeAttention is one lifecycle summary row that is not supported, with the environment and
// context that tell it apart from the project's other declarations.
type runtimeAttention struct {
	Project, Name, Where, Lines, Status string
	Reasons                             []runtimeReason
}

// runtimeReason is a lifecycle reason code with its plain wording; Text is the code itself when
// the code has no wording here.
type runtimeReason struct{ Text, Code string }

var runtimeReasonText = map[string]string{
	"no_declaration":               "no version declared",
	"detector_interpreter":         "the audit tool's own interpreter, not the application's",
	"floating":                     "a floating alias or tag that names no line",
	"floating_tag":                 "a floating alias or tag that names no line",
	"deployment_unobserved":        "no runtime image or measured deployment",
	"older_than_oldest_listed_eol": "older than every line on the schedule",
	"line_older_than_schedule":     "a line older than the saved schedule",
	"line_newer_than_schedule":     "a line newer than the saved schedule",
	"line_not_in_schedule":         "a line the saved schedule does not list",
	"line_not_released":            "a line not yet released",
	"line_prerelease":              "a prerelease line",
	"provisional_date":             "end date not final",
	"end_month_precision":          "end date known only to the month",
	"unparsable_version":           "a version Audit cannot read",
	"unsupported_syntax":           "a declaration Audit cannot read",
	"unsupported_implementation":   "an implementation other than the reference interpreter, such as PyPy",
	"missing_minimum":              "no minimum version",
	"unresolved":                   "a declaration Audit could not resolve",
	"variable_unresolved":          "a variable Audit could not resolve",
	"file_reference":               "a version kept in another file",
	"disabled":                     "platform check turned off",
	"platform_check_disabled":      "platform check turned off",
	"matrix_include_unsupported":   "matrix include entries not read",
	"marker_conflict":              "environment markers that disagree",
	"upstream_only":                "OpenJDK maintains the line; the end depends on the vendor, which Audit did not read",
	"upstream_retired":             "OpenJDK no longer updates the line",
	"upstream_unknown":             "no page of OpenJDK says whether it updates the line",
	"not_long_term":                "not a long-term line, and six months have passed since its release",
	"parent_not_read":              "a parent POM Audit could not read",
	"image_java_not_read":          "the Java of an image is not read yet",
	"dockerfile_incomplete":        "a Dockerfile Audit could not read completely",
	"declaration_oversized":        "a declaration too long to read",
	"no_maintained_line":           "no maintained line on the schedule",
}

func runtimeReasons(codes []string) []runtimeReason {
	var out []runtimeReason
	for _, code := range slices.Compact(slices.Sorted(slices.Values(codes))) {
		base, _, _ := strings.Cut(code, ":")
		text := runtimeReasonText[base]
		if text == "" {
			text = code
		}
		out = append(out, runtimeReason{text, code})
	}
	return out
}

func runtimeRank(status string) int {
	switch status {
	case "eol":
		return 0
	case "ending":
		return 1
	case "supported":
		return 3
	}
	return 2
}

func runtimeName(runtime string) string {
	switch runtime {
	case "node":
		return "Node.js"
	case "php":
		return "PHP"
	case "java":
		return "Java"
	case "python":
		return "Python"
	}
	return runtime
}

func runtimeEnvironment(env string) string {
	switch env {
	case "project":
		return "project declaration"
	case "lock":
		return "lockfile"
	case "platform":
		return "platform setting"
	case "local":
		return "local pin"
	case "ci":
		return "CI"
	case "build":
		return "build image"
	case "runtime":
		return "runtime image"
	case "audit_tool":
		return "audit tool"
	}
	if name, ok := strings.CutPrefix(env, "observed:"); ok {
		return "measured " + name
	}
	return env
}

func lineList(lines []model.RuntimeLine) string {
	var out []string
	for _, l := range lines {
		out = append(out, l.Line)
	}
	return strings.Join(out, ", ")
}

func runtimeStatus(status string) string {
	switch status {
	case "supported":
		return "Supported"
	case "ending":
		return "Support ending"
	case "eol":
		return "End of life"
	}
	return "Verification required"
}

func setting(v *bool) string {
	if v == nil {
		return "Unrecorded"
	}
	if *v {
		return "Enabled"
	}
	return "Disabled"
}

// Keep the plan baseline separate from measured environments. A declaration
// cannot establish that a production runtime is supported. onPage chooses the projects whose steps are on the
// plan page, or the others. A runtime of no project goes with the others while there are any.
func (p *resultsPage) runtimeChecks(f model.Findings, d *Digest, x resultIndex, onPage bool) runtimeState {
	s := runtimeState{}
	others := p.Others()
	if onPage && !p.OnPage {
		return s
	}
	skip := func(k projectKey) bool {
		if pr := x.projects[k]; pr != nil {
			return pr.OnPage != onPage
		}
		return others == onPage
	}
	baselines := map[projectKey]model.CandidateRuntimeSummary{}
	if f.CandidateReport != nil {
		for _, b := range f.CandidateReport.Runtimes {
			if k := (projectKey{b.Project, b.Ecosystem}); !skip(k) {
				baselines[k] = b
			}
		}
	}
	if d != nil && !d.Mismatch {
		for _, r := range d.Records {
			if r.Runtime == nil || r.Order == nil {
				continue
			}
			k := projectKey{r.Project.Dir, r.Project.Ecosystem}
			if skip(k) {
				continue
			}
			link, ok := x.steps[recordKey{k, r.ID}]
			if !ok {
				continue
			}
			move := r.Runtime
			c := runtimeCheck{Evidence: shortAnchor("d-", k.dir+"\x00"+r.ID), Anchor: link.Anchor, Project: link.Label, Record: r.ID, Name: move.Name, Current: move.Current, Target: move.Recommended}
			if b, ok := baselines[k]; ok && b.Runtime == move.Name {
				c.Source, c.End = b.CurrentSource, b.CurrentEOL
				delete(baselines, k)
			}
			s.addCheck(c, move.CurrentStatus)
		}
	}
	// A saved candidate plan can exist without supported installation evidence.
	for _, pr := range p.Projects {
		if b, ok := baselines[projectKey{pr.Dir, pr.Ecosystem}]; ok {
			c := runtimeCheck{Anchor: shortAnchor("baseline-", pr.Dir+"\x00"+pr.Ecosystem), Project: pr.Label, Name: b.Runtime, Current: b.Current, Source: b.CurrentSource, End: b.CurrentEOL, Recommended: b.Recommended, Record: "Runtime baseline", Evidence: "maintenance", OnPage: onPage}
			switch {
			case b.Stays:
				c.Recommended, c.Later = "", b.Later()
			case b.Evaluated != "":
				c.Target = b.Recommended
			}
			s.addCheck(c, b.CurrentStatus)
		}
	}
	observed := map[projectKey]bool{}
	if f.Runtimes != nil {
		labels := map[string]string{}
		for _, pr := range p.Projects {
			labels[pr.Dir] = pr.Label
		}
		counts := map[runtimeBadge]int{}
		var order []runtimeBadge
		for _, row := range f.Runtimes.Summary {
			if skip(projectKey{row.Project, row.Ecosystem}) {
				continue
			}
			project := labels[row.Project]
			if project == "" {
				project = projectLabel(row.Project)
			}
			name := runtimeName(row.Runtime)
			where := runtimeEnvironment(row.Environment)
			if row.Context != "" {
				where += " " + row.Context
			}
			key := runtimeBadge{project + " · " + name, row.Status}
			if counts[key] == 0 {
				order = append(order, key)
			}
			counts[key]++
			if row.Status != "supported" {
				s.Attention = append(s.Attention, runtimeAttention{Project: project, Name: name, Where: where,
					Lines: lineList(row.Lines), Status: row.Status, Reasons: runtimeReasons(append(slices.Clone(row.Reasons), row.Limits...))})
			} else {
				s.Supported++
			}
			if row.Environment == "runtime" {
				// A runtime image counts as a deployment, as lifecycle's deployment_unobserved does.
				observed[projectKey{row.Project, row.Ecosystem}] = true
			}
			if strings.HasPrefix(row.Environment, "observed:") {
				observed[projectKey{row.Project, row.Ecosystem}] = true
				if row.Status == "eol" && !onPage {
					s.Guidance = append(s.Guidance, project+" · "+name+" "+where+" — upgrade the measured runtime before dependent changes.")
				}
			}
			if row.Governing == "floor" && (row.Status == "eol" || row.Status == "ending") {
				s.Guidance = append(s.Guidance, project+" · "+name+" "+where+" — update the declared floor separately if measured versions already meet the target.")
			}
		}
		// One badge per project and runtime for each status, worst status first, with the number of
		// places checked; projects keep their first-seen order.
		var scopes []string
		statuses := map[string][]string{}
		for _, b := range order {
			if statuses[b.Scope] == nil {
				scopes = append(scopes, b.Scope)
			}
			statuses[b.Scope] = append(statuses[b.Scope], b.Status)
		}
		for _, scope := range scopes {
			list := statuses[scope]
			slices.SortStableFunc(list, func(a, b string) int { return runtimeRank(a) - runtimeRank(b) })
			for _, status := range list {
				n := counts[runtimeBadge{scope, status}]
				s.Badges = append(s.Badges, runtimeBadge{scope + " · " + pluralize(n, "place checked", "places checked"), status})
			}
		}
	}
	if len(s.Badges) == 0 {
		return s
	}
	if len(observed) == 0 {
		s.Badges = append(s.Badges, runtimeBadge{"Deployed version", "unknown"})
		return s
	}
	for _, pr := range p.Projects {
		if pr.OnPage == onPage && !observed[projectKey{pr.Dir, pr.Ecosystem}] && runtimeRecorded(f, pr.Ecosystem) {
			s.Badges = append(s.Badges, runtimeBadge{pr.Label + " · deployed version", "unknown"})
		}
	}
	return s
}

func (s *runtimeState) addCheck(c runtimeCheck, status string) {
	switch c.Name {
	case "php":
		c.Name = "PHP"
		if c.Source == "require" {
			c.Source = "composer.json · require.php"
		}
	case "python":
		c.Name = "Python"
	case "node":
		c.Name = "Node.js"
		if c.Source == "engines" {
			c.Source = "package.json · engines.node"
		}
	}
	if strings.HasPrefix(c.Source, "ancestor-") {
		c.Source = "Inherited · " + c.Source
	}
	s.Checks = append(s.Checks, c)
	badge := runtimeBadge{"Declared " + c.Name + " " + c.Current, status}
	if c.Current == "" {
		badge = runtimeBadge{c.Name + " version", "unknown"}
	}
	if !slices.Contains(s.Badges, badge) {
		s.Badges = append(s.Badges, badge)
	}
	target := c.Name + " " + c.Target
	if c.Target != "" && !slices.Contains(s.Targets, target) {
		s.Targets = append(s.Targets, target)
	}
}
