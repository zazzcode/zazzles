package analysispacks

import (
	"slices"
	"strings"
	"testing"
)

func TestPHPContentLookupAllocatesNothing(t *testing.T) {
	names := []string{"array_shift", "json_decode", "base64_decode", "base64_encode", "addslashes", "strrpos", "JSON_DECODE", "other", ""}
	hits := 0
	allocations := testing.AllocsPerRun(1000, func() {
		hits = 0
		for _, name := range names {
			if _, ok := PHPContentEffects.Get(name); ok {
				hits++
			}
		}
	})
	if allocations != 0 || hits != 6 {
		t.Fatalf("got %g allocations and %d hits, want zero allocations and six hits", allocations, hits)
	}
}

// These sets of builtins have separate readers, including the callback check.
// A duplicate could hide the facts of an earlier row or switch arm.
func TestPHPBuiltinNames(t *testing.T) {
	seen := map[string]bool{}
	for _, names := range [][]string{
		PHPDigestCalls.Names(), PHPNumberResults.Names(),
		PHPCommandCalls.Names(), PHPContentEffects.Names(), PHPOutputTransforms.Names(),
		PHPShellQuotes.Names(), PHPValidators.Names(), PHPFileCalls.Names(), PHPUnknownStringEffects.Names(), PHPStringTransforms.Names(),
		PHPMySQLiCalls.Names(), phpCallbacks.Names(),
	} {
		for _, name := range names {
			if seen[name] {
				t.Errorf("two call rows for %q", name)
			}
			seen[name] = true
		}
	}
	if _, ok := PHPCommandCalls.Get(PHPShellExec); !ok {
		t.Error("the operation for backticks has no process row")
	}
}

func TestPHPNumberLookupAllocatesNothing(t *testing.T) {
	names := []string{"intval", "strlen", "count", "COUNT", "unknown", ""}
	found := 0
	allocations := testing.AllocsPerRun(1000, func() {
		found = 0
		for _, name := range names {
			if _, ok := PHPNumberResults.Get(name); ok {
				found++
			}
		}
	})
	if allocations != 0 || found != 3 {
		t.Fatalf("got %g allocations and %d hits, want zero allocations and three hits", allocations, found)
	}
}

func TestPHPLookupAllocatesNothing(t *testing.T) {
	names := []string{"exec", "strip_tags", "escapeshellarg", "is_array", "unknown", ""}
	found := 0
	allocations := testing.AllocsPerRun(1000, func() {
		found = 0
		for _, name := range names {
			if _, ok := PHPCommandCalls.Get(name); ok {
				found++
			}
			if _, ok := PHPOutputTransforms.Get(name); ok {
				found++
			}
			if _, ok := PHPShellQuotes.Get(name); ok {
				found++
			}
			if _, ok := PHPValidators.Get(name); ok {
				found++
			}
		}
	})
	if allocations != 0 || found != 4 {
		t.Fatalf("got %g allocations and %d hits, want zero allocations and four hits", allocations, found)
	}
}

func TestPHPDigestLookupAllocatesNothing(t *testing.T) {
	names := []string{"md5", "sha1", "hash", "hash_hmac", "crc32", "password_hash", "MD5", "other_hash", ""}
	hits := 0
	allocations := testing.AllocsPerRun(1000, func() {
		hits = 0
		for _, name := range names {
			if _, ok := PHPDigestCalls.Get(name); ok {
				hits++
			}
		}
	})
	if allocations != 0 || hits != 6 {
		t.Fatalf("got %g allocations and %d hits, want zero allocations and six hits", allocations, hits)
	}
}

func TestPHPStringLookupAllocatesNothing(t *testing.T) {
	names := []string{"trim", "number_format", "strip_whitespace", "TRIM", "trimmed", ""}
	found := 0
	allocations := testing.AllocsPerRun(1000, func() {
		found = 0
		for _, name := range names {
			if _, ok := PHPStringTransforms.Get(name); ok {
				found++
			}
		}
	})
	if allocations != 0 || found != 3 {
		t.Fatalf("got %g allocations and %d hits, want zero allocations and three hits", allocations, found)
	}
}

