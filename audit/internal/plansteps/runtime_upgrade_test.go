package plansteps

import (
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// Without a known version Audit judges the releases on a line and plans no upgrade. A step that needs
// that line says that today's version is not known, whether the plan saves the prerequisite or not.
func TestAStepOnALineWithoutAKnownVersion(t *testing.T) {
	for name, base := range map[string]*facts.RuntimeBaseline{
		"evaluated on the line": {Runtime: "engine", CurrentStatus: "unknown", Evaluated: "17.x", Recommended: "17.x", RecommendedReason: "enough_support"},
		"projected on the line": {Runtime: "engine", CurrentStatus: "unknown", Recommended: "17.x", Projections: []facts.RuntimeProjection{{Line: "17"}}},
	} {
		p := &project{}
		a := refresh("x", "1.0.0@x", "1.2.0", "r")
		a.PrerequisiteReason = "current_runtime_unknown"
		p.do(a)
		p.set(digest.ClassRefresh, member("x", "1.2.0", "1.0.0@x"))
		s := p.source()
		s.Candidates.Runtime = base
		plan := planned(t, s)
		step := stepOf(t, plan, "pkg:app:x")
		if step.Runtime.State != remediationplan.RuntimeNotVerified || !says(step, "runtime", remediationplan.ReasonRuntimeNotStated) {
			t.Errorf("%s: %+v, open %+v", name, step.Runtime, step.Open)
		}
		if len(plan.Runtimes) != 0 {
			t.Errorf("%s: planned %+v", name, plan.Runtimes)
		}
	}
}

// When no line has longer support there is no suggested line. Today's own line then shows its form.
func TestSupportWithoutASuggestedLine(t *testing.T) {
	p := &project{}
	p.add(row("x", digest.ClassBump, "1.0.1", "patch"))
	s := p.source()
	s.Candidates.Runtime = &facts.RuntimeBaseline{Runtime: "python", Current: "3.15.2", CurrentStatus: "ending", CurrentEOL: "2027-03", Evaluated: "3.15.2"}
	b := shown{Source: s}
	same(t, "judged on", *b.judgedOn(), remediationplan.JudgedOn{Name: "python", Line: known("3.15.x"), IsToday: "yes"})
	got := b.support()[0]
	same(t, "today", got.Today, &remediationplan.SupportLine{Line: "3.15.x", Status: "ending", End: known("2027-03")})
	same(t, "suggested", got.Suggested, (*remediationplan.SupportLine)(nil))
}
