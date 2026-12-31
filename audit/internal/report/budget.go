package report

// The first screen of report.html (the overview, the saved verdict and the run conditions) must not
// carry detail that belongs further down: no list of advisories, packages or copies. The check is
// the byte offset at which the run conditions end. It has no outside limit (the report is a local
// file): a fixed allowance for the page head, the overview and the run conditions of one project,
// plus one for each further project.
const (
	FirstScreenFixed      = 8_000
	FirstScreenPerProject = 1_400
)

// FirstScreenBudget is the byte offset at which the run conditions may end in report.html, for the
// given number of projects (at least one counted).
func FirstScreenBudget(projects int) int {
	return FirstScreenFixed + FirstScreenPerProject*max(projects-1, 0)
}