func TestPHPStringCallLookupAllocatesNothing(t *testing.T) {
	names := []string{"preg_replace", "stristr", "stripos", "strpos", "strstr", "substr", "SUBSTR", "substring", ""}
	found := 0
	allocations := testing.AllocsPerRun(1000, func() {
		found = 0
		for _, name := range names {
			if row, ok := PHPUnknownStringEffects.Get(name); ok {
				found++
				if row.TwigText != (name == "substr") {
					t.Fatalf("unexpected text flag for %q", name)
				}
			}
		}
	})
	if allocations != 0 || found != 6 {
		t.Fatalf("got %g allocations and %d hits, want zero allocations and six hits", allocations, found)
	}
}

func TestPHPFileLookupAllocatesNothing(t *testing.T) {
	names := []string{"file_get_contents", "fopen", "readfile", "file", "file_put_contents", "unlink", "FILE", "read_file", "copy", ""}
	found := 0
	allocations := testing.AllocsPerRun(1000, func() {
		found = 0
		for _, name := range names {
			if _, ok := PHPFileCalls.Get(name); ok {
				found++
			}
		}
	})
	if allocations != 0 || found != 6 {
		t.Fatalf("got %g allocations and %d hits, want zero allocations and six hits", allocations, found)
	}
}

func TestPHPMySQLiLookupAllocatesNothing(t *testing.T) {
	names := []string{"mysqli_connect", "mysqli_query", "mysqli_real_query", "mysqli_multi_query", "mysqli_prepare",
		"mysqli_real_escape_string", "mysqli_fetch_assoc", "mysqli_fetch_array", "mysqli_fetch_row", "mysqli_fetch_object", "MYSQLI_QUERY", "query", ""}
	found := 0
	allocations := testing.AllocsPerRun(1000, func() {
		found = 0
		for _, name := range names {
			if _, ok := PHPMySQLiCalls.Get(name); ok {
				found++
			}
		}
	})
	if allocations != 0 || found != 10 {
		t.Fatalf("got %g allocations and %d hits, want zero allocations and ten hits", allocations, found)
	}
}

func TestPHPCallbackLookupAllocatesNothing(t *testing.T) {
	// Pin the original names independently. A wrong key can leave the count unchanged.
	names := strings.Fields(`
		array_map array_filter array_walk array_walk_recursive array_reduce array_find array_find_key array_any array_all
		usort uasort uksort array_diff_ukey array_udiff array_udiff_assoc array_udiff_uassoc array_diff_uassoc
		array_uintersect array_uintersect_assoc array_uintersect_uassoc array_intersect_uassoc array_intersect_ukey
		call_user_func call_user_func_array forward_static_call forward_static_call_array iterator_apply
		preg_replace_callback preg_replace_callback_array mb_ereg_replace_callback ob_start spl_autoload_register
		register_shutdown_function register_tick_function set_error_handler set_exception_handler header_register_callback
	`)
	for _, name := range names {
		if _, ok := phpCallbacks.Get(name); !ok {
			t.Errorf("missing callback %q", name)
		}
	}
	names = append(names, "CALL_USER_FUNC", "other", "")
	hits := 0
	allocations := testing.AllocsPerRun(1000, func() {
		hits = 0
		for _, name := range names {
			if _, ok := phpCallbacks.Get(name); ok {
				hits++
			}
		}
	})
	if allocations != 0 || hits != len(names)-3 {
		t.Fatalf("got %g allocations and %d hits, want zero allocations and %d hits", allocations, hits, len(names)-3)
	}
}

