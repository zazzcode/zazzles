package planpage

import (
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// The credit of a forced version that can leave an old copy stays, with the condition and what to do. The decision points
// to the next audit.
func TestAForcedVersionThatCanLeaveACopy(t *testing.T) {
	const holds = "This holds only when no old copy is left after the install: the package manager can leave one and report success. " +
		"The check at the end of the commands, where there is one, lists every copy at a version that Audit does not know to be good. " +
		"Such a copy can also be a newer one that no advisory names. Remove the entry of a listed copy from the lockfile, " +
		"run the install again and repeat the check. A copy that is still there counts as open until the next audit."
	unsure := func(s *plan.Step) {
		s.Open = append(s.Open, plan.Open{About: "clears", Reason: plan.ReasonClearsUnconfirmed, Look: "rim in the lockfile"})
	}
	page := func(steps ...plan.Step) string { return plain(drawn(t, made(t, madeProject("west", steps...)))) }
	doubted := page(madeStep("spoke"), madeStep("rim", forced, unsure))
	has(t, "a forced version", doubted, "in Audit's own order. "+holds, "A new audit shows whether it is fixed.")
	lacks(t, "a forced version without a doubt", page(madeStep("spoke"), madeStep("rim", forced)), holds)
	lacks(t, "a normal update", page(madeStep("spoke", unsure), madeStep("rim", forced)), holds)
}
