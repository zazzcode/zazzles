package report

import (
	"os"
	"path/filepath"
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
				root := t.TempDir()
				if err := os.WriteFile(filepath.Join(root, "trace.py"), []byte(head+source), 0o600); err != nil {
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
				if len(got) != 1 || got[0] != tt.status {
					t.Errorf("%v, want %s", got, tt.status)
				}
			})
		}
	}
}