// Keep the expected keys independent of the table and its constants.
func TestPHPSymfonyInputLookupAllocatesNothing(t *testing.T) {
	names := strings.Fields(`
 getPayload toArray getContent get getUri getRequestUri getPathInfo getQueryString
 getSchemeAndHttpHost getHost getClientIp getClientIps getMethod isMethod
 getString all has getInt getBoolean getDigits getAlpha getAlnum getEnum
 getClientOriginalName getClientOriginalExtension getClientMimeType guessExtension
 getMimeType getPathname getRealPath
 `)
	for _, name := range names {
		if _, ok := phpSymfonyInputMethods.Get(name); !ok {
			t.Errorf("missing method %q", name)
		}
	}
	for exact, folded := range map[string]string{
		"getClientIp":                PHPSymfonyGetClientIPLower,
		"getClientIps":               PHPSymfonyGetClientIPsLower,
		"getClientOriginalName":      PHPSymfonyGetClientOriginalNameLower,
		"getClientOriginalExtension": PHPSymfonyGetClientOriginalExtensionLower,
		"getClientMimeType":          PHPSymfonyGetClientMIMETypeLower,
		"guessExtension":             PHPSymfonyGuessExtensionLower,
		"getMimeType":                PHPSymfonyGetMIMETypeLower,
	} {
		if strings.ToLower(exact) != folded {
			t.Errorf("%s folded to %q", exact, folded)
		}
	}
	probes := append(names, "GET", "getclientip", "other", "")
	hits := 0
	allocations := testing.AllocsPerRun(1000, func() {
		hits = 0
		for _, name := range probes {
			if _, ok := phpSymfonyInputMethods.Get(name); ok {
				hits++
			}
		}
	})
	if allocations != 0 || hits != 30 {
		t.Fatalf("got %g allocations and %d hits, want zero allocations and 30 hits", allocations, hits)
	}
}

func TestPHPExitLookup(t *testing.T) {
	want := []string{"die", "exit"}
	if got := PHPExitCalls.Names(); PHPDie != "die" || !slices.Equal(got, want) {
		t.Errorf("bare %q, calls %q", PHPDie, got)
	}
	keys := []string{"die", "exit", "DiE", "EXIT", "\\die", "N\\exit", "dieX", "exit()", ""}
	for _, key := range keys {
		if _, ok := PHPExitCalls.Get(key); ok != slices.Contains(want, key) {
			t.Errorf("unexpected membership for %q", key)
		}
	}
	hits := 0
	allocs := testing.AllocsPerRun(1000, func() {
		hits = 0
		for _, key := range keys {
			if _, ok := PHPExitCalls.Get(key); ok {
				hits++
			}
		}
	})
	if hits != len(want) || allocs != 0 {
		t.Errorf("got %d hits and %g allocations, want two and zero", hits, allocs)
	}
}

// TestPHPDoctrineFluentSetters checks every accepted key independently
// of the reader and keeps the exact lookup allocation free.
func TestPHPDoctrineFluentSetters(t *testing.T) {
	names := []string{
		"setmaxresults", "setfirstresult", "distinct", "setcacheable", "setcacheregion", "setlifetime",
		"setcachemode", "resetdqlpart", "resetdqlparts", "sethint", "sethydrationmode", "usequerycache",
		"enableresultcache", "disableresultcache", "setresultcachelifetime", "setresultcacheid",
		"setlockmode", "setfetchmode", "setquerycachelifetime",
	}
	misses := []string{"", "setMaxResults", "resetdqlpar", "resetdqlpartx", "resetdqlpartss", "setparameter"}
	hits := 0
	allocations := testing.AllocsPerRun(1000, func() {
		hits = 0
		for _, k := range names {
			if _, ok := PHPDoctrineFluentSetters.Get(k); ok {
				hits++
			}
		}
		for _, k := range misses {
			if _, ok := PHPDoctrineFluentSetters.Get(k); ok {
				t.Fatalf("accepted %q", k)
			}
		}
	})
	if hits != 19 || allocations != 0 {
		t.Fatalf("got %d hits and %v allocations", hits, allocations)
	}
}

