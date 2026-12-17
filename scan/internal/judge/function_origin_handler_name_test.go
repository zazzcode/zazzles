package judge

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The name of a handler is read from its definition; one that shows none has no name.
func TestHandlerName(t *testing.T) {
	for definition, want := range map[string]string{
		"def show(request):\n    pass":         "show",
		"async def get(self, request):":        "get",
		"class Ping(View):":                    "Ping",
		"public function show(Request $r) {":   "show",
		"function show(req, res) {":            "show",
		"show(req, res) {":                     "show",
		"(req, res) => {":                      "(no name)",
		"async (req, res) => {":                "(no name)",
		"function ($request, $response, $a) {": "(no name)",
		"{ exec('ping ' + ctx.query.h) }":      "(no name)",
		"lambda r: os.system(r)":               "(no name)",
		"@app.get('/a')\ndef a():":             "(no name)",
		"":                                     "(no name)",
	} {
		if got := handlerName(&analysis.Callable{Definition: analysis.Evidence{Text: definition}}); got != want {
			t.Errorf("%q: %q, want %q", definition, got, want)
		}
	}
	if got := handlerName(&analysis.Callable{Name: "Jobs.run", Definition: analysis.Evidence{Text: "def run(self):"}}); got != "Jobs.run" {
		t.Errorf("saved name: %q", got)
	}
}
