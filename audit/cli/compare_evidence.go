package cli

import (
	"errors"

	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/evidence"
	"github.com/zazzcode/zazzles/audit/internal/report"
)

// formatEvidence prints the comparison evidence object (zazzles.audit.comparison-evidence/v1);
// formatHTML renders the same object as a standalone page.
const (
	formatEvidence = "evidence"
	formatHTML     = "html"
)

func evidenceFormat(format string) bool { return format == formatEvidence || format == formatHTML }

// evidenceRequest is one evidence or html invocation: the bundle directories, with an
// optional parent for a chain, the format and an optional lookup query.
type evidenceRequest struct {
	before, after, parent     string
	format, advisory, library string
}

// computed is one comparison the existing comparator computed.
type computed struct {
	pair   *compare.Pair
	delta  *compare.Delta
	result *compare.Result
}

// retrieve is the placeholder command that prints the request's JSON, named by an overflow
// note; it never holds a local path.
func (r evidenceRequest) retrieve() string {
	command := "audit compare --before BEFORE --after AFTER"
	if r.parent != "" {
		command += " --parent PARENT"
	}
	command += " --format evidence"
	switch {
	case r.advisory != "":
		command += " --advisory ID"
	case r.library != "":
		command += " --library NAME"
	}
	return command
}

// comparisonEvidence builds the comparison evidence of a pair, or of a chain's three
// comparisons, from the computed full comparison and each side's saved files, and encodes it
// within its cap as JSON or HTML; with an advisory or library query it encodes the tracking
// lookup instead, computed from the uncut document. It reads bundles the comparison already
// validated and writes nothing.
func comparisonEvidence(req evidenceRequest, full computed, steps ...computed) ([]byte, error) {
	before, err := comparisonSide(req.before)
	if err != nil {
		return nil, sideFailure("before", err)
	}
	after, err := comparisonSide(req.after)
	if err != nil {
		return nil, sideFailure("after", err)
	}
	var doc evidence.ComparisonEvidence
	if req.parent == "" {
		view, err := buildView(evidence.RolePair, full, before, after)
		if err != nil {
			return nil, err
		}
		doc = evidence.NewComparisonEvidence("pair", []evidence.ComparisonView{view}, before.Evidence, after.Evidence)
	} else {
		if doc, err = chainDocument(req, full, steps, before, after); err != nil {
			return nil, err
		}
	}
	if req.advisory != "" || req.library != "" {
		return trackingLookup(doc, req)
	}
	if req.format == formatHTML {
		return comparisonPage(report.ComparisonHTML(doc, req.retrieve()))
	}
	data, err := evidence.MarshalComparison(doc)
	if errors.Is(err, evidence.ErrComparisonLimit) {
		return nil, bundleFailure("comparison_evidence_limit", entry{"limit", evidence.ComparisonLimit})
	}
	return data, err
}

// chainSteps runs the comparator before → parent and parent → after, each on freshly loaded
// sides and without the objective.
func chainSteps(before, parent, after string) ([]computed, error) {
	var steps []computed
	for _, step := range [][2][2]string{{{"before", before}, {"parent", parent}}, {{"parent", parent}, {"after", after}}} {
		var sides [2]*compare.Side
		for i, s := range step {
			side, err := loadSide(s[1])
			if err != nil {
				return nil, sideFailure(s[0], err)
			}
			sides[i] = side
		}
		pair, delta, result, err := runCompareDelta(sides[0], sides[1], nil, nil)
		if err != nil {
			return nil, err
		}
		steps = append(steps, computed{pair, delta, result})
	}
	return steps, nil
}

