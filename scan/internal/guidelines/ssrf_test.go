package guidelines

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// A host that is compared with another value of the same request is not restricted.
func TestSSRFGuidanceNamesValuesOfTheSameRequest(t *testing.T) {
	for _, l := range []lang.Language{lang.JavaScript, lang.TypeScript, lang.Python, lang.PHP} {
		g, err := SSRFBody(l)
		if err != nil {
			t.Fatalf("%s: %v", l, err)
		}
		if !strings.Contains(g.Body, "A comparison with a value that the same request sends, such as its Host, X-Forwarded-Host, Origin or Referer header, is no restriction") {
			t.Errorf("%s: the SSRF guidance does not say that a value of the same request restricts nothing", l)
		}
	}
}