// TestPHPDoctrineBuilderTexts checks the range, root flag and startup
// membership independently of the reader.
func TestPHPDoctrineBuilderTexts(t *testing.T) {
	groups := []struct {
		keys []string
		want PHPDoctrineBuilderText
	}{
		{[]string{"select", "addselect", "set", "indexby"}, PHPDoctrineBuilderText{Range: PHPDoctrineAllArgs}},
		{[]string{"from", "update", "delete"}, PHPDoctrineBuilderText{Root: true}},
		{[]string{"where", "andwhere", "orwhere", "having", "andhaving", "orhaving", "orderby", "addorderby", "groupby", "addgroupby"}, PHPDoctrineBuilderText{SelectFunction: true}},
		{[]string{"add"}, PHPDoctrineBuilderText{Range: PHPDoctrinePart}},
		{[]string{"join", "innerjoin", "leftjoin"}, PHPDoctrineBuilderText{Range: PHPDoctrineCondition}},
	}
	n := 0
	allocations := testing.AllocsPerRun(1000, func() {
		n = 0
		for _, g := range groups {
			for _, key := range g.keys {
				row, ok := PHPDoctrineBuilderTexts.Get(key)
				if !ok || row != g.want {
					t.Fatalf("unexpected answer for %q", key)
				}
				n++
			}
		}
		for _, miss := range []string{"", "where_", "leftJoin", "getquery", "setparameter"} {
			if _, ok := PHPDoctrineBuilderTexts.Get(miss); ok {
				t.Fatalf("unexpected method %q", miss)
			}
		}
	})
	if n != 21 || allocations != 0 {
		t.Errorf("got %d keys and %v allocations", n, allocations)
	}
}

// TestPHPDoctrineDBALMethods checks the operation and startup flag.
func TestPHPDoctrineDBALMethods(t *testing.T) {
	groups := []struct {
		names          []string
		op             PHPDoctrineDBALOperation
		selectFunction bool
	}{
		{[]string{"prepare"}, PHPDBALPrepare, true},
		{[]string{"bindparam", "bindvalue"}, PHPDBALBind, false},
		{[]string{"executequery"}, PHPDBALQuery, true},
		{[]string{"executestatement"}, PHPDBALStatement, true},
		{[]string{"fetchone"}, PHPDBALFetchOne, false},
		{[]string{"fetchassociative", "fetchnumeric", "fetchallassociative", "fetchallnumeric", "fetchfirstcolumn", "iterateassociative"}, PHPDBALFetch, false},
	}
	n := 0
	allocs := testing.AllocsPerRun(1000, func() {
		n = 0
		for _, group := range groups {
			for _, name := range group.names {
				row, ok := PHPDoctrineDBALMethods.Get(name)
				if !ok || row.Operation != group.op || row.Operation == 0 || row.SelectFunction != group.selectFunction {
					t.Fatalf("unexpected DBAL answer for %q", name)
				}
				n++
			}
		}
		for _, name := range []string{"", "prepare_", "bindParam", "fetchOne", "fetchall", "execute"} {
			if row, ok := PHPDoctrineDBALMethods.Get(name); ok || row != (PHPDoctrineDBALMethod{}) {
				t.Fatalf("unexpected DBAL method %q", name)
			}
		}
	})
	if allocs != 0 || n != 12 || len(PHPDoctrineDBALMethods.Names()) != n {
		t.Fatalf("got %d names, %g allocations", n, allocs)
	}
}

