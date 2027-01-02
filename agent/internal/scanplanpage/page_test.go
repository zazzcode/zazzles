package scanplanpage_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
	"github.com/zazzcode/zazzles/agent/internal/scanplan"
	"github.com/zazzcode/zazzles/agent/internal/scanplanpage"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

func sampleFindingsPath(t *testing.T, app string) string {
	t.Helper()
	return filepath.Join("..", "..", "..", "docs", "samples", app, "findings.json")
}

func buildSamplePlan(t *testing.T, app string) (scanplan.Plan, []byte) {
	t.Helper()
	src, err := codescan.LoadPlanSource(sampleFindingsPath(t, app))
	if err != nil {
		t.Fatalf("LoadPlanSource(%s): %v", app, err)
	}
	plan, err := scanplan.Build(src, app)
	if err != nil {
		t.Fatalf("Build(%s): %v", app, err)
	}
	data, err := scanplan.MarshalPlan(plan)
	if err != nil {
		t.Fatalf("MarshalPlan(%s): %v", app, err)
	}
	return plan, data
}

func renderHTML(t *testing.T, plan scanplan.Plan, planBytes []byte, phases *scanplan.Phases, work *scanplan.Work) string {
	t.Helper()
	var buf bytes.Buffer
	if err := scanplanpage.Write(&buf, plan, planBytes, phases, work, scanplanpage.Options{PlansFolder: ".zazzles/plans/scan"}); err != nil {
		t.Fatalf("Write: %v", err)
	}
	return buf.String()
}

func TestScanPlanPageIsTheSame(t *testing.T) {
	plan, planBytes := buildSamplePlan(t, "juice-shop")
	phases := &scanplan.Phases{
		Schema:      scanplan.PhasesSchema,
		Application: plan.Application,
		PlanSHA256:  scanplan.SHA256(planBytes),
		Phases:      []scanplan.PhaseGroup{{Phase: 1, Items: []string{plan.Items[0].ID}}},
	}
	work := &scanplan.Work{
		Schema:     scanplan.WorkSchema,
		PlanSHA256: scanplan.SHA256(planBytes),
		ReadAt:     "2027-01-04T12:00:00Z",
		Items: []scanplan.WorkItem{
			{
				Item:     plan.Items[0].ID,
				SpecFile: ".zazzles/specs/item-1.md",
				Spec: remediationplan.Request{
					Unit:  "spec",
					State: "open",
					URL:   "https://git.example/app/pull/1",
					Tests: "not_run",
				},
				Fixes:     []remediationplan.Request{},
				Answers:   []scanplan.FindingAnswer{},
				Decisions: []scanplan.Decision{},
			},
		},
		Scans: []scanplan.ScanRecord{},
	}
	first := renderHTML(t, plan, planBytes, phases, work)
	second := renderHTML(t, plan, planBytes, phases, work)
	if first != second {
		t.Fatal("same three inputs produced different HTML bytes")
	}
}

func TestScanPlanFromARealScan(t *testing.T) {
	target := t.TempDir()
	res, err := scanplan.Make(scanplan.MakeOptions{
		FindingsPath: sampleFindingsPath(t, "juice-shop"),
		TargetDir:    target,
		Name:         "juice-shop",
	})
	if err != nil {
		t.Fatalf("Make: %v", err)
	}
	drawn, err := scanplanpage.DrawFromDir(target, "")
	if err != nil {
		t.Fatalf("DrawFromDir: %v", err)
	}
	if drawn.PlanSHA256 != res.PlanSHA256 {
		t.Fatalf("drawn plan sha %s != make sha %s", drawn.PlanSHA256, res.PlanSHA256)
	}
	raw, err := os.ReadFile(drawn.Path)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", drawn.Path, err)
	}
	html := string(raw)
	if strings.Contains(html, "draft of the page") || strings.Contains(html, "zazzles.scan.plan-phases/draft-1") {
		t.Fatal("rendered HTML contains mockup draft markers")
	}
	if !strings.Contains(html, "zazzles.scan.plan-phases/v1") {
		t.Fatal("rendered HTML missing v1 phases schema")
	}
	if !strings.Contains(html, res.PlanSHA256) {
		t.Fatalf("rendered HTML missing plan SHA-256 %s", res.PlanSHA256)
	}
	if !strings.Contains(html, "Initialize plan") {
		t.Fatal("rendered HTML missing Initialize plan button")
	}
	if !strings.Contains(html, "Backend: 183 HTTP routes") {
		t.Fatal("rendered HTML missing real juice-shop Backend count heading")
	}
	if !strings.Contains(html, "Frontend: 10 browser components and 4 browser events") {
		t.Fatal("rendered HTML missing real juice-shop Frontend count heading")
	}
}

