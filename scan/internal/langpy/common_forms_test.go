package langpy

import (
	"fmt"
	"sort"
	"testing"
)

// TestRequestPartsInLogs: in a route of a framework found by its form, a whole part of
// the request in a log is every field of it; one field of it is one field, also when its
// name is the name of a part.
func TestRequestPartsInLogs(t *testing.T) {
	view := func(line string) map[string]string {
		return map[string]string{
			"shop/urls.py":  "from django.urls import path\nfrom . import views\nurlpatterns = [path('a/', views.a)]\n",
			"shop/views.py": "import logging\nfrom django.http import HttpResponse\nlog = logging.getLogger(__name__)\ndef a(request):\n    " + line + "\n    return HttpResponse('ok')\n",
		}
	}
	for line, want := range map[string]bool{
		"log.info('x %s', request.POST)":             true,
		"log.info('x %s', request.POST.dict())":      true,
		"log.info('x %s', request.headers)":          true,
		"log.info('x %s', request.POST['data'])":     false,
		"log.info('x %s', request.GET['query'])":     false,
		"log.info('x %s', request.POST.get('body'))": false,
		"log.info('x %s', request.GET.get('page'))":  false,
	} {
		t.Run(line, func(t *testing.T) {
			r, err := Analyze(pythonFixture(t, view(line)), "")
			if err != nil {
				t.Fatal(err)
			}
			got := false
			for _, u := range r.Uses {
				got = got || u.Kind == "log_sink_candidate"
			}
			if got != want {
				t.Errorf("record %v, want %v", got, want)
			}
		})
	}
}

// TestSQLByNameAfterText: a call whose argument is SQL text gets the record; the call named
// execute in the function it calls, with the same data, gets none of its own. A call named
// execute that no text record holds keeps its record.
func TestSQLByNameAfterText(t *testing.T) {
	const helper = "from django.db import connection\ndef fetch_all(sql, params=None):\n    with connection.cursor() as cursor:\n        if params is None:\n            cursor.execute(sql)\n        else:\n            cursor.execute(sql, params)\n        return cursor.fetchall()\n"
	for _, tt := range []struct {
		name, view string
		want       string
	}{
		{"text at the call", "def a(request):\n    sql = \"SELECT * FROM t WHERE a = '%s'\" % request.GET['q']\n    return HttpResponse(str(fetch_all(sql)))\n", "[12]"},
		{"no text at the call", "def a(request):\n    return HttpResponse(str(fetch_all(request.GET['q'])))\n", "[5 7]"},
		// The call binds the value as a parameter, and the function it calls runs it as text
		// (fetch_all, which no route calls here, keeps its records 5 and 7).
		{"bound at the call, text inside", "def run(sql, extra):\n    with connection.cursor() as c:\n        c.execute(extra)\n    return 1\ndef a(request):\n    return HttpResponse(str(run('SELECT * FROM t WHERE a = %s', request.GET['q'])))\n", "[5 7 12 15]"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{
				"shop/urls.py":  "from django.urls import path\nfrom . import views\nurlpatterns = [path('a/', views.a)]\n",
				"shop/views.py": helper + "from django.http import HttpResponse\n" + tt.view,
			}
			got := sqlTextAnalyze(t, pythonFixture(t, files))
			var lines []int
			for line := range got {
				lines = append(lines, line)
			}
			sort.Ints(lines)
			if s := fmt.Sprint(lines); s != tt.want {
				t.Errorf("SQL records at lines %s, want %s", s, tt.want)
			}
		})
	}
}

// TestSQLByNameOtherField: the record of a call named execute inside is dropped only for
// the same data as the SQL text of the outer call's record. In a Django view every field
// of the request has the source request; another field is other data and keeps its record.
func TestSQLByNameOtherField(t *testing.T) {
	for _, tt := range []struct {
		name, view string
		want       string
	}{
		{"another field as a parameter", "def run(sql, p):\n    c = connection.cursor()\n    c.execute(sql, [1])\n    c.execute(p)\n" +
			"def a(request):\n    run(\"SELECT * FROM t WHERE a = '\" + request.GET['a'] + \"'\", request.GET['b'])\n    return HttpResponse('x')\n", "[6 8]"},
		{"another field read inside", "def run(sql, request):\n    c = connection.cursor()\n    c.execute(sql, [1])\n    c.execute(request.GET['b'])\n" +
			"def a(request):\n    run(\"SELECT * FROM t WHERE a = '\" + request.GET['a'] + \"'\", request)\n    return HttpResponse('x')\n", "[6 8]"},
		{"the same data", "def run(sql):\n    c = connection.cursor()\n    c.execute(sql)\n" +
			"def a(request):\n    run(\"SELECT * FROM t WHERE a = '\" + request.GET['a'] + \"'\")\n    return HttpResponse('x')\n", "[7]"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{
				"shop/urls.py":  "from django.urls import path\nfrom . import views\nurlpatterns = [path('a/', views.a)]\n",
				"shop/views.py": "from django.db import connection\nfrom django.http import HttpResponse\n" + tt.view,
			}
			r, err := Analyze(pythonFixture(t, files), "")
			if err != nil {
				t.Fatal(err)
			}
			route := ""
			for _, e := range r.Entries {
				if e.Kind != "function" {
					route = e.ID
				}
			}
			var lines []int
			for _, u := range r.Uses {
				if u.EntryID == route && u.Kind == "sql_query_candidate" {
					lines = append(lines, u.Sink.Span.StartLine)
				}
			}
			sort.Ints(lines)
			if s := fmt.Sprint(lines); s != tt.want {
				t.Errorf("SQL records of the route at lines %s, want %s", s, tt.want)
			}
		})
	}
}