// TestPHPDoctrineORMMethods distinguishes equal return types reached
// through different receivers and checks exact startup membership.
func TestPHPDoctrineORMMethods(t *testing.T) {
	groups := []struct {
		keys []string
		want PHPDoctrineORMMethod
	}{
		{[]string{"getmanager"}, PHPDoctrineORMMethod{Operation: PHPORMRegistryManager}},
		{[]string{"getentitymanager"}, PHPDoctrineORMMethod{Operation: PHPORMRepositoryManager}},
		{[]string{"getrepository"}, PHPDoctrineORMMethod{Operation: PHPORMRepository}},
		{[]string{"getconnection"}, PHPDoctrineORMMethod{Operation: PHPORMConnection}},
		{[]string{"createquerybuilder"}, PHPDoctrineORMMethod{Operation: PHPORMBuilder}},
		{[]string{"getquery"}, PHPDoctrineORMMethod{Operation: PHPORMBuilderQuery}},
		{[]string{"createnativequery", "createquery"}, PHPDoctrineORMMethod{Operation: PHPORMNewQuery, SelectFunction: true}},
		{[]string{"setsql", "setdql"}, PHPDoctrineORMMethod{Operation: PHPORMText, SelectFunction: true}},
		{[]string{"getresult", "getarrayresult", "execute", "toiterable"}, PHPDoctrineORMMethod{Operation: PHPORMMany}},
		{[]string{"getsingleresult", "getoneornullresult"}, PHPDoctrineORMMethod{Operation: PHPORMOne}},
		{[]string{"getsinglescalarresult", "getscalarresult", "getsinglecolumnresult"}, PHPDoctrineORMMethod{Operation: PHPORMScalar}},
		{[]string{"setparameters"}, PHPDoctrineORMMethod{Operation: PHPORMParameters}},
		{[]string{"setparameter"}, PHPDoctrineORMMethod{Operation: PHPORMParameter}},
	}
	n := 0
	allocations := testing.AllocsPerRun(1000, func() {
		n = 0
		for _, g := range groups {
			for _, key := range g.keys {
				row, ok := PHPDoctrineORMMethods.Get(key)
				if !ok || row != g.want {
					t.Fatalf("unexpected answer for %q", key)
				}
				n++
			}
		}
		for _, key := range []string{"", "find", "getQuery", "getquery_", "setparam", "executequery", "setmaxresults", "where"} {
			if row, ok := PHPDoctrineORMMethods.Get(key); ok || row != (PHPDoctrineORMMethod{}) {
				t.Fatalf("unexpected answer for %q", key)
			}
		}
	})
	if n != 21 || allocations != 0 {
		t.Errorf("got %d keys and %v allocations", n, allocations)
	}
}

// TestPHPDoctrineFinders checks the exact and prefix roles independently,
// including misses in one role that succeed in the other.
func TestPHPDoctrineFinders(t *testing.T) {
	exact := map[string]PHPDoctrineFinder{
		"find":      {Operation: PHPFinderID},
		"findall":   {Operation: PHPFinderAll, Many: true},
		"findby":    {Operation: PHPFinderBy, Many: true},
		"findoneby": {Operation: PHPFinderBy},
		"count":     {Operation: PHPFinderCount},
	}
	magic := map[string]PHPDoctrineMagicFinder{
		"findby":    {Operation: PHPFinderBy, Many: true},
		"findoneby": {Operation: PHPFinderBy},
	}
	if len(PHPDoctrineFinders.Names()) != len(exact) || len(PHPDoctrineMagicFinders.Names()) != len(magic) {
		t.Fatal("unexpected finder count")
	}
	if PHPDoctrineFind != "find" || PHPDoctrineFindBy != "findby" || PHPDoctrineFindOneBy != "findoneby" {
		t.Fatal("unexpected finder keys")
	}
	names := []string{"find", "findall", "findby", "findoneby", "count", "findbycode", "findonebycode", "findBy", "Find", "findx", ""}
	if a := testing.AllocsPerRun(100, func() {
		for _, name := range names {
			want, exists := exact[name]
			if got, ok := PHPDoctrineFinders.Get(name); ok != exists || got != want || ok && got.Operation == 0 {
				t.Fatalf("wrong exact answer for %q", name)
			}
			prefix, exists := magic[name]
			if got, ok := PHPDoctrineMagicFinders.Get(name); ok != exists || got != prefix || ok && got.Operation == 0 {
				t.Fatalf("wrong prefix answer for %q", name)
			}
		}
	}); a != 0 {
		t.Fatalf("finder allocations %g", a)
	}
}