func TestScanPlanPageCounts(t *testing.T) {
	samples := []string{
		"ThreatByte",
		"capital",
		"juice-shop",
		"nodejs-goof",
		"oss-oopssec-store",
		"python-insecure-app",
		"vuln-nextjs",
		"vuln-symfony",
		"vulnapp-python",
		"vulnerable-flask-app",
		"vulnerable-typescript-app",
	}
	reCount := regexp.MustCompile(`<div class="count"><b>(\d+)</b>`)
	for _, app := range samples {
		t.Run(app, func(t *testing.T) {
			plan, planBytes := buildSamplePlan(t, app)
			html := renderHTML(t, plan, planBytes, nil, nil)
			matches := reCount.FindAllStringSubmatch(html, -1)
			if len(matches) != len(plan.Parts)*4 {
				t.Fatalf("got %d count boxes, want %d (4 per part)", len(matches), len(plan.Parts)*4)
			}
			for pi, p := range plan.Parts {
				var wantConf, wantPoor, wantRev, wantNone int
				for _, ep := range plan.EntryPoints {
					if ep.Part != p.ID {
						continue
					}
					switch ep.Worst {
					case scanplan.WorstConfirmed:
						wantConf++
					case scanplan.WorstPoorPractice:
						wantPoor++
					case scanplan.WorstReview:
						wantRev++
					default:
						wantNone++
					}
				}
				base := pi * 4
				got := []string{matches[base][1], matches[base+1][1], matches[base+2][1], matches[base+3][1]}
				want := []string{
					fmt.Sprintf("%d", wantConf),
					fmt.Sprintf("%d", wantPoor),
					fmt.Sprintf("%d", wantRev),
					fmt.Sprintf("%d", wantNone),
				}
				for k := 0; k < 4; k++ {
					if got[k] != want[k] {
						t.Errorf("part %s bucket %d: got %s, want %s", p.Name, k, got[k], want[k])
					}
				}
			}
		})
	}
}

func TestHeadingsNameWhatIsThere(t *testing.T) {
	t.Run("HTTP routes alone", func(t *testing.T) {
		plan, planBytes := buildSamplePlan(t, "nodejs-goof")
		html := renderHTML(t, plan, planBytes, nil, nil)
		if !strings.Contains(html, "HTTP routes") {
			t.Fatal("expected HTTP routes in heading")
		}
		if strings.Contains(html, "browser components with a confirmed finding") || strings.Contains(html, "GraphQL resolvers with a confirmed finding") {
			t.Fatal("HTTP-only app named nonexistent entry point kinds in count cards")
		}
	})

	t.Run("two kinds in one part (browser components and browser events)", func(t *testing.T) {
		plan, planBytes := buildSamplePlan(t, "juice-shop")
		html := renderHTML(t, plan, planBytes, nil, nil)
		if !strings.Contains(html, "Frontend: 10 browser components and 4 browser events") {
			t.Fatal("expected both browser kinds named in Frontend heading")
		}
	})

	t.Run("GraphQL resolvers", func(t *testing.T) {
		plan := scanplan.Plan{
			Schema:      scanplan.PlanSchema,
			Algorithm:   scanplan.PlanAlgorithm,
			Application: "dvga",
			Scan:        scanplan.ScanInfo{FindingsSHA256: strings.Repeat("a", 64), PartsRecorded: true},
			Parts:       []scanplan.PlanPart{{ID: ".", Folder: ".", Side: scanplan.SideServer, Name: "Backend"}},
			EntryPoints: []scanplan.PlanEntryPoint{
				{Name: "Mutation.createPaste", Kind: "graphql", Part: ".", Worst: scanplan.WorstConfirmed, Items: []string{"entry:.:Mutation.createPaste"}},
				{Name: "Query.pastes", Kind: "graphql", Part: ".", Worst: scanplan.WorstNone, Items: []string{}},
			},
			Items: []scanplan.PlanItem{
				{
					ID:             "entry:.:Mutation.createPaste",
					Number:         1,
					Kind:           scanplan.KindEntry,
					Part:           ".",
					Name:           "Mutation.createPaste",
					SuggestedPhase: 2,
					Rework:         scanplan.ReworkNoneExpected,
					Findings: []scanplan.PlanFinding{
						{
							ID:          "F-1",
							ScanIDs:     []string{"s-1"},
							Type:        "sqli",
							Status:      "vulnerable",
							Strategy:    "parameterize-the-query",
							File:        "core/views.py",
							Line:        42,
							Function:    "mutate",
							CodeSHA256:  strings.Repeat("b", 64),
							EntryPoints: []scanplan.FindingEntryPoint{{Name: "Mutation.createPaste", Status: "vulnerable"}},
						},
					},
					AlsoFor:      []string{},
					Covers:       []string{},
					StandsOn:     []string{},
					SameFunction: []string{},
				},
			},
			Files: []scanplan.PlanFile{{Path: "core/views.py"}},
		}
		planBytes, err := scanplan.MarshalPlan(plan)
		if err != nil {
			t.Fatal(err)
		}
		html := renderHTML(t, plan, planBytes, nil, nil)
		if !strings.Contains(html, "Backend: 2 GraphQL resolvers") {
			t.Fatalf("expected GraphQL resolvers heading, got:\n%s", html[:min(len(html), 1200)])
		}
		if !strings.Contains(html, "GraphQL resolver with a confirmed finding") {
			t.Fatal("expected singular GraphQL resolver bucket label")
		}
		if strings.Contains(html, "HTTP route with a confirmed finding") {
			t.Fatal("GraphQL app wrongly labeled count box as HTTP route")
		}
	})
}