// chainDocument puts the two computed steps beside the full stack. Each role is its own
// comparison; no count is added across them.
func chainDocument(req evidenceRequest, full computed, steps []computed, before, after evidence.ComparisonSide) (evidence.ComparisonEvidence, error) {
	parent, err := comparisonSide(req.parent)
	if err != nil {
		return evidence.ComparisonEvidence{}, sideFailure("parent", err)
	}
	var views []evidence.ComparisonView
	for _, step := range []struct {
		role     string
		c        computed
		from, to evidence.ComparisonSide
	}{
		{evidence.RoleParentStep, steps[0], before, parent},
		{evidence.RoleImmediate, steps[1], parent, after},
		{evidence.RoleFullStack, full, before, after},
	} {
		view, err := buildView(step.role, step.c, step.from, step.to)
		if err != nil {
			return evidence.ComparisonEvidence{}, err
		}
		views = append(views, view)
	}
	return evidence.NewComparisonEvidence("chain", views, before.Evidence, after.Evidence, parent.Evidence), nil
}

func buildView(role string, c computed, before, after evidence.ComparisonSide) (evidence.ComparisonView, error) {
	view, err := evidence.BuildComparison(evidence.ComparisonInput{Role: role, Pair: c.pair, Delta: c.delta, Result: c.result,
		Before: before, After: after})
	if err != nil {
		return view, bundleFailure("comparison_failed", entry{"message", err.Error()})
	}
	return view, nil
}

// comparisonPage maps a page over its cap to the evidence limit failure: exit 3, nothing
// printed.
func comparisonPage(data []byte, err error) ([]byte, error) {
	if errors.Is(err, report.ErrComparisonHTMLLimit) {
		return nil, bundleFailure("comparison_evidence_limit", entry{"limit", report.ComparisonHTMLLimit})
	}
	return data, err
}

// trackingLookup answers --advisory or --library from an uncut document, as JSON or as a page.
// No match in any comparison exits 2 and prints nothing.
func trackingLookup(doc evidence.ComparisonEvidence, req evidenceRequest) ([]byte, error) {
	advisory, library := req.advisory, req.library
	l, err := evidence.Lookup(doc, advisory, library)
	if err != nil {
		query := object{{"error", err.Error()}}
		if advisory != "" {
			query = append(query, entry{"advisory", truncateText(advisory, 80)})
		} else {
			query = append(query, entry{"library", truncateText(library, 80)})
		}
		messages := map[error]string{
			evidence.ErrUnknownAdvisory:    "no tracked advisory of this comparison has that ID or alias",
			evidence.ErrUnknownLibrary:     "no tracked library of this comparison has that name and ecosystem",
			evidence.ErrAliasesNotEnriched: "no tracked advisory matches, and a side lacks enrichment aliases: audit both states with advisory details",
		}
		return nil, &queryError{exit: exitUsage, object: append(query, entry{"message", messages[err]})}
	}
	if req.format == formatHTML {
		return comparisonPage(report.LookupHTML(l, req.retrieve()))
	}
	data, err := evidence.MarshalLookup(l)
	if errors.Is(err, evidence.ErrComparisonLimit) {
		return nil, bundleFailure("comparison_evidence_limit", entry{"limit", evidence.LookupLimit})
	}
	return data, err
}

// comparisonSide reads what the comparison evidence needs of one validated bundle: its
// findings, its saved remediation facts and its run evidence, rebuilt as audit query
// evidence rebuilds it. A bundle whose run evidence cannot be built keeps a nil Evidence, and
// the document names that limit.
func comparisonSide(dir string) (evidence.ComparisonSide, error) {
	q, err := openQuery(dir)
	if err != nil {
		return evidence.ComparisonSide{}, err
	}
	defer q.close()
	f, err := q.loadFindings()
	if err != nil {
		return evidence.ComparisonSide{}, err
	}
	side := evidence.ComparisonSide{Findings: f}
	companion, err := q.loadCompanion()
	if err != nil {
		return evidence.ComparisonSide{}, err
	}
	if companion != nil && companion.Candidates != nil {
		side.Candidates = companion.Candidates
	}
	if e, err := q.evidence(""); err == nil {
		side.Evidence = &e
	}
	return side, nil
}
