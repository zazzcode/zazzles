package langpy

import "testing"

func TestPythonFactoryCaptureScope(t *testing.T) {
	const open, raw = "GET /v0 xss=unknown", "GET /v0 xss=raw"
	const literal = "card = '<p>{{ q|safe }}</p>'\n"
	const page = "        return render_template_string(page, q=request.args['q'])\n"
	const separate = "def other():\n    card = 'other'\n    def inner():\n        nonlocal card\n        card = read()\n    inner()\nother()\n"
	for name, stmt := range map[string]string{
		"getter":          "snapshot = globals().get('card')\n",
		"keys":            "snapshot = globals().keys()\n",
		"unrelated scope": separate,
	} {
		t.Run(name, func(t *testing.T) {
			checkEntries(t, around(aroundFlask+literal+stmt, "page", "", page, "wire(card)\n"), raw, open)
		})
	}
	t.Run("changed namespace", func(t *testing.T) {
		checkEntries(t, around(aroundFlask+aroundCard+"globals().update(card=read())\n", "page", "", page, "wire(card)\n"), open)
	})
	t.Run("mutable route path", func(t *testing.T) {
		const source = "def wire():\n    paths = []\n    paths.append('/v0')\n    @app.get(paths[0])\n    def v0():\n        return '<p>' + request.args['q']\n    paths = []\nwire()\n"
		checkEntries(t, aroundFlask+source, raw)
	})
	t.Run("uncertain branch", func(t *testing.T) {
		const before = "    " + literal + "    if os.environ.get('RAW'):\n        i = 1\n    if i == 0:\n        card = '<p>{{ q }}</p>'\n"
		checkEntries(t, around(aroundFlask, "i", before, aroundPage, "wire(0)\n"), open)
	})
	t.Run("registration in uncertain branch", func(t *testing.T) {
		const source = "def wire(i, path):\n    if os.environ.get('TEST'):\n        i = 1\n    if i == 0:\n        @app.get(path)\n        def v0():\n            return '<p>' + request.args['q']\nwire(0,'/v0')\n"
		checkEntries(t, aroundFlask+source, raw)
	})
	t.Run("stable branch", func(t *testing.T) {
		const before = "    if i == 0:\n        " + literal
		checkEntries(t, around(aroundFlask, "i", before, aroundPage, "wire(0)\n"), raw, open)
	})
}