func TestScanPlanPageHostileText(t *testing.T) {
	hostile := `</script><img src=x onerror=alert(1)>` + "\u202e" + `javascript:alert(2)`
	plan := scanplan.Plan{
		Schema:      scanplan.PlanSchema,
		Algorithm:   scanplan.PlanAlgorithm,
		Application: hostile,
		Scan:        scanplan.ScanInfo{FindingsSHA256: strings.Repeat("a", 64), PartsRecorded: true},
		Parts:       []scanplan.PlanPart{{ID: ".", Folder: ".", Side: scanplan.SideServer, Name: "Backend " + hostile}},
		EntryPoints: []scanplan.PlanEntryPoint{
			{Name: "GET /" + hostile, Kind: "http", Part: ".", Worst: scanplan.WorstConfirmed, Items: []string{"entry:.:GET /" + hostile}},
		},
		Items: []scanplan.PlanItem{
			{
				ID:             "entry:.:GET /" + hostile,
				Number:         1,
				Kind:           scanplan.KindEntry,
				Part:           ".",
				Name:           "GET /" + hostile,
				SuggestedPhase: 2,
				Rework:         scanplan.ReworkNotKnown,
				Findings: []scanplan.PlanFinding{
					{
						ID:          "F-1",
						ScanIDs:     []string{"s-1"},
						Type:        hostile,
						Status:      "vulnerable",
						Strategy:    "validate-input",
						File:        "app/" + hostile + ".js",
						Line:        10,
						Function:    hostile,
						CodeSHA256:  strings.Repeat("c", 64),
						EntryPoints: []scanplan.FindingEntryPoint{{Name: "GET /" + hostile, Status: "vulnerable"}},
					},
				},
				AlsoFor:      []string{},
				Covers:       []string{},
				StandsOn:     []string{},
				SameFunction: []string{},
			},
		},
		Files: []scanplan.PlanFile{{Path: "app/" + hostile + ".js"}},
	}
	planBytes, err := scanplan.MarshalPlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	html := renderHTML(t, plan, planBytes, nil, nil)
	if strings.Contains(html, "<img src=x onerror=alert(1)>") {
		t.Fatal("unescaped hostile HTML tag found in output")
	}
	if strings.ContainsRune(html, '\u202e') {
		t.Fatal("bidi override rune U+202E was not stripped")
	}
	if strings.Count(html, "</script>") != 2 {
		t.Fatalf("expected exactly 2 </script> tags (data JSON + page script), got %d", strings.Count(html, "</script>"))
	}
	// Verify embedded JSON data remains strictly parseable.
	dataStart := strings.Index(html, `<script type="application/json" id="scan-plan-data">`)
	dataEnd := strings.Index(html[dataStart:], `</script>`)
	jsonPayload := html[dataStart+len(`<script type="application/json" id="scan-plan-data">`) : dataStart+dataEnd]
	var decoded map[string]any
	if err := json.Unmarshal([]byte(jsonPayload), &decoded); err != nil {
		t.Fatalf("embedded JSON payload corrupted by hostile text: %v", err)
	}

	// Wrong PR address (javascript: URL) must be refused with zero bytes written.
	badWork := &scanplan.Work{
		Schema:     scanplan.WorkSchema,
		PlanSHA256: scanplan.SHA256(planBytes),
		ReadAt:     "2027-01-04T12:00:00Z",
		Items: []scanplan.WorkItem{
			{
				Item:     plan.Items[0].ID,
				SpecFile: ".zazzles/specs/bad.md",
				Spec: remediationplan.Request{
					Unit:  "spec",
					State: "open",
					URL:   "javascript:alert(1)",
					Tests: "not_run",
				},
				Fixes:     []remediationplan.Request{},
				Answers:   []scanplan.FindingAnswer{},
				Decisions: []scanplan.Decision{},
			},
		},
		Scans: []scanplan.ScanRecord{},
	}
	var out bytes.Buffer
	if err := scanplanpage.Write(&out, plan, planBytes, nil, badWork, scanplanpage.Options{PlansFolder: ".zazzles/plans/scan"}); err == nil {
		t.Fatal("expected Write to refuse work with javascript: URL")
	}
	if out.Len() != 0 {
		t.Fatalf("refused Write wrote %d bytes, want 0", out.Len())
	}
}

