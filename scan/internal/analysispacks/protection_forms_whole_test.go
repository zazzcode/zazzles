package analysispacks

import "testing"

// TestWholeRead pins the allow-list of value shapes in both directions.
func TestWholeRead(t *testing.T) {
	for expr, want := range map[string]bool{
		"q": true, "req.query.q": true, "req.query['q']": true, "req?.body?.name": true, "req.get('host')": true,
		"searchParams.get('q')": true, "new URLSearchParams(location.search).get('q')": true,
		"new URL(request.url).searchParams.get('name')": true, "await req.body": true, "String(req.query.q)": true,
		"req.query.q.trim()": true, "(req.query.q ?? 'guest')": true, "q || ''": true,
		"T.replace('VALUE', q)": false, "'<a>' + q": false, "`${q}`": false, "q || '<b>'": false, "q ?? other": false,
		"[q].join('')": false, "fmt(q)": false, "q.concat('x')": false, "cond ? q : ''": false, "{ q }": false,
		"q || \"a=b\"": false, "q, x": false, "req.get(name)": false,
	} {
		if _, got := wholeRead(expr); got != want {
			t.Errorf("wholeRead(%q) = %v, want %v", expr, got, want)
		}
	}
}
