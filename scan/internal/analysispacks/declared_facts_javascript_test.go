package analysispacks

import (
	"slices"
	"testing"
)

// TestNodeModuleNames holds the three names that a record shows to the spellings of the
// modules: each is a row, with node: and without it, and "fs/promises" is the promises object
// in both forms. TestDeclaredFactsCount holds the number of the rows.
func TestNodeModuleNames(t *testing.T) {
	for _, prefix := range []string{"", "node:"} {
		if _, ok := NodeCommandModules.Get(prefix + NodeChildProcess); !ok {
			t.Errorf("%s%s is no row", prefix, NodeChildProcess)
		}
		if row, ok := NodeFSModules.Get(prefix + NodeFS); !ok || row.Promises {
			t.Errorf("%s%s: row %+v, found %v", prefix, NodeFS, row, ok)
		}
		if row, ok := NodeFSModules.Get(prefix + NodeFSPromises); !ok || !row.Promises {
			t.Errorf("%s%s: row %+v, found %v", prefix, NodeFSPromises, row, ok)
		}
	}
	for _, name := range NodeFSCalls.Names() {
		if row, _ := NodeFSCalls.Get(name); row.Role != "read" && row.Role != "write" && row.Role != "delete" {
			t.Errorf("%s: the role %q is not read, write or delete", name, row.Role)
		}
	}
}

// TestNodeLookupAllocatesNothing fails when a lookup of a module or of a member allocates:
// the reader asks for every call with a member of the scanned code.
func TestNodeLookupAllocatesNothing(t *testing.T) {
	names := []string{"execFileSync", "readFile", "node:fs/promises", "node:child_process", "query", ""}
	found := 0
	allocations := testing.AllocsPerRun(1000, func() {
		for _, name := range names {
			if _, ok := NodeCommandCalls.Get(name); ok {
				found++
			}
			if _, ok := NodeFSCalls.Get(name); ok {
				found++
			}
			if _, ok := NodeFSModules.Get(name); ok {
				found++
			}
			if _, ok := NodeCommandModules.Get(name); ok {
				found++
			}
		}
	})
	if allocations != 0 {
		t.Errorf("a lookup allocates %v times, want 0", allocations)
	}
	if found == 0 {
		t.Error("no name was found")
	}
}

// BenchmarkNodeLookup measures the two lookups that the reader makes for a call with a
// member: one that finds a row and one that finds none. BenchmarkNodeReaderMapLookup is the
// same on a plain map, as the reader had it before.
func BenchmarkNodeLookup(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		NodeFSCalls.Get("createReadStream")
		NodeCommandCalls.Get("findOne")
	}
}

func BenchmarkNodeReaderMapLookup(b *testing.B) {
	files, commands := map[string]NodeFSCall{}, map[string]NodeCommandCall{}
	for _, name := range NodeFSCalls.Names() {
		files[name], _ = NodeFSCalls.Get(name)
	}
	for _, name := range NodeCommandCalls.Names() {
		commands[name], _ = NodeCommandCalls.Get(name)
	}
	b.ReportAllocs()
	for b.Loop() {
		_, _ = files["createReadStream"]
		_, _ = commands["findOne"]
	}
}

// TestJSIndependentLookupAllocatesNothing covers a hit, a wrong receiver
// and a missing method in a single pass through the table.
func TestJSIndependentLookupAllocatesNothing(t *testing.T) {
	calls := []struct{ receiver, method string }{
		{"builtin:Date", "now"},
		{"builtin:Date#instance", "now"},
		{"builtin:Date", "missing"},
	}
	hits := 0
	allocations := testing.AllocsPerRun(1000, func() {
		hits = 0
		for _, c := range calls {
			if r, ok := JSIndependentResults.Get(c.method); ok && r.Receiver == c.receiver {
				hits++
			}
		}
	})
	if allocations != 0 || hits != 1 {
		t.Errorf("got %v allocations and %d hits, want zero allocations and one hit", allocations, hits)
	}
}

