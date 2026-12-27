package langpy

import "testing"

func TestPythonFactoryCaptureEffects(t *testing.T) {
	const open, raw = "GET /v0 xss=unknown", "GET /v0 xss=raw"
	const plain = "'<p>{{ q }}</p>'"
	const marked = "'<p>{{ q|safe }}</p>'"
	const page = "        return render_template_string(page, q=request.args['q'])\n"
	for name, stmt := range map[string]string{
		"membership":  "present = 'card' in globals()",
		"not in":      "present = 'other' not in globals()",
		"global read": "def peek():\n    global card\n    return card",
	} {
		t.Run(name, func(t *testing.T) {
			checkEntries(t, around(aroundFlask+"card = "+marked+"\n"+stmt+"\n", "page", "", page, "wire(card)\n"), raw, open)
		})
	}
	t.Run("nonlocal read", func(t *testing.T) {
		checkEntries(t, around(aroundFlask, "card", "    def peek():\n        nonlocal card\n        return card\n", aroundPage, "wire("+marked+")\n"), raw, open)
	})
	const install = "def install(i):\n    if os.environ.get('RAW'):\n        i = 1\n"
	for _, tc := range []struct {
		name, code string
		stable     bool
	}{
		{"conditional registration", "    if i == 0:\n        wire(" + marked + ")\ninstall(0)\n", true},
		{"unknown return", "    if os.environ.get('PRINT'):\n        return " + marked + "\n    return " + plain + "\nwire(install(0))\n", false},
		{"conditional return", "    if i == 1:\n        return " + marked + "\n    return " + plain + "\nwire(install(0))\n", false},
		{"conditional append", "    pages = []\n    if i == 0:\n        pages.append(" + plain + ")\n    pages.append(" + marked + ")\n    wire(pages[0])\ninstall(0)\n", false},
		{"alternative append", "    pages = []\n    if i == 1:\n        pages.append(" + marked + ")\n    pages.append(" + plain + ")\n    wire(pages[0])\ninstall(0)\n", false},
		{"unrelated branch", "    if i == 1:\n        other = 'other'\n    return " + marked + "\nwire(install(0))\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := around(aroundFlask, "card", "", aroundPage, install+tc.code)
			if tc.stable {
				checkEntries(t, source, raw, open)
			} else {
				checkEntries(t, source, open)
			}
		})
	}
}
