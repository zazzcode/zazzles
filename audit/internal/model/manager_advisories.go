package model

import (
	"fmt"
	"strconv"
	"strings"
)

const managerAdvisories = "package manager's own packages: "

// ManagerAdvisoriesLimit is the limit that records n advisories in the package manager's own
// packages, which Audit does not attribute to the project.
func ManagerAdvisoriesLimit(n int) string {
	return fmt.Sprintf("%s%d advisories, not attributed to the project", managerAdvisories, n)
}

// ManagerAdvisories adds the counts of every ManagerAdvisoriesLimit in limits. A bundle holds
// them only there.
func ManagerAdvisories(limits []string) int {
	total := 0
	for _, limit := range limits {
		if _, rest, found := strings.Cut(limit, managerAdvisories); found {
			digits, _, _ := strings.Cut(rest, " ")
			if n, err := strconv.Atoi(digits); err == nil && n > 0 {
				total += n
			}
		}
	}
	return total
}