// TestJSFinderLookupAllocatesNothing covers a hit and a miss in each
// table, including the dot that distinguishes a suffix from a bare name.
func TestJSFinderLookupAllocatesNothing(t *testing.T) {
	n := testing.AllocsPerRun(1000, func() {
		row, model := JSModelReads.Get("findOne")
		_, wrongModel := JSModelReads.Get("find")
		_, account := JSAccountFinders.Get("find")
		_, wrongAccount := JSAccountFinders.Get("findById")
		_, suffix := JSSequelizeFinderSuffixes.Get(".findOrCreate")
		_, bare := JSSequelizeFinderSuffixes.Get("findOrCreate")
		if !model || !row.Sequelize || !row.Mongoose || wrongModel || !account || wrongAccount || !suffix || bare {
			t.Fatal("finder membership changed")
		}
	})
	if n != 0 {
		t.Errorf("finder lookups allocated %v times, want zero", n)
	}
}

// TestJSStoreLookupAllocatesNothing checks both fields and exact import paths.
func TestJSStoreLookupAllocatesNothing(t *testing.T) {
	n := testing.AllocsPerRun(1000, func() {
		row, ok := JSStorePackages.Get("mongodb")
		if !ok || row.Kind != "nosql_query_candidate" || row.Contract != "mongodb-document-query-v1" {
			t.Fatalf("database package lookup = %+v, %t", row, ok)
		}
		for _, name := range []string{"", "MongoDB", "mongodb/client", "other"} {
			if _, found := JSStorePackages.Get(name); found {
				t.Fatalf("unexpected package %q", name)
			}
		}
	})
	if n != 0 {
		t.Errorf("database package lookups allocated %v times, want zero", n)
	}
}

// TestJSPrismaLookupAllocatesNothing checks hits and misses in both directions.
func TestJSPrismaLookupAllocatesNothing(t *testing.T) {
	n := testing.AllocsPerRun(1000, func() {
		_, raw := JSPrismaRawMethods.Get("$executeRawUnsafe")
		_, notRaw := JSPrismaRawMethods.Get("findUnique")
		_, filter := JSPrismaFilterMethods.Get("findUnique")
		_, notFilter := JSPrismaFilterMethods.Get("$executeRawUnsafe")
		if !raw || notRaw || !filter || notFilter {
			t.Fatal("Prisma client and model membership changed")
		}
	})
	if n != 0 {
		t.Errorf("Prisma table lookups allocated %v times, want zero", n)
	}
}

// TestJSWriteLookupAllocatesNothing checks both memberships and the zero row.
func TestJSWriteLookupAllocatesNothing(t *testing.T) {
	n := testing.AllocsPerRun(1000, func() {
		row, found := JSModelWrites.Get("save")
		missing, other := JSModelWrites.Get("updateOne")
		_, document := JSDocumentUpdates.Get("updateOne")
		_, absent := JSDocumentUpdates.Get("save")
		if !found || row != (JSModelWrite{Instance: "update"}) || other || missing != (JSModelWrite{}) || !document || absent {
			t.Fatal("model write and document memberships changed")
		}
	})
	if n != 0 {
		t.Errorf("write table lookups allocated %v times, want zero", n)
	}
}

// TestJSSQLLookupAllocatesNothing checks an exact match and a case miss.
func TestJSSQLLookupAllocatesNothing(t *testing.T) {
	n := testing.AllocsPerRun(1000, func() {
		_, hit := JSSQLMethods.Get("execute")
		_, miss := JSSQLMethods.Get("Execute")
		if !hit || miss {
			t.Fatal("SQL method membership changed")
		}
	})
	if n != 0 {
		t.Errorf("SQL method lookups allocated %v times, want zero", n)
	}
}

func TestJSAxiosURLMethodLookup(t *testing.T) {
	keys := []string{"delete", "get", "head", "options", "patch", "post", "put"}
	if got := JSAxiosURLMethods.Names(); !slices.Equal(got, keys) {
		t.Errorf("Axios URL methods %q, want %q", got, keys)
	}
	for _, name := range append(keys, "", "GET", "get ", "axios.get", "postForm", "request", "del", "all", "use") {
		want := slices.Contains(keys, name)
		if _, ok := JSAxiosURLMethods.Get(name); ok != want {
			t.Errorf("%q membership = %t, want %t", name, ok, want)
		}
		if n := testing.AllocsPerRun(100, func() { JSAxiosURLMethods.Get(name) }); n != 0 {
			t.Errorf("%q lookup made %v allocations", name, n)
		}
	}
}