// TestPHPDoctrineReceivers checks all four roles and their unrelated misses.
func TestPHPDoctrineReceivers(t *testing.T) {
	classes := map[string]PHPDoctrineReceiver{
		`doctrine\dbal\connection`:             {Handle: "doctrine_connection"},
		`doctrine\orm\entitymanager`:           {Handle: "doctrine_manager", EntityManager: true},
		`doctrine\orm\entitymanagerinterface`:  {Handle: "doctrine_manager", EntityManager: true},
		`doctrine\persistence\objectmanager`:   {Handle: "doctrine_manager"},
		`doctrine\persistence\managerregistry`: {Handle: "doctrine_registry"},
	}
	bases := map[string]bool{`doctrine\orm\entityrepository`: true, `doctrine\bundle\doctrinebundle\repository\serviceentityrepository`: true}
	actions := map[string]PHPDoctrineStorageOperation{"persist": PHPDoctrinePersist, "flush": PHPDoctrineFlush, "remove": PHPDoctrineRemove}
	if PHPDoctrineManagerClass != `Doctrine\ORM\EntityManagerInterface` || PHPDoctrineConnectionClass != `Doctrine\DBAL\Connection` {
		t.Fatal("changed class spelling")
	}
	if len(PHPDoctrineReceivers.Names()) != len(classes) || len(PHPDoctrineRepositoryBases.Names()) != len(bases) ||
		len(PHPDoctrineManagerProperties.Names()) != 1 || len(PHPDoctrineStorageMethods.Names()) != len(actions) {
		t.Fatal("unexpected key count")
	}
	keys := []string{"", "_em", "_EM", "_em2", "Persist", "Flush", "Remove", `Doctrine\ORM\EntityManager`, `\doctrine\orm\entitymanager`, `Doctrine\ORM\EntityRepository`}
	for name := range classes {
		keys = append(keys, name)
	}
	for name := range bases {
		keys = append(keys, name)
	}
	for name := range actions {
		keys = append(keys, name)
	}
	if n := testing.AllocsPerRun(100, func() {
		for _, key := range keys {
			want, exists := classes[key]
			if row, ok := PHPDoctrineReceivers.Get(key); ok != exists || row != want {
				t.Fatalf("receiver %q gave %+v, %v", key, row, ok)
			}
			if _, ok := PHPDoctrineRepositoryBases.Get(key); ok != bases[key] {
				t.Fatalf("base %q gave %v", key, ok)
			}
			if _, ok := PHPDoctrineManagerProperties.Get(key); ok != (key == "_em") {
				t.Fatalf("property %q gave %v", key, ok)
			}
			action, found := actions[key]
			if row, ok := PHPDoctrineStorageMethods.Get(key); ok != found || row.Operation != action || ok && action == 0 {
				t.Fatalf("method %q gave %+v, %v", key, row, ok)
			}
		}
	}); n != 0 {
		t.Fatalf("receiver lookup allocations %g", n)
	}
}

func TestPHPMailMethods(t *testing.T) {
	want := map[string]PHPMailMethod{
		"addbcc": PHPMailRecipient, "addcc": PHPMailRecipient, "addto": PHPMailRecipient,
		"bcc": PHPMailRecipient, "cc": PHPMailRecipient, "to": PHPMailRecipient,
		"context": PHPMailContent, "html": PHPMailContent, "subject": PHPMailContent, "text": PHPMailContent,
	}
	if got := len(PHPMailMethods.Names()); got != len(want) {
		t.Fatalf("got %d methods, want %d", got, len(want))
	}
	for key, expected := range want {
		if row, ok := PHPMailMethods.Get(key); !ok || row != expected {
			t.Errorf("wrong destination for %q: %+v, %t", key, row, ok)
		}
	}
	for _, key := range []string{"", "To", "addCc", "BCC", "Subject", " send", "message", "htmlTemplate", "contextual", "to ", "send"} {
		if row, ok := PHPMailMethods.Get(key); ok || row != 0 {
			t.Errorf("unexpected answer for %q", key)
		}
	}
	keys := []string{"to", "addbcc", "html", "context", "other", ""}
	hits := 0
	allocs := testing.AllocsPerRun(1000, func() {
		hits = 0
		for _, key := range keys {
			if _, ok := PHPMailMethods.Get(key); ok {
				hits++
			}
		}
	})
	if hits != 4 || allocs != 0 {
		t.Errorf("%d hits, %g allocations", hits, allocs)
	}
}