func TestScanPlanPageLoadsNothing(t *testing.T) {
	plan, planBytes := buildSamplePlan(t, "juice-shop")
	html := renderHTML(t, plan, planBytes, nil, nil)

	cspRe := regexp.MustCompile(`<meta http-equiv="Content-Security-Policy" content="([^"]+)">`)
	m := cspRe.FindStringSubmatch(html)
	if len(m) != 2 {
		t.Fatal("missing Content-Security-Policy meta tag")
	}
	csp := m[1]
	if !strings.Contains(csp, "default-src 'none'") {
		t.Fatalf("CSP missing default-src 'none': %s", csp)
	}
	if strings.Contains(csp, "script-src 'unsafe-inline'") {
		t.Fatalf("CSP must not allow unsafe-inline script: %s", csp)
	}
	hashRe := regexp.MustCompile(`script-src 'sha256-([^']+)'`)
	hm := hashRe.FindStringSubmatch(csp)
	if len(hm) != 2 {
		t.Fatalf("CSP missing script-src sha256 hash: %s", csp)
	}

	// Extract executable script body (last <script>...</script> tag).
	scriptOpen := strings.LastIndex(html, "<script>")
	scriptClose := strings.LastIndex(html, "</script>")
	if scriptOpen < 0 || scriptClose <= scriptOpen {
		t.Fatal("missing executable <script> tag")
	}
	scriptBody := html[scriptOpen+len("<script>") : scriptClose]
	sum := sha256.Sum256([]byte(scriptBody))
	wantHash := base64.StdEncoding.EncodeToString(sum[:])
	if hm[1] != wantHash {
		t.Fatalf("CSP script hash %q does not match actual script hash %q", hm[1], wantHash)
	}
	if strings.Contains(scriptBody, "innerHTML") {
		t.Fatal("embedded script must not use innerHTML")
	}
	if strings.Contains(scriptBody, "fetch(") || strings.Contains(scriptBody, "XMLHttpRequest") || strings.Contains(scriptBody, "http://") || strings.Contains(scriptBody, "https://") {
		t.Fatal("embedded script must not make network calls or reference external URLs")
	}
	if strings.Contains(html, "href=\"http") || strings.Contains(html, "src=\"http") {
		t.Fatal("page loads an external network resource")
	}
}

func TestScanPlanPageBehavior(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("node is not installed, and CI must run this test")
		}
		t.Skip("node is not installed")
	}
	plan, planBytes := buildSamplePlan(t, "juice-shop")
	dir := t.TempDir()
	pagePath, err := scanplanpage.WriteFile(dir, plan, planBytes, nil, nil, scanplanpage.Options{PlansFolder: ".zazzles/plans/scan"})
	if err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	out, err := exec.Command(node, filepath.Join("testdata", "choose_test.js"), pagePath).CombinedOutput()
	if err != nil {
		t.Fatalf("choose_test.js failed: %v\n%s", err, out)
	}
	phases, err := scanplan.DecodePhases(out)
	if err != nil {
		t.Fatalf("saved phases from page failed DecodePhases: %v\n%s", err, out)
	}
	if errs := scanplan.CheckPhases(plan, planBytes, phases); len(errs) > 0 {
		t.Fatalf("saved phases from page failed CheckPhases: %v", errs)
	}
}