// TestNodeProcessStateLookup uses independent names to catch same-size substitutions.
func TestNodeProcessStateLookup(t *testing.T) {
	keys := []string{"cpuUsage", "memoryUsage", "resourceUsage"}
	if got := NodeProcessStateCalls.Names(); !slices.Equal(got, keys) {
		t.Errorf("process state methods %q, want %q", got, keys)
	}
	for _, name := range append(keys, "", "CpuUsage", "process.cpuUsage", "other", "metrics", "versions", "exit") {
		if _, ok := NodeProcessStateCalls.Get(name); ok != slices.Contains(keys, name) {
			t.Errorf("unexpected membership for %q: %t", name, ok)
		}
		if n := testing.AllocsPerRun(100, func() { NodeProcessStateCalls.Get(name) }); n != 0 {
			t.Errorf("%q lookup made %v allocations", name, n)
		}
	}
}

func TestJSExitLookup(t *testing.T) {
	if NodeProcess != "process" || NextNavigation != "next/navigation" {
		t.Errorf("unexpected bindings %q and %q", NodeProcess, NextNavigation)
	}
	checkJSExitLookup(t, NodeProcessExits, []string{"exit"})
	checkJSExitLookup(t, JSNextNavigationExits, []string{"forbidden", "notFound", "permanentRedirect", "redirect", "unauthorized"})
	checkJSExitLookup(t, JSNextNavigationRedirects, []string{"permanentRedirect", "redirect"})
}

func checkJSExitLookup[T any](t *testing.T, table *Table[T], want []string) {
	t.Helper()
	if got := table.Names(); !slices.Equal(got, want) {
		t.Errorf("names = %q, want %q", got, want)
	}
	keys := []string{"", "process.exit", "exit", "Exit", "redirect", "Redirect", "notFound", "forbidden", "unauthorized", "permanentRedirect", "usePathname", "missing"}
	for _, key := range keys {
		if _, ok := table.Get(key); ok != slices.Contains(want, key) {
			t.Errorf("unexpected membership for %q in %q", key, want)
		}
	}
	hits := 0
	allocs := testing.AllocsPerRun(1000, func() {
		hits = 0
		for _, key := range keys {
			if _, ok := table.Get(key); ok {
				hits++
			}
		}
	})
	if hits != len(want) || allocs != 0 {
		t.Errorf("lookup for %q got %d hits and %g allocations, want %d and zero", want, hits, allocs, len(want))
	}
}

// TestJSReceiverWriteLookup keeps the exact positive set independent of the
// read list. A miss such as sort must stay a miss even if it can change an array.
func TestJSReceiverWriteLookup(t *testing.T) {
	want := []string{"add", "clear", "copyWithin", "delete", "fill", "pop", "push", "set", "shift", "splice", "unshift"}
	if got := JSReceiverWrites.Names(); !slices.Equal(got, want) {
		t.Errorf("receiver writes = %q, want %q", got, want)
	}
	for _, name := range append(want, "", "sort", "includes", "copywithin", "Push", "pushAll", "rows.push", "Object.assign") {
		if _, ok := JSReceiverWrites.Get(name); ok != slices.Contains(want, name) {
			t.Errorf("membership of %q = %t", name, ok)
		}
		if n := testing.AllocsPerRun(100, func() { JSReceiverWrites.Get(name) }); n != 0 {
			t.Errorf("lookup of %q allocated %g times, want zero", name, n)
		}
	}
}

// TestJSReceiverReadLookup checks exact names and misses together because both paths
// run as the reader builds its write cache.
func TestJSReceiverReadLookup(t *testing.T) {
	want := []string{
		"at", "concat", "entries", "every", "filter", "find", "flat", "flatMap", "forEach",
		"includes", "indexOf", "join", "keys", "map", "reduce", "slice", "some", "values",
	}
	if got := JSReceiverReads.Names(); !slices.Equal(got, want) {
		t.Errorf("receiver names = %q, want %q", got, want)
	}
	misses := []string{"", "Map", "indexof", "sort", "reduceRight", "push", "mapMore", "rows.map"}
	allocs := testing.AllocsPerRun(1000, func() {
		for _, name := range want {
			if _, ok := JSReceiverReads.Get(name); !ok {
				t.Fatalf("missing %q", name)
			}
		}
		for _, name := range misses {
			if _, ok := JSReceiverReads.Get(name); ok {
				t.Fatalf("unexpected hit for %q", name)
			}
		}
	})
	if allocs != 0 {
		t.Errorf("lookups allocated %g times, want zero", allocs)
	}
}