func TestPHPInvocationMethods(t *testing.T) {
	want := []string{"__invoke", "handle", "process"}
	keys := PHPInvocationMethods.Names()
	if len(keys) != len(want) {
		t.Fatalf("got %v, want %v", keys, want)
	}
	seen := make([]bool, len(want))
	for _, key := range keys {
		pos, ok := PHPInvocationMethods.Get(key)
		if !ok || int(pos) >= len(want) || seen[pos] {
			t.Fatalf("invalid position %d for %q, present %t", pos, key, ok)
		}
		seen[pos] = true
		if key != want[pos] {
			t.Errorf("position %d has %q, want %q", pos, key, want[pos])
		}
	}
	for _, key := range []string{"", "invoke", "__INVOKE", "Handle", "handle ", "handler", "Process", "processes"} {
		if _, ok := PHPInvocationMethods.Get(key); ok {
			t.Errorf("unexpected match for %q", key)
		}
	}
	probes := append(keys, "other")
	hits := 0
	allocs := testing.AllocsPerRun(1000, func() {
		hits = 0
		for _, key := range probes {
			if _, ok := PHPInvocationMethods.Get(key); ok {
				hits++
			}
		}
	})
	if hits != len(want) || allocs != 0 {
		t.Errorf("%d hits, %g allocations", hits, allocs)
	}
}

func TestPHPSymfonyRequestProperties(t *testing.T) {
	// Swapping two constants preserves membership. Check each meaning separately.
	for _, tc := range []struct{ key, spelling string }{
		{PHPSymfonyPropertyQuery, "query"},
		{PHPSymfonyPropertyRequest, "request"},
		{PHPSymfonyPropertyAttributes, "attributes"},
		{PHPSymfonyPropertyCookies, "cookies"},
		{PHPSymfonyPropertyHeaders, "headers"},
		{PHPSymfonyPropertyFiles, "files"},
		{PHPSymfonyPropertyServer, "server"},
	} {
		if tc.key != tc.spelling {
			t.Errorf("property %q, want %q", tc.key, tc.spelling)
		}
	}
	want := []string{"attributes", "cookies", "files", "headers", "query", "request", "server"}
	if got := phpSymfonyRequestProperties.Names(); !slices.Equal(got, want) {
		t.Fatalf("request properties %q, want %q", got, want)
	}
	for _, tc := range []struct {
		names []string
		hit   bool
	}{
		{want, true},
		{[]string{"", "body", "Query", "request ", "getPayload", "headersOnly"}, false},
	} {
		for _, name := range tc.names {
			var ok bool
			allocs := testing.AllocsPerRun(1000, func() {
				_, ok = phpSymfonyRequestProperties.Get(name)
			})
			if ok != tc.hit || allocs != 0 {
				t.Errorf("%q found %v, want %v, allocations %g", name, ok, tc.hit, allocs)
			}
		}
	}
}

func TestPHPAccountSourceLookup(t *testing.T) {
	want := map[string]PHPSecretSource{
		"random_bytes": PHPSecretBytes, "openssl_random_pseudo_bytes": PHPSecretBytes,
		"random_int": PHPSecretInterval,
		"uniqid":     PHPSecretWeak, "mt_rand": PHPSecretWeak, "rand": PHPSecretWeak,
		"lcg_value": PHPSecretWeak, "microtime": PHPSecretWeak, "time": PHPSecretWeak,
	}
	if names := PHPSecretSources.Names(); len(names) != len(want) {
		t.Fatalf("registered %q, want %d names", names, len(want))
	}
	for name, source := range want {
		if got, ok := PHPSecretSources.Get(name); !ok || got != source || got == 0 {
			t.Errorf("%q returned %v, %v, want %v, true", name, got, ok, source)
		}
	}
	for _, name := range []string{"", "TIME", "\\rand", "random_ints", "mail", "md5"} {
		if got, ok := PHPSecretSources.Get(name); ok || got != 0 {
			t.Errorf("%q returned %v, %v, want a miss", name, got, ok)
		}
	}
	hits := 0
	allocs := testing.AllocsPerRun(1000, func() {
		hits = 0
		for _, name := range []string{"random_bytes", "random_int", "time", "other"} {
			if _, ok := PHPSecretSources.Get(name); ok {
				hits++
			}
		}
	})
	if allocs != 0 || hits != 3 {
		t.Fatalf("got %g allocations and %d hits, want zero allocations and three hits", allocs, hits)
	}
}
