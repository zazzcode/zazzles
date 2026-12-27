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

func TestPythonFactoryCaptureLifetime(t *testing.T) {
	const open, raw = "GET /v0 xss=unknown", "GET /v0 xss=raw"
	t.Run("later iteration", func(t *testing.T) {
		source := aroundFlask + `
def wire():
    for item in ['<p>{{ q }}</p>', '<p>{{ q|safe }}</p>']:
        card = item
        if item == '<p>{{ q }}</p>':
            @app.get('/v0')
            def v0():
                return render_template_string(card, q=request.args['q'])
wire()
`
		checkEntries(t, source, open)
	})
	t.Run("copied before later assignment", func(t *testing.T) {
		checkEntries(t, around(aroundFlask, "source", "    card = source\n    source = 'other'\n", aroundPage, "wire('<p>{{ q|safe }}</p>')\n"), raw, open)
	})
	t.Run("name defined after wrapper", func(t *testing.T) {
		const after = "def install():\n    wire(card)\n" + aroundCard + "globals()['card'] = read()\ninstall()\n"
		checkEntries(t, around(aroundFlask, "page", "", "        return render_template_string(page, q=request.args['q'])\n", after), open)
	})
}

func TestPythonFactoryCaptureSources(t *testing.T) {
	const open, raw = "GET /v0 xss=unknown", "GET /v0 xss=raw"
	const value = "'<p>{{ q|safe }}</p>'"
	const conditional = "    if os.environ.get('RAW'):\n        source = read()\n"
	t.Run("read after previous iteration", func(t *testing.T) {
		const install = `def install(source):
    for item in ['first', 'second']:
        if item == 'second':
            wire(source)
        if os.environ.get('RAW'):
            source = '<p>{{ q|safe }}</p>'
install('<p>{{ q }}</p>')
`
		checkEntries(t, around(aroundFlask, "card", "", aroundPage, install), open)
	})
	t.Run("indirect nonlocal", func(t *testing.T) {
		const nested = `    def middle():
        def load():
            nonlocal card
            card = '<p>{{ q|safe }}</p>'
        load()
    middle()
wire('<p>{{ q }}</p>')
`
		checkEntries(t, around(aroundFlask, "card", "", aroundPage, nested), open)
	})
	t.Run("other global", func(t *testing.T) {
		const before = "card = " + value + "\nmode = globals()['MODE']\n"
		const page = "        return render_template_string(page, q=request.args['q'])\n"
		checkEntries(t, around(aroundFlask+before, "page", "", page, "wire(card)\n"), raw, open)
	})
	t.Run("only selected item", func(t *testing.T) {
		const install = "def install(source):\n" + conditional + "    wire([source, " + value + "][1])\ninstall('<p>{{ q }}</p>')\n"
		checkEntries(t, around(aroundFlask, "card", "", aroundPage, install), raw, open)
	})
}
