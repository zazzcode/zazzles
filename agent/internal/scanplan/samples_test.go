package scanplan_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
	"github.com/zazzcode/zazzles/agent/internal/scanplan"
	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

var publishedSamples = []string{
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

func sampleFindingsPath(t *testing.T, name string) string {
	t.Helper()
	return filepath.Join("..", "..", "..", "docs", "samples", name, "findings.json")
}

func TestEachFindingHasOneItem(t *testing.T) {
	for _, app := range publishedSamples {
		t.Run(app, func(t *testing.T) {
			path := sampleFindingsPath(t, app)
			src, err := codescan.LoadPlanSource(path)
			if err != nil {
				t.Fatalf("LoadPlanSource(%s): %v", app, err)
			}
			plan, err := scanplan.Build(src, app)
			if err != nil {
				t.Fatalf("Build(%s): %v", app, err)
			}

			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var doc struct {
				Findings []struct {
					ID         string `json:"id"`
					RecordType string `json:"record_type"`
					Status     string `json:"status"`
				} `json:"findings"`
			}
			if err := json.Unmarshal(raw, &doc); err != nil {
				t.Fatal(err)
			}
			wantOpen := map[string]string{}
			for _, f := range doc.Findings {
				o := scanmeaning.OutcomeOf(f.RecordType, f.Status)
				if o == scanmeaning.OutcomeConfirmed ||
					o == scanmeaning.OutcomeExposed ||
					o == scanmeaning.OutcomePoorPractice ||
					o == scanmeaning.OutcomeReview {
					wantOpen[f.ID] = f.Status
				}
			}

			// Record each scan ID's home from newHomeIndex (via src.Homes).
			type homeInfo struct {
				kind  string
				entry string
				worst scanmeaning.Outcome
			}
			homeByScanID := map[string]homeInfo{}
			entriesByID := map[string]codescan.PlanEntry{}
			for _, e := range src.Entries {
				entriesByID[e.ID] = e
			}
			for _, h := range src.Homes {
				for _, p := range h.Problems {
					for _, sid := range p.ScanIDs {
						homeByScanID[sid] = homeInfo{kind: h.Kind, entry: entriesByID[h.EntryID].Name, worst: p.Worst}
					}
				}
			}

			seenScanID := map[string]string{}
			seenItemID := map[string]bool{}
			for _, it := range plan.Items {
				if seenItemID[it.ID] {
					t.Errorf("duplicate item id %q", it.ID)
				}
				seenItemID[it.ID] = true
				if it.Kind == scanplan.KindProtection {
					if len(it.Findings) != 0 {
						t.Errorf("protection item %q has %d findings, want 0", it.ID, len(it.Findings))
					}
					continue
				}
				if len(it.Findings) == 0 {
					t.Errorf("non-protection item %q has 0 findings", it.ID)
				}
				for _, pf := range it.Findings {
					for _, sid := range pf.ScanIDs {
						if prev, dup := seenScanID[sid]; dup {
							t.Errorf("scan finding %q appears in both %q and %q", sid, prev, it.ID)
						}
						seenScanID[sid] = it.ID

						// Verify item matches newHomeIndex home, allowing only D-2 Poor practice move.
						hi, ok := homeByScanID[sid]
						if !ok {
							t.Errorf("scan finding %q missing from src.Homes", sid)
							continue
						}
						switch hi.kind {
						case scanmeaning.HomeSetting:
							if it.Kind != scanplan.KindSetting {
								t.Errorf("setting finding %q ended up in %s item %q", sid, it.Kind, it.ID)
							}
						case scanmeaning.HomeCard:
							if it.Kind != scanplan.KindFunction || !it.Shared {
								t.Errorf("card finding %q ended up in non-shared %s item %q", sid, it.Kind, it.ID)
							}
						case scanmeaning.HomeRoute:
							if it.Kind != scanplan.KindEntry && it.Kind != scanplan.KindFunction {
								t.Errorf("route finding %q ended up in %s item %q", sid, it.Kind, it.ID)
							}
							if it.Kind == scanplan.KindEntry && it.Name != hi.entry {
								// Only valid via D-2 Poor practice move into a confirmed entry with also_for.
								if hi.worst != scanmeaning.OutcomePoorPractice {
									t.Errorf("non-poor-practice route finding %q moved from %q to %q", sid, hi.entry, it.ID)
								}
							}
						}
					}
				}
			}

			for sid := range wantOpen {
				if _, ok := seenScanID[sid]; !ok {
					t.Errorf("open scan finding %q (%s) missing from plan", sid, wantOpen[sid])
				}
			}
			for sid, itemID := range seenScanID {
				if _, ok := wantOpen[sid]; !ok {
					t.Errorf("non-open scan finding %q leaked into plan item %q", sid, itemID)
				}
			}
		})
	}
}

func TestItemCountsOfTheSamples(t *testing.T) {
	var (
		phaseCounts   [5]int
		reworkRepair  = map[string]int{}
		repairCount   int
		reviewCount   int
		totalScanIDs  int
		standsOnAll   int
		standsOnRep   int
		standsOnRev   int
		sameFuncCount int
		offerCounts   = map[string]int{}
	)
	var jsBackend, jsFrontend map[string]int

	for _, app := range publishedSamples {
		src, err := codescan.LoadPlanSource(sampleFindingsPath(t, app))
		if err != nil {
			t.Fatalf("LoadPlanSource(%s): %v", app, err)
		}
		plan, err := scanplan.Build(src, app)
		if err != nil {
			t.Fatalf("Build(%s): %v", app, err)
		}

		for _, it := range plan.Items {
			if it.Kind == scanplan.KindProtection {
				offerCounts[app] = len(it.Covers)
				continue
			}
			phaseCounts[it.SuggestedPhase]++
			hasRepair := false
			for _, f := range it.Findings {
				totalScanIDs += len(f.ScanIDs)
				if strings.HasPrefix(f.ID, "F-") {
					hasRepair = true
					repairCount++
				} else {
					reviewCount++
				}
			}
			if hasRepair {
				reworkRepair[it.Rework]++
			}
			if len(it.StandsOn) > 0 {
				standsOnAll++
				if hasRepair {
					standsOnRep++
				} else {
					standsOnRev++
				}
			}
			if len(it.SameFunction) > 0 {
				sameFuncCount++
			}
		}

		if app == "juice-shop" {
			jsBackend = map[string]int{}
			jsFrontend = map[string]int{}
			for _, ep := range plan.EntryPoints {
				if strings.HasSuffix(ep.Part, "@browser") {
					jsFrontend[ep.Worst]++
				} else {
					jsBackend[ep.Worst]++
				}
			}
		}
	}

	if phaseCounts[1] != 19 || phaseCounts[2] != 167 || phaseCounts[3] != 9 || phaseCounts[4] != 340 {
		t.Errorf("phase counts = (%d, %d, %d, %d), want (19, 167, 9, 340)",
			phaseCounts[1], phaseCounts[2], phaseCounts[3], phaseCounts[4])
	}
	if reworkRepair[scanplan.ReworkLikely] != 11 ||
		reworkRepair[scanplan.ReworkNotKnown] != 32 ||
		reworkRepair[scanplan.ReworkNoneExpected] != 152 {
		t.Errorf("rework = (%d, %d, %d), want (11, 32, 152)",
			reworkRepair[scanplan.ReworkLikely],
			reworkRepair[scanplan.ReworkNotKnown],
			reworkRepair[scanplan.ReworkNoneExpected])
	}
	if repairCount != 251 || reviewCount != 860 {
		t.Errorf("findings = (%d repair, %d review), want (251, 860)", repairCount, reviewCount)
	}
	if totalScanIDs != 290+1037 {
		t.Errorf("total open scan IDs = %d, want %d (290 repair + 1037 review)", totalScanIDs, 290+1037)
	}
	if standsOnAll != 25 || standsOnRep != 6 || standsOnRev != 19 {
		t.Errorf("stands_on = %d (%d repair, %d review), want 25 (6, 19)", standsOnAll, standsOnRep, standsOnRev)
	}
	if sameFuncCount != 5 {
		t.Errorf("same_function = %d, want 5", sameFuncCount)
	}
	if len(offerCounts) != 2 || offerCounts["juice-shop"] != 4 || offerCounts["vuln-symfony"] != 5 {
		t.Errorf("offers = %v, want juice-shop:4 and vuln-symfony:5", offerCounts)
	}
	if jsBackend[scanplan.WorstConfirmed] != 36 ||
		jsBackend[scanplan.WorstPoorPractice] != 1 ||
		jsBackend[scanplan.WorstReview] != 78 ||
		jsBackend[scanplan.WorstNone] != 68 {
		t.Errorf("juice-shop backend = (%d, %d, %d, %d), want (36, 1, 78, 68)",
			jsBackend[scanplan.WorstConfirmed], jsBackend[scanplan.WorstPoorPractice], jsBackend[scanplan.WorstReview], jsBackend[scanplan.WorstNone])
	}
	if jsFrontend[scanplan.WorstConfirmed] != 5 ||
		jsFrontend[scanplan.WorstPoorPractice] != 0 ||
		jsFrontend[scanplan.WorstReview] != 5 ||
		jsFrontend[scanplan.WorstNone] != 4 {
		t.Errorf("juice-shop frontend = (%d, %d, %d, %d), want (5, 0, 5, 4)",
			jsFrontend[scanplan.WorstConfirmed], jsFrontend[scanplan.WorstPoorPractice], jsFrontend[scanplan.WorstReview], jsFrontend[scanplan.WorstNone])
	}
}

func TestPlanIsTheSame(t *testing.T) {
	path := sampleFindingsPath(t, "vuln-symfony")
	src1, err := codescan.LoadPlanSource(path)
	if err != nil {
		t.Fatal(err)
	}
	p1, err := scanplan.Build(src1, "vuln-symfony")
	if err != nil {
		t.Fatal(err)
	}
	b1, err := scanplan.MarshalPlan(p1)
	if err != nil {
		t.Fatal(err)
	}

	src2, err := codescan.LoadPlanSource(path)
	if err != nil {
		t.Fatal(err)
	}
	p2, err := scanplan.Build(src2, "vuln-symfony")
	if err != nil {
		t.Fatal(err)
	}
	b2, err := scanplan.MarshalPlan(p2)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(b1, b2) {
		t.Fatal("same scan and application produced different plan bytes")
	}

	// Acceptance #6: a file without a digest in the scan stands in files with "".
	filesByPath := map[string]string{}
	for _, f := range p1.Files {
		filesByPath[f.Path] = f.SHA256
	}
	for _, wantEmpty := range []string{"Dockerfile", "config/packages/framework.yaml"} {
		sha, ok := filesByPath[wantEmpty]
		if !ok {
			t.Errorf("expected %q in vuln-symfony plan.Files", wantEmpty)
		} else if sha != "" {
			t.Errorf("expected empty sha256 for %q, got %q", wantEmpty, sha)
		}
	}
}
