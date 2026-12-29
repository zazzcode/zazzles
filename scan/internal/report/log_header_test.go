package report

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

// TestCredentialHeaderStatusWithoutAModel scans a function that nobody calls and a route known
// by its form, a decorator or a table. The credential headers are Poor practice, not Exposed, because the code around
// the function was not read. The other lines are controls and keep their status.
func TestCredentialHeaderStatusWithoutAModel(t *testing.T) {
	const head = "import logging\nfrom courier_kit import Hook, wire\nlog = logging.getLogger(__name__)\n"
	for name, tt := range map[string]struct{ value, status string }{
		"authorization":             {"parcel.headers.get('Authorization')", "poor_practice"},
		"authorization, by key":     {"parcel.headers['Authorization']", "poor_practice"},
		"proxy, nested":             {"parcel.request.headers.get('Proxy-Authorization')", "poor_practice"},
		"cookie, nested by key":     {"parcel.request.headers['Cookie']", "poor_practice"},
		"control: unknown helper":   {"shorten(parcel.headers['Authorization'])", "needs_review"},
		"control: field of data":    {"parcel.data['authorization']", "needs_review"},
		"control: plain dictionary": {"parcel['authorization']", "needs_review"},
	} {
		for place, source := range map[string]string{
			"function": "class Trace(Hook):\n    def enter(self, parcel):\n        log.info(" + tt.value + ")\n",
			"route":    "app = Hook()\n@app.get('/parcels')\ndef show(parcel):\n    log.info(" + tt.value + ")\n",
			"table":    "def show(parcel):\n    log.info(" + tt.value + ")\nroutes = [wire('parcels/', show)]\n",
		} {
			t.Run(name+", "+place, func(t *testing.T) {
				got := logStatuses(t, head+source)
				if len(got) != 1 || got[0] != tt.status {
					t.Errorf("%v, want %s", got, tt.status)
				}
			})
		}
	}
}

// TestCredentialHeaderStatusInAKnownRoute scans routes of two frameworks that the reader
// knows. The request is known there, and an object that is reached through it is not. A
// credential header of such an object is Confirmed without a model, because the code around
// the log was read. The masked case is a stated loss: nothing of the header reaches the log,
// and what the code did to the object before is not read.
func TestCredentialHeaderStatusInAKnownRoute(t *testing.T) {
	const confirmed, review = "confirmed_data_exposure", "needs_review"
	for name, tt := range map[string]struct{ body, status string }{
		"request inside the request, by key": {"log.info(request._request.headers['Authorization'])", confirmed},
		"request inside the request, by get": {"log.info(request._request.headers.get('Authorization'))", confirmed},
		"other object, proxy":                {"log.info(request.carrier.headers['Proxy-Authorization'])", confirmed},
		"other object, part of a cookie":     {"log.info(request.carrier.headers['Cookie'][:4])", confirmed},
		"stated loss: masked before the log": {"request.carrier.headers['Authorization'] = '***'\n    log.info(request.carrier.headers['Authorization'])", confirmed},
		"control: headers of the request":    {"log.info(request.headers['Authorization'])", confirmed},
		"control: field of data":             {"log.info(request.carrier.data['Authorization'])", review},
		"control: headers of a call":         {"log.info(request.carrier().headers['Authorization'])", review},
		"control: unknown helper":            {"log.info(shorten(request.carrier.headers['Authorization']))", review},
		"control: value beside the header":   {"who, key = request.carrier.owner, request.carrier.headers['Authorization']\n    log.info(who)", review},
	} {
		for place, source := range map[string]string{
			"Flask":  "import logging\nfrom flask import Flask, request\nlog = logging.getLogger(__name__)\napp = Flask(__name__)\n\n@app.get('/parcels')\ndef show():\n    " + tt.body + "\n    return 'ok'\n",
			"Django": "import logging\nfrom django.http import HttpResponse\nfrom django.urls import path\nlog = logging.getLogger(__name__)\n\ndef show(request):\n    " + tt.body + "\n    return HttpResponse('ok')\n\nurlpatterns = [path('parcels', show)]\n",
		} {
			t.Run(name+", "+place, func(t *testing.T) {
				got := logStatuses(t, source)
				if len(got) == 0 || slices.ContainsFunc(got, func(status string) bool { return status != tt.status }) {
					t.Errorf("%v, want %s", got, tt.status)
				}
			})
		}
	}
}

// logStatuses scans one file without a model and returns the status of each log record.
func logStatuses(t *testing.T, source string) []string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "trace.py"), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := pipeline.Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	Enrich(r)
	var got []string
	for i, u := range r.Uses {
		if u.Kind == "log_sink_candidate" {
			got = append(got, r.Findings[i].Status)
		}
	}
	return got
}