// TestJSCallbackLookup checks hits and misses together because both paths must avoid
// allocating.
func TestJSCallbackLookup(t *testing.T) {
	want := []string{
		"Promise", "catch", "every", "filter", "finally", "find", "findIndex", "findLast", "findLastIndex",
		"flatMap", "forEach", "from", "map", "nextTick", "queueMicrotask", "reduce", "reduceRight",
		"replace", "replaceAll", "setImmediate", "setInterval", "setTimeout", "some", "sort", "then", "toSorted",
	}
	if got := JSCallbacks.Names(); !slices.Equal(got, want) {
		t.Errorf("callback names = %q, want %q", got, want)
	}
	misses := []string{"", "promise", "Map", "at", "push", "slice", "thenOne", "rows.map", "window.setTimeout"}
	allocs := testing.AllocsPerRun(1000, func() {
		for _, name := range want {
			if _, ok := JSCallbacks.Get(name); !ok {
				t.Fatalf("missing %q", name)
			}
		}
		for _, name := range misses {
			if _, ok := JSCallbacks.Get(name); ok {
				t.Fatalf("unexpected hit for %q", name)
			}
		}
	})
	if allocs != 0 {
		t.Errorf("lookups allocated %g times, want zero", allocs)
	}
}

// TestJSLogMethodRows checks all three memberships independently of
// the reader. Swapping two constants must fail even if the names agree.
func TestJSLogMethodRows(t *testing.T) {
	shared := []string{JSLogDebug, JSLogError, JSLogInfo, JSLogSilly, JSLogVerbose, JSLogWarn}
	if !slices.Equal(shared, []string{"debug", "error", "info", "silly", "verbose", "warn"}) {
		t.Errorf("middleware constants = %q", shared)
	}
	keys := []string{"debug", "error", "fatal", "http", "info", "log", "silly", "trace", "verbose", "warn"}
	if got := JSLogMethods.Names(); !slices.Equal(got, keys) {
		t.Errorf("logger methods = %q, want %q", got, keys)
	}
	for _, name := range append(keys, "", "Info", "console.log", "createLogger", "trace ", "other") {
		want := JSLogMethod{
			Console: slices.Contains([]string{"log", "info", "warn", "error", "debug", "trace"}, name),
			Winston: slices.Contains([]string{"log", "info", "warn", "error", "debug", "verbose", "silly", "http"}, name),
			Pino:    slices.Contains([]string{"trace", "debug", "info", "warn", "error", "fatal"}, name),
		}
		present := slices.Contains(keys, name)
		if got, ok := JSLogMethods.Get(name); got != want || ok != present {
			t.Errorf("%q = %+v, %t, want %+v, %t", name, got, ok, want, present)
		}
		if n := testing.AllocsPerRun(100, func() { JSLogMethods.Get(name) }); n != 0 {
			t.Errorf("%q lookup made %v allocations", name, n)
		}
	}
}

func TestJSExpressVerbs(t *testing.T) {
	want := map[string]string{
		"get": "GET", "post": "POST", "put": "PUT", "patch": "PATCH",
		"delete": "DELETE", "del": "DELETE", "head": "HEAD", "options": "OPTIONS",
		"all": "ALL", "use": "USE",
	}
	keys := []string{"all", "del", "delete", "get", "head", "options", "patch", "post", "put", "use"}
	if JSExpressUse != "use" {
		t.Errorf("path exception = %q, want use", JSExpressUse)
	}
	if got := JSExpressVerbs.Names(); !slices.Equal(got, keys) {
		t.Errorf("verbs %q, want %q", got, keys)
	}
	for _, key := range append(keys, "", "GET", "Post", "trace", "use ", "'get'", "route", "*") {
		method, present := want[key]
		if v, ok := JSExpressVerbs.Get(key); v.Method != method || ok != present {
			t.Errorf("%q = %q, %t, want %q, %t", key, v.Method, ok, method, present)
		}
		if n := testing.AllocsPerRun(100, func() { JSExpressVerbs.Get(key) }); n != 0 {
			t.Errorf("%q lookup made %v allocations", key, n)
		}
	}
}

