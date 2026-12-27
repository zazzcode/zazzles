package langpy

import (
	"slices"
	"testing"
)

func TestPythonFactoryCapture(t *testing.T) {
	const assign = "    card = '<p>{{ q }}</p>'\n"
	const again = "    card = os.environ['T']\n"
	const conditional = "    if os.environ.get('RAW'):\n        card = '<p>{{ q|safe }}</p>'\n"
	const arg = "'<p>{{ q }}</p>'"
	const open = "GET /v0 xss=unknown"
	const raw = "GET /v0 xss=raw"
	for _, tc := range []struct{ name, params, before, after string }{
		{"later assignment", "", assign, again + "wire()\n"},
		{"branch", "", assign + conditional, "wire()\n"},
		{"parameter", "card", conditional, "wire(" + arg + ")\n"},
		{"augmented", "", assign + "    card += os.getenv('TAIL')\n", "wire()\n"},
		{"loop", "", assign + "    for part in parts:\n        card = part\n", "wire()\n"},
		{"with", "", assign + "    with open('p') as f:\n        card = f.read()\n", "wire()\n"},
		{"walrus", "", assign + "    if (card := read()):\n        pass\n", "wire()\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := checkEntries(t, around(aroundFlask, tc.params, tc.before, aroundPage, tc.after), open)
			if routeGaps(r, "card") == 0 || slices.Contains(handlerConstants(r), "card") {
				t.Error("mutable card needs a gap and no constant")
			}
		})
	}
	const page = "        return render_template_string(page, q=request.args['q'])\n"
	for name, change := range map[string]string{
		"global":     "def load():\n    global card\n    card = '<p>{{ q|safe }}</p>'\nload()\n",
		"for":        "for card in items:\n    pass\n",
		"with":       "with read() as card:\n    pass\n",
		"match":      "match token:\n    case card:\n        pass\n",
		"expression": "if (card := read()):\n    pass\n",
		"dynamic":    "globals()['card'] = read()\n",
	} {
		t.Run(name, func(t *testing.T) {
			r := checkEntries(t, around(aroundFlask+aroundCard+change, "page", "", page, "wire(card)\n"), open)
			checkEntries(t, around(aroundFlask+aroundCard+change, "page", "", page, "wire(card + '')\n"), open)
			if routeGaps(r, "page") == 0 {
				t.Error("missing gap for page")
			}
		})
	}
	checkEntries(t, aroundFlask+"def wire(prefix):\n"+assign+"    @app.get(prefix + '/v0')\n    def v0():\n"+aroundPage+again+"wire('/api')\n", "GET /api/v0 xss=unknown")
	checkEntries(t, around(aroundFlask, "", assign, aroundPage, "wire()\n"), "GET /v0 xss=encoded", open)
	checkEntries(t, around(aroundFlask, "", assign+"    card = '<p>{{ q|safe }}</p>'\n", aroundPage, "wire()\n"), raw, open)
	checkEntries(t, around(aroundFlask+aroundCard+"def set_card():\n    global card\n    card = read()\n", "card", "", aroundPage, "wire('<p>{{ q|safe }}</p>')\n"), raw, open)
}
