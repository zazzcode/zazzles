package report

// The first screen of report.html (verdict, run conditions, the actions table and Left open) must
// not carry detail that belongs further down: no advisory list, no full set of locations on a
// row. The check is the byte offset at which the Left open section ends. It has no outside
// limit (the report is a local file), so it scales with what the first screen shows: a fixed
// allowance for the page head, the verdict and the run conditions of one project, plus an
// allowance for each further project, and one for each action row and each Left open line,
// each with its collapsed detail row.
//
// Set from the report as rendered by this code (rows, lines, offset where Left open ends, the
// budget, and how far the offset is under it):
//
//	NodeGoat, live bundle        32 rows, 10 lines  57,643  69,800  21%
//	NodeGoat, saved bundle       32 rows, 10 lines  53,316  69,800  31%
//	vuln-nextjs, live bundle      8 rows,  1 line   17,691  23,600  33%
//	vuln-nextjs, saved bundle     7 rows,  1 line   16,286  22,200  36%
//	vulnerable-node, live bundle  6 rows,  0 lines  14,922  19,400  30%
//	large graph (30 deps)        31 rows,  0 lines  38,321  54,400  42%
//	two-controller fixture        4 rows,  2 lines  13,670  19,400  42%
//	runtime/multi (3 projects)    0 rows,  0 lines  13,086  13,800   5%
//
// Measured costs: the page head is 6.2 KB and the verdict with the run conditions 2 to 2.5 KB,
// so the first row starts near 9 KB. An action row costs 650 to 1,400 bytes (cells about 300, the
// rest its tbody and Detail row), 1,200 on average on NodeGoat, with a few rows of 3 KB to 7 KB
// that list up to 30 cleared copies. A Left open line costs 450 to 3,700 bytes, about 1,000 on
// average on NodeGoat, 30 copy lines at most. The allowances sit above the averages and keep at
// least 20% of the budget free on every bundle; a row that grew by 400 bytes would already be
// over the budget on NodeGoat.
//
// Each project beyond the first adds its own run conditions entry, release age line, workspace
// member rows and, with lifecycle rows and no runtime baseline, a lifecycle condition: 1,079
// bytes per project on the three-project runtime/multi fixture, which has no action row. The
// per-project allowance is the per-line allowance, so a project is held to the size of one
// Left open line; a single-project budget is unchanged.
const (
	FirstScreenFixed      = 11_000
	FirstScreenPerRow     = 1_400
	FirstScreenPerLine    = 1_400
	FirstScreenPerProject = FirstScreenPerLine
)

// FirstScreenBudget is the byte offset at which the end of the Left open section may lie in
// report.html for a first screen with actionRows rows in its actions tables, leftOpenLines
// lines in its Left open table, collapsed rows included, and the given number of projects in
// its run conditions (at least one counted).
func FirstScreenBudget(actionRows, leftOpenLines, projects int) int {
	return FirstScreenFixed + FirstScreenPerProject*max(projects-1, 0) + FirstScreenPerRow*actionRows +
		FirstScreenPerLine*leftOpenLines
}