func TestJSNextMethods(t *testing.T) {
	want := map[string]JSNextMethod{"GET": 0, "HEAD": 1, "POST": 2, "PUT": 3, "PATCH": 4, "DELETE": 5, "OPTIONS": 6}
	keys := []string{"DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"}
	if got := JSNextMethods.Names(); !slices.Equal(got, keys) {
		t.Errorf("method names %q, want %q", got, keys)
	}
	for _, name := range append(keys, "get", "GET ", "DEL", "ALL", "TRACE", "default", "") {
		rank, present := want[name]
		if pos, ok := JSNextMethods.Get(name); pos != rank || ok != present {
			t.Errorf("%q = %d, %t, want %d, %t", name, pos, ok, rank, present)
		}
		if n := testing.AllocsPerRun(100, func() { JSNextMethods.Get(name) }); n != 0 {
			t.Errorf("%q lookup made %v allocations", name, n)
		}
	}
}

func TestJSLogOptions(t *testing.T) {
	if JSLogTransport != "transport" {
		t.Errorf("Pino member = %q, want transport", JSLogTransport)
	}
	keys := []string{"enabled", "exceptionHandlers", "exitOnError", "format", "level", "levels", "rejectionHandlers", "silent", "timestamp", "transport", "transports"}
	if got := JSLogOptions.Names(); !slices.Equal(got, keys) {
		t.Errorf("logger options = %q, want %q", got, keys)
	}
	for _, name := range append(keys, "", "Level", "levelName", "destination", "pino.transport", "transport ", "base") {
		var found bool
		allocs := testing.AllocsPerRun(100, func() { _, found = JSLogOptions.Get(name) })
		if found != slices.Contains(keys, name) || allocs != 0 {
			t.Errorf("option %q found %t, allocations %v", name, found, allocs)
		}
	}
}

func TestJSMorganFormats(t *testing.T) {
	keys := []string{"combined", "common", "dev", "short", "tiny"}
	if got := JSMorganFormats.Names(); !slices.Equal(got, keys) {
		t.Errorf("Morgan formats = %q, want %q", got, keys)
	}
	for _, name := range append(keys, "", "Dev", "tinylog", ":url", "morgan.common") {
		var found bool
		allocs := testing.AllocsPerRun(100, func() { _, found = JSMorganFormats.Get(name) })
		if found != slices.Contains(keys, name) || allocs != 0 {
			t.Errorf("format %q found %t, allocations %v", name, found, allocs)
		}
	}
}

func TestJSWebCollectionMethods(t *testing.T) {
	keys := []string{"entries", "forEach", "get", "getAll", "getSetCookie", "has", "keys", "toString", "values"}
	shared := []string{JSWebEntries, JSForEach, JSWebGet, JSWebGetAll, JSWebGetSetCookie, JSWebHas, JSWebKeys, JSWebToString, JSWebValues}
	if !slices.Equal(shared, keys) {
		t.Errorf("shared spellings = %q, want %q", shared, keys)
	}

	if got := jsWebCollectionMethods.Names(); !slices.Equal(got, keys) {
		t.Errorf("request collection methods = %q, want %q", got, keys)
	}
	for _, name := range append(keys, "", "GET", "getAllKeys", "get ", "headers.get", "getSetCookies", "slice") {
		var found bool
		allocs := testing.AllocsPerRun(100, func() { _, found = jsWebCollectionMethods.Get(name) })
		if found != slices.Contains(keys, name) || allocs != 0 {
			t.Errorf("%q found %t, allocations %v", name, found, allocs)
		}
	}
}

