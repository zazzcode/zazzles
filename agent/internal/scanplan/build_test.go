package scanplan_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
	"github.com/zazzcode/zazzles/agent/internal/scanplan"
	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

func baseSource() codescan.PlanSource {
	return codescan.PlanSource{
		FindingsSHA256: strings.Repeat("a", 64),
		Commit:         "deadbeef",
		PackageFolders: []string{"."},
	}
}

func TestPartsOfThePlan(t *testing.T) {
	t.Run("one folder with browser and server gives two parts", func(t *testing.T) {
		src := baseSource()
		src.Entries = []codescan.PlanEntry{
			{ID: "e-srv", Kind: "http", Name: "GET /items", File: "server/routes.ts", Line: 10},
			{ID: "e-brw", Kind: "browser", BrowserCategory: "component", Name: "ItemsPage", File: "client/items.ts", Line: 5},
			{ID: "e-fn", Kind: "function", Name: "helper", FunctionName: "helper", File: "client/util.ts", Line: 2},
		}
		src.Homes = []codescan.PlanHome{
			{
				Kind: scanmeaning.HomeRoute, ID: "e-srv", EntryID: "e-srv",
				Problems: []codescan.PlanProblem{{
					Type: "sql-injection", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
					Strategy: "bind-values", File: "server/routes.ts", Line: 15, SinkText: "db.query(q)",
					ScanIDs: []string{"f1"}, Callers: []codescan.PlanCaller{{EntryID: "e-srv", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"}},
				}},
			},
			{
				Kind: scanmeaning.HomeCard, ID: "card-brw", FunctionID: "fn-brw", FunctionName: "renderHtml", FunctionFile: "shared/dom.ts", FunctionLine: 4,
				Problems: []codescan.PlanProblem{{
					Type: "xss", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
					Strategy: "encode-for-the-output", File: "shared/dom.ts", Line: 7, SinkText: "el.innerHTML = x",
					ScanIDs: []string{"f2"}, Callers: []codescan.PlanCaller{{EntryID: "e-brw", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"}},
				}},
			},
			{
				Kind: scanmeaning.HomeCard, ID: "card-both", FunctionID: "fn-both", FunctionName: "format", FunctionFile: "shared/fmt.ts", FunctionLine: 1,
				Problems: []codescan.PlanProblem{{
					Type: "xss", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
					Strategy: "encode-for-the-output", File: "shared/fmt.ts", Line: 3, SinkText: "out(x)",
					ScanIDs: []string{"f3", "f4"}, Callers: []codescan.PlanCaller{
						{EntryID: "e-srv", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"},
						{EntryID: "e-brw", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"},
					},
				}},
			},
		}

		plan, err := scanplan.Build(src, "app")
		if err != nil {
			t.Fatal(err)
		}
		if !plan.Scan.PartsRecorded {
			t.Error("expected parts_recorded=true when PackageFolders is non-nil")
		}
		if len(plan.Parts) != 2 {
			t.Fatalf("got %d parts (%+v), want 2", len(plan.Parts), plan.Parts)
		}
		if plan.Parts[0].ID != "." || plan.Parts[0].Side != scanplan.SideServer {
			t.Errorf("parts[0] = %+v, want server part '.'", plan.Parts[0])
		}
		if plan.Parts[1].ID != ".@browser" || plan.Parts[1].Side != scanplan.SideBrowser {
			t.Errorf("parts[1] = %+v, want browser part '.@browser'", plan.Parts[1])
		}

		itemsByID := map[string]scanplan.PlanItem{}
		for _, it := range plan.Items {
			itemsByID[it.ID] = it
		}
		// Shared code only reached by browser belongs to browser part.
		if it, ok := itemsByID["function:.@browser:shared/dom.ts:renderHtml"]; !ok || it.Part != ".@browser" {
			t.Errorf("browser-only shared card not in '.@browser': %+v", itemsByID)
		}
		// Shared code reached by both browser and server belongs to server part.
		if it, ok := itemsByID["function:.:shared/fmt.ts:format"]; !ok || it.Part != "." {
			t.Errorf("mixed shared card not in '.': %+v", itemsByID)
		}
	})

	t.Run("multi-service and shared package keeps each entry in its own part", func(t *testing.T) {
		src := baseSource()
		src.PackageFolders = []string{"packages/shared", "services/api", "services/web"}
		src.Entries = []codescan.PlanEntry{
			{ID: "e-api", Kind: "http", Name: "POST /orders", File: "services/api/orders.py", Line: 10},
			{ID: "e-web", Kind: "browser", Name: "Checkout", File: "services/web/src/checkout.ts", Line: 10},
		}
		src.Homes = []codescan.PlanHome{
			{
				Kind: scanmeaning.HomeCard, ID: "card-shared", FunctionID: "fn-shared", FunctionName: "runQuery", FunctionFile: "packages/shared/db.ts", FunctionLine: 1,
				Problems: []codescan.PlanProblem{{
					Type: "sql-injection", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
					Strategy: "bind-values", File: "packages/shared/db.ts", Line: 5, SinkText: "db.exec(s)",
					ScanIDs: []string{"f1"}, Callers: []codescan.PlanCaller{{EntryID: "e-api", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"}},
				}},
			},
			{
				Kind: scanmeaning.HomeSetting, ID: "set-web", SettingKind: string(scanmeaning.SettingApplication),
				Problems: []codescan.PlanProblem{{
					Type: "cors", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
					Strategy: "secure-the-setting", File: "services/web/config.json", Line: 2, SinkText: "cors: *",
					ScanIDs: []string{"f2"},
				}},
			},
		}

		plan, err := scanplan.Build(src, "multi")
		if err != nil {
			t.Fatal(err)
		}
		partIDs := make([]string, len(plan.Parts))
		for i, p := range plan.Parts {
			partIDs[i] = p.ID
		}
		for _, want := range []string{"packages/shared", "services/api", "services/web@browser"} {
			if !slices.Contains(partIDs, want) {
				t.Errorf("missing part %q in %v", want, partIDs)
			}
		}
		// Entry e-api counts in services/api even though its repair is in packages/shared.
		for _, ep := range plan.EntryPoints {
			if ep.Name == "POST /orders" {
				if ep.Part != "services/api" || ep.Worst != scanplan.WorstConfirmed {
					t.Errorf("POST /orders entry = %+v, want part services/api worst confirmed", ep)
				}
				if !slices.Contains(ep.Items, "function:packages/shared:packages/shared/db.ts:runQuery") {
					t.Errorf("POST /orders items = %v, want shared card", ep.Items)
				}
			}
		}
		// Setting in browser-only folder services/web belongs to services/web@browser.
		foundWebSetting := false
		for _, it := range plan.Items {
			if it.Kind == scanplan.KindSetting && it.Part == "services/web@browser" {
				foundWebSetting = true
			}
		}
		if !foundWebSetting {
			t.Errorf("setting in browser-only folder not placed in services/web@browser: %+v", plan.Items)
		}
	})

	t.Run("shared card reached by a server entry through a non-open problem stays in server part", func(t *testing.T) {
		src := baseSource()
		src.Entries = []codescan.PlanEntry{
			{ID: "e-srv", Kind: "http", Name: "GET /api", File: "server/api.ts", Line: 5},
			{ID: "e-brw", Kind: "browser", BrowserCategory: "component", Name: "Widget", File: "client/widget.ts", Line: 5},
		}
		src.Homes = []codescan.PlanHome{
			{
				Kind: scanmeaning.HomeCard, ID: "card-mixed", FunctionID: "fn-mixed", FunctionName: "sharedUtil", FunctionFile: "shared/util.ts", FunctionLine: 1,
				Entries: []string{"e-srv", "e-brw"},
				Problems: []codescan.PlanProblem{
					{
						Type: "xss", Worst: scanmeaning.OutcomeProtected, Status: "protected_for_claim",
						File: "shared/util.ts", Line: 3, SinkText: "safe(x)",
						ScanIDs: []string{"f-prot"}, Callers: []codescan.PlanCaller{{EntryID: "e-srv", Outcome: scanmeaning.OutcomeProtected, Status: "protected_for_claim"}},
					},
					{
						Type: "xss", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
						Strategy: "encode-for-the-output", File: "shared/util.ts", Line: 9, SinkText: "el.innerHTML = x",
						ScanIDs: []string{"f-open"}, Callers: []codescan.PlanCaller{{EntryID: "e-brw", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"}},
					},
				},
			},
		}
		plan, err := scanplan.Build(src, "app")
		if err != nil {
			t.Fatal(err)
		}
		if len(plan.Items) != 1 || plan.Items[0].Part != "." {
			t.Fatalf("expected shared card reached by server entry to stay in server part '.', got %+v", plan.Items)
		}
	})
}

func TestPoorPracticeMoves(t *testing.T) {
	t.Run("moves to first confirmed entry by file and line while Review items stay", func(t *testing.T) {
		src := baseSource()
		src.Entries = []codescan.PlanEntry{
			{ID: "e-conf-2", Kind: "http", Name: "POST /second", File: "routes/a.ts", Line: 50},
			{ID: "e-conf-1", Kind: "http", Name: "POST /first", File: "routes/a.ts", Line: 10},
			{ID: "e-poor", Kind: "http", Name: "GET /poor", File: "routes/a.ts", Line: 30},
		}
		src.Homes = []codescan.PlanHome{
			{
				Kind: scanmeaning.HomeRoute, ID: "e-conf-2", EntryID: "e-conf-2",
				Problems: []codescan.PlanProblem{{
					Type: "sql-injection", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
					Strategy: "bind-values", File: "routes/a.ts", Line: 55, SinkText: "q2",
					ScanIDs: []string{"f-c2"}, Callers: []codescan.PlanCaller{{EntryID: "e-conf-2", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"}},
				}},
			},
			{
				Kind: scanmeaning.HomeRoute, ID: "e-conf-1", EntryID: "e-conf-1",
				Problems: []codescan.PlanProblem{{
					Type: "sql-injection", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
					Strategy: "bind-values", File: "routes/a.ts", Line: 15, SinkText: "q1",
					ScanIDs: []string{"f-c1"}, Callers: []codescan.PlanCaller{{EntryID: "e-conf-1", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"}},
				}},
			},
			{
				Kind: scanmeaning.HomeRoute, ID: "e-poor", EntryID: "e-poor",
				Problems: []codescan.PlanProblem{
					{
						Type: "weak-hash", Worst: scanmeaning.OutcomePoorPractice, Status: "poor_practice",
						Strategy: "store-passwords-with-a-slow-hash", File: "routes/a.ts", Line: 32, SinkText: "md5(x)",
						ScanIDs: []string{"f-p1"}, Callers: []codescan.PlanCaller{{EntryID: "e-poor", Outcome: scanmeaning.OutcomePoorPractice, Status: "poor_practice"}},
					},
					{
						Type: "open-redirect", Worst: scanmeaning.OutcomeReview, Status: "needs_review",
						File: "routes/a.ts", Line: 35, SinkText: "res.redirect(u)",
						ScanIDs: []string{"f-r1"}, Callers: []codescan.PlanCaller{{EntryID: "e-poor", Outcome: scanmeaning.OutcomeReview, Status: "needs_review"}},
					},
				},
			},
		}

		plan, err := scanplan.Build(src, "app")
		if err != nil {
			t.Fatal(err)
		}
		byID := map[string]scanplan.PlanItem{}
		for _, it := range plan.Items {
			byID[it.ID] = it
		}
		first := byID["entry:.:POST /first"]
		if len(first.Findings) != 2 {
			t.Fatalf("POST /first findings = %d, want 2 (its own + moved poor practice)", len(first.Findings))
		}
		if !slices.Equal(first.AlsoFor, []string{"GET /poor"}) {
			t.Errorf("POST /first also_for = %v, want [GET /poor]", first.AlsoFor)
		}
		second := byID["entry:.:POST /second"]
		if len(second.Findings) != 1 || len(second.AlsoFor) != 0 {
			t.Errorf("POST /second should not receive poor practice: %+v", second)
		}
		poor := byID["entry:.:GET /poor"]
		if len(poor.Findings) != 1 || poor.Findings[0].Status != "needs_review" || poor.SuggestedPhase != 4 {
			t.Errorf("GET /poor should keep only its Review item (phase 4): %+v", poor)
		}
	})

	t.Run("no confirmed entry in same file leaves poor practice unmoved", func(t *testing.T) {
		src := baseSource()
		src.Entries = []codescan.PlanEntry{
			{ID: "e-conf", Kind: "http", Name: "POST /other", File: "routes/other.ts", Line: 10},
			{ID: "e-poor", Kind: "http", Name: "GET /solo", File: "routes/solo.ts", Line: 10},
		}
		src.Homes = []codescan.PlanHome{
			{
				Kind: scanmeaning.HomeRoute, ID: "e-conf", EntryID: "e-conf",
				Problems: []codescan.PlanProblem{{
					Type: "sql-injection", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
					Strategy: "bind-values", File: "routes/other.ts", Line: 12, SinkText: "q",
					ScanIDs: []string{"f-c"}, Callers: []codescan.PlanCaller{{EntryID: "e-conf", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"}},
				}},
			},
			{
				Kind: scanmeaning.HomeRoute, ID: "e-poor", EntryID: "e-poor",
				Problems: []codescan.PlanProblem{{
					Type: "weak-hash", Worst: scanmeaning.OutcomePoorPractice, Status: "poor_practice",
					Strategy: "store-passwords-with-a-slow-hash", File: "routes/solo.ts", Line: 15, SinkText: "md5(x)",
					ScanIDs: []string{"f-p"}, Callers: []codescan.PlanCaller{{EntryID: "e-poor", Outcome: scanmeaning.OutcomePoorPractice, Status: "poor_practice"}},
				}},
			},
		}

		plan, err := scanplan.Build(src, "app")
		if err != nil {
			t.Fatal(err)
		}
		byID := map[string]scanplan.PlanItem{}
		for _, it := range plan.Items {
			byID[it.ID] = it
		}
		solo := byID["entry:.:GET /solo"]
		if len(solo.Findings) != 1 || solo.SuggestedPhase != 3 {
			t.Errorf("GET /solo should keep its poor practice in phase 3: %+v", solo)
		}
		if len(byID["entry:.:POST /other"].AlsoFor) != 0 {
			t.Errorf("POST /other should not receive poor practice from another file")
		}
	})

	t.Run("poor practice never crosses between browser and server parts in the same file", func(t *testing.T) {
		src := baseSource()
		src.Entries = []codescan.PlanEntry{
			{ID: "e-srv", Kind: "http", Name: "POST /submit", File: "shared/page.tsx", Line: 10},
			{ID: "e-brw", Kind: "browser", BrowserCategory: "component", Name: "SubmitForm", File: "shared/page.tsx", Line: 30},
		}
		src.Homes = []codescan.PlanHome{
			{
				Kind: scanmeaning.HomeRoute, ID: "e-srv", EntryID: "e-srv",
				Problems: []codescan.PlanProblem{{
					Type: "sql-injection", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
					Strategy: "bind-values", File: "shared/page.tsx", Line: 15, SinkText: "db.query(q)",
					ScanIDs: []string{"f-srv"}, Callers: []codescan.PlanCaller{{EntryID: "e-srv", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"}},
				}},
			},
			{
				Kind: scanmeaning.HomeRoute, ID: "e-brw", EntryID: "e-brw",
				Problems: []codescan.PlanProblem{{
					Type: "weak-hash", Worst: scanmeaning.OutcomePoorPractice, Status: "poor_practice",
					Strategy: "store-passwords-with-a-slow-hash", File: "shared/page.tsx", Line: 35, SinkText: "md5(x)",
					ScanIDs: []string{"f-brw"}, Callers: []codescan.PlanCaller{{EntryID: "e-brw", Outcome: scanmeaning.OutcomePoorPractice, Status: "poor_practice"}},
				}},
			},
		}

		plan, err := scanplan.Build(src, "app")
		if err != nil {
			t.Fatal(err)
		}
		byID := map[string]scanplan.PlanItem{}
		for _, it := range plan.Items {
			byID[it.ID] = it
		}
		srv := byID["entry:.:POST /submit"]
		brw := byID["entry:.@browser:SubmitForm"]
		if len(srv.Findings) != 1 || len(srv.AlsoFor) != 0 {
			t.Errorf("server item must not absorb browser poor practice: %+v", srv)
		}
		if len(brw.Findings) != 1 || brw.Part != ".@browser" {
			t.Errorf("browser item must keep its own poor practice: %+v", brw)
		}
	})
}

func TestItemIDKeeps(t *testing.T) {
	makeSrc := func(lineOffset int, routeOnlyReview bool, dropSecondSettingFile bool) codescan.PlanSource {
		src := baseSource()
		src.Entries = []codescan.PlanEntry{
			{ID: "e-route", Kind: "http", Name: "POST /login", File: "routes/login.ts", Line: 10 + lineOffset},
			{ID: "e-fn", Kind: "function", Name: "middleware@10", FunctionName: "verifyToken", FunctionRegistered: true, File: "lib/auth.ts", Line: 20 + lineOffset},
		}
		routeProblems := []codescan.PlanProblem{
			{
				Type: "open-redirect", Worst: scanmeaning.OutcomeReview, Status: "needs_review",
				File: "routes/login.ts", Line: 18 + lineOffset, SinkText: "res.redirect(  next )",
				ScanIDs: []string{"f-rev"}, Callers: []codescan.PlanCaller{{EntryID: "e-route", Outcome: scanmeaning.OutcomeReview, Status: "needs_review"}},
			},
		}
		if !routeOnlyReview {
			routeProblems = append(routeProblems, codescan.PlanProblem{
				Type: "sql-injection", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
				Strategy: "bind-values", File: "routes/login.ts", Line: 14 + lineOffset, SinkText: "db.query(u)",
				ScanIDs: []string{"f-sql"}, Callers: []codescan.PlanCaller{{EntryID: "e-route", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"}},
			})
		}
		settingProblems := []codescan.PlanProblem{
			{
				Type: "cors", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
				Strategy: "secure-the-setting", File: "config/a.yaml", Line: 5 + lineOffset, SinkText: "origin: *",
				ScanIDs: []string{"f-s1"},
			},
		}
		if !dropSecondSettingFile {
			settingProblems = append(settingProblems, codescan.PlanProblem{
				Type: "cookie", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
				Strategy: "secure-the-setting", File: "config/b.yaml", Line: 8 + lineOffset, SinkText: "secure: false",
				ScanIDs: []string{"f-s2"},
			})
		}
		src.Homes = []codescan.PlanHome{
			{Kind: scanmeaning.HomeRoute, ID: "e-route", EntryID: "e-route", Problems: routeProblems},
			{Kind: scanmeaning.HomeSetting, ID: "set-app", SettingKind: string(scanmeaning.SettingApplication), Problems: settingProblems},
			{
				Kind: scanmeaning.HomeRoute, ID: "e-fn", EntryID: "e-fn",
				Problems: []codescan.PlanProblem{{
					Type: "jwt", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
					Strategy: "secure-the-setting", File: "lib/auth.ts", Line: 25 + lineOffset, SinkText: "jwt.decode(tok)",
					ScanIDs: []string{"f-fn"},
				}},
			},
		}
		return src
	}

	pBefore, err := scanplan.Build(makeSrc(0, false, false), "app")
	if err != nil {
		t.Fatal(err)
	}
	pAfter, err := scanplan.Build(makeSrc(10, true, true), "app")
	if err != nil {
		t.Fatal(err)
	}

	idsOf := func(p scanplan.Plan) []string {
		out := make([]string, len(p.Items))
		for i, it := range p.Items {
			out[i] = it.ID
		}
		slices.Sort(out)
		return out
	}

	if !slices.Equal(idsOf(pBefore), idsOf(pAfter)) {
		t.Fatalf("item IDs changed after line shift and partial repair:\nbefore: %v\nafter:  %v", idsOf(pBefore), idsOf(pAfter))
	}

	// Verify whitespace-normalized code_sha256 stays identical when line moved.
	findSHA := func(p scanplan.Plan, id, typ string) string {
		for _, it := range p.Items {
			if it.ID == id {
				for _, f := range it.Findings {
					if f.Type == typ {
						return f.CodeSHA256
					}
				}
			}
		}
		return ""
	}
	if a, b := findSHA(pBefore, "entry:.:POST /login", "open-redirect"), findSHA(pAfter, "entry:.:POST /login", "open-redirect"); a == "" || a != b {
		t.Errorf("code_sha256 changed after line shift: %q vs %q", a, b)
	}
}

func TestWhatStandsOnWhat(t *testing.T) {
	src := baseSource()
	src.Entries = []codescan.PlanEntry{
		{ID: "e-a", Kind: "http", Name: "GET /a", File: "routes/samefile.ts", Line: 10},
		{ID: "e-b", Kind: "http", Name: "GET /b", File: "routes/samefile.ts", Line: 40},
		{ID: "e-rev", Kind: "http", Name: "GET /rev", File: "routes/rev.ts", Line: 10},
		{ID: "e-brw", Kind: "browser", BrowserCategory: "component", Name: "Dashboard", File: "client/dash.ts", Line: 10},
		{ID: "e-c1", Kind: "http", Name: "USE /one", File: "server.ts", Line: 100},
		{ID: "e-c2", Kind: "http", Name: "USE /two", File: "server.ts", Line: 110},
	}
	src.Homes = []codescan.PlanHome{
		// Two routes with their own handlers in one file -> independent.
		{
			Kind: scanmeaning.HomeRoute, ID: "e-a", EntryID: "e-a",
			Problems: []codescan.PlanProblem{{
				Type: "sql-injection", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
				Strategy: "bind-values", File: "routes/samefile.ts", Line: 15, FunctionID: "fn-a", SinkText: "q(a)",
				ScanIDs: []string{"fa"}, Callers: []codescan.PlanCaller{{EntryID: "e-a", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"}},
			}},
		},
		{
			Kind: scanmeaning.HomeRoute, ID: "e-b", EntryID: "e-b",
			Problems: []codescan.PlanProblem{{
				Type: "sql-injection", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
				Strategy: "bind-values", File: "routes/samefile.ts", Line: 45, FunctionID: "fn-b", SinkText: "q(b)",
				ScanIDs: []string{"fb"}, Callers: []codescan.PlanCaller{{EntryID: "e-b", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"}},
			}},
		},
		// Review-only route that also has a repair finding in shared card -> stands_on shared card.
		{
			Kind: scanmeaning.HomeRoute, ID: "e-rev", EntryID: "e-rev",
			Problems: []codescan.PlanProblem{{
				Type: "xss", Worst: scanmeaning.OutcomeReview, Status: "needs_review",
				File: "routes/rev.ts", Line: 12, FunctionID: "fn-rev", SinkText: "send(x)",
				ScanIDs: []string{"frev"}, Callers: []codescan.PlanCaller{{EntryID: "e-rev", Outcome: scanmeaning.OutcomeReview, Status: "needs_review"}},
			}},
		},
		// Browser entry with its own open item that also reaches the server shared card.
		{
			Kind: scanmeaning.HomeRoute, ID: "e-brw", EntryID: "e-brw",
			Problems: []codescan.PlanProblem{{
				Type: "xss", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
				Strategy: "encode-for-the-output", File: "client/dash.ts", Line: 15, FunctionID: "fn-brw", SinkText: "el.innerHTML = x",
				ScanIDs: []string{"fbrw"}, Callers: []codescan.PlanCaller{{EntryID: "e-brw", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"}},
			}},
		},
		{
			Kind: scanmeaning.HomeCard, ID: "card-shared", FunctionID: "fn-shared", FunctionName: "sharedHelper", FunctionFile: "lib/shared.ts", FunctionLine: 1,
			Entries: []string{"e-a", "e-rev", "e-brw"},
			Problems: []codescan.PlanProblem{{
				Type: "sql-injection", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
				Strategy: "bind-values", File: "lib/shared.ts", Line: 5, FunctionID: "fn-shared", SinkText: "exec(x)",
				ScanIDs: []string{"fs1", "fs2", "fs3"}, Callers: []codescan.PlanCaller{
					{EntryID: "e-a", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"},
					{EntryID: "e-rev", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"},
					{EntryID: "e-brw", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"},
				},
			}},
		},
		// Two routes with repair findings in the same enclosing function fn-cfg -> same_function.
		{
			Kind: scanmeaning.HomeRoute, ID: "e-c1", EntryID: "e-c1",
			Problems: []codescan.PlanProblem{{
				Type: "path-traversal", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
				Strategy: "contain-file-paths", File: "server.ts", Line: 100, FunctionID: "fn-cfg", SinkText: "serve('/one')",
				ScanIDs: []string{"fc1"}, Callers: []codescan.PlanCaller{{EntryID: "e-c1", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"}},
			}},
		},
		{
			Kind: scanmeaning.HomeRoute, ID: "e-c2", EntryID: "e-c2",
			Problems: []codescan.PlanProblem{{
				Type: "path-traversal", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
				Strategy: "contain-file-paths", File: "server.ts", Line: 110, FunctionID: "fn-cfg", SinkText: "serve('/two')",
				ScanIDs: []string{"fc2"}, Callers: []codescan.PlanCaller{{EntryID: "e-c2", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"}},
			}},
		},
	}

	plan, err := scanplan.Build(src, "app")
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]scanplan.PlanItem{}
	for _, it := range plan.Items {
		byID[it.ID] = it
	}

	sharedID := "function:.:lib/shared.ts:sharedHelper"
	if !slices.Equal(byID["entry:.:GET /a"].StandsOn, []string{sharedID}) {
		t.Errorf("GET /a stands_on = %v, want [%s]", byID["entry:.:GET /a"].StandsOn, sharedID)
	}
	if !slices.Equal(byID["entry:.:GET /rev"].StandsOn, []string{sharedID}) {
		t.Errorf("review-only GET /rev stands_on = %v, want [%s]", byID["entry:.:GET /rev"].StandsOn, sharedID)
	}
	// A browser item never stands on a server item.
	if len(byID["entry:.@browser:Dashboard"].StandsOn) != 0 {
		t.Errorf("browser item Dashboard must not stand on server card: %v", byID["entry:.@browser:Dashboard"].StandsOn)
	}
	// Two routes with own handlers in one file are independent.
	if len(byID["entry:.:GET /a"].SameFunction) != 0 || len(byID["entry:.:GET /b"].SameFunction) != 0 || len(byID["entry:.:GET /b"].StandsOn) != 0 {
		t.Errorf("independent routes in same file should have no dependencies: a=%+v b=%+v", byID["entry:.:GET /a"], byID["entry:.:GET /b"])
	}
	// Two routes in fn-cfg share same_function.
	if !slices.Equal(byID["entry:.:USE /one"].SameFunction, []string{"entry:.:USE /two"}) {
		t.Errorf("USE /one same_function = %v, want [entry:.:USE /two]", byID["entry:.:USE /one"].SameFunction)
	}
	if !slices.Equal(byID["entry:.:USE /two"].SameFunction, []string{"entry:.:USE /one"}) {
		t.Errorf("USE /two same_function = %v, want [entry:.:USE /one]", byID["entry:.:USE /two"].SameFunction)
	}
}

func TestReworkOfEachStrategy(t *testing.T) {
	ids := codescan.StrategyIDs()
	if len(ids) == 0 {
		t.Fatal("codescan.StrategyIDs returned empty list")
	}
	for _, id := range ids {
		rw, ok := scanplan.ReworkForStrategy(id)
		if !ok {
			t.Errorf("strategy %q from strategies.json has no rework classification", id)
			continue
		}
		if rw != scanplan.ReworkLikely && rw != scanplan.ReworkNotKnown && rw != scanplan.ReworkNoneExpected {
			t.Errorf("strategy %q has unexpected rework value %q", id, rw)
		}
	}
	if rw, ok := scanplan.ReworkForStrategy("brand-new-unmapped-strategy"); ok {
		t.Errorf("unknown strategy unexpectedly returned ok=true (%q)", rw)
	}
}
