package judge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

// TestCredentialHeaderRequest: the request about a logged header of an object that is not
// known says that HTTP makes it a credential. The control, the same field of a body, is
// still only a field name.
func TestCredentialHeaderRequest(t *testing.T) {
	const credential, hint = "HTTP credential content is emitted", "credential field hint: Authorization"
	for name, tt := range map[string]struct{ value, says, not string }{
		"header":                 {"parcel.headers.get('Authorization')", credential, hint},
		"control: field of data": {"parcel.data.get('Authorization')", hint, credential},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			source := "import logging\nfrom courier_kit import Hook\n\nclass Trace(Hook):\n    def enter(self, parcel):\n        logging.info(" + tt.value + ")\n"
			if err := os.WriteFile(filepath.Join(root, "trace.py"), []byte(source), 0o600); err != nil {
				t.Fatal(err)
			}
			r, err := pipeline.Analyze(root, "")
			if err != nil {
				t.Fatal(err)
			}
			if len(r.Uses) != 1 || r.Uses[0].Kind != "log_sink_candidate" {
				t.Fatalf("records %+v", r.Uses)
			}
			c, err := New("gemini", "gemini-decision-1", "offline-no-key")
			if err != nil {
				t.Fatal(err)
			}
			payload, err := c.payload(r.Uses[0])
			if err != nil {
				t.Fatal(err)
			}
			var request struct{ Input string }
			if err := json.Unmarshal(payload, &request); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(request.Input, tt.says) || strings.Contains(request.Input, tt.not) {
				t.Errorf("the request does not say %q, or says %q", tt.says, tt.not)
			}
		})
	}
}