// The reader recognizes a form promise before it reaches the method check.
// Keep request.formData in the inventory even when the earlier check wins.
func TestJSWebAwaitables(t *testing.T) {
	keys := []string{
		"formEntry.arrayBuffer",
		"formEntry.bytes",
		"formEntry.text",
		"request.arrayBuffer",
		"request.blob",
		"request.bytes",
		"request.formData",
		"request.json",
		"request.text",
	}
	shared := []string{
		JSWebAwaitFormEntryArrayBuffer,
		JSWebAwaitFormEntryBytes,
		JSWebAwaitFormEntryText,
		JSWebAwaitRequestArrayBuffer,
		JSWebAwaitRequestBlob,
		JSWebAwaitRequestBytes,
		JSWebAwaitRequestFormData,
		JSWebAwaitRequestJSON,
		JSWebAwaitRequestText,
	}
	if !slices.Equal(shared, keys) {
		t.Errorf("shared spellings = %q, want %q", shared, keys)
	}

	if got := jsWebAwaitables.Names(); !slices.Equal(got, keys) {
		t.Errorf("awaited methods = %q, want %q", got, keys)
	}
	for _, name := range append(keys, "", "text", "request.Text", "request.text ", "request.clone",
		"formEntry.json", "formEntry.stream", "formEntry.slice", "fetchedResponse.text") {
		var found bool
		allocs := testing.AllocsPerRun(100, func() { _, found = jsWebAwaitables.Get(name) })
		if found != slices.Contains(keys, name) || allocs != 0 {
			t.Errorf("%q found %t, allocations %v", name, found, allocs)
		}
	}
}

func TestJSUploadClientFields(t *testing.T) {
	names := []string{"mimetype", "originalname"}
	if got := []string{JSUploadMIMEType, JSUploadOriginalName}; !slices.Equal(got, names) {
		t.Errorf("field spellings = %q, want %q", got, names)
	}
	if got := jsUploadClientFields.Names(); !slices.Equal(got, names) {
		t.Errorf("registered fields = %q, want %q", got, names)
	}
	for _, key := range append(names, "", "originalName", "mimeType", "name", "filename", "file.originalname", "mimetype ") {
		var found bool
		allocs := testing.AllocsPerRun(100, func() { _, found = jsUploadClientFields.Get(key) })
		if found != slices.Contains(names, key) || allocs != 0 {
			t.Errorf("%q found %t, allocations %v", key, found, allocs)
		}
	}
}

func TestJSBuiltinObjectLookup(t *testing.T) {
	want := []string{"Array", "Date", "JSON", "Math", "Number", "Object", "String"}
	if got := JSBuiltinObjects.Names(); !slices.Equal(got, want) {
		t.Fatalf("builtin objects %q, want %q", got, want)
	}
	for _, name := range append(want, "Boolean", "Infinity", "NaN", "Promise", "date", "builtin:Date", "") {
		var found bool
		allocs := testing.AllocsPerRun(100, func() { _, found = JSBuiltinObjects.Get(name) })
		if found != slices.Contains(want, name) || allocs != 0 {
			t.Errorf("%q found %v, allocations %g", name, found, allocs)
		}
	}
}

func TestJSSummaryGlobalLookup(t *testing.T) {
	want := []string{"Array", "Boolean", "Date", "Infinity", "JSON", "Math", "NaN", "Number", "Object", "String"}
	if got := JSSummaryGlobals.Names(); !slices.Equal(got, want) {
		t.Fatalf("summary globals %q, want %q", got, want)
	}
	for _, name := range append(want, "Promise", "console", "math", "InfinityValue", "Math.PI", "") {
		var found bool
		allocs := testing.AllocsPerRun(100, func() { _, found = JSSummaryGlobals.Get(name) })
		if found != slices.Contains(want, name) || allocs != 0 {
			t.Errorf("%q found %v, allocations %g", name, found, allocs)
		}
	}
}

func TestJSPageGlobalLookup(t *testing.T) {
	want := []string{
		"Array", "BigInt", "Boolean", "Buffer", "Date", "Error", "Intl", "JSON",
		"Map", "Math", "Number", "Object", "Promise", "Reflect", "RegExp", "Set",
		"String", "Symbol", "URL", "URLSearchParams", "WeakMap", "console", "encodeURI",
		"encodeURIComponent", "escape", "fetch", "parseFloat", "parseInt", "process",
		"require", "setTimeout", "structuredClone",
	}
	if got := JSPageGlobals.Names(); !slices.Equal(got, want) {
		t.Fatalf("page globals %q, want %q", got, want)
	}
	for _, name := range append(want, "Infinity", "NaN", "map", "url", "URLSearchParam", "Buffer.from", "") {
		var found bool
		allocs := testing.AllocsPerRun(100, func() { _, found = JSPageGlobals.Get(name) })
		if found != slices.Contains(want, name) || allocs != 0 {
			t.Errorf("%q found %v, allocations %g", name, found, allocs)
		}
	}
}
